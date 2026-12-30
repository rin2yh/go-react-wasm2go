package p25

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p24"
	"unsafe"
)

func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, h int32
	var s, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var j, t, k, bf, bg, bh, bi, bj, bk, u, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var c, bQ, bR, bS, bT, bU, bV, d, v, w, x, y, z, A, B, bW int64
	var bX, C, bY, bZ, b0, b1, b2, b3, b4, b5, D, E, F, G, b6, b7 int64
	var p, b8, b9, ca, cb, cc, H, I, J, K, l, cd, ce, cf, L, cg int64
	var ch, N, ci, cj, O, P, ck, cl, Q, R, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, S, T, cy, cz, cA, cB, q, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, U, V, W, X, cN, cO, r, cP int64
	var cQ, cR, cS, cT, Y, Z, aa, ab, n, cU, cV, cW, ac, ad, cX, cY int64
	var cZ, c0, c1, c2, ae, af, c3, c4, ag, ah, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, ai, aj, df, dg, ak, al, dh, di, dj, dk, dl, dm int64
	var dn, do, e, am, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, o, an int64
	var dz, dA, dB, dC, dD, dE, ao, ap, aq, ar, dF, dG, as, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, f, at, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, au, av, aw, ax, d1, d2, ay, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, az, g, ed, ee, ef, eg, eh, ei, ej, ek, aA int64
	var el, aB, aC, aD, aE, em, en, aF, aG, aH, aI, eo, ep, eq, er, aJ float64
	var aK, es, aL, aM, et float64
	_ = aS
	aN = m.G0
	b = aN - 3648
	m.G0 = b
	if 33030144 <= uint32(b+1600) {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+1600)) < 131073 {
		goto f
	}
	Fn935(m, b+1600)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	c = 0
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
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bR
	Fn2643(m, b+1584, b+1104, 72952, 1251008)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bV
	Fn2643(m, b+1296, b+1088, 72952, 1251080)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = v
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	aS = base.B2i32(d == 0)
	if d == 0 {
		goto g
	}
	if d != 7 {
		goto C
	}
	el = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto g
	}
C:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = w
	Fn2643(m, b+1520, b+1072, 67016, 1474712)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	y = 4681579223826038784
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = A
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bX
	Fn1713(m, b+1552, b+1056, b+1040, b+1024)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(C+-1) {
		goto D
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto h
	}
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b5
	Fn2643(m, b+1488, b+976, 67016, 1474784)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = E
	F = 4681580873093480448
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	Fn1713(m, b+1296, b+960, b+944, b+928)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = p
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b8
	if 1 < uint64(p+-1) {
		goto E
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	h = b + 1504
l:
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = J
F:
	l = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = l
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cf
	if l == 0 {
		goto m
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	s = base.I32_trunc_sat_f64_u(em)
	if l != 7 {
		goto G
	}
	if s == 0 {
		goto m
	}
G:
	i = base.I32_wrap_i64(l)
	if i != 2 {
		goto H
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if a4 == 0 {
		goto J
	}
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	Fn1562(m, b+1296, b+800, 99576, b+784, 1251296, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ct
	if d == 0 {
		goto n
	}
	if d != 7 {
		goto K
	}
	en = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(en) == 0 {
		goto n
	}
K:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cx
	Fn2643(m, b+1456, b+768, 67016, 1474856)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = S
	T = 4681582522360922112
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = T
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	Fn1713(m, b+1296, b+752, b+736, b+720)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = q
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cC
	if 1 < uint64(q+-1) {
		goto L
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto o
	}
p:
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cM
	Fn2643(m, b+1296, b+672, 67016, 1474928)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = W
	X = 4681584171628363776
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	Fn1713(m, b+1296, b+656, b+640, b+624)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = r
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cP
	if 1 < uint64(r+-1) {
		goto M
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	j = b + 1504
s:
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aa
N:
	n = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = n
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cW
	if n == 0 {
		goto t
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	t = base.I32_trunc_sat_f64_u(eo)
	if n != 7 {
		goto O
	}
	if t == 0 {
		goto t
	}
O:
	k = base.I32_wrap_i64(n)
	if k != 2 {
		goto P
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if bi == 0 {
		goto R
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	Fn1562(m, b+1296, b+496, 99624, b+480, 1251512, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	Fn2643(m, b+1296, b+464, 98424, 1251584)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ai
	u = Fn2624(m, b+448, 99680, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_s(u)
	if u == 0 {
		goto b
	}
	if d == 0 {
		goto S
	}
	if d != 7 {
		goto u
	}
	ep = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ep) != 0 {
		goto u
	}
S:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dg
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == 0 {
		goto T
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = al
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn1562(m, b+1504, b+48, 99696, b+32, 1251656, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bn == 0 {
		goto U
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dm
	Fn1562(m, b+1296, b+16, 98424, b, 1251728, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 3648
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 0
	goto F
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b1
	Fn2643(m, b+1296, b+992, 99576, 1251152)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b3
	h = b + 1520
	goto l
D:
	if C == 0 {
		goto i
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bZ
	aV = Fn2518(m, b+1008)
	a = m.M
	if aV == 0 {
		goto i
	}
	goto h
j:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cc
	Fn2643(m, b+1296, b+896, 99600, 1251224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = H
	h = b + 1504
	goto l
E:
	if p == 0 {
		goto k
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ca
	aZ = Fn2518(m, b+912)
	a = m.M
	if aZ == 0 {
		goto k
	}
	goto j
H:
	if i < 6 {
		goto c
	}
	if base.B2i32(s == 0)&base.B2i32(i == 7) != 0 {
		goto c
	}
	if i|128 == 195 {
		goto c
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = L
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	N = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = L
	Fn1158(m, b+1536, b+880, b+864)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
V:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = P
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	Fn1199(m, b+1296, b+848, b+832)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Q
	Fn1734(m, b+1296, b+816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cn
	goto I
c:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cj
	goto V
J:
	Fn2532(m, 42, 67560)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = 0
	goto N
o:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	Fn2643(m, b+1296, b+688, 99624, 1251368)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cI
	j = b + 1520
	goto s
L:
	if q == 0 {
		goto p
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cE
	a8 = Fn2518(m, b+704)
	a = m.M
	if a8 == 0 {
		goto p
	}
	goto o
q:
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	Fn2643(m, b+1296, b+592, 99648, 1251440)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Y
	j = b + 1504
	goto s
M:
	if r == 0 {
		goto r
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	bd = Fn2518(m, b+608)
	a = m.M
	if bd == 0 {
		goto r
	}
	goto q
P:
	if k < 6 {
		goto d
	}
	if base.B2i32(t == 0)&base.B2i32(k == 7) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	ac = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ad
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	Fn1158(m, b+1296, b+576, b+560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c0
W:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c4
	Fn1199(m, b+1296, b+544, b+528)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	Fn1734(m, b+1296, b+512)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c6
	goto Q
d:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c2
	goto W
X:
	Fn2532(m, 42, 67560)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f
	at = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dS
	if f == 0 {
		goto w
	}
	if base.I32_wrap_i64(f) == 2 {
		goto w
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(es) != 0) != 0 {
		goto Y
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if bF == 0 {
		goto aa
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dY
	Fn1562(m, b+1296, b+224, 99712, b+208, 1252232, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d0
	Fn2643(m, b+1344, b+192, 67016, 1475072)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	au = 4681590768698130432
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	Fn1713(m, b+1376, b+176, b+160, b+144)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(ay+-1) {
		goto ab
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto x
	}
y:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	Fn2643(m, b+1296, b+96, 99760, 1252376)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ec
ac:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l2))) = az
	g = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = az
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ee
	if g == 0 {
		goto z
	}
	if base.I32_wrap_i64(g) == 2 {
		goto z
	}
	et = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(et) != 0) != 0 {
		goto ad
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 0
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if bN == 0 {
		goto X
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	Fn1562(m, b+1312, b+80, 99744, b+64, 1252448, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
e:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	Fn2643(m, b+1296, b+240, 99728, 1252160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dQ
	goto v
af:
	Fn2532(m, 42, 67560)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2532(m, 42, 67560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2532(m, 42, 67560)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2532(m, 42, 67560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2532(m, 42, 67560)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = do
	Fn2643(m, b+1296, b+432, 98424, 1251800)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	am = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = am
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dq
	if e == 0 {
		goto A
	}
	if base.I32_wrap_i64(e) == 2 {
		goto A
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eq) != 0) != 0 {
		goto ah
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 0
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if bq == 0 {
		goto ag
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	Fn1562(m, b+1472, b+416, 98424, b+400, 1251872, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dy
	Fn2643(m, b+1296, b+384, 99696, 1251944)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = o
	an = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = an
	if o == 0 {
		goto B
	}
	if o != 7 {
		goto aj
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(er) == 0 {
		goto B
	}
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bt == 0 {
		goto af
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	Fn1562(m, b+1440, b+368, 99696, b+352, 1252016, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
ah:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ds
	goto ai
B:
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dE
	Fn2643(m, b+1408, b+336, 67016, 1475000)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ao = 4681588569674874880
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	Fn1713(m, b+1440, b+320, b+304, b+288)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(as+-1) {
		goto ak
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto e
	}
al:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	Fn2643(m, b+1296, b+256, 99712, 1252088)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dM
	goto v
ak:
	if as == 0 {
		goto e
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dI
	bx = Fn2518(m, b+272)
	a = m.M
	if bx == 0 {
		goto e
	}
	goto al
Y:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dU
	goto Z
aa:
	Fn2532(m, 42, 67560)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d6
	Fn2643(m, b+1296, b+112, 99744, 1252304)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d8
	goto ac
ab:
	if ay == 0 {
		goto y
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d4
	bJ = Fn2518(m, b+128)
	a = m.M
	if bJ == 0 {
		goto y
	}
	goto x
ad:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eg
	goto ae
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bV, b, bW, bX, w, d, x, am, bY, an, ao, O, y, bZ, b0, b1 int32
	var b2, z, b3, b4, A, ap, aq, ar, b5, b6, b7, P, b8, as, b9, Q int32
	var ca, cb, at, q, au, B, cc, cd, ce, cf, cg, ch, C, ci, cj, ck int32
	var cl, cm, cn, co, av, aw, R, S, cp, T, ax, r, D, U, V, cq int32
	var cr, cs, ay, az, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var aA, aB, cF, cG, cH, aC, cI, cJ, aD, i, cK, cL, cM, aE, cN, cO int32
	var cP, cQ, aF, cR, aG, E, cS, cT, cU, aH, aI, F, cV, cW, cX, aJ int32
	var aK, aL, W, G, cY, cZ, c0, s, H, aM, c1, aN, c2, X, aO, aP int32
	var c3, c4, aQ, c5, aR, j, c6, c7, c8, aS, c9, da, aT, db, aU, I int32
	var dc, dd, de, df, dg, dh, di, Y, Z, aa, dj, dk, dl, dm, dn, ab int32
	var do, dp, dq, dr int32
	var c, ds, dt, du, dv, dw, dx, J, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, ac, dI, dJ, aV, dK, dL, dM, aW, dN, aX, dO, dP, aY, dQ int64
	var dR, aZ, a0, dS, dT, dU, dV, a1, dW, a2, dX, dY, dZ, d0, d1, d2 int64
	var k, a3, a4, d3, d4, d5, d6, d7, d8, a5, d9, ea, eb, ec, a6, ed int64
	var ee, a7, ef, eg, a8, a9, ba, eh, ei, ej, ek, el, em, en, bb, bc int64
	var bd, eo, ep, eq, er, es, et, eu, be, bf, ev, ew, ex, ey, ad, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, ae, l, eN int64
	var af, bg, eO, eP, ag, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, bh, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, fx, bi, bj, bk, bl, bm, K, bn, h, bo, fy, fz, fA, bp, n int64
	var fB, fC, fD, fE, fF, fG, bq, br, fH, bs, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, bt, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bu, bv, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, bw, bx, gq, gr, gs, gt, by, bz int64
	var gu, gv, bA, gw, gx, bB, gy, gz, bC, gA, gB, bD, e, gC, gD, gE int64
	var gF int64
	var ah, gG, gH, gI, bE, gJ, gK, gL, gM, bF, bG, gN, bH, bI, gO, gP float64
	var ai, bJ, bK, bL, o, bM, bN, L, bO, t, bP, gQ, bQ, aj, ak, bR float64
	var u, v, gR, bS, gS, al, gT, gU, N, f, g, p, gV, gW, gX, bT float64
	var bU, gY, gZ float64
	_, _ = ce, cl
	bV = m.G0
	b = bV - 4048
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bW-(b+1984)) < 131073 {
		goto r
	}
	Fn935(m, b+1984)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
r:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	ah = *(*float64)(unsafe.Add(a, uint32(l4)))
	ds = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = base.I32_wrap_i64(ds)
	switch w {
	case 0:
		goto M
	default:
	case 7:
		goto N
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(l1)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	x = d + l1
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(x)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dt
	gG = *(*float64)(unsafe.Add(a, uint32(x)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = gG
	am = b + 1936
	bY = 2
	an = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[3]))))
	O = an * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4])))
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if uint32(bZ) <= uint32(y) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[4]))) = y + ao
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = 7
	*(*uint8)(unsafe.Add(a, uint32(b0+int32(uint32(y)>>4)))) = uint8(b1)
	z = y
P:
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(z)
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	A = b4 + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(bY)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(b3)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	ap = z + 16
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto Q
	}
	ar = aq
R:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ar
	du = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dx
	Fn2643(m, b+1888, b+1248, 67544, 1081664)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	Fn1720(m, b+1904, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dF
	Fn2643(m, b+1968, b+1168, 68296, 1081736)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dH
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ac == 0 {
		goto e
	}
	gH = *(*float64)(unsafe.Add(a, uint32(l5)))
	P = base.I32_trunc_sat_f64_u(gH)
	if ac != 7 {
		goto S
	}
	if P == 0 {
		goto e
	}
S:
	dI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dJ
	Fn2643(m, b+4032, b+1152, 68296, 1081808)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aV
	dK = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dK
	if base.I32_wrap_i64(aV) == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 4607182418800017408
U:
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dM
	Fn2643(m, b+4032, b+1136, 68296, 1081880)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aW
	dN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dN
	Q = base.I32_wrap_i64(aW)
	if Q < 6 {
		goto f
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.B2i32(Q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gJ) == 0) != 0 {
		goto f
	}
	if Q|128 == 195 {
		goto f
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aX
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dP
	aY = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aX
	Fn1158(m, b+1920, b+1120, b+1104)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
V:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aZ
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dT
	Fn1199(m, b+1872, b+1088, b+1072)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dV
W:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a1
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dW
	at = 0
	a2 = a1 & 4294967295
	if a2 != 7 {
		C = at
		goto g
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	q = base.I32_trunc_sat_f64_u(gK)
	au = d + q
	B = int32(*(*uint16)(unsafe.Add(a, uint32(au)+6)))
	if B == 0 {
		C = q
		goto g
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dY
	cc = Fn1189(m, b+1056)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		C = q
		goto g
	}
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cf+cg+B*24)+22)))
	if ch == 0 {
		goto X
	}
	C = q
g:
	dZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d0
	Fn1036(m, b+4032, b+1040)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d2
	gL = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cj = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gL))))
	av = C
	aw = at
	R = cj
	S = 65536
Y:
	cp = *(*int32)(unsafe.Add(a, _consts[8]))
	if R == 0 {
		goto e
	}
	T = d + P
	ax = base.I32_wrap_i64(ac)
	r = aw + d + 4
	D = 0
	U = d
Z:
	if S != 65536 {
		goto aa
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	V = d + base.I32_trunc_sat_f64_u(gM)
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cq) <= uint32(D) {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(cr) <= uint32(D) {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	k = *(*int64)(unsafe.Add(a, uint32(U+cs)))
	if k == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(k) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = k
i:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d4
ac:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d+av)+6)))
	if S == cv {
		goto c
	}
	if a2 != 7 {
		goto ad
	}
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	if cw == cp {
		goto c
	}
ad:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d8
	Fn1554(m, b+1568, b+1024, b+1008)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(a5+-1) {
		goto ae
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto c
	}
b:
	aH = D + 1
	if R != aH {
		r = r + 12
		D = aH
		U = U + 8
		goto Z
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	gU = *(*float64)(unsafe.Add(a, uint32(l7)))
	aI = base.I32_trunc_sat_f64_u(gU)
	F = d + aI
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	N = base.F64_add(base.F64_convert_i32_u(cV), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = N
	if base.F64_ne(N, float64(1)) != 0 {
		goto af
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if cW == 0 {
		goto ag
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ft
	Fn1562(m, b+4032, b+112, 69488, b+96, 1082096, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fv
t:
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gc
	Fn2643(m, b+4032, b+80, 68448, 1082240)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gg
	Fn353(m, b+1952, l1, b+64, b+48, b+32)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if di == 0 {
		goto ah
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gk
	Y = b + 16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z < 6 {
		goto u
	}
	if Z&2147483519 == 67 {
		goto u
	}
	gY = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gY) != 0) != 0 {
		aa = Y
		goto ai
	}
u:
	aa = b
ai:
	gl = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gm
aj:
	m.G0 = b + 4048
	return
a:
	return
v:
	if w < 6 {
		goto j
	}
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ah) == 0) != 0 {
		goto j
	}
	if w|128 == 195 {
		goto j
	}
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bw
	bx = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bx
	gq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bw
	Fn1158(m, b+1968, b+1456, b+1440)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
ak:
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = by
	bz = 4679504995140239360
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = by
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gv
	Fn1199(m, b+1952, b+1424, b+1408)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if ab < 6 {
		goto k
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gZ) == 0) != 0 {
		goto k
	}
	if ab|128 == 195 {
		goto k
	}
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bA
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gx
	bB = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bA
	Fn1158(m, b+1936, b+1392, b+1376)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
al:
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bC
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gB
	bD = 4679429128837922816
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bC
	Fn1199(m, b+1920, b+1360, b+1344)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gD
	Fn1015(m, b+1680, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gF
	Fn2530(m, b+1264)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto v
	}
	goto s
M:
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto s
	}
	goto v
O:
	b2 = Fn2534(m, ao, 7)
	a = m.M
	z = b2
	goto P
Q:
	ar = ap
	goto R
am:
	Fn2532(m, 42, 67560)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 2
	gI = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	as = base.I32_trunc_sat_f64_u(gI)
	if as != 0 {
		goto an
	}
	bE = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bE
	if as == 0 {
		goto W
	}
	goto U
an:
	bE = float64(1)
	goto ao
f:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dR
	goto V
X:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = *(*int32)(unsafe.Add(a, uint32(cm+cn+B*24)+8))
	av = q
	aw = co + 8
	R = ck
	S = B
	goto Y
h:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = a4
	goto i
aa:
	az = 4
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r+az))))
	if ct&az == 0 {
		goto b
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	if a3 == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a3
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(cu)
	goto ac
ab:
	if k&4398046511104 != 0 {
		ay = b + 4032
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto i
c:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ec
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a6
	gN = *(*float64)(unsafe.Add(a, uint32(x)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = gN
	if a6 != 6 {
		goto ap
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ee
	Fn1538(m, b+1552, b+896)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(a7+-1) {
		goto aq
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto w
	}
x:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = be
	ev = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(l5)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ev
	Fn1713(m, b+4032, b+784, b+768, b+752)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
y:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ad
	if 1 < uint64(ad+-1) {
		goto ar
	}
	bJ = float64(0)
	aA = base.F64_gt(ai, bJ) | base.F64_lt(ai, bJ)
	if aA != 0 {
		goto z
	}
	if aA != 0 {
		goto as
	}
	bK = float64(1)
at:
	o = bK
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = o
	bM = float64(0)
	if base.F64_gt(o, bM)|base.F64_lt(o, bM) != 0 {
		L = o
		goto au
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eE
	cG = Fn2624(m, b+704, 69456, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	bN = base.F64_convert_i32_s(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bN
	L = bN
au:
	bO = float64(0)
	if base.F64_gt(L, bO)|base.F64_lt(L, bO) != 0 {
		t = L
		goto av
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eG
	cH = Fn2624(m, b+688, 69472, 8)
	a = m.M
	t = base.F64_convert_i32_s(cH)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = t
	bP = float64(0)
	if base.F64_gt(t, bP)|base.F64_lt(t, bP) != 0 {
		ak = t
		goto aw
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eI
	aC = Fn2624(m, b+672, 68440, 3)
	a = m.M
	if aC != 0 {
		goto ax
	}
	aj = base.F64_convert_i32_u(aC)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = aj
	ak = aj
aw:
	bR = float64(0)
	if base.F64_gt(ak, bR)|base.F64_lt(ak, bR) != 0 {
		goto b
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eM
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	u = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if ax != 72 {
		goto az
	}
	if ae != 1 {
		goto m
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_u(v)
aA:
	if 2147483646 < uint32(i) {
		goto B
	}
	if base.F64_ne(v, base.F64_convert_i32_u(i)) != 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cK) <= uint32(i) {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cL) <= uint32(i) {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+cM+i<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto aB
	}
	ag = 1
	al = base.F64_reinterpret_i64(l)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = al
n:
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1800)))
	if base.I32_wrap_i64(ae) != 1 {
		goto aC
	}
	aF = base.I32_wrap_i64(bh)
	if aF == 72 {
		goto aD
	}
	if aF != 0 {
		goto aE
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if a5 == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ea
	cy = Fn2518(m, b+992)
	a = m.M
	if cy == 0 {
		goto b
	}
	goto c
ap:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bb
	Fn2643(m, b+4032, b+976, 67040, 1467368)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = gP
	bd = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bd
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eu
	Fn1720(m, b+4032, b+960, b+944, b+928, b+912)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto y
w:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	Fn2643(m, b+4032, b+864, 67040, 1081952)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = gO
	ba = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ba
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = en
	Fn1720(m, b+4032, b+848, b+832, b+816, b+800)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto y
aq:
	if a7 == 0 {
		goto x
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eg
	cz = Fn2518(m, b+880)
	a = m.M
	if cz == 0 {
		goto x
	}
	goto w
z:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eC
	cF = Fn2624(m, b+720, 68296, 3)
	a = m.M
	o = base.F64_convert_i32_s(cF)
	goto l
ar:
	if ad != 0 {
		goto aF
	}
	o = float64(1)
	goto l
as:
	bK = float64(0)
	goto at
aF:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eA
	aB = Fn2518(m, b+736)
	a = m.M
	if aB != 0 {
		goto z
	}
	if aB != 0 {
		goto aG
	}
	bL = float64(1)
aH:
	o = bL
	goto l
aG:
	bL = float64(0)
	goto aH
ax:
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eK
	Fn2643(m, b+1792, b+656, 68440, 1082024)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+1800))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if cJ|base.I32_trunc_sat_f64_u(gQ) != 0 {
		goto aI
	}
	bQ = float64(1)
aJ:
	aj = bQ
	goto ay
aI:
	bQ = float64(0)
	goto aJ
m:
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e3
	Fn1714(m, b+4032, b+608, b+592)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e5
	goto n
az:
	if ax&-129 != 67 {
		goto m
	}
	if ae != 1 {
		goto m
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eX
	Fn1117(m, b+4032, b+640, b+624)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eZ
	goto n
A:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aK
	}
	aD = 0
aL:
	i = aD
	goto aA
aK:
	aD = -1
	goto aL
B:
	eQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eT
	Fn1714(m, b+1776, b+576, b+560)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto n
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(P)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eO
	Fn1614(m, b+4032, b+544, i)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	gS = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	ag = eP
	al = gS
	goto C
aB:
	if l&4398046511104 == 0 {
		goto aM
	}
	aE = b + 4032
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	af = eN
	bS = gR
aN:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		al = bS
		goto C
	}
	goto d
aM:
	af = int64(uint64(l)>>43) & 255
	bS = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aN
aC:
	if bh == 0 {
		goto am
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fp
	Fn1157(m, b+4032, b+528, b+512, b+496)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
aE:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fj
	Fn1157(m, b+4032, b+416, b+400, b+384)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
aD:
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto D
	}
	E = base.I32_trunc_sat_f64_u(u)
aO:
	if 2147483646 < uint32(E) {
		goto E
	}
	if base.F64_ne(u, base.F64_convert_i32_u(E)) != 0 {
		goto E
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e7
	Fn2609(m, base.I32_trunc_sat_f64_u(gT), E, b+432)
	a = m.M
	goto b
D:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aP
	}
	aG = 0
aQ:
	E = aG
	goto aO
aP:
	aG = -1
	goto aQ
E:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fd
	Fn1157(m, b+4032, b+480, b+464, b+448)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
ag:
	Fn2532(m, 42, 67560)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn2532(m, 42, 67560)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if base.F64_gt(N, float64(1)) == 0 {
		goto t
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aK = 72
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[3]))))
	W = aJ * 12
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	if uint32(cY) <= uint32(G) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4]))) = G + aL
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(cZ+int32(uint32(G)>>4)))) = uint8(aK)
	s = G
aT:
	H = d + s
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fx
	aM = b + 368
	f = *(*float64)(unsafe.Add(a, uint32(aM)))
	bi = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto o
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aU
	}
	bk = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bk) {
		goto aV
	}
	bl = bk
aW:
	K = bl
F:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = c4 + s
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 1
	if K == 0 {
		goto aX
	}
	bn = K
aY:
	*(*int64)(unsafe.Add(a, uint32(aQ+c3)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fy
	Fn1392(m, b+1760, b+352, b+336, b+320)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	g = float64(0)
aZ:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fA
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = g
	p = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = p
	if base.F64_gt(p, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto G
	}
	j = base.I32_trunc_sat_f64_u(p)
a0:
	if 2147483646 < uint32(j) {
		goto H
	}
	if base.F64_ne(p, base.F64_convert_i32_u(j)) != 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(c6) <= uint32(j) {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(c7) <= uint32(j) {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+c8+j<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = n
q:
	br = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = br
	fH = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fH
	if base.I32_wrap_i64(br) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(aI)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bs
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fI
	Fn1614(m, b+4032, b+272, j)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fK
a2:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fM
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if aT == 72 {
		goto a4
	}
	if aT != 0 {
		goto a5
	}
	Fn2532(m, 42, 67560)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	c0 = Fn2534(m, aL, aK)
	a = m.M
	s = c0
	goto aT
o:
	K = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto F
aU:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto o
	}
a6:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	aP = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
a7:
	K = base.I64_extend_i32_u(aP) | -2212217395085312
	goto F
aV:
	bl = 9221120237041090560
	goto aW
I:
	c1 = 0
	aN = Fn2512(m, c1, 4)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aN + c2
	bm = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(f, float64(0))
	if uint64(bm) < 4294967296 {
		goto a8
	}
	aO = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aO
	aP = aN
	goto a7
a8:
	aO = 1
	goto a9
aX:
	bn = -2243003720663040
	goto aY
ba:
	de = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if de == 0 {
		goto aR
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	Fn1562(m, b+4032, b+144, 69488, b+128, 1082168, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ga
	goto t
G:
	if base.F64_gt(p, float64(0)) != 0 {
		goto bb
	}
	aR = 0
bc:
	j = aR
	goto a0
bb:
	aR = -1
	goto bc
p:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bq
	goto q
H:
	fB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fE
	Fn1152(m, b+4032, b+304, b+288)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fG
	goto a3
a1:
	if n&4398046511104 != 0 {
		aS = b + 4032
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
J:
	bU = base.F64_add(g, float64(1))
	if base.F64_lt(bU, N) != 0 {
		g = bU
		goto aZ
	}
	goto ba
a5:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f2
	Fn1157(m, b+4032, b+192, b+176, b+160)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f4
	goto J
a4:
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto K
	}
	I = base.I32_trunc_sat_f64_u(g)
bd:
	if 2147483646 < uint32(I) {
		goto L
	}
	if base.F64_ne(g, base.F64_convert_i32_u(I)) != 0 {
		goto L
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fO
	Fn2609(m, base.I32_trunc_sat_f64_u(gV), I, b+208)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bt = fP
	bT = gW
be:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = bT
	goto J
K:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bf
	}
	aU = 0
bg:
	I = aU
	goto bd
bf:
	aU = -1
	goto bg
L:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fV
	Fn1157(m, b+4032, b+256, b+240, b+224)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	gX = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	bt = fW
	bT = gX
	goto be
ah:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gp
	goto aj
j:
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gt
	goto ak
k:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gz
	goto al
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, A, B, C, D, k, l, n, E, F, o, G, p, H, I int32
	var J, K, L, N, q, O, P, Q, R, S, r, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, s, e, ad, ae, h, af, ag, c, ah int64
	var ai, aj, ak, al, am, an, ao, ap, aq, d, ar, as, at, au, av, aw int64
	var g, ax, ay, t, az, aA, u int64
	var f, v, i, w, x, j, aB, y float64
	_ = H
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+400)) < 131073 {
		goto c
	}
	Fn935(m, b+400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn2643(m, b+384, b+272, 88008, 1221848)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if Y == 1 {
		k = b + 384
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aa
	Fn1032(m, b+368, b+256)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = b + 368
i:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	if n&67108864 == 0 {
		goto d
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	Fn2643(m, b+368, b+240, 87840, 1221920)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+368))
	s = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l5))) = x
	if base.I32_wrap_i64(s) != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto d
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	o = F + 596
	e = 0
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn2643(m, b+352, b+224, 87784, 1221992)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+352))
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if h != 1 {
		goto m
	}
	if base.F64_eq(j, float64(4)) != 0 {
		goto f
	}
	if base.F64_eq(j, float64(22)) != 0 {
		goto g
	}
h:
	if e != 6 {
		Q = 0
		R = Fn2512(m, Q, 6)
		a = m.M
		S = *(*int32)(unsafe.Add(a, _consts[1]))
		r = R + S
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(r))) = o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	ar = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	at = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aw
	Fn384(m, b+352, b+208, l2, b+192, b+176, b+160, b+144)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	g = 6
b:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn2643(m, b+352, b, 87808, 1222136)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+352))
	t = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l5))) = y
	if base.I32_wrap_i64(t) != 7 {
		e = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		e = g
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V == 0 {
		goto o
	}
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
p:
	m.G0 = b + 2448
	return
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		l = 0
		goto q
	}
	v = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), v)), f)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	w = i
s:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
q:
	n = l
	goto k
r:
	w = base.F64_add(i, v)
	goto s
f:
	an = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn395(m, b+352, l2, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = e
	goto b
g:
	af = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn2643(m, b+352, b+128, 87936, 1222064)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if J != 7 {
		g = e
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.I32_trunc_sat_f64_u(aB) != 0 {
		g = e
		goto b
	}
	if e != 6 {
		K = 0
		L = Fn2512(m, K, 6)
		a = m.M
		N = *(*int32)(unsafe.Add(a, _consts[1]))
		q = L + N
		*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(q))) = o
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	Fn384(m, b+352, b+112, l2, b+96, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
m:
	p = base.I32_trunc_sat_f64_u(j)
	H = base.B2i32(base.I32_wrap_i64(h) != 1)
	if base.I32_wrap_i64(h) != 1 {
		goto t
	}
	if p == 4 {
		goto f
	}
t:
	if base.I32_wrap_i64(h) != 1 {
		goto h
	}
	if p != 22 {
		goto h
	}
	goto g
o:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto p
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, c, d, e int64
	var x float64
	f = m.G0
	b = f - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+96)) < 131073 {
		goto b
	}
	Fn935(m, b+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn2643(m, b+80, b+48, 87840, 1220840)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = q
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 7 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto e
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn395(m, b+64, l1, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn2643(m, b+64, b, 87808, 1224224)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
		d = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l2))) = d
		goto c
	}
a:
	return
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2144
	return
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bG, b, U, y, bH, bI, bJ, z, bK, q, j, bL, e, V, W, bM int32
	var A, r, k, bN, f, X, Y, bO, B, bP, s, l, bQ, g, Z, aa int32
	var bR, t, bS, bT, ab, ac, bU, bV, ad, D, E, u, ae, bW, bX, af int32
	var bY, ag, bZ, ah, ai, aj, b0, b1, b2, b3, ak, n, b4, b5, d, al int32
	var F, b6, b7, b8, am, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var an, ao, ck, cl, ap, G, H, v, aq, cm, cn, ar, co, as, cp, at int32
	var au, av, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aw int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, ax, C, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, ay, cY, az, cZ, c0, aA, aB, c1, c2 int32
	var aC, I, J, w, aD, c3, c4, aE, c5, aF, c6, aG, aH, aI, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, aJ, aK, K, aL, aM, dh, L, di int32
	var dj, dk int32
	var c, dl, dm, o, N, aN, dn, do, aO, dp, dq, dr, ds, dt, O, aP int64
	var du, dv, aQ, dw, dx, dy, dz, dA, dB, dC, aR, aS, aT, aU, aV, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, aW, dO, dP, dQ, dR, P int64
	var Q, aX, dS, dT, dU, aY, i, aZ, a0, dV, dW, dX, dY, dZ, a1, a2 int64
	var p, a3, a4, a5, d0, d1, d2, d3, a6, a7, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, a8, a9, ba, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bb, bc, eO, eP, bd int64
	var be, eQ, eR, bf, bg, eS, eT, eU, eV, R, eW, eX, eY, eZ, e0, bh int64
	var bi, e1, e2, e3, e4, bj, bk, S, bl, bm, e5, e6, e7, e8, bn, bo int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, bp, h, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, bq, fs, ft, br, bs, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, bt, bu, fK, fL, fM, bv int64
	var x, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bw, bx, fZ float64
	var f0, by, T, bz, bA, bB, bC, bD, f1, bE, bF float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bT, bV, bW, cf, cj, cl, cm, cs, cB, cU, c0, c2, c3, da, dj
	bG = m.G0
	b = bG - 4000
	m.G0 = b
	U = -1
	y = 0
I:
	switch U + -1 {
	case 0:
		aj = y
		goto o
	case 1:
		av = y
		goto p
	case 2:
		aI = y
		goto q
	default:
	}
	if 33030144 <= uint32(b+1952) {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bH-(b+1952)) < 131073 {
		goto r
	}
	Fn935(m, b+1952)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dm
	Fn2643(m, b+1936, b+1144, 87784, 1220912)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	o = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if o != 1 {
		goto J
	}
	if base.F64_eq(x, float64(5)) != 0 {
		goto c
	}
	if base.F64_eq(x, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(x, float64(6)) != 0 {
		goto s
	}
	if base.F64_ne(x, float64(18)) != 0 {
		goto f
	}
K:
	c0 = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = aA + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = aB
	c1 = *(*int32)(unsafe.Add(a, _consts[12]))
	if aA < c1 {
		aF = aB
		goto t
	}
	c2 = 0
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if aC <= I {
		aD = I
		goto L
	}
	J = I
M:
	if J != 0 {
		goto N
	}
	w = 8
O:
	if w < aC {
		J = w
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = w
	aD = w
L:
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[13]))
	aE = Fn931(m, c4, aD*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = aE
	if aE != 0 {
		goto P
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	m.G0 = b + 4000
	return
Q:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = dk + -1
	goto b
u:
	goto Q
a:
	dg = int32(m.ExcTag)
	fM = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dg == 0 {
		goto R
	}
	m.ExcPending = 1
S:
	return
q:
	if aI != 0 {
		goto T
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fp
	Fn2643(m, b+1312, b+888, 87856, 1222496)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fr
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bq+-1) {
		goto U
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l3)))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto v
	}
w:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fJ
	Fn2643(m, b+1888, b+824, 87856, 1224008)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bt
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bu
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bt
	Fn600(m, b+1264, b+808, b+792)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto u
g:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = Fn2512(m, cW, 6)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[1]))
	az = ay + cY
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(az))) = cX + 596
	bp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bp
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	Fn384(m, b+1376, b+72, l1, b+56, b+40, b+24, b+8)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
h:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = cV + -1
	goto x
i:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eN
	Fn2643(m, b+1568, b+344, 87856, 1221344)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bb
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eP
	Fn2643(m, b+1552, b+328, 87976, 1221416)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = be
	Fn2643(m, b+1888, b+312, 72952, 1221488)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	switch cI {
	case 0:
		goto V
	default:
	case 7:
		goto W
	}
y:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eR
	Fn2643(m, b+1728, b+296, 67016, 1474208)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bf
	bg = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bg
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	Fn1713(m, b+1536, b+280, b+264, b+248)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = R
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eW
	if 1 < uint64(R+-1) {
		goto X
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto z
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
Y:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e4
	Fn2643(m, b+1488, b+200, 72952, 1221632)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bj
	S = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if S == 0 {
		goto A
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ax = base.I32_trunc_sat_f64_u(f1)
	if S != 7 {
		goto Z
	}
	if ax == 0 {
		goto A
	}
Z:
	C = base.I32_wrap_i64(S)
	if C != 2 {
		goto aa
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 0
ab:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if cR != 0 {
		goto ac
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto g
B:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if cy != 0 {
		goto ad
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto g
j:
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eF
	Fn2643(m, b+1856, b+680, 87976, 1222280)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eH
	goto B
ae:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eD
	Fn394(m, b+1168, l1, b+984, b+968)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
p:
	if av != 0 {
		goto af
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = el
	Fn2643(m, b+1360, b+712, 87856, 1222208)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a8
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ba+-1) {
		goto ag
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto C
	}
	goto j
s:
	cj = 0
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = an + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ao
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	if an < ck {
		as = ao
		goto D
	}
	cl = 0
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if ap <= G {
		aq = G
		goto ah
	}
	H = G
ai:
	if H != 0 {
		goto aj
	}
	v = 8
ak:
	if v < ap {
		H = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = v
	aq = v
ah:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[13]))
	ar = Fn931(m, cn, aq*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = ar
	if ar != 0 {
		goto al
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if aj != 0 {
		goto am
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dN
	Fn2643(m, b+1920, b+568, 87856, 1220984)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aW+-1) {
		goto an
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto E
	}
	goto i
c:
	bT = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = ab + 1
	*(*int32)(unsafe.Add(a, _consts[11])) = ac
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	if ab < bU {
		ag = ac
		goto F
	}
	bV = 0
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if ad <= D {
		ae = D
		goto ao
	}
	E = D
ap:
	if E != 0 {
		goto aq
	}
	u = 8
ar:
	if u < ad {
		E = u
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = u
	ae = u
ao:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	af = Fn931(m, bX, ae*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[13])) = af
	if af != 0 {
		goto as
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N
	aN = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aN
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = N
	q = b + 1128
	j = b + 1112
	bL = m.G0
	e = bL - 32
	m.G0 = e
	aO = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aO != N {
		goto at
	}
	dp = *(*int64)(unsafe.Add(a, uint32(j)+8))
	fN = *(*float64)(unsafe.Add(a, uint32(q)))
	fO = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(dp == 1) & base.F64_eq(fN, fO)
k:
	m.G0 = e + 32
	if A != 0 {
		goto au
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = O
	aP = 4627167142146473984
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aP
	du = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	r = b + 1096
	k = b + 1080
	bN = m.G0
	f = bN - 32
	m.G0 = f
	aQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if aQ != O {
		goto av
	}
	dw = *(*int64)(unsafe.Add(a, uint32(k)+8))
	fR = *(*float64)(unsafe.Add(a, uint32(r)))
	fS = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(dw == 1) & base.F64_eq(fR, fS)
l:
	m.G0 = f + 32
	if B == 0 {
		goto ae
	}
au:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dC
	Fn2643(m, b+1216, b+1064, 87936, 1224152)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aS
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aR
	s = b + 1048
	l = b + 1032
	bQ = m.G0
	g = bQ - 32
	m.G0 = g
	aV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if aV != 1 {
		goto aw
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l)+8))
	fV = *(*float64)(unsafe.Add(a, uint32(s)))
	fW = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(dD == 1) & base.F64_eq(fV, fW)
m:
	m.G0 = g + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_s(t)
	if t == 0 {
		goto b
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dL
	Fn394(m, b+1184, l1, b+1016, b+1000)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
J:
	z = base.I32_trunc_sat_f64_u(x)
	bK = base.B2i32(base.I32_wrap_i64(o) != 1)
	if base.I32_wrap_i64(o) != 1 {
		goto ax
	}
	if z == 5 {
		goto c
	}
ax:
	if base.I32_wrap_i64(o) != 1 {
		goto ay
	}
	if z == 26 {
		goto c
	}
ay:
	if base.I32_wrap_i64(o) != 1 {
		goto az
	}
	if z == 6 {
		goto s
	}
az:
	if base.I32_wrap_i64(o) != 1 {
		goto f
	}
	if z == 18 {
		goto K
	}
	goto f
at:
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = base.I32_wrap_i64(aO)
	if W&-129 != 67 {
		goto aA
	}
	if V&-129 == 67 {
		dq = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(j)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(j)+8))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = dt
		bM = Fn2625(m, e+16, e)
		a = m.M
		A = bM
		goto k
	}
aA:
	if W != V {
		A = 0
		goto k
	}
	fP = *(*float64)(unsafe.Add(a, uint32(q)))
	fQ = *(*float64)(unsafe.Add(a, uint32(j)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(fP) == base.I32_trunc_sat_f64_u(fQ))
	goto k
av:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = base.I32_wrap_i64(aQ)
	if Y&-129 != 67 {
		goto aB
	}
	if X&-129 == 67 {
		dx = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = dx
		dy = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = dy
		dz = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(f))) = dz
		dA = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = dA
		bO = Fn2625(m, f+16, f)
		a = m.M
		B = bO
		goto l
	}
aB:
	if Y != X {
		B = 0
		goto l
	}
	fT = *(*float64)(unsafe.Add(a, uint32(r)))
	fU = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(fT) == base.I32_trunc_sat_f64_u(fU))
	goto l
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = base.I32_wrap_i64(aV)
	if aa&-129 != 67 {
		goto aC
	}
	if Z&-129 == 67 {
		dE = *(*int64)(unsafe.Add(a, uint32(s)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = dE
		dF = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = dF
		dG = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(g))) = dG
		dH = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dH
		bR = Fn2625(m, g+16, g)
		a = m.M
		t = bR
		goto m
	}
aC:
	if aa != Z {
		t = 0
		goto m
	}
	fX = *(*float64)(unsafe.Add(a, uint32(s)))
	fY = *(*float64)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(base.I32_trunc_sat_f64_u(fX) == base.I32_trunc_sat_f64_u(fY))
	goto m
F:
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	ah = bZ + ag*164 + -164
	ai = b + 1164
	if ai == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	aj = 0
	goto o
as:
	bY = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = bY
	goto F
aq:
	u = E << 1
	goto ar
aD:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = cg + -1
	d8 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d8
	d9 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ed
	Fn2643(m, b+1888, b+632, 4488, 1221776)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ej
	Fn731(m, b+1424, l1, b+616, b+600, b+584)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto x
E:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dR
	Fn2643(m, b+1680, b+536, 72952, 1221056)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	Fn2643(m, b+1664, b+520, 93416, 1221128)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aX
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dS
	ak = base.I32_wrap_i64(aX)
	if ak != 33 {
		goto aE
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dU
	n = b + 1648
	b4 = 0
	b5 = m.G0
	d = b5 - 48
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	fZ = *(*float64)(unsafe.Add(a, uint32(b+504)))
	F = al + base.I32_trunc_sat_f64_u(fZ)
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b6 == b4 {
		goto aF
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b7 != 0 {
		goto aG
	}
aF:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aY
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a0
	dV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dV
	am = base.I32_wrap_i64(a0)
	if am == 33 {
		goto aH
	}
	if am != 6 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
G:
	m.G0 = d + 48
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dZ
	b9 = Fn2624(m, b+488, 7560, 8)
	a = m.M
	T = base.F64_convert_i32_s(b9)
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = T
	if base.F64_eq(T, float64(0)) != 0 {
		goto aK
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a2
	Fn2643(m, b+1840, b+440, 93416, 1221200)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p
	a3 = 4681500058988838912
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = p
	a4 = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = p
	a5 = 4681501708256280576
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a5
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	Fn2470(m, b+1872, b+424, b+408, b+392, b+376, b+360)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto h
an:
	if aW == 0 {
		goto i
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dP
	b1 = Fn2518(m, b+552)
	a = m.M
	if b1 == 0 {
		goto i
	}
	goto E
aE:
	if ak == 6 {
		goto aL
	}
	by = float64(0)
aM:
	T = by
	goto aJ
aG:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(al+b8)))
	if i == 0 {
		aZ = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aZ
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aZ
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		Fn2513(m, d+32, i)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
aI:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto G
aH:
	dW = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dX
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	f0 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(f0))
	goto G
aL:
	by = float64(1)
	goto aM
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if cc != 0 {
		goto aN
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto g
aN:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a6
	a7 = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a7
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a6
	Fn1562(m, b+1856, b+472, 98424, b+456, 1221272, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d7
	goto h
D:
	cp = *(*int32)(unsafe.Add(a, _consts[13]))
	at = cp + as*164 + -164
	au = b + 1164
	if au == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	av = 0
	goto p
al:
	co = *(*int32)(unsafe.Add(a, _consts[11]))
	as = co
	goto D
aj:
	v = H << 1
	goto ak
aO:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = ct + -1
	eo = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = et
	Fn2643(m, b+1888, b+776, 4488, 1222424)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ez
	Fn731(m, b+1328, l1, b+760, b+744, b+728)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 0
	goto B
ag:
	if ba == 0 {
		goto j
	}
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = en
	cr = Fn2518(m, b+696)
	a = m.M
	if cr == 0 {
		goto j
	}
	goto C
ad:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eL
	Fn1562(m, b+1344, b+664, 93336, b+648, 1222352, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cC + l1
	cD = 2
	*(*uint8)(unsafe.Add(a, uint32(aw)+912)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(aw)+904)) = 4607182418800017408
	cE = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = cE + -1
	goto b
V:
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		goto d
	}
	goto y
W:
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		goto d
	}
	goto y
z:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e0
	Fn2643(m, b+1504, b+216, 98424, 1221560)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bh
	goto Y
X:
	if R == 0 {
		goto d
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eY
	cL = Fn2518(m, b+232)
	a = m.M
	if cL == 0 {
		goto d
	}
	goto z
aa:
	if C < 6 {
		goto n
	}
	if base.B2i32(ax == 0)&base.B2i32(C == 7) != 0 {
		goto n
	}
	if C|128 == 195 {
		goto n
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bl
	bm = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bm
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	Fn1158(m, b+1856, b+184, b+168)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aP:
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fa
	Fn1199(m, b+1840, b+152, b+136)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fc
	Fn1734(m, b+1872, b+120)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto ab
n:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e8
	goto aP
ac:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fg
	Fn1562(m, b+1440, b+104, 98424, b+88, 1221704, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fi
	goto h
t:
	c6 = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = c6 + aF*164 + -164
	aH = b + 1164
	if aH == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aI = 0
	goto q
P:
	c5 = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = c5
	goto t
N:
	w = J << 1
	goto O
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = db + -1
	fw = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fw
	fx = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fB
	Fn2643(m, b+1888, b+952, 4488, 1224080)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fH
	Fn731(m, b+1232, l1, b+936, b+920, b+904)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
v:
	br = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = br
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bs
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = br
	Fn600(m, b+1296, b+856, b+840)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto u
U:
	if bq == 0 {
		goto w
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ft
	c8 = Fn2518(m, b+872)
	a = m.M
	if c8 == 0 {
		goto w
	}
	goto v
R:
	aJ = int32(fM)
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = b + 1164
	aM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aM == 0 {
		goto H
	}
	if aL == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	if dh == aL {
		goto aR
	}
	L = 0
aS:
	if L != 0 {
		goto aT
	}
	Fn21(m, K, aK)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	U = L
	y = aK
	goto I
H:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	L = aM
	goto aS
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aL, a, aM, aN, aO, aP, aQ, aR, I, aS, aT, aU, aV, J, K, aW int32
	var aX, aY, aZ, a0, a1, L, N, O, r, e, a2, a3, a4, a5, D, P int32
	var h, Q, E, a6, a7, a8, R, a9, ba, bb, bc, bd, be, S, i, T int32
	var F, bf, bg, bh, U, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var V, s, bt, bu, bv, t, bw, W, u, bx, by, bz, bA, X, v, bB int32
	var bC, bD, w, bE, Y, x, bF, bG, bH, bI, bJ, bK, bL, bM, bN, Z int32
	var y, bO, bP, bQ, z, bR, aa, A, bS, bT, bU int32
	var c, j, bV, bW, bX, ab, ac, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, G, cc, ad, cd, ce, cf, cg, ae, af, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, ag, cq, cr, ah, cs, ct, cu, cv, cw int64
	var B, ai, aj, cx, cy, ak, cz, cA, cB, k, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, al, am, an, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var ao, ap, aq, cV, cW, cX, cY, cZ, ar, as, c0, at, c1, c2, c3, c4 int64
	var c5, l, c6, c7, c8, c9, da, db, au, av, dc, aw, dd, de, df, dg int64
	var dh, di, dj, dk, dl, ax, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, ay, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, az int64
	var aA, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, aB, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var fw, aC, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy int64
	var gz, aD, gA, aE, aF, aG, gB, n, aH, H, aI, aJ, gC, gD, aK, d float64
	var gE, C, g, gF, f, gG, gH, gI, gJ, gK, o, gL, gM, p, gN, gO float64
	var gP, gQ, gR, q, gS float64
	aL = m.G0
	a = aL - 3936
	m.G0 = a
	if 33030144 <= uint32(a+1856) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aM-(a+1856)) < 131073 {
		goto n
	}
	Fn935(m, a+1856)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	j = int64(*(*uint32)(unsafe.Add(b, uint32(l2)+8)))
	if j != 72 {
		goto N
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aO = 0
	aP = *(*int32)(unsafe.Add(b, _consts[1]))
	gz = *(*float64)(unsafe.Add(b, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP+base.I32_trunc_sat_f64_u(gz))))
	aD = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = aD
	I = aO
	aE = aD
O:
	if I != 0 {
		goto o
	}
	if base.F64_ne(aE, float64(0)) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
P:
	m.G0 = a + 3936
	return
a:
	return
N:
	bV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bW
	Fn1721(m, a+1840, a+1584)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	gA = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	I = base.B2i32(bX != 1)
	aE = gA
	goto O
o:
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ab
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ac
	bY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ab
	Fn1714(m, a+1824, a+1568, a+1552)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if j != 72 {
		goto Q
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = b1
	Fn1258(m, a+3920, a+1488)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = b3
R:
	G = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = G
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cc
	aF = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	aG = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	if G != 1 {
		goto S
	}
	if ad != 1 {
		goto c
	}
	if base.F64_eq(aF, aG) != 0 {
		goto b
	}
c:
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ae
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = af
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ae
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ck
	Fn1716(m, a+3920, a+1440, a+1424, a+1408)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = 0
	if j != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aY = *(*int32)(unsafe.Add(b, _consts[1]))
	gB = *(*float64)(unsafe.Add(b, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(b, uint32(aY+base.I32_trunc_sat_f64_u(gB))))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(aZ)
U:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = cp
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ag
	if ag == 1 {
		L = a + 1776
		goto V
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cr
	Fn1032(m, a+3920, a+1376)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	L = a + 3920
V:
	n = *(*float64)(unsafe.Add(b, uint32(L)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
X:
	aJ = base.F64_convert_i32_u(int32(uint32(O) >> 1))
	r = *(*int32)(unsafe.Add(b, _consts[1]))
	e = base.I32_wrap_i64(j)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = aJ
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ah
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if cs != ah {
		goto Y
	}
	gC = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_lt(gC, aJ) == 0 {
		goto b
	}
Z:
	B = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if B != 1 {
		goto aa
	}
	gD = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_add(gD, float64(1))
	D = a + 1840
p:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 1
	aK = *(*float64)(unsafe.Add(b, uint32(D)))
	d = base.F64_add(base.F64_add(aK, aK), float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = d
	if e != 72 {
		goto ab
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	h = base.I32_trunc_sat_f64_u(d)
ac:
	if 2147483646 < uint32(h) {
		goto r
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto r
	}
	gE = *(*float64)(unsafe.Add(b, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(gE)
	E = r + Q
	a6 = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(a6) <= uint32(h) {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(a7) <= uint32(h) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	k = *(*int64)(unsafe.Add(b, uint32(r+a8+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = k
f:
	as = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = as
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c0
	if base.I32_wrap_i64(as) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(Q)
	at = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = at
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c1
	Fn1614(m, a+1728, a+1120, h)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
ae:
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c3
af:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	g = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_u(g)
ag:
	if 2147483646 < uint32(i) {
		goto t
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto t
	}
	gF = *(*float64)(unsafe.Add(b, uint32(l2)))
	T = base.I32_trunc_sat_f64_u(gF)
	F = r + T
	bf = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(bf) <= uint32(i) {
		goto g
	}
	bg = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(bg) <= uint32(i) {
		goto g
	}
	bh = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = *(*int64)(unsafe.Add(b, uint32(r+bh+i<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = l
h:
	av = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = av
	dc = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = dc
	if base.I32_wrap_i64(av) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = base.F64_convert_i32_u(T)
	aw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aw
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dd
	Fn1614(m, a+3920, a+1072, i)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = df
ai:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = dh
	f = g
i:
	di = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dl
	Fn417(m, a+3920, a+1056, a+1040)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 0
	ax = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ax
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if dm != ax {
		goto aj
	}
	gG = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.F64_lt(gG, float64(0)) != 0 {
		goto u
	}
ak:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if fn != 1 {
		goto v
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if fo != 1 {
		goto v
	}
	gO = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	gP = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_lt(gO, gP) == 0 {
		goto b
	}
al:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fw
	Fn417(m, a+3920, a+960, a+944)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 0
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = aC
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if fx != aC {
		goto am
	}
	gQ = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.F64_lt(gQ, float64(0)) == 0 {
		goto b
	}
an:
	if base.I32_wrap_i64(B) != 1 {
		goto ao
	}
	if e == 72 {
		goto ap
	}
	if e != 0 {
		goto aq
	}
	Fn2532(m, 42, 67560)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = b5
	Fn2643(m, a+1744, a+1536, 111960, 1467584)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = b9
	Fn1724(m, a+3920, a+1520, a+1504)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cb
	goto R
b:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gy
	goto P
S:
	J = base.I32_wrap_i64(ad)
	K = base.I32_wrap_i64(G)
	if K&-129 != 67 {
		goto ar
	}
	if J&-129 == 67 {
		goto as
	}
ar:
	if K != J {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aG) {
		goto c
	}
	goto b
as:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cg
	aW = Fn2625(m, a+1472, a+1456)
	b = m.M
	if aW != 0 {
		goto b
	}
	goto c
T:
	cl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cm
	Fn1721(m, a+3920, a+1392)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = co
	goto U
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		N = 0
		goto at
	}
	aH = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aH)), n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto au
	}
	aI = H
av:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
at:
	O = N
	goto X
au:
	aI = base.F64_add(H, aH)
	goto av
aw:
	Fn2532(m, 42, 67560)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cw
	a2 = Fn2637(m, a+1360, a+1344)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto b
	}
	goto Z
aa:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ai
	aj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aj
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aj
	Fn1532(m, a+3920, a+1328, a+1312)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ak
	cz = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cz
	if ak == 1 {
		D = a + 1840
		goto p
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cB
	Fn1032(m, a+3920, a+1296)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	D = a + 3920
	goto p
e:
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = ar
	goto f
ab:
	C = base.F64_add(d, float64(1))
	if e&-129 == 67 {
		goto ax
	}
	cI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cL
	Fn1714(m, a+3920, a+1280, a+1264)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = C
	an = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = al
	cM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = an
	Fn1714(m, a+3920, a+1248, a+1232)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cQ
	f = C
	goto i
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ay
	}
	P = 0
az:
	h = P
	goto ac
ay:
	P = -1
	goto az
r:
	cC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cF
	Fn1714(m, a+3920, a+1152, a+1136)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = cH
	goto af
ad:
	if k&4398046511104 != 0 {
		R = a + 3920
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
ax:
	cR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cU
	Fn1117(m, a+3920, a+1216, a+1200)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = C
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ao
	cV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aq
	Fn1117(m, a+3920, a+1184, a+1168)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = cZ
	f = C
	goto i
s:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aA
	}
	S = 0
aB:
	i = S
	goto ag
aA:
	S = -1
	goto aB
g:
	au = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = au
	goto h
t:
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c9
	Fn1714(m, a+3920, a+1104, a+1088)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = db
	f = g
	goto i
ah:
	if l&4398046511104 != 0 {
		U = a + 3920
		*(*int64)(unsafe.Add(b, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
u:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if dr != 1 {
		goto w
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if ds != 1 {
		goto w
	}
	gH = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	gI = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_lt(gH, gI) != 0 {
		goto x
	}
j:
	if base.I32_wrap_i64(B) != 1 {
		goto aC
	}
	if e == 72 {
		goto aD
	}
	if e != 0 {
		goto aE
	}
	Fn2532(m, 42, 67560)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dq
	bl = Fn2637(m, a+1024, a+1008)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 1 {
		goto ak
	}
	goto u
x:
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dA
	Fn417(m, a+3920, a+592, a+576)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = 0
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = ay
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	if dB != ay {
		goto aF
	}
	gJ = *(*float64)(unsafe.Add(b, uint32(a)+3920))
	if base.F64_lt(gJ, float64(0)) == 0 {
		goto j
	}
aG:
	if base.I32_wrap_i64(B) != 1 {
		goto aH
	}
	if e == 72 {
		goto aI
	}
	if e != 0 {
		goto aJ
	}
	Fn2532(m, 42, 67560)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dw
	bn = Fn2637(m, a+624, a+608)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto j
	}
	goto x
aF:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dF
	bq = Fn2637(m, a+560, a+544)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 1 {
		goto j
	}
	goto aG
aK:
	Fn2532(m, 42, 67560)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = *(*int64)(unsafe.Add(b, uint32(t)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(t)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = d9
	if e == 72 {
		goto aL
	}
	if e != 0 {
		goto aM
	}
	Fn2532(m, 42, 67560)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if j == 0 {
		goto aK
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d5
	Fn1157(m, a+3920, a+256, a+240, a+224)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d7
	t = a + 1696
	goto k
aJ:
	dS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dX
	Fn1157(m, a+3920, a+144, a+128, a+112)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dZ
	t = a + 1728
	goto k
aI:
	gK = *(*float64)(unsafe.Add(b, uint32(l2)))
	o = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(o, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto y
	}
	s = base.I32_trunc_sat_f64_u(o)
aN:
	if 2147483646 < uint32(s) {
		goto z
	}
	if base.F64_ne(o, base.F64_convert_i32_u(s)) != 0 {
		goto z
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dH
	Fn2609(m, base.I32_trunc_sat_f64_u(gK), s, a+160)
	b = m.M
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dJ
aO:
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dR
	t = a + 1728
	goto k
y:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aP
	}
	V = 0
aQ:
	s = V
	goto aN
aP:
	V = -1
	goto aQ
z:
	dK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dP
	Fn1157(m, a+1696, a+208, a+192, a+176)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto aO
A:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = az
	goto d
aM:
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a))) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = et
	Fn1157(m, a+3920, a+32, a+16, a)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ev
	goto A
aL:
	gL = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	u = base.I32_trunc_sat_f64_u(f)
aR:
	if 2147483646 < uint32(u) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(u)) != 0 {
		goto C
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eb
	Fn2609(m, base.I32_trunc_sat_f64_u(gL), u, a+48)
	b = m.M
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ed
aS:
	em = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = en
	goto A
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aT
	}
	W = 0
aU:
	u = W
	goto aR
aT:
	W = -1
	goto aU
C:
	ee = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ej
	Fn1157(m, a+3920, a+96, a+80, a+64)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = el
	goto aS
aV:
	Fn2532(m, 42, 67560)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e0 = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = e1
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = d
	if e == 72 {
		goto aW
	}
	if e != 0 {
		goto aX
	}
	Fn2532(m, 42, 67560)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if j == 0 {
		goto aV
	}
	eS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eX
	Fn1157(m, a+3920, a+528, a+512, a+496)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eZ
	w = a + 1696
	goto l
aE:
	eK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eP
	Fn1157(m, a+3920, a+416, a+400, a+384)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eR
	w = a + 1728
	goto l
aD:
	gM = *(*float64)(unsafe.Add(b, uint32(l2)))
	p = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto D
	}
	v = base.I32_trunc_sat_f64_u(p)
aY:
	if 2147483646 < uint32(v) {
		goto E
	}
	if base.F64_ne(p, base.F64_convert_i32_u(v)) != 0 {
		goto E
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ex
	Fn2609(m, base.I32_trunc_sat_f64_u(gM), v, a+432)
	b = m.M
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ez
aZ:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eJ
	w = a + 1728
	goto l
D:
	if base.F64_gt(p, float64(0)) != 0 {
		goto a0
	}
	X = 0
a1:
	v = X
	goto aY
a0:
	X = -1
	goto a1
E:
	eA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eF
	Fn1157(m, a+3920, a+480, a+464, a+448)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eH
	goto aZ
F:
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = d
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aB
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fm
	goto d
aX:
	fe = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fj
	Fn1157(m, a+3920, a+304, a+288, a+272)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fl
	goto F
aW:
	gN = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto G
	}
	x = base.I32_trunc_sat_f64_u(d)
a2:
	if 2147483646 < uint32(x) {
		goto H
	}
	if base.F64_ne(d, base.F64_convert_i32_u(x)) != 0 {
		goto H
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e3
	Fn2609(m, base.I32_trunc_sat_f64_u(gN), x, a+320)
	b = m.M
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e5
a3:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fd
	goto F
G:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a4
	}
	Y = 0
a5:
	x = Y
	goto a2
a4:
	Y = -1
	goto a5
H:
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fb
	Fn1157(m, a+1680, a+368, a+352, a+336)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto a3
v:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fs
	bI = Fn2637(m, a+992, a+976)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != -1 {
		goto b
	}
	goto al
am:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3912))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fB
	bL = Fn2637(m, a+928, a+912)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 1 {
		goto b
	}
	goto an
m:
	f6 = *(*int64)(unsafe.Add(b, uint32(z)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(z)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = f7
	if e == 72 {
		goto a6
	}
	if e != 0 {
		goto a7
	}
	Fn2532(m, 42, 67560)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if j == 0 {
		goto aw
	}
	fY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = f3
	Fn1157(m, a+3920, a+896, a+880, a+864)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = f5
	z = a + 1680
	goto m
aq:
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fV
	Fn1157(m, a+3920, a+784, a+768, a+752)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fX
	z = a + 1744
	goto m
ap:
	gR = *(*float64)(unsafe.Add(b, uint32(l2)))
	q = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto I
	}
	y = base.I32_trunc_sat_f64_u(q)
a8:
	if 2147483646 < uint32(y) {
		goto J
	}
	if base.F64_ne(q, base.F64_convert_i32_u(y)) != 0 {
		goto J
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fD
	Fn2609(m, base.I32_trunc_sat_f64_u(gR), y, a+800)
	b = m.M
	fE = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fF
a9:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fP
	z = a + 1744
	goto m
I:
	if base.F64_gt(q, float64(0)) != 0 {
		goto ba
	}
	Z = 0
bb:
	y = Z
	goto a8
ba:
	Z = -1
	goto bb
J:
	fG = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = fL
	Fn1157(m, a+3920, a+848, a+832, a+816)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fN
	goto a9
K:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gw
	goto d
a7:
	gm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gs
	Fn1157(m, a+3920, a+672, a+656, a+640)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gu
	goto K
a6:
	gS = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto L
	}
	A = base.I32_trunc_sat_f64_u(f)
bc:
	if 2147483646 < uint32(A) {
		goto M
	}
	if base.F64_ne(f, base.F64_convert_i32_u(A)) != 0 {
		goto M
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = f9
	Fn2609(m, base.I32_trunc_sat_f64_u(gS), A, a+688)
	b = m.M
	ga = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gb
bd:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gl
	goto K
L:
	if base.F64_gt(f, float64(0)) != 0 {
		goto be
	}
	aa = 0
bf:
	A = aa
	goto bc
be:
	aa = -1
	goto bf
M:
	gc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gh
	Fn1157(m, a+3920, a+736, a+720, a+704)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gj
	goto bd
}
func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b7, b, b8, b9, e, c, A, aj, ca, N, cb, cc, ak, f, al, O int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, am, cm, an, ao, cn, co, B int32
	var cp, ap, C, cq, cr, cs, P, ct, cu, aq, g, ar, Q, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, as, cE, at, au, cF, cG, D, cH, av, E int32
	var cI, cJ, cK, cL, cM, F, aw, cN, R, cO, cP, ax, h, ay, S, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, az, cZ, aA, aB, c0, c1, G, c2 int32
	var aC, H, c3, c4, c5, T, c6, c7, aD, i, aE, U, c8, c9, da, db int32
	var dc, dd, de, df, dg, aF, dh, aG, aH, di, dj, I, dk, aI, J, dl int32
	var dm, dn, V, do, dp, aJ, j, aK, W, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, aL, dz, aM, aN, dA, dB, K, dC, aO, L, dD, dE, dF, dG int32
	var dH, dI int32
	var d, aP, dJ, dK, dL, dM, aQ, dN, dO, dP, dQ, k, dR, X, aR, dS int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, Y, d6, d7 int64
	var aS, aT, aU, aV, aW, d8, d9, ea, eb, aX, aY, ec, ed, ee, ef, aZ int64
	var a0, eg, eh, ei, ej, a1, ek, el, em, en, l, eo, Z, a2, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, aa, eD, eE, a3 int64
	var a4, a5, a6, a7, eF, eG, eH, eI, a8, a9, eJ, eK, eL, eM, ba, bb int64
	var eN, eO, eP, eQ, bc, eR, eS, eT, eU, bd, eV, eW, eX, eY, n, eZ int64
	var ab, be, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var ac, fe, ff, bf, bg, bh, bi, bj, fg, fh, fi, fj, bk, bl, fk, fl int64
	var fm, fn, bm, bn, fo, fp, fq, fr, bo, fs, ft, fu, fv, o, fw, ad int64
	var bp, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, ae int64
	var fL, fM, bq, br, bs, bt, bu, fN, fO, fP, fQ, bv, bw, fR, fS, fT int64
	var fU, bx, by, fV, fW, fX, fY, bz, fZ, f0, f1, f2, p, f3, af, bA int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, ag, gi int64
	var gj, bB, bC, bD, gk, gl, gm, gn, bE, bF, bG, bH, gp, gq, gr, gs int64
	var bI, bJ, gt, gu, gv, gw, bK int64
	var ah, bL, bM, gx, gy, q, gz, bN, gA, bO, bP, v, bQ, gB, gC, r float64
	var gD, bR, gE, bS, bT, w, ai, bU, bV, gF, gG, s, gH, bW, gI, bX float64
	var bY, x, bZ, gJ, gK, t, gL, b0, gM, b1, b2, y, b3, gN, gO, u float64
	var gP, b4, gQ, b5, b6, z float64
	b7 = m.G0
	b = b7 - 4176
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b8-(b+2112)) < 131073 {
		goto r
	}
	Fn935(m, b+2112)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
d:
	ah = *(*float64)(unsafe.Add(a, uint32(c)+1848))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1856)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ah
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP != 1 {
		goto ac
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(bL, ah) != 0 {
		goto b
	}
s:
	bM = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bM
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(N) & 255
	gx = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gx
	if aQ != 1 {
		goto ad
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dO
ae:
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(cc)
	q = base.F64_add(gy, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = q
	if N&255 != 72 {
		goto af
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto t
	}
	f = base.I32_trunc_sat_f64_u(q)
ag:
	if 2147483646 < uint32(f) {
		goto u
	}
	if base.F64_ne(q, base.F64_convert_i32_u(f)) != 0 {
		goto u
	}
	al = base.I32_trunc_sat_f64_u(bM)
	O = e + al
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cd) <= uint32(f) {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(ce) <= uint32(f) {
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+cf+f<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ah
	}
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1856)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(c)+1848)) = k
v:
	bP = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = bP
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aS
	v = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = v
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(B)
	if aS != 1 {
		goto ai
	}
	if B == 72 {
		goto aj
	}
	if B != 0 {
		goto ak
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+1928))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1936)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ai
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bc != 1 {
		goto al
	}
	if F != 1 {
		goto c
	}
	if base.F64_ne(bU, ai) != 0 {
		goto c
	}
w:
	bV = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = bV
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = base.I64_extend_i32_u(R) & 255
	gF = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gF
	if bd != 1 {
		goto am
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eW
an:
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(cP)
	s = base.F64_add(gG, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = s
	if R&255 != 72 {
		goto ao
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(s)
ap:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	ay = base.I32_trunc_sat_f64_u(bV)
	S = e + ay
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cQ) <= uint32(h) {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cR) <= uint32(h) {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+cS+h<<3)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto aq
	}
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(cT)
	*(*int64)(unsafe.Add(a, uint32(c)+1928)) = n
z:
	bY = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = bY
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bf
	x = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = x
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = base.I64_extend_i32_u(G)
	if bf != 1 {
		goto ar
	}
	if G == 72 {
		goto as
	}
	if G != 0 {
		goto at
	}
	Fn2532(m, 42, 67560)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn2532(m, 42, 67560)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn2532(m, 42, 67560)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aj = base.I32_wrap_i64(aP)
	if aj&-129 != 67 {
		goto aw
	}
	if A&127 == 67 {
		goto ax
	}
aw:
	if aj != A {
		goto b
	}
	if base.I32_trunc_sat_f64_u(bL) == base.I32_trunc_sat_f64_u(ah) {
		goto s
	}
	goto b
ax:
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dM
	ca = Fn2625(m, b+1488, b+1472)
	a = m.M
	if ca == 0 {
		goto b
	}
	goto s
ad:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dQ
	Fn1020(m, b+1904, b+1456)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ae
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+1856)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+1848)) = bO
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto v
	}
	cl = 0
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	if am == cl {
		goto B
	}
	if uint32(l1) < uint32(am) {
		goto ay
	}
	cm = *(*int32)(unsafe.Add(a, _consts[19]))
	an = int32(uint32(l1) >> 5)
	ao = cm + an&134217472 + an&224
	d6 = *(*int64)(unsafe.Add(a, uint32(ao)))
	d7 = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if d6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(d7^-1) == 0 {
		goto B
	}
ay:
	cn = *(*int32)(unsafe.Add(a, _consts[20]))
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(l1)>>9)))) = uint8(co)
B:
	goto v
g:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bO = gA
	Y = d5
	goto A
af:
	if N&127 != 67 {
		goto az
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d0
	Fn1117(m, b+4160, b+1408, b+1392)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto g
t:
	if base.F64_gt(q, float64(0)) != 0 {
		goto aA
	}
	ak = 0
aB:
	f = ak
	goto ag
aA:
	ak = -1
	goto aB
u:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dW
	Fn1714(m, b+4160, b+1376, b+1360)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(al)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dS
	Fn1614(m, b+4160, b+1344, f)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto g
ah:
	if k&4398046511104 == 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	dR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	gz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bN = gz
	X = dR
aD:
	if base.I32_wrap_i64(X) != 0 {
		bO = bN
		Y = X
		goto A
	}
	goto e
aC:
	bN = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	X = int64(uint64(k)>>43) & 255
	goto aD
az:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d4
	Fn1714(m, b+4160, b+1440, b+1424)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto g
h:
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bQ
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(P) & 255
	gB = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gB
	if a1 != 1 {
		goto aE
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = el
aF:
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1808)) = uint8(cu)
	r = base.F64_add(gC, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1800)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = r
	if P&255 != 72 {
		goto aG
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto C
	}
	g = base.I32_trunc_sat_f64_u(r)
aH:
	if 2147483646 < uint32(g) {
		goto D
	}
	if base.F64_ne(r, base.F64_convert_i32_u(g)) != 0 {
		goto D
	}
	ar = base.I32_trunc_sat_f64_u(bQ)
	Q = e + ar
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cv) <= uint32(g) {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cw) <= uint32(g) {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+cx+g<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto aI
	}
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1840)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(c)+1832)) = l
E:
	bT = *(*float64)(unsafe.Add(a, uint32(c)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = bT
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a3
	w = *(*float64)(unsafe.Add(a, uint32(c)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = w
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1824)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(D)
	if a3 != 1 {
		goto aJ
	}
	if D == 72 {
		goto aK
	}
	if D != 0 {
		goto aL
	}
	Fn2532(m, 42, 67560)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if B == 0 {
		goto av
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aZ
	a0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a0
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a0
	Fn1157(m, b+4160, b+1328, b+1312, b+1296)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto h
ak:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aX
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aY
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aY
	Fn1157(m, b+4160, b+1216, b+1200, b+1184)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto h
aj:
	if base.F64_gt(v, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto F
	}
	C = base.I32_trunc_sat_f64_u(v)
aM:
	if 2147483646 < uint32(C) {
		goto G
	}
	if base.F64_ne(v, base.F64_convert_i32_u(C)) != 0 {
		goto G
	}
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aT
	Fn2609(m, base.I32_trunc_sat_f64_u(bP), C, b+1232)
	a = m.M
	goto h
F:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aN
	}
	ap = 0
aO:
	C = ap
	goto aM
aN:
	ap = -1
	goto aO
G:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aV
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aW
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aW
	Fn1157(m, b+4160, b+1280, b+1264, b+1248)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto h
aE:
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = en
	Fn1020(m, b+1904, b+1168)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aF
H:
	*(*uint8)(unsafe.Add(a, uint32(c)+1840)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+1832)) = bS
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto E
	}
	cD = 0
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	if as == cD {
		goto I
	}
	if uint32(l1) < uint32(as) {
		goto aP
	}
	cE = *(*int32)(unsafe.Add(a, _consts[19]))
	at = int32(uint32(l1) >> 5)
	au = cE + at&134217472 + at&224
	eD = *(*int64)(unsafe.Add(a, uint32(au)))
	eE = *(*int64)(unsafe.Add(a, uint32(au)+16))
	if eD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(eE^-1) == 0 {
		goto I
	}
aP:
	cF = *(*int32)(unsafe.Add(a, _consts[20]))
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(l1)>>9)))) = uint8(cG)
I:
	goto E
j:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bS = gE
	aa = eC
	goto H
aG:
	if P&127 != 67 {
		goto aQ
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ex
	Fn1117(m, b+4160, b+1120, b+1104)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto j
C:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aR
	}
	aq = 0
aS:
	g = aq
	goto aH
aR:
	aq = -1
	goto aS
D:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = et
	Fn1714(m, b+4160, b+1088, b+1072)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto j
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ar)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a2
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ep
	Fn1614(m, b+4160, b+1056, g)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto j
aI:
	if l&4398046511104 == 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	gD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bR = gD
	Z = eo
aU:
	if base.I32_wrap_i64(Z) != 0 {
		bS = bR
		aa = Z
		goto H
	}
	goto i
aT:
	bR = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	Z = int64(uint64(l)>>43) & 255
	goto aU
aQ:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eB
	Fn1714(m, b+4160, b+1152, b+1136)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto j
aJ:
	if D == 0 {
		goto au
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ba
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bb
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bb
	Fn1157(m, b+4160, b+1040, b+1024, b+1008)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
aL:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a8
	a9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a9
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	Fn1157(m, b+4160, b+928, b+912, b+896)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
aK:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto J
	}
	E = base.I32_trunc_sat_f64_u(w)
aV:
	if 2147483646 < uint32(E) {
		goto K
	}
	if base.F64_ne(w, base.F64_convert_i32_u(E)) != 0 {
		goto K
	}
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a4
	Fn2609(m, base.I32_trunc_sat_f64_u(bT), E, b+944)
	a = m.M
	goto d
J:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aW
	}
	av = 0
