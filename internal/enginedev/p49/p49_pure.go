package p49

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p48"
	"math"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bS, b, bT, bU, bV, c, G, bW, bX, bY, bZ, H, b0, b1, s, an int32
	var b2, t, p, b3, ao, u, v, ap, b4, b5, b6, b7, b8, b9, aq, ca int32
	var ar, as, cb, at, au, cc, w, av, cd, I, ce, cf, J, x, cg, ch int32
	var K, ci, cj, ck, cl, cm, L, N, cn, co, cp, aw, cq, ax, cr, y int32
	var cs, ct, cu, cv, cw, cx, ay, cy, az, cz, cA, cB, cC, cD, O, cE int32
	var cF, cG, z, aA, cH, P, aB, cI, aC, aD, cJ, aE, aF, cK, cL, aG int32
	var aH, cM, aI, aJ, aK, cN, A, B, cO, Q, cP, cQ int32
	var d, cR, cS, cT, cU, aL, aM, aN, aO, cV, cW, cX, cY, cZ, c0, aP int64
	var c1, c2, c3, c4, aQ, c5, c6, c7, c8, aR, aS, c9, da, db, dc, dd int64
	var de, aT, aU, df, dg, aV, aW, aX, aY, dh, di, dj, dk, dl, dm, dn int64
	var do, aZ, dp, dq, dr, ds, a0, dt, du, dv, dw, dx, dy, dz, dA, R int64
	var a1, dB, dC, a2, dD, dE, dF, dG, a3, dH, a4, a5, dI, dJ, dK, dL int64
	var C, dM, dN, dO, a6, e, dP, dQ, dR, dS, f, dT, dU, S, a7, dV int64
	var dW, dX, T, dY, dZ, a8, d0, d1, d2, g, d3, d4, d5, d6, a9, d7 int64
	var d8, d9, ea, ba, eb, bb, bc, bd, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, be, ev, ew, ex, ey int64
	var bf, ez, eA, eB, eC, bg, eD, eE, eF, eG, eH, eI, eJ, eK, eL, bh int64
	var bi, bj, bk, eM, eN, eO, eP, eQ, eR, bl int64
	var U, bm, q, V, bn, W, bo, X, D, eS, E, Y, eT, eU, eV, bp float64
	var bq, eW, i, br, Z, bs, eX, j, bt, aa, bu, eY, ab, bv, ac, bw float64
	var r, eZ, bx, by, e0, F, bz, bA, e1, e2, h, bB, ad, e3, ae, bC float64
	var e4, bD, bE, e5, e6, af, bF, ag, bG, bH, bI, e7, k, bJ, ah, bK float64
	var e8, l, bL, ai, bM, e9, bN, fa, n, bO, aj, bP, o, bQ, ak, bR float64
	var al, am, fb, fc float64
	_ = cg
	bS = m.G0
	b = bS - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bT-(b+1632)) < 131073 {
		goto s
	}
	Fn1427(m, b+1632)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
s:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bV + l1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))))
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(G) & 255
	if 1 < uint32((G+-1)&255) {
		goto F
	}
	bm = float64(0)
	if base.F64_gt(U, bm)|base.F64_lt(U, bm) == 1 {
		goto t
	}
i:
	q = base.F64_convert_i32_u(l1)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto G
	}
	bn = float64(0)
	if base.F64_gt(V, bn)|base.F64_lt(V, bn) == 1 {
		goto u
	}
j:
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = W
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP != 1 {
		goto H
	}
	if s != 1 {
		goto c
	}
	if base.F64_eq(bo, W) != 0 {
		goto k
	}
c:
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = de
	Fn3806(m, b+3696, b+1024, 148464, 1214072)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+3704))
	if b6 != 7 {
		goto d
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.I32_trunc_sat_f64_u(eT) == 0 {
		goto I
	}
d:
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aU
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	Fn226(m, b+3696, l1, b+1008, b+992)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aV
	eU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eU
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aW
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aX
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	eV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = eV
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aV
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aX
	Fn663(m, b+3696, l1, b+976, b+960, b+944, b+928)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
I:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = do
	Fn284(m, b+3696, b+912, b+896)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	bp = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aZ
	bq = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bq
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(aq) & 255
	if aZ == 1 {
		i = bp
		goto J
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	Fn1523(m, b+3696, b+880)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	i = eW
J:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
L:
	if aq&255 == 1 {
		j = bq
		goto M
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ds
	Fn1523(m, b+3680, b+864)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	j = eX
M:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
O:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	if cc != 1 {
		goto P
	}
	eY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if base.F64_eq(eY, base.F64_convert_i32_s(au&as)) != 0 {
		goto e
	}
P:
	ab = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = ab
	bv = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 != 1 {
		goto Q
	}
	if w != 1 {
		goto e
	}
	if base.F64_ne(bv, ab) != 0 {
		goto e
	}
v:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+960)))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(I) & 255
	if 1 < uint32((I+-1)&255) {
		goto R
	}
	bw = float64(0)
	if base.F64_gt(ac, bw)|base.F64_lt(ac, bw) == 1 {
		goto w
	}
b:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	m.G0 = b + 3712
	return
a:
	return
t:
	cT = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cU
	Fn3806(m, b+1616, b+1216, 84560, 1213928)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aL
	Fn3806(m, b+1584, b+1200, 84576, 1214000)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aN
	aO = 4684694140267528192
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cY
	Fn2464(m, b+3696, b+1184, b+1168, b+1152)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto i
F:
	if G&255 == 0 {
		goto i
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cS
	bW = Fn3680(m, b+1232)
	a = m.M
	if bW == 0 {
		goto i
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = q
	b1 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = 4607182418800017408
	goto j
G:
	if H&255 == 0 {
		goto j
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c0
	b0 = Fn3680(m, b+1136)
	a = m.M
	if b0 == 0 {
		goto j
	}
	goto u
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	aQ = base.I64_extend_i32_u(p)
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(t) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = X
	if p != 1 {
		goto S
	}
	if t&255 != 1 {
		goto g
	}
	if base.F64_ne(D, X) != 0 {
		goto g
	}
	goto d
H:
	an = base.I32_wrap_i64(aP)
	if an&-129 != 67 {
		goto T
	}
	if s&127 == 67 {
		goto U
	}
T:
	if an != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bo) == base.I32_trunc_sat_f64_u(W) {
		goto k
	}
	goto c
U:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c4
	b2 = Fn3787(m, b+1120, b+1104)
	a = m.M
	if b2 == 0 {
		goto c
	}
	goto k
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = q
	aS = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = q
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(v) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = Y
	if u&255 != 1 {
		goto V
	}
	if v&255 != 1 {
		goto c
	}
	if base.F64_ne(E, Y) != 0 {
		goto c
	}
	goto d
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	eS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	u = ao
	E = eS
	aR = base.I64_extend_i32_u(ao) & 255
	goto x
S:
	if p&127 != 67 {
		goto W
	}
	if t&127 == 67 {
		goto X
	}
W:
	if p != t&255 {
		u = p
		E = D
		aR = aQ
		goto x
	}
	if base.I32_trunc_sat_f64_u(D) != base.I32_trunc_sat_f64_u(X) {
		goto g
	}
	goto d
X:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c8
	b3 = Fn3787(m, b+1088, b+1072)
	a = m.M
	if b3 != 0 {
		goto d
	}
	goto g
V:
	if u&127 != 67 {
		goto Y
	}
	if v&127 == 67 {
		goto Z
	}
Y:
	ap = 255
	if u&ap != v&ap {
		goto c
	}
	if base.I32_trunc_sat_f64_u(E) != base.I32_trunc_sat_f64_u(Y) {
		goto c
	}
	goto d
Z:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dc
	b4 = Fn3787(m, b+1056, b+1040)
	a = m.M
	if b4 != 0 {
		goto d
	}
	goto c
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ar = 0
		goto aa
	}
	br = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), br)), i)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ab
	}
	bs = Z
ac:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bs))
aa:
	as = ar
	goto L
ab:
	bs = base.F64_add(Z, br)
	goto ac
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		at = 0
		goto ad
	}
	bt = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bt)), j)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto ae
	}
	bu = aa
af:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bu))
ad:
	au = at
	goto O
ae:
	bu = base.F64_add(aa, bt)
	goto af
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1120)))
	af = *(*float64)(unsafe.Add(a, uint32(c)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto ag
	}
	bF = float64(0)
	if base.F64_gt(af, bF)|base.F64_lt(af, bF) == 1 {
		goto y
	}
l:
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eu
	Fn301(m, b+3696, l1, b+208)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = ag
	bG = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be != 1 {
		goto ah
	}
	P = base.B2i32(z != 1) | base.F64_ne(bG, ag)
z:
	if P != 0 {
		goto h
	}
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bf
	bH = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bH
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	bI = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(aB) & 255
	if bf == 1 {
		k = bH
		goto ai
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eA
	Fn1523(m, b+3696, b+160)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	k = e7
ai:
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ak:
	if aB&255 == 1 {
		l = bI
		goto al
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eC
	Fn1523(m, b+3680, b+144)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	l = e8
al:
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
an:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	if cK != 1 {
		goto A
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if base.F64_ne(e9, base.F64_convert_i32_s(aF&aD)) != 0 {
		goto A
	}
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bg
	bN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bN
	if bg == 1 {
		n = bN
		goto ao
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eE
	Fn1523(m, b+3696, b+128)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	n = fa
ao:
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aq:
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if eF == 1 {
		aI = l4
		goto ar
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eH
	Fn1523(m, b+3680, b+112)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aI = b + 3680
ar:
	o = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto as
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
at:
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(cN)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = base.F64_convert_i32_s(aK | aH)
A:
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = base.I64_extend_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(A) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = al
	if B != 1 {
		goto au
	}
	Q = base.B2i32(A&255 != 1) | base.F64_ne(am, al)
B:
	if Q != 0 {
		goto h
	}
	fb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fb
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bh
	fc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fc
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bi
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bj
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bk
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	Fn663(m, b+3696, l1, b+64, b+48, b+32, b+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
h:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	Fn302(m, b+3696, l1, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
Q:
	av = base.I32_wrap_i64(a0)
	if av&-129 != 67 {
		goto av
	}
	if w&127 == 67 {
		goto aw
	}
av:
	if av != w {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bv) == base.I32_trunc_sat_f64_u(ab) {
		goto v
	}
	goto e
aw:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	cd = Fn3787(m, b+848, b+832)
	a = m.M
	if cd == 0 {
		goto e
	}
	goto v
w:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dA
	Fn3806(m, b+3696, b+800, 86328, 1226888)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = R
	r = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = r
	if R != 1 {
		goto ax
	}
	if base.F64_eq(r, float64(0)) != 0 {
		goto f
	}
	if base.F64_eq(r, float64(11)) != 0 {
		goto f
	}
	if base.F64_ne(r, float64(15)) != 0 {
		goto m
	}
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	F = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = F
	C = base.I64_extend_i32_u(L) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = C
	if 1 < uint32((L+-1)&255) {
		goto ay
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto C
	}
	y = 0
	h = F
	f = C
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = f
	if 1 < uint64(f+-1) {
		goto az
	}
	bB = float64(0)
	if base.F64_gt(h, bB)|base.F64_lt(h, bB) != 1 {
		goto o
	}
	ad = h
	S = f
D:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(l2))) = ad
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	e3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dX
	Fn2483(m, b+3696, b+560, b+544)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	T = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = ae
	if 1 < uint64(T+-1) {
		goto aA
	}
	bC = float64(0)
	if base.F64_gt(ae, bC)|base.F64_lt(ae, bC) != 1 {
		goto p
	}
	goto b
R:
	if I&255 == 0 {
		goto b
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dy
	ce = Fn3680(m, b+816)
	a = m.M
	if ce == 0 {
		goto b
	}
	goto w
m:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a1
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dC
	a2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a1
	ch = Fn3804(m, b+784, b+768)
	a = m.M
	if ch == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))))
	eZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = base.I64_extend_i32_u(K) & 255
	if 1 < uint32((K+-1)&255) {
		goto aB
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto q
	}
	goto b
ax:
	J = base.I32_trunc_sat_f64_u(r)
	x = base.I32_wrap_i64(R)
	cg = base.B2i32(x != 1)
	if x != 1 {
		goto aC
	}
	if J == 0 {
		goto f
	}
aC:
	if x != 1 {
		goto aD
	}
	if J == 11 {
		goto f
	}
aD:
	if x != 1 {
		goto m
	}
	if J == 15 {
		goto f
	}
	goto m
q:
	dF = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dG
	Fn3806(m, b+3696, b+736, 84560, 1227104)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e0
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dH
	Fn3806(m, b+1504, b+720, 84576, 1227176)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a4
	a5 = 4684740044877987840
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a4
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dL
	Fn2464(m, b+3696, b+704, b+688, b+672)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(cm)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 4607182418800017408
	goto b
aB:
	if K&255 == 0 {
		goto q
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dE
	ci = Fn3680(m, b+752)
	a = m.M
	if ci != 0 {
		goto b
	}
	goto q
C:
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dO
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = e1
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[36]))
	aw = Fn3674(m, co, 6)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = aw + cq
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cp + 233
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(aw)
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a6
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dR
	Fn36(m, b+1552, b+640, l1, b+624, b+608, b+592)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	y = 1
	h = e2
	f = dS
	goto n
ay:
	N = 0
	if L&255 == N {
		y = N
		h = F
		f = C
		goto n
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dN
	cn = Fn3680(m, b+656)
	a = m.M
	if cn == 0 {
		y = N
		h = F
		f = C
		goto n
	}
	goto C
o:
	ad = float64(91504)
	S = 195
	goto D
az:
	if f == 0 {
		goto o
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dU
	cs = Fn3680(m, b+576)
	a = m.M
	if cs != 0 {
		ad = h
		S = f
		goto D
	}
	goto o
p:
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	e4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d2
	Fn2492(m, b+3696, b+512, b+496)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if y != 0 {
		goto aE
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	ay = Fn3674(m, cw, 6)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	az = ay + cy
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(az))) = cx + 233
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(ay)
aE:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d6
	Fn36(m, b+1488, b+480, l1, b+464, b+448, b+432)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(a9+-1) {
		goto aF
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto r
	}
E:
	d9 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d9
	ea = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ea
	Fn3806(m, b+3696, b+400, 84560, 1226960)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = e5
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eb
	Fn3806(m, b+3696, b+384, 84576, 1227032)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = e6
	bb = 4684732623174500352
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ek
	Fn2507(m, b+3696, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
aA:
	if T == 0 {
		goto p
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dZ
	cu = Fn3680(m, b+528)
	a = m.M
	if cu != 0 {
		goto b
	}
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4681024520209825792
	goto E
aF:
	if a9 == 0 {
		goto r
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d8
	cA = Fn3680(m, b+416)
	a = m.M
	if cA != 0 {
		goto E
	}
	goto r
y:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = es
	Fn288(m, b+3696, l1, b+256, b+240, b+224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto l
ag:
	if O&255 == 0 {
		goto l
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = em
	cE = Fn3680(m, b+272)
	a = m.M
	if cE == 0 {
		goto l
	}
	goto y
ah:
	aA = base.I32_wrap_i64(be)
	if aA&-129 != 67 {
		goto aG
	}
	if z&127 == 67 {
		ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(b)+3696))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(b)+3704))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ey
		cH = Fn3787(m, b+192, b+176)
		a = m.M
		P = base.B2i32(cH == 0)
		goto z
	}
aG:
	if aA != z {
		goto h
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(bG) != base.I32_trunc_sat_f64_u(ag))
	goto z
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aC = 0
		goto aH
	}
	bJ = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bJ)), k)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aI
	}
	bK = ah
aJ:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bK))
aH:
	aD = aC
	goto ak
aI:
	bK = base.F64_add(ah, bJ)
	goto aJ
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aE = 0
		goto aK
	}
	bL = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bL)), l)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto aL
	}
	bM = ai
aM:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bM))
aK:
	aF = aE
	goto an
aL:
	bM = base.F64_add(ai, bL)
	goto aM
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aG = 0
		goto aN
	}
	bO = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bO)), n)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto aO
	}
	bP = aj
aP:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
aN:
	aH = aG
	goto aq
aO:
	bP = base.F64_add(aj, bO)
	goto aP
as:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aJ = 0
		goto aQ
	}
	bQ = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bQ)), o)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto aR
	}
	bR = ak
aS:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bR))
aQ:
	aK = aJ
	goto at
aR:
	bR = base.F64_add(ak, bQ)
	goto aS
au:
	if B&127 != 67 {
		goto aT
	}
	if A&127 == 67 {
		eI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(b)+3696))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
		eL = *(*int64)(unsafe.Add(a, uint32(b)+3704))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
		cO = Fn3787(m, b+96, b+80)
		a = m.M
		Q = base.B2i32(cO == 0)
		goto B
	}
aT:
	if B != A&255 {
		goto h
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(am) != base.I32_trunc_sat_f64_u(al))
	goto B
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var bb, a, bc, bd, h, d, be, bf, n, bg, bh, bi, bj, bk, bl, o int32
	var bm, bn, p, bo, bp, bq, br, q, bs, bt, j, e, bu, bv, bw, y int32
	var bx, by, bz, bA, bB, z, bC, bD, bE, A, bF, bG, bH, bI, bJ, B int32
	var g, bK, C, bL, bM, bN, bO, bP, bQ, bR, k, f, bS, bT, bU, D int32
	var bV, bW, bX, bY, E, bZ, b0, b1, F, b2, b3, b4, b5, b6, b7, r int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var c, G, cn, H, I, co, cp, cq, cr, cs, ct, cu, cv, J, cw, cx int64
	var K, cy, cz, cA, cB, cC, cD, cE, cF, cG, L, N, O, cH, P, Q int64
	var cI, cJ, cK, cL, cM, cN, R, S, cO, cP, T, cQ, U, cR, cS, V int64
	var cT, cU, W, cV, cW, X, cX, cY, cZ, c0, c1, c2, c3, c4, Y, c5 int64
	var c6, Z, c7, c8, aa, c9, da, ab, db, dc, ac, dd, de, ad, ae, df int64
	var dg, af, ag, dh, di, ah, ai, dj, dk, aj, ak, dl, dm, al, am, dn int64
	var do, an, dp, dq, ao, dr, ds, dt, ap, du, dv, dw, dx, dy, dz, dA int64
	var dB, aq, dC, dD, dE, dF, l, dG, dH, dI, dJ, dK, ar, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, as, dY, dZ, at, au, d0 int64
	var d1, av, aw, d2, d3, ax, ay, d4, d5, az, aA, d6, d7, aB, aC, d8 int64
	var d9, aD, aE, aF, aG, aH, ea, aI, aJ, eb, ec, aK, ed, ee, aL, aM int64
	var ef, eg, aN, aO, eh, ei, ej, ek, aP, el, em, en, eo, aQ, aR, aS int64
	var s, t, aT, aU, ep, eq, aV, aW, er, es, et, eu, aX, aY, aZ, ev int64
	var ew, ex, ey, ez, u, v, w, x, eA, eB, eC, eD, eE, eF, a0 int64
	var i, eG, eH, a1, a2, a3, a4, a5, a6, eI, eJ, eK, eL, eM, eN, eO float64
	var a7, a8, eP, eQ, eR, eS, eT, eU, eV, a9, ba, eW float64
	bb = m.G0
	a = bb - 6224
	m.G0 = a
	if 33030144 <= uint32(a+2080) {
		goto n
	}
	bc = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(bc-(a+2080)) < 131073 {
		goto n
	}
	Fn1427(m, a+2080)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 37
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	d = h + l1
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[37]))))
	eG = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = G
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cn
	Fn3806(m, a+2032, a+1440, 96408, 1447496)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = H
	co = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ct
	Fn2469(m, a+4176, a+1424, a+1408, a+1392, a+1376)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 37
	eH = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = eH
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = base.I64_extend_i32_u(n) & 255
	if 1 < uint32((n+-1)&255) {
		goto v
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
d:
	cm = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cm == 0 {
		goto w
	}
	eE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eF
g:
	m.G0 = a + 6224
	return
a:
	return
o:
	J = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(J+-1) {
		goto x
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(l4)))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto p
	}
	goto d
v:
	if n&255 == 0 {
		goto d
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cv
	bg = Fn3680(m, a+1360)
	b = m.M
	if bg == 0 {
		goto d
	}
	goto o
p:
	K = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if 1 < uint64(K+-1) {
		goto y
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(l5)))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4681542939942322176
z:
	L = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = L
	Fn330(m, a+4176, l1, a+1280)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = O
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cH
	o = base.I32_wrap_i64(O)
	if o < 6 {
		goto i
	}
	eI = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eI) == 0) != 0 {
		goto i
	}
	if o|128 == 195 {
		goto i
	}
	P = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Q
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = Q
	Fn1765(m, a+4176, a+1264, a+1248)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cL
A:
	R = 4686063032244109312
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = R
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = S
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cP
	Fn1710(m, a+4176, a+1232, a+1216)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = T
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = cQ
	p = base.I32_wrap_i64(T)
	if p < 6 {
		goto j
	}
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eJ) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = U
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cS
	V = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = U
	Fn1765(m, a+2016, a+1200, a+1184)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
B:
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = W
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cW
	X = 4686055060784807936
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = W
	Fn1710(m, a+1952, a+1168, a+1152)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cY
	Fn330(m, a+1936, l1, a+1136)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	if cZ != 1 {
		goto r
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if c0 != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 1
	eK = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = base.F64_add(eK, eL)
k:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c8
C:
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aa
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = da
	ab = 4685113054197710848
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aa
	Fn1710(m, a+1968, a+1056, a+1040)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = dc
	j = *(*int32)(unsafe.Add(b, uint32(a)+1992))
	if j|128 != 195 {
		goto c
	}
	eN = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	e = h + base.I32_trunc_sat_f64_u(eN)
	bu = *(*int32)(unsafe.Add(b, uint32(e)))
	switch bu + -6 {
	case 0:
		goto D
	default:
	case 6:
		goto E
	case 7:
		goto F
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = i
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[43]))))
	eO = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ao
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dt
	Fn2483(m, a+1664, a+816, a+800)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if 1 < uint64(ap+-1) {
		goto G
	}
	a7 = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto l
	}
	goto d
x:
	if J == 0 {
		goto d
	}
	cw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cx
	bh = Fn3680(m, a+1344)
	b = m.M
	if bh == 0 {
		goto d
	}
	goto p
q:
	cA = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cB
	Fn3806(m, a+2064, a+1312, 99024, 1447568)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if cC&4294967167 != 67 {
		goto h
	}
	cD = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cE
	Fn3806(m, a+2048, a+1296, 99024, 1447640)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = cG
	goto z
y:
	if K == 0 {
		goto h
	}
	cy = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cz
	bi = Fn3680(m, a+1328)
	b = m.M
	if bi == 0 {
		goto h
	}
	goto q
i:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cN
	goto A
j:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = cU
	goto B
r:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c4
	Fn1974(m, a+1920, a+1120, a+1104)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+1928))
	if q < 6 {
		goto k
	}
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eM) == 0) != 0 {
		goto k
	}
	if q|128 == 195 {
		goto k
	}
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Y
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c6
	Z = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = Y
	Fn1765(m, a+1904, a+1088, a+1072)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto C
e:
	dp = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dq
	Fn343(m, a+1888, l1, a+832)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
D:
	if j != 195 {
		goto H
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	A = bD
I:
	switch A&65535 + -115 {
	case 0:
		goto J
	default:
		goto c
	case 4:
		goto K
	}
F:
	if j != 195 {
		goto L
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	z = bA
M:
	if z != 115 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ai
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dk
	aj = 4686066055901085696
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ai
	bC = Fn3787(m, a+960, a+944)
	b = m.M
	if bC != 0 {
		goto e
	}
	goto c
E:
	if j != 195 {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	y = bv
O:
	switch y&65535 + -97 {
	case 0:
		goto P
	default:
		goto c
	case 15:
		goto Q
	case 18:
		goto R
	}
N:
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	y = bw
	goto O
R:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ag
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = di
	ah = 4686065506145271808
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ag
	bz = Fn3787(m, a+928, a+912)
	b = m.M
	if bz != 0 {
		goto e
	}
	goto c
Q:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ae
	df = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dg
	af = 4686064956389457920
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ae
	by = Fn3787(m, a+896, a+880)
	b = m.M
	if by != 0 {
		goto e
	}
	goto c
P:
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ac
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = de
	ad = 4686064406633644032
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ac
	bx = Fn3787(m, a+864, a+848)
	b = m.M
	if bx != 0 {
		goto e
	}
	goto c
L:
	bB = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	z = bB
	goto M
H:
	bE = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	A = bE
	goto I
J:
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = am
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = do
	an = 4681542939942322176
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = am
	bG = Fn3787(m, a+1024, a+1008)
	b = m.M
	if bG == 0 {
		goto c
	}
	goto e
K:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ak
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dm
	al = 4686066880534806528
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ak
	bF = Fn3787(m, a+992, a+976)
	b = m.M
	if bF != 0 {
		goto e
	}
	goto c
l:
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = i
	dw = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dw
	eP = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = eP
	dx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dy
	B = 2
	Fn1511(m, a+4176, B)
	b = m.M
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dA
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	g = h + base.I32_trunc_sat_f64_u(eQ)
	bK = 195
	*(*uint8)(unsafe.Add(b, uint32(g)+16)) = uint8(bK)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4686067430290620416
	eR = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	*(*float64)(unsafe.Add(b, uint32(g)+32)) = eR
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*uint8)(unsafe.Add(b, uint32(g)+17)) = uint8(dB)
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(B)
	C = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[45])))
	if C != 0 {
		goto S
	}
	bL = Fn3774(m, 198728)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(bL)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aq
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dE
	Fn2020(m, a+4176, a+768, 1076912, a+752)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
T:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dF
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = l
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dK
	Fn2469(m, l4, a+736, a+720, a+704, a+688)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = i
	ar = int64(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[43]))))
	eS = *(*float64)(unsafe.Add(b, uint32(d)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ar
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dP
	Fn2484(m, a+4176, a+672, a+656, a+640)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dR
	Fn3806(m, a+1872, a+624, 170760, 1447712)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dX
	Fn2464(m, a+1616, a+608, a+592, a+576)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, uint32(a)+1624))
	if bR != 7 {
		goto d
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.I32_trunc_sat_f64_u(eT) != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+1992))
	if k|128 != 195 {
		goto b
	}
	eU = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	f = h + base.I32_trunc_sat_f64_u(eU)
	bS = *(*int32)(unsafe.Add(b, uint32(f)))
	switch bS + -6 {
	case 0:
		goto U
	default:
	case 6:
		goto V
	case 7:
		goto W
	}
b:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	Fn3806(m, a+4176, a+224, 91008, 1447856)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = t
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aT
	aU = 4684388750912913408
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = s
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eq
	Fn2464(m, a+1984, a+208, a+192, a+176)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aV
	aW = 4684388750912913408
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aV
	er = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eu
	Fn55(m, a+4176, l1, a+160, a+144, a+128)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if 33030144 <= uint32(a+4176) {
		goto s
	}
	cg = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(cg-(a+4176)) < 131073 {
		goto s
	}
	Fn1427(m, a+4176)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
s:
	eW = *(*float64)(unsafe.Add(b, uint32(d)+1304))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = eW
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = aX
	aY = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = aY
	aZ = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1312)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = aZ
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aY
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ex
	Fn2466(m, a+4128, a+112, a+96, a+80)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ez
	Fn3806(m, a+4176, a+64, 148928, 1447928)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn3806(m, a+4176, a+48, 162680, 1448000)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a))) = eD
	Fn2464(m, a+4176, a+32, a+16, a)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
G:
	if ap == 0 {
		goto l
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dv
	bJ = Fn3680(m, a+784)
	b = m.M
	if bJ != 0 {
		goto d
	}
	goto l
S:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(C)
	goto T
f:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aE
	Fn3806(m, a+4176, a+368, 170760, 1447784)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aG
	eV = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if 33030144 <= uint32(a+4176) {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(b6-(a+4176)) < 131073 {
		goto t
	}
	Fn1427(m, a+4176)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
t:
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = aI
	r = base.I32_wrap_i64(ea)
	if r < 6 {
		goto m
	}
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eV) == 0) != 0 {
		goto m
	}
	if r|128 == 195 {
		goto m
	}
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = aJ
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ec
	aK = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aJ
	Fn1765(m, a+4160, a+352, a+336)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
X:
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = aL
	aM = 4685124599069802496
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aL
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eg
	Fn1710(m, a+1504, a+320, a+304)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aO
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ek
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aO
	Fn2464(m, a+1488, a+288, a+272, a+256)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if 1 < uint64(aP+-1) {
		goto Y
	}
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto u
	}
	goto b
Z:
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aC
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d9
	aD = 4686064406633644032
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aC
	b4 = Fn3787(m, a+400, a+384)
	b = m.M
	if b4 == 0 {
		goto b
	}
	goto f
U:
	if k != 195 {
		goto aa
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	F = b0
ab:
	switch F&65535 + -115 {
	case 0:
		goto ac
	default:
		goto b
	case 4:
		goto ad
	}
W:
	if k != 195 {
		goto ae
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	E = bX
af:
	if E != 115 {
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aw
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d3
	ax = 4686066055901085696
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aw
	bZ = Fn3787(m, a+496, a+480)
	b = m.M
	if bZ != 0 {
		goto f
	}
	goto b
V:
	if k != 195 {
		goto ag
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	D = bT
ah:
	switch D&65535 + -97 {
	case 0:
		goto Z
	default:
		goto b
	case 15:
		goto ai
	case 18:
		goto aj
	}
ag:
	bU = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	D = bU
	goto ah
aj:
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = au
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d1
	av = 4686065506145271808
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = au
	bW = Fn3787(m, a+464, a+448)
	b = m.M
	if bW != 0 {
		goto f
	}
	goto b
ai:
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = as
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dZ
	at = 4686064956389457920
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = as
	bV = Fn3787(m, a+432, a+416)
	b = m.M
	if bV != 0 {
		goto f
	}
	goto b
ae:
	bY = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	E = bY
	goto af
aa:
	b1 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	F = b1
	goto ab
ac:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aA
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d7
	aB = 4681542939942322176
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aA
	b3 = Fn3787(m, a+560, a+544)
	b = m.M
	if b3 == 0 {
		goto b
	}
	goto f
ad:
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ay
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = d5
	az = 4686066880534806528
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ay
	b2 = Fn3787(m, a+528, a+512)
	b = m.M
	if b2 != 0 {
		goto f
	}
	goto b
m:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = ee
	goto X
u:
	cc = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if cc == 0 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eo
	goto g
Y:
	if aP == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = em
	cb = Fn3680(m, a+240)
	b = m.M
	if cb == 0 {
		goto b
	}
	goto u
ak:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(b, uint32(l0))) = aQ
	goto g
w:
	a0 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(b, uint32(l0))) = a0
	goto g
}
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bV, b, ak, bW, bX, d, c, bY, bZ, b0, b1, U, al, g, am, V int32
	var b2, b3, b4, an, b5, b6, b7, b8, b9, ao, ap, W, ca, cb, cc, aq int32
	var cd, ce, cf, cg, ch, ci, X, cj, ck, cl, cm, cn, ar, as, Y, w int32
	var co, cp, cq, cr, j, cs, at, x, au, ct, cu, cv, cw, cx, av, aw int32
	var Z, y, cy, cz, cA, cB, k, cC, ax, z, ay, cD, cE, cF, cG, az int32
	var aA, aa, A, cH, cI, cJ, cK, l, cL, aB, B, aC, cM, cN, cO, cP int32
	var cQ, aD, aE, ab, C, cR, cS, cT, cU, n, cV, aF, D, aG, cW, cX int32
	var cY, cZ, aH, aI, ac, E, c0, c1, c2, c3, o, c4, aJ, F, aK, c5 int32
	var c6, c7, c8, c9, aL, aM, ad, G, da, db, dc, dd, p, de, aN, H int32
	var aO, df, dg, dh, di, aP, aQ, ae, I, dj, dk, dl, dm, q, dn, aR int32
	var J, aS, do, dp, dq, dr, ds, aT, aU, af, K, dt, du, dv, dw, r int32
	var dx, aV, L, aW, dy, dz, dA, dB, aX, aY, ag, N, dC, dD, dE, dF int32
	var s, dG, aZ, O, a0, dH, dI, dJ, dK, dL, a1, a2, ah, P, dM, dN int32
	var dO, dP, t, dQ, a3, Q, a4, dR, dS, dT, dU, a5, a6, ai, R, dV int32
	var dW, dX, dY, u, dZ, a7, S, a8, d0, d1 int32
	var e, a9, d2, d3, ba, bb, d4, d5, d6, d7, h, d8, aj, bc, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, v, en, i, bd int64
	var eo, ep, be, bf, bg, eq, er, es, et, bh, bi, eu, bj, ev, ew, ex int64
	var ey, ez, eA, eB, bk, bl, eC, eD, eE, eF, eG, eH, eI, eJ, bm, bn int64
	var eK, eL, eM, eN, eO, eP, bo, bp, eQ, eR, eS, eT, bq, eU, eV, eW int64
	var eX, eY, eZ, e0, br, e1, e2, e3, e4, bs, e5, e6, e7, e8, e9, fa int64
	var fb, bt, fc, fd, fe, ff, bu, fg, fh, fi, fj, fk, fl, fm, bv, fn int64
	var fo, fp, fq, bw, fr, fs, ft, fu, fv, fw, fx, bx, fy, fz, fA, by int64
	var bz, fB, fC, fD, fE, fF, fG, fH, bA, fI, fJ, fK, bB, bC, fL, fM int64
	var fN, fO, fP, fQ, fR, bD, fS, fT, fU, bE, bF, fV, fW, fX, fY, fZ int64
	var f0, f1, bG, f2, f3, f4, f5, bH, f6, f7, f8, f9, ga, gb, gc, bI int64
	var gd, ge, gf, gg, bJ, gh, gi, gj, gk, gl, gm, gn, bK, gp, gq, gr int64
	var gs, bL, gt, gu, gv, gw, gx, gy, gz, bM, gA, gB, gC, gD, bN, gE int64
	var gF, gG, gH, gI, gJ, gK, bO, gL, gM, gN, gO, gP, bP int64
	var f, bQ, bR, bS, bT, gQ, bU, gR, T, gS, gT, gU, gV, gW, gX, gY float64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc float64
	_, _, _, _, _ = cu, cN, c6, dp, dI
	bV = m.G0
	b = bV - 5824
	m.G0 = b
	ak = 33030144
	if uint32(ak) <= uint32(b+1664) {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bW-(b+1664)) < 131073 {
		goto g
	}
	Fn1427(m, b+1664)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	f = float64(0)
y:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a9
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bQ
	if a9 != 72 {
		goto z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bQ))))
	bS = base.F64_convert_i32_u(bY)
A:
	if base.F64_lt(f, bS) != 0 {
		goto h
	}
B:
	gW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = e4
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685950607180169216
	cu = base.B2i32(33030144 <= uint32(b+3776))
	if 33030144 <= uint32(b+3776) {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cv-(b+3776)) < 131073 {
		goto i
	}
	Fn1427(m, b+3776)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
i:
	gX = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = gX
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bs
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e9
	Fn2484(m, b+3744, b+1392, b+1376, b+1360)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[57]))))
	Z = av * 12
	y = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	if uint32(cy) <= uint32(y) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58]))) = y + aw
	cz = *(*int32)(unsafe.Add(a, _consts[60]))
	cA = 72
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(y)>>4)))) = uint8(cA)
	k = y
D:
	cC = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ax + k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	ay = k + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, ax+ay, int32(0), int32(32))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fb
	Fn3768(m, k, 0, b+1344)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(k)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bt
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fe
	Fn880(m, b+3744, l1, b+1328, b+1312)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	gY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ff
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685951431813890048
	if 33030144 <= uint32(b+3776) {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cE-(b+3776)) < 131073 {
		goto j
	}
	Fn1427(m, b+3776)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
j:
	gZ = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = gZ
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bu
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fk
	Fn2484(m, b+3744, b+1296, b+1280, b+1264)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[57]))))
	aa = az * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	cH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[59])))
	if uint32(cH) <= uint32(A) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58]))) = A + aA
	cI = *(*int32)(unsafe.Add(a, _consts[60]))
	cJ = 72
	*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(A)>>4)))) = uint8(cJ)
	l = A
F:
	cL = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aB + l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aC = l + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aB+aC, int32(0), int32(32))
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fm
	Fn3768(m, l, 0, b+1248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(l)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bv
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fp
	Fn880(m, b+3744, l1, b+1232, b+1216)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = fq
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685952256447610880
	cN = base.B2i32(33030144 <= uint32(b+3776))
	if 33030144 <= uint32(b+3776) {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cO-(b+3776)) < 131073 {
		goto k
	}
	Fn1427(m, b+3776)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
k:
	g1 = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = g1
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bw
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fv
	Fn2484(m, b+3744, b+1200, b+1184, b+1168)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[57]))))
	ab = aD * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58])))
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59])))
	if uint32(cR) <= uint32(C) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))) = C + aE
	cS = *(*int32)(unsafe.Add(a, _consts[60]))
	cT = 72
	*(*uint8)(unsafe.Add(a, uint32(cS+int32(uint32(C)>>4)))) = uint8(cT)
	n = C
H:
	cV = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aF + n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 4
	aG = n + 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	base.MemoryFill(m, aF+aG, int32(0), int32(32))
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fx
	Fn3768(m, n, 0, b+1152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(n)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fA
	Fn880(m, b+3744, l1, b+1136, b+1120)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = 4684560549604753408
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4684612776407072768
	if 33030144 <= uint32(b+3776) {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cX-(b+3776)) < 131073 {
		goto l
	}
	Fn1427(m, b+3776)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
l:
	g2 = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = g2
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bz
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fF
	Fn2484(m, b+3744, b+1104, b+1088, b+1072)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[57]))))
	ac = aH * 12
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	if uint32(c0) <= uint32(E) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[58]))) = E + aI
	c1 = *(*int32)(unsafe.Add(a, _consts[60]))
	c2 = 72
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(E)>>4)))) = uint8(c2)
	o = E
J:
	c4 = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aJ + o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	aK = o + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, aJ+aK, int32(0), int32(32))
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fH
	Fn3768(m, o, 0, b+1056)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(o)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bA
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fK
	Fn880(m, b+3744, l1, b+1040, b+1024)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = 4684564397895450624
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685953081081331712
	c6 = base.B2i32(33030144 <= uint32(b+3776))
	if 33030144 <= uint32(b+3776) {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(c7-(b+3776)) < 131073 {
		goto m
	}
	Fn1427(m, b+3776)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
m:
	g3 = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = g3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bC
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fP
	Fn2484(m, b+3744, b+1008, b+992, b+976)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[57]))))
	ad = aL * 12
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	da = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[59])))
	if uint32(da) <= uint32(G) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58]))) = G + aM
	db = *(*int32)(unsafe.Add(a, _consts[60]))
	dc = 72
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(G)>>4)))) = uint8(dc)
	p = G
L:
	de = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aN + p
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aO = p + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aN+aO, int32(0), int32(32))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fR
	Fn3768(m, p, 0, b+960)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(p)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bD
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fU
	Fn880(m, b+3744, l1, b+944, b+928)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = 4684561099360567296
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685953630837145600
	if 33030144 <= uint32(b+3776) {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dg-(b+3776)) < 131073 {
		goto n
	}
	Fn1427(m, b+3776)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
n:
	g4 = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = g4
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bF
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fZ
	Fn2484(m, b+3744, b+912, b+896, b+880)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[57]))))
	ae = aP * 12
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	dj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	if uint32(dj) <= uint32(I) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58]))) = I + aQ
	dk = *(*int32)(unsafe.Add(a, _consts[60]))
	dl = 72
	*(*uint8)(unsafe.Add(a, uint32(dk+int32(uint32(I)>>4)))) = uint8(dl)
	q = I
N:
	dn = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aR + q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dn
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 4
	aS = q + 16
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	base.MemoryFill(m, aR+aS, int32(0), int32(32))
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f1
	Fn3768(m, q, 0, b+864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(q)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bG
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f4
	Fn880(m, b+3744, l1, b+848, b+832)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	f5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = f5
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685954180592959488
	dp = base.B2i32(33030144 <= uint32(b+3776))
	if 33030144 <= uint32(b+3776) {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dq-(b+3776)) < 131073 {
		goto o
	}
	Fn1427(m, b+3776)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
o:
	g6 = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = g6
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ga
	Fn2484(m, b+3744, b+816, b+800, b+784)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[57]))))
	af = aT * 12
	K = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[58])))
	dt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	if uint32(dt) <= uint32(K) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[58]))) = K + aU
	du = *(*int32)(unsafe.Add(a, _consts[60]))
	dv = 72
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(K)>>4)))) = uint8(dv)
	r = K
P:
	dx = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aV + r
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 4
	aW = r + 16
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	base.MemoryFill(m, aV+aW, int32(0), int32(32))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gc
	Fn3768(m, r, 0, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(r)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bI
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gf
	Fn880(m, b+3744, l1, b+752, b+736)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gg
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685955005226680320
	if 33030144 <= uint32(b+3776) {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dz-(b+3776)) < 131073 {
		goto p
	}
	Fn1427(m, b+3776)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
p:
	g8 = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = g8
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bJ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gl
	Fn2484(m, b+3744, b+720, b+704, b+688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[57]))))
	ag = aX * 12
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	if uint32(dC) <= uint32(N) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[58]))) = N + aY
	dD = *(*int32)(unsafe.Add(a, _consts[60]))
	dE = 72
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(N)>>4)))) = uint8(dE)
	s = N
R:
	dG = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aZ + s
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	a0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, aZ+a0, int32(0), int32(32))
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gn
	Fn3768(m, s, 0, b+672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(s)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gr
	Fn880(m, b+3744, l1, b+656, b+640)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685955829860401152
	dI = base.B2i32(33030144 <= uint32(b+3776))
	if 33030144 <= uint32(b+3776) {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dJ-(b+3776)) < 131073 {
		goto q
	}
	Fn1427(m, b+3776)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
q:
	ha = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = ha
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gx
	Fn2484(m, b+3744, b+624, b+608, b+592)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[57]))))
	ah = a1 * 12
	P = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	dM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	if uint32(dM) <= uint32(P) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58]))) = P + a2
	dN = *(*int32)(unsafe.Add(a, _consts[60]))
	dO = 72
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(P)>>4)))) = uint8(dO)
	t = P
T:
	dQ = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = a3 + t
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dQ
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	a4 = t + 16
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gz
	Fn3768(m, t, 0, b+576)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(t)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gC
	Fn880(m, b+3744, l1, b+560, b+544)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = gD
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 4685956654494121984
	if 33030144 <= uint32(b+3776) {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dS-(b+3776)) < 131073 {
		goto r
	}
	Fn1427(m, b+3776)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
r:
	hc = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = hc
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gI
	Fn2484(m, b+3744, b+528, b+512, b+496)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[57]))))
	ai = a5 * 12
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	dV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[59])))
	if uint32(dV) <= uint32(R) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58]))) = R + a6
	dW = *(*int32)(unsafe.Add(a, _consts[60]))
	dX = 72
	*(*uint8)(unsafe.Add(a, uint32(dW+int32(uint32(R)>>4)))) = uint8(dX)
	u = R
V:
	dZ = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = a7 + u
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	a8 = u + 16
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	base.MemoryFill(m, a7+a8, int32(0), int32(32))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gK
	Fn3768(m, u, 0, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(u)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gN
	Fn880(m, b+3744, l1, b+464, b+448)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d1 == 0 {
		goto W
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gP
X:
	m.G0 = b + 5824
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(l1)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(U)
	if U != 72 {
		goto Y
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(f)
Z:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	am = base.I32_trunc_sat_f64_u(bT)
	V = d + am
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(b2) <= uint32(g) {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(b3) <= uint32(g) {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+b4+g<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto aa
	}
	v = 1
	T = base.F64_reinterpret_i64(h)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	en = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = en
	Fn2480(m, b+1568, b+320)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ao = base.I32_wrap_i64(v)
	if ao != 72 {
		goto ab
	}
	ap = base.I32_trunc_sat_f64_u(T)
	W = d + ap
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if ca == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cb == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cc)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = i
e:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bi
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eu
	if base.I32_wrap_i64(bi) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ap)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ev
	Fn2157(m, b+1600, b+240, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
ad:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ex
v:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ez
	Fn2479(m, b+3776, b+224)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eB
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eD
	Fn2470(m, b+1584, b+208, b+192)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if eE != 1 {
		goto w
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if eF != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_add(gS, gT)
f:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eP
ae:
	bo = 4684025362319933440
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eR
	Fn1710(m, b+3776, b+112, b+96)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eT
	if uint32(ak) <= uint32(b+3776) {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(cl-(b+3776)) < 131073 {
		goto x
	}
	Fn1427(m, b+3776)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
x:
	gV = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = gV
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	Fn2484(m, b+3744, b+80, b+64, b+48)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[57]))))
	Y = ar * 12
	w = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58])))
	co = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	if uint32(co) <= uint32(w) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[58]))) = w + as
	cp = *(*int32)(unsafe.Add(a, _consts[60]))
	cq = 72
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(w)>>4)))) = uint8(cq)
	j = w
ag:
	cs = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	x = at + j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	au = j + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, at+au, int32(0), int32(32))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	Fn3768(m, j, 0, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(j)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	Fn880(m, b+3744, l1, b+16, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto y
ah:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d7
	b0 = Fn3800(m, b+1424, b+1408)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != -1 {
		goto B
	}
	goto h
z:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d3
	Fn2465(m, b+3776, b+1440)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = bR
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bb
	if ba != bb {
		goto ah
	}
	bS = bR
	goto A
c:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	v = em
	T = gR
	goto u
Y:
	if U&127 != 67 {
		goto ai
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eh
	Fn1679(m, b+3776, b+400, b+384)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
s:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aj
	}
	al = 0
ak:
	g = al
	goto Z
aj:
	al = -1
	goto ak
t:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ed
	Fn2471(m, b+3776, b+368, b+352)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(am)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d9
	Fn2157(m, b+3776, b+336, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto c
aa:
	if h&4398046511104 == 0 {
		goto al
	}
	an = b + 3776
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	aj = d8
	bU = gQ
am:
	if base.I32_wrap_i64(aj) != 0 {
		v = aj
		T = bU
		goto u
	}
	goto b
al:
	aj = int64(uint64(h)>>43) & 255
	bU = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto am
ai:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = el
	Fn2471(m, b+3776, b+432, b+416)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
d:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = bh
	goto e
ab:
	if ao&-129 != 67 {
		goto an
	}
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bd
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ep
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn1679(m, b+1616, b+272, b+256)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto v
ac:
	if i&4398046511104 != 0 {
		aq = b + 3776
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
an:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bf
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bg
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bg
	Fn2471(m, b+3776, b+304, b+288)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = et
	goto v
w:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eJ
	Fn1974(m, b+1632, b+176, b+160)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if X < 6 {
		goto f
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gU) == 0) != 0 {
		goto f
	}
	if X|128 == 195 {
		goto f
	}
	bm = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bn
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	Fn1765(m, b+3776, b+144, b+128)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eN
	goto ae
af:
	cr = Fn3696(m, as, 72)
	a = m.M
	j = cr
	goto ag
C:
	cB = Fn3696(m, aw, 72)
	a = m.M
	k = cB
	goto D
E:
	cK = Fn3696(m, aA, 72)
	a = m.M
	l = cK
	goto F
G:
	cU = Fn3696(m, aE, 72)
	a = m.M
	n = cU
	goto H
I:
	c3 = Fn3696(m, aI, 72)
	a = m.M
	o = c3
	goto J
K:
	dd = Fn3696(m, aM, 72)
	a = m.M
	p = dd
	goto L
M:
	dm = Fn3696(m, aQ, 72)
	a = m.M
	q = dm
	goto N
O:
	dw = Fn3696(m, aU, 72)
	a = m.M
	r = dw
	goto P
Q:
	dF = Fn3696(m, aY, 72)
	a = m.M
	s = dF
	goto R
S:
	dP = Fn3696(m, a2, 72)
	a = m.M
	t = dP
	goto T
U:
	dY = Fn3696(m, a6, 72)
	a = m.M
	u = dY
	goto V
W:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	goto X
}
func Fn1008(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a8, a, a9, ba, bb, bc, K, bd, be, bf, bg, r, i, bh, bi, bj int32
	var bk, bl, bm, L, l, N, x, bn, bo, bp, O, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, P, n, Q, y int32
	var bW, bX, bY, R, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, S, cf, cg, T, ch, U, ci, V, cj, ck, cl, z int32
	var cm, cn, W, co, cp, cq, k, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var c, cO, cP, cQ, cR, cS, cT, cU, cV, X, Y, cW, cX, Z, aa, ab int64
	var ac, ad, ae, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, o, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, af, ag int64
	var do, ah, dp, dq, dr, ai, aj, ak, al, ds, dt, s, du, dv, dw, am int64
	var an, ao, dx, dy, ap, dz, dA, dB, aq, dC, dD, dE, dF, ar, as, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, p, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, at, au, d6, av, d7, d8 int64
	var d9, aw, ax, A, ay, ea, eb, ec, ed, ee, ef, eg, az, aA, eh, ei int64
	var aB, aC, ej, B, ek, el, em, en, C, eo, ep, eq, er, es, D, aD int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, E, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, aE, eL, eM, eN, eO, eP, aF, eQ, eR, eS, eT, eU, aG int64
	var eV, eW, eX, aH, eY, eZ, e0, e1, e2, e3, e4, aI, e5, e6, e7, e8 int64
	var e9, t, fa, fb, fc, fd, aJ, aK, F, fe, ff, fg, fh, fi, fj, fk int64
	var aL, aM, G, aN, fl, fm, fn, fo int64
	var aO, H, aP, d, e, fp, fq, fr, fs, aQ, aR, aS, aT, aU, aV, aW float64
	var aX, q, g, ft, fu, fv, fw, fx, fy, aY, aZ, a0, a1, fz, fA, fB float64
	var fC, fD, fE, fF, I, fG, a2, u, fH, fI, a3, fJ, a4, fK, v, f float64
	var h, J, fL, w, fM, a5, a6, a7 float64
	_, _, _ = bh, bi, cf
	a8 = m.G0
	a = a8 - 3568
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[7]))
	if uint32(a9-(a+1504)) < 131073 {
		goto n
	}
	Fn1427(m, a+1504)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	cO = *(*int64)(unsafe.Add(b, _consts[16]))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cO
	cP = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cP
	Fn3806(m, a+1488, a+1088, 92344, 1515680)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cR
	Fn3806(m, a+1472, a+1072, 209864, 1515752)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(a)+1480))
	if K != 33 {
		goto K
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cT
	Fn1896(m, a+1168, a+1056)
	b = m.M
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cV
	bd = Fn3786(m, a+1040, 26696, 8)
	b = m.M
	H = base.F64_convert_i32_s(bd)
L:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = H
	if base.F64_eq(H, float64(0)) != 0 {
		goto o
	}
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = X
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = Y
	cW = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cW
	cX = *(*int64)(unsafe.Add(b, _consts[16]))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cX
	Fn3806(m, a+1392, a+1024, 92344, 1515824)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = Z
	Fn3806(m, a+1360, a+1008, 209864, 1515896)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = 4683243884430491648
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ad
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cZ
	Fn2464(m, a+1408, a+992, a+976, a+960)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	i = *(*int32)(unsafe.Add(b, uint32(a)+1416))
	bh = base.B2i32(i != 72)
	bi = base.B2i32(i&-129 != 67)
	aP = float64(0)
	d = aP
	e = aP
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = d
	if i != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	fp = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	bj = *(*int32)(unsafe.Add(b, uint32(r+base.I32_trunc_sat_f64_u(fp))))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(bj)
O:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if c2 != 1 {
		goto p
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if c3 != 1 {
		goto p
	}
	fq = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	fr = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.F64_lt(fq, fr) != 0 {
		goto q
	}
	J = e
r:
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = 0
	aI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aI
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if e5 != aI {
		goto P
	}
	fL = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.F64_gt(fL, float64(0)) != 0 {
		goto s
	}
o:
	fc = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fc
	fd = *(*int64)(unsafe.Add(b, _consts[16]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fd
	Fn3806(m, a+3552, a+96, 202720, 1516616)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aJ
	Fn3806(m, a+3552, a+80, 209952, 1516688)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = F
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fe
	if 1 < uint64(F+-1) {
		goto Q
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1472))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = 4617315517961601024
R:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(l0))) = fo
S:
	m.G0 = a + 3568
	return
a:
	return
K:
	if K == 6 {
		goto T
	}
	aO = float64(0)
U:
	H = aO
	goto L
T:
	aO = float64(1)
	goto U
N:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c1
	Fn2465(m, a+1376, a+944)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto O
q:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = d
	if i != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	l = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(l) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(l)) != 0 {
		goto u
	}
	fs = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	N = base.I32_trunc_sat_f64_u(fs)
	x = r + N
	bn = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(bn) <= uint32(l) {
		goto e
	}
	bo = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bo) <= uint32(l) {
		goto e
	}
	bp = *(*int32)(unsafe.Add(b, uint32(x)+4))
	o = *(*int64)(unsafe.Add(b, uint32(r+bp+l<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = o
f:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ag
	do = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = do
	if base.I32_wrap_i64(ag) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = base.F64_convert_i32_u(N)
	ah = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ah
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dp
	Fn2157(m, a+1312, a+800, l)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
Y:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dr
g:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ai
	Fn3806(m, a+3552, a+784, 209888, 1515968)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ak
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dt
	Fn3806(m, a+3552, a+768, 209904, 1516040)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = s
	du = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dw
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	Fn3806(m, a+3552, a+752, 196712, 1516112)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(ao+-1) {
		goto Z
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto v
	}
	f = d
	h = e
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = f
	d = base.F64_add(f, float64(1))
	e = h
	goto M
p:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c7
	bl = Fn3800(m, a+928, a+912)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != -1 {
		J = e
		goto r
	}
	goto q
e:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = af
	goto f
V:
	if i&-129 != 67 {
		goto aa
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = df
	Fn1679(m, a+3552, a+864, a+848)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dh
	goto g
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ab
	}
	L = 0
ac:
	l = L
	goto W
ab:
	L = -1
	goto ac
u:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = db
	Fn2471(m, a+1344, a+832, a+816)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
X:
	if o&4398046511104 != 0 {
		O = a + 3552
		*(*int64)(unsafe.Add(b, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
aa:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = dl
	Fn2471(m, a+3552, a+896, a+880)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dn
	goto g
v:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(ap+-1) {
		goto ad
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto w
	}
	f = d
	h = e
	goto b
Z:
	if ao == 0 {
		f = d
		h = e
		goto b
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dy
	bx = Fn3680(m, a+736)
	b = m.M
	if bx == 0 {
		f = d
		h = e
		goto b
	}
	goto v
w:
	if s&-129 != 67 {
		goto x
	}
	j = base.I32_trunc_sat_f64_u(aQ)
	bz = *(*int32)(unsafe.Add(b, _consts[73]))
	if bz != j {
		goto ae
	}
	bA = 0
	*(*int32)(unsafe.Add(b, _consts[74])) = bA
ae:
	bB = *(*int32)(unsafe.Add(b, _consts[75]))
	if bB != j {
		goto af
	}
	bC = 0
	*(*int32)(unsafe.Add(b, _consts[76])) = bC
af:
	bD = *(*int32)(unsafe.Add(b, _consts[77]))
	if bD != j {
		goto ag
	}
	bE = 0
	*(*int32)(unsafe.Add(b, _consts[78])) = bE
ag:
	bF = *(*int32)(unsafe.Add(b, _consts[79]))
	if bF != j {
		goto ah
	}
	bG = 0
	*(*int32)(unsafe.Add(b, _consts[80])) = bG
ah:
	bH = *(*int32)(unsafe.Add(b, _consts[81]))
	if bH != j {
		goto ai
	}
	bI = 0
	*(*int32)(unsafe.Add(b, _consts[82])) = bI
ai:
	bJ = *(*int32)(unsafe.Add(b, _consts[83]))
	if bJ != j {
		goto aj
	}
	bK = 0
	*(*int32)(unsafe.Add(b, _consts[84])) = bK
aj:
	bL = *(*int32)(unsafe.Add(b, _consts[85]))
	if bL != j {
		goto ak
	}
	bM = 0
	*(*int32)(unsafe.Add(b, _consts[86])) = bM
ak:
	bN = *(*int32)(unsafe.Add(b, _consts[87]))
	if bN != j {
		goto x
	}
	bO = 0
	*(*int32)(unsafe.Add(b, _consts[88])) = bO
x:
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = s
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dB
	Fn1007(m, a+3552, a+704)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	if 1 < uint64(aq+-1) {
		goto al
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto y
	}
	f = d
	h = e
	goto b
ad:
	if ap == 0 {
		f = d
		h = e
		goto b
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dA
	by = Fn3680(m, a+720)
	b = m.M
	if by == 0 {
		f = d
		h = e
		goto b
	}
	goto w
y:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dF
	Fn3806(m, a+3552, a+672, 209936, 1516184)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ar
	aX = d
	q = float64(0)
am:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	g = base.F64_add(aX, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = g
	if i != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 1
	ft = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	bS = *(*int32)(unsafe.Add(b, uint32(r+base.I32_trunc_sat_f64_u(ft))))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(bS)
ao:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if dK != 1 {
		goto z
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if dL != 1 {
		goto z
	}
	fu = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	fv = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.F64_lt(fu, fv) != 0 {
		goto A
	}
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = q
	aE = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aE
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if eL != aE {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = 1
	fH = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_add(q, fH)
	z = a + 1344
B:
	fI = *(*float64)(unsafe.Add(b, uint32(z)))
	a3 = base.F64_mul(fI, float64(8))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = a3
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	Fn3806(m, a+3552, a+192, 196712, 1516544)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aG
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eV
	if aG == 1 {
		W = a + 1248
		goto aq
	}
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eX
	Fn1523(m, a+3552, a+176)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	W = a + 3552
aq:
	fJ = *(*float64)(unsafe.Add(b, uint32(W)))
	a4 = base.F64_div(a3, base.F64_div(fJ, float64(1000)))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = a4
	aH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aH
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if eY != aH {
		goto ar
	}
	fK = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_add(a4, fK)
as:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 1
	v = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = v
	if base.F64_gt(v, float64(10)) != 0 {
		J = v
		goto r
	}
	f = base.F64_add(g, float64(-1))
	h = v
	goto b
al:
	if aq == 0 {
		f = d
		h = e
		goto b
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dD
	bQ = Fn3680(m, a+688)
	b = m.M
	if bQ == 0 {
		f = d
		h = e
		goto b
	}
	goto y
an:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dH
	Fn2465(m, a+3552, a+656)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dJ
	goto ao
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = g
	if i != 72 {
		goto at
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto C
	}
	n = base.I32_trunc_sat_f64_u(g)
au:
	if 2147483646 < uint32(n) {
		goto D
	}
	if base.F64_ne(g, base.F64_convert_i32_u(n)) != 0 {
		goto D
	}
	fw = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	Q = base.I32_trunc_sat_f64_u(fw)
	y = r + Q
	bW = *(*int32)(unsafe.Add(b, uint32(y)))
	if uint32(bW) <= uint32(n) {
		goto i
	}
	bX = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bX) <= uint32(n) {
		goto i
	}
	bY = *(*int32)(unsafe.Add(b, uint32(y)+4))
	p = *(*int64)(unsafe.Add(b, uint32(r+bY+n<<3)))
	if p == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(p) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = p
j:
	au = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = au
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d6
	if base.I32_wrap_i64(au) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(Q)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = av
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d7
	Fn2157(m, a+1232, a+512, n)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
aw:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d9
k:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aw
	Fn3806(m, a+3552, a+496, 95400, 1516256)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = A
	ay = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = A
	if A != 1 {
		goto E
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if ea != 1 {
		goto E
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	if base.F64_gt(fx, fy) != 0 {
		goto h
	}
ax:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eg
	Fn3806(m, a+3552, a+448, 209888, 1516328)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = az
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ei
	Fn3806(m, a+3552, a+432, 209904, 1516400)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aC
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ej
	B = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = B
	if 1 < uint64(B+-1) {
		goto ay
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto F
	}
l:
	C = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = C
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = eo
	if 1 < uint64(C+-1) {
		goto az
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto G
	}
	u = q
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = g
	aX = g
	q = u
	goto am
z:
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dP
	bU = Fn3800(m, a+640, a+624)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != -1 {
		goto h
	}
	goto A
i:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = at
	goto j
at:
	if i&-129 != 67 {
		goto aA
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dX
	Fn1679(m, a+3552, a+576, a+560)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = dZ
	goto k
C:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aB
	}
	P = 0
aC:
	n = P
	goto au
aB:
	P = -1
	goto aC
D:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dT
	Fn2471(m, a+1248, a+544, a+528)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto k
av:
	if p&4398046511104 != 0 {
		R = a + 3552
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
aA:
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d3
	Fn2471(m, a+3552, a+608, a+592)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = d5
	goto k
E:
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ee
	b4 = Fn3800(m, a+480, a+464)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 1 {
		goto h
	}
	goto ax
F:
	em = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = en
	Fn1007(m, a+1312, a+400)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto l
ay:
	if B == 0 {
		goto l
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = el
	b8 = Fn3680(m, a+416)
	b = m.M
	if b8 == 0 {
		goto l
	}
	goto F
G:
	er = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = es
	Fn3806(m, a+3552, a+368, 209936, 1516472)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = D
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = D
	et = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	fz = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if D != 1 {
		goto H
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if eu != 1 {
		goto H
	}
	fA = *(*float64)(unsafe.Add(b, uint32(a)+1232))
	fB = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	if base.F64_lt(fA, fB) == 0 {
		goto I
	}
	I = float64(1)
J:
	if et == 1 {
		a2 = fz
		goto aD
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eK
	Fn1523(m, a+3552, a+256)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fG = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	a2 = fG
aD:
	u = base.F64_add(base.F64_mul(a2, I), q)
	goto m
az:
	if C == 0 {
		u = q
		goto m
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eq
	ca = Fn3680(m, a+384)
	b = m.M
	if ca == 0 {
		u = q
		goto m
	}
	goto G
I:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if ez == 1 {
		S = a + 1280
		goto aE
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eB
	Fn1523(m, a+3552, a+320)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	S = a + 3552
aE:
	fC = *(*float64)(unsafe.Add(b, uint32(S)))
	E = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	cf = base.B2i32(E == 1)
	if E == 1 {
		T = a + 1216
		goto aF
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eD
	Fn1523(m, a+1104, a+304)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	T = a + 1104
aF:
	fD = *(*float64)(unsafe.Add(b, uint32(T)))
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if eE == 1 {
		U = a + 1264
		goto aG
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eG
	Fn1523(m, a+3552, a+288)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	U = a + 3552
aG:
	fE = *(*float64)(unsafe.Add(b, uint32(U)))
	if E == 1 {
		V = a + 1216
		goto aH
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eI
	Fn1523(m, a+1104, a+272)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	V = a + 1104
aH:
	fF = *(*float64)(unsafe.Add(b, uint32(V)))
	I = base.F64_div(base.F64_sub(fC, fD), base.F64_sub(fE, fF))
	goto J
H:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ey
	cc = Fn3800(m, a+352, a+336)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != -1 {
		goto I
	}
	I = float64(1)
	goto J
ap:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eP
	Fn1974(m, a+3552, a+240, a+224)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aF
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eQ
	if aF == 1 {
		z = a + 1344
		goto B
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eS
	Fn1523(m, a+3552, a+208)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	z = a + 3552
	goto B
ar:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e2
	Fn1593(m, a+3552, a+160, a+144)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e4
	goto as
s:
	w = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	t = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if t&-129 != 67 {
		goto aI
	}
	k = base.I32_trunc_sat_f64_u(w)
	cr = *(*int32)(unsafe.Add(b, _consts[73]))
	if cr != k {
		goto aJ
	}
	cs = 0
	*(*int32)(unsafe.Add(b, _consts[74])) = cs
aJ:
	ct = *(*int32)(unsafe.Add(b, _consts[75]))
	if ct != k {
		goto aK
	}
	cu = 0
	*(*int32)(unsafe.Add(b, _consts[76])) = cu
aK:
	cv = *(*int32)(unsafe.Add(b, _consts[77]))
	if cv != k {
		goto aL
	}
	cw = 0
	*(*int32)(unsafe.Add(b, _consts[78])) = cw
aL:
	cx = *(*int32)(unsafe.Add(b, _consts[79]))
	if cx != k {
		goto aM
	}
	cy = 0
	*(*int32)(unsafe.Add(b, _consts[80])) = cy
aM:
	cz = *(*int32)(unsafe.Add(b, _consts[81]))
	if cz != k {
		goto aN
	}
	cA = 0
	*(*int32)(unsafe.Add(b, _consts[82])) = cA
aN:
	cB = *(*int32)(unsafe.Add(b, _consts[83]))
	if cB != k {
		goto aO
	}
	cC = 0
	*(*int32)(unsafe.Add(b, _consts[84])) = cC
aO:
	cD = *(*int32)(unsafe.Add(b, _consts[85]))
	if cD != k {
		goto aP
	}
	cE = 0
	*(*int32)(unsafe.Add(b, _consts[86])) = cE
aP:
	cF = *(*int32)(unsafe.Add(b, _consts[87]))
	if cF != k {
		goto aQ
	}
	cG = 0
	*(*int32)(unsafe.Add(b, _consts[88])) = cG
aQ:
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = w
aR:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a))) = fb
	Fn1523(m, a+3552, a)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fM = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	a5 = fM
aS:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_div(base.F64_div(a5, J), float64(1e+06))
	goto S
P:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e9
	cp = Fn3800(m, a+128, a+112)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != -1 {
		goto o
	}
	goto s
aI:
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	if t == 1 {
		a5 = w
		goto aS
	}
	goto aR
c:
	fh = *(*int64)(unsafe.Add(b, _consts[16]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fh
	fi = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fi
	Fn3806(m, a+1456, a+48, 202720, 1516760)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = fk
	Fn3806(m, a+3552, a+32, 209952, 1516832)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aL
	Fn3806(m, a+3552, a+16, 209968, 1516904)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = G
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aN
	if base.I32_wrap_i64(G) != 1 {
		goto d
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fm
	goto R
Q:
	if F == 0 {
		goto d
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fg
	cK = Fn3680(m, a+64)
	b = m.M
	if cK == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var df, b, dg, dh, di, dj, ap, d, z, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, aq, ar, dw, dx, as, dy, A, at, au, dz, av int32
	var dA, B, aw, ax, dB, ay, dC, C, az, aA, dD, aB, dE, D, aC, aD int32
	var dF, aE, dG, E, aF, aG, dH, dI, dJ, dK, aH, aI, dL, dM, aJ, dN int32
	var F, aK, aL, dO, aM, dP, G, aN, aO, dQ, aP, dR, H, aQ, aR, dS int32
	var aS, dT, I, aT, aU, dU, aV, dV, J, aW, aX, dW, aY, dX, K, aZ int32
	var a0, dY, dZ, d0, d1, a1, a2, a3, L, w, d2, d3, d4, e, x, a4 int32
	var d5, d6, d7, d8, d9, a5, a6, ea, eb, a7, ec, N, a8, a9, ed, ba int32
	var ee, O, bb, bc, ef, bd, eg, P, be, bf, eh, bg, ei, Q, bh, bi int32
	var ej, bj, ek, R, bk, bl, el int32
	var c, bm, bn, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, bo, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, bp, eQ, eR, bq, br, eS, eT, bs, bt, eU, eV, eW, eX, bu int64
	var bv, eY, eZ, S, bw, bx, by, bz, bA, T, bB, bC, bD, bE, bF, U int64
	var bG, bH, bI, bJ, V, bK, bL, bM, W, bN, bO, bP, X, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, bQ, bR, fa, fb, bS, fc, bT, bU, bV int64
	var fd, fe, Y, bW, bX, bY, bZ, b0, Z, b1, b2, b3, b4, b5, aa, b6 int64
	var b7, b8, b9, ab, ca, cb, cc, cd, ac, ce, cf, cg, ad, ch, ci, cj int64
	var ae, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, ck, fp, fq, cl, fr int64
	var fs, ft, fu, fv, cm, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, cn, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, co, cp, fY, fZ, cq, f0, f1, cr, f2, f3, f4, cs, ct, cu int64
	var f5, f6, cv, cw, cx, cy, cz, cA, cB, af, cC, cD, cE, cF, ag, cG int64
	var cH, cI, cJ, cK, ah, cL, cM, cN, ai, cO, cP, cQ, aj, f7, f8, f9 int64
	var ga, gb, gc, cR int64
	var gd, ak, cS, ge, gf, cT, cU, cV, cW, f, cX, cY, y, g, h, i float64
	var cZ, c0, j, k, c1, c2, al, l, n, o, p, c3, c4, q, c5, c6 float64
	var am, gg, gh, c7, c8, an, gi, c9, da, db, ao, r, s, t, dc, dd float64
	var de, u, v float64
	df = m.G0
	b = df - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(dg-(b+1280)) < 131073 {
		goto u
	}
	Fn1427(m, b+1280)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
u:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	di = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if di != 7 {
		goto ao
	}
	gd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(gd) == 0 {
		goto ap
	}
ao:
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bm
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bn
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	es = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = et
	Fn1099(m, b+3328, l1, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
b:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	m.G0 = b + 3344
	return
a:
	return
ap:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ap + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3008)))
	ak = *(*float64)(unsafe.Add(a, uint32(d)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto aq
	}
	cS = float64(0)
	if base.F64_gt(ak, cS)|base.F64_lt(ak, cS) != 1 {
		goto b
	}
ar:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ew != 1 {
		goto v
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ex != 1 {
		goto v
	}
	ge = *(*float64)(unsafe.Add(a, uint32(l3)))
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_le(ge, gf) == 0 {
		goto w
	}
	goto b
aq:
	if z&255 == 0 {
		goto b
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ev
	dk = Fn3680(m, b+704)
	a = m.M
	if dk == 0 {
		goto b
	}
	goto ar
w:
	bo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bo+-1) {
		goto as
	}
	cT = *(*float64)(unsafe.Add(a, uint32(l6)))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto x
	}
y:
	c9 = base.F64_convert_i32_u(l1)
	fW = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fW
	fX = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fX
	Fn3806(m, b+1264, b+96, 84560, 1319840)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	Fn3806(m, b+1232, b+80, 135360, 1319912)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fZ
	cq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cq+-1) {
		goto at
	}
	da = *(*float64)(unsafe.Add(a, uint32(l5)))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) != 1 {
		goto c
	}
	ao = float64(176040)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ao
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = c9
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f4
	cs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cr
	r = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cs
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cu+-1) {
		goto au
	}
	dc = *(*float64)(unsafe.Add(a, uint32(l5)))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) != 1 {
		goto d
	}
av:
	cv = -536561674270112
	de = float64(84576)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = de
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	u = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	cy = cx + -1
	if 3 < uint64(cy) {
		goto e
	}
	switch base.I32_wrap_i64(cy) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ax
	}
	cz = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(cz) {
		goto ay
	}
	cA = cz
az:
	af = cA
A:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	cC = ct + -1
	if 3 < uint64(cC) {
		goto f
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aA
	}
	cD = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(cD) {
		goto aB
	}
	cE = cD
aC:
	ag = cE
B:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	v = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	cH = cG + -1
	if 3 < uint64(cH) {
		goto g
	}
	switch base.I32_wrap_i64(cH) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aD
	}
	cI = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cI) {
		goto aE
	}
	cJ = cI
aF:
	ah = cJ
C:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	switch a5 + -1 {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	}
aI:
	ai = base.I64_extend_i32_u(a5)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
D:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	switch a6 + -1 {
	case 0:
		goto aJ
	default:
	case 3:
		goto aK
	}
aL:
	aj = base.I64_extend_i32_u(a6)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aj
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gc
	Fn2513(m, b+3328, b+32, b+16, b, 6, b+800)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
v:
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eB
	dl = Fn3800(m, b+688, b+672)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl < 1 {
		goto b
	}
	goto w
x:
	eE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eH
	Fn3806(m, b+1248, b+640, 145608, 1319408)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eJ
	eK = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eK
	eL = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eL
	Fn3806(m, b+1216, b+624, 84560, 1319480)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eN
	Fn3806(m, b+1200, b+608, 135360, 1319552)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if dr != 6 {
		goto aM
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eP
	Fn1927(m, b+1024, b+480)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(bp+-1) {
		goto aN
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto F
	}
G:
	fl = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fl
	fm = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fm
	Fn3806(m, b+1168, b+336, 84560, 1319768)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fo
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ck+-1) {
		goto aO
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) != 1 {
		goto h
	}
	am = float64(176040)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = am
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cl
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ft
	fu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	gg = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	gh = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fv
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = gh
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cm+-1) {
		goto aP
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) != 1 {
		goto i
	}
	an = float64(84576)
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = an
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	a2 = 72
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[57]))))
	L = a1 * 12
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58])))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59])))
	if uint32(d2) <= uint32(w) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[58]))) = w + a3
	d3 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(w)>>4)))) = uint8(a2)
	e = w