aX:
	E = av
	goto aV
aW:
	av = -1
	goto aX
K:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a6
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a7
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a7
	Fn1157(m, b+4160, b+992, b+976, b+960)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto d
c:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	m.G0 = b + 4176
	return
aY:
	Fn2532(m, 42, 67560)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn2532(m, 42, 67560)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn2532(m, 42, 67560)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aw = base.I32_wrap_i64(bc)
	if aw&-129 != 67 {
		goto a1
	}
	if F&127 == 67 {
		goto a2
	}
a1:
	if aw != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bU) == base.I32_trunc_sat_f64_u(ai) {
		goto w
	}
	goto c
a2:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eU
	cN = Fn2625(m, b+880, b+864)
	a = m.M
	if cN == 0 {
		goto c
	}
	goto w
am:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eY
	Fn1020(m, b+1904, b+848)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto an
L:
	*(*uint8)(unsafe.Add(a, uint32(c)+1936)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+1928)) = bX
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto z
	}
	cY = 0
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	if az == cY {
		goto M
	}
	if uint32(l1) < uint32(az) {
		goto a3
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[19]))
	aA = int32(uint32(l1) >> 5)
	aB = cZ + aA&134217472 + aA&224
	fe = *(*int64)(unsafe.Add(a, uint32(aB)))
	ff = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	if fe&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ff^-1) == 0 {
		goto M
	}
a3:
	c0 = *(*int32)(unsafe.Add(a, _consts[20]))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(l1)>>9)))) = uint8(c1)
M:
	goto z
k:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bX = gI
	ac = fd
	goto L
ao:
	if R&127 != 67 {
		goto a4
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e8
	Fn1117(m, b+4160, b+800, b+784)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto k
x:
	if base.F64_gt(s, float64(0)) != 0 {
		goto a5
	}
	ax = 0
a6:
	h = ax
	goto ap
a5:
	ax = -1
	goto a6
y:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e4
	Fn1714(m, b+4160, b+768, b+752)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto k
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(ay)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = be
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e0
	Fn1614(m, b+4160, b+736, h)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto k
aq:
	if n&4398046511104 == 0 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	bW = gH
	ab = eZ
a8:
	if base.I32_wrap_i64(ab) != 0 {
		bX = bW
		ac = ab
		goto L
	}
	goto f
a7:
	bW = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	ab = int64(uint64(n)>>43) & 255
	goto a8
a4:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fc
	Fn1714(m, b+4160, b+832, b+816)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto k
l:
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = bZ
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = base.I64_extend_i32_u(T) & 255
	gJ = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gJ
	if bo != 1 {
		goto a9
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ft
ba:
	gK = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(c7)
	t = base.F64_add(gK, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = t
	if T&255 != 72 {
		goto bb
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto N
	}
	i = base.I32_trunc_sat_f64_u(t)
bc:
	if 2147483646 < uint32(i) {
		goto O
	}
	if base.F64_ne(t, base.F64_convert_i32_u(i)) != 0 {
		goto O
	}
	aE = base.I32_trunc_sat_f64_u(bZ)
	U = e + aE
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(c8) <= uint32(i) {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(c9) <= uint32(i) {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+da+i<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto bd
	}
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(c)+1912)) = o
P:
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = b2
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bq
	y = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = y
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = base.I64_extend_i32_u(I)
	if bq != 1 {
		goto be
	}
	if I == 72 {
		goto bf
	}
	if I != 0 {
		goto bg
	}
	Fn2532(m, 42, 67560)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if G == 0 {
		goto a0
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bm
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	Fn1157(m, b+4160, b+720, b+704, b+688)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto l
at:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bk
	bl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bl
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bl
	Fn1157(m, b+4160, b+608, b+592, b+576)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto l
as:
	if base.F64_gt(x, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	H = base.I32_trunc_sat_f64_u(x)
bh:
	if 2147483646 < uint32(H) {
		goto R
	}
	if base.F64_ne(x, base.F64_convert_i32_u(H)) != 0 {
		goto R
	}
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bg
	Fn2609(m, base.I32_trunc_sat_f64_u(bY), H, b+624)
	a = m.M
	goto l
Q:
	if base.F64_gt(x, float64(0)) != 0 {
		goto bi
	}
	aC = 0
bj:
	H = aC
	goto bh
bi:
	aC = -1
	goto bj
R:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bi
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bj
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	Fn1157(m, b+4160, b+672, b+656, b+640)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto l
a9:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fv
	Fn1020(m, b+1904, b+560)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ba
S:
	*(*uint8)(unsafe.Add(a, uint32(c)+1920)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+1912)) = b1
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto P
	}
	dg = 0
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	if aF == dg {
		goto T
	}
	if uint32(l1) < uint32(aF) {
		goto bk
	}
	dh = *(*int32)(unsafe.Add(a, _consts[19]))
	aG = int32(uint32(l1) >> 5)
	aH = dh + aG&134217472 + aG&224
	fL = *(*int64)(unsafe.Add(a, uint32(aH)))
	fM = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	if fL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fM^-1) == 0 {
		goto T
	}
bk:
	di = *(*int32)(unsafe.Add(a, _consts[20]))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(l1)>>9)))) = uint8(dj)
T:
	goto P
n:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	b1 = gM
	ae = fK
	goto S
bb:
	if T&127 != 67 {
		goto bl
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fF
	Fn1117(m, b+4160, b+512, b+496)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto n
N:
	if base.F64_gt(t, float64(0)) != 0 {
		goto bm
	}
	aD = 0
bn:
	i = aD
	goto bc
bm:
	aD = -1
	goto bn
O:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fB
	Fn1714(m, b+4160, b+480, b+464)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto n
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(aE)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fx
	Fn1614(m, b+4160, b+448, i)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto n
bd:
	if o&4398046511104 == 0 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	gL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	b0 = gL
	ad = fw
bp:
	if base.I32_wrap_i64(ad) != 0 {
		b1 = b0
		ae = ad
		goto S
	}
	goto m
bo:
	b0 = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ad = int64(uint64(o)>>43) & 255
	goto bp
bl:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fJ
	Fn1714(m, b+4160, b+544, b+528)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto n
o:
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = b3
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = base.I64_extend_i32_u(V) & 255
	gN = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gN
	if bz != 1 {
		goto bq
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f0
br:
	gO = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1872)) = uint8(dp)
	u = base.F64_add(gO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(c)+1864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = u
	if V&255 != 72 {
		goto bs
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto U
	}
	j = base.I32_trunc_sat_f64_u(u)
bt:
	if 2147483646 < uint32(j) {
		goto V
	}
	if base.F64_ne(u, base.F64_convert_i32_u(j)) != 0 {
		goto V
	}
	aK = base.I32_trunc_sat_f64_u(b3)
	W = e + aK
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(dq) <= uint32(j) {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dr) <= uint32(j) {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+ds+j<<3)))
	if p == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(p) {
		goto bu
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(dt)
	*(*int64)(unsafe.Add(a, uint32(c)+1896)) = p
W:
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = b6
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bB
	z = *(*float64)(unsafe.Add(a, uint32(c)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = z
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = base.I64_extend_i32_u(K)
	if bB != 1 {
		goto bv
	}
	if K == 72 {
		goto bw
	}
	if K != 0 {
		goto bx
	}
	Fn2532(m, 42, 67560)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	if I == 0 {
		goto aZ
	}
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bx
	by = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = by
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	Fn1157(m, b+4160, b+432, b+416, b+400)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto o
bg:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bv
	bw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bw
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	Fn1157(m, b+4160, b+320, b+304, b+288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto o
bf:
	if base.F64_gt(y, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto X
	}
	J = base.I32_trunc_sat_f64_u(y)
by:
	if 2147483646 < uint32(J) {
		goto Y
	}
	if base.F64_ne(y, base.F64_convert_i32_u(J)) != 0 {
		goto Y
	}
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	Fn2609(m, base.I32_trunc_sat_f64_u(b2), J, b+336)
	a = m.M
	goto o
X:
	if base.F64_gt(y, float64(0)) != 0 {
		goto bz
	}
	aI = 0
bA:
	J = aI
	goto by
bz:
	aI = -1
	goto bA
Y:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bt
	bu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bu
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	Fn1157(m, b+4160, b+384, b+368, b+352)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto o
bq:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f2
	Fn1020(m, b+1904, b+272)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto br
Z:
	*(*uint8)(unsafe.Add(a, uint32(c)+1904)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+1896)) = b5
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto W
	}
	dy = 0
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	if aL == dy {
		goto aa
	}
	if uint32(l1) < uint32(aL) {
		goto bB
	}
	dz = *(*int32)(unsafe.Add(a, _consts[19]))
	aM = int32(uint32(l1) >> 5)
	aN = dz + aM&134217472 + aM&224
	gi = *(*int64)(unsafe.Add(a, uint32(aN)))
	gj = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if gi&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(gj^-1) == 0 {
		goto aa
	}
bB:
	dA = *(*int32)(unsafe.Add(a, _consts[20]))
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(l1)>>9)))) = uint8(dB)
aa:
	goto W
q:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	b5 = gQ
	ag = gh
	goto Z
bs:
	if V&127 != 67 {
		goto bC
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gc
	Fn1117(m, b+4160, b+224, b+208)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto q
U:
	if base.F64_gt(u, float64(0)) != 0 {
		goto bD
	}
	aJ = 0
bE:
	j = aJ
	goto bt
bD:
	aJ = -1
	goto bE
V:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f8
	Fn1714(m, b+4160, b+192, b+176)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto q
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(aK)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bA
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	Fn1614(m, b+4160, b+160, j)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto q
bu:
	if p&4398046511104 == 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	f3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))))
	gP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	b4 = gP
	af = f3
bG:
	if base.I32_wrap_i64(af) != 0 {
		b5 = b4
		ag = af
		goto Z
	}
	goto p
bF:
	b4 = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	af = int64(uint64(p)>>43) & 255
	goto bG
bC:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gg
	Fn1714(m, b+4160, b+256, b+240)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto q
bv:
	if K == 0 {
		goto aY
	}
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bI
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bJ
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	Fn1157(m, b+4160, b+144, b+128, b+112)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
bx:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bG
	bH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bH
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gs
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	Fn1157(m, b+4160, b+32, b+16, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto b
bw:
	if base.F64_gt(z, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	L = base.I32_trunc_sat_f64_u(z)
bH:
	if 2147483646 < uint32(L) {
		goto bI
	}
	if base.F64_eq(z, base.F64_convert_i32_u(L)) != 0 {
		goto bJ
	}
bI:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bC
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bD
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	Fn1157(m, b+4160, b+96, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
ab:
	if base.F64_gt(z, float64(0)) != 0 {
		goto bK
	}
	aO = 0
bL:
	L = aO
	goto bH
bK:
	aO = -1
	goto bL
bJ:
	bE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	Fn2609(m, base.I32_trunc_sat_f64_u(b6), L, b+48)
	a = m.M
	goto b
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dm, b, dn, do, dp, dq, dr, U, ds, ap, aq, ar, V, D, dt, du int32
	var dv, x, E, as, dw, at, dx, W, au, av, dy, dz, aw, dA, dB, dC int32
	var ax, dD, dE, dF, dG, dH, dI, ay, az, dJ, dK, aA, aB, aC, aD, dL int32
	var aE, dM, dN, aF, dO, dP, dQ, dR, dS, dT, aG, aH, dU, dV, aI, aJ int32
	var aK, X, F, dW, dX, dY, y, G, aL, dZ, aM, d0, Y, aN, aO, d1 int32
	var d2, aP, d3, d4, d5, d6, aQ, aR, aS, Z, H, d7, d8, d9, z, I int32
	var aT, ea, aU, eb, aa, aV, aW, ec, ed, aX, ee, ef, eg, eh, ei, aY int32
	var aZ, ej, ek, a0, a1, a2, a3, el, a4, em, a5, en, eo, ep, a6, a7 int32
	var a8, a9, eq, ba, er, bb, es, et, eu, bc, bd, ev, ew, be, bf, bg int32
	var ab, J, ex, ey, ez, A, K, bh, eA, bi, eB, ac, bj, bk, eC, eD int32
	var bl, eE, eF, eG, eH, bm, bn, bo, ad, L, eI, eJ, eK, B, N, bp int32
	var eL, bq, eM, ae, br, bs, eN, eO, bt, eP, eQ, eR int32
	var c, eS, eT, i, eU, eV, eW, eX, O, eY, eZ, bu, bv, bw, bx, by int64
	var bz, bA, P, bB, q, bC, bD, bE, e0, bF, bG, d, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, af, bH, fi int64
	var fj, ag, bI, fk, fl, ah, bJ, fm, fn, fo, fp, bK, bL, fq, fr, ai int64
	var bM, fs, ft, fu, fv, fw, fx, fy, fz, bN, bO, bP, fA, fB, bQ, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, bR, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var bS, bT, fS, fT, bU, fU, fV, fW, bV, bW, bX, bY, fX, fY, fZ, f0 int64
	var f1, v, bZ, b0, b1, b2, b3, b4, b5, Q, b6, r, b7, b8, b9, f2 int64
	var e, f3, f4, f5, f6, ca, cb, cc, cd, ce, cf, cg, R, ch, s, ci int64
	var cj, ck, f7, cl, cm, f, f8, f9, ga, gb, cn, co, gc, gd, aj, cp int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, cq, cr, ak, gp, gq, gr int64
	var cs, gs, gt, gu, gv, gw, gx, gy, gz, ct, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, cu, cv, al, gQ, gR, gS int64
	var cw, gT, gU, gV, gW, gX, gY, gZ, g0, cx, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, he, am, hf, cy, hg, hh, hi, hj, cz int64
	var cA, cB, cC, cD, cE, cF, S, cG, t, cH, cI, cJ, hk, g, hl, hm int64
	var hn, ho, cK, cL, cM, cN, cO, cP, cQ, T, cR, u, cS, cT, cU, hp int64
	var cV, cW, h, hq, hr int64
	var j, cX, C, k, hs, ht, hu, hv, hw, an, cY, cZ, c0, c1, c2, c3 float64
	var c4, hx, c5, c6, hy, w, l, n, ao, c7, c8, c9, da, db, dc, dd float64
	var de, df, dg, dh, di, dj, dk, dl, o, p float64
	dm = m.G0
	b = dm - 4480
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto A
	}
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dn-(b+2400)) < 131073 {
		goto A
	}
	Fn935(m, b+2400)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eT
	Fn2643(m, b+2384, b+1536, 87824, 1307672)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = j
	if 1 < uint64(i+-1) {
		goto aa
	}
	cX = float64(0)
	if base.F64_gt(j, cX)|base.F64_lt(j, cX) != 1 {
		goto o
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = j
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ff
j:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fh
	Fn2643(m, b+4464, b+1504, 4488, 1307744)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = af
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bH
	if base.I32_wrap_i64(af) != 7 {
		goto ac
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	if base.I32_trunc_sat_f64_u(hu) == 0 {
		goto B
	}
ac:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fj
	Fn2643(m, b+4464, b+1488, 87824, 1307816)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bI
	if base.I32_wrap_i64(ag) != 7 {
		goto C
	}
	hv = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(hv) != 0 {
		goto C
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fl
	Fn2643(m, b+4464, b+448, 4488, 1307888)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ah
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bJ
	if base.I32_wrap_i64(ah) != 7 {
		goto ad
	}
	hw = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(hw) == 0 {
		goto B
	}
ad:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fn
	goto j
a:
	return
p:
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = 72
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<1)+uint32(_consts[3]))))
	ad = bn * 12
	L = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	eI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	if uint32(eI) <= uint32(L) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4]))) = L + bo
	eJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(L)>>4)))) = uint8(bm)
	B = L
af:
	N = eH + B
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	cK = 4640853862889029632
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cK
	bp = b + 816
	p = *(*float64)(unsafe.Add(a, uint32(bp)))
	cM = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	cN = cM + -1
	if 3 < uint64(cN) {
		goto q
	}
	switch base.I32_wrap_i64(cN) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ag
	}
	cO = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(cO) {
		goto ah
	}
	cP = cO
ai:
	T = cP
D:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = eO + B
	*(*int32)(unsafe.Add(a, uint32(bt))) = 1
	if T == 0 {
		goto aj
	}
	cR = T
ak:
	*(*int64)(unsafe.Add(a, uint32(bt+eN)+16)) = cR
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = u
	cS = 4640853862889029632
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cS
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(B)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cU
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hp
	Fn798(m, b+4464, b+800, b+784, b+768, b+752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cW
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
	Fn1015(m, b+1888, b+736, b+720, b+704, b+688)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hr
	Fn2530(m, b+672)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = b + 4480
	return
o:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eX
	Fn739(m, b+4464, b+192)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	U = base.I32_wrap_i64(O)
	if U != 7 {
		goto al
	}
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = O
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eZ
an:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if U&-129 != 67 {
		goto E
	}
	if ax&-129 != 67 {
		goto E
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e9
	dD = Fn2625(m, b+176, b+160)
	a = m.M
	if dD != 0 {
		goto s
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
ao:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fd
	goto r
aa:
	if i == 0 {
		goto o
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eV
	dq = Fn2518(m, b+1520)
	a = m.M
	if dq != 0 {
		goto ab
	}
	goto o
s:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fb
	goto ao
al:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = C
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = O
	if O != 1 {
		goto an
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if e5 != 1 {
		goto k
	}
	hs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.F64_ne(C, hs) != 0 {
		goto k
	}
	goto s
am:
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = 72
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[3]))))
	V = aq * 12
	D = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(dt) <= uint32(D) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = D + ar
	du = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(D)>>4)))) = uint8(ap)
	x = D
aq:
	E = ds + x
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	bu = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	as = b + 144
	k = *(*float64)(unsafe.Add(a, uint32(as)))
	bw = *(*int64)(unsafe.Add(a, uint32(as)+8))
	bx = bw + -1
	if 3 < uint64(bx) {
		goto t
	}
	switch base.I32_wrap_i64(bx) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto ar
	}
	by = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(by) {
		goto as
	}
	bz = by
at:
	P = bz
F:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = dz + x
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	if P == 0 {
		goto au
	}
	bB = P
av:
	*(*int64)(unsafe.Add(a, uint32(aw+dy)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = q
	bC = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bD
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(x)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e0
	Fn798(m, b+4464, b+128, b+112, b+96, b+80)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bG
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1015(m, b+2176, b+64, b+48, b+32, b+16)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = e2
	Fn2530(m, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dv = Fn2534(m, ar, ap)
	a = m.M
	x = dv
	goto aq
t:
	P = bw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto F
ar:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto t
	}
aw:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
ax:
	P = base.I64_extend_i32_u(av) | -2212217395085312
	goto F
as:
	bz = 9221120237041090560
	goto at
G:
	dw = 0
	at = Fn2512(m, dw, 4)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, _consts[1]))
	W = at + dx
	bA = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(W))) = base.F64_lt(k, float64(0))
	if uint64(bA) < 4294967296 {
		goto ay
	}
	au = 2
az:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = au
	av = at
	goto ax
ay:
	au = 1
	goto az
au:
	bB = -2243003720663040
	goto av
E:
	if U != ax {
		goto k
	}
	ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if base.I32_trunc_sat_f64_u(C) == base.I32_trunc_sat_f64_u(ht) {
		goto s
	}
	goto k
aA:
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	be = 72
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[3]))))
	ab = bf * 12
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4])))
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[5])))
	if uint32(ex) <= uint32(J) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[4]))) = J + bg
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(J)>>4)))) = uint8(be)
	A = J
aC:
	K = ew + A
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	cz = 4640889047261118464
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cz
	bh = b + 608
	o = *(*float64)(unsafe.Add(a, uint32(bh)))
	cB = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto u
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto aD
	}
	cD = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(cD) {
		goto aE
	}
	cE = cD
aF:
	S = cE
H:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = eD + A
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if S == 0 {
		goto aG
	}
	cG = S
aH:
	*(*int64)(unsafe.Add(a, uint32(bl+eC)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = t
	cH = 4640889047261118464
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = t
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(A)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hk
	Fn798(m, b+2304, b+592, b+576, b+560, b+544)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hm
	Fn1015(m, b+1744, b+528, b+512, b+496, b+480)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ho
	Fn2530(m, b+464)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gb
	Fn2643(m, b+4464, b+1104, 4488, 1308248)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cn
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gd
	Fn2643(m, b+4464, b+1088, 4488, 1308320)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ao
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if cp != 1 {
		goto aI
	}
	if aj != 1 {
		goto l
	}
	if base.F64_eq(c7, ao) != 0 {
		goto v
	}
l:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gl
m:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = he
	Fn2643(m, b+4464, b+656, 87824, 1308680)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = am
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hf
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if am != 1 {
		goto aJ
	}
	if cy != 1 {
		goto n
	}
	if base.F64_eq(dl, dk) != 0 {
		goto j
	}
n:
	goto aA
w:
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = 72
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[3]))))
	Z = aR * 12
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	if uint32(d7) <= uint32(H) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = H + aS
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(d8+int32(uint32(H)>>4)))) = uint8(aQ)
	z = H
aL:
	I = d6 + z
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	ca = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ca
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ca
	aT = b + 1264
	n = *(*float64)(unsafe.Add(a, uint32(aT)))
	cc = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	cd = cc + -1
	if 3 < uint64(cd) {
		goto x
	}
	switch base.I32_wrap_i64(cd) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto aM
	}
	ce = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ce) {
		goto aN
	}
	cf = ce
aO:
	R = cf
I:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = ed + z
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1
	if R == 0 {
		goto aP
	}
	ch = R
aQ:
	*(*int64)(unsafe.Add(a, uint32(aX+ec)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = s
	ci = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(z)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ck
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f7
	Fn798(m, b+4464, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cm
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	Fn1015(m, b+2032, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f9
	Fn2530(m, b+1120)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dV = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = 72
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[3]))))
	X = aJ * 12
	F = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	dW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	if uint32(dW) <= uint32(F) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4]))) = F + aK
	dX = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(F)>>4)))) = uint8(aI)
	y = F
aS:
	G = dV + y
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	bZ = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	aL = b + 352
	l = *(*float64)(unsafe.Add(a, uint32(aL)))
	b1 = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto y
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto aT
	}
	b3 = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(b3) {
		goto aU
	}
	b4 = b3
aV:
	Q = b4
K:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = d2 + y
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	if Q == 0 {
		goto aW
	}
	b6 = Q
aX:
	*(*int64)(unsafe.Add(a, uint32(aP+d1)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = r
	b7 = 4640818678516940800
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = r
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(y)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b9
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f2
	Fn798(m, b+2304, b+336, b+320, b+304, b+288)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f4
	Fn1015(m, b+1600, b+272, b+256, b+240, b+224)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f6
	Fn2530(m, b+208)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	goto r
B:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fT
	Fn2643(m, b+4464, b+432, 87784, 1308752)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bU
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fU
	if bU != 1 {
		goto J
	}
	hx = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	if base.F64_ne(hx, float64(3)) != 0 {
		goto J
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fW
	Fn2643(m, b+4464, b+416, 87856, 1308824)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	Fn2643(m, b+2304, b+400, 69792, 1308896)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if bY != 1 {
		goto aY
	}
	if bX != 1 {
		w = j
		v = i
		goto b
	}
	if base.F64_eq(c5, c6) != 0 {
		goto z
	}
	w = j
	v = i
	goto b
C:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fp
	Fn2643(m, b+4464, b+1472, 87840, 1307960)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bK
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fr
	Fn2643(m, b+4464, b+1456, 87840, 1308032)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = an
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if bM != 1 {
		goto aZ
	}
	if ai != 1 {
		goto c
	}
	if base.F64_ne(cY, an) != 0 {
		goto c
	}
L:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fx
	Fn2643(m, b+2288, b+1408, 87840, 1308104)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fz
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	aA = base.I32_wrap_i64(bN)
	aB = -129
	aC = 67
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	aD = base.I32_wrap_i64(bO)
a0:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(bP+-1) {
		goto a1
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto M
	}
	goto w
aZ:
	ay = base.I32_wrap_i64(ai)
	az = base.I32_wrap_i64(bM)
	if az&-129 != 67 {
		goto a2
	}
	if ay&-129 == 67 {
		goto a3
	}
a2:
	if az != ay {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cY) == base.I32_trunc_sat_f64_u(an) {
		goto L
	}
	goto c
a3:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fv
	dJ = Fn2625(m, b+1440, b+1424)
	a = m.M
	if dJ == 0 {
		goto c
	}
	goto L
M:
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if bQ != 1 {
		goto a4
	}
	if bO != 1 {
		goto d
	}
	if base.F64_ne(c3, c0) != 0 {
		goto d
	}
N:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fH
	Fn742(m, b+4464, b, b+1344)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fJ
	goto r
a1:
	if bP == 0 {
		goto w
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fB
	dL = Fn2518(m, b+1392)
	a = m.M
	if dL == 0 {
		goto w
	}
	goto M
d:
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if bR != 1 {
		goto a5
	}
	if bN != 1 {
		goto e
	}
	if base.F64_ne(c4, cZ) != 0 {
		goto e
	}
O:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fP
	Fn742(m, b+4464, b, b+1296)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	w = j
	v = i
	goto b
a4:
	aE = base.I32_wrap_i64(bQ)
	if aE&-129 != 67 {
		goto a6
	}
	if aD&aB == aC {
		goto a7
	}
a6:
	if aE != aD {
		goto d
	}
	if base.I32_trunc_sat_f64_u(c3) == base.I32_trunc_sat_f64_u(c0) {
		goto N
	}
	goto d
a7:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fF
	dM = Fn2625(m, b+1376, b+1360)
	a = m.M
	if dM == 0 {
		goto d
	}
	goto N
e:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fR
	Fn2643(m, b+4464, b+1280, 87808, 1308176)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bS
	goto a0
a5:
	aF = base.I32_wrap_i64(bR)
	if aF&-129 != 67 {
		goto a8
	}
	if aA&aB == aC {
		goto a9
	}
a8:
	if aF != aA {
		goto e
	}
	if base.I32_trunc_sat_f64_u(c4) == base.I32_trunc_sat_f64_u(cZ) {
		goto O
	}
	goto e
a9:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fN
	dO = Fn2625(m, b+1328, b+1312)
	a = m.M
	if dO == 0 {
		goto e
	}
	goto O
z:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hy = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = hy
	v = f1
	goto b
aY:
	aG = base.I32_wrap_i64(bX)
	aH = base.I32_wrap_i64(bY)
	if aH&-129 != 67 {
		goto ba
	}
	if aG&-129 == 67 {
		goto bb
	}
ba:
	if aH != aG {
		w = j
		v = i
		goto b
	}
	if base.I32_trunc_sat_f64_u(c5) == base.I32_trunc_sat_f64_u(c6) {
		goto z
	}
	w = j
	v = i
	goto b
bb:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f0
	dU = Fn2625(m, b+384, b+368)
	a = m.M
	if dU == 0 {
		w = j
		v = i
		goto b
	}
	goto z
aR:
	dY = Fn2534(m, aK, aI)
	a = m.M
	y = dY
	goto aS
y:
	Q = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto K
aT:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto y
	}
bc:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bd:
	Q = base.I64_extend_i32_u(aO) | -2212217395085312
	goto K
aU:
	b4 = 9221120237041090560
	goto aV
P:
	dZ = 0
	aM = Fn2512(m, dZ, 4)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = aM + d0
	b5 = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(l, float64(0))
	if uint64(b5) < 4294967296 {
		goto be
	}
	aN = 2
bf:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	aO = aM
	goto bd
be:
	aN = 1
	goto bf
aW:
	b6 = -2243003720663040
	goto aX
aK:
	d9 = Fn2534(m, aS, aQ)
	a = m.M
	z = d9
	goto aL
x:
	R = cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto I
aM:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto x
	}
bg:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	aW = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bh:
	R = base.I64_extend_i32_u(aW) | -2212217395085312
	goto I
aN:
	cf = 9221120237041090560
	goto aO
Q:
	ea = 0
	aU = Fn2512(m, ea, 4)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = aU + eb
	cg = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(n, float64(0))
	if uint64(cg) < 4294967296 {
		goto bi
	}
	aV = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aV
	aW = aU
	goto bh
bi:
	aV = 1
	goto bj
aP:
	ch = -2243003720663040
	goto aQ
v:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gn
	Fn2643(m, b+2288, b+1040, 87840, 1308392)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	a0 = base.I32_wrap_i64(cq)
	a1 = -129
	a2 = 67
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	a3 = base.I32_wrap_i64(cr)
bk:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ak
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gp
	if 1 < uint64(ak+-1) {
		goto bl
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto R
	}
S:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gN
	Fn2643(m, b+4464, b+928, 87840, 1308536)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gP
	de = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	df = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	a6 = base.I32_wrap_i64(cu)
	a7 = -129
	a8 = 67
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	a9 = base.I32_wrap_i64(cv)
bm:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = al
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gQ
	if 1 < uint64(al+-1) {
		goto bn
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto T
	}
	goto p
aI:
	aY = base.I32_wrap_i64(aj)
	aZ = base.I32_wrap_i64(cp)
	if aZ&-129 != 67 {
		goto bo
	}
	if aY&-129 == 67 {
		goto bp
	}
bo:
	if aZ != aY {
		goto l
	}
	if base.I32_trunc_sat_f64_u(c7) != base.I32_trunc_sat_f64_u(ao) {
		goto l
	}
	goto v
bp:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gh
	ej = Fn2625(m, b+1072, b+1056)
	a = m.M
	if ej != 0 {
		goto v
	}
	goto l
R:
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if cs != 1 {
		goto bq
	}
	if cr != 1 {
		goto f
	}
	if base.F64_ne(dc, c9) != 0 {
		goto f
	}
U:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gz
	goto m
bl:
	if ak == 0 {
		goto S
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gr
	el = Fn2518(m, b+1024)
	a = m.M
	if el == 0 {
		goto S
	}
	goto R
f:
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if ct != 1 {
		goto br
	}
	if cq != 1 {
		goto g
	}
	if base.F64_ne(dd, c8) != 0 {
		goto g
	}
V:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gH
	goto m
bq:
	a4 = base.I32_wrap_i64(cs)
	if a4&-129 != 67 {
		goto bs
	}
	if a3&a1 == a2 {
		goto bt
	}
bs:
	if a4 != a3 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(dc) == base.I32_trunc_sat_f64_u(c9) {
		goto U
	}
	goto f
bt:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gv
	em = Fn2625(m, b+1008, b+992)
	a = m.M
	if em == 0 {
		goto f
	}
	goto U
g:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gJ
	Fn2643(m, b+4464, b+944, 87808, 1308464)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gL
	goto bk
br:
	a5 = base.I32_wrap_i64(ct)
	if a5&-129 != 67 {
		goto bu
	}
	if a0&a1 == a2 {
		goto bv
	}
bu:
	if a5 != a0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(dd) == base.I32_trunc_sat_f64_u(c8) {
		goto V
	}
	goto g
bv:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gD
	en = Fn2625(m, b+976, b+960)
	a = m.M
	if en == 0 {
		goto g
	}
	goto V
T:
	di = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if cw != 1 {
		goto bw
	}
	if cv != 1 {
		goto h
	}
	if base.F64_ne(di, df) != 0 {
		goto h
	}
W:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g0
	goto m
bn:
	if al == 0 {
		goto p
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gS
	eq = Fn2518(m, b+912)
	a = m.M
	if eq == 0 {
		goto p
	}
	goto T
h:
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if cx != 1 {
		goto bx
	}
	if cu != 1 {
		goto i
	}
	if base.F64_ne(dj, de) != 0 {
		goto i
	}
X:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g8
	goto m
bw:
	ba = base.I32_wrap_i64(cw)
	if ba&-129 != 67 {
		goto by
	}
	if a9&a7 == a8 {
		goto bz
	}
by:
	if ba != a9 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(di) == base.I32_trunc_sat_f64_u(df) {
		goto W
	}
	goto h
bz:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gW
	er = Fn2625(m, b+896, b+880)
	a = m.M
	if er == 0 {
		goto h
	}
	goto W
i:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ha
	Fn2643(m, b+4464, b+832, 87808, 1308608)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hc
	goto bm
bx:
	bb = base.I32_wrap_i64(cx)
	if bb&-129 != 67 {
		goto bA
	}
	if a6&a7 == a8 {
		goto bB
	}
bA:
	if bb != a6 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(dj) == base.I32_trunc_sat_f64_u(de) {
		goto X
	}
	goto i
bB:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g4
	es = Fn2625(m, b+864, b+848)
	a = m.M
	if es == 0 {
		goto i
	}
	goto X
aJ:
	bc = base.I32_wrap_i64(cy)
	bd = base.I32_wrap_i64(am)
	if bd&-129 != 67 {
		goto bC
	}
	if bc&-129 == 67 {
		goto bD
	}
bC:
	if bd != bc {
		goto n
	}
	if base.I32_trunc_sat_f64_u(dl) == base.I32_trunc_sat_f64_u(dk) {
		goto j
	}
	goto n
bD:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hj
	ev = Fn2625(m, b+640, b+624)
	a = m.M
	if ev != 0 {
		goto j
	}
	goto n
aB:
	ez = Fn2534(m, bg, be)
	a = m.M
	A = ez
	goto aC
u:
	S = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto H
aD:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto u
	}
bE:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bF:
	S = base.I64_extend_i32_u(bk) | -2212217395085312
	goto H
aE:
	cE = 9221120237041090560
	goto aF
Y:
	eA = 0
	bi = Fn2512(m, eA, 4)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = bi + eB
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(o, float64(0))
	if uint64(cF) < 4294967296 {
		goto bG
	}
	bj = 2
bH:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bj
	bk = bi
	goto bF
bG:
	bj = 1
	goto bH
aG:
	cG = -2243003720663040
	goto aH
ae:
	eK = Fn2534(m, bo, bm)
	a = m.M
	B = eK
	goto af
q:
	T = cM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto D
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bI
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto q
	}
bI:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	bs = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bJ:
	T = base.I64_extend_i32_u(bs) | -2212217395085312
	goto D
ah:
	cP = 9221120237041090560
	goto ai
Z:
	eL = 0
	bq = Fn2512(m, eL, 4)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = bq + eM
	cQ = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(ae))) = base.F64_lt(p, float64(0))
	if uint64(cQ) < 4294967296 {
		goto bK
	}
	br = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = br
	bs = bq
	goto bJ
bK:
	br = 1
	goto bL
aj:
	cR = -2243003720663040
	goto ak
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gk, b, gl, ch, gm, o, g, gn, gp, ci, al, a6, cj, w, am, a7 int32
	var ck, cl, cm, cn, a8, co, a9, J, cp, cq, cr, cs, an, ba, K, ct int32
	var cu, cv, bb, bc, cw, cx, cy, cz, cA, gq, gr, gs, gt, cB, ao, gu int32
	var ap, aq, cC, cD, cE, L, bd, cF, cG, be, bf, cH, cI, cJ, cK, cL int32
	var bg, gv, ar, gw, gx, gy, gz, c, as, bh, cM, x, bi, cN, cO, cP int32
	var cQ, bj, cR, bk, N, cS, cT, cU, cV, at, bl, O, cW, cX, cY, bm int32
	var bn, cZ, c0, c1, c2, c3, gA, gB, gC, gD, gE, gF, au, bo, c4, y int32
	var av, bp, c5, c6, c7, c8, bq, c9, br, P, da, db, dc, dd, aw, bs int32
	var Q, de, df, dg, bt, bu, dh, di, dj, dk, dl, bv, ax, dm, dn, gG int32
	var do, ay, bw, gH, dp, bx, dq, dr, R, ds, dt, p, du, h, z, az int32
	var gI, by, S, dv, dw, dx, dy, aA, dz, gJ, gK, dA, dB, T, bz, gL int32
	var dC, gM, dD, dE, gN, dF, aB, gO, bA, bB, aC, dG, dH, gP, aD, bC int32
	var aE, gQ, dI, U, dJ, dK, gR, dL, dM, gS, dN, bD, gT, gU, dO, bE int32
	var dP, dQ, V, dR, gV, gW, bF, bG, bH, gX, dS, gY, A, gZ, dT, g0 int32
	var g1, aF, dU, g2, g3, dV, dW, dX, dY, dZ, aG, g4, bI, bJ, g5, d0 int32
	var d1, g6, d2, d3, g7, d4, d5, g8, d6, d7, d8, bK, aH, d9, ea, g9 int32
	var eb, aI, bL, ha, ec, bM, ed, ee, W, ef, eg, q, eh, B, aJ, hb int32
	var bN, X, ei, ej, ek, el, aK, em, hc, hd, en, eo, Y, bO, he, ep int32
	var hf, eq, er, hg, es, aL, hh, bP, bQ, aM, et, eu, hi, aN, bR, aO int32
	var hj, ev, Z, ew, ex, hk, ey, ez, hl, eA, bS, hm, hn, eB, bT, eC int32
	var eD, aa, eE, ho, hp, bU, bV, bW, hq, eF, hr, C, hs, eG, ht, hu int32
	var aP, eH, hv, hw, eI, eJ, eK, eL, eM, aQ, hx, bX, bY, hy, eN, eO int32
	var hz, eP, eQ, hA, eR, eS, hB, eT, eU, d, bZ, hC, hD, hE, b0, aR int32
	var eV, eW, hF, eX, aS, b1, hG, eY, b2, eZ, e0, ab, e1, e2, r, i int32
	var D, aT, hH, b3, ac, e3, e4, e5, e6, aU, e7, hI, hJ, e8, e9, ad int32
	var b4, hK, fa, hL, fb, fc, hM, fd, aV, hN, b5, b6, aW, fe, ff, hO int32
	var aX, b7, aY, hP, fg, ae, fh, fi, hQ, fj, fk, hR, fl, b8, hS, hT int32
	var fm, b9, fn, fo, af, fp, hU, hV, ca, cb, cc, hW, fq, hX, E, hY int32
	var fr, fs, ft, hZ, h0, aZ, fu, h1, h2, fv, fw, fx, fy, fz, fA, a0 int32
	var h3, cd, ce, h4, fB, fC, h5, fD, fE, h6, fF, fG, h7, f int32
	var a1, h8, a2, fH, fI, h9, fJ, fK, k, a3, ia, s, fL, a4, F, j float64
	var fM, fN, l, fO, fP, ib, fQ, n, ic, ag, G, fR, id, ah, H, fS float64
	var fT, fU, ie, ai, I, fV, e float64
	var aj, fW, fX, ig, ih, ak, ii, ij, ik, il, im, in, a5, io, ip, iq int64
	var ir, t, is, it, iu, cf, iv, iw, cg, ix, fY, iy, iz, iA, iB, fZ int64
	var u, f0, iC, iD, f1, f2, f3, f4, iE, iF, f5, f6, iG, iH, iI, iJ int64
	var f7, v, f8, iK, iL, iM, iN, f9, ga, iO, iP, gb, iQ, iR, gc, iS int64
	var iT, iU, iV, gd, ge, iW, iX, gf, iY, iZ, i0, gg, i1, i2, i3, i4 int64
	var gh, gi, i5, i6, gj, i7, i8 int64
	gk = m.G0
	b = gk - 704
	m.G0 = b
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aj) != 7 {
		a2 = a1
		ak = aj
		goto u
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		a2 = a1
		ak = aj
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	fW = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fX
	ig = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ig
	Fn1158(m, b+656, b+592, b+576)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto e
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+664))
	a2 = h8
	ak = ih
u:
	ch = base.I32_wrap_i64(ak)
	if ch != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
v:
	im = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 0 {
		goto w
	}
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(fH)
	if a5 != 7 {
		goto T
	}
	if o == 0 {
		goto w
	}
T:
	g = base.I32_wrap_i64(a5)
	if g == 7 {
		goto U
	}
	if g != 33 {
		goto V
	}
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn1312(m, b+624, b+432, b+416)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto e
	}
	fI = float64(1)
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(h9) != 0 {
		goto W
	}
	fJ = float64(0)
X:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if gp != 0 {
		goto Y
	}
	fK = fJ
Z:
	e = fK
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 704
	return
e:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a2
	if ch&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = ij
		goto v
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = il
	Fn1013(m, b+672, b+560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto e
	}
	goto v
p:
	if o == 0 {
		f = ci
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	D = i + o
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if aT != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fH
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = hH * 20
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e3 = b3 + ac
	if al != 5 {
		goto ab
	}
	if b3 < 1 {
		goto k
	}
	e4 = base.I32_trunc_sat_f64_u(k)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto ac
	}
	e6 = e5
ad:
	aU = ac
ae:
	e7 = i + aU
	hI = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if hI != e6 {
		goto af
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if hJ&255 == 5 {
		E = aU
		goto g
	}
af:
	e8 = aU + 20
	if e8 < e3 {
		aU = e8
		goto ae
	}
k:
	f = 0
d:
	if f != 0 {
		goto ag
	}
	fV = float64(0)
ah:
	e = fV
	goto c
l:
	e1 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	e2 = (int32(uint32(e1)>>13) ^ e1) * -1028477379
	r = int32(uint32(e2)>>16) ^ e2
	goto p
ai:
	b0 = a7 + w
	if a7 < 4 {
		aS = w
		b1 = 374761393
		goto aj
	}
	aR = w
	eV = 374761393
ak:
	eW = aR + 4
	hF = *(*int32)(unsafe.Add(a, uint32(am+4+aR)))
	eX = base.I32_rotl(hF*-1028477379+eV, int32(17)) * 668265263
	if aR+8 <= b0 {
		aR = eW
		eV = eX
		goto ak
	}
	aS = eW
	b1 = eX
aj:
	if b0 == aS {
		b2 = b1
		goto al
	}
	hG = *(*int32)(unsafe.Add(a, uint32(am+aS)+4))
	eY = -1
	b2 = base.I32_rotl(hG&int32(int64(eY<<(uint((b0-aS)<<3)%32))^int64(eY))*-1028477379+b1, int32(17)) * 668265263
al:
	eZ = (int32(uint32(b2)>>15) ^ b2) * -2048144777
	e0 = (int32(uint32(eZ)>>13) ^ eZ) * -1028477379
	r = int32(uint32(e0)>>16) ^ e0
	goto p
V:
	if 11 < uint32(g+-80) {
		goto am
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if is&4294967167 != 67 {
		goto f
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iu
	Fn1636(m, b+688, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(cf) != 1 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	if cf == 1 {
		s = a3
		goto an
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	Fn1032(m, b+688, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto e
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = ia
an:
	fL = float64(0)
	if base.F64_gt(s, fL) == 0 {
		goto x
	}
	if base.F64_le(s, float64(2.147483647e+09)) == 0 {
		goto x
	}
	if base.F64_eq(s, base.F64_trunc(s)) != 0 {
		goto ao
	}
x:
	if base.F64_ne(base.F64_sub(s, base.F64_trunc(s)), float64(0)) != 0 {
		e = fL
		goto c
	}
ao:
	a4 = float64(0)
	gt = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = cB + o
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(cB+(gu-ap)+-4)))
	if aq < gt {
		j = a4
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if -1 < cC {
		bf = cC
		goto y
	}
	if 83 <= uint32(g) {
		goto ap
	}
	L = 1
q:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < bd {
		goto aq
	}
	if aq < ap {
		j = a4
		goto m
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(L)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto z
	}
	be = base.I32_trunc_sat_f64_s(F)
ar:
	if be < 0 {
		j = a4
		goto m
	}
	bf = be
y:
	j = base.F64_convert_i32_u(bf)
m:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
as:
	e = base.F64_convert_i32_u(base.F64_ge(a3, float64(0)) & base.F64_lt(a3, base.F64_convert_i32_s(cJ)))
	goto c
w:
	Fn2532(m, 42, 5480)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ci = 0
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	al = base.I32_wrap_i64(t)
	if al == 5 {
		r = ci
		goto p
	}
	a6 = base.I32_trunc_sat_f64_u(k)
	cj = 2147483647
	if uint32(a6) < uint32(cj) {
		goto at
	}
	w = cj
au:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(am+a6)))
	if al != 67 {
		goto ai
	}
	ck = 1
	cl = a7 << (uint(ck) % 32)
	if ck <= cl {
		goto av
	}
	ab = 374761393
	goto l
W:
	fJ = fI
	goto X
Y:
	fK = fI
	goto Z
at:
	w = a6
	goto au
av:
	cm = cl + w
	cn = 0
	a8 = cn
	co = cn
	a9 = 374761393
	J = w + 2
aw:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(am+J+2))))
	cq = int32(int64(cp&255<<(uint(a8)%32)) | int64(co))
	cr = a8 + 8
	if cr != 32 {
		an = cr
		ba = cq
		K = a9
		goto ax
	}
	cs = 0
	an = cs
	ba = cs
	K = base.I32_rotl(cq*-1028477379+a9, int32(17)) * 668265263
ax:
	ct = int32(uint32(cp) >> 8)
	if ct == 0 {
		bb = an
		bc = ba
		goto ay
	}
	cu = int32(int64(ct<<(uint(an)%32)) | int64(ba))
	cv = an + 8
	if cv == 32 {
		goto az
	}
	bb = cv
	bc = cu
ay:
	if cm <= J {
		goto aA
	}
	cy = bb
	cz = bc
	cA = K
aB:
	a8 = cy
	co = cz
	a9 = cA
	J = J + 2
	goto aw
aA:
	if bb == 0 {
		ab = K
		goto l
	}
	ab = base.I32_rotl(bc*-1028477379+K, int32(17)) * 668265263
	goto l
az:
	cw = base.I32_rotl(cu*-1028477379+K, int32(17)) * 668265263
	cx = 0
	if J < cm {
		cy = cx
		cz = cx
		cA = cw
		goto aB
	}
	ab = cw
	goto l
a:
	fT = float64(0)
	bZ = d + o
	hC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(hC) <= uint32(ar) {
		e = fT
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(hD) <= uint32(ar) {
		e = fT
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i0 = *(*int64)(unsafe.Add(a, uint32(d+hE+ar<<3)))
	if i0 != 0 {
		goto aC
	}
	fU = float64(0)
aD:
	e = fU
	goto c
h:
	e = float64(1)
	goto c
r:
	eh = base.I32_trunc_sat_f64_u(fN)
	if eh == 0 {
		d = c
		goto a
	}
	B = c + eh
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aJ != 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fN
	hb = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = hb * 20
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = bN + X
	if as != 5 {
		goto aF
	}
	if bN < 1 {
		d = c
		goto a
	}
	ej = base.I32_trunc_sat_f64_u(l)
	ek = 2147483647
	if uint32(ej) < uint32(ek) {
		goto aG
	}
	el = ek
aH:
	aK = X
aI:
	em = c + aK
	hc = *(*int32)(unsafe.Add(a, uint32(em+4)))
	if hc != el {
		goto aJ
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(em+18))))
	if hd&255 == 5 {
		C = aK
		goto i
	}
aJ:
	en = aK + 20
	if ei <= en {
		d = c
		goto a
	}
	aK = en
	goto aI