aR:
	x = ap + e
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e + 16
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fz
	Fn3768(m, e, a4, b+288)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fB
	Fn3768(m, e, 1, b+272)
	a = m.M
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fD
	Fn3768(m, e, 2, b+256)
	a = m.M
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fF
	Fn3768(m, e, 3, b+240)
	a = m.M
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fH
	Fn3768(m, e, 4, b+224)
	a = m.M
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fJ
	Fn3768(m, e, 5, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = base.F64_convert_i32_u(e)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cn
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fO
	Fn1776(m, b+3328, b+192, b+176, b+160)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
aS:
	gi = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fP
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = gi
aT:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fV
	Fn2464(m, b+3328, b+144, b+128, b+112)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
as:
	if bo == 0 {
		goto y
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eD
	dn = Fn3680(m, b+656)
	a = m.M
	if dn == 0 {
		goto y
	}
	goto x
aM:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e7
	Fn3806(m, b+1104, b+592, 86128, 1685168)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e8
	e9 = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e9
	Fn3806(m, b+1088, b+576, 84560, 1685240)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	k = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bR+-1) {
		goto aU
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) != 1 {
		goto j
	}
	al = float64(176040)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = al
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bS
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fc
	l = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	n = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bV+-1) {
		goto aV
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto k
	}
	Y = -536561674270112
K:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bX = bQ + -1
	if 3 < uint64(bX) {
		goto l
	}
	switch base.I32_wrap_i64(bX) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aW
	}
	bY = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bY) {
		goto aX
	}
	bZ = bY
aY:
	Z = bZ
L:
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Z
	q = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto m
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aZ
	}
	b3 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(b3) {
		goto a0
	}
	b4 = b3
a1:
	aa = b4
M:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	b6 = bU + -1
	if 3 < uint64(b6) {
		goto n
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto a2
	}
	b7 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(b7) {
		goto a3
	}
	b8 = b7
a4:
	ab = b8
N:
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ab
	ca = bT + -1
	if 3 < uint64(ca) {
		goto o
	}
	switch base.I32_wrap_i64(ca) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto a5
	}
	cb = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cb) {
		goto a6
	}
	cc = cb
a7:
	ac = cc
O:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ac
	switch aI + -1 {
	case 0:
		goto a8
	default:
	case 3:
		goto a9
	}
ba:
	ad = base.I64_extend_i32_u(aI)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
P:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	switch aH + -1 {
	case 0:
		goto bb
	default:
	case 3:
		goto bc
	}
bd:
	ae = base.I64_extend_i32_u(aH)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fk
	Fn2513(m, b+1184, b+528, b+512, b+496, 7, b+864)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aT
F:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bq
	Fn3806(m, b+1152, b+448, 86128, 1319624)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eS
	eT = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eT
	Fn3806(m, b+1120, b+432, 84560, 1319696)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	f = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bt+-1) {
		goto be
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l5)))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) != 1 {
		goto p
	}
	y = float64(176040)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = y
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 195
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = *(*float64)(unsafe.Add(a, uint32(d)+3128))
	i = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3136)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bv+-1) {
		goto bf
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) != 1 {
		goto q
	}
	S = -536561674270112
S:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bw
	bx = bs + -1
	if 3 < uint64(bx) {
		goto r
	}
	switch base.I32_wrap_i64(bx) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bg
	}
	by = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(by) {
		goto bh
	}
	bz = by
bi:
	T = bz
T:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -536561674354688
	j = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto s
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bj
	}
	bD = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bD) {
		goto bk
	}
	bE = bD
bl:
	U = bE
U:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	bG = bu + -1
	if 3 < uint64(bG) {
		goto t
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bm
	}
	bH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bH) {
		goto bn
	}
	bI = bH
bo:
	V = bI
V:
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = V
	switch ar + -1 {
	case 0:
		goto bp
	default:
	case 3:
		goto bq
	}
br:
	W = base.I64_extend_i32_u(ar)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
W:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W
	switch aq + -1 {
	case 0:
		goto bs
	default:
	case 3:
		goto bt
	}
bu:
	X = base.I64_extend_i32_u(aq)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
X:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = X
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e5
	Fn2513(m, b+3328, b+384, b+368, b+352, 7, b+952)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto aS
aN:
	if bp == 0 {
		goto G
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eR
	ds = Fn3680(m, b+464)
	a = m.M
	if ds == 0 {
		goto G
	}
	goto F
p:
	y = float64(176080)
	goto R
be:
	if bt == 0 {
		goto p
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eV
	dv = Fn3680(m, b+416)
	a = m.M
	if dv == 0 {
		goto p
	}
	y = float64(176040)
	goto R
q:
	S = -536561674195656
	goto S
bf:
	if bv == 0 {
		goto q
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eZ
	dw = Fn3680(m, b+400)
	a = m.M
	if dw == 0 {
		goto q
	}
	S = -536561674270112
	goto S
r:
	T = bs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto T
bg:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto r
	}
bv:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bw:
	T = base.I64_extend_i32_u(au) | -2212217395085312
	goto T
bh:
	bz = 9221120237041090560
	goto bi
Y:
	dx = 0
	as = Fn3674(m, dx, 4)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	A = as + dy
	bA = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(A))) = base.F64_lt(f, float64(0))
	if uint64(bA) < 4294967296 {
		goto bx
	}
	at = 2
by:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = at
	au = as
	goto bw
bx:
	at = 1
	goto by
s:
	U = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto U
bj:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto s
	}
bz:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	ax = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bA:
	U = base.I64_extend_i32_u(ax) | -2212217395085312
	goto U
bk:
	bE = 9221120237041090560
	goto bl
Z:
	dz = 0
	av = Fn3674(m, dz, 4)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	B = av + dA
	bF = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(B))) = base.F64_lt(j, float64(0))
	if uint64(bF) < 4294967296 {
		goto bB
	}
	aw = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aw
	ax = av
	goto bA
bB:
	aw = 1
	goto bC
t:
	V = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto V
bm:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto t
	}
bD:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	aA = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bE:
	V = base.I64_extend_i32_u(aA) | -2212217395085312
	goto V
bn:
	bI = 9221120237041090560
	goto bo
aa:
	dB = 0
	ay = Fn3674(m, dB, 4)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ay + dC
	bJ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(C))) = base.F64_lt(g, float64(0))
	if uint64(bJ) < 4294967296 {
		goto bF
	}
	az = 2
bG:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = az
	aA = ay
	goto bE
bF:
	az = 1
	goto bG
bq:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto br
	}
bH:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	aD = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bI:
	W = base.I64_extend_i32_u(aD) | -2212217395085312
	goto W
bp:
	bK = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bK) {
		goto bJ
	}
	bL = bK
bK:
	W = bL
	goto W
bJ:
	bL = 9221120237041090560
	goto bK
ab:
	dD = 0
	aB = Fn3674(m, dD, 4)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aB + dE
	bM = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(D))) = base.F64_lt(i, float64(0))
	if uint64(bM) < 4294967296 {
		goto bL
	}
	aC = 2
bM:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	aD = aB
	goto bI
bL:
	aC = 1
	goto bM
bt:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bN
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto bu
	}
bN:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	aG = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bO:
	X = base.I64_extend_i32_u(aG) | -2212217395085312
	goto X
bs:
	bN = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bN) {
		goto bP
	}
	bO = bN
bQ:
	X = bO
	goto X
bP:
	bO = 9221120237041090560
	goto bQ
ac:
	dF = 0
	aE = Fn3674(m, dF, 4)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	E = aE + dG
	bP = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(E))) = base.F64_lt(h, float64(0))
	if uint64(bP) < 4294967296 {
		goto bR
	}
	aF = 2
bS:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aF
	aG = aE
	goto bO
bR:
	aF = 1
	goto bS
j:
	al = float64(176080)
	goto J
aU:
	if bR == 0 {
		goto j
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fb
	dK = Fn3680(m, b+560)
	a = m.M
	if dK == 0 {
		goto j
	}
	al = float64(176040)
	goto J
k:
	Y = -536561674195656
	goto K
aV:
	if bV == 0 {
		goto k
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fe
	dL = Fn3680(m, b+544)
	a = m.M
	if dL == 0 {
		goto k
	}
	Y = -536561674270112
	goto K
l:
	Z = bQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto L
aW:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto l
	}
bT:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bU:
	Z = base.I64_extend_i32_u(aL) | -2212217395085312
	goto L
aX:
	bZ = 9221120237041090560
	goto aY
ad:
	dM = 0
	aJ = Fn3674(m, dM, 4)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aJ + dN
	b0 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(k, float64(0))
	if uint64(b0) < 4294967296 {
		goto bV
	}
	aK = 2
bW:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK
	aL = aJ
	goto bU
bV:
	aK = 1
	goto bW
m:
	aa = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto M
aZ:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
bX:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto ae
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto ae
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bY:
	aa = base.I64_extend_i32_u(aO) | -2212217395085312
	goto M
a0:
	b4 = 9221120237041090560
	goto a1
ae:
	dO = 0
	aM = Fn3674(m, dO, 4)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aM + dP
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(q, float64(0))
	if uint64(b5) < 4294967296 {
		goto bZ
	}
	aN = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aN
	aO = aM
	goto bY
bZ:
	aN = 1
	goto b0
n:
	ab = bU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto N
a2:
	if base.F64_ge(p, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto n
	}
b1:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto af
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto af
	}
	aR = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
b2:
	ab = base.I64_extend_i32_u(aR) | -2212217395085312
	goto N
a3:
	b8 = 9221120237041090560
	goto a4
af:
	dQ = 0
	aP = Fn3674(m, dQ, 4)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aP + dR
	b9 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(p, float64(0))
	if uint64(b9) < 4294967296 {
		goto b3
	}
	aQ = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aQ
	aR = aP
	goto b2
b3:
	aQ = 1
	goto b4
o:
	ac = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto O
a5:
	if base.F64_ge(o, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto o
	}
b5:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto ag
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto ag
	}
	aU = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
b6:
	ac = base.I64_extend_i32_u(aU) | -2212217395085312
	goto O
a6:
	cc = 9221120237041090560
	goto a7
ag:
	dS = 0
	aS = Fn3674(m, dS, 4)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aS + dT
	cd = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(o, float64(0))
	if uint64(cd) < 4294967296 {
		goto b7
	}
	aT = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aT
	aU = aS
	goto b6
b7:
	aT = 1
	goto b8
a9:
	if base.F64_ge(n, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto ba
	}
b9:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ah
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ah
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ca:
	ad = base.I64_extend_i32_u(aX) | -2212217395085312
	goto P
a8:
	ce = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ce) {
		goto cb
	}
	cf = ce
cc:
	ad = cf
	goto P
cb:
	cf = 9221120237041090560
	goto cc
ah:
	dU = 0
	aV = Fn3674(m, dU, 4)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aV + dV
	cg = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(n, float64(0))
	if uint64(cg) < 4294967296 {
		goto cd
	}
	aW = 2
ce:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aW
	aX = aV
	goto ca
cd:
	aW = 1
	goto ce
bc:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cf
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto bd
	}
cf:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
cg:
	ae = base.I64_extend_i32_u(a0) | -2212217395085312
	goto Q
bb:
	ch = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ch) {
		goto ch
	}
	ci = ch
ci:
	ae = ci
	goto Q
ch:
	ci = 9221120237041090560
	goto ci
ai:
	dW = 0
	aY = Fn3674(m, dW, 4)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aY + dX
	cj = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(l, float64(0))
	if uint64(cj) < 4294967296 {
		goto cj
	}
	aZ = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aZ
	a0 = aY
	goto cg
cj:
	aZ = 1
	goto ck
h:
	am = float64(176080)
	goto H
aO:
	if ck == 0 {
		goto h
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fq
	d0 = Fn3680(m, b+320)
	a = m.M
	if d0 == 0 {
		goto h
	}
	am = float64(176040)
	goto H
i:
	an = float64(159032)
	goto I
aP:
	if cm == 0 {
		goto i
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fx
	d1 = Fn3680(m, b+304)
	a = m.M
	if d1 == 0 {
		goto i
	}
	an = float64(84576)
	goto I
aQ:
	d4 = Fn3696(m, a3, a2)
	a = m.M
	e = d4
	goto aR
c:
	ao = float64(176080)
	goto z
at:
	if cq == 0 {
		goto c
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	d9 = Fn3680(m, b+64)
	a = m.M
	if d9 == 0 {
		goto c
	}
	ao = float64(176040)
	goto z
d:
	cv = -536561674195656
	de = float64(159032)
	goto aw
au:
	if cu == 0 {
		goto d
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f6
	ea = Fn3680(m, b+48)
	a = m.M
	if ea != 0 {
		goto av
	}
	goto d
e:
	af = cx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto A
ax:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto e
	}
cl:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	a9 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cm:
	af = base.I64_extend_i32_u(a9) | -2212217395085312
	goto A
ay:
	cA = 9221120237041090560
	goto az
aj:
	eb = 0
	a7 = Fn3674(m, eb, 4)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	N = a7 + ec
	cB = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(u, float64(0))
	if uint64(cB) < 4294967296 {
		goto cn
	}
	a8 = 2
co:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a8
	a9 = a7
	goto cm
cn:
	a8 = 1
	goto co
f:
	ag = ct<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto B
aA:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto f
	}
cp:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	bc = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cq:
	ag = base.I64_extend_i32_u(bc) | -2212217395085312
	goto B
aB:
	cE = 9221120237041090560
	goto aC
ak:
	ed = 0
	ba = Fn3674(m, ed, 4)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ba + ee
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(s, float64(0))
	if uint64(cF) < 4294967296 {
		goto cr
	}
	bb = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bb
	bc = ba
	goto cq
cr:
	bb = 1
	goto cs
g:
	ah = cG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto C
aD:
	if base.F64_ge(v, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto g
	}
ct:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto al
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto al
	}
	bf = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
cu:
	ah = base.I64_extend_i32_u(bf) | -2212217395085312
	goto C
aE:
	cJ = 9221120237041090560
	goto aF
al:
	ef = 0
	bd = Fn3674(m, ef, 4)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	P = bd + eg
	cK = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(v, float64(0))
	if uint64(cK) < 4294967296 {
		goto cv
	}
	be = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = be
	bf = bd
	goto cu
cv:
	be = 1
	goto cw
aH:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto aI
	}
cx:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	bi = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cy:
	ai = base.I64_extend_i32_u(bi) | -2212217395085312
	goto D
aG:
	cL = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cL) {
		goto cz
	}
	cM = cL
cA:
	ai = cM
	goto D
cz:
	cM = 9221120237041090560
	goto cA
am:
	eh = 0
	bg = Fn3674(m, eh, 4)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bg + ei
	cN = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(r, float64(0))
	if uint64(cN) < 4294967296 {
		goto cB
	}
	bh = 2
cC:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bh
	bi = bg
	goto cy
cB:
	bh = 1
	goto cC
aK:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cD
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto aL
	}
cD:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto an
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto an
	}
	bl = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cE:
	aj = base.I64_extend_i32_u(bl) | -2212217395085312
	goto E
aJ:
	cO = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(cO) {
		goto cF
	}
	cP = cO
cG:
	aj = cP
	goto E
cF:
	cP = 9221120237041090560
	goto cG
an:
	ej = 0
	bj = Fn3674(m, ej, 4)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bj + ek
	cQ = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(t, float64(0))
	if uint64(cQ) < 4294967296 {
		goto cH
	}
	bk = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bk
	bl = bj
	goto cE
cH:
	bk = 1
	goto cI
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bG, b, bH, bI, bJ, Y, Z, bK, bL, bM, bN, f, d, z, bO, aa int32
	var bP, A, bQ, ab, bR, B, bS, bT, bU, bV, bW, bX, ac, l, ad, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ae, g, af int32
	var cc, cd, u, K, ce, cf, cg, ch, ci, cj, ck, cl, v, L, cm, e int32
	var ag, cn, ah, N, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, ai, cy int32
	var O, aj, ak, cz, al, cA, P, am, an, cB, cC, cD, cE, ao, n, ap int32
	var cF, cG, cH, aq, o, ar, cI, cJ, as, at, au, Q, C, cK, cL, cM int32
	var w, D, av, cN, cO, aw, p, ax, cP, cQ, cR, cS, cT, cU, cV int32
	var c, cW, cX, R, ay, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, az, E, db, dc, dd, de, df, aA, dg, dh, di, dj, dk, dl int64
	var aB, aC, aD, dm, dn, do, aE, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, aF, dz, dA, dB, dC, dD, x, dE, dF, dG, dH, aG, aH, dI, q int64
	var dJ, dK, aI, aJ, dL, dM, dN, dO, aK, aL, dP, dQ, dR, dS, aM, aN int64
	var dT, dU, dV, dW, dX, aO, dY, dZ, d0, d1, d2, d3, aP, d4, d5, d6 int64
	var d7, d8, S, d9, ea, aQ, aR, aS, F, eb, ec, ed, ee, ef, r, eg int64
	var eh, aT, aU, aV, aW, ei, aX, ej, T, ek, el, aY, aZ, em, en, eo int64
	var ep, a0, eq, a1, j, a2, a3, a4, a5, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, a6, a7, a8, a9, ba, U, bb, bc, bd, be, bf, V, bg int64
	var bh, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, bi, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, bj, eY, eZ, e0, e1, e2, bk int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bl, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, bm int64
	var W, bn, fv, fw, fx, bo, k, bp, fy, y, bq, X, br, G, bs, fz float64
	var fA, bt, bu, fB, fC, fD, s, bv, fE, H, bw, bx, fF, by, fG, fH float64
	var fI, I, t, bz, fJ, fK, fL, J, bA, bB, fM, fN, fO, bC, bD, fP float64
	var fQ, fR, bE, bF, h, i, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 float64
	var f2, f3, f4, f5 float64
	bG = m.G0
	b = bG - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bH-(b+1632)) < 131073 {
		goto p
	}
	Fn1427(m, b+1632)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cX
	Fn3806(m, b+3696, b+1160, 86664, 1204640)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	R = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = W
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(l4)))
	if R != 1 {
		goto G
	}
	if ay != 1 {
		goto c
	}
	if base.F64_ne(W, bn) != 0 {
		goto c
	}
q:
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c3
	Fn3806(m, b+3696, b+1112, 135248, 1204712)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
H:
	da = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	fx = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	bo = fx
	az = da
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bo
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	d = f + l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2624)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = k
	E = base.I64_extend_i32_u(z) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = E
	if 1 < uint32((z+-1)&255) {
		goto J
	}
	bp = float64(0)
	if base.F64_gt(k, bp)|base.F64_lt(k, bp) != 1 {
		goto e
	}
	y = k
r:
	bq = float64(0)
	if base.F64_gt(y, bq)|base.F64_lt(y, bq) != 1 {
		goto s
	}
	G = y
t:
	bs = float64(0)
	if base.F64_gt(G, bs)|base.F64_lt(G, bs) == 1 {
		goto b
	}
K:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2640)))
	fz = *(*float64)(unsafe.Add(a, uint32(d)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aB
	aC = 4684649060290789376
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aD
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dm
	Fn1878(m, b+3696, b+968, b+952)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.F64_eq(fA, float64(0)) != 0 {
		goto f
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = do
	Fn1306(m, b+3696, b+936)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if 1 < uint64(aE+-1) {
		goto L
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto u
	}
f:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dD
	Fn3806(m, b+3696, b+840, 156784, 1205864)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	x = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = s
	if 1 < uint64(x+-1) {
		goto M
	}
	bv = float64(0)
	if base.F64_gt(s, bv)|base.F64_lt(s, bv) == 1 {
		goto v
	}
	H = s
	q = x
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = q
	if 1 < uint64(q+-1) {
		goto N
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto h
	}
w:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dO
	Fn3806(m, b+3696, b+744, 157496, 1206080)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dQ
	Fn2475(m, b+1616, b+728, b+712)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dS
	Fn3806(m, b+3696, b+696, 157512, 1206152)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aM
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	Fn3806(m, b+3696, b+680, 157528, 1206224)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	Fn3806(m, b+3696, b+664, 157544, 1206296)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aO
	by = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = by
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dZ
	Fn3806(m, b+1520, b+648, 157560, 1206368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d1
	ae = 4
	Fn1511(m, b+1488, ae)
	a = m.M
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	g = f + base.I32_trunc_sat_f64_u(fG)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = fF
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(d2)
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = fH
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = by
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dX)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aO)
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fI
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(d3)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	if af != 0 {
		goto O
	}
	cc = Fn3774(m, 157576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(cc)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d6
	Fn2020(m, b+3696, b+632, 1065968, b+616)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	u = b + 1488
i:
	I = base.F64_convert_i32_u(l1)
	d7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2656)))
	t = *(*float64)(unsafe.Add(a, uint32(d)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = t
	S = base.I64_extend_i32_u(K) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = S
	if 1 < uint32((K+-1)&255) {
		goto P
	}
	bz = float64(0)
	if base.F64_gt(t, bz)|base.F64_lt(t, bz) == 1 {
		goto x
	}
	J = t
	r = S
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = r
	if 1 < uint64(r+-1) {
		goto Q
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto k
	}
b:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	m.G0 = b + 3712
	return
a:
	return
c:
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c5
	Fn3806(m, b+3696, b+1096, 96928, 1204784)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if c6 != 1 {
		goto y
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	if base.F64_ne(fv, float64(9)) != 0 {
		goto y
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fw = *(*float64)(unsafe.Add(a, uint32(l4)))
	bo = fw
	az = c7
	goto I
G:
	Y = base.I32_wrap_i64(ay)
	Z = base.I32_wrap_i64(R)
	if Z&-129 != 67 {
		goto R
	}
	if Y&-129 == 67 {
		goto S
	}
R:
	if Z != Y {
		goto c
	}
	if base.I32_trunc_sat_f64_u(W) == base.I32_trunc_sat_f64_u(bn) {
		goto q
	}
	goto c
S:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c1
	bK = Fn3787(m, b+1144, b+1128)
	a = m.M
	if bK == 0 {
		goto c
	}
	goto q
y:
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c9
	Fn3806(m, b+3696, b+1080, 156784, 1204856)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto H
l:
	Fn3694(m, 42, 86776)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn3694(m, 42, 85048)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = k
	if uint32(z&255) < 3 {
		G = k
		goto t
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dl
	bS = Fn3680(m, b+1032)
	a = m.M
	if bS != 0 {
		goto b
	}
	goto K
s:
	X = *(*float64)(unsafe.Add(a, uint32(d)+2632))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2640)))
	de = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = df
	Fn909(m, b+1392, b+1016)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = X
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	br = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if A != 1 {
		goto V
	}
	B = base.B2i32(aA != 1) | base.F64_ne(X, br)
m:
	G = base.F64_convert_i32_u(B)
	goto t
W:
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = E
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dd
	bP = Fn3680(m, b+1048)
	a = m.M
	if bP != 0 {
		goto U
	}
	goto s
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2640)))
	if aa != 0 {
		goto X
	}
	y = float64(1)
	goto r
J:
	if z&255 == 0 {
		goto e
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dc
	bO = Fn3680(m, b+1064)
	a = m.M
	if bO != 0 {
		goto W
	}
	goto e
X:
	fy = *(*float64)(unsafe.Add(a, uint32(d)+2632))
	y = base.F64_convert_i32_u(base.B2i32(aa == 7) & base.B2i32(base.I32_trunc_sat_f64_u(fy) == 0))
	goto r
V:
	ab = base.I32_wrap_i64(aA)
	if A&127 != 67 {
		goto Y
	}
	if ab&-129 == 67 {
		dg = *(*int64)(unsafe.Add(a, uint32(b)+3704))
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dg
		dh = *(*int64)(unsafe.Add(a, uint32(b)+3696))
		*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dh
		di = *(*int64)(unsafe.Add(a, uint32(b)+1392))
		*(*int64)(unsafe.Add(a, uint32(b)+984)) = di
		dj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
		*(*int64)(unsafe.Add(a, uint32(b)+992)) = dj
		bR = Fn3787(m, b+1000, b+984)
		a = m.M
		B = base.B2i32(bR == 0)
		goto m
	}
Y:
	if A != ab {
		B = 1
		goto m
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(X) != base.I32_trunc_sat_f64_u(br))
	goto m
u:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ds
	Fn3806(m, b+3696, b+904, 157424, 1205720)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = du
	fB = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	Fn3806(m, b+1600, b+888, 157448, 1205792)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dx
	ac = 2
	Fn1511(m, b+1568, ac)
	a = m.M
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	l = f + base.I32_trunc_sat_f64_u(fC)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dv)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = fB
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = fD
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(dy)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	if ad != 0 {
		goto Z
	}
	bY = Fn3774(m, 157464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bY)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aF
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	Fn2020(m, b+3696, b+872, 1065896, b+856)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	u = b + 1568
	goto i
L:
	if aE == 0 {
		goto f
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dq
	bV = Fn3680(m, b+920)
	a = m.M
	if bV == 0 {
		goto f
	}
	goto u
Z:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ad)
	u = b + 1568
	goto i
v:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dH
	Fn3806(m, b+3696, b+808, 156784, 1205936)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aG
	Fn3806(m, b+1584, b+792, 156808, 1206008)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	H = fE
	q = dI
	goto g
M:
	if x == 0 {
		H = s
		q = 0
		goto g
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dF
	b1 = Fn3680(m, b+824)
	a = m.M
	if b1 == 0 {
		H = s
		q = x
		goto g
	}
	goto v
h:
	aI = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aJ
	Fn1978(m, b+3696, b+760, -199021106)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dM
	goto w
N:
	if q == 0 {
		goto h
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	b4 = Fn3680(m, b+776)
	a = m.M
	if b4 != 0 {
		goto w
	}
	goto h
O:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(af)
	u = b + 1488
	goto i
x:
	aQ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = I
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2672)))
	fJ = *(*float64)(unsafe.Add(a, uint32(d)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = fJ
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aR
	fK = *(*float64)(unsafe.Add(a, uint32(d)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = fK
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aS
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = F
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aS
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = F
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	Fn2469(m, b+3696, b+584, b+568, b+552, b+536)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	J = fL
	r = ef
	goto j
P:
	if K&255 == 0 {
		J = t
		r = 0
		goto j
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ea
	ce = Fn3680(m, b+600)
	a = m.M
	if ce == 0 {
		J = t
		r = S
		goto j
	}
	goto x
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = I
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(d)+2648)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(d)+2656)) = uint8(aT)
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto aa
	}
	Fn3723(m, l1)
	a = m.M
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	fN = *(*float64)(unsafe.Add(a, uint32(d)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = fN
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aU
	aV = 4684655932238462976
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aW
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ei
	Fn387(m, b+3696, l1, b+504, b+488)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aX
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ej
	T = aX & 4294967295
	if T != 72 {
		goto ab
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ci = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(fO))))
	bD = base.F64_convert_i32_u(ci)
ac:
	if base.F64_gt(bD, float64(0)) != 0 {
		goto z
	}
	goto b
Q:
	if r == 0 {
		goto k
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eh
	cg = Fn3680(m, b+520)
	a = m.M
	if cg != 0 {
		goto b
	}
	goto k
z:
	fP = *(*float64)(unsafe.Add(a, uint32(d)+2504))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = fP
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2512)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a0
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eq
	v = b + 1280
	L = b + 424
	cm = m.G0
	e = cm - 48
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ag == 6 {
		goto ad
	}
	if ag != 33 {
		goto ae
	}
	cn = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	fQ = *(*float64)(unsafe.Add(a, uint32(L)))
	N = ah + base.I32_trunc_sat_f64_u(fQ)
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if co == cn {
		goto af
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cp != 0 {
		goto ag
	}
af:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a1
d:
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a3
	Fn1891(m, v, e)
	a = m.M
A:
	m.G0 = e + 48
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(a5+-1) {
		goto ah
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto B
	}
	goto l
ai:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ep
	ck = Fn3800(m, b+456, b+440)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != -1 {
		goto b
	}
	goto z
ab:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = el
	Fn2465(m, b+3696, b+472)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = bC
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aZ
	if aY != aZ {
		goto ai
	}
	bD = bC
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	fR = *(*float64)(unsafe.Add(a, uint32(L)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+base.I32_trunc_sat_f64_u(fR))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[92]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(ct)>>4) & 1)
	goto A
ae:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto A
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ah+cq)))
	if j == 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = a2
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a2
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		Fn3675(m, e+32, j)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
B:
	Fn1511(m, b+3696, 4)
	a = m.M
	et = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ew
	Fn3806(m, b+1504, b+392, 376, 1206872)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eA
	Fn1786(m, b+3696, b+376, b+360)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = -536561674204704
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = -536561674197064
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a7 = a6 + -1
	if 3 < uint64(a7) {
		goto n
	}
	switch base.I32_wrap_i64(a7) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aj
	}
	a8 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(a8) {
		goto ak
	}
	a9 = a8
al:
	U = a9
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bc = bb + -1
	if 3 < uint64(bc) {
		goto o
	}
	switch base.I32_wrap_i64(bc) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto am
	}
	bd = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bd) {
		goto an
	}
	be = bd
ao:
	V = be
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = V
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	Fn2513(m, l3, b+344, b+328, b+312, 5, b+1240)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cC != 72 {
		goto ap
	}
	fS = *(*float64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(fS))+12))
	if cD == 0 {
		goto aq
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eG
	Fn3806(m, b+3696, b+200, 88560, 1206944)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eH
	fT = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = fT
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eJ
	fU = *(*float64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = 2
	Fn1511(m, b+1424, ao)
	a = m.M
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	n = f + base.I32_trunc_sat_f64_u(fV)
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(eK)
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(eL)
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = fU
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = fW
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	if ap != 0 {
		goto ar
	}
	cF = Fn3774(m, 157640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1224)) = base.F64_convert_i32_u(cF)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eO
	Fn2020(m, b+3696, b+184, 1066040, b+168)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
as:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	Fn2464(m, b+3696, b+152, b+136, b+120)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
at:
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e6
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = f0
au:
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fq
	f5 = *(*float64)(unsafe.Add(a, uint32(d)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = f5
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS == 0 {
		goto T
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fu
	Fn1559(m, b+3696, b+24, 121952, b+8, 1207088, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
ah:
	if a5 == 0 {
		goto l
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = es
	cu = Fn3680(m, b+408)
	a = m.M
	if cu == 0 {
		goto l
	}
	goto B
n:
	U = a6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto C
aj:
	if base.F64_ge(h, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
av:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	ak = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aw:
	U = base.I64_extend_i32_u(ak) | -2212217395085312
	goto C
ak:
	a9 = 9221120237041090560
	goto al
E:
	cx = 0
	ai = Fn3674(m, cx, 4)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	O = ai + cy
	ba = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(h, float64(0))
	if uint64(ba) < 4294967296 {
		goto ax
	}
	aj = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	ak = ai
	goto aw
ax:
	aj = 1
	goto ay
o:
	V = bb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto D
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto o
	}
az:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	an = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
aA:
	V = base.I64_extend_i32_u(an) | -2212217395085312
	goto D
an:
	be = 9221120237041090560
	goto ao
F:
	cz = 0
	al = Fn3674(m, cz, 4)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	P = al + cA
	bf = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(i, float64(0))
	if uint64(bf) < 4294967296 {
		goto aB
	}
	am = 2
aC:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = am
	an = al
	goto aA
aB:
	am = 1
	goto aC
ap:
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fa
	Fn3806(m, b+3696, b+296, 88560, 1676600)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fb
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = f1
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fd
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aw = 2
	Fn1511(m, b+1408, aw)
	a = m.M
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	p = f + base.I32_trunc_sat_f64_u(f3)
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = f4
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(fe)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = f2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	if ax != 0 {
		goto aD
	}
	cP = Fn3774(m, 229336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = base.F64_convert_i32_u(cP)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bl
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fh
	Fn2020(m, b+3696, b+280, 1207016, b+264)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
aE:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	Fn2464(m, b+3696, b+248, b+232, b+216)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fp
	goto au
aq:
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = eW
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aq = 2
	Fn1511(m, b+1456, aq)
	a = m.M
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	o = f + base.I32_trunc_sat_f64_u(fY)
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(eX)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(T)
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = fZ
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = fX
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	if ar != 0 {
		goto aF
	}
	cI = Fn3774(m, 157672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1208)) = base.F64_convert_i32_u(cI)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	Fn2020(m, b+3696, b+104, 1066112, b+88)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
aG:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	at = 72
	au = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[57]))))
	Q = as * 12
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	cK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	if uint32(cK) <= uint32(C) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58]))) = C + au
	cL = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(C)>>4)))) = uint8(at)
	w = C
aI:
	D = f + w
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w + 16
	av = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e2
	Fn3768(m, w, av, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = base.F64_convert_i32_u(w)
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e3
	Fn1774(m, b+3696, b+56, b+40)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto at
ar:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ap)
	goto as
aF:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ar)
	goto aG
aH:
	cM = Fn3696(m, au, at)
	a = m.M
	w = cM
	goto aI
aD:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ax)
	goto aE
}
func Fn1336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bl, b, bm, bn, d, e, bo, Y, bp, bq, Z, br, aa, bs, ab, bt int32
	var ac, ad, bu, ae, bv, af, bw, bx, by, bz, bA, bB, ag, h, bC, ah int32
	var bD, bE, ai, aj, ak, D, p, bF, bG, bH, bI, i, bJ, al, q, am int32
	var an, j, bK, ao, bL, bM, ap, bN, bO, bP, bQ, bR, bS, E, F, bT int32
	var bU, bV, aq, ar, as, G, r, bW, bX, bY, k, s, at, bZ, b0, au int32
	var b1, av, t, b2, b3, b4, u, aw, b5, b6, b7, ax, v, b8, b9, ca int32
	var cb, cc, cd, ce, cf, ay, az, aA, cg, aB, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, H, I, J, cq int32
	var c, aC, aD, cr, cs, aE, w, ct, cu, K, cv, x, aF, l, aG, cw int64
	var L, aH, cx, cy, N, aI, cz, cA, O, cB, cC, cD, y, cE, aJ, aK int64
	var aL, aM, cF, cG, cH, cI, z, cJ, cK, cL, cM, aN, aO, cN, cO, cP int64
	var cQ, cR, cS, cT, aP, cU, cV, cW, P, aQ, Q, cX, cY, A, R, cZ int64
	var c0, aR, c1, c2, c3, c4, c5, aS, c6, c7, c8, c9, da, db, dc, S int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, aT, aU, dn, do, T, dp int64
	var dq, dr, ds, aV, aW, dt, du, aX, aY, dv, dw, f, aZ, dx, a0, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, a1, U, dW, a2, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, a3, a4 int64
	var ew, ex, ey, ez, eA, eB, V, W, a5, a6, eC, eD, a7, a8, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, a9, eO, eP, eQ, eR, eS, eT, ba int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var n, e8, bb, bc, e9, fa, fb, bd, fc, be, fd, fe, ff, fg, fh, bf float64
	var fi, bg, fj, fk, X, bh, fl, o, fm, fn, g, fo, fp, bi, B, C float64
	var bj, bk, fq, fr float64
	_ = cg
	bl = m.G0
	b = bl - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bm-(b+1504)) < 131073 {
		goto g
	}
	Fn1427(m, b+1504)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aC
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))))
	e8 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aD
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	Fn3806(m, b+1424, b+1136, 147224, 1407392)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cs
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aE
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	w = aE & 4294967295
	if w == 7 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4607182418800017408
w:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cu
	Fn3806(m, b+1440, b+1120, 187744, 1407464)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = K
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cv
	if base.B2i32(K == 0) == 0 {
		x = K
		goto h
	}
	l = 0
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = n
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))))
	fa = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aG
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cw
	Fn3806(m, b+3552, b+1104, 147936, 1407536)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = L
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aH
	if base.I32_wrap_i64(L) == 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4607182418800017408
z:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cy
	Fn3806(m, b+3552, b+1088, 147224, 1407608)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = N
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aI
	if base.I32_wrap_i64(N) == 7 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4607182418800017408
B:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cA
	Fn3806(m, b+1392, b+1072, 187744, 1407680)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = O
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cB
	if O != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 0
	Q = l
i:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cY
	A = Q
j:
	if A != 0 {
		R = A
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4607182418800017408
D:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[57]))))
	D = aj * 12
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	if uint32(bF) <= uint32(p) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58]))) = p + ak
	bG = *(*int32)(unsafe.Add(a, _consts[60]))
	bH = 72
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(p)>>4)))) = uint8(bH)
	i = p
F:
	bJ = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	q = al + i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	am = i + 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	base.MemoryFill(m, al+am, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 72
	bf = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bf
	an = 2
	Fn1511(m, b+3552, an)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c0
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	j = d + base.I32_trunc_sat_f64_u(fi)
	bK = 328
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bf
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	if ao != 0 {
		goto G
	}
	bL = Fn3774(m, 190976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bL)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aR
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c3
	Fn2020(m, b+3552, b+832, 1074608, b+816)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
H:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c5
I:
	if w == 7 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 0
	S = w
k:
	if base.I32_wrap_i64(S) == 0 {
		goto K
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dg
	Fn1559(m, b+1456, b+768, 187744, b+752, 1407968, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = di
	Fn3806(m, b+3552, b+736, 101320, 1408040)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	Fn3806(m, b+3552, b+720, 46744, 1408112)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aU
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	Fn2471(m, b+1472, b+704, b+688)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	E = base.I32_trunc_sat_f64_u(fk)
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1480)))
	if T != 0 {
		goto L
	}
	if E == 0 {
		goto e
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = n
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))))
	X = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = base.I64_extend_i32_u(F) & 255
	if 1 < uint32((F+-1)&255) {
		goto M
	}
	bh = float64(0)
	if base.F64_gt(X, bh)|base.F64_lt(X, bh) == 1 {
		goto e
	}
l:
	if T != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	ce = *(*int32)(unsafe.Add(a, uint32(d+E)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ce)
O:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if a4 != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	ay = base.B2i32(a3 != 1) | base.F64_ne(C, B)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(ay)
	if ay != 0 {
		goto c
	}
b:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eN
	Fn3806(m, b+3552, b+192, 46744, 1408472)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a9
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eO
	if base.I32_wrap_i64(a9) != 1 {
		goto Q
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = eQ
R:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eT
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 1
	fq = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_add(fq, float64(1))
	if base.I32_wrap_i64(ba) == 0 {
		goto S
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eX
	Fn1559(m, b+3552, b+160, 46744, b+144, 1408544, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eZ
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cp == 0 {
		goto T
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e3
	H = b + 128
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto m
	}
	if I&2147483519 == 67 {
		goto m
	}
	fr = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fr) != 0) != 0 {
		J = H
		goto U
	}
m:
	J = b + 112
U:
	e4 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
V:
	m.G0 = b + 3568
	return
a:
	return
W:
	Fn3694(m, 42, 85048)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn3694(m, 42, 85048)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn3694(m, 42, 85048)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 87936)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	fh = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	ai = base.B2i32(R == 7) & base.B2i32(base.I32_trunc_sat_f64_u(fh) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ai)
	if ai != 1 {
		goto I
	}
	goto D
h:
	aF = 7
	if x != aF {
		R = x
		goto d
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(e9) != 0 {
		R = x
		goto d
	}
	l = aF
	goto x
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	Y = base.I32_trunc_sat_f64_u(bb)
	if Y != 0 {
		goto Y
	}
	bc = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bc
	if Y == 0 {
		x = aC
		goto h
	}
	goto w
Y:
	bc = float64(1)
	goto Z
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	Z = base.I32_trunc_sat_f64_u(fb)
	if Z != 0 {
		goto aa
	}
	bd = float64(0)
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bd
	if Z != 0 {
		goto z
	}
	A = l
	goto j
aa:
	bd = float64(1)
	goto ab
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aa = base.I32_trunc_sat_f64_u(fc)
	if aa != 0 {
		goto ac
	}
	be = float64(0)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = be
	if aa != 0 {
		goto B
	}
	A = l
	goto j
ac:
	be = float64(1)
	goto ad
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ab = base.B2i32(O != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fd) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(ab)
	if ab != 1 {
		Q = l
		goto i
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cD
	Fn3806(m, b+1360, b+1056, 101320, 1407752)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = y
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cE
	if y == 0 {
		goto n
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ac = base.I32_trunc_sat_f64_u(fe)
	if y != 7 {
		goto ae
	}
	if ac == 0 {
		goto n
	}
ae:
	ad = 0
	bu = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = Fn3674(m, ad, 6)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	af = ae + bv
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 606
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(ae)
	if base.I32_wrap_i64(y) != 72 {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+ac)+12))
	if bw == 0 {
		goto ag
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	Fn3806(m, b+1296, b+976, 89056, 1407824)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cI
	Fn2464(m, b+3552, b+960, b+944, b+928)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
o:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	ag = 2
	Fn1511(m, b+1312, ag)
	a = m.M
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	h = d + base.I32_trunc_sat_f64_u(fg)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cT)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bC)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ff
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if ah != 0 {
		goto ah
	}
	bD = Fn3774(m, 190944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bD)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cW
	Fn2020(m, b+3552, b+864, 1074536, b+848)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
ai:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = P
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = P
	Q = P
	goto i
af:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aN
	Fn3806(m, b+1264, b+1040, 89056, 1690424)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cS
	Fn2464(m, b+3552, b+1024, b+1008, b+992)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto o
ag:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = z
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	Fn1924(m, b+3552, b+912, b+896, b+880)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto o
ah:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ah)
	goto ai
E:
	bI = Fn3696(m, ak, 72)
	a = m.M
	i = bI
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ao)
	goto H
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	ap = base.I32_trunc_sat_f64_u(bb)
	if ap != 0 {
		goto aj
	}
	bg = float64(1)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bg
	if ap != 0 {
		S = w
		goto k
	}
	Fn1335(m, b+1472)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = n
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aS
	fj = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = fj
	if aS == 0 {
		goto X
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c9
	Fn1559(m, b+3552, b+800, 147224, b+784, 1407896, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = db
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1480)))
	S = dc
	goto k
aj:
	bg = float64(0)
	goto ak
e:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ds
	Fn3806(m, b+3552, b+480, 101320, 1408184)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aV
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = du
	Fn3806(m, b+3552, b+464, 46744, 1408256)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aX
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	ar = 72
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[57]))))
	G = aq * 12
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	if uint32(bW) <= uint32(r) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58]))) = r + as
	bX = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*uint8)(unsafe.Add(a, uint32(bX+int32(uint32(r)>>4)))) = uint8(ar)
	k = r
am:
	s = d + k
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dw
	Fn3768(m, k, at, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	Fn1905(m, b+1376, b+432, b+416, b+400)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1448)))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if b0 != 1 {
		goto an
	}
	au = base.I32_wrap_i64(a0)
	if au == 72 {
		goto ao
	}
	if au != 0 {
		goto ap
	}
	Fn3694(m, 42, 85048)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if F&255 == 0 {
		goto l
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dq
	bT = Fn3680(m, b+672)
	a = m.M
	if bT == 0 {
		goto l
	}
	goto e
al:
	bY = Fn3696(m, as, ar)
	a = m.M
	k = bY
	goto am
f:
	a1 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = 0
	U = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U
	fm = *(*float64)(unsafe.Add(a, uint32(l4)))
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aw = base.I32_wrap_i64(U)
	g = float64(0)
aq:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a2
	if dW != a2 {
		goto ar
	}
	if base.F64_lt(g, fm) != 0 {
		goto p
	}
	goto b
an:
	if a0 == 0 {
		goto W
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dV
	Fn1764(m, b+1280, b+384, b+368, b+352)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	u = b + 1280
	goto f
ap:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dP
	Fn1764(m, b+1344, b+272, b+256, b+240)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	u = b + 1344
	goto f
ao:
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto q
	}
	t = base.I32_trunc_sat_f64_u(o)
as:
	if 2147483646 < uint32(t) {
		goto r
	}
	if base.F64_ne(o, base.F64_convert_i32_u(t)) != 0 {
		goto r
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	Fn3771(m, base.I32_trunc_sat_f64_u(fl), t, b+288)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dB
at:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dJ
	u = b + 1344
	goto f
q:
	if base.F64_gt(o, float64(0)) != 0 {
		goto au
	}
	av = 0
av:
	t = av
	goto as
au:
	av = -1
	goto av
r:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dH
	Fn1764(m, b+1328, b+336, b+320, b+304)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto at
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = n
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d1
	fo = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fo
	if aw == 72 {
		goto aw
	}
	if aw != 0 {
		goto ax
	}
	Fn3694(m, 42, 85048)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d0
	b5 = Fn3800(m, b+224, b+208)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != -1 {
		goto b
	}
	goto p
s:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = er
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	bi = base.F64_add(fp, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bi
	g = bi
	goto aq
ax:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	Fn1764(m, b+3552, b+32, b+16, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = en
	goto s
aw:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto t
	}
	v = base.I32_trunc_sat_f64_u(g)
ay:
	if 2147483646 < uint32(v) {
		goto u
	}
	if base.F64_ne(g, base.F64_convert_i32_u(v)) != 0 {
		goto u
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d3
	Fn3771(m, base.I32_trunc_sat_f64_u(fn), v, b+48)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d5
az:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ef
	goto s
t:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aA
	}
	ax = 0
aB:
	v = ax
	goto ay
aA:
	ax = -1
	goto aB
u:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eb
	Fn1764(m, b+3552, b+96, b+80, b+64)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ed
	goto az
N:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = et
	Fn2465(m, b+3552, b+656)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ev
	goto O
c:
	eA = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eA
	eB = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	Fn3806(m, b+3552, b+608, 84560, 1408328)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	Fn3806(m, b+3552, b+592, 84576, 1408400)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a5
	if T != 72 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	cj = *(*int32)(unsafe.Add(a, uint32(d+E)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(cj)
aD:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a7
	a8 = 4685802997744140288
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a8
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a7
	eK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eL
	Fn3633(m, b+3552, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
P:
	az = base.I32_wrap_i64(a3)
	aA = base.I32_wrap_i64(a4)
	if aA&-129 != 67 {
		goto aE
	}
	if az&-129 == 67 {
		goto aF
	}
aE:
	if aA == az {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = 4607182418800017408
	goto c
aF:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	aB = Fn3787(m, b+640, b+624)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	if aB != 0 {
		goto aH
	}
	bk = float64(1)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bk
	if aB != 0 {
		goto b
	}
	goto c
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 2
	cg = base.B2i32(base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(B))
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(B) {
		goto aJ
	}
	bj = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bj
	if base.I32_trunc_sat_f64_u(C) != base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	goto b
aJ:
	bj = float64(1)
	goto aK
aH:
	bk = float64(0)
	goto aI
aC:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eD
	Fn2465(m, b+1344, b+576)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto aD
Q:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS
	Fn1514(m, b+3552, b+176)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto R
S:
	Fn3694(m, 42, 85048)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	goto V
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, b, bu, bv, s, c, bw, bx, by, t, W, bz, bA, bB, bC, X int32
	var i, bD, Y, bE, bF, bG, bH, o, bI, Z, bJ, bK, aa, bL, ab, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, ac, bV, ad, bW, ae, n, bX, bY int32
	var bZ, af, ag, ah, b0, b1, b2, ai, aj, ak, b3, b4, b5, al, b6, b7 int32
	var am, b8, b9, an, ca, cb, cc, u, cd, ce, cf, cg, ao, ch, ap, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var d, cw, aq, cx, cy, cz, cA, cB, cC, cD, cE, ar, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, as, at, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, au, av, g, cY, cZ, c0, c1, c2, v, c3, c4, c5, w, c6, c7 int64
	var c8, c9, x, da, db, dc, dd, de, y, z, aw, ax, ay, df, dg, dh int64
	var di, dj, az, aA, aB, dk, dl, dm, dn, do, A, dp, dq, aC, j, p int64
	var B, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, C, D, E, F, aD, aE, dN, dO, G int64
	var dP, q, dQ, dR, dS, dT, H, aF, dU, dV, I, dW, dX, dY, aG, dZ int64
	var d0, aH, aI, aJ, h, d1, d2, d3, J, d4, d5, d6, aK, d7, d8, d9 int64
	var K, ea, eb, ec, aL, ed, ee, ef, eg, eh, L, ei, ej, ek, aM, el int64
	var em, en, eo, ep, N, O, aN, aO, eq, er, es, et, aP, f, aQ, aR int64
	var eu, ev int64
	var ew, e, ex, ey, aS, aT, ez, P, eA, eB, eC, aU, aV, aW, aX, aY float64
	var Q, aZ, eD, a0, a1, eE, a2, a3, eF, eG, eH, eI, a4, R, a5, eJ float64
	var S, a6, k, a7, T, a8, a9, l, ba, U, bb, bc, r, bd, be, bf float64
	var eK, bg, bh, bi, eL, bj, bk, bl, V, bm, bn, bo, eM, bp, bq, eN float64
	var br, bs, eO float64
	bt = m.G0
	b = bt - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(bu-(b+1440)) < 131073 {
		goto k
	}
	Fn1427(m, b+1440)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	c = s + l1
	ew = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ew
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aq == d {
		goto x
	}
	e = base.F64_convert_i32_u(l1)
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cA
	Fn1559(m, b+1408, b+1024, 159544, b+1008, 1573424, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cC
	Fn3806(m, b+3488, b+992, 159640, 1573496)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	if by != 7 {
		goto l
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.I32_trunc_sat_f64_u(ex) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	if t == 7 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	ey = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	P = ey
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = P
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cM
	X = 3
	Fn1511(m, b+1328, X)
	a = m.M
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	i = s + base.I32_trunc_sat_f64_u(eA)
	bD = 1793
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(bD)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(t)
	as = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = as
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = P
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	if Y != 0 {
		goto A
	}
	bE = Fn3774(m, 216456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bE)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	Fn2020(m, b+3488, b+928, 1083608, b+912)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
B:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if bG == 0 {
		goto C
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cT
	Fn1559(m, b+1312, b+896, 159640, b+880, 1573568, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cV
	o = b + 1392
m:
	cW = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cX
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	eB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	if au == 7 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	eC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	aW = eC
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aW
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[36]))
	aa = Fn3674(m, bJ, 6)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = aa + bL
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bK + 529
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(aa)
	av = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = av
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	Fn791(m, b+1424, b+864, l1, b+848, b+832, b+816, b+800)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
F:
	v = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c3
	if 1 < uint64(v+-1) {
		goto G
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto n
	}
e:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aB
	eG = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eG
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dk
	eH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eH
	if aB == 0 {
		goto H
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = do
	Fn1559(m, b+1376, b+656, 85736, b+640, 1575008, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))))
	if A == 7 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	eI = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	a5 = eI
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	Fn3806(m, b+3488, b+624, 5336, 1575080)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dq
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aC
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	S = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(aC) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eJ) != 0))
K:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = uint8(ae)
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = j
	p = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = p
	n = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = uint8(n)
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = j
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = j
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = j
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = j
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = -4616189618054758400
	a6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if B != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(a6) != 0 {
		goto o
	}
	r = float64(0)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = r
	bd = float64(0)
	if base.F64_gt(r, bd)|base.F64_lt(r, bd) != 1 {
		goto N
	}
	dL = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dM
	Fn3806(m, b+3488, b+512, 84560, 1575296)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	Fn3806(m, b+3488, b+496, 84576, 1575368)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = F
	aD = 4686678758755663872
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dO
	Fn2464(m, b+3488, b+480, b+464, b+448)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
N:
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = uint8(al)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = G
	b6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = G
	b7 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = uint8(b7)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = G
	Fn3723(m, l1)
	a = m.M
	be = float64(0)
	if base.F64_gt(S, be)|base.F64_lt(S, be) == al {
		goto O
	}
	if B != 7 {
		goto p
	}
	am = base.I32_trunc_sat_f64_u(a6)
	if am != 0 {
		goto p
	}
	if am != 0 {
		goto P
	}
	bf = float64(1)
Q:
	bg = bf
	q = 2
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = q
	if 1 < uint64(q+-1) {
		goto S
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto f
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto T
	}
	bm = float64(0)
	if base.F64_gt(V, bm)|base.F64_lt(V, bm) == 1 {
		goto q
	}
c:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	m.G0 = b + 3504
	return
a:
	return
O:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	aQ = 4686682057290547200
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	Fn1509(m, b+1152, b+432, b+416, b+400, b+384)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ev
	Fn3692(m, b+368)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3694(m, 42, 85048)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn3694(m, 42, 85048)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3694(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3694(m, 42, 85048)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cE
	Fn3806(m, b+3488, b+976, 159640, 1573640)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ar
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cG
	ez = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ez
	if base.I32_wrap_i64(ar) == 0 {
		goto U
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cK
	Fn1559(m, b+1360, b+960, 159672, b+944, 1573712, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	o = b + 1360
	goto m
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	W = base.I32_trunc_sat_f64_u(aS)
	if W != 0 {
		goto V
	}
	aT = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aT
	if W != 0 {
		P = aS
		goto z
	}
	o = b + 1392
	goto m
V:
	aT = float64(1)
	goto W
A:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(Y)
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	aU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	Z = base.I32_trunc_sat_f64_u(aU)
	if Z != 0 {
		goto X
	}
	aV = float64(0)
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aV
	if Z == 0 {
		goto F
	}
	aW = aU
	goto E
X:
	aV = float64(1)
	goto Y
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	Q = base.F64_convert_i32_u(base.B2i32(bI&255 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eB) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = Q
	aZ = float64(0)
	if base.F64_gt(Q, aZ)|base.F64_lt(Q, aZ) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = e
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	eD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.B2i32(bO == 7) & base.B2i32(base.I32_trunc_sat_f64_u(eD) == 0))
Z:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = w
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c6
	if 1 < uint64(w+-1) {
		goto aa
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto g
	}
r:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = x
	da = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = da
	if 1 < uint64(x+-1) {
		goto ab
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) != 1 {
		goto h
	}
s:
	az = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = uint8(ac)
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = e
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = aA
	Fn3723(m, l1)
	a = m.M
	goto e
G:
	if v == 0 {
		goto e
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c5
	bN = Fn3680(m, b+784)
	a = m.M
	if bN == 0 {
		goto e
	}
	goto n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c9
	eE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eE
	goto r
aa:
	if w == 0 {
		goto g
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c8
	bP = Fn3680(m, b+768)
	a = m.M
	if bP != 0 {
		goto r
	}
	goto g
h:
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = e
	dd = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dd
	de = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	Fn3806(m, b+3488, b+736, 84560, 1574864)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	Fn3806(m, b+1280, b+720, 84576, 1574936)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ax
	eF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = eF
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aw
	df = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dh
	Fn2464(m, b+3488, b+704, b+688, b+672)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dj
	goto s
ab:
	if x == 0 {
		goto h
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dc
	bQ = Fn3680(m, b+752)
	a = m.M
	if bQ != 0 {
		goto s
	}
	goto h
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 2
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	ad = base.I32_trunc_sat_f64_u(a4)
	if ad != 0 {
		goto ac
	}
	R = float64(0)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = R
	if ad == 0 {
		S = R
		goto K
	}
	a5 = a4
	goto J
ac:
	R = float64(1)
	goto ad
t:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if dz == 1 {
		af = b + 1424
		goto ae
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	Fn1523(m, b+3488, b+576)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	af = b + 3488
ae:
	k = *(*float64)(unsafe.Add(a, uint32(af)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	a9 = base.F64_convert_i32_u(ah & 1206910976)
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = a9
	if aq != 9 {
		goto ah
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	Fn1996(m, b+1392, b+544)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
ai:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if dI == 1 {
		ai = b + 1392
		goto aj
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	Fn1523(m, b+3488, b+528)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ai = b + 3488
aj:
	l = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ak
	}
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
al:
	if base.F64_ne(a9, base.F64_convert_i32_u(ak&1206910976)) != 0 {
		goto am
	}
	bc = float64(0)
an:
	r = bc
	goto M
o:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dw
	Fn3806(m, b+3488, b+592, 48512, 1575152)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dy
	goto t
L:
	if B != 9 {
		goto o
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ds
	Fn1996(m, b+3488, b+608)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = du
	goto t
af:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ag = 0
		goto ao
	}
	a7 = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a7)), k)
	if base.F64_lt(T, float64(0)) != 0 {
		goto ap
	}
	a8 = T
aq:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
ao:
	ah = ag
	goto ag
ap:
	a8 = base.F64_add(T, a7)
	goto aq
ah:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dF
	Fn3806(m, b+3488, b+560, 48512, 1575224)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dH
	goto ai
ak:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aj = 0
		goto ar
	}
	ba = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), ba)), l)
	if base.F64_lt(U, float64(0)) != 0 {
		goto as
	}
	bb = U
at:
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
ar:
	ak = aj
	goto al
as:
	bb = base.F64_add(U, ba)
	goto at
am:
	bc = float64(1)
	goto an
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = e
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))))
	eK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	bg = eK
	q = dP
	goto R
P:
	bf = float64(0)
	goto Q
f:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dT
	Fn3806(m, b+3488, b+336, 159640, 1575440)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aF
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l2))) = aF
	if base.I32_wrap_i64(H) == 7 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4607182418800017408
av:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	Fn1367(m, b+1392, l1, b+320)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
aw:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = I
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dW
	if 1 < uint64(I+-1) {
		goto ax
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto u
	}
	goto b
S:
	if q == 0 {
		goto f
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	b8 = Fn3680(m, b+352)
	a = m.M
	if b8 != 0 {
		goto b
	}
	goto f
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = base.I32_trunc_sat_f64_u(eL)
	if an != 0 {
		goto ay
	}
	bj = float64(0)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = bj
	if an == 0 {
		goto aw
	}
	goto av
ay:
	bj = float64(1)
	goto az
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	cc = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = uint8(cc)
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aG
	goto b
ax:
	if I == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dY
	cb = Fn3680(m, b+304)
	a = m.M
	if cb == 0 {
		goto b
	}
	goto u
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = 0
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l2))) = aH
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aI
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[36]))
	ao = Fn3674(m, cf, 6)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = ao + ch
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cg + 233
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ao)
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aJ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d3
	Fn36(m, b+3488, b+272, l1, b+256, b+240, b+224)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = J
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d4
	if 1 < uint64(J+-1) {
		goto aA
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bo = float64(0)
	if base.F64_gt(bn, bo)|base.F64_lt(bn, bo) != 1 {
		goto i
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))))
	eM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aK
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d9
	Fn2483(m, b+3488, b+192, b+176)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = K
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ea
	if 1 < uint64(K+-1) {
		goto aB
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) != 1 {
		goto j
	}
w:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ei
	if 1 < uint64(L+-1) {
		goto aC
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto d
	}
	goto c
T:
	if u&255 == 0 {
		goto c
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d0
	cd = Fn3680(m, b+288)
	a = m.M
	if cd == 0 {
		goto c
	}
	goto q
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 4681024520209825792
	goto v
aA:
	if J == 0 {
		goto i
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d6
	cj = Fn3680(m, b+208)
	a = m.M
	if cj != 0 {
		goto v
	}
	goto i
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	eN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eN
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aL
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	Fn2483(m, b+3488, b+144, b+128)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eh
	goto w
aB:
	if K == 0 {
		goto j
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ec
	cl = Fn3680(m, b+160)
	a = m.M
	if cl != 0 {
		goto w
	}
	goto j
d:
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))))
	eO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	el = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	Fn2492(m, b+3488, b+96, b+80)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	Fn3806(m, b+3488, b+64, 84560, 1575872)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn3806(m, b+1264, b+48, 84576, 1575944)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aN = 4686685630703337472
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	Fn2464(m, b+3488, b+32, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto c
aC:
	if L == 0 {
		goto d
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ek
	cn = Fn3680(m, b+112)
	a = m.M
	if cn != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, R, f, bm, bn, bo, bp, bq, br, h, ah, r, ai, bs, bt, i int64
	var aj, S, T, bu, bv, ak, bw, bx, al, am, by, bz, an, ao, bA, bB int64
	var ap, aq, ar, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var as, z, b5, b6, b7, j, at, b8, b9, ca, cb, cc, au, cd, ce, av int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, k, aw, A, U int64
	var cH, cI, l, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4, c5, c6, c7, c8, ay, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, az int64
	var dF, dG, dH, dI, s, aA, dJ, dK, dL, dM, dN, aB, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, b, V, eh, d, B, aC, aD, t, ei, ej, aE, C, u, ek, D int32
	var aF, E, aG, W, el, em, aH, en, eo, ep, eq, er, es, aI, et, aJ int32
	var F, eu, ev, ew, aK, aL, ex, n, aM, e, ey, ez, eA, eB, aN, o int32
	var eC, eD, eE, aO, eF, eG, aP, eH, aQ, G, eI, eJ, eK, aR, X, eL int32
	var H, aS, Y, I, aT, Z, eM, eN, aU, aV, p, eO, eP, eQ, aW, eR int32
	var eS, eT, eU, eV, aX, eW, aY, J, eX, eY, eZ, aZ, a0, e0, e1, e2 int32
	var e3, g, e4, e5, e6, aa, K, L, ab, ac, N, q, O, a1, e7, a2 int32
	var e8, e9, fa, ad, fb, a3, a4, a5, ae, a6, af, fc, a7, fd, fe, ff int32
	var fg, fh, a8, a9, ba, fi, bb, bc, fj, bd, P, fk, fl, fm, be, bf int32
	var bg, bh, fn, fo int32
	var fp, fq, fr, fs, ft, bi, bj, fu, v, bk, Q, fv, w, fw, x, fx float64
	var y, fy, ag, bl, fz, fA float64
	c = 0
	eg = m.G0
	b = eg - 1408
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == c {
		goto v
	}
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if R != 7 {
		goto P
	}
	fq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fq) == 0 {
		goto v
	}
P:
	V = base.I32_wrap_i64(R)
	if uint32(V+-1) < 2 {
		goto w
	}
	if V == 195 {
		goto w
	}
	if V != 67 {
		goto Q
	}
w:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	Fn1909(m, b+1168, b+1088, b+1072, b+1056)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
R:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l1))) = br
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = d + base.I32_trunc_sat_f64_u(fp)
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC < 1 {
		goto x
	}
	aD = aC
	t = 0