n:
	ef = (int32(uint32(W)>>15) ^ W) * -2048144777
	eg = (int32(uint32(ef)>>13) ^ ef) * -1028477379
	q = int32(uint32(eg)>>16) ^ eg
	goto r
aK:
	bK = bi + x
	if bi < 4 {
		aI = x
		bL = 374761393
		goto aL
	}
	aH = x
	d9 = 374761393
aM:
	ea = aH + 4
	g9 = *(*int32)(unsafe.Add(a, uint32(c+4+aH)))
	eb = base.I32_rotl(g9*-1028477379+d9, int32(17)) * 668265263
	if aH+8 <= bK {
		aH = ea
		d9 = eb
		goto aM
	}
	aI = ea
	bL = eb
aL:
	if bK == aI {
		bM = bL
		goto aN
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+aI)+4))
	ec = -1
	bM = base.I32_rotl(ha&int32(int64(ec<<(uint((bK-aI)<<3)%32))^int64(ec))*-1028477379+bL, int32(17)) * 668265263
aN:
	ed = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	ee = (int32(uint32(ed)>>13) ^ ed) * -1028477379
	q = int32(uint32(ee)>>16) ^ ee
	goto r
f:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iJ
	Fn1160(m, b+688, b+128)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(f7) != 7 {
		goto b
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	au = base.I32_wrap_i64(v)
	if au == 5 {
		p = 0
		goto B
	}
	bo = base.I32_trunc_sat_f64_u(n)
	c4 = 2147483647
	if uint32(bo) < uint32(c4) {
		goto aO
	}
	y = c4
aP:
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(av+bo)))
	if au != 67 {
		goto aQ
	}
	c5 = 1
	c6 = bp << (uint(c5) % 32)
	if c5 <= c6 {
		goto aR
	}
	R = 374761393
s:
	ds = (int32(uint32(R)>>15) ^ R) * -2048144777
	dt = (int32(uint32(ds)>>13) ^ ds) * -1028477379
	p = int32(uint32(dt)>>16) ^ dt
B:
	du = base.I32_trunc_sat_f64_u(fQ)
	if du == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	z = h + du
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if az != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fQ
	gI = *(*int32)(unsafe.Add(a, uint32(z)))
	by = gI * 20
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = by + S
	if au != 5 {
		goto aT
	}
	if by < 1 {
		goto b
	}
	dw = base.I32_trunc_sat_f64_u(n)
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto aU
	}
	dy = dx
aV:
	aA = S
aW:
	dz = h + aA
	gJ = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if gJ != dy {
		goto aX
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dz+18))))
	if gK&255 == 5 {
		A = aA
		goto j
	}
aX:
	dA = aA + 20
	if dA < dv {
		aA = dA
		goto aW
	}
b:
	e = float64(0)
	goto c
am:
	switch g + -67 {
	case 0:
		goto C
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto aY
	default:
	}
	if g == 36 {
		goto C
	}
	if g != 195 {
		goto f
	}
C:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 0
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+o)))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	bg = Fn1114(m, b+400)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if bg == -1 {
		goto aZ
	}
	if bg < cL {
		goto a0
	}
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
o:
	fP = float64(1)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gE != 0 {
		e = fP
		goto c
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		e = fP
		goto c
	}
	goto f
ap:
	if !(85 <= uint32(g)) {
		L = 2
		goto q
	}
	if !(87 <= uint32(g)) {
		L = 4
		goto q
	}
	if g == 90 {
		goto a1
	}
	cD = 8
a2:
	if g == 89 {
		goto a3
	}
	cE = cD
a4:
	L = cE
	goto q
a1:
	cD = 4
	goto a2
a3:
	cE = 2
	goto a4
z:
	if base.F64_lt(F, float64(0)) != 0 {
		goto a5
	}
	cF = 2147483647
a6:
	if base.F64_ne(F, F) != 0 {
		goto a7
	}
	cG = cF
a8:
	be = cG
	goto ar
aq:
	if bd*L+ap <= aq {
		bf = bd
		goto y
	}
	j = a4
	goto m
a5:
	cF = -2147483648
	goto a6
a7:
	cG = 0
	goto a8
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto a9
	}
	cH = 2147483647
ba:
	if base.F64_ne(j, j) != 0 {
		goto bb
	}
	cI = cH
bc:
	cJ = cI
	goto as
a9:
	cH = -2147483648
	goto ba
bb:
	cI = 0
	goto bc
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(o)
	fO = base.F64_convert_i32_s(bg)
	if g != 195 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f4
	iE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f4
	iF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	Fn1117(m, b+608, b+352, b+336)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	goto o
aZ:
	if base.I32_wrap_i64(cg) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = fM
	gA = *(*int32)(unsafe.Add(a, uint32(cK+base.I32_trunc_sat_f64_u(fM))))
	if gA != 6 {
		goto t
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	f1 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	gB = Fn2625(m, b+320, b+304)
	a = m.M
	if gB == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cL)
	goto o
aY:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iz
	ar = Fn1114(m, b+288)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto e
	}
	if ar == -1 {
		goto f
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iB
	Fn1160(m, b+688, b+272)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto e
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(fZ) != 7 {
		gy = *(*int32)(unsafe.Add(a, _consts[1]))
		d = gy
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	gz = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	as = base.I32_wrap_i64(u)
	if as == 5 {
		q = gz
		goto r
	}
	bh = base.I32_trunc_sat_f64_u(l)
	cM = 2147483647
	if uint32(bh) < uint32(cM) {
		goto be
	}
	x = cM
bf:
	bi = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if as != 67 {
		goto aK
	}
	cN = 1
	cO = bi << (uint(cN) % 32)
	if cN <= cO {
		goto bg
	}
	W = 374761393
	goto n
be:
	x = bh
	goto bf
bg:
	cP = cO + x
	cQ = 0
	bj = cQ
	cR = cQ
	bk = 374761393
	N = x + 2
bh:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+N+2))))
	cT = int32(int64(cS&255<<(uint(bj)%32)) | int64(cR))
	cU = bj + 8
	if cU != 32 {
		at = cU
		bl = cT
		O = bk
		goto bi
	}
	cV = 0
	at = cV
	bl = cV
	O = base.I32_rotl(cT*-1028477379+bk, int32(17)) * 668265263
bi:
	cW = int32(uint32(cS) >> 8)
	if cW == 0 {
		bm = at
		bn = bl
		goto bj
	}
	cX = int32(int64(cW<<(uint(at)%32)) | int64(bl))
	cY = at + 8
	if cY == 32 {
		goto bk
	}
	bm = cY
	bn = cX
bj:
	if cP <= N {
		goto bl
	}
	c1 = bm
	c2 = bn
	c3 = O
bm:
	bj = c1
	cR = c2
	bk = c3
	N = N + 2
	goto bh
bl:
	if bm == 0 {
		W = O
		goto n
	}
	W = base.I32_rotl(bn*-1028477379+O, int32(17)) * 668265263
	goto n
bk:
	cZ = base.I32_rotl(cX*-1028477379+O, int32(17)) * 668265263
	c0 = 0
	if N < cP {
		c1 = c0
		c2 = c0
		c3 = cZ
		goto bm
	}
	W = cZ
	goto n
t:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f2
	goto o
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	iG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	iH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iH
	Fn1117(m, b+608, b+384, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	goto o
aO:
	y = bo
	goto aP
aQ:
	bv = bp + y
	if bp < 4 {
		ay = y
		bw = 374761393
		goto bn
	}
	ax = y
	dm = 374761393
bo:
	dn = ax + 4
	gG = *(*int32)(unsafe.Add(a, uint32(av+4+ax)))
	do = base.I32_rotl(gG*-1028477379+dm, int32(17)) * 668265263
	if ax+8 <= bv {
		ax = dn
		dm = do
		goto bo
	}
	ay = dn
	bw = do
bn:
	if bv == ay {
		bx = bw
		goto bp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(av+ay)+4))
	dp = -1
	bx = base.I32_rotl(gH&int32(int64(dp<<(uint((bv-ay)<<3)%32))^int64(dp))*-1028477379+bw, int32(17)) * 668265263
bp:
	dq = (int32(uint32(bx)>>15) ^ bx) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	p = int32(uint32(dr)>>16) ^ dr
	goto B
aR:
	c7 = c6 + y
	c8 = 0
	bq = c8
	c9 = c8
	br = 374761393
	P = y + 2
bq:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(av+P+2))))
	db = int32(int64(da&255<<(uint(bq)%32)) | int64(c9))
	dc = bq + 8
	if dc != 32 {
		aw = dc
		bs = db
		Q = br
		goto br
	}
	dd = 0
	aw = dd
	bs = dd
	Q = base.I32_rotl(db*-1028477379+br, int32(17)) * 668265263
br:
	de = int32(uint32(da) >> 8)
	if de == 0 {
		bt = aw
		bu = bs
		goto bs
	}
	df = int32(int64(de<<(uint(aw)%32)) | int64(bs))
	dg = aw + 8
	if dg == 32 {
		goto bt
	}
	bt = dg
	bu = df
bs:
	if c7 <= P {
		goto bu
	}
	dj = bt
	dk = bu
	dl = Q
bv:
	bq = dj
	c9 = dk
	br = dl
	P = P + 2
	goto bq
bu:
	if bt == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bu*-1028477379+Q, int32(17)) * 668265263
	goto s
bt:
	dh = base.I32_rotl(df*-1028477379+Q, int32(17)) * 668265263
	di = 0
	if P < c7 {
		dj = di
		dk = di
		dl = dh
		goto bv
	}
	R = dh
	goto s
D:
	if d8 != 0 {
		goto h
	}
	goto b
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bw
	}
	d6 = 2147483647
bx:
	if base.F64_ne(G, G) != 0 {
		goto by
	}
	d7 = d6
bz:
	d8 = d7
	goto D
aS:
	if au != 5 {
		goto bA
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if dT == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[7]))
	g1 = *(*int32)(unsafe.Add(a, uint32(h+g0+az*24)+8))
	aF = g1 + h + 17
	dU = dT
bB:
	g2 = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if g2 != base.I32_trunc_sat_f64_u(n) {
		goto bC
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g3&255 == 5 {
		goto h
	}
bC:
	dV = dU + -1
	if dV == 0 {
		goto b
	}
	aF = aF + 12
	dU = dV
	goto bB
j:
	if A == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-gZ), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	d8 = base.I32_trunc_sat_f64_s(G)
	goto D
aT:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dB&8 != 0 {
		goto bD
	}
	if by < 1 {
		goto b
	}
	T = S
bE:
	bz = h + T
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gL != p {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if dC == base.I32_trunc_sat_f64_u(n) {
		A = T
		goto j
	}
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	iK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	gM = Fn2625(m, b+32, b+16)
	a = m.M
	if gM != 0 {
		A = T
		goto j
	}
bF:
	dD = T + 20
	if dD < dv {
		T = dD
		goto bE
	}
	goto b
aU:
	dy = dw
	goto aV
bD:
	if dB&32 == 0 {
		goto bG
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iN
	dE = b + 688
	gN = 0
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	ic = *(*float64)(unsafe.Add(a, uint32(b+80)))
	aB = dF + base.I32_trunc_sat_f64_u(ic)
	gO = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bA = dF + gO
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+19)))
	aC = bB & 31
	dG = *(*int32)(unsafe.Add(a, uint32(aB)))
	dH = int32(1) << (uint(bB) % 32)
	if dH < 16 {
		aD = gN
		goto F
	}
	if 15 < uint32(aC) {
		goto bH
	}
	ag = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
bI:
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aD = base.I32_trunc_sat_f64_s(ag)
F:
	bC = int32(int64(bA) + int64(int32(20)<<(uint(bB)%32)))
	if aD == 0 {
		goto bJ
	}
	base.MemoryFill(m, bC, int32(0), aD)
bJ:
	if dG < 1 {
		goto bK
	}
	aE = 0
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA+aE*20)))
	dI = gQ
bM:
	U = dI & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if dH < 32769 {
		goto bN
	}
	dJ = 2
	dK = bC + int32(uint32(U)>>(uint(dJ)%32))*20 + U<<(uint(dJ)%32)&12
	gR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gR != 0 {
		goto H
	}
	dL = aE + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bD = dL
bO:
	if bD != dG {
		aE = bD
		goto bL
	}
bK:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(dE))) = f9
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = f9
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	gU = gT & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(gU)
bG:
	dO = h + S
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	dP = int32(int64(dO) + int64(int32(20)<<(uint(bE)%32)))
	dQ = p
bP:
	V = dQ & int32(int64(int32(2)<<(uint(bE)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bE)%32) < 32769 {
		goto bQ
	}
	dR = 2
	gV = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(V)>>(uint(dR)%32))*20+V<<(uint(dR)%32)&12)))
	bF = gV
bR:
	if bF == 0 {
		goto b
	}
	bG = S + -20 + bF*20
	bH = h + bG
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gX != p {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dS == base.I32_trunc_sat_f64_u(n) {
		A = bG
		goto j
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dS)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ga
	iO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iP
	gY = Fn2625(m, b+64, b+48)
	a = m.M
	if gY != 0 {
		A = bG
		goto j
	}
bS:
	dQ = V + 1
	goto bP
G:
	gP = Fn2521(m, ag)
	a = m.M
	aD = gP
	goto F
bH:
	ag = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto bI
bT:
	dN = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(dN)
	bD = dN
	goto bO
H:
	dI = U + 1
	goto bM
bN:
	dM = bC + U>>3*20 + U<<1&14
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if gS == 0 {
		goto bT
	}
	goto H
bQ:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(dP+V>>3*20+V<<1&14))))
	bF = gW
	goto bR
bA:
	if az == 1 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[7]))
	dX = az * 24
	dY = dW + dX
	dZ = h + dY
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(aG) {
		goto bU
	}
	if aG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bI = h + g4 + 8
	bJ = 0
bV:
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if g5 == p {
		goto bW
	}
	d0 = bJ + 1
	if aG != d0 {
		bI = bI + 12
		bJ = d0
		goto bV
	}
	goto b
I:
	fR = float64(1)
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d3+dX)+8))
	d4 = h + g7 + d2*12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == base.I32_trunc_sat_f64_u(n) {
		e = fR
		goto c
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d4+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gb
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	g8 = Fn2625(m, b+112, b+96)
	a = m.M
	if g8 == 0 {
		goto b
	}
	e = fR
	goto c
bW:
	d2 = bJ + 1
	d3 = dW
	goto I
bU:
	d1 = Fn1616(m, dY, aG, p)
	a = m.M
	if d1 == 0 {
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[7]))
	d2 = d1
	d3 = g6
	goto I
bw:
	d6 = -2147483648
	goto bx
by:
	d7 = 0
	goto bz
J:
	if base.F64_lt(H, float64(0)) != 0 {
		goto bX
	}
	eT = 2147483647
bY:
	if base.F64_ne(H, H) != 0 {
		goto bZ
	}
	eU = eT
b0:
	if eU == 0 {
		d = c
		goto a
	}
	goto h
aE:
	if as != 5 {
		goto b1
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eG == 0 {
		d = c
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, _consts[7]))
	hu = *(*int32)(unsafe.Add(a, uint32(c+ht+aJ*24)+8))
	aP = hu + c + 17
	eH = eG
b2:
	hv = *(*int32)(unsafe.Add(a, uint32(aP+-5)))
	if hv != base.I32_trunc_sat_f64_u(l) {
		goto b3
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if hw&255 == 5 {
		goto h
	}
b3:
	eI = eH + -1
	if eI == 0 {
		d = c
		goto a
	}
	aP = aP + 12
	eH = eI
	goto b2
i:
	if C == 0 {
		d = c
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(C-hs), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_s(H) == 0 {
		d = c
		goto a
	}
	goto h
aF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eo&8 != 0 {
		goto b4
	}
	if bN < 1 {
		d = c
		goto a
	}
	Y = X
b5:
	bO = c + Y
	he = *(*int32)(unsafe.Add(a, uint32(bO)))
	if he != q {
		goto b6
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if ep == base.I32_trunc_sat_f64_u(l) {
		C = Y
		goto i
	}
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ep)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gc
	iS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	hf = Fn2625(m, b+176, b+160)
	a = m.M
	if hf != 0 {
		C = Y
		goto i
	}
b6:
	eq = Y + 20
	if ei <= eq {
		d = c
		goto a
	}
	Y = eq
	goto b5
aG:
	el = ej
	goto aH
b4:
	if eo&32 == 0 {
		goto b7
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iV
	er = b + 688
	hg = 0
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	id = *(*float64)(unsafe.Add(a, uint32(b+224)))
	aL = es + base.I32_trunc_sat_f64_u(id)
	hh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bP = es + hh
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aM = bQ & 31
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	eu = int32(1) << (uint(bQ) % 32)
	if eu < 16 {
		aN = hg
		goto K
	}
	if 15 < uint32(aM) {
		goto b8
	}
	ah = base.F64_convert_i32_u(int32(5) << (uint(aM) % 32))
b9:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aN = base.I32_trunc_sat_f64_s(ah)
K:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aN == 0 {
		goto ca
	}
	base.MemoryFill(m, bR, int32(0), aN)
ca:
	if et < 1 {
		goto cb
	}
	aO = 0
cc:
	hj = *(*int32)(unsafe.Add(a, uint32(bP+aO*20)))
	ev = hj
cd:
	Z = ev & int32(int64(int32(2)<<(uint(aM)%32))+int64(int32(-1)))
	if eu < 32769 {
		goto ce
	}
	ew = 2
	ex = bR + int32(uint32(Z)>>(uint(ew)%32))*20 + Z<<(uint(ew)%32)&12
	hk = *(*int32)(unsafe.Add(a, uint32(ex)))
	if hk != 0 {
		goto M
	}
	ey = aO + 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bS = ey
cf:
	if bS != et {
		aO = bS
		goto cc
	}
cb:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(er))) = gd
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = gd
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	hn = hm & 223
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(hn)
b7:
	eB = c + X
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+19)))
	eC = int32(int64(eB) + int64(int32(20)<<(uint(bT)%32)))
	eD = q
cg:
	aa = eD & int32(int64(int32(2)<<(uint(bT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bT)%32) < 32769 {
		goto ch
	}
	eE = 2
	ho = *(*int32)(unsafe.Add(a, uint32(eC+int32(uint32(aa)>>(uint(eE)%32))*20+aa<<(uint(eE)%32)&12)))
	bU = ho
ci:
	if bU == 0 {
		d = c
		goto a
	}
	bV = X + -20 + bU*20
	bW = c + bV
	hq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hq != q {
		goto cj
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eF == base.I32_trunc_sat_f64_u(l) {
		C = bV
		goto i
	}
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ge
	iW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	hr = Fn2625(m, b+208, b+192)
	a = m.M
	if hr != 0 {
		C = bV
		goto i
	}
cj:
	eD = aa + 1
	goto cg
L:
	hi = Fn2521(m, ah)
	a = m.M
	aN = hi
	goto K
b8:
	ah = base.F64_convert_i32_s(int32(10) << (uint(aM) % 32))
	goto b9
ck:
	eA = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(eA)
	bS = eA
	goto cf
M:
	ev = Z + 1
	goto cd
ce:
	ez = bR + Z>>3*20 + Z<<1&14
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if hl == 0 {
		goto ck
	}
	goto M
ch:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(eC+aa>>3*20+aa<<1&14))))
	bU = hp
	goto ci
b1:
	if aJ == 1 {
		d = c
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	eK = aJ * 24
	eL = eJ + eK
	eM = c + eL
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if 11 < uint32(aQ) {
		goto cl
	}
	if aQ == 0 {
		d = c
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	bX = c + hx + 8
	bY = 0
cm:
	hy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hy == q {
		goto cn
	}
	eN = bY + 1
	if aQ == eN {
		d = c
		goto a
	}
	bX = bX + 12
	bY = eN
	goto cm
N:
	fS = float64(1)
	hA = *(*int32)(unsafe.Add(a, uint32(c+eQ+eK)+8))
	eR = c + hA + eP*12
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == base.I32_trunc_sat_f64_u(l) {
		e = fS
		goto c
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(eR+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eS)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gf
	iY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iZ
	hB = Fn2625(m, b+256, b+240)
	a = m.M
	if hB == 0 {
		d = c
		goto a
	}
	e = fS
	goto c
cn:
	eP = bY + 1
	eQ = eJ
	goto N
cl:
	eO = Fn1616(m, eL, aQ, q)
	a = m.M
	if eO == 0 {
		d = c
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, _consts[7]))
	eP = eO
	eQ = hz
	goto N
bX:
	eT = -2147483648
	goto bY
bZ:
	eU = 0
	goto b0
aC:
	fU = float64(1)
	goto aD
aa:
	if al != 5 {
		goto co
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if ft != 0 {
		goto cp
	}
	f = 0
	goto d
g:
	if E != 0 {
		goto cq
	}
	f = 0
	goto d
ab:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if e9&8 != 0 {
		goto cr
	}
	if b3 < 1 {
		goto k
	}
	ad = ac
cs:
	b4 = i + ad
	hK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hK != r {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if fa == base.I32_trunc_sat_f64_u(k) {
		E = ad
		goto g
	}
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gg
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i2
	hL = Fn2625(m, b+464, b+448)
	a = m.M
	if hL != 0 {
		E = ad
		goto g
	}
ct:
	fb = ad + 20
	if fb < e3 {
		ad = fb
		goto cs
	}
	goto k
ac:
	e6 = e4
	goto ad
cr:
	if e9&32 == 0 {
		goto cu
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i4
	fc = b + 688
	hM = 0
	fd = *(*int32)(unsafe.Add(a, _consts[1]))
	ie = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aV = fd + base.I32_trunc_sat_f64_u(ie)
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b5 = fd + hN
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+19)))
	aW = b6 & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aV)))
	ff = int32(1) << (uint(b6) % 32)
	if ff < 16 {
		aX = hM
		goto O
	}
	if 15 < uint32(aW) {
		goto cv
	}
	ai = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
cw:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aX = base.I32_trunc_sat_f64_s(ai)
O:
	b7 = int32(int64(b5) + int64(int32(20)<<(uint(b6)%32)))
	if aX == 0 {
		goto cx
	}
	base.MemoryFill(m, b7, int32(0), aX)
cx:
	if fe < 1 {
		goto cy
	}
	aY = 0
cz:
	hP = *(*int32)(unsafe.Add(a, uint32(b5+aY*20)))
	fg = hP
cA:
	ae = fg & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cB
	}
	fh = 2
	fi = b7 + int32(uint32(ae)>>(uint(fh)%32))*20 + ae<<(uint(fh)%32)&12
	hQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if hQ != 0 {
		goto Q
	}
	fj = aY + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	b8 = fj
cC:
	if b8 != fe {
		aY = b8
		goto cz
	}
cy:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = gh
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = gh
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	hT = hS & 223
	*(*uint8)(unsafe.Add(a, uint32(aV)+4)) = uint8(hT)
cu:
	fm = i + ac
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+19)))
	fn = int32(int64(fm) + int64(int32(20)<<(uint(b9)%32)))
	fo = r
cD:
	af = fo & int32(int64(int32(2)<<(uint(b9)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b9)%32) < 32769 {
		goto cE
	}
	fp = 2
	hU = *(*int32)(unsafe.Add(a, uint32(fn+int32(uint32(af)>>(uint(fp)%32))*20+af<<(uint(fp)%32)&12)))
	ca = hU
cF:
	if ca == 0 {
		goto k
	}
	cb = ac + -20 + ca*20
	cc = i + cb
	hW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hW != r {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if fq == base.I32_trunc_sat_f64_u(k) {
		E = cb
		goto g
	}
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	hX = Fn2625(m, b+496, b+480)
	a = m.M
	if hX != 0 {
		E = cb
		goto g
	}
cG:
	fo = af + 1
	goto cD
P:
	hO = Fn2521(m, ai)
	a = m.M
	aX = hO
	goto O
cv:
	ai = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto cw
cH:
	fl = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	b8 = fl
	goto cC
Q:
	fg = ae + 1
	goto cA
cB:
	fk = b7 + ae>>3*20 + ae<<1&14
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if hR == 0 {
		goto cH
	}
	goto Q
cE:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(fn+af>>3*20+af<<1&14))))
	ca = hV
	goto cF
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(E-hY), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto cI
	}
	if base.F64_lt(I, float64(2.147483648e+09)) != 0 {
		f = base.I32_trunc_sat_f64_s(I)
		goto d
	}
cI:
	if base.F64_lt(I, float64(0)) != 0 {
		goto cJ
	}
	fr = 2147483647
cK:
	if base.F64_ne(I, I) != 0 {
		goto cL
	}
	fs = fr
cM:
	f = fs
	goto d
cJ:
	fr = -2147483648
	goto cK
cL:
	fs = 0
	goto cM
co:
	if aT != 1 {
		goto cN
	}
	f = 0
	goto d
cp:
	hZ = *(*int32)(unsafe.Add(a, _consts[7]))
	h0 = *(*int32)(unsafe.Add(a, uint32(i+hZ+aT*24)+8))
	aZ = h0 + i + 17
	fu = ft
cO:
	h1 = *(*int32)(unsafe.Add(a, uint32(aZ+-5)))
	if h1 != base.I32_trunc_sat_f64_u(k) {
		goto cP
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if h2&255 == 5 {
		goto cQ
	}
cP:
	fv = fu + -1
	if fv != 0 {
		aZ = aZ + 12
		fu = fv
		goto cO
	}
	f = 0
	goto d
cQ:
	f = 1
	goto d
cN:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[7]))
	fy = aT * 24
	fz = fx + fy
	fA = i + fz
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if 11 < uint32(a0) {
		goto cR
	}
	if a0 == 0 {
		f = fw
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	cd = i + h3 + 8
	ce = 0
cS:
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if h4 == r {
		goto cT
	}
	fB = ce + 1
	if a0 != fB {
		cd = cd + 12
		ce = fB
		goto cS
	}
	f = 0
	goto d
R:
	h6 = *(*int32)(unsafe.Add(a, uint32(i+fE+fy)+8))
	fF = i + h6 + fD*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != base.I32_trunc_sat_f64_u(k) {
		goto cU
	}
	f = 1
	goto d
cT:
	fD = ce + 1
	fE = fx
	goto R
cR:
	fC = Fn1616(m, fz, a0, r)
	a = m.M
	if fC == 0 {
		f = fw
		goto d
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[7]))
	fD = fC
	fE = h5
	goto R
cU:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gj
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	h7 = Fn2625(m, b+544, b+528)
	a = m.M
	f = base.B2i32(h7 != 0)
	goto d
ag:
	fV = float64(1)
	goto ah
}
func Fn1185(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, a1, cm, cn, gj, gk, gl, E, gm, gn, gp, gq, gr, gs, ah, gt int64
	var gu, gv, gw, co, cp, gx, gy, gz, cq, gA, cr, gB, gC, cs, gD, gE int64
	var gF, gG, gH, o, gI, gJ, gK, gL, ct, p, cu, gM, gN, gO, gP, cv int64
	var cw, gQ, gR, cx, gS, gT, gU, cy, gV, gW, gX, gY, cz, cA, gZ, g0 int64
	var cB, g1, g2, a2, g3, cC, cD, cE, g4, g5, cF, cG, g6, g7, cH, g8 int64
	var g9, cI, cJ, cK, ha, hb, cL, a3, hc, hd, cM, q, cN, he, hf, hg int64
	var hh, cO, cP, hi, hj, cQ, hk, hl int64
	var hm, b, hn, cR, ho, u, j, hp, hq, cS, hr, hs, ht, ai, a4, cT int32
	var v, aj, a5, cU, cV, cW, cX, a6, cY, F, a7, cZ, c0, c1, c2, ak int32
	var a8, G, c3, c4, c5, a9, ba, c6, c7, c8, c9, da, hu, al, hv, hw int32
	var hx, hy, c, am, bb, db, w, bc, dc, dd, de, df, bd, dg, H, be int32
	var dh, di, dj, dk, an, bf, I, dl, dm, dn, bg, bh, do, dp, dq, dr int32
	var ds, bi, ao, dt, du, hz, dv, ap, bj, hA, dw, bk, dx, dy, J, dz int32
	var dA, r, dB, k, aq, hB, bl, K, dC, dD, dE, dF, ar, dG, hC, hD int32
	var dH, dI, L, bm, hE, dJ, hF, dK, dL, hG, dM, as, hH, bn, bo, at int32
	var dN, dO, hI, au, bp, av, hJ, dP, N, dQ, dR, hK, dS, dT, hL, dU int32
	var bq, hM, hN, dV, br, dW, dX, O, dY, hO, hP, bs, bt, bu, hQ, dZ int32
	var hR, x, hS, d0, d1, bv, d2, hT, hU, hV, aw, bw, hW, hX, d3, d4 int32
	var d5, d6, d7, ax, hY, bx, by, hZ, d8, d9, h0, ay, ea, h1, eb, ec int32
	var h2, P, h3, bz, ed, h4, ee, h5, d, bA, h6, h7, h8, bB, az, ef int32
	var eg, h9, eh, aA, bC, ia, ei, bD, ej, ek, Q, el, em, s, e, l int32
	var aB, ib, bE, R, en, eo, ep, eq, aC, er, ic, id, es, et, S, bF int32
	var ie, eu, ig, ev, ew, ih, ex, aD, ii, bG, bH, aE, ey, ez, ij, aF int32
	var bI, aG, ik, eA, T, eB, eC, il, eD, eE, im, eF, bJ, in, io, eG int32
	var bK, eH, eI, U, eJ, ip, iq, bL, bM, bN, ir, eK, is, y, it, eL int32
	var iu, iv, iw, aH, bO, ix, iy, eM, eN, eO, eP, eQ, aI, iz, bP, bQ int32
	var iA, eR, eS, iB, aJ, eT, iC, eU, eV, iD, eW, eX, bR, aK, iE, bS int32
	var eY, iF, eZ, iG, bT, e0, bU, iH, iI, iJ, iK, iL, iM, e1, e2, iN int32
	var aL, iO, aM, bV, e3, z, aN, bW, e4, e5, e6, e7, bX, e8, V, bY int32
	var e9, fa, fb, fc, aO, bZ, W, fd, fe, ff, b0, b1, fg, fh, fi, fj int32
	var fk, b2, aP, fl, fm, iP, fn, aQ, b3, iQ, fo, b4, fp, fq, X, fr int32
	var fs, t, ft, f, n, aR, iR, b5, Y, fu, fv, fw, fx, aS, fy, iS int32
	var iT, fz, fA, Z, b6, iU, fB, iV, fC, fD, iW, fE, aT, iX, b7, b8 int32
	var aU, fF, fG, iY, aV, b9, aW, iZ, fH, aa, fI, fJ, i0, fK, fL, i1 int32
	var fM, ca, i2, i3, fN, cb, fO, fP, ab, fQ, i4, i5, cc, cd, ce, i6 int32
	var fR, i7, A, i8, fS, fT, i9, ja, jb, aX, cf, jc, jd, fU, fV, fW int32
	var fX, fY, aY, je, cg, ch, jf, fZ, f0, jg, aZ, f1, jh, f2, f3, ji int32
	var f4, ci, ac, jj, cj, f5, jk, f6, jl int32
	var ck, jm, a0, f7, jn, f8, jo, f9, g, ga, h, jp, ad, B, gb, gc float64
	var cl, jq, ae, C, gd, ge, jr, gf, gg, gh, gi, i, js, af, D float64
	ag = 0
	hm = m.G0
	b = hm - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a1) != 7 {
		a0 = ck
		E = a1
		goto u
	}
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		a0 = ck
		E = a1
		goto u
	}
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn1158(m, b+784, b+672, b+656)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto d
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+784))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a0 = jm
	E = gl
u:
	cR = base.I32_wrap_i64(E)
	if cR != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a0
v:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gs
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto w
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(f7)
	if ah != 7 {
		goto S
	}
	if u == 0 {
		goto w
	}
S:
	j = base.I32_wrap_i64(ah)
	if j != 33 {
		goto T
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	Fn1312(m, b+736, b+48, b+32)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if hq != 0 {
		goto x
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cS = base.I32_trunc_sat_f64_u(jn)
	if cS != 0 {
		goto x
	}
	if cS != 0 {
		goto U
	}
	f8 = float64(0)
V:
	f9 = f8
	cq = 2
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*float64)(unsafe.Add(a, uint32(l0))) = f9
e:
	m.G0 = b + 816
	return
d:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a0
	if cR&-129 == 67 {
		gm = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
		goto v
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gq
	Fn1013(m, b+784, b+640)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto d
	}
	goto v
f:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hd
	Fn1160(m, b+800, b+208)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(cM) != 7 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aM = base.I32_wrap_i64(q)
	if aM == 5 {
		t = 0
		goto y
	}
	bV = base.I32_trunc_sat_f64_u(i)
	e3 = 2147483647
	if uint32(bV) < uint32(e3) {
		goto X
	}
	z = e3
Y:
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(aN+bV)))
	if aM != 67 {
		goto Z
	}
	e4 = 1
	e5 = bW << (uint(e4) % 32)
	if e4 <= e5 {
		goto aa
	}
	X = 374761393
o:
	fr = (int32(uint32(X)>>15) ^ X) * -2048144777
	fs = (int32(uint32(fr)>>13) ^ fr) * -1028477379
	t = int32(uint32(fs)>>16) ^ fs
y:
	ft = base.I32_trunc_sat_f64_u(gi)
	if ft == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	n = f + ft
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if aR != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = gi
	iR = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = iR * 20
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fu = b5 + Y
	if aM != 5 {
		goto ac
	}
	if b5 < 1 {
		goto a
	}
	fv = base.I32_trunc_sat_f64_u(i)
	fw = 2147483647
	if uint32(fv) < uint32(fw) {
		goto ad
	}
	fx = fw
ae:
	aS = Y
af:
	fy = f + aS
	iS = *(*int32)(unsafe.Add(a, uint32(fy+4)))
	if iS != fx {
		goto ag
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fy+18))))
	if iT&255 == 5 {
		A = aS
		goto g
	}
ag:
	fz = aS + 20
	if fz < fu {
		aS = fz
		goto af
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
p:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT+u)))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	bU = Fn1114(m, b+624)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto d
	}
	if bU == -1 {
		goto ah
	}
	if bU < e0 {
		goto ai
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
l:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if iM != 0 {
		goto aj
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(jr) == 0 {
		goto f
	}
aj:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	ha = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	cL = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	gf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	e1 = Fn2638(m, b+512, b+496)
	a = m.M
	if e1 != 2 {
		aL = e1
		goto q
	}
	e2 = 0
	if base.B2i32(a3 != 2)&base.B2i32(a3 != 1) != 0 {
		aL = e2
		goto q
	}
	if a3 == 2 {
		goto ak
	}
	gg = gf
al:
	if base.F64_ne(gg, float64(0)) != 0 {
		aL = e2
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bT)+304))
	aL = base.B2i32(iN == 0)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if aL != 0 {
		goto am
	}
	gh = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(l0))) = gh
	goto e
r:
	if u == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	l = e + u
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aB != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f7
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = ib * 20
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	en = bE + R
	if ai != 5 {
		goto ap
	}
	if bE < 1 {
		goto c
	}
	eo = base.I32_trunc_sat_f64_u(g)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto aq
	}
	eq = ep
ar:
	aC = R
as:
	er = e + aC
	ic = *(*int32)(unsafe.Add(a, uint32(er+4)))
	if ic != eq {
		goto at
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(er+18))))
	if id&255 == 5 {
		y = aC
		goto h
	}
at:
	es = aC + 20
	if es < en {
		aC = es
		goto as
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
m:
	el = (int32(uint32(Q)>>15) ^ Q) * -2048144777
	em = (int32(uint32(el)>>13) ^ el) * -1028477379
	s = int32(uint32(em)>>16) ^ em
	goto r
au:
	bB = a5 + v
	if a5 < 4 {
		aA = v
		bC = 374761393
		goto av
	}
	az = v
	ef = 374761393
aw:
	eg = az + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(aj+4+az)))
	eh = base.I32_rotl(h9*-1028477379+ef, int32(17)) * 668265263
	if az+8 <= bB {
		az = eg
		ef = eh
		goto aw
	}
	aA = eg
	bC = eh
av:
	if bB == aA {
		bD = bC
		goto ax
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aj+aA)+4))
	ei = -1
	bD = base.I32_rotl(ia&int32(int64(ei<<(uint((bB-aA)<<3)%32))^int64(ei))*-1028477379+bC, int32(17)) * 668265263
ax:
	ej = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	s = int32(uint32(ek)>>16) ^ ek
	goto r
ay:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	al = Fn1114(m, b+480)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto d
	}
	if al == -1 {
		goto f
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn1160(m, b+800, b+464)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(ct) == 7 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, _consts[1]))
	d = hx
b:
	gb = float64(0)
	bA = d + u
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(h6) <= uint32(al) {
		cl = gb
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(h7) <= uint32(al) {
		cl = gb
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gU = *(*int64)(unsafe.Add(a, uint32(d+h8+al<<3)))
	if gU != 0 {
		goto aA
	}
	gc = float64(0)
aB:
	cl = gc
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto e
aC:
	if j == 195 {
		goto p
	}
	goto f
w:
	Fn2532(m, 42, 41240)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 11 < uint32(j+-80) {
		goto aD
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if gA&4294967167 == 67 {
		goto aE
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
aF:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	gD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gD
	if base.I32_wrap_i64(cs) != 1 {
		goto f
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	Fn1122(m, l0, b+80, b+64)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto d
	}
	goto e
x:
	co = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	gx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn1170(m, b+800, b+16, b, -2091850227)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f9 = jo
	cq = gz
	goto W
U:
	f8 = float64(1)
	goto V
aD:
	if 66 < j {
		goto aG
	}
	if j == 7 {
		goto aH
	}
	if j != 36 {
		goto f
	}
	goto p
aE:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gC
	Fn1636(m, b+800, b+224)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	goto aF
aH:
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ai = base.I32_wrap_i64(o)
	if ai == 5 {
		s = 0
		goto r
	}
	a4 = base.I32_trunc_sat_f64_u(g)
	cT = 2147483647
	if uint32(a4) < uint32(cT) {
		goto aI
	}
	v = cT
aJ:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+a4)))
	if ai != 67 {
		goto au
	}
	cU = 1
	cV = a5 << (uint(cU) % 32)
	if cU <= cV {
		goto aK
	}
	Q = 374761393
	goto m
aG:
	switch j + -67 {
	case 0:
		goto p
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto ay
	default:
		goto aC
	}
aI:
	v = a4
	goto aJ
aK:
	cW = cV + v
	cX = 0
	a6 = cX
	cY = cX
	F = v + 2
	a7 = 374761393
aL:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+F+2))))
	c0 = int32(int64(cZ&255<<(uint(a6)%32)) | int64(cY))
	c1 = a6 + 8
	if c1 != 32 {
		ak = c1
		a8 = c0
		G = a7
		goto aM
	}
	c2 = 0
	ak = c2
	a8 = c2
	G = base.I32_rotl(c0*-1028477379+a7, int32(17)) * 668265263
aM:
	c3 = int32(uint32(cZ) >> 8)
	if c3 == 0 {
		a9 = ak
		ba = a8
		goto aN
	}
	c4 = int32(int64(c3<<(uint(ak)%32)) | int64(a8))
	c5 = ak + 8
	if c5 == 32 {
		goto aO
	}
	a9 = c5
	ba = c4
aN:
	if cW <= F {
		goto aP
	}
	c8 = a9
	c9 = ba
	da = G
aQ:
	a6 = c8
	cY = c9
	F = F + 2
	a7 = da
	goto aL
aP:
	if a9 == 0 {
		Q = G
		goto m
	}
	Q = base.I32_rotl(ba*-1028477379+G, int32(17)) * 668265263
	goto m
aO:
	c6 = base.I32_rotl(c4*-1028477379+G, int32(17)) * 668265263
	c7 = 0
	if F < cW {
		c8 = c7
		c9 = c7
		da = c6
		goto aQ
	}
	Q = c6
	goto m
az:
	ga = *(*float64)(unsafe.Add(a, uint32(b)+800))
	hy = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	am = base.I32_wrap_i64(p)
	if am == 5 {
		r = hy
		goto A
	}
	bb = base.I32_trunc_sat_f64_u(h)
	db = 2147483647
	if uint32(bb) < uint32(db) {
		goto aR
	}
	w = db
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if am != 67 {
		goto aT
	}
	dc = 1
	dd = bc << (uint(dc) % 32)
	if dc <= dd {
		goto aU
	}
	J = 374761393
s:
	dz = (int32(uint32(J)>>15) ^ J) * -2048144777
	dA = (int32(uint32(dz)>>13) ^ dz) * -1028477379
	r = int32(uint32(dA)>>16) ^ dA
A:
	dB = base.I32_trunc_sat_f64_u(ga)
	if dB == 0 {
		d = c
		goto b
	}
	k = c + dB
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aq != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ga
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = hB * 20
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dC = bl + K
	if am != 5 {
		goto aW
	}
	if bl < 1 {
		d = c
		goto b
	}
	dD = base.I32_trunc_sat_f64_u(h)
	dE = 2147483647
	if uint32(dD) < uint32(dE) {
		goto aX
	}
	dF = dE
aY:
	ar = K
aZ:
	dG = c + ar
	hC = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	if hC != dF {
		goto a0
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dG+18))))
	if hD&255 == 5 {
		x = ar
		goto i
	}
a0:
	dH = ar + 20
	if dC <= dH {
		d = c
		goto b
	}
	ar = dH
	goto aZ
aR:
	w = bb
	goto aS
aT:
	bi = bc + w
	if bc < 4 {
		ap = w
		bj = 374761393
		goto a1
	}
	ao = w
	dt = 374761393
a2:
	du = ao + 4
	hz = *(*int32)(unsafe.Add(a, uint32(c+4+ao)))
	dv = base.I32_rotl(hz*-1028477379+dt, int32(17)) * 668265263
	if ao+8 <= bi {
		ao = du
		dt = dv
		goto a2
	}
	ap = du
	bj = dv
a1:
	if bi == ap {
		bk = bj
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+ap)+4))
	dw = -1
	bk = base.I32_rotl(hA&int32(int64(dw<<(uint((bi-ap)<<3)%32))^int64(dw))*-1028477379+bj, int32(17)) * 668265263
a3:
	dx = (int32(uint32(bk)>>15) ^ bk) * -2048144777
	dy = (int32(uint32(dx)>>13) ^ dx) * -1028477379
	r = int32(uint32(dy)>>16) ^ dy
	goto A
aU:
	de = dd + w
	df = 0
	bd = df
	dg = df
	H = w + 2
	be = 374761393
a4:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+H+2))))
	di = int32(int64(dh&255<<(uint(bd)%32)) | int64(dg))
	dj = bd + 8
	if dj != 32 {
		an = dj
		bf = di
		I = be
		goto a5
	}
	dk = 0
	an = dk
	bf = dk
	I = base.I32_rotl(di*-1028477379+be, int32(17)) * 668265263
a5:
	dl = int32(uint32(dh) >> 8)
	if dl == 0 {
		bg = an
		bh = bf
		goto a6
	}
	dm = int32(int64(dl<<(uint(an)%32)) | int64(bf))
	dn = an + 8
	if dn == 32 {
		goto a7
	}
	bg = dn
	bh = dm
a6:
	if de <= H {
		goto a8
	}
	dq = bg
	dr = bh
	ds = I
a9:
	bd = dq
	dg = dr
	H = H + 2
	be = ds
	goto a4
a8:
	if bg == 0 {
		J = I
		goto s
	}
	J = base.I32_rotl(bh*-1028477379+I, int32(17)) * 668265263
	goto s
a7:
	do = base.I32_rotl(dm*-1028477379+I, int32(17)) * 668265263
	dp = 0
	if H < de {
		dq = dp
		dr = dp
		ds = do
		goto a9
	}
	J = do
	goto s
j:
	h3 = *(*int32)(unsafe.Add(a, _consts[7]))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bz != 0 {
		goto ba
	}
	ed = k + 12
bb:
	h4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bz != 0 {
		goto bc
	}
	ee = 20
bd:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h4+(P+-1)*ee+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(h5)>>2) & 1)
	goto e
aV:
	if am != 5 {
		goto be
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d2 == 0 {
		d = c
		goto b
	}
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[7]))
	hV = *(*int32)(unsafe.Add(a, uint32(c+hU+aq*24)+8))
	aw = hV + c + 17
	bw = hT
bf:
	hW = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if hW != base.I32_trunc_sat_f64_u(h) {
		goto bg
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hX&255 == 5 {
		goto bh
	}
bg:
	d3 = bw + 1
	if d2 == d3 {
		d = c
		goto b
	}
	aw = aw + 12
	bw = d3
	goto bf
i:
	if x == 0 {
		d = c
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-hS), float64(20)), float64(1))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto B
	}
	d0 = base.I32_trunc_sat_f64_s(B)
	if d0 == 0 {
		d = c
		goto b
	}
	P = d0
	goto j
aW:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dI&8 != 0 {
		goto bi
	}
	if bl < 1 {
		d = c
		goto b
	}
	L = K
bj:
	bm = c + L
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if hE != r {
		goto bk
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if dJ == base.I32_trunc_sat_f64_u(h) {
		x = L
		goto i
	}
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dJ)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	gM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gN
	hF = Fn2625(m, b+368, b+352)
	a = m.M
	if hF != 0 {
		x = L
		goto i
	}
bk:
	dK = L + 20
	if dC <= dK {
		d = c
		goto b
	}
	L = dK
	goto bj
aX:
	dF = dD
	goto aY
bi:
	if dI&32 == 0 {
		goto bl
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gP
	dL = b + 800
	hG = 0
	dM = *(*int32)(unsafe.Add(a, _consts[1]))
	jp = *(*float64)(unsafe.Add(a, uint32(b+416)))
	as = dM + base.I32_trunc_sat_f64_u(jp)
	hH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bn = dM + hH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	at = bo & 31
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = int32(1) << (uint(bo) % 32)
	if dO < 16 {
		au = hG
		goto C
	}
	if 15 < uint32(at) {
		goto bm
	}
	ad = base.F64_convert_i32_u(int32(5) << (uint(at) % 32))
bn:
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto D
	}
	au = base.I32_trunc_sat_f64_s(ad)
C:
	bp = int32(int64(bn) + int64(int32(20)<<(uint(bo)%32)))
	if au == 0 {
		goto bo
	}
	base.MemoryFill(m, bp, int32(0), au)
bo:
	if dN < 1 {
		goto bp
	}
	av = 0
bq:
	hJ = *(*int32)(unsafe.Add(a, uint32(bn+av*20)))
	dP = hJ
br:
	N = dP & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if dO < 32769 {
		goto bs
	}
	dQ = 2
	dR = bp + int32(uint32(N)>>(uint(dQ)%32))*20 + N<<(uint(dQ)%32)&12
	hK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hK != 0 {
		goto E
	}
	dS = av + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	bq = dS
bt:
	if bq != dN {
		av = bq
		goto bq
	}
bp:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(dL))) = cv
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = cv
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	hN = hM & 223
	*(*uint8)(unsafe.Add(a, uint32(as)+4)) = uint8(hN)
bl:
	dV = c + K
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+19)))
	dW = int32(int64(dV) + int64(int32(20)<<(uint(br)%32)))
	dX = r
bu:
	O = dX & int32(int64(int32(2)<<(uint(br)%32))+int64(int32(-1)))
	if int32(1)<<(uint(br)%32) < 32769 {
		goto bv
	}
	dY = 2
	hO = *(*int32)(unsafe.Add(a, uint32(dW+int32(uint32(O)>>(uint(dY)%32))*20+O<<(uint(dY)%32)&12)))
	bs = hO
bw:
	if bs == 0 {
		d = c
		goto b
	}
	bt = K + -20 + bs*20
	bu = c + bt
	hQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hQ != r {
		goto bx
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dZ == base.I32_trunc_sat_f64_u(h) {
		x = bt
		goto i
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dZ)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	hR = Fn2625(m, b+400, b+384)
	a = m.M
	if hR != 0 {
		x = bt
		goto i
	}
bx:
	dX = O + 1
	goto bu
D:
	hI = Fn2521(m, ad)
	a = m.M
	au = hI
	goto C
bm:
	ad = base.F64_convert_i32_s(int32(10) << (uint(at) % 32))
	goto bn
by:
	dU = av + 1
	*(*uint16)(unsafe.Add(a, uint32(dT))) = uint16(dU)
	bq = dU
	goto bt
E:
	dP = N + 1
	goto br
bs:
	dT = bp + N>>3*20 + N<<1&14
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hL == 0 {
		goto by
	}
	goto E
bv:
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(dW+O>>3*20+O<<1&14))))
	bs = hP
	goto bw
B:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bz
	}
	d1 = 2147483647
bA:
	if base.F64_ne(B, B) != 0 {
		goto bB
	}
	bv = d1
bC:
	if bv == 0 {
		d = c
		goto b
	}
	P = bv
	goto j