S:
	if uint32(aD) <= uint32(t) {
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ei) <= uint32(t) {
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+ej+t<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	if r == 0 {
		goto b
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	C = base.I32_trunc_sat_f64_u(fr)
	if r != 7 {
		goto U
	}
	if C == 0 {
		goto b
	}
U:
	u = base.I32_wrap_i64(r)
	switch u + -33 {
	case 0:
		goto V
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto i
	case 3, 34:
		goto y
	case 39:
		goto W
	default:
	}
	if u != 195 {
		goto i
	}
y:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn1784(m, b+1328, b+288, 7)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	H = d + base.I32_trunc_sat_f64_u(fw)
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if aS < 1 {
		goto b
	}
	Y = d + C
	I = 0
	aT = aS
	Z = d
X:
	if uint32(aT) <= uint32(I) {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(eM) <= uint32(I) {
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Z+eN)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = A
	U = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	if base.I32_wrap_i64(A) != 1 {
		goto Z
	}
	switch u + -67 {
	case 0:
		goto z
	case 1, 2, 3, 4:
		goto aa
	case 5:
		goto ab
	default:
	}
	if u == 195 {
		goto z
	}
aa:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	Fn1759(m, b+1392, b+176, b+160)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cS
l:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c8
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if eV != 1 {
		goto ac
	}
	aX = base.I32_wrap_i64(ay)
	if aX == 72 {
		goto ad
	}
	if aX != 0 {
		goto ae
	}
	Fn3694(m, 42, 57176)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 4816)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bp
	goto R
a:
	return
af:
	Fn3694(m, 42, 57176)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
	m.G0 = b + 1408
	return
g:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ah
	goto h
T:
	if h&4398046511104 != 0 {
		aE = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
b:
	bg = t + 1
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg < bh {
		aD = bh
		t = bg
		goto S
	}
	goto x
A:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dA
	Fn1767(m, b+1344, b+512)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if e3 != 7 {
		goto b
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	g = d + base.I32_trunc_sat_f64_u(fy)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if e4 != 0 {
		goto ag
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = e5
ah:
	if aa < 1 {
		goto b
	}
	K = 0
	L = K
	ab = 8
	ac = K
	N = K
	q = K
ai:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if O != 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(N+a1)+16))))
	if e7&4 == 0 {
		goto m
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
	a2 = d + a1 + q*20
	a3 = a2
	a4 = a2 + 18
ak:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ag = base.F64_convert_i32_s(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(a5) & 255
	if O != 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = d + (N + a6)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if fc&1 == 0 {
		goto am
	}
	a8 = a6
	a9 = q*20 + 8
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	ba = *(*int32)(unsafe.Add(a, uint32(d+a9+a8)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ba)
	if ba != 0 {
		goto ao
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = az
d:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dN
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	if a5&255 != 1 {
		goto ap
	}
	bc = base.I32_wrap_i64(aB)
	if bc == 72 {
		goto aq
	}
	if bc != 0 {
		goto ar
	}
	Fn3694(m, 42, 57176)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn3694(m, 42, 57176)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 11 < uint32(u+-80) {
		goto A
	}
	goto y
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	bk = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bk
	n = d + C
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if aM < 1 {
		goto A
	}
	e = 0
at:
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ey) <= uint32(e) {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ez) <= uint32(e) {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b4 = *(*int64)(unsafe.Add(a, uint32(d+eA+e<<3)))
	if b4 == 0 {
		goto e
	}
	Q = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = Q
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b7
	Fn1867(m, b+1312, b+1040, b+1024)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bk
	if -1 < e {
		o = e
		goto au
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto av
	}
	aN = 0
aw:
	o = aN
au:
	if 2147483646 < uint32(o) {
		goto B
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(o)) != 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(eC) <= uint32(o) {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eD) <= uint32(o) {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+eE+o<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
o:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ce
ay:
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if eG != 1 {
		goto az
	}
	aP = base.I32_wrap_i64(av)
	if aP == 72 {
		goto aA
	}
	if aP != 0 {
		goto aB
	}
	Fn3694(m, 42, 57176)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
	Fn1597(m, b+1328, b+816)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	D = d + base.I32_trunc_sat_f64_u(fs)
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF < 1 {
		goto b
	}
	E = 0
	aG = aF
	W = d
aC:
	if uint32(aG) <= uint32(E) {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(el) <= uint32(E) {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(W+em)))
	if i == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(i) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	Fn1564(m, b+1280, b+800, b+784)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if eo != 0 {
		goto aE
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto c
	}
aE:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	al = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	Fn1777(m, b+1264, b+768, b+752, -2091850227)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(am+-1) {
		goto aF
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto C
	}
c:
	aK = E + 1
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK < aL {
		E = aK
		aG = aL
		W = W + 8
		goto aC
	}
	goto b
aG:
	Fn3694(m, 42, 57176)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aj
	goto q
aD:
	if i&4398046511104 != 0 {
		aH = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto q
C:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bB
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	Fn1766(m, b+1232, b+720, b+704, b+688)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if es != 1 {
		goto aH
	}
	aI = base.I32_wrap_i64(ar)
	if aI == 72 {
		goto aI
	}
	if aI != 0 {
		goto aJ
	}
	Fn3694(m, 42, 57176)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if am == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bz
	eq = Fn3680(m, b+736)
	a = m.M
	if eq == 0 {
		goto c
	}
	goto C
aH:
	if ar == 0 {
		goto aG
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	Fn1764(m, b+1200, b+672, b+656, b+640)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b3
	goto c
D:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bV
	goto c
aJ:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn1764(m, b+1200, b+560, b+544, b+528)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto D
aI:
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto E
	}
	F = base.I32_trunc_sat_f64_u(v)
aK:
	if 2147483646 < uint32(F) {
		goto F
	}
	if base.F64_ne(v, base.F64_convert_i32_u(F)) != 0 {
		goto F
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	Fn3771(m, base.I32_trunc_sat_f64_u(fu), F, b+576)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bF
aL:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bN
	goto D
E:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aM
	}
	aJ = 0
aN:
	F = aJ
	goto aK
aM:
	aJ = -1
	goto aN
F:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	Fn1764(m, b+1184, b+624, b+608, b+592)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aL
e:
	aR = e + 1
	if aR < e {
		goto aO
	}
	X = aR
aP:
	if X < aM {
		e = X
		goto at
	}
	goto i
av:
	aN = -1
	goto aw
n:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = au
	goto o
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = Q
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ca
	Fn1759(m, b+1392, b+1008, b+992)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cc
	goto ay
ax:
	if j&4398046511104 != 0 {
		aO = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
r:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cE
	goto e
az:
	if av == 0 {
		goto as
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	Fn1764(m, b+1232, b+976, b+960, b+944)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto r
aB:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	Fn1764(m, b+1232, b+864, b+848, b+832)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto r
aA:
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	w = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto G
	}
	G = base.I32_trunc_sat_f64_u(w)
aQ:
	if 2147483646 < uint32(G) {
		goto H
	}
	if base.F64_ne(w, base.F64_convert_i32_u(G)) != 0 {
		goto H
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	Fn3771(m, base.I32_trunc_sat_f64_u(fv), G, b+880)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ci
aR:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	goto r
G:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aS
	}
	aQ = 0
aT:
	G = aQ
	goto aQ
aS:
	aQ = -1
	goto aT
H:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	Fn1764(m, b+1216, b+928, b+912, b+896)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto aR
aO:
	X = 2147483647
	goto aP
aU:
	Fn3694(m, 42, 57176)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aw
	goto k
Y:
	if k&4398046511104 != 0 {
		aU = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
I:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c6
	goto l
f:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	goto I
s:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ax
	goto f
z:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	Fn1679(m, b+1216, b+240, b+224)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto l
Z:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	Fn1759(m, b+1392, b+272, b+256)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	goto l
ab:
	x = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto J
	}
	p = base.I32_trunc_sat_f64_u(x)
aV:
	if 2147483646 < uint32(p) {
		goto K
	}
	if base.F64_ne(x, base.F64_convert_i32_u(p)) != 0 {
		goto K
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(eO) <= uint32(p) {
		goto s
	}
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(eP) <= uint32(p) {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+eQ+p<<3)))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	goto f
J:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aX
	}
	aV = 0
aY:
	p = aV
	goto aV
aX:
	aV = -1
	goto aY
K:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	Fn1759(m, b+1200, b+208, b+192)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto I
aW:
	if l&4398046511104 != 0 {
		aW = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
t:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dy
	aZ = I + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ < a0 {
		I = aZ
		aT = a0
		Z = Z + 8
		goto X
	}
	goto b
ac:
	if ay == 0 {
		goto aU
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	Fn1764(m, b+1200, b+144, b+128, b+112)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto t
ae:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn1764(m, b+1200, b+32, b+16, b)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto t
ad:
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto L
	}
	J = base.I32_trunc_sat_f64_u(y)
aZ:
	if 2147483646 < uint32(J) {
		goto M
	}
	if base.F64_ne(y, base.F64_convert_i32_u(J)) != 0 {
		goto M
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	Fn3771(m, base.I32_trunc_sat_f64_u(fx), J, b+48)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dc
a0:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dk
	goto t
L:
	if base.F64_gt(y, float64(0)) != 0 {
		goto a1
	}
	aY = 0
a2:
	J = aY
	goto aZ
a1:
	aY = -1
	goto a2
M:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	Fn1764(m, b+1184, b+96, b+80, b+64)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto a0
ag:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aa = e6
	goto ah
m:
	be = 8
	bf = q + 1
	if aa != bf {
		L = L + 12
		ab = ab + be
		ac = ac + be
		N = N + 20
		q = bf
		goto ai
	}
	goto b
aj:
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[140]))
	fa = *(*int32)(unsafe.Add(a, uint32(d+e9+O*24)+8))
	ad = d + (L + fa)
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if fb&4 == e8 {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dE
	a3 = ad + 8
	a4 = ad + 17
	goto ak
a3:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(d+(q+bb+ac&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dL
	fz = *(*float64)(unsafe.Add(a, uint32(d+(bb+a7))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = fz
	goto d
am:
	bl = *(*float64)(unsafe.Add(a, uint32(af+8)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(af+17))))
	if s != 58 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	Fn3784(m, b+1392, b+464)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dK
	goto d
al:
	a7 = ab + q&-8
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[140]))
	ff = *(*int32)(unsafe.Add(a, uint32(d+fe+O*24)+8))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d+(L+ff)+16))))
	if fg&1 == fd {
		goto a3
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = fh
	a9 = a7
	goto an
ao:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dI
	Fn2475(m, b+1168, b+496, b+480)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto d
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bl
	goto d
u:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ed
	goto m
ap:
	if aB == 0 {
		goto af
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eb
	Fn1764(m, b+1248, b+448, b+432, b+416)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto u
ar:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d5
	Fn1764(m, b+1248, b+336, b+320, b+304)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto u
aq:
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if -1 < ae {
		P = ae
		goto a5
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto a6
	}
	bd = 0
a7:
	P = bd
a5:
	if 2147483646 < uint32(P) {
		goto N
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(P)) != 0 {
		goto N
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	Fn3771(m, base.I32_trunc_sat_f64_u(fA), P, b+352)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dR
O:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dZ
	goto u
a6:
	bd = -1
	goto a7
N:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dX
	Fn1764(m, b+1232, b+400, b+384, b+368)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto O
	goto O
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cy, oE, cz, fG, fH, fI, fJ, oF, cA, fK, fL, fM, fN, oG, cB, fO int64
	var fP, fQ, fR, oH, cC, fS, fT, fU, fV, oI, cD, fW, fX, fY, fZ, oJ int64
	var cE, f0, f1, f2, f3, oK, cF, f4, f5, f6, f7, oL, cG, f8, f9, ga int64
	var gb, oM, cH, gc, gd, ge, gf, oN, gg, oO, oP, bO, bP, oQ, oR, oS int64
	var cI, gh, gi, gj, gk, oT, cJ, gl, gm, gn, gp, oU, cK, gq, gr, gs int64
	var gt, cL, gu, oV, oW, cM, gv, gw, gx, gy, bQ, gz, gA, gB, oX, oY int64
	var cN, gC, gD, gE, gF, oZ, o0, o1, o2, cO, gG, gH, gI, gJ, o3, cP int64
	var gK, gL, gM, gN, o4, cQ, gO, gP, gQ, gR, gS, o5, cR, gT, gU, gV int64
	var gW, gX, bR, W, X, bS, Y, Z, o6, cS, gY, gZ, g0, g1, g2, aw int64
	var bT, g3, cT, o7, cU, cV, cW, o8, cX, cY, q, cZ, g4, r, g5, o9 int64
	var pa, bU, bV, pb, pc, g6, g7, pd, g8, pe, g9, ha, hb, pf, pg, hc int64
	var hd, ph, pi, pj, pk, pl, pm, he, hf, pn, hg, po, hh, hi, pp, pq int64
	var hj, hk, pr, ps, pt, pu, hl, hm, pv, hn, pw, ho, hp, px, py, hq int64
	var hr, pz, pA, pB, pC, hs, ht, pD, hu, pE, hv, hw, hx, pF, pG, hy int64
	var hz, pH, pI, pJ, pK, pL, pM, hA, hB, pN, hC, pO, hD, hE, hF, pP int64
	var pQ, hG, hH, pR, pS, pT, pU, hI, hJ, pV, hK, pW, hL, hM, pX, pY int64
	var pZ, p0, p1, p2, hN, hO, p3, hP, p4, hQ, hR, hS, p5, p6, hT, hU int64
	var p7, p8, p9, qa, hV, hW, qb, hX, qc, hY, hZ, qd, qe, qf, qg, qh int64
	var qi, qj, bW, h0, h1, c0, h2, qk, ql, h3, h4, qm, qn, h5, qo, qp int64
	var h6, h7, qq, qr, qs, qt, qu, qv, qw, qx, h8, qy, qz, h9, ia, qA int64
	var qB, qC, qD, qE, qF, qG, qH, ib, qI, qJ, ic, id, ie, qK, qL, qM int64
	var qN, qO, qP, ig, ih, qQ, ii, qR, ij, ik, qS, qT, qU, qV, bX, c1 int64
	var c2, il, s, im, qW, qX, bY, bZ, in, t, io, qY, qZ, b0, b1, q0 int64
	var q1, q2, q3, ip, iq, q4, q5, ir, q6, is, q7, q8, q9, ra, rb, rc int64
	var L, N, it, iu, iv, iw, ix, u, iy, rd, re, b2, b3, rf, rg, rh int64
	var ri, rj, rk, iz, v, iA, rl, rm, b4, b5, rn, ro, rp, rq, rr, rs int64
	var iB, w, iC, rt, ru, b6, b7, rv, rw, rx, ry, rz, rA, iD, x, iE int64
	var rB, rC, b8, b9, rD, rE, rF, rG, rH, rI, D, E, rJ, rK, rL, rM int64
	var rN, aa, F, i, c3, iF, iG, iH, iI, rO, iJ, iK, G, p, rP, rQ int64
	var rR, rS, rT, rU, ca, y, h, c4, iL, iM, iN, H, ab, O, c5, iO int64
	var iP, rV, c6, rW, c7, ax, ay, iQ, iR, rX, rY, iS, iT, rZ, r0, az int64
	var aA, r1, r2, r3, r4, P, e, f int64
	var r5, b, iU, iV, ac, z, iW, c8, r6, r7, iX, iY, c9, r8, r9, da int32
	var iZ, aB, db, dc, i0, i1, aC, dd, de, sa, sb, i2, i3, df, sc, sd int32
	var dg, i4, aD, dh, di, i5, i6, ad, c, i7, dj, se, sf, i8, i9, dk int32
	var sg, sh, dl, ja, aE, dm, dn, jb, jc, jd, do, si, sj, je, jf, dp int32
	var sk, sl, dq, jg, aF, dr, ds, jh, ji, jj, dt, sm, sn, jk, jl, du int32
	var so, sp, dv, jm, aG, dw, dx, jn, jo, jp, jq, dy, sq, sr, jr, js int32
	var dz, ss, st, dA, jt, aH, dB, dC, ju, jv, jw, dD, su, sv, jx, jy int32
	var dE, sw, sx, dF, jz, aI, dG, dH, jA, jB, jC, dI, sy, sz, jD, jE int32
	var dJ, sA, sB, dK, jF, aJ, dL, dM, jG, jH, jI, dN, sC, sD, jJ, jK int32
	var dO, sE, sF, dP, jL, aK, dQ, dR, jM, jN, jO, cb, jP, sG, sH, sI int32
	var aL, jQ, Q, jR, dS, sJ, sK, jS, jT, dT, sL, sM, dU, jU, aM, dV int32
	var dW, jV, jW, jX, dX, sN, sO, jY, jZ, dY, sP, sQ, dZ, j0, aN, d0 int32
	var d1, j1, j2, j3, d2, sR, sS, j4, j5, d3, sT, sU, d4, j6, aO, d5 int32
	var d6, j7, j8, j9, sV, cc, d7, sW, sX, ka, kb, d8, sY, sZ, d9, kc int32
	var aP, ea, eb, kd, ke, ae, s0, s1, s2, ec, s3, s4, kf, kg, ed, s5 int32
	var s6, ee, kh, aQ, ef, eg, ki, kj, kk, kl, km, cd, eh, s7, s8, ei int32
	var ej, kn, ko, kp, ek, s9, ta, el, kq, aR, em, en, kr, ks, kt, ku int32
	var aS, eo, tb, tc, kv, kw, ep, td, te, eq, kx, aT, er, es, ky, kz int32
	var et, kA, eu, ev, tf, tg, kB, kC, ew, th, ti, ex, kD, aU, ey, ez int32
	var kE, kF, eA, eB, tj, tk, kG, kH, eC, tl, tm, eD, kI, aV, eE, eF int32
	var kJ, kK, eG, kL, kM, kN, kO, kP, kQ, R, eH, ce, cf, cg, kR, kS int32
	var tn, kT, eI, aW, eJ, eK, af, ag, A, ah, I, kU, to, kV, kW, kX int32
	var eL, tp, kY, tq, ai, aj, ak, al, am, eM, tr, ts, kZ, k0, eN, tt int32
	var tu, eO, k1, aX, eP, eQ, k2, k3, S, eR, k4, eS, eT, k5, ch, ci int32
	var cj, tv, k6, k7, eU, eV, eW, eX, tw, eY, eZ, e0, e1, ck, e2, T int32
	var aY, k8, tx, aZ, k9, la, ty, a0, lb, lc, ld, le, lf, tz, a1, lg int32
	var lh, tA, a2, li, lj, lk, ll, lm, tB, a3, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, e3, lA, lB, lC, lD, lE, lF, e4, J int32
	var lG, tC, a4, lH, lI, lJ, lK, lL, e5, tD, a5, lM, lN, tE, a6, lO int32
	var lP, lQ, lR, lS, e6, tF, a7, lT, lU, cl, tG, a8, lV, lW, lX, lY int32
	var cm, lZ, l4, tH, a9, l5, l6, l7, l8, l9, tI, ba, ma, mb, cn, tJ int32
	var bb, mc, md, me, mf, e7, e8, bc, mg, tK, e9, fa, mh, fb, tL, fc int32
	var co, fd, fe, cp, mi, mj, mk, ml, mm, cq, cr, ff, mn, fg, fh, fi int32
	var mo, mp, mq, bd, an, mr, ms, cs, fj, tM, B, mt, mu, ao, mv, ct int32
	var mw, mx, fk, my, mz, fl, mA, mB, mC, tN, tO, mD, mE, mF, d, mG int32
	var be, bf, ap, mH, fm, C, k, U, mI, fn, mJ, mK, mL, mM, mN, tP int32
	var V, fo, mO, cu, mP, fp, cv, mQ, mR, mS, mT, aq, bg, fq, mU, mV int32
	var tQ, cw, fr, mW, mX, tR, mY, mZ, m0, m1, m2, m3, tS, ar, bh, l int32
	var as, m4, tT, bi, m5, m6, m7, m8, fs, m9, ft, tU, bj, na, nb, tV int32
	var nc, bk, nd, ne, fu, nf, fv, tW, bl, ng, nh, tX, ni, bm, nj, nk int32
	var cx, nl, fw, tY, bn, nm, nn, tZ, no, bo, np, t0, bp, nq, nr, ns int32
	var nt, nu, bq, nv, nw, t1, K, nx, n, ny, nz, nA, nB, br, t2, bs int32
	var nC, nD, o, nE, nF, nG, nH, bt, t3, bu, nI, nJ, t4, nK, bv, nL int32
	var t5, nM, bw, nN, t6, nO, bx, nP, fx, nQ, t7, by, nR, nS, t8, nT int32
	var bz, nU, t9, bA, nV, nW, ua, nX, bB, nY, ub, bC, nZ, n0, uc, n1 int32
	var bD, n2, ud, bE, n3, n4, ue, n5, bF, n6, uf, n7, bG, n8, ug, n9 int32
	var bH, oa, ob, oc, od, oe, at, fy, uh, of, ui, og, bI, oh, uj, oi int32
	var bJ, oj, ok, ol, om, on, au, oo, op, oq, or, os, ot, av, bK, uk int32
	var fz, fA, j, ou, ul, g, ov, ow, ox, oy, bL, um, fB, fC, fD int32
	var fE, oz, oA, bM, fF, oB, oC, bN, oD float64
	_ = uh
	cy = 0
	r5 = m.G0
	b = r5 - 9088
	m.G0 = b
	switch l2 {
	case 0:
		ac = -149
		z = 24
		iW = 0
		goto i
	case 1:
		goto ar
	case 2:
		goto as
	default:
		e = cy
		f = cy
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	m.G0 = b + 9088
	return
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c8 == r6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c8 + 1
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	aC = r7
au:
	if uint32(aC+-9) < 5 {
		goto i
	}
	switch aC + -32 {
	case 0:
		goto i
	default:
	case 11, 13:
		goto av
	}
	ad = aC
	c = 1
G:
	i7 = ad & -33
	if i7 != 73 {
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dj == se {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dj + 1
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	jd = sf
ay:
	if jd&-33 != 78 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	si = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if do == si {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = do + 1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	jj = sj
aA:
	if jj&-33 != 70 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dt == sm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dt + 1
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	jp = sn
aC:
	jq = jp & -33
	if jq != 73 {
		jP = -3
		goto aD
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dy == sq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy + 1
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	jw = sr
aF:
	if jw&-33 == 78 {
		goto aG
	}
	cb = -4
p:
	if l3 == 0 {
		goto e
	}
	jP = cb
aD:
	oN = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oN < 0 {
		goto j
	}
	sG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sG + -1
	if l3 == 0 {
		goto j
	}
	if jq != 73 {
		goto j
	}
	sH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sH + jP + 3
j:
	sI = m.G0
	aL = sI - 16
	m.G0 = aL
	jQ = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(c), math.Float32frombits(uint32(0x7f800000))))
	Q = jQ & 2147483647
	if 2130706431 < uint32(Q+-8388608) {
		goto aH
	}
	bO = base.I64_extend_i32_u(Q)<<25 + 4575657221408423936
	bP = 0
q:
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO | base.I64_extend_i32_u(jQ&-2147483648)<<32
	m.G0 = aL + 16
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	oR = *(*int64)(unsafe.Add(a, uint32(b)))
	e = oR
	f = oQ
	goto a
H:
	ac = iU
	z = iV
	iW = 1
	goto i
as:
	iU = -16494
	iV = 113
	goto H
ar:
	iU = -1074
	iV = 53
	goto H
av:
	if aC == 45 {
		goto aI
	}
	dd = 1
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if de == sa {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = de + 1
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ad = sb
	c = dd
	goto G
at:
	oE = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cz = oE + base.I64_extend_i32_s(iX-iY)
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fG == 0 {
		goto aL
	}
	if fG <= cz {
		da = iX
		iZ = iY
		goto aM
	}
aL:
	c9 = Fn2438(m, l1)
	a = m.M
	if -1 < c9 {
		goto aN
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	da = r8
	iZ = r9
aM:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = da
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cz + base.I64_extend_i32_s(iZ-da)
	i1 = -1
aO:
	aC = i1
	goto au
aN:
	fH = cz + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fI == 0 {
		dc = db
		goto I
	}
	fJ = fI - fH
	if base.I64_extend_i32_s(db-aB) <= fJ {
		dc = db
		goto I
	}
	dc = aB + base.I32_wrap_i64(fJ)
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dc
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fH + base.I64_extend_i32_s(i0-aB)
	if uint32(i0) < uint32(aB) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(aB+-1))) = uint8(c9)
aP:
	i1 = c9
	goto aO
aI:
	dd = -1
	goto aJ
aK:
	oF = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cA = oF + base.I64_extend_i32_s(i2-i3)
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fK == 0 {
		goto aQ
	}
	if fK <= cA {
		dg = i2
		i4 = i3
		goto aR
	}
aQ:
	df = Fn2438(m, l1)
	a = m.M
	if -1 < df {
		goto aS
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dg = sc
	i4 = sd
aR:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dg
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cA + base.I64_extend_i32_s(i4-dg)
	i6 = -1
aT:
	ad = i6
	c = dd
	goto G
aS:
	fL = cA + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fM == 0 {
		di = dh
		goto J
	}
	fN = fM - fL
	if base.I64_extend_i32_s(dh-aD) <= fN {
		di = dh
		goto J
	}
	di = aD + base.I32_wrap_i64(fN)
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = di
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fL + base.I64_extend_i32_s(i5-aD)
	if uint32(i5) < uint32(aD) {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(aD+-1))) = uint8(df)
aU:
	i6 = df
	goto aT
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	um = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(um - fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		fD = fC
		goto K
	}
	if base.I64_extend_i32_s(fC-fB) <= P {
		fD = fC
		goto K
	}
	fD = fB + base.I32_wrap_i64(P)
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fD
	e = P
	f = 0
	goto a
aV:
	if ad != 48 {
		goto aW
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ec == s3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ec + 1
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	kk = s4
aY:
	if kk&-33 != 88 {
		goto aZ
	}
	Fn2444(m, b+16, l1, z, ac, c, l3)
	a = m.M
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = o0
	f = oZ
	goto a
e:
	gB = 0
	oX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oX < gB {
		goto a0
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s2 + -1
a0:
	*(*int32)(unsafe.Add(a, _consts[141])) = 28
	P = gB
	goto r
aw:
	if i7 != 78 {
		goto aV
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dS == sJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dS + 1
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jX = sK
a2:
	if jX&-33 != 65 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dX == sN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dX + 1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	j3 = sO
a4:
	if j3&-33 != 78 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d2 == sR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d2 + 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	j9 = sS
a6:
	if j9 != 40 {
		goto a7
	}
	cc = 1
a8:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d7 == sW {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d7 + 1
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	ae = sX
ba:
	if uint32(ae+-48) < 10 {
		goto s
	}
	if uint32(ae+-65) < 26 {
		goto s
	}
	if ae == 95 {
		goto s
	}
	if 26 <= uint32(ae+-97) {
		goto bb
	}
s:
	cc = cc + 1
	goto a8
ax:
	oG = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cB = oG + base.I64_extend_i32_s(i8-i9)
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fO == 0 {
		goto bc
	}
	if fO <= cB {
		dl = i8
		ja = i9
		goto bd
	}
bc:
	dk = Fn2438(m, l1)
	a = m.M
	if -1 < dk {
		goto be
	}
	sg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dl = sg
	ja = sh
bd:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dl
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cB + base.I64_extend_i32_s(ja-dl)
	jc = -1
bf:
	jd = jc
	goto ay
be:
	fP = cB + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fQ == 0 {
		dn = dm
		goto L
	}
	fR = fQ - fP
	if base.I64_extend_i32_s(dm-aE) <= fR {
		dn = dm
		goto L
	}
	dn = aE + base.I32_wrap_i64(fR)
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dn
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fP + base.I64_extend_i32_s(jb-aE)
	if uint32(jb) < uint32(aE) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(aE+-1))) = uint8(dk)
bg:
	jc = dk
	goto bf
az:
	oH = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	je = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cC = oH + base.I64_extend_i32_s(je-jf)
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fS == 0 {
		goto bh
	}
	if fS <= cC {
		dq = je
		jg = jf
		goto bi
	}
bh:
	dp = Fn2438(m, l1)
	a = m.M
	if -1 < dp {
		goto bj
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dq = sk
	jg = sl
bi:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dq
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cC + base.I64_extend_i32_s(jg-dq)
	ji = -1
bk:
	jj = ji
	goto aA
bj:
	fT = cC + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fU == 0 {
		ds = dr
		goto M
	}
	fV = fU - fT
	if base.I64_extend_i32_s(dr-aF) <= fV {
		ds = dr
		goto M
	}
	ds = aF + base.I32_wrap_i64(fV)
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ds
	jh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fT + base.I64_extend_i32_s(jh-aF)
	if uint32(jh) < uint32(aF) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(aF+-1))) = uint8(dp)
bl:
	ji = dp
	goto bk
aB:
	oI = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cD = oI + base.I64_extend_i32_s(jk-jl)
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fW == 0 {
		goto bm
	}
	if fW <= cD {
		dv = jk
		jm = jl
		goto bn
	}
bm:
	du = Fn2438(m, l1)
	a = m.M
	if -1 < du {
		goto bo
	}
	so = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dv = so
	jm = sp
bn:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dv
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cD + base.I64_extend_i32_s(jm-dv)
	jo = -1
bp:
	jp = jo
	goto aC
bo:
	fX = cD + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fY == 0 {
		dx = dw
		goto N
	}
	fZ = fY - fX
	if base.I64_extend_i32_s(dw-aG) <= fZ {
		dx = dw
		goto N
	}
	dx = aG + base.I32_wrap_i64(fZ)
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dx
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fX + base.I64_extend_i32_s(jn-aG)
	if uint32(jn) < uint32(aG) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(aG+-1))) = uint8(du)
bq:
	jo = du
	goto bp
aE:
	oJ = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	js = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cE = oJ + base.I64_extend_i32_s(jr-js)
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f0 == 0 {
		goto br
	}
	if f0 <= cE {
		dA = jr
		jt = js
		goto bs
	}
br:
	dz = Fn2438(m, l1)
	a = m.M
	if -1 < dz {
		goto bt
	}
	ss = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	st = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dA = ss
	jt = st
bs:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dA
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cE + base.I64_extend_i32_s(jt-dA)
	jv = -1
bu:
	jw = jv
	goto aF
bt:
	f1 = cE + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f2 == 0 {
		dC = dB
		goto O
	}
	f3 = f2 - f1
	if base.I64_extend_i32_s(dB-aH) <= f3 {
		dC = dB
		goto O
	}
	dC = aH + base.I32_wrap_i64(f3)
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dC
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f1 + base.I64_extend_i32_s(ju-aH)
	if uint32(ju) < uint32(aH) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(aH+-1))) = uint8(dz)
bv:
	jv = dz
	goto bu
aG:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	su = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dD == su {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dD + 1
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	jC = sv
bx:
	if jC&-33 == 73 {
		goto by
	}
	cb = -5
	goto p
bw:
	oK = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cF = oK + base.I64_extend_i32_s(jx-jy)
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f4 == 0 {
		goto bz
	}
	if f4 <= cF {
		dF = jx
		jz = jy
		goto bA
	}
bz:
	dE = Fn2438(m, l1)
	a = m.M
	if -1 < dE {
		goto bB
	}
	sw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dF = sw
	jz = sx
bA:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dF
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cF + base.I64_extend_i32_s(jz-dF)
	jB = -1
bC:
	jC = jB
	goto bx
bB:
	f5 = cF + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f6 == 0 {
		dH = dG
		goto P
	}
	f7 = f6 - f5
	if base.I64_extend_i32_s(dG-aI) <= f7 {
		dH = dG
		goto P
	}
	dH = aI + base.I32_wrap_i64(f7)
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dH
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f5 + base.I64_extend_i32_s(jA-aI)
	if uint32(jA) < uint32(aI) {
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(aI+-1))) = uint8(dE)
bD:
	jB = dE
	goto bC
by:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dI == sy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dI + 1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	jI = sz
bF:
	if jI&-33 == 84 {
		goto bG
	}
	cb = -6
	goto p
bE:
	oL = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cG = oL + base.I64_extend_i32_s(jD-jE)
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f8 == 0 {
		goto bH
	}
	if f8 <= cG {
		dK = jD
		jF = jE
		goto bI
	}
bH:
	dJ = Fn2438(m, l1)
	a = m.M
	if -1 < dJ {
		goto bJ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dK = sA
	jF = sB
bI:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dK
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cG + base.I64_extend_i32_s(jF-dK)
	jH = -1
bK:
	jI = jH
	goto bF
bJ:
	f9 = cG + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ga == 0 {
		dM = dL
		goto Q
	}
	gb = ga - f9
	if base.I64_extend_i32_s(dL-aJ) <= gb {
		dM = dL
		goto Q
	}
	dM = aJ + base.I32_wrap_i64(gb)
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dM
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f9 + base.I64_extend_i32_s(jG-aJ)
	if uint32(jG) < uint32(aJ) {
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(aJ+-1))) = uint8(dJ)
bL:
	jH = dJ
	goto bK
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dN == sC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN + 1
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	jO = sD
bN:
	if jO&-33 == 89 {
		goto j
	}
	cb = -7
	goto p
bM:
	oM = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cH = oM + base.I64_extend_i32_s(jJ-jK)
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gc == 0 {
		goto bO
	}
	if gc <= cH {
		dP = jJ
		jL = jK
		goto bP
	}
bO:
	dO = Fn2438(m, l1)
	a = m.M
	if -1 < dO {
		goto bQ
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dP = sE
	jL = sF
bP:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dP
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cH + base.I64_extend_i32_s(jL-dP)
	jN = -1
bR:
	jO = jN
	goto bN
bQ:
	gd = cH + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ge == 0 {
		dR = dQ
		goto R
	}
	gf = ge - gd
	if base.I64_extend_i32_s(dQ-aK) <= gf {
		dR = dQ
		goto R
	}
	dR = aK + base.I32_wrap_i64(gf)
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dR
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gd + base.I64_extend_i32_s(jM-aK)
	if uint32(jM) < uint32(aK) {
		goto bS
	}
	*(*uint8)(unsafe.Add(a, uint32(aK+-1))) = uint8(dO)
bS:
	jN = dO
	goto bR
aH:
	if !(uint32(Q) < 2139095040) {
		bO = base.I64_extend_i32_u(Q)<<25 | 9223090561878065152
		bP = 0
		goto q
	}
	if Q == 0 {
		gg = 0
		bO = gg
		bP = gg
		goto q
	}
	jR = (base.I32_clz(Q) + 56) & 63
	Fn3865(m, aL, base.I64_extend_i32_u(Q), 0, jR+89)
	a = m.M
	oO = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	oP = *(*int64)(unsafe.Add(a, uint32(aL)))
	bO = oO ^ 281474976710656 | base.I64_extend_i32_u(16257-jR)<<48
	bP = oP
	goto q
a1:
	oS = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cI = oS + base.I64_extend_i32_s(jS-jT)
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto bT
	}
	if gh <= cI {
		dU = jS
		jU = jT
		goto bU
	}
bT:
	dT = Fn2438(m, l1)
	a = m.M
	if -1 < dT {
		goto bV
	}
	sL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dU = sL
	jU = sM
bU:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dU
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cI + base.I64_extend_i32_s(jU-dU)
	jW = -1
bW:
	jX = jW
	goto a2
bV:
	gi = cI + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gj == 0 {
		dW = dV
		goto S
	}
	gk = gj - gi
	if base.I64_extend_i32_s(dV-aM) <= gk {
		dW = dV
		goto S
	}
	dW = aM + base.I32_wrap_i64(gk)
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dW
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gi + base.I64_extend_i32_s(jV-aM)
	if uint32(jV) < uint32(aM) {
		goto bX
	}
	*(*uint8)(unsafe.Add(a, uint32(aM+-1))) = uint8(dT)
bX:
	jW = dT
	goto bW
a3:
	oT = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cJ = oT + base.I64_extend_i32_s(jY-jZ)
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gl == 0 {
		goto bY
	}
	if gl <= cJ {
		dZ = jY
		j0 = jZ
		goto bZ
	}
bY:
	dY = Fn2438(m, l1)
	a = m.M
	if -1 < dY {
		goto b0
	}
	sP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dZ = sP
	j0 = sQ
bZ:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dZ
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cJ + base.I64_extend_i32_s(j0-dZ)
	j2 = -1
b1:
	j3 = j2
	goto a4
b0:
	gm = cJ + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gn == 0 {
		d1 = d0
		goto T
	}
	gp = gn - gm
	if base.I64_extend_i32_s(d0-aN) <= gp {
		d1 = d0
		goto T
	}
	d1 = aN + base.I32_wrap_i64(gp)
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d1
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gm + base.I64_extend_i32_s(j1-aN)
	if uint32(j1) < uint32(aN) {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(aN+-1))) = uint8(dY)
b2:
	j2 = dY
	goto b1
a5:
	oU = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cK = oU + base.I64_extend_i32_s(j4-j5)
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gq == 0 {
		goto b3
	}
	if gq <= cK {
		d4 = j4
		j6 = j5
		goto b4
	}
b3:
	d3 = Fn2438(m, l1)
	a = m.M
	if -1 < d3 {
		goto b5
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d4 = sT
	j6 = sU
b4:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d4
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cK + base.I64_extend_i32_s(j6-d4)
	j8 = -1
b6:
	j9 = j8
	goto a6
b5:
	gr = cK + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gs == 0 {
		d6 = d5
		goto U
	}
	gt = gs - gr
	if base.I64_extend_i32_s(d5-aO) <= gt {
		d6 = d5
		goto U
	}
	d6 = aO + base.I32_wrap_i64(gt)
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d6
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gr + base.I64_extend_i32_s(j7-aO)
	if uint32(j7) < uint32(aO) {
		goto b7
	}
	*(*uint8)(unsafe.Add(a, uint32(aO+-1))) = uint8(d3)
b7:
	j8 = d3
	goto b6
a7:
	cL = 0
	gu = 9223231299366420480
	oV = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oV < cL {
		e = cL
		f = gu
		goto a
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sV + -1
	e = cL
	f = gu
	goto a
bb:
	bQ = 9223231299366420480
	if ae == 41 {
		e = cy
		f = bQ
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gz < 0 {
		goto b8
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s0 + -1
b8:
	if l3 == 0 {
		goto b9
	}
	if cc != 0 {
		goto ca
	}
	e = 0
	f = bQ
	goto a
a9:
	oW = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cM = oW + base.I64_extend_i32_s(ka-kb)
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv == 0 {
		goto cb
	}
	if gv <= cM {
		d9 = ka
		kc = kb
		goto cc
	}
cb:
	d8 = Fn2438(m, l1)
	a = m.M
	if -1 < d8 {
		goto cd
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d9 = sY
	kc = sZ
cc:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d9
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cM + base.I64_extend_i32_s(kc-d9)
	ke = -1
ce:
	ae = ke
	goto ba
cd:
	gw = cM + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gx == 0 {
		eb = ea
		goto V
	}
	gy = gx - gw
	if base.I64_extend_i32_s(ea-aP) <= gy {
		eb = ea
		goto V
	}
	eb = aP + base.I32_wrap_i64(gy)
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eb
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gw + base.I64_extend_i32_s(kd-aP)
	if uint32(kd) < uint32(aP) {
		goto cf
	}
	*(*uint8)(unsafe.Add(a, uint32(aP+-1))) = uint8(d8)
cf:
	ke = d8
	goto ce
b9:
	*(*int32)(unsafe.Add(a, _consts[141])) = 28
	P = 0
	goto r
ca:
	gA = 0
	if !(gA <= gz) {
		e = 0
		f = bQ
		goto a
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s1 - cc
	e = gA
	f = bQ
	goto a
t:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = kR
	kS = R + -48
	tn = base.B2i32(R == 46)
	if R == 46 {
		goto W
	}
	if uint32(kS) <= 9 {
		goto W
	}
	kT = 0
	eS = R
	g2 = bR
	aw = 0
	eT = ce
	k5 = cg
	ch = kR
	ci = kT
	cj = kT
cg:
	if k5 != 0 {
		goto ch
	}
	bT = aw
ci:
	if eT == 0 {
		goto X
	}
	if eS&-33 != 69 {
		goto X
	}
	g3 = Fn2445(m, l1, l3)
	a = m.M
	if g3 != int64(-9223372036854775807-1) {
		cU = g3
		goto Y
	}
	if l3 == 0 {
		goto Z
	}
	cT = 0
	o7 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o7 < cT {
		cU = cT
		goto Y
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tv + -1
	cU = cT
Y:
	q = cU + bT
	cZ = aw
	ck = ch
	e2 = ci
	T = cj
cj:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+896))
	if aY != 0 {
		goto ck
	}
	k8 = b + 32
	tx = m.G0
	aZ = tx - 16
	m.G0 = aZ
	g4 = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(c)))
	r = g4 & 9223372036854775807
	if 9214364837600034815 < uint64(r+-4503599627370496) {
		goto cl
	}
	bU = int64(uint64(r)>>4) + 4323455642275676160
	bV = r << 60
u:
	*(*int64)(unsafe.Add(a, uint32(k8))) = bV
	*(*int64)(unsafe.Add(a, uint32(k8)+8)) = bU | g4&int64(-9223372036854775807-1)
	m.G0 = aZ + 16
	pb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = pc
	f = pb
	goto a
aa:
	R = kM
	bR = 0
	eH = kN
	ce = kO
	cf = kP
	cg = kQ
	goto t
ab:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ev == tf {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ev + 1
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	eA = tg
cn:
	if eA == 48 {
		goto co
	}
	kM = eA
	kN = et
	kO = kA
	kP = eu
	kQ = 1
	goto aa
ac:
	ku = eh - z
	aS = kt
ad:
	if aS == 48 {
		goto cp
	}
	if aS != 46 {
		goto cq
	}
	et = eh
	kA = 1
	eu = ku
	goto ab
cr:
	o2 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cO = o2 + base.I64_extend_i32_s(ko-kp)
	gG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gG == 0 {
		goto cs
	}
	if gG <= cO {
		el = ko
		kq = kp
		goto ct
	}
cs:
	ek = Fn2438(m, l1)
	a = m.M
	if -1 < ek {
		goto cu
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = s9
	kq = ta
ct:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = el
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cO + base.I64_extend_i32_s(kq-el)
	ks = -1
cv:
	kt = ks
	goto ac
aW:
	ei = 0
	ej = ei - ac
	kn = ej - z
	if ad == 46 {
		et = ej
		kA = ei
		eu = kn
		goto ab
	}
	R = ad
	bR = 0
	eH = ej
	ce = ei
	cf = kn
	cg = 0
	goto t
aX:
	oY = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cN = oY + base.I64_extend_i32_s(kf-kg)
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gC == 0 {
		goto cw
	}
	if gC <= cN {
		ee = kf
		kh = kg
		goto cx
	}
cw:
	ed = Fn2438(m, l1)
	a = m.M
	if -1 < ed {
		goto cy
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ee = s5
	kh = s6
cx:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ee
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cN + base.I64_extend_i32_s(kh-ee)
	kj = -1
cz:
	kk = kj
	goto aY
cy:
	gD = cN + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gE == 0 {
		eg = ef
		goto ae
	}
	gF = gE - gD
	if base.I64_extend_i32_s(ef-aQ) <= gF {
		eg = ef
		goto ae
	}
	eg = aQ + base.I32_wrap_i64(gF)
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eg
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gD + base.I64_extend_i32_s(ki-aQ)
	if uint32(ki) < uint32(aQ) {
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(aQ+-1))) = uint8(ed)
cA:
	kj = ed
	goto cz
aZ:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o1 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o1 < 0 {
		cd = kl
		goto cB
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = km
	cd = km
cB:
	eh = 0 - ac
	s7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cd == s7 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cd + 1
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	kt = s8
	goto ac
cu:
	gH = cO + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gI == 0 {
		en = em
		goto af
	}
	gJ = gI - gH
	if base.I64_extend_i32_s(em-aR) <= gJ {
		en = em
		goto af
	}
	en = aR + base.I32_wrap_i64(gJ)
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = en
	kr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gH + base.I64_extend_i32_s(kr-aR)
	if uint32(kr) < uint32(aR) {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(aR+-1))) = uint8(ek)
cC:
	ks = ek
	goto cv
cq:
	kM = aS
	kN = eh
	kO = 1
	kP = ku
	kQ = 0
	goto aa
cp:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eo != tb {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eo + 1
		tc = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
		aS = tc
		goto ad
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cP = o3 + base.I64_extend_i32_s(kv-kw)
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gK == 0 {
		goto cD
	}
	if gK <= cP {
		eq = kv
		kx = kw
		goto cE
	}
cD:
	ep = Fn2438(m, l1)
	a = m.M
	if -1 < ep {
		goto cF
	}
	td = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	te = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eq = td
	kx = te
cE:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eq
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cP + base.I64_extend_i32_s(kx-eq)
	kz = -1
cG:
	aS = kz
	goto ad
cF:
	gL = cP + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gM == 0 {
		es = er
		goto ag
	}
	gN = gM - gL
	if base.I64_extend_i32_s(er-aT) <= gN {
		es = er
		goto ag
	}
	es = aT + base.I32_wrap_i64(gN)
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = es
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gL + base.I64_extend_i32_s(ky-aT)
	if uint32(ky) < uint32(aT) {
		goto cH
	}
	*(*uint8)(unsafe.Add(a, uint32(aT+-1))) = uint8(ep)
cH:
	kz = ep
	goto cG
cm:
	o4 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cQ = o4 + base.I64_extend_i32_s(kB-kC)
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gO == 0 {
		goto cI
	}
	if gO <= cQ {
		ex = kB
		kD = kC
		goto cJ
	}
cI:
	ew = Fn2438(m, l1)
	a = m.M
	if -1 < ew {
		goto cK
	}
	th = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ex = th
	kD = ti
cJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ex
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cQ + base.I64_extend_i32_s(kD-ex)
	kF = -1
cL:
	eA = kF
	goto cn
cK:
	gP = cQ + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gQ == 0 {
		ez = ey
		goto ah
	}
	gR = gQ - gP
	if base.I64_extend_i32_s(ey-aU) <= gR {
		ez = ey
		goto ah
	}
	ez = aU + base.I32_wrap_i64(gR)
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ez
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gP + base.I64_extend_i32_s(kE-aU)
	if uint32(kE) < uint32(aU) {
		goto cM
	}
	*(*uint8)(unsafe.Add(a, uint32(aU+-1))) = uint8(ew)
cM:
	kF = ew
	goto cL
co:
	gS = 0
cN:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eB == tj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eB + 1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	eG = tk
cP:
	gX = gS + -1
	if eG == 48 {
		gS = gX
		goto cN
	}
	kL = 1
	R = eG
	bR = gX
	eH = et
	ce = kL
	cf = eu
	cg = kL
	goto t
cO:
	o5 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cR = o5 + base.I64_extend_i32_s(kG-kH)
	gT = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gT == 0 {
		goto cQ
	}
	if gT <= cR {
		eD = kG
		kI = kH
		goto cR
	}
cQ:
	eC = Fn2438(m, l1)
	a = m.M
	if -1 < eC {
		goto cS
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eD = tl
	kI = tm
cR:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eD
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cR + base.I64_extend_i32_s(kI-eD)
	kK = -1
cT:
	eG = kK
	goto cP
cS:
	gU = cR + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gV == 0 {
		eF = eE
		goto ai
	}
	gW = gV - gU
	if base.I64_extend_i32_s(eE-aV) <= gW {
		eF = eE
		goto ai
	}
	eF = aV + base.I32_wrap_i64(gW)
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eF
	kJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gU + base.I64_extend_i32_s(kJ-aV)
	if uint32(kJ) < uint32(aV) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aV+-1))) = uint8(eC)
cU:
	kK = eC
	goto cT
Z:
	P = 0
	goto r
v:
	if eY == 0 {
		q = cX
		cZ = cY
		ck = eZ
		e2 = e0
		T = e1
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 28
	goto Z
aj:
	o8 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o8 < 0 {
		cX = cV
		cY = cW
		eY = eU
		eZ = eV
		e0 = eW
		e1 = eX
		goto v
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tw + -1
	cX = cV
	cY = cW
	eY = eU
	eZ = eV
	e0 = eW
	e1 = eX
	goto v
W:
	eI = 0
	aW = R
	W = bR
	X = 0
	eJ = tn
	eK = kS
	af = ce
	ag = cg
	A = eI
	ah = eI
	I = eI
ak:
	if eJ&1 == 0 {
		goto cV
	}
	if ag != 0 {
		goto cW
	}
	Y = X
	Z = X
	ai = af
	aj = 1
	ak = A
	al = ah
	am = I
w:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eM == tr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eM + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	S = ts
cY:
	eR = S + -48
	k4 = base.B2i32(S == 46)
	if S == 46 {
		aW = S
		W = Y
		X = Z
		eJ = k4
		eK = eR
		af = ai
		ag = aj
		A = ak
		ah = al
		I = am
		goto ak
	}
	if uint32(eR) < 10 {
		aW = S
		W = Y
		X = Z
		eJ = k4
		eK = eR
		af = ai
		ag = aj
		A = ak
		ah = al
		I = am
		goto ak
	}
	eS = S
	g2 = Y
	aw = Z
	eT = ai
	k5 = aj
	ch = ak
	ci = al
	cj = am
	goto cg
cV:
	bS = X + 1
	if 2044 < A {
		goto cZ
	}
	kU = b + 896 + A<<2
	if I == 0 {
		kV = eK
		goto c0
	}
	to = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = aW + to*10 + -48
c0:
	if aW == 48 {
		goto c1
	}
	kW = base.I32_wrap_i64(bS)
c2:
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	kX = 1
	eL = I + kX
	tp = base.B2i32(eL == 9)
	if eL == 9 {
		goto c3
	}
	kY = eL
c4:
	Y = W
	Z = bS
	ai = kX
	aj = ag
	ak = A + tp
	al = kW
	am = kY
	goto w
cW:
	cV = W
	cW = X
	eU = base.B2i32(af == 0)
	eV = A
	eW = ah
	eX = I
	goto aj
cZ:
	if aW == 48 {
		Y = W
		Z = bS
		ai = af
		aj = ag
		ak = A
		al = ah
		am = I
		goto w
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = tq | 1
	Y = W
	Z = bS
	ai = af
	aj = ag
	ak = A
	al = 18396
	am = I
	goto w
c1:
	kW = ah
	goto c2
c3:
	kY = 0
	goto c4
cX:
	o6 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cS = o6 + base.I64_extend_i32_s(kZ-k0)
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gY == 0 {
		goto c5
	}
	if gY <= cS {
		eO = kZ
		k1 = k0
		goto c6
	}
c5:
	eN = Fn2438(m, l1)
	a = m.M
	if -1 < eN {
		goto c7
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eO = tt
	k1 = tu
c6:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eO
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cS + base.I64_extend_i32_s(k1-eO)
	k3 = -1
c8:
	S = k3
	goto cY
c7:
	gZ = cS + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if g0 == 0 {
		eQ = eP
		goto al
	}
	g1 = g0 - gZ
	if base.I64_extend_i32_s(eP-aX) <= g1 {
		eQ = eP
		goto al
	}
	eQ = aX + base.I32_wrap_i64(g1)
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eQ
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gZ + base.I64_extend_i32_s(k2-aX)
	if uint32(k2) < uint32(aX) {
		goto c9
	}
	*(*uint8)(unsafe.Add(a, uint32(aX+-1))) = uint8(eN)
c9:
	k3 = eN
	goto c8
ch:
	bT = g2
	goto ci
X:
	k6 = 0
	k7 = base.B2i32(eT == k6)
	if eS < k6 {
		cX = bT
		cY = aw
		eY = k7
		eZ = ch
		e0 = ci
		e1 = cj
		goto v
	}
	cV = bT
	cW = aw
	eU = k7
	eV = ch
	eW = ci
	eX = cj
	goto aj
ck:
	if 9 < cZ {
		goto x
	}
	if q != cZ {
		goto x
	}
	if iW|base.B2i32(int32(uint32(aY)>>(uint(z)%32)) == 0) != 1 {
		goto x
	}
	la = b + 80
	ty = m.G0
	a0 = ty - 16
	m.G0 = a0
	if c != 0 {
		goto da
	}
	g6 = 0
	g9 = g6
	ha = g6
db:
	*(*int64)(unsafe.Add(a, uint32(la))) = g9
	*(*int64)(unsafe.Add(a, uint32(la)+8)) = ha
	m.G0 = a0 + 16
	lf = b + 64
	tz = m.G0
	a1 = tz - 16
	m.G0 = a1
	if aY != 0 {
		goto dc
	}
	hb = 0
	hc = hb
	hd = hb
dd:
	*(*int64)(unsafe.Add(a, uint32(lf))) = hc
	*(*int64)(unsafe.Add(a, uint32(lf)+8)) = hd
	m.G0 = a1 + 16
	ph = *(*int64)(unsafe.Add(a, uint32(b)+80))
	pi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	pj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	pk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Fn3848(m, b+48, ph, pi, pj, pk)
	a = m.M
	pl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	pm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	e = pm
	f = pl
	goto a
cl:
	if !(uint64(r) < 9218868437227405312) {
		bU = int64(uint64(r)>>4) | 9223090561878065152
		bV = r << 60
		goto u
	}
	if base.B2i32(r == 0) != 0 {
		g5 = 0
		bU = g5
		bV = g5
		goto u
	}
	k9 = base.I32_wrap_i64(base.I64_clz(r))
	Fn3865(m, aZ, r, 0, k9+49)
	a = m.M
	o9 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	pa = *(*int64)(unsafe.Add(a, uint32(aZ)))
	bU = base.I64_extend_i32_u(15361-(k9+117)&127)<<48 | (o9 ^ 281474976710656)
	bV = pa
	goto u
x:
	if q <= base.I64_extend_i32_u(int32(uint32(eH)>>1)) {
		goto de
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 68
	lh = b + 128
	tA = m.G0
	a2 = tA - 16
	m.G0 = a2
	if c != 0 {
		goto df
	}
	he = 0
	hh = he
	hi = he
dg:
	*(*int64)(unsafe.Add(a, uint32(lh))) = hh
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = hi
	m.G0 = a2 + 16
	pp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	pq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	hj = -1
	hk = 9223090561878065151
	Fn3848(m, b+112, pp, pq, hj, hk)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn3848(m, b+96, pr, ps, hj, hk)
	a = m.M
	pt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	pu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	e = pu
	f = pt
	goto a
da:
	lb = 31
	lc = c >> (uint(lb) % 32)
	ld = c ^ lc - lc
	g7 = 0
	le = base.I32_clz(ld) ^ lb
	Fn3865(m, a0, base.I64_extend_i32_u(ld), g7, 112-le)
	a = m.M
	pd = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if c < 0 {
		goto dh
	}
	g8 = g7
di:
	pe = *(*int64)(unsafe.Add(a, uint32(a0)))
	g9 = pe
	ha = base.I64_extend_i32_u(le)<<48 + (pd ^ 281474976710656) + 4611404543450677248 | g8
	goto db
dh:
	g8 = int64(-9223372036854775807 - 1)
	goto di
dc:
	lg = base.I32_clz(aY) ^ 31
	Fn3865(m, a1, base.I64_extend_i32_u(aY), 0, 112-lg)
	a = m.M
	pf = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	pg = *(*int64)(unsafe.Add(a, uint32(a1)))
	hc = pg
	hd = base.I64_extend_i32_u(lg)<<48 + (pf ^ 281474976710656) + 4611404543450677248
	goto dd
de:
	if base.I64_extend_i32_s(ac+-226) <= q {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 68
	lm = b + 176
	tB = m.G0
	a3 = tB - 16
	m.G0 = a3
	if c != 0 {
		goto dk
	}
	hl = 0
	ho = hl
	hp = hl
dl:
	*(*int64)(unsafe.Add(a, uint32(lm))) = ho
	*(*int64)(unsafe.Add(a, uint32(lm)+8)) = hp
	m.G0 = a3 + 16
	px = *(*int64)(unsafe.Add(a, uint32(b)+176))
	py = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hq = 0
	hr = 281474976710656
	Fn3848(m, b+160, px, py, hq, hr)
	a = m.M
	pz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn3848(m, b+144, pz, pA, hq, hr)
	a = m.M
	pB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	pC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	e = pC
	f = pB
	goto a
df:
	li = 31
	lj = c >> (uint(li) % 32)
	lk = c ^ lj - lj
	hf = 0
	ll = base.I32_clz(lk) ^ li
	Fn3865(m, a2, base.I64_extend_i32_u(lk), hf, 112-ll)
	a = m.M
	pn = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if c < 0 {
		goto dm
	}
	hg = hf
dn:
	po = *(*int64)(unsafe.Add(a, uint32(a2)))
	hh = po
	hi = base.I64_extend_i32_u(ll)<<48 + (pn ^ 281474976710656) + 4611404543450677248 | hg
	goto dg
dm:
	hg = int64(-9223372036854775807 - 1)
	goto dn
dj:
	if T == 0 {
		e4 = ck
		goto do
	}
	if 8 < T {
		goto dp
	}
	lr = b + 896 + ck<<2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = (1 - T) & 7
	if lt != 0 {
		goto dq
	}
	e3 = ls
	lA = T
dr:
	if uint32(T+-2) < 7 {
		lF = e3
		goto ds
	}
	lB = e3
	lC = lA + -9
dt:
	lD = lB * 100000000
	lE = lC + 8
	if lE != 0 {
		lB = lD
		lC = lE
		goto dt
	}
	lF = lD
ds:
	*(*int32)(unsafe.Add(a, uint32(lr))) = lF
dp:
	e4 = ck + 1
do:
	J = base.I32_wrap_i64(q)
	if 9 <= e2 {
		goto k
	}
	if 17 < q {
		goto k
	}
	if J < e2 {
		goto k
	}
	if q != 9 {
		goto du
	}
	lG = b + 224
	tC = m.G0
	a4 = tC - 16
	m.G0 = a4
	if c != 0 {
		goto dv
	}
	hs = 0
	hv = hs
	hw = hs
dw:
	*(*int64)(unsafe.Add(a, uint32(lG))) = hv
	*(*int64)(unsafe.Add(a, uint32(lG)+8)) = hw
	m.G0 = a4 + 16
	lL = b + 208
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+896))
	tD = m.G0
	a5 = tD - 16
	m.G0 = a5
	if e5 != 0 {
		goto dx
	}
	hx = 0
	hy = hx
	hz = hx
dy:
	*(*int64)(unsafe.Add(a, uint32(lL))) = hy
	*(*int64)(unsafe.Add(a, uint32(lL)+8)) = hz
	m.G0 = a5 + 16
	pH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	pI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	pK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn3848(m, b+192, pH, pI, pJ, pK)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	pM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	e = pM
	f = pL
	goto a
dk:
	ln = 31
	lo = c >> (uint(ln) % 32)
	lp = c ^ lo - lo
	hm = 0
	lq = base.I32_clz(lp) ^ ln
	Fn3865(m, a3, base.I64_extend_i32_u(lp), hm, 112-lq)
	a = m.M
	pv = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if c < 0 {
		goto dz
	}
	hn = hm
dA:
	pw = *(*int64)(unsafe.Add(a, uint32(a3)))
	ho = pw
	hp = base.I64_extend_i32_u(lq)<<48 + (pv ^ 281474976710656) + 4611404543450677248 | hn
	goto dl
dz:
	hn = int64(-9223372036854775807 - 1)
	goto dA
dq:
	lu = ls
	lv = T
	lw = lt
dB:
	lx = lv + 1
	ly = lu * 10
	lz = lw + -1
	if lz != 0 {
		lu = ly
		lv = lx
		lw = lz
		goto dB
	}
	e3 = ly
	lA = lx
	goto dr
k:
	e7 = e4<<2 + (b + 896) + 4
	e8 = e4 + 1
dC:
	bc = e8 + -1
	mg = e7 + -4
	tK = *(*int32)(unsafe.Add(a, uint32(e7+-8)))
	if tK == 0 {
		e7 = mg
		e8 = bc
		goto dC
	}
	e9 = base.I32_rem_s(J, int32(9))
	if e9 != 0 {
		goto dD
	}
	mo = J
	mp = 0
	mq = bc
dE:
	bd = mo
	an = mp
	mr = mq
	ms = 0
dF:
	cs = mr
	fj = ms
dG:
	if bd < 36 {
		goto dH
	}
	if bd != 36 {
		goto am
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b+896+an<<2)))
	if 10384592 < uint32(tM) {
		goto am
	}
dH:
	B = cs
	mt = cs + 2047
	mu = 0
dI:
	ao = mt & 2047
	mv = b + 896 + ao<<2
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(mv))))
	bW = qj<<29 + base.I64_extend_i32_u(mu)
	if 1000000001 <= uint64(bW) {
		goto dJ
	}
	c0 = bW
	ct = 0
dK:
	*(*uint32)(unsafe.Add(a, uint32(mv))) = uint32(c0)
	if c0 == 0 {
		goto dL
	}
	mw = B
dM:
	if ao == an {
		goto dN
	}
	mx = mw
dO:
	fk = (B + -1) & 2047
	if ao != fk {
		goto dP
	}
	my = mx
dQ:
	if ao != an {
		B = my
		mt = ao + -1
		mu = ct
		goto dI
	}
	mz = fj + -29
	if ct == 0 {
		cs = B
		fj = mz
		goto dG
	}
	fl = (an + -1) & 2047
	if fl == B {
		goto dR
	}
	mD = B
dS:
	*(*int32)(unsafe.Add(a, uint32(b+896+fl<<2))) = ct
	bd = bd + 9
	an = fl
	mr = mD
	ms = mz
	goto dF
du:
	if 8 < q {
		goto dT
	}
	lN = b + 304
	tE = m.G0
	a6 = tE - 16
	m.G0 = a6
	if c != 0 {
		goto dU
	}
	hA = 0
	hD = hA
	hE = hA
dV:
	*(*int64)(unsafe.Add(a, uint32(lN))) = hD
	*(*int64)(unsafe.Add(a, uint32(lN)+8)) = hE
	m.G0 = a6 + 16
	lS = b + 288
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+896))
	tF = m.G0
	a7 = tF - 16
	m.G0 = a7
	if e6 != 0 {
		goto dW
	}
	hF = 0
	hG = hF
	hH = hF
dX:
	*(*int64)(unsafe.Add(a, uint32(lS))) = hG
	*(*int64)(unsafe.Add(a, uint32(lS)+8)) = hH
	m.G0 = a7 + 16
	pR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	pS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	pT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn3848(m, b+272, pR, pS, pT, pU)
	a = m.M
	lU = b + 256
	cl = *(*int32)(unsafe.Add(a, uint32((8-J)<<2)+uint32(_consts[143])))
	tG = m.G0
	a8 = tG - 16
	m.G0 = a8
	if cl != 0 {
		goto dY
	}
	hI = 0
	hL = hI
	hM = hI
dZ:
	*(*int64)(unsafe.Add(a, uint32(lU))) = hL
	*(*int64)(unsafe.Add(a, uint32(lU)+8)) = hM
	m.G0 = a8 + 16
	pX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	pY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	Fn3847(m, b+240, pX, pY, pZ, p0)
	a = m.M
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	e = p2
	f = p1
	goto a
dv:
	lH = 31
	lI = c >> (uint(lH) % 32)
	lJ = c ^ lI - lI
	ht = 0
	lK = base.I32_clz(lJ) ^ lH
	Fn3865(m, a4, base.I64_extend_i32_u(lJ), ht, 112-lK)
	a = m.M
	pD = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if c < 0 {
		goto d0
	}
	hu = ht
d1:
	pE = *(*int64)(unsafe.Add(a, uint32(a4)))
	hv = pE
	hw = base.I64_extend_i32_u(lK)<<48 + (pD ^ 281474976710656) + 4611404543450677248 | hu
	goto dw
d0:
	hu = int64(-9223372036854775807 - 1)
	goto d1
dx:
	lM = base.I32_clz(e5) ^ 31
	Fn3865(m, a5, base.I64_extend_i32_u(e5), 0, 112-lM)
	a = m.M
	pF = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	pG = *(*int64)(unsafe.Add(a, uint32(a5)))
	hy = pG
	hz = base.I64_extend_i32_u(lM)<<48 + (pF ^ 281474976710656) + 4611404543450677248
	goto dy
dT:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+896))
	lZ = z + J*-3 + 27
	if 30 < lZ {
		goto d2
	}
	if int32(uint32(cm)>>(uint(lZ)%32)) != 0 {
		goto k
	}
d2:
	l4 = b + 384
	tH = m.G0
	a9 = tH - 16
	m.G0 = a9
	if c != 0 {
		goto d3
	}
	hN = 0
	hQ = hN
	hR = hN
d4:
	*(*int64)(unsafe.Add(a, uint32(l4))) = hQ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hR
	m.G0 = a9 + 16
	l9 = b + 368
	tI = m.G0
	ba = tI - 16
	m.G0 = ba
	if cm != 0 {
		goto d5
	}
	hS = 0
	hT = hS
	hU = hS
d6:
	*(*int64)(unsafe.Add(a, uint32(l9))) = hT
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = hU
	m.G0 = ba + 16
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	qa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn3848(m, b+352, p7, p8, p9, qa)
	a = m.M
	mb = b + 336
	cn = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[144])))
	tJ = m.G0
	bb = tJ - 16
	m.G0 = bb
	if cn != 0 {
		goto d7
	}
	hV = 0
	hY = hV
	hZ = hV
d8:
	*(*int64)(unsafe.Add(a, uint32(mb))) = hY
	*(*int64)(unsafe.Add(a, uint32(mb)+8)) = hZ
	m.G0 = bb + 16
	qd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	qe = *(*int64)(unsafe.Add(a, uint32(b)+360))
	qf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	qg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn3848(m, b+320, qd, qe, qf, qg)
	a = m.M
	qh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	qi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	e = qi
	f = qh
	goto a
dU:
	lO = 31
	lP = c >> (uint(lO) % 32)
	lQ = c ^ lP - lP
	hB = 0
	lR = base.I32_clz(lQ) ^ lO
	Fn3865(m, a6, base.I64_extend_i32_u(lQ), hB, 112-lR)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if c < 0 {
		goto d9
	}
	hC = hB
ea:
	pO = *(*int64)(unsafe.Add(a, uint32(a6)))
	hD = pO
	hE = base.I64_extend_i32_u(lR)<<48 + (pN ^ 281474976710656) + 4611404543450677248 | hC
	goto dV
d9:
	hC = int64(-9223372036854775807 - 1)
	goto ea
dW:
	lT = base.I32_clz(e6) ^ 31
	Fn3865(m, a7, base.I64_extend_i32_u(e6), 0, 112-lT)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	pQ = *(*int64)(unsafe.Add(a, uint32(a7)))
	hG = pQ
	hH = base.I64_extend_i32_u(lT)<<48 + (pP ^ 281474976710656) + 4611404543450677248
	goto dX
dY:
	lV = 31
	lW = cl >> (uint(lV) % 32)
	lX = cl ^ lW - lW
	hJ = 0
	lY = base.I32_clz(lX) ^ lV
	Fn3865(m, a8, base.I64_extend_i32_u(lX), hJ, 112-lY)
	a = m.M
	pV = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if cl < 0 {
		goto eb
	}
	hK = hJ
ec:
	pW = *(*int64)(unsafe.Add(a, uint32(a8)))
	hL = pW
	hM = base.I64_extend_i32_u(lY)<<48 + (pV ^ 281474976710656) + 4611404543450677248 | hK
	goto dZ
eb:
	hK = int64(-9223372036854775807 - 1)
	goto ec
d3:
	l5 = 31
	l6 = c >> (uint(l5) % 32)
	l7 = c ^ l6 - l6
	hO = 0
	l8 = base.I32_clz(l7) ^ l5
	Fn3865(m, a9, base.I64_extend_i32_u(l7), hO, 112-l8)
	a = m.M
	p3 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if c < 0 {
		goto ed
	}
	hP = hO
ee:
	p4 = *(*int64)(unsafe.Add(a, uint32(a9)))
	hQ = p4
	hR = base.I64_extend_i32_u(l8)<<48 + (p3 ^ 281474976710656) + 4611404543450677248 | hP
	goto d4
ed:
	hP = int64(-9223372036854775807 - 1)
	goto ee
d5:
	ma = base.I32_clz(cm) ^ 31
	Fn3865(m, ba, base.I64_extend_i32_u(cm), 0, 112-ma)
	a = m.M
	p5 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	p6 = *(*int64)(unsafe.Add(a, uint32(ba)))
	hT = p6
	hU = base.I64_extend_i32_u(ma)<<48 + (p5 ^ 281474976710656) + 4611404543450677248
	goto d6
d7:
	mc = 31
	md = cn >> (uint(mc) % 32)
	me = cn ^ md - md
	hW = 0
	mf = base.I32_clz(me) ^ mc
	Fn3865(m, bb, base.I64_extend_i32_u(me), hW, 112-mf)
	a = m.M
	qb = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if cn < 0 {
		goto ef
	}
	hX = hW
eg:
	qc = *(*int64)(unsafe.Add(a, uint32(bb)))
	hY = qc
	hZ = base.I64_extend_i32_u(mf)<<48 + (qb ^ 281474976710656) + 4611404543450677248 | hX
	goto d8
ef:
	hX = int64(-9223372036854775807 - 1)
	goto eg
dD:
	if q < 0 {
		goto eh
	}
	fa = e9
ei:
	if bc != 0 {
		goto ej
	}
	mh = 0
	fg = J
	fh = mh
	fi = mh
an:
	mo = fg - fa + 9
	mp = fh
	mq = fi
	goto dE
eh:
	fa = e9 + 9
	goto ei
ej:
	fb = *(*int32)(unsafe.Add(a, uint32((8-fa)<<2)+uint32(_consts[143])))
	tL = base.I32_div_s(int32(1000000000), fb)
	fc = 0
	co = b + 896
	fd = fc
	fe = J
	cp = fc
	mi = fc
ek:
	mj = *(*int32)(unsafe.Add(a, uint32(co)))
	mk = base.I32_div_u_s(mj, fb)
	ml = mk + mi
	*(*int32)(unsafe.Add(a, uint32(co))) = ml
	mm = base.B2i32(fd == cp) & base.B2i32(ml == 0)
	if mm != 0 {
		goto el
	}
	cq = cp
em:
	if mm != 0 {
		goto en
	}
	cr = fe
eo:
	ff = (mj - mk*fb) * tL
	mn = fd + 1
	if bc != mn {
		co = co + 4
		fd = mn
		fe = cr
		cp = cq
		mi = ff
		goto ek
	}
	if ff == 0 {
		fg = cr
		fh = cq
		fi = bc
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = ff
	fg = cr
	fh = cq
	fi = e8 + 0
	goto an
el:
	cq = (cp + 1) & 2047
	goto em
en:
	cr = fe + -9
	goto eo
ep:
	mE = bd
	mF = an
	d = cs
	mG = fj
eq:
	be = b + 896
	bf = 2047
	ap = 2
	mH = be + (d+-1)&bf<<(uint(ap)%32)
	fm = (d + 1) & bf
	C = mE
	k = mF
	U = mG
ao:
	mI = k & 2047
	if mI == d {
		goto er
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+896+mI<<2)))
	if uint32(fn) < 10384593 {
		goto d
	}
	if fn != 10384593 {
		goto b
	}
	mJ = (k + 1) & 2047
	if mJ == d {
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b+896+mJ<<2)))
	if uint32(mK) < 717069655 {
		goto d
	}
	if mK != 717069655 {
		goto b
	}
	mL = (k + 2) & 2047
	if mL == d {
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b+896+mL<<2)))
	if uint32(mM) < 257060992 {
		goto d
	}
	if mM != 257060992 {
		goto b
	}
	mN = (k + 3) & 2047
	if mN == d {
		goto d
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b+896+mN<<2)))
	if 658440191 < uint32(tP) {
		goto b
	}
	if C != 36 {
		goto b
	}
	ar = 10384593
	bh = d
	l = k
	as = U