bz:
	d1 = -2147483648
	goto bA
bB:
	bv = 0
	goto bC
bh:
	P = bw + 1
	goto j
be:
	if aq == 1 {
		d = c
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[7]))
	d5 = aq * 24
	d6 = d4 + d5
	d7 = c + d6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+6)))
	if 11 < uint32(ax) {
		goto bD
	}
	if ax == 0 {
		d = c
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	bx = c + hY + 8
	by = 0
bE:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hZ == r {
		goto bF
	}
	d8 = by + 1
	if ax == d8 {
		d = c
		goto b
	}
	bx = bx + 12
	by = d8
	goto bE
F:
	h1 = *(*int32)(unsafe.Add(a, uint32(c+ea+d5)+8))
	eb = c + h1 + ay*12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec == base.I32_trunc_sat_f64_u(h) {
		P = ay
		goto j
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(eb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	gS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	h2 = Fn2625(m, b+448, b+432)
	a = m.M
	if h2 == 0 {
		d = c
		goto b
	}
	P = ay
	goto j
bF:
	ay = by + 1
	ea = d4
	goto F
bD:
	d9 = Fn1616(m, d6, ax, r)
	a = m.M
	if d9 == 0 {
		d = c
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = d9
	ea = h0
	goto F
ba:
	ed = c + h3 + bz*24 + 8
	goto bb
bc:
	ee = 12
	goto bd
aA:
	gc = float64(1)
	goto aB
n:
	iE = *(*int32)(unsafe.Add(a, _consts[7]))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if bS != 0 {
		goto bG
	}
	eY = l + 12
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if bS != 0 {
		goto bI
	}
	eZ = 20
bJ:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e+iF+(aK+-1)*eZ+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(iG)>>2) & 1)
	goto e
bK:
	aK = bO + 1
	goto n
G:
	if bR != 0 {
		aK = bR
		goto n
	}
	goto c
H:
	if base.F64_lt(C, float64(0)) != 0 {
		goto bL
	}
	eW = 2147483647
bM:
	if base.F64_ne(C, C) != 0 {
		goto bN
	}
	eX = eW
bO:
	bR = eX
	goto G
ao:
	if ai != 5 {
		goto bP
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if eL == 0 {
		goto c
	}
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[7]))
	iw = *(*int32)(unsafe.Add(a, uint32(e+iv+aB*24)+8))
	aH = iw + e + 17
	bO = iu
bQ:
	ix = *(*int32)(unsafe.Add(a, uint32(aH+-5)))
	if ix != base.I32_trunc_sat_f64_u(g) {
		goto bR
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if iy&255 == 5 {
		goto bK
	}
bR:
	eM = bO + 1
	if eL != eM {
		aH = aH + 12
		bO = eM
		goto bQ
	}
	goto c
h:
	if y == 0 {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-it), float64(20)), float64(1))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bR = base.I32_trunc_sat_f64_s(C)
	goto G
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if et&8 != 0 {
		goto bS
	}
	if bE < 1 {
		goto c
	}
	S = R
bT:
	bF = e + S
	ie = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ie != s {
		goto bU
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if eu == base.I32_trunc_sat_f64_u(g) {
		y = S
		goto h
	}
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	gV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ig = Fn2625(m, b+256, b+240)
	a = m.M
	if ig != 0 {
		y = S
		goto h
	}
bU:
	ev = S + 20
	if ev < en {
		S = ev
		goto bT
	}
	goto c
aq:
	eq = eo
	goto ar
bS:
	if et&32 == 0 {
		goto bV
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gY
	ew = b + 800
	ih = 0
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	jq = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aD = ex + base.I32_trunc_sat_f64_u(jq)
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bG = ex + ii
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aE = bH & 31
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	ez = int32(1) << (uint(bH) % 32)
	if ez < 16 {
		aF = ih
		goto I
	}
	if 15 < uint32(aE) {
		goto bW
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aE) % 32))
bX:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aF = base.I32_trunc_sat_f64_s(ae)
I:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aF == 0 {
		goto bY
	}
	base.MemoryFill(m, bI, int32(0), aF)
bY:
	if ey < 1 {
		goto bZ
	}
	aG = 0
b0:
	ik = *(*int32)(unsafe.Add(a, uint32(bG+aG*20)))
	eA = ik
b1:
	T = eA & int32(int64(int32(2)<<(uint(aE)%32))+int64(int32(-1)))
	if ez < 32769 {
		goto b2
	}
	eB = 2
	eC = bI + int32(uint32(T)>>(uint(eB)%32))*20 + T<<(uint(eB)%32)&12
	il = *(*int32)(unsafe.Add(a, uint32(eC)))
	if il != 0 {
		goto K
	}
	eD = aG + 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	bJ = eD
b3:
	if bJ != ey {
		aG = bJ
		goto b0
	}
bZ:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = cz
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = cz
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	io = in & 223
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(io)
bV:
	eG = e + R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+19)))
	eH = int32(int64(eG) + int64(int32(20)<<(uint(bK)%32)))
	eI = s
b4:
	U = eI & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto b5
	}
	eJ = 2
	ip = *(*int32)(unsafe.Add(a, uint32(eH+int32(uint32(U)>>(uint(eJ)%32))*20+U<<(uint(eJ)%32)&12)))
	bL = ip
b6:
	if bL == 0 {
		goto c
	}
	bM = R + -20 + bL*20
	bN = e + bM
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ir != s {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eK == base.I32_trunc_sat_f64_u(g) {
		y = bM
		goto h
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g0
	is = Fn2625(m, b+288, b+272)
	a = m.M
	if is != 0 {
		y = bM
		goto h
	}
b7:
	eI = U + 1
	goto b4
J:
	ij = Fn2521(m, ae)
	a = m.M
	aF = ij
	goto I
bW:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aE) % 32))
	goto bX
b8:
	eF = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(eF)
	bJ = eF
	goto b3
K:
	eA = T + 1
	goto b1
b2:
	eE = bI + T>>3*20 + T<<1&14
	im = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if im == 0 {
		goto b8
	}
	goto K
b5:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(eH+U>>3*20+U<<1&14))))
	bL = iq
	goto b6
bP:
	if aB == 1 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	eO = aB * 24
	eP = eN + eO
	eQ = e + eP
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if 11 < uint32(aI) {
		goto b9
	}
	if aI == 0 {
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bP = e + iz + 8
	bQ = 0
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iA == s {
		goto cb
	}
	eR = bQ + 1
	if aI != eR {
		bP = bP + 12
		bQ = eR
		goto ca
	}
	goto c
L:
	iC = *(*int32)(unsafe.Add(a, uint32(e+eT+eO)+8))
	eU = e + iC + aJ*12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == base.I32_trunc_sat_f64_u(g) {
		aK = aJ
		goto n
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(eU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eV)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	iD = Fn2625(m, b+336, b+320)
	a = m.M
	if iD == 0 {
		goto c
	}
	aK = aJ
	goto n
cb:
	aJ = bQ + 1
	eT = eN
	goto L
b9:
	eS = Fn1616(m, eP, aI, s)
	a = m.M
	if eS == 0 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = eS
	eT = iB
	goto L
bL:
	eW = -2147483648
	goto bM
bN:
	eX = 0
	goto bO
bG:
	eY = e + iE + bS*24 + 8
	goto bH
bI:
	eZ = 12
	goto bJ
ah:
	if base.I32_wrap_i64(a2) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = gd
	iK = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(gd))))
	if iK != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g9
	cI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	iL = Fn2625(m, b+544, b+528)
	a = m.M
	if iL == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(e0)
	goto l
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(u)
	ge = base.F64_convert_i32_s(bU)
	if j != 195 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cE
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	Fn1117(m, b+688, b+576, b+560)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto d
	}
	goto l
cc:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ge
	cF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g7
	Fn1117(m, b+688, b+608, b+592)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto d
	}
	goto l
t:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	goto l
ak:
	gg = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto al
am:
	gh = float64(0)
	goto an
k:
	jj = *(*int32)(unsafe.Add(a, _consts[7]))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if cj != 0 {
		goto cd
	}
	f5 = n + 12
ce:
	jk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if cj != 0 {
		goto cf
	}
	f6 = 20
cg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f+jk+(ac+-1)*f6+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(jl)>>2) & 1)
	goto e
X:
	z = bV
	goto Y
Z:
	b2 = bW + z
	if bW < 4 {
		aQ = z
		b3 = 374761393
		goto ch
	}
	aP = z
	fl = 374761393
ci:
	fm = aP + 4
	iP = *(*int32)(unsafe.Add(a, uint32(aN+4+aP)))
	fn = base.I32_rotl(iP*-1028477379+fl, int32(17)) * 668265263
	if aP+8 <= b2 {
		aP = fm
		fl = fn
		goto ci
	}
	aQ = fm
	b3 = fn
ch:
	if b2 == aQ {
		b4 = b3
		goto cj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aN+aQ)+4))
	fo = -1
	b4 = base.I32_rotl(iQ&int32(int64(fo<<(uint((b2-aQ)<<3)%32))^int64(fo))*-1028477379+b3, int32(17)) * 668265263
cj:
	fp = (int32(uint32(b4)>>15) ^ b4) * -2048144777
	fq = (int32(uint32(fp)>>13) ^ fp) * -1028477379
	t = int32(uint32(fq)>>16) ^ fq
	goto y
aa:
	e6 = e5 + z
	e7 = 0
	bX = e7
	e8 = e7
	V = z + 2
	bY = 374761393
ck:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+V+2))))
	fa = int32(int64(e9&255<<(uint(bX)%32)) | int64(e8))
	fb = bX + 8
	if fb != 32 {
		aO = fb
		bZ = fa
		W = bY
		goto cl
	}
	fc = 0
	aO = fc
	bZ = fc
	W = base.I32_rotl(fa*-1028477379+bY, int32(17)) * 668265263
cl:
	fd = int32(uint32(e9) >> 8)
	if fd == 0 {
		b0 = aO
		b1 = bZ
		goto cm
	}
	fe = int32(int64(fd<<(uint(aO)%32)) | int64(bZ))
	ff = aO + 8
	if ff == 32 {
		goto cn
	}
	b0 = ff
	b1 = fe
cm:
	if e6 <= V {
		goto co
	}
	fi = b0
	fj = b1
	fk = W
cp:
	bX = fi
	e8 = fj
	V = V + 2
	bY = fk
	goto ck
co:
	if b0 == 0 {
		X = W
		goto o
	}
	X = base.I32_rotl(b1*-1028477379+W, int32(17)) * 668265263
	goto o
cn:
	fg = base.I32_rotl(fe*-1028477379+W, int32(17)) * 668265263
	fh = 0
	if V < e6 {
		fi = fh
		fj = fh
		fk = fg
		goto cp
	}
	X = fg
	goto o
M:
	if base.F64_lt(D, float64(0)) != 0 {
		goto cq
	}
	f4 = 2147483647
cr:
	if base.F64_ne(D, D) != 0 {
		goto cs
	}
	ci = f4
ct:
	if ci != 0 {
		ac = ci
		goto k
	}
	goto a
ab:
	if aM != 5 {
		goto cu
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fT == 0 {
		goto a
	}
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[7]))
	jb = *(*int32)(unsafe.Add(a, uint32(f+ja+aR*24)+8))
	aX = jb + f + 17
	cf = i9
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(aX+-5)))
	if jc != base.I32_trunc_sat_f64_u(i) {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jd&255 == 5 {
		goto cx
	}
cw:
	fU = cf + 1
	if fT != fU {
		aX = aX + 12
		cf = fU
		goto cv
	}
	goto a
g:
	if A == 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-i8), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto M
	}
	fS = base.I32_trunc_sat_f64_s(D)
	if fS != 0 {
		ac = fS
		goto k
	}
	goto a
ac:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fA&8 != 0 {
		goto cy
	}
	if b5 < 1 {
		goto a
	}
	Z = Y
cz:
	b6 = f + Z
	iU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iU != t {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fB == base.I32_trunc_sat_f64_u(i) {
		A = Z
		goto g
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fB)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	he = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	iV = Fn2625(m, b+112, b+96)
	a = m.M
	if iV != 0 {
		A = Z
		goto g
	}
cA:
	fC = Z + 20
	if fC < fu {
		Z = fC
		goto cz
	}
	goto a
ad:
	fx = fv
	goto ae
cy:
	if fA&32 == 0 {
		goto cB
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	fD = b + 800
	iW = 0
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	js = *(*float64)(unsafe.Add(a, uint32(b+160)))
	aT = fE + base.I32_trunc_sat_f64_u(js)
	iX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	b7 = fE + iX
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aU = b8 & 31
	fF = *(*int32)(unsafe.Add(a, uint32(aT)))
	fG = int32(1) << (uint(b8) % 32)
	if fG < 16 {
		aV = iW
		goto N
	}
	if 15 < uint32(aU) {
		goto cC
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aU) % 32))
cD:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aV = base.I32_trunc_sat_f64_s(af)
N:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if aV == 0 {
		goto cE
	}
	base.MemoryFill(m, b9, int32(0), aV)
cE:
	if fF < 1 {
		goto cF
	}
	aW = 0
cG:
	iZ = *(*int32)(unsafe.Add(a, uint32(b7+aW*20)))
	fH = iZ
cH:
	aa = fH & int32(int64(int32(2)<<(uint(aU)%32))+int64(int32(-1)))
	if fG < 32769 {
		goto cI
	}
	fI = 2
	fJ = b9 + int32(uint32(aa)>>(uint(fI)%32))*20 + aa<<(uint(fI)%32)&12
	i0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if i0 != 0 {
		goto P
	}
	fK = aW + 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	ca = fK
cJ:
	if ca != fF {
		aW = ca
		goto cG
	}
cF:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(fD))) = cO
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = cO
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	i3 = i2 & 223
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(i3)
cB:
	fN = f + Y
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+19)))
	fO = int32(int64(fN) + int64(int32(20)<<(uint(cb)%32)))
	fP = t
cK:
	ab = fP & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto cL
	}
	fQ = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(fO+int32(uint32(ab)>>(uint(fQ)%32))*20+ab<<(uint(fQ)%32)&12)))
	cc = i4
cM:
	if cc == 0 {
		goto a
	}
	cd = Y + -20 + cc*20
	ce = f + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i6 != t {
		goto cN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fR == base.I32_trunc_sat_f64_u(i) {
		A = cd
		goto g
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	hi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	i7 = Fn2625(m, b+144, b+128)
	a = m.M
	if i7 != 0 {
		A = cd
		goto g
	}
cN:
	fP = ab + 1
	goto cK
O:
	iY = Fn2521(m, af)
	a = m.M
	aV = iY
	goto N
cC:
	af = base.F64_convert_i32_s(int32(10) << (uint(aU) % 32))
	goto cD
cO:
	fM = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(fL))) = uint16(fM)
	ca = fM
	goto cJ
P:
	fH = aa + 1
	goto cH
cI:
	fL = b9 + aa>>3*20 + aa<<1&14
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if i1 == 0 {
		goto cO
	}
	goto P
cL:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fO+ab>>3*20+ab<<1&14))))
	cc = i5
	goto cM
cx:
	ac = cf + 1
	goto k
cu:
	if aR == 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[7]))
	fW = aR * 24
	fX = fV + fW
	fY = f + fX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fY)+6)))
	if 11 < uint32(aY) {
		goto cP
	}
	if aY == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	cg = f + je + 8
	ch = 0
cQ:
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jf == t {
		goto cR
	}
	fZ = ch + 1
	if aY != fZ {
		cg = cg + 12
		ch = fZ
		goto cQ
	}
	goto a
Q:
	jh = *(*int32)(unsafe.Add(a, uint32(f+f1+fW)+8))
	f2 = f + jh + aZ*12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == base.I32_trunc_sat_f64_u(i) {
		ac = aZ
		goto k
	}
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(f2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hl
	ji = Fn2625(m, b+192, b+176)
	a = m.M
	if ji != 0 {
		ac = aZ
		goto k
	}
	goto a
cR:
	aZ = ch + 1
	f1 = fV
	goto Q
cP:
	f0 = Fn1616(m, fX, aY, t)
	a = m.M
	if f0 == 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = f0
	f1 = jg
	goto Q
cq:
	f4 = -2147483648
	goto cr
cs:
	ci = 0
	goto ct
cd:
	f5 = f + jj + cj*24 + 8
	goto ce
cf:
	f6 = 12
	goto cg
}
func Fn1355(m *base.Module) int32 {
	b := m.M
	var cx, a, g, cy, h, i, j, e, d, cz, cA, cB, c, f, k, l int32
	var n, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, o int32
	var p, q, r, s, t, do, u, v, w, x, dp, dq, y, z, A, B int64
	var dr, ds, C, D, E, F, dt, du, G, H, I, J, dv, dw, K, L int64
	var N, O, dx, dy, P, Q, R, S, dz, dA, T, U, V, W, dB, dC int64
	var X, Y, Z, aa, dD, dE, ab, ac, ad, ae, dF, dG, af, ag, ah, ai int64
	var dH, dI, aj, ak, al, am, dJ, dK, an, ao, ap, aq, dL, dM, ar, as int64
	var at, au, dN, dO, av, aw, ax, ay, dP, dQ, az, aA, aB, aC, dR, dS int64
	var aD, aE, aF, aG, dT, dU, aH, aI, aJ, aK, dV, dW, aL, aM, aN, aO int64
	var dX, dY, aP, aQ, aR, aS, dZ, d0, aT, aU, aV, aW, d1, d2, aX, aY int64
	var aZ, a0, d3, d4, a1, a2, a3, a4, d5, d6, a5, a6, a7, a8, d7, d8 int64
	var a9, ba, bb, bc, d9, ea, bd, be, bf, bg, eb, ec, bh, bi, bj, bk int64
	var ed, ee, bl, bm, bn, bo, ef, eg, bp, bq, br, bs, eh, ei, bt, bu int64
	var bv, bw, ej, ek, bx, by, bz, bA, el, em, bB, bC, bD, bE, en, eo int64
	var bF, bG, bH, bI, ep, eq, bJ, bK, bL, bM, er, es, bN, bO, bP, bQ int64
	var et, eu, bR, bS, bT, bU, ev, ew, bV, bW, bX, bY, ex, ey, bZ, b0 int64
	var b1, b2, ez, eA, b3, b4, b5, b6, eB, eC, b7, b8, b9, ca, eD, eE int64
	var cb, cc, cd, ce, eF, eG, cf, cg, ch, ci, eH, eI, cj, ck, cl, cm int64
	var eJ, eK, cn, co, cp, cq, eL, eM, cr, cs, ct, cu, eN, eO, cv, cw int64
	var eP, eQ, eR, eS int64
	cx = m.G0
	a = cx - 3696
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[25]))
	if g != 0 {
		o = g
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	cz = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[5])))
	if uint32(cz) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4]))) = d + j
	cA = *(*int32)(unsafe.Add(b, _consts[6]))
	*(*uint8)(unsafe.Add(b, uint32(cA+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = cy + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	cC = 0
	*(*int32)(unsafe.Add(b, _consts[25])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	p = 4673902983396720640
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = p
	q = 4613303445314885481
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = t
	do = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = q
	Fn1343(m, a+3632, a+2192, a+2176, a+2160, cC)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	u = 4673905182419976192
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = v
	w = 4612367379483415830
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = x
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dq
	Fn1343(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	y = 4673907381443231744
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = z
	A = 4604418534313441775
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = A
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = B
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ds
	Fn1343(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	C = 4673909580466487296
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = D
	E = 4601495173785380110
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = du
	Fn1343(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	G = 4673913978512998400
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = H
	I = 4609176140021203710
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = I
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = J
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dw
	Fn1343(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	K = 4673918376559509504
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = L
	N = 4614256656552045848
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = O
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dy
	Fn1343(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = 4673920575582765056
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = Q
	R = 4604544271217802189
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = S
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dA
	Fn1343(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = 4673924973629276160
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = U
	V = 4609047870845172685
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dC
	Fn1343(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	X = 4673929371675787264
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Y
	Z = 4678263646512480256
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aa
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dE
	Fn1343(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 4673931570699042816
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ac
	ad = 4678274641628758016
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ae
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dG
	Fn1343(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = 4673933769722298368
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ag
	ah = 4678271343093874688
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ai
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dI
	Fn1343(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aj = 4673935968745553920
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ak
	al = 4678272442605502464
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = am
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dK
	Fn1343(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = 4673940366792065024
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ao
	ap = 4678264746024108032
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aq
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dM
	Fn1343(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = 4673944764838576128
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = as
	at = 4678273542117130240
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	Fn1343(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	av = 4673949162885087232
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	ax = 4678284537233408000
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ay
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dQ
	Fn1343(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	az = 4673951361908342784
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aA
	aB = 4678258148954341376
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dS
	Fn1343(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aD = 4673953560931598336
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aE
	aF = 4678282338210152448
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dU
	Fn1343(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = 4673955759954853888
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aI
	aJ = 4678261447489224704
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aK
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dW
	Fn1343(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = 4673957958978109440
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	aN = 4678286736256663552
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aO
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dY
	Fn1343(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aP = 4673960158001364992
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aQ
	aR = 4678283437721780224
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d0
	Fn1343(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aT = 4673962357024620544
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aU
	aV = 4678262547000852480
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aW
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d2
	Fn1343(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aX = 4673964556047876096
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aY
	aZ = 4678287835768291328
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a0
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d4
	Fn1343(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a1 = 4673966755071131648
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a2
	a3 = 4678253750907830272
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d6
	Fn1343(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a5 = 4673971153117642752
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a6
	a7 = 4678251551884574720
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a8
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d8
	Fn1343(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = 4673975551164153856
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ba
	bb = 4678257049442713600
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bb
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bc
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ea
	Fn1343(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bd = 4673979949210664960
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = be
	bf = 4678252651396202496
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bg
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ec
	Fn1343(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bh = 4673982148233920512
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bi
	bj = 4678250452372946944
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bk
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ee
	Fn1343(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = 4673984347257176064
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bm
	bn = 4678254850419458048
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bo
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eg
	Fn1343(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bp = 4673986546280431616
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bq
	br = 4678255949931085824
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bs
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ei
	Fn1343(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = 4673990944326942720
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bu
	bv = 4678277940163641344
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bv
	bw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bw
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ek
	Fn1343(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bx = 4673993143350198272
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = by
	bz = 4678249352861319168
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bz
	bA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bA
	el = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = em
	Fn1343(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bB = 4673995342373453824
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bC
	bD = 4678266945047363584
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bD
	bE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bE
	en = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eo
	Fn1343(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bF = 4673999740419964928
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bG
	bH = 4678259248465969152
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bH
	bI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bI
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eq
	Fn1343(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bJ = 4674001939443220480
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bK
	bL = 4678280139186896896
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bL
	bM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bM
	er = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = es
	Fn1343(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = 4674006337489731584
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bO
	bP = 4678288935279919104
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bP
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bQ
	et = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eu
	Fn1343(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bR = 4674010735536242688
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bR
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bS
	bT = 4678281238698524672
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bT
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bU
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ew
	Fn1343(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bV = 4674012934559498240
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bW
	bX = 4678260347977596928
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bX
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bY
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ey
	Fn1343(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bZ = 4674017332606009344
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b0
	b1 = 4678268044558991360
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b2
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eA
	Fn1343(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b3 = 4674021730652520448
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b4
	b5 = 4678265845535735808
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = b5
	b6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	Fn1343(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	b7 = 4674026128699031552
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b8
	b9 = 4678270243582246912
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b9
	ca = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ca
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eE
	Fn1343(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	cb = 4674028327722287104
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cb
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cc
	cd = 4678279039675269120
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cd
	ce = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eG
	Fn1343(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cf = 4674032725768798208
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cf
	cg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cg
	ch = 4678269144070619136
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ch
	ci = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ci
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eI
	Fn1343(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cj = 4674052516978098176
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ck
	cl = 4678285636745035776
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cl
	cm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cm
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	Fn1343(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cn = 4674056915024609280
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cn
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = co
	cp = 4678275741140385792
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cp
	cq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cq
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eM
	Fn1343(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cr = 4674059114047864832
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cs
	ct = 4678276840652013568
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ct
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cu
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eO
	Fn1343(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cv = 4674061313071120384
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cw
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	eR = *(*int64)(unsafe.Add(b, _consts[27]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eR
	eS = *(*int64)(unsafe.Add(b, _consts[28]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eS
	Fn1343(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(b, _consts[25]))
	o = dn
b:
	m.G0 = a + 3696
	return o
c:
	cB = Fn2534(m, j, i)
	b = m.M
	c = cB
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1696(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 != 0 {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		return base.B2i32(a == 0)
	}
	return 1
}