y:
	m4 = b + 880
	tT = m.G0
	bi = tT - 16
	m.G0 = bi
	if ar != 0 {
		goto es
	}
	h2 = 0
	h3 = h2
	h4 = h2
et:
	*(*int64)(unsafe.Add(a, uint32(m4))) = h3
	*(*int64)(unsafe.Add(a, uint32(m4)+8)) = h4
	m.G0 = bi + 16
	qm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	m6 = (l + 1) & 2047
	if m6 != bh {
		fs = bh
		goto eu
	}
	m7 = 2
	m8 = (l + m7) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+m8<<(uint(m7)%32)+-4))) = 0
	fs = m8
eu:
	m9 = b + 864
	ft = *(*int32)(unsafe.Add(a, uint32(b+896+m6<<2)))
	tU = m.G0
	bj = tU - 16
	m.G0 = bj
	if ft != 0 {
		goto ev
	}
	h5 = 0
	h6 = h5
	h7 = h5
ew:
	*(*int64)(unsafe.Add(a, uint32(m9))) = h6
	*(*int64)(unsafe.Add(a, uint32(m9)+8)) = h7
	m.G0 = bj + 16
	Fn3848(m, b+848, qn, qm, 0, 4619810130798575616)
	a = m.M
	nb = b + 832
	qq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	qs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	tV = m.G0
	nc = 16
	bk = tV - nc
	m.G0 = bk
	Fn3850(m, bk, qq, qr, qs, qt)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	qv = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(nb))) = qv
	*(*int64)(unsafe.Add(a, uint32(nb)+8)) = qu
	m.G0 = bk + nc
	qw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	nd = (l + 2) & 2047
	if nd != fs {
		fu = fs
		goto ex
	}
	ne = (l + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+ne<<2+-4))) = 0
	fu = ne
ex:
	nf = b + 816
	fv = *(*int32)(unsafe.Add(a, uint32(b+896+nd<<2)))
	tW = m.G0
	bl = tW - 16
	m.G0 = bl
	if fv != 0 {
		goto ey
	}
	h8 = 0
	h9 = h8
	ia = h8
ez:
	*(*int64)(unsafe.Add(a, uint32(nf))) = h9
	*(*int64)(unsafe.Add(a, uint32(nf)+8)) = ia
	m.G0 = bl + 16
	Fn3848(m, b+800, qx, qw, 0, 4619810130798575616)
	a = m.M
	nh = b + 784
	qA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	qB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	qC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	tX = m.G0
	ni = 16
	bm = tX - ni
	m.G0 = bm
	Fn3850(m, bm, qA, qB, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(nh))) = qF
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = qE
	m.G0 = bm + ni
	qG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	nj = (l + 3) & 2047
	if nj != fu {
		cx = fu
		goto eA
	}
	nk = (l + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+nk<<2+-4))) = 0
	cx = nk
eA:
	nl = b + 768
	fw = *(*int32)(unsafe.Add(a, uint32(b+896+nj<<2)))
	tY = m.G0
	bn = tY - 16
	m.G0 = bn
	if fw != 0 {
		goto eB
	}
	ib = 0
	ic = ib
	id = ib
eC:
	*(*int64)(unsafe.Add(a, uint32(nl))) = ic
	*(*int64)(unsafe.Add(a, uint32(nl)+8)) = id
	m.G0 = bn + 16
	ie = 0
	Fn3848(m, b+752, qH, qG, ie, 4619810130798575616)
	a = m.M
	nn = b + 736
	qK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	qM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	qN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	tZ = m.G0
	no = 16
	bo = tZ - no
	m.G0 = bo
	Fn3850(m, bo, qK, qL, qM, qN)
	a = m.M
	qO = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	qP = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(nn))) = qP
	*(*int64)(unsafe.Add(a, uint32(nn)+8)) = qO
	m.G0 = bo + no
	np = b + 720
	t0 = m.G0
	bp = t0 - 16
	m.G0 = bp
	if c != 0 {
		goto eD
	}
	ig = 0
	ij = ig
	ik = ig
eE:
	*(*int64)(unsafe.Add(a, uint32(np))) = ij
	*(*int64)(unsafe.Add(a, uint32(np)+8)) = ik
	m.G0 = bp + 16
	qS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	qU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	qV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	Fn3848(m, b+704, qS, qT, qU, qV)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	nu = as + 113
	bq = nu - ac
	nv = 0
	if nv < bq {
		goto eF
	}
	nw = nv
eG:
	t1 = base.B2i32(bq < z)
	if bq < z {
		goto eH
	}
	K = z
eI:
	if uint32(K) <= 112 {
		goto eJ
	}
	c2 = 0
	L = ie
	N = c2
	it = bX
	iu = c1
	iv = c2
	iw = c2
eK:
	nP = (l + 4) & 2047
	if nP == cx {
		G = L
		p = N
		goto eL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b+896+nP<<2)))
	if 499999999 < uint32(fx) {
		goto eM
	}
	if fx != 0 {
		goto eN
	}
	if (l+5)&2047 == cx {
		D = L
		E = N
		goto l
	}
eN:
	nQ = b + 512
	t7 = m.G0
	by = t7 - 16
	m.G0 = by
	ix = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(c), float64(0.25)))
	u = ix & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto eO
	}
	b2 = int64(uint64(u)>>4) + 4323455642275676160
	b3 = u << 60
z:
	*(*int64)(unsafe.Add(a, uint32(nQ))) = b3
	*(*int64)(unsafe.Add(a, uint32(nQ)+8)) = b2 | ix&int64(-9223372036854775807-1)
	m.G0 = by + 16
	nS = b + 496
	rf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	rg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	t8 = m.G0
	nT = 16
	bz = t8 - nT
	m.G0 = bz
	Fn3850(m, bz, L, N, rf, rg)
	a = m.M
	rh = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	ri = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(nS))) = ri
	*(*int64)(unsafe.Add(a, uint32(nS)+8)) = rh
	m.G0 = bz + nT
	rj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	rk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	D = rk
	E = rj
l:
	n6 = b + 480
	uf = m.G0
	n7 = 16
	bG = uf - n7
	m.G0 = bG
	Fn3842(m, bG, D, E, 0, 4611404543450677248)
	a = m.M
	rJ = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	rK = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(n6))) = rK
	*(*int64)(unsafe.Add(a, uint32(n6)+8)) = rJ
	m.G0 = bG + n7
	n8 = b + 464
	ug = m.G0
	n9 = 16
	bH = ug - n9
	m.G0 = bH
	Fn3850(m, bH, D, E, 0, 4611404543450677248)
	a = m.M
	rL = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	rM = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = rM
	*(*int64)(unsafe.Add(a, uint32(n8)+8)) = rL
	m.G0 = bH + n9
	rN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	i = 0
	c3 = F & 9223372036854775807
	iF = 9223090561878065152
	if c3 == iF {
		goto eP
	}
	oa = base.B2i32(uint64(iF) < uint64(c3))
eQ:
	if oa != 0 {
		at = 34165168
		goto f
	}
	if base.B2i32(i|aa|(0|c3) == 0) == 0 {
		goto eR
	}
	at = 34165176
f:
	iG = *(*int64)(unsafe.Add(a, uint32(at)))
	if iG&4294967296 == 0 {
		goto eS
	}
	fy = base.I32_wrap_i64(iG)
eT:
	if fy != 0 {
		goto eU
	}
	iH = rN
eV:
	uh = base.B2i32(111 < uint32(K))
	if 111 < uint32(K) {
		goto eW
	}
	iI = iH
eX:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if fy != 0 {
		goto eY
	}
	iJ = rO
eZ:
	if 111 < uint32(K) {
		goto e0
	}
	iK = iJ
e1:
	G = iK
	p = iI
eL:
	of = b + 448
	ui = m.G0
	og = 16
	bI = ui - og
	m.G0 = bI
	Fn3850(m, bI, iu, it, G, p)
	a = m.M
	rP = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	rQ = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(of))) = rQ
	*(*int64)(unsafe.Add(a, uint32(of)+8)) = rP
	m.G0 = bI + og
	oh = b + 432
	rR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	rS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	uj = m.G0
	oi = 16
	bJ = uj - oi
	m.G0 = bJ
	Fn3850(m, bJ, rR, rS, iv, iw^int64(-9223372036854775807-1))
	a = m.M
	rT = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	rU = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(oh))) = rU
	*(*int64)(unsafe.Add(a, uint32(oh)+8)) = rT
	m.G0 = bJ + oi
	ca = *(*int64)(unsafe.Add(a, uint32(b)+440))
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	if nu&2147483647 <= cf+-2 {
		ax = ca
		j = as
		ay = y
		goto ap
	}
	h = 0
	Fn3848(m, b+416, y, ca, h, 4611123068473966592)
	a = m.M
	c4 = p & 9223372036854775807
	iL = 9223090561878065152
	if c4 == iL {
		goto e2
	}
	oj = base.B2i32(uint64(iL) < uint64(c4))
e3:
	if oj != 0 {
		au = 34165168
		goto g
	}
	if base.B2i32(h|G|(0|c4) == 0) == 0 {
		goto e4
	}
	au = 34165176
g:
	iM = *(*int64)(unsafe.Add(a, uint32(au)))
	if iM&4294967296 == 0 {
		goto e5
	}
	oo = base.I32_wrap_i64(iM)
e6:
	iN = 9223372036854775807
	H = ca & iN
	ab = 0
	O = 4643211215818981376
	c5 = H & iN
	iO = 9223090561878065152
	if c5 == iO {
		goto e7
	}
	op = base.B2i32(uint64(iO) < uint64(c5))
e8:
	if op != 0 {
		av = 34165168
		goto h
	}
	if base.B2i32(ab|y|(4643211215818981376|c5) == 0) == 0 {
		goto e9
	}
	av = 34165176
h:
	iP = *(*int64)(unsafe.Add(a, uint32(av)))
	if iP&4294967296 == 0 {
		goto fa
	}
	bK = base.I32_wrap_i64(iP)
fb:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	uk = base.B2i32(-1 < bK)
	if -1 < bK {
		goto fc
	}
	c6 = ca
fd:
	rW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < bK {
		goto fe
	}
	c7 = y
ff:
	fz = as + uk
	if cf < fz+110 {
		goto fg
	}
	fA = 0
	if t1&(base.B2i32(K != bq)|base.B2i32(bK < fA))&base.B2i32(oo != fA) == fA {
		ax = c6
		j = fz
		ay = c7
		goto ap
	}
fg:
	*(*int32)(unsafe.Add(a, _consts[141])) = 68
	ax = c6
	j = fz
	ay = c7
ap:
	ou = b + 400
	ul = m.G0
	g = ul - 80
	m.G0 = g
	if j < 16384 {
		goto fh
	}
	Fn3848(m, g+32, ay, ax, 0, 9222809086901354496)
	a = m.M
	iQ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	iR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if 32767 <= uint32(j) {
		goto fi
	}
	az = iR
	aA = iQ
	bL = j + -16383
m:
	Fn3848(m, g, az, aA, 0, base.I64_extend_i32_u(bL+16383)<<48)
	a = m.M
	r1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ou)+8)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ou))) = r2
	m.G0 = g + 80
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	e = r4
	f = r3
	goto a
am:
	goto ep
dJ:
	h0 = 1000000000
	h1 = base.I64_div_u_s(bW, h0)
	c0 = bW - h1*h0
	ct = base.I32_wrap_i64(h1)
	goto dK
dL:
	mw = ao
	goto dM
dN:
	mx = B
	goto dO
dP:
	my = B
	goto dQ
dR:
	mA = b + 896
	mB = 2
	mC = mA + (B+2046)&2047<<(uint(mB)%32)
	tN = *(*int32)(unsafe.Add(a, uint32(mC)))
	tO = *(*int32)(unsafe.Add(a, uint32(mA+fk<<(uint(mB)%32))))
	*(*int32)(unsafe.Add(a, uint32(mC))) = tN | tO
	mD = fk
	goto dS
aq:
	m1 = b + 896
	m2 = (d + 1) & 2047
	m3 = 2
	*(*int32)(unsafe.Add(a, uint32(m1+m2<<(uint(m3)%32)+-4))) = 0
	tS = *(*int32)(unsafe.Add(a, uint32(m1+d<<(uint(m3)%32))))
	ar = tS
	bh = m2
	l = mZ
	as = m0
	goto y
fj:
	cw = V + U
fk:
	if uint32(d) < 2048 {
		goto fl
	}
	fr = *(*int32)(unsafe.Add(a, uint32(be+d&bf<<(uint(ap)%32))))
	if uint32(fr) < 10384593 {
		goto A
	}
	if fr != 10384593 {
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(be+fm<<(uint(ap)%32))))
	if uint32(mW) < 717069655 {
		goto A
	}
	if mW != 717069655 {
		goto c
	}
	mX = *(*int32)(unsafe.Add(a, uint32(be+(d+ap)&bf<<(uint(ap)%32))))
	if uint32(mX) < 257060992 {
		goto A
	}
	if mX != 257060992 {
		goto c
	}
	tR = *(*int32)(unsafe.Add(a, uint32(be+(d+3)&bf<<(uint(ap)%32))))
	if 658440191 < uint32(tR) {
		goto c
	}
	if mV == 0 {
		goto c
	}
	mY = 10384593
fm:
	ar = mY
	bh = d
	l = d
	as = cw
	goto y
b:
	if 45 < C {
		goto fn
	}
	V = 1
fo:
	if k == d {
		goto fp
	}
	fo = V + U
	mO = -1
	cu = k
	mP = 0
	fp = C
	cv = k
fq:
	mQ = b + 896 + cu<<2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = int32(uint32(mR)>>(uint(V)%32)) + mP
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS
	mT = base.B2i32(cu == cv) & base.B2i32(mS == 0)
	if mT != 0 {
		goto fr
	}
	aq = cv
fs:
	if mT != 0 {
		goto ft
	}
	bg = fp
fu:
	fq = mR & int32(int64(mO<<(uint(V)%32))^int64(mO)) * int32(base.Ui32(int32(1000000000))>>(uint(V)%32))
	mU = (cu + 1) & 2047
	if mU != d {
		cu = mU
		mP = fq
		fp = bg
		cv = aq
		goto fq
	}
	if fq != 0 {
		goto fv
	}
	C = bg
	k = aq
	U = fo
	goto ao
er:
	if C == 36 {
		mZ = k
		m0 = U
		goto aq
	}
	goto b
d:
	if C != 36 {
		goto b
	}
	ar = fn
	bh = d
	l = k
	as = U
	goto y
fn:
	V = 9
	goto fo
fv:
	if fm == aq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b+896+d<<2))) = fq
	mE = bg
	mF = aq
	d = fm
	mG = fo
	goto eq
fp:
	mV = base.B2i32(C == 36)
	goto fj
fr:
	aq = (cv + 1) & 2047
	goto fs
ft:
	bg = fp + -9
	goto fu
fw:
	tQ = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = tQ | 1
	C = bg
	k = aq
	U = fo
	goto ao
fx:
	mZ = d
	m0 = cw
	goto aq
c:
	cw = cw + V
	goto fk
fl:
	if C == 36 {
		goto fx
	}
	goto c
A:
	if mV == 0 {
		goto c
	}
	mY = fr
	goto fm
es:
	m5 = base.I32_clz(ar) ^ 31
	Fn3865(m, bi, base.I64_extend_i32_u(ar), 0, 112-m5)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bi)))
	h3 = ql
	h4 = base.I64_extend_i32_u(m5)<<48 + (qk ^ 281474976710656) + 4611404543450677248
	goto et
ev:
	na = base.I32_clz(ft) ^ 31
	Fn3865(m, bj, base.I64_extend_i32_u(ft), 0, 112-na)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(bj)))
	h6 = qp
	h7 = base.I64_extend_i32_u(na)<<48 + (qo ^ 281474976710656) + 4611404543450677248
	goto ew
ey:
	ng = base.I32_clz(fv) ^ 31
	Fn3865(m, bl, base.I64_extend_i32_u(fv), 0, 112-ng)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(bl)))
	h9 = qz
	ia = base.I64_extend_i32_u(ng)<<48 + (qy ^ 281474976710656) + 4611404543450677248
	goto ez
eB:
	nm = base.I32_clz(fw) ^ 31
	Fn3865(m, bn, base.I64_extend_i32_u(fw), 0, 112-nm)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bn)))
	ic = qJ
	id = base.I64_extend_i32_u(nm)<<48 + (qI ^ 281474976710656) + 4611404543450677248
	goto eC
eD:
	nq = 31
	nr = c >> (uint(nq) % 32)
	ns = c ^ nr - nr
	ih = 0
	nt = base.I32_clz(ns) ^ nq
	Fn3865(m, bp, base.I64_extend_i32_u(ns), ih, 112-nt)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if c < 0 {
		goto fy
	}
	ii = ih
fz:
	qR = *(*int64)(unsafe.Add(a, uint32(bp)))
	ij = qR
	ik = base.I64_extend_i32_u(nt)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | ii
	goto eE
fy:
	ii = int64(-9223372036854775807 - 1)
	goto fz
eJ:
	nx = b + 688
	fE = float64(1)
	n = 225 - K
	if n < 1024 {
		goto fA
	}
	oz = base.F64_mul(fE, float64(8.98846567431158e+307))
	if 2047 <= uint32(n) {
		goto fB
	}
	bM = oz
	br = n + -1023
n:
	t2 = m.G0
	bs = t2 - 16
	m.G0 = bs
	il = base.I64_reinterpret_f64(base.F64_mul(bM, base.F64_reinterpret_i64(base.I64_extend_i32_u(br+1023)<<52)))
	s = il & 9223372036854775807
	if 9214364837600034815 < uint64(s+-4503599627370496) {
		goto fC
	}
	bY = int64(uint64(s)>>4) + 4323455642275676160
	bZ = s << 60
B:
	*(*int64)(unsafe.Add(a, uint32(nx))) = bZ
	*(*int64)(unsafe.Add(a, uint32(nx)+8)) = bY | il&int64(-9223372036854775807-1)
	m.G0 = bs + 16
	nD = b + 672
	fF = float64(1)
	o = 113 - K
	if o < 1024 {
		goto fD
	}
	oB = base.F64_mul(fF, float64(8.98846567431158e+307))
	if 2047 <= uint32(o) {
		goto fE
	}
	bN = oB
	bt = o + -1023
o:
	t3 = m.G0
	bu = t3 - 16
	m.G0 = bu
	in = base.I64_reinterpret_f64(base.F64_mul(bN, base.F64_reinterpret_i64(base.I64_extend_i32_u(bt+1023)<<52)))
	t = in & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto fF
	}
	b0 = int64(uint64(t)>>4) + 4323455642275676160
	b1 = t << 60
C:
	*(*int64)(unsafe.Add(a, uint32(nD))) = b1
	*(*int64)(unsafe.Add(a, uint32(nD)+8)) = b0 | in&int64(-9223372036854775807-1)
	m.G0 = bu + 16
	nJ = b + 656
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	t4 = m.G0
	nK = 16
	bv = t4 - nK
	m.G0 = bv
	Fn3842(m, bv, c1, bX, q0, q1)
	a = m.M
	q2 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	q3 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(nJ))) = q3
	*(*int64)(unsafe.Add(a, uint32(nJ)+8)) = q2
	m.G0 = bv + nK
	nL = b + 640
	ip = *(*int64)(unsafe.Add(a, uint32(b)+656))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	t5 = m.G0
	nM = 16
	bw = t5 - nM
	m.G0 = bw
	Fn3850(m, bw, c1, bX, ip, iq^int64(-9223372036854775807-1))
	a = m.M
	q4 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	q5 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(nL))) = q5
	*(*int64)(unsafe.Add(a, uint32(nL)+8)) = q4
	m.G0 = bw + nM
	nN = b + 624
	ir = *(*int64)(unsafe.Add(a, uint32(b)+688))
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	is = q6&9223372036854775807 | bX&int64(-9223372036854775807-1)
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	t6 = m.G0
	nO = 16
	bx = t6 - nO
	m.G0 = bx
	Fn3850(m, bx, ir, is, q7, q8)
	a = m.M
	q9 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	ra = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(nN))) = ra
	*(*int64)(unsafe.Add(a, uint32(nN)+8)) = q9
	m.G0 = bx + nO
	rb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	rc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	L = ip
	N = iq
	it = rb
	iu = rc
	iv = ir
	iw = is
	goto eK
eF:
	nw = bq
	goto eG
eH:
	K = nw
	goto eI
fA:
	if -1023 < n {
		bM = fE
		br = n
		goto n
	}
	oA = base.F64_mul(fE, float64(2.004168360008973e-292))
	if uint32(n) <= 4294965304 {
		goto fG
	}
	bM = oA
	br = n + 969
	goto n
fB:
	ny = 3069
	if uint32(n) < uint32(ny) {
		goto fH
	}
	nz = ny
fI:
	bM = base.F64_mul(oz, float64(8.98846567431158e+307))
	br = nz + -2046
	goto n
fH:
	nz = n
	goto fI
fG:
	nA = -2960
	if uint32(nA) < uint32(n) {
		goto fJ
	}
	nB = nA
fK:
	bM = base.F64_mul(oA, float64(2.004168360008973e-292))
	br = nB + 1938
	goto n
fJ:
	nB = n
	goto fK
fC:
	if !(uint64(s) < 9218868437227405312) {
		bY = int64(uint64(s)>>4) | 9223090561878065152
		bZ = s << 60
		goto B
	}
	if base.B2i32(s == 0) != 0 {
		im = 0
		bY = im
		bZ = im
		goto B
	}
	nC = base.I32_wrap_i64(base.I64_clz(s))
	Fn3865(m, bs, s, 0, nC+49)
	a = m.M
	qW = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(bs)))
	bY = base.I64_extend_i32_u(15361-(nC+117)&127)<<48 | (qW ^ 281474976710656)
	bZ = qX
	goto B
fD:
	if -1023 < o {
		bN = fF
		bt = o
		goto o
	}
	oC = base.F64_mul(fF, float64(2.004168360008973e-292))
	if uint32(o) <= 4294965304 {
		goto fL
	}
	bN = oC
	bt = o + 969
	goto o
fE:
	nE = 3069
	if uint32(o) < uint32(nE) {
		goto fM
	}
	nF = nE
fN:
	bN = base.F64_mul(oB, float64(8.98846567431158e+307))
	bt = nF + -2046
	goto o
fM:
	nF = o
	goto fN
fL:
	nG = -2960
	if uint32(nG) < uint32(o) {
		goto fO
	}
	nH = nG
fP:
	bN = base.F64_mul(oC, float64(2.004168360008973e-292))
	bt = nH + 1938
	goto o
fO:
	nH = o
	goto fP
fF:
	if !(uint64(t) < 9218868437227405312) {
		b0 = int64(uint64(t)>>4) | 9223090561878065152
		b1 = t << 60
		goto C
	}
	if base.B2i32(t == 0) != 0 {
		io = 0
		b0 = io
		b1 = io
		goto C
	}
	nI = base.I32_wrap_i64(base.I64_clz(t))
	Fn3865(m, bu, t, 0, nI+49)
	a = m.M
	qY = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	qZ = *(*int64)(unsafe.Add(a, uint32(bu)))
	b0 = base.I64_extend_i32_u(15361-(nI+117)&127)<<48 | (qY ^ 281474976710656)
	b1 = qZ
	goto C
eM:
	if fx == 500000000 {
		goto fQ
	}
	nU = b + 608
	t9 = m.G0
	bA = t9 - 16
	m.G0 = bA
	iz = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(c), float64(0.75)))
	v = iz & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto fR
	}
	b4 = int64(uint64(v)>>4) + 4323455642275676160
	b5 = v << 60
D:
	*(*int64)(unsafe.Add(a, uint32(nU))) = b5
	*(*int64)(unsafe.Add(a, uint32(nU)+8)) = b4 | iz&int64(-9223372036854775807-1)
	m.G0 = bA + 16
	nW = b + 592
	rn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	ro = *(*int64)(unsafe.Add(a, uint32(b)+616))
	ua = m.G0
	nX = 16
	bB = ua - nX
	m.G0 = bB
	Fn3850(m, bB, L, N, rn, ro)
	a = m.M
	rp = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	rq = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(nW))) = rq
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = rp
	m.G0 = bB + nX
	rr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	rs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	D = rs
	E = rr
	goto l
eO:
	if !(uint64(u) < 9218868437227405312) {
		b2 = int64(uint64(u)>>4) | 9223090561878065152
		b3 = u << 60
		goto z
	}
	if base.B2i32(u == 0) != 0 {
		iy = 0
		b2 = iy
		b3 = iy
		goto z
	}
	nR = base.I32_wrap_i64(base.I64_clz(u))
	Fn3865(m, by, u, 0, nR+49)
	a = m.M
	rd = *(*int64)(unsafe.Add(a, uint32(by)+8))
	re = *(*int64)(unsafe.Add(a, uint32(by)))
	b2 = base.I64_extend_i32_u(15361-(nR+117)&127)<<48 | (rd ^ 281474976710656)
	b3 = re
	goto z
fQ:
	oD = base.F64_convert_i32_s(c)
	if (l+5)&2047 != cx {
		goto fS
	}
	nY = b + 544
	ub = m.G0
	bC = ub - 16
	m.G0 = bC
	iB = base.I64_reinterpret_f64(base.F64_mul(oD, float64(0.5)))
	w = iB & 9223372036854775807
	if 9214364837600034815 < uint64(w+-4503599627370496) {
		goto fT
	}
	b6 = int64(uint64(w)>>4) + 4323455642275676160
	b7 = w << 60
E:
	*(*int64)(unsafe.Add(a, uint32(nY))) = b7
	*(*int64)(unsafe.Add(a, uint32(nY)+8)) = b6 | iB&int64(-9223372036854775807-1)
	m.G0 = bC + 16
	n0 = b + 528
	rv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	rw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	uc = m.G0
	n1 = 16
	bD = uc - n1
	m.G0 = bD
	Fn3850(m, bD, L, N, rv, rw)
	a = m.M
	rx = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	ry = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(n0))) = ry
	*(*int64)(unsafe.Add(a, uint32(n0)+8)) = rx
	m.G0 = bD + n1
	rz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	rA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	D = rA
	E = rz
	goto l
fR:
	if !(uint64(v) < 9218868437227405312) {
		b4 = int64(uint64(v)>>4) | 9223090561878065152
		b5 = v << 60
		goto D
	}
	if base.B2i32(v == 0) != 0 {
		iA = 0
		b4 = iA
		b5 = iA
		goto D
	}
	nV = base.I32_wrap_i64(base.I64_clz(v))
	Fn3865(m, bA, v, 0, nV+49)
	a = m.M
	rl = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(bA)))
	b4 = base.I64_extend_i32_u(15361-(nV+117)&127)<<48 | (rl ^ 281474976710656)
	b5 = rm
	goto D
fS:
	n2 = b + 576
	ud = m.G0
	bE = ud - 16
	m.G0 = bE
	iD = base.I64_reinterpret_f64(base.F64_mul(oD, float64(0.75)))
	x = iD & 9223372036854775807
	if 9214364837600034815 < uint64(x+-4503599627370496) {
		goto fU
	}
	b8 = int64(uint64(x)>>4) + 4323455642275676160
	b9 = x << 60
F:
	*(*int64)(unsafe.Add(a, uint32(n2))) = b9
	*(*int64)(unsafe.Add(a, uint32(n2)+8)) = b8 | iD&int64(-9223372036854775807-1)
	m.G0 = bE + 16
	n4 = b + 560
	rD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	rE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	ue = m.G0
	n5 = 16
	bF = ue - n5
	m.G0 = bF
	Fn3850(m, bF, L, N, rD, rE)
	a = m.M
	rF = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	rG = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(n4))) = rG
	*(*int64)(unsafe.Add(a, uint32(n4)+8)) = rF
	m.G0 = bF + n5
	rH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	rI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	D = rI
	E = rH
	goto l
fT:
	if !(uint64(w) < 9218868437227405312) {
		b6 = int64(uint64(w)>>4) | 9223090561878065152
		b7 = w << 60
		goto E
	}
	if base.B2i32(w == 0) != 0 {
		iC = 0
		b6 = iC
		b7 = iC
		goto E
	}
	nZ = base.I32_wrap_i64(base.I64_clz(w))
	Fn3865(m, bC, w, 0, nZ+49)
	a = m.M
	rt = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	ru = *(*int64)(unsafe.Add(a, uint32(bC)))
	b6 = base.I64_extend_i32_u(15361-(nZ+117)&127)<<48 | (rt ^ 281474976710656)
	b7 = ru
	goto E
fU:
	if !(uint64(x) < 9218868437227405312) {
		b8 = int64(uint64(x)>>4) | 9223090561878065152
		b9 = x << 60
		goto F
	}
	if base.B2i32(x == 0) != 0 {
		iE = 0
		b8 = iE
		b9 = iE
		goto F
	}
	n3 = base.I32_wrap_i64(base.I64_clz(x))
	Fn3865(m, bE, x, 0, n3+49)
	a = m.M
	rB = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	rC = *(*int64)(unsafe.Add(a, uint32(bE)))
	b8 = base.I64_extend_i32_u(15361-(n3+117)&127)<<48 | (rB ^ 281474976710656)
	b9 = rC
	goto F
eP:
	oa = base.B2i32(aa != i)
	goto eQ
eR:
	if i&F < 0 {
		goto fV
	}
	if F == i {
		goto fW
	}
	ob = base.B2i32(F < i)
fX:
	if ob == 0 {
		goto fY
	}
	at = 34165184
	goto f
fZ:
	if aa^i|(F^i) == 0 {
		goto f0
	}
	oe = 34165192
f1:
	at = oe
	goto f
fY:
	if aa^i|(F^i) == 0 {
		goto f2
	}
	od = 34165192
f3:
	at = od
	goto f
fV:
	if F == i {
		goto f4
	}
	oc = base.B2i32(i < F)
f5:
	if oc == 0 {
		goto fZ
	}
	at = 34165184
	goto f
fW:
	ob = base.B2i32(uint64(aa) < uint64(i))
	goto fX
f4:
	oc = base.B2i32(uint64(i) < uint64(aa))
	goto f5
f2:
	od = 34165176
	goto f3
f0:
	oe = 34165176
	goto f1
eS:
	fy = 1
	goto eT
eU:
	iH = E
	goto eV
eW:
	iI = E
	goto eX
eY:
	iJ = D
	goto eZ
e0:
	iK = D
	goto e1
e2:
	oj = base.B2i32(G != h)
	goto e3
e4:
	if h&p < 0 {
		goto f6
	}
	if p == h {
		goto f7
	}
	ok = base.B2i32(p < h)
f8:
	if ok == 0 {
		goto f9
	}
	au = 34165184
	goto g
ga:
	if G^h|(p^h) == 0 {
		goto gb
	}
	on = 34165192
gc:
	au = on
	goto g
f9:
	if G^h|(p^h) == 0 {
		goto gd
	}
	om = 34165192
ge:
	au = om
	goto g
f6:
	if p == h {
		goto gf
	}
	ol = base.B2i32(h < p)
gg:
	if ol == 0 {
		goto ga
	}
	au = 34165184
	goto g
f7:
	ok = base.B2i32(uint64(G) < uint64(h))
	goto f8
gf:
	ol = base.B2i32(uint64(h) < uint64(G))
	goto gg
gd:
	om = 34165176
	goto ge
gb:
	on = 34165176
	goto gc
e5:
	oo = 1
	goto e6
e7:
	op = base.B2i32(y != ab)
	goto e8
e9:
	if O&H < 0 {
		goto gh
	}
	if H == O {
		goto gi
	}
	oq = base.B2i32(H < O)
gj:
	if oq == 0 {
		goto gk
	}
	av = 34165184
	goto h
gl:
	if y^ab|(H^O) == 0 {
		goto gm
	}
	ot = 34165192
gn:
	av = ot
	goto h
gk:
	if y^ab|(H^O) == 0 {
		goto gp
	}
	os = 34165192
gq:
	av = os
	goto h
gh:
	if H == O {
		goto gr
	}
	or = base.B2i32(O < H)
gs:
	if or == 0 {
		goto gl
	}
	av = 34165184
	goto h
gi:
	oq = base.B2i32(uint64(y) < uint64(ab))
	goto gj
gr:
	or = base.B2i32(uint64(ab) < uint64(y))
	goto gs
gp:
	os = 34165176
	goto gq
gm:
	ot = 34165176
	goto gn
fa:
	bK = -1
	goto fb
fc:
	c6 = rV
	goto fd
fe:
	c7 = rW
	goto ff
fh:
	if -16383 < j {
		az = ay
		aA = ax
		bL = j
		goto m
	}
	Fn3848(m, g+64, ay, ax, 0, 32088147345014784)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(g)+72))
	iT = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if uint32(j) <= 4294934644 {
		goto gt
	}
	az = iT
	aA = iS
	bL = j + 16269
	goto m
fi:
	Fn3848(m, g+16, iR, iQ, 0, 9222809086901354496)
	a = m.M
	ov = 49149
	if uint32(j) < uint32(ov) {
		goto gu
	}
	ow = ov
gv:
	rX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	rY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	az = rY
	aA = rX
	bL = ow + -32766
	goto m
gu:
	ow = j
	goto gv
gt:
	Fn3848(m, g+48, iT, iS, 0, 32088147345014784)
	a = m.M
	ox = -48920
	if uint32(ox) < uint32(j) {
		goto gw
	}
	oy = ox
gx:
	rZ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	r0 = *(*int64)(unsafe.Add(a, uint32(g)+48))
	az = r0
	aA = rZ
	bL = oy + 32538
	goto m
gw:
	oy = j
	goto gx
}
func Fn3795(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aj, G, f, ak, e, d, u, al, H, g, I, h, l, am, an, v int32
	var J, K, L, ao, ap, w, N, O, x, n, P, aq, ar, y, Q, R int32
	var b, as, o, S, i, at, T, z, au, U, V, p, j, k, q, A int32
	var B, W, X, r, av, aw, c, Y, Z, ax, C, aa, s, D, ab, ac int32
	var ay, ad, ae, af, az int32
	var E, aA, aB, ag int64
	var aC, F, aD, t, ah, ai float64
	_ = au
	aj = m.G0
	G = 256
	f = aj - G
	m.G0 = f
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = ak + base.I32_trunc_sat_f64_u(aC)
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d) < uint32(G) {
		goto h
	}
	u = Fn1421(m, d+17, 4)
	a = m.M
	if u == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(d+1)<<5 | 4
	H = u + 16
j:
	g = H
k:
	if d == 1 {
		n = 0
		goto l
	}
	I = 0
	h = I
	l = I
m:
	if E != 67 {
		goto n
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e+l+4))))
	v = am
o:
	J = g + h
	K = 127
	if uint32(v) < uint32(K) {
		goto p
	}
	L = K
q:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(L)
	if E == 67 {
		goto r
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+h+5))))
	w = ao
s:
	N = 127
	if uint32(w) < uint32(N) {
		goto t
	}
	O = N
u:
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(O)
	x = h + 2
	if d&-2 != x {
		h = x
		l = l + 4
		goto m
	}
	if d&1 == 0 {
		b = g
		goto a
	}
	n = x
l:
	P = e + 4
	if E == 67 {
		goto v
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P+n))))
	y = aq
w:
	Q = 127
	if uint32(y) < uint32(Q) {
		goto x
	}
	R = Q
y:
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(R)
	b = g
a:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(as)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = base.B2i32(o == 43) | base.B2i32(o == 45)
	if S != 0 {
		goto z
	}
	i = b
A:
	if l1&-17 != 0 {
		p = l1
		j = i
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at != 48 {
		p = l1
		j = i
		goto b
	}
	if S != 0 {
		goto B
	}
	T = 1
C:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	au = base.B2i32(z&223 == 88)
	if z&223 == 88 {
		goto D
	}
	U = l1
E:
	if z&223 == 88 {
		goto F
	}
	V = 0
G:
	p = U
	j = i + V
b:
	if p != 0 {
		goto H
	}
	k = 10
I:
	if 34 < uint32(k+-2) {
		ai = math.Float64frombits(uint64(0x7ff8000000000000))
		goto c
	}
	q = 0
	F = float64(0)
J:
	A = j + q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	W = (B + -48) & 255
	if uint32(W) <= 9 {
		r = W
		goto d
	}
	X = B | 32
	if 25 < uint32((X+-97)&255) {
		r = 36
		goto d
	}
	r = X&255 + -87
d:
	if uint32(k) <= uint32(r) {
		goto K
	}
	q = q + 1
	F = base.F64_add(base.F64_mul(F, base.F64_convert_i32_u(k)), base.F64_convert_i32_u(r))
	goto J
h:
	if d == 0 {
		b = f
		goto a
	}
	g = f
	goto k
i:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = 48
	H = al
	goto j
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+h+4))))
	v = an
	goto o
p:
	L = v
	goto q
r:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e+l+6))))
	w = ap
	goto s
t:
	O = w
	goto u
v:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(P+n<<1))))
	y = ar
	goto w
x:
	R = y
	goto y
z:
	i = b + 1
	goto A
B:
	T = 2
	goto C
D:
	U = 16
	goto E
F:
	V = 2
	goto G
c:
	if b == f {
		goto e
	}
	if b == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	aa = int32(1) << (uint(base.I32_wrap_i64(ag)) % 32)
	s = b - aa
	D = int32(int64(base.I32_wrap_i64(int64(uint64(ag)>>5))) + int64(aa))
	if 32768 < uint32(D+4) {
		goto L
	}
	ab = 32 - base.I32_clz(D+3)
	ac = ab & 65535 << 2
	ay = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ab)&65535)%64))+-4))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145]))) = s
e:
	m.G0 = f + 256
	return ai
H:
	k = p
	goto I
K:
	if q != 0 {
		goto M
	}
	C = o
	t = math.Float64frombits(uint64(0x7ff8000000000000))
g:
	if C&255 == 45 {
		goto N
	}
	ah = t
O:
	ai = ah
	goto c
M:
	if k != 10 {
		C = o
		t = F
		goto g
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	aw = m.G0
	c = aw - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	Y = c + 16
	Fn2440(m, Y, 0)
	a = m.M
	Z = 1
	Fn2443(m, c, Y, Z, Z)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	aD = Fn3859(m, aB, aA)
	a = m.M
	m.G0 = c + 128
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = ax
	t = aD
	goto g
N:
	ah = base.F64_neg(t)
	goto O
f:
	goto e
L:
	ad = 16
	ae = 32 - base.I32_clz(int32(uint32(D+65543)>>(uint(ad)%32))+-1)
	af = ae & 65535 << 2
	az = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(s+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ae)&65535)%64))<<(uint(ad)%32)+-4))) = az
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146]))) = s
	goto f
}
