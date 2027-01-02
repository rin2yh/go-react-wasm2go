package p170

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p169"
	"math"
	"unsafe"
)

func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bB, b, bC, bD, Z, c, f, bE, g, E, bF, aa, ab, ac, bG, bH int32
	var ad, h, bI, i, F, bJ, ae, af, ag, bK, bL, bM, bN, bO, ah, j int32
	var bP, k, G, bQ, ai, aj, ak, bR, bS, bT, al, l, bU, n, H, bV int32
	var am, an, ao, bW, bX, bY, bZ, b0, b1, b2, b3, ap, o, b4, p, I int32
	var b5, aq, ar, as, b6, b7, at, q, b8, r, J, b9, au, av, aw, ca int32
	var cb, ax, cc, cd, ce, ay, s, cf, t, K, cg, az, aA, aB, ch, ci int32
	var aC, u, cj, v, L, ck, aD, aE, aF, cl, cm, cn, aG, w, co, x int32
	var N, cp, aH, aI, aJ, cq, cr, aK, y, cs, z, O, ct, aL, aM, aN int32
	var cu, cv, cw, aO, A, cx, B, P, cy, aP, aQ, aR, cz, cA, cB int32
	var d, cC, cD, cE, cF, cG, cH, Q, R, aS, aT, C, D, aU, aV, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, aW, aX, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, aY, c0, c1, c2, c3, c4, c5, c6, c7, aZ, a0, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, a1, a2, dm, dn int64
	var a3, a4, do, dp, dq, dr, ds, dt, a5, du, dv, dw, a6, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, a7, a8, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var a9, ba, dO, dP, e, bb, dQ, dR, dS, dT, dU, dV, dW, dX, dY, S int64
	var dZ, d0, d1, d2, d3, d4, d5, bc, bd, d6, d7, d8, d9, ea, eb, ec int64
	var ed, be, bf, ee, ef, T, U, bg, bh, bi, bj, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, V, W, bk, bl, eq, er, es, et, eu, ev, ew int64
	var ex, bm, bn, ey, ez, X, Y, bo, bp, bq, br, eA, eB, eC, eD, eE int64
	var eF, eG, eH, eI, eJ, bs, bt, bu, bv, eK, eL, eM, eN, bw int64
	var eO, eP, eQ, eR, bx, by, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 float64
	var e2, bz, bA, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc float64
	bB = m.G0
	b = bB - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bC-(b+1360)) < 131073 {
		goto c
	}
	Fn8678(m, b+1360)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cD
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cE == 7 {
		goto t
	}
	f = Z
u:
	if f == 0 {
		g = Z
		goto v
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bE
v:
	if g == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[2])))
	if int32(uint32(E)>>16) != g {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aa = c + bF
	ab = E & 65535
	ac = ab << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cF
	eP = *(*float64)(unsafe.Add(a, uint32(aa+ac+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = eP
w:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	aS = 4683494023325810688
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aT
	C = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = D
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = C
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = R
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aV
	Fn9924(m, b+3408, b+1024, b+1008, b+992, b+976, b+960, b+944)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cL
	ad = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cM == 7 {
		goto x
	}
	h = ad
y:
	if h == 0 {
		i = ad
		goto z
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bI
z:
	if i == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[3])))
	if int32(uint32(F)>>16) != i {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ae = c + bJ
	af = F & 65535
	ag = af << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cN
	eR = *(*float64)(unsafe.Add(a, uint32(ae+ag+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = eR
A:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aW
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	Fn10157(m, b+1296, b+912, 368, 3975792)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cU
	Fn9870(m, b+3408, b+896, b+880, b+864)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	Fn10157(m, b+1344, b+848, 132536, 3975864)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(aY+-1) {
		goto B
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto f
	}
b:
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dh
	al = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l3)))
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if di == 7 {
		goto C
	}
	l = al
D:
	if l == 0 {
		n = al
		goto E
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bU
E:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[4])))
	if int32(uint32(H)>>16) != n {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	am = c + bV
	an = H & 65535
	ao = an << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dj
	eV = *(*float64)(unsafe.Add(a, uint32(am+ao+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = eV
F:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a1
	dm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dn
	Fn10157(m, b+3408, b+720, 127936, 3976152)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a4
	do = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	Fn9870(m, b+3408, b+704, b+688, b+672)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dt
	Fn10157(m, b+3408, b+656, 146384, 3976224)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a5
	du = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = du
	if base.I32_wrap_i64(a5) != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	b0 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eW))))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(b0)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = 0
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a6
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if dx != a6 {
		goto I
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(eX, float64(0)) != 0 {
		goto h
	}
i:
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dY
	Fn10157(m, b+3408, b+416, 164736, 3976584)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dZ
	if 1 < uint64(S+-1) {
		goto J
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto j
	}
k:
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = et
	aK = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eu == 7 {
		goto K
	}
	y = aK
L:
	if y == 0 {
		z = aK
		goto M
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cs
M:
	if z == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[5])))
	if int32(uint32(O)>>16) != z {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aL = c + ct
	aM = O & 65535
	aN = aM << 3
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ev
	fa = *(*float64)(unsafe.Add(a, uint32(aL+aN+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = fa
N:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bm
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	Fn10157(m, b+3408, b+144, 128032, 3977016)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Y
	bo = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bq
	br = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Fn9933(m, b+3408, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
O:
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eF
	aO = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l3)))
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eG == 7 {
		goto P
	}
	A = aO
Q:
	if A == 0 {
		B = aO
		goto R
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cx
R:
	if B == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[6])))
	if int32(uint32(P)>>16) != B {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aP = c + cy
	aQ = P & 65535
	aR = aQ << 3
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eH
	fc = *(*float64)(unsafe.Add(a, uint32(aP+aR+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = fc
S:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bt
	bu = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	Fn9870(m, b+3408, b+32, b+16, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cB == 0 {
		goto T
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eN
U:
	m.G0 = b + 3424
	return
a:
	return
t:
	f = base.I32_trunc_sat_f64_u(eO)
	goto u
d:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cH
	Fn9162(m, b+3408, b+1040, 241168, 3975648)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto w
x:
	h = base.I32_trunc_sat_f64_u(eQ)
	goto y
e:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cP
	Fn9162(m, b+3408, b+928, 443768, 3975720)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto A
f:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c3
	ah = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l3)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 7 {
		goto V
	}
	j = ah
W:
	if j == 0 {
		k = ah
		goto X
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bP
X:
	if k == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[7])))
	if int32(uint32(G)>>16) != k {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ai = c + bQ
	aj = G & 65535
	ak = aj << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c5
	eT = *(*float64)(unsafe.Add(a, uint32(ai+ak+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = eT
Y:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aZ
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c9
	Fn10157(m, b+1280, b+800, 132536, 3976008)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	de = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dc
	Fn9870(m, b+3408, b+784, b+768, b+752)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
B:
	if aY == 0 {
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c1
	bO = Fn10003(m, b+832)
	a = m.M
	if bO == 0 {
		goto b
	}
	goto f
V:
	j = base.I32_trunc_sat_f64_u(eS)
	goto W
n:
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c7
	Fn9162(m, b+3408, b+816, 443768, 3975936)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto Y
C:
	l = base.I32_trunc_sat_f64_u(eU)
	goto D
g:
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dl
	Fn9162(m, b+3408, b+736, 443768, 3976080)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto F
G:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dw
	Fn9872(m, b+1328, b+640)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto H
h:
	ap = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dC == 7 {
		goto Z
	}
	o = ap
aa:
	if o == 0 {
		p = ap
		goto ab
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = b4
ab:
	if p == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(I)>>16) != p {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aq = c + b5
	ar = I & 65535
	as = ar << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dD
	eZ = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = eZ
ac:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dH
	Fn9881(m, b+3408, b+576, b+560)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dJ
	at = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dK == 7 {
		goto ad
	}
	q = at
ae:
	if q == 0 {
		r = at
		goto af
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = b8
af:
	if r == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(J)>>16) != r {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	au = c + b9
	av = J & 65535
	aw = av << 3
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dL
	e1 = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = e1
ag:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a9
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dP
	Fn10157(m, b+1264, b+528, 146384, 3976440)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	ax = c + l1
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	e2 = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = e2
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dW
	Fn9924(m, b+3408, b+512, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto i
I:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dB
	b2 = Fn10149(m, b+624, b+608)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 1 {
		goto i
	}
	goto h
Z:
	o = base.I32_trunc_sat_f64_u(eY)
	goto aa
o:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dF
	Fn9162(m, b+3408, b+592, 444040, 3976296)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ac
ad:
	q = base.I32_trunc_sat_f64_u(e0)
	goto ae
p:
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	Fn9162(m, b+3408, b+544, 444960, 3976368)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ag
j:
	ay = 0
	e3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d2 == 7 {
		goto ah
	}
	s = ay
ai:
	if s == 0 {
		t = ay
		goto aj
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cf
aj:
	if t == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(K)>>16) != t {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	az = c + cg
	aA = K & 65535
	aB = aA << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d3
	e4 = *(*float64)(unsafe.Add(a, uint32(az+aB+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = e4
ak:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d7
	Fn9881(m, b+3408, b+368, b+352)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d9
	aC = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ea == 7 {
		goto al
	}
	u = aC
am:
	if u == 0 {
		v = aC
		goto an
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cj
an:
	if v == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[11])))
	if int32(uint32(L)>>16) != v {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aD = c + ck
	aE = L & 65535
	aF = aE << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eb
	e6 = *(*float64)(unsafe.Add(a, uint32(aD+aF+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = e6
ao:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = be
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ef
	Fn10157(m, b+3408, b+320, 128032, 3976800)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	bg = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bi
	bj = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bj
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	Fn9933(m, b+3408, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = el
	aG = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if em == 7 {
		goto ap
	}
	w = aG
aq:
	if w == 0 {
		x = aG
		goto ar
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = co
ar:
	if x == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[12])))
	if int32(uint32(N)>>16) != x {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aH = c + cp
	aI = N & 65535
	aJ = aI << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = en
	e8 = *(*float64)(unsafe.Add(a, uint32(aH+aJ+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = e8
as:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	bk = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = W
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	Fn9870(m, b+3408, b+208, b+192, b+176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto O
J:
	if S == 0 {
		goto k
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d1
	ce = Fn10003(m, b+400)
	a = m.M
	if ce == 0 {
		goto k
	}
	goto j
ah:
	s = base.I32_trunc_sat_f64_u(e3)
	goto ai
q:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d5
	Fn9162(m, b+3408, b+384, 444040, 3976656)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ak
al:
	u = base.I32_trunc_sat_f64_u(e5)
	goto am
r:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ed
	Fn9162(m, b+3408, b+336, 442120, 3976728)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ao
ap:
	w = base.I32_trunc_sat_f64_u(e7)
	goto aq
s:
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ep
	Fn9162(m, b+3408, b+224, 444056, 3976872)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto as
K:
	y = base.I32_trunc_sat_f64_u(e9)
	goto L
l:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ex
	Fn9162(m, b+3408, b+160, 442120, 3976944)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto N
P:
	A = base.I32_trunc_sat_f64_u(fb)
	goto Q
m:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	Fn9162(m, b+3408, b+48, 444056, 3977088)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto S
T:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto U
}
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aL, b, aM, aN, aO, aP, aQ, i, d, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, j, a9, ba, bb, bc int32
	var k, bd, be, bf, bg, bh, e, f, l, bi, bj, bk, bl, bm, bn, bo int32
	var n, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI int32
	var c, bJ, bK, bL, bM, bN, bO, bP, bQ, o, bR, p, q, bS, bT, bU int64
	var bV, r, bW, bX, s, bY, t, u, v, w, bZ, b0, b1, b2, x, b3 int64
	var b4, y, b5, b6, b7, z, b8, b9, A, B, ca, cb, C, cc, cd, D int64
	var ce, cf, E, F, G, H, cg, ch, ci, cj, I, J, K, L, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, N, cy, cz, h int64
	var O, P, Q, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, R int64
	var S, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, T, U, cY int64
	var cZ, V, W, c0, c1, c2, c3, c4, c5, X, c6, Y, Z, c7, c8, c9 int64
	var da, db, dc, aa, ab, ac, ad, dd, de, ae, df, dg, af, dh, di, ag int64
	var ah, ai, aj, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, ak, al, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, am, an, dF, dG, dH int64
	var dI, dJ, dK, ao, dL, dM, ap, aq, dN, dO, dP, dQ, ar, as, dR, dS int64
	var at, au, dT, dU, dV, dW, av, aw, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8 int64
	var g, d9, ax, ay, ea, az, aA, eb, aB, aC, ec, aD, aE, aF, aG, ed float64
	var ee, ef, aH, aI, aJ, aK float64
	aL = m.G0
	b = aL - 3968
	m.G0 = b
	if 33030144 <= uint32(b+1920) {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+1920)) < 131073 {
		goto i
	}
	Fn8678(m, b+1920)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bK
	Fn10157(m, b+1904, b+1376, 97528, 3655392)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bM
	aP = Fn10129(m, b+1360, 368, 4)
	a = m.M
	if aP == 0 {
		goto j
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bO
	Fn10157(m, b+1872, b+1344, 3152, 3655464)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	d9 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = o
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bR
	Fn10157(m, b+1840, b+1328, 123464, 3655536)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = p
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bV
	Fn9870(m, b+1680, b+1312, b+1296, b+1280)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(r+-1) {
		goto q
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto e
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto r
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = A
	B = 4683294461965369344
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = A
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cb
	Fn10004(m, l0, b+1104, b+1088)
	a = m.M
b:
	m.G0 = b + 3968
	return
a:
	return
d:
	dP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dQ
	Fn10157(m, b+1584, b+160, 97528, 3656040)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ar
	bB = Fn10129(m, b+144, 281760, 7)
	a = m.M
	if bB == 0 {
		goto k
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dS
	Fn10157(m, b+1584, b+128, 3152, 3656112)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	bD = Fn10129(m, b+112, 246912, 1)
	a = m.M
	if bD != 0 {
		goto s
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dU
	Fn10157(m, b+1856, b+96, 3152, 3656184)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dW
	bF = Fn10129(m, b+80, 111728, 1)
	a = m.M
	if bF == 0 {
		goto k
	}
s:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bG == 0 {
		goto t
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = av
	aw = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dY
	Fn10004(m, l0, b+64, b+48)
	a = m.M
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(l1)
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	n = bo + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(n)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ae
	ef = *(*float64)(unsafe.Add(a, uint32(n)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ef
	if ae != 9 {
		goto v
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dg
	Fn8778(m, b+1424, b+368)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(af+-1) {
		goto w
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto l
	}
m:
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	Fn10157(m, b+1584, b+256, 3152, 3655968)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = an
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	Fn8800(m, b+1584, b+240, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dI
x:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dK
y:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(ao+-1) {
		goto z
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto d
	}
A:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz == 0 {
		goto B
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	aq = 4689171489054785536
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dO
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto b
C:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bn == 0 {
		goto D
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ac
	ad = 4689165991496646656
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = de
	Fn10004(m, l0, b+512, b+496)
	a = m.M
	goto b
j:
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dc
	Fn10157(m, b+1584, b+480, 97528, 3655752)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aa
	bm = Fn10129(m, b+464, 315504, 10)
	a = m.M
	if bm != 0 {
		goto u
	}
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = g
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = C
	ec = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = ec
	if C != 9 {
		goto E
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cd
	Fn8778(m, b+1600, b+1008)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(D+-1) {
		goto F
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto n
	}
o:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ct
	Fn8800(m, b+1584, b+912, b+896)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cv
G:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cx
H:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(N+-1) {
		goto I
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto p
	}
g:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = W
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	Fn9885(m, b+1584, b+624, b+608)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c3
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	e = Fn10049(m, bh, 72)
	a = m.M
	f = i + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	Fn10109(m, e, l, b+592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(e)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c6
	Fn9100(m, b+1744, b+576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	Fn9499(m, b+1456, b+560)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	bk = Fn10154(m, b+544, b+528)
	a = m.M
	if bk == 0 {
		goto C
	}
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = g
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	ea = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = s
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bY
	Fn10157(m, b+1776, b+1248, 123592, 3655608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = t
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = t
	Fn9876(m, b+1664, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(x+-1) {
		goto J
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto h
	}
	goto c
q:
	if r == 0 {
		goto e
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bX
	aT = Fn10003(m, b+1264)
	a = m.M
	if aT != 0 {
		goto c
	}
	goto e
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = g
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	eb = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b7
	Fn9886(m, b+1632, b+1152, b+1136)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(z+-1) {
		goto K
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto c
	}
	goto f
J:
	if x == 0 {
		goto h
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b4
	aW = Fn10003(m, b+1168)
	a = m.M
	if aW != 0 {
		goto c
	}
	goto h
K:
	if z == 0 {
		goto f
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b9
	aY = Fn10003(m, b+1120)
	a = m.M
	if aY == 0 {
		goto f
	}
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683294461965369344
	goto b
E:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	Fn10157(m, b+1728, b+1072, 97168, 6210168)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = K
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cn
	Fn9870(m, b+1584, b+1056, b+1040, b+1024)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cp
	goto H
n:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = E
	Fn10157(m, b+1792, b+976, 97168, 3655680)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	Fn9870(m, b+1824, b+960, b+944, b+928)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto G
F:
	if D == 0 {
		goto o
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cf
	a0 = Fn10003(m, b+992)
	a = m.M
	if a0 == 0 {
		goto o
	}
	goto n
p:
	h = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	O = h & 4294967295
	if O != 4 {
		goto L
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Q
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cA
	Fn9070(m, b+1584, 1, b+848, b+832)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cD
M:
	cG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cJ
	Fn9878(m, b+1552, b+816, b+800)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	ba = Fn10129(m, b+784, 127440, 1)
	a = m.M
	if ba != 0 {
		goto N
	}
	if O != 4 {
		goto O
	}
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = R
	S = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = S
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	Fn9070(m, b+1808, 1, b+752, b+736)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
P:
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	cR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cQ
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
	Fn9874(m, b+1520, b+720, b+704, b+688)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
	be = Fn10129(m, b+672, 315936, 2)
	a = m.M
	if be == 0 {
		goto g
	}
N:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf == 0 {
		goto Q
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = T
	U = 4685599862970908672
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	Fn10004(m, l0, b+656, b+640)
	a = m.M
	goto b
I:
	if N == 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cz
	a6 = Fn10003(m, b+880)
	a = m.M
	if a6 == 0 {
		goto g
	}
	goto p
L:
	if h == 1 {
		j = l5
		goto R
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cF
	Fn9067(m, b+1584, b+864)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	j = b + 1584
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	ed = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_add(ed, float64(-1))
	goto M
O:
	if h == 1 {
		k = l5
		goto S
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cP
	Fn9067(m, b+1584, b+768)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = b + 1584
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	ee = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(ee, float64(-2))
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4685599862970908672
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689165991496646656
	goto b
v:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	Fn10157(m, b+1712, b+448, 97168, 6210240)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	Fn10157(m, b+1696, b+432, 3152, 6210312)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dA
	Fn9870(m, b+1584, b+416, b+400, b+384)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dC
	goto y
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	Fn10157(m, b+1584, b+336, 97168, 3655824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ai
	dj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dk
	Fn10157(m, b+1760, b+320, 3152, 3655896)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dq
	Fn9870(m, b+1584, b+304, b+288, b+272)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ds
	goto x
w:
	if af == 0 {
		goto m
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	bp = Fn10003(m, b+352)
	a = m.M
	if bp == 0 {
		goto m
	}
	goto l
z:
	if ao == 0 {
		goto d
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dM
	by = Fn10003(m, b+208)
	a = m.M
	if by == 0 {
		goto d
	}
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689171489054785536
	goto b
k:
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d0
	Fn10157(m, b+1584, b+32, 97528, 3656256)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d2
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI == 0 {
		goto T
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d6
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689163929912344576
	goto b
T:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	goto b
}
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b2, b, b3, b4, b5, b6, b7, c, e, b8, b9, ca, cb, ah, ai, aj int32
	var cc, ak, al, am, an, j, cd, n, I, ce, ao, ap, aq, ar, cf, as int32
	var o, cg, p, J, ch, at, au, av, ci, cj, aw, q, ck, r, K, cl int32
	var ax, ay, az, cm, cn, co, aA, aB, aC, aD, s, cp, t, L, cq, aE int32
	var aF, aG, cr, cs, ct, cu, aH, aI, aJ, aK, u, cv, v, N, cw, aL int32
	var aM, aN, cx, cy, aO, w, cz, x, O, cA, aP, aQ, aR, cB, cC, cD int32
	var cE, aS, P, cF, cG, cH, cI, aT, Q, cJ, cK, cL, aU, cM, cN, cO int32
	var aV, y, cP, z, R, cQ, aW, aX, aY, cR, cS, aZ, A, cT, B, S int32
	var cU, a0, a1, a2, cV, cW, a3, C, cX, D, T, cY, a4, a5, a6, cZ int32
	var c0, a7, k, c1, E, U, c2, a8, a9, ba, bb, c3, c4 int32
	var d, bc, bd, c5, c6, be, c7, c8, c9, bf, bg, da, db, dc, dd, de int64
	var df, dg, dh, di, F, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var V, W, du, dv, dw, dx, dy, dz, dA, dB, l, bh, bi, bj, bk, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, bl, bm, dM, dN, bn, dO, dP int64
	var bo, dQ, dR, dS, dT, dU, dV, dW, dX, X, Y, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, bp, bq, d6, d7, G, br, d8, d9, ea, Z, eb, bs, ec int64
	var ed, ee, ef, eg, eh, ei, ej, bt, ek, el, em, bu, bv, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, bw, ez, eA, eB, eC, bx, by int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, bz, bA, bB, bC, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, bD, bE, bF, bG, eV, eW, eX, bH, eY, eZ int64
	var e0, e1, bI int64
	var e2, bJ, e3, f, bK, aa, bL, g, bM, ab, bN, ac, e4, e5, e6, e7 float64
	var e8, e9, h, bO, ad, bP, bQ, ae, bR, fa, fb, fc, i, bS, af, bT float64
	var bU, ag, bV, fd, fe, ff, fg, H, fh, bW, bX, fi, bY, bZ, fj, b0 float64
	var b1, fk, fl, fm, fn, fo, fp, fq, fr float64
	b2 = m.G0
	b = b2 - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b3-(b+1184)) < 131073 {
		goto g
	}
	Fn8678(m, b+1184)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b5 != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 0 {
		goto v
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	bd = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bd
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bc
	Fn9303(m, b+1152, b+928, b+912, 1230706525)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	e2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	bJ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = be
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c7
	Fn10157(m, b+1088, b+896, 442360, 6225936)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c9
	Fn10157(m, b+1072, b+880, 449784, 6226008)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if base.I32_wrap_i64(bf) == 4 {
		goto w
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bg&4294967295 != 4 {
		goto x
	}
w:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dd
	Fn9070(m, b+3248, 6, b+832, b+816)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	F = de
	ac = e3
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ac
	an = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto z
	}
	j = an
A:
	if j == 0 {
		n = an
		goto B
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	n = cd
B:
	if n == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[14])))
	if int32(uint32(I)>>16) != n {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ao = c + ce
	ap = I & 65535
	aq = 3
	ar = ap << (uint(aq) % 32)
	*(*float64)(unsafe.Add(a, uint32(ao+ar+I&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+ar&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(aq) {
		goto i
	}
	Fn10056(m, j)
	a = m.M
i:
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dp
	as = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dq == 7 {
		goto C
	}
	o = as
D:
	if o == 0 {
		p = as
		goto E
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cg
E:
	if p == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[15])))
	if int32(uint32(J)>>16) != p {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	at = c + ch
	au = J & 65535
	av = au << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dr
	e6 = *(*float64)(unsafe.Add(a, uint32(at+av+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = e6
F:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dx
	Fn9870(m, b+3248, b+752, b+736, b+720)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aw = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto G
	}
	q = aw
H:
	if q == 0 {
		r = aw
		goto I
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = ck
I:
	if r == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[16])))
	if int32(uint32(K)>>16) != r {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ax = c + cl
	ay = K & 65535
	az = ay << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dz
	e8 = *(*float64)(unsafe.Add(a, uint32(ax+az+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = e8
J:
	l = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = l
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	bi = l & 4294967295
	if bi != 4 {
		goto K
	}
	bj = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bj
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bk
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	Fn9070(m, b+3248, 6, b+672, b+656)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dF
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ae = e9
L:
	bR = float64(0)
	if base.F64_gt(ae, bR)|base.F64_lt(ae, bR) != 1 {
		goto M
	}
	aD = 0
	fa = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto N
	}
	s = aD
O:
	if s == 0 {
		t = aD
		goto P
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cp
P:
	if t == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[17])))
	if int32(uint32(L)>>16) != t {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aE = c + cq
	aF = L & 65535
	aG = aF << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dJ
	fb = *(*float64)(unsafe.Add(a, uint32(aE+aG+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = fb
Q:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dN
	Fn9881(m, b+3248, b+624, b+608)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
M:
	if bi != 4 {
		goto R
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bn
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dP
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	Fn9070(m, b+1168, 6, b+576, b+560)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ag = fc
S:
	bV = float64(0)
	if base.F64_gt(ag, bV)|base.F64_lt(ag, bV) != 1 {
		goto T
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dT
	aK = 0
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dU == 7 {
		goto U
	}
	u = aK
V:
	if u == 0 {
		v = aK
		goto W
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cv
W:
	if v == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[18])))
	if int32(uint32(N)>>16) != v {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aL = c + cw
	aM = N & 65535
	aN = aM << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dV
	fe = *(*float64)(unsafe.Add(a, uint32(aL+aN+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = fe
X:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d1
	Fn9870(m, b+3248, b+528, b+512, b+496)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
T:
	aO = 0
	ff = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 7 {
		goto Y
	}
	w = aO
Z:
	if w == 0 {
		x = aO
		goto aa
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cz
aa:
	if x == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[19])))
	if int32(uint32(O)>>16) != x {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aP = c + cA
	aQ = O & 65535
	aR = aQ << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d3
	fg = *(*float64)(unsafe.Add(a, uint32(aP+aR+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = fg
ab:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bp
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d7
	Fn9881(m, b+3248, b+464, b+448)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bJ
	H = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	G = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	fh = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fh
	br = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d8
	Fn10157(m, b+1104, b+432, 441296, 4000272)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ea
	Fn10157(m, b+3248, b+416, 441352, 4000344)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eb
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if bs != 1 {
		goto ac
	}
	if Z != 1 {
		goto c
	}
	if base.F64_ne(bW, bX) != 0 {
		goto c
	}
b:
	aV = 0
	fk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto ad
	}
	y = aV
ae:
	if y == 0 {
		z = aV
		goto af
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cP
af:
	if z == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[20])))
	if int32(uint32(R)>>16) != z {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aW = c + cQ
	aX = R & 65535
	aY = aX << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eA
	fl = *(*float64)(unsafe.Add(a, uint32(aW+aY+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = fl
ag:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bx
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	Fn9881(m, b+3248, b+192, b+176)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
d:
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eG
	aZ = 0
	fm = *(*float64)(unsafe.Add(a, uint32(l2)))
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eH == 7 {
		goto ah
	}
	A = aZ
ai:
	if A == 0 {
		B = aZ
		goto aj
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cT
aj:
	if B == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[21])))
	if int32(uint32(S)>>16) != B {
		goto p
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a0 = c + cU
	a1 = S & 65535
	a2 = a1 << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eI
	fn = *(*float64)(unsafe.Add(a, uint32(a0+a2+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = fn
ak:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bA
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bB
	bC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eN
	Fn9876(m, b+3248, b+144, b+128, b+112, b+96)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eQ
	a3 = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eR == 7 {
		goto al
	}
	C = a3
am:
	if C == 0 {
		D = a3
		goto an
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cX
an:
	if D == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[22])))
	if int32(uint32(T)>>16) != D {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a4 = c + cY
	a5 = T & 65535
	a6 = a5 << 3
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eS
	fp = *(*float64)(unsafe.Add(a, uint32(a4+a6+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = fp
ao:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bE
	bF = -4609434218613702656
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	Fn9870(m, b+3248, b+64, b+48, b+32)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a7 = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eX == 7 {
		goto ap
	}
	k = a7
aq:
	if k == 0 {
		E = a7
		goto ar
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	E = c1
ar:
	if E == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[23])))
	if int32(uint32(U)>>16) != E {
		goto r
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a8 = c + c2
	a9 = U & 65535
	ba = 3
	bb = a9 << (uint(ba) % 32)
	fr = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(a8+bb+U&65528)+8)) = fr
	*(*uint8)(unsafe.Add(a, uint32(a8+a9+bb&524224))) = uint8(bH)
	if uint32(base.I32_wrap_i64(bH)) < uint32(ba) {
		goto f
	}
	Fn10056(m, k)
	a = m.M
f:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	m.G0 = b + 3264
	return
a:
	return
v:
	Fn10017(m, 42, 96824)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if bf == 1 {
		ah = b + 1152
		goto as
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dg
	Fn9067(m, b+3248, b+864)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ah = b + 3248
as:
	f = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
au:
	if bg == 1 {
		ak = b + 1072
		goto av
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = di
	Fn9067(m, b+3232, b+848)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ak = b + 3232
av:
	g = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ax:
	F = 1
	ac = base.F64_convert_i32_s(am & aj)
	goto y
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		ai = 0
		goto ay
	}
	bK = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bK)), f)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto az
	}
	bL = aa
aA:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bL))
ay:
	aj = ai
	goto au
az:
	bL = base.F64_add(aa, bK)
	goto aA
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		al = 0
		goto aB
	}
	bM = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bM)), g)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aC
	}
	bN = ab
aD:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bN))
aB:
	am = al
	goto ax
aC:
	bN = base.F64_add(ab, bM)
	goto aD
z:
	j = base.I32_trunc_sat_f64_u(e4)
	goto A
h:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	Fn9166(m, b+3248, b+800, 444232, b+784, 3999840, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto i
C:
	o = base.I32_trunc_sat_f64_u(e5)
	goto D
j:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dt
	Fn9162(m, b+3248, b+768, 451144, 3999912)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto F
G:
	q = base.I32_trunc_sat_f64_u(e7)
	goto H
k:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dB
	Fn9162(m, b+3248, b+704, 450824, 3999984)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto J
K:
	if l == 1 {
		aA = b + 1120
		goto aE
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dH
	Fn9067(m, b+3248, b+688)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aA = b + 3248
aE:
	h = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	bQ = base.F64_convert_i32_u(aC & 32)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bQ
	ae = bQ
	goto L
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aB = 0
		goto aH
	}
	bO = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bO)), h)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aI
	}
	bP = ad
aJ:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bP))
aH:
	aC = aB
	goto aG
aI:
	bP = base.F64_add(ad, bO)
	goto aJ
N:
	s = base.I32_trunc_sat_f64_u(fa)
	goto O
l:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	Fn9162(m, b+3248, b+640, 451088, 4000056)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto Q
R:
	if l == 1 {
		aH = b + 1120
		goto aK
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dR
	Fn9067(m, b+3248, b+592)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aH = b + 3248
aK:
	i = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aL
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	bU = base.F64_convert_i32_u(aJ & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bU
	ag = bU
	goto S
aL:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aI = 0
		goto aN
	}
	bS = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bS)), i)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aO
	}
	bT = af
aP:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bT))
aN:
	aJ = aI
	goto aM
aO:
	bT = base.F64_add(af, bS)
	goto aP
U:
	u = base.I32_trunc_sat_f64_u(fd)
	goto V
m:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dX
	Fn9162(m, b+3248, b+544, 451176, 4000128)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto X
Y:
	w = base.I32_trunc_sat_f64_u(ff)
	goto Z
n:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d5
	Fn9162(m, b+3248, b+480, 442024, 4000200)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ab
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	fi = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = fi
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	Fn10157(m, b+1040, b+336, 441296, 4000416)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	Fn10157(m, b+1024, b+320, 441368, 4000488)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if bv != 1 {
		goto aQ
	}
	if bu != 1 {
		goto e
	}
	if base.F64_ne(bY, bZ) != 0 {
		goto e
	}
	goto b
ac:
	aS = base.I32_wrap_i64(Z)
	P = base.I32_wrap_i64(bs)
	if P&-129 != 67 {
		goto aR
	}
	if aS&-129 == 67 {
		goto aS
	}
aR:
	if P != aS {
		goto c
	}
	if P != 4 {
		goto aT
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ef
	cF = Fn10146(m, b+400, b+384)
	a = m.M
	if cF != 0 {
		goto c
	}
	goto b
aS:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ej
	cG = Fn10130(m, b+368, b+352)
	a = m.M
	if cG != 0 {
		goto b
	}
	goto c
aT:
	if base.I32_trunc_sat_f64_u(bW) != base.I32_trunc_sat_f64_u(bX) {
		goto c
	}
	goto b
e:
	if G != 1 {
		goto aU
	}
	if base.F64_eq(H, float64(47)) != 0 {
		goto s
	}
	goto d
aQ:
	aT = base.I32_wrap_i64(bu)
	Q = base.I32_wrap_i64(bv)
	if Q&-129 != 67 {
		goto aV
	}
	if aT&-129 == 67 {
		goto aW
	}
aV:
	if Q != aT {
		goto e
	}
	if Q != 4 {
		goto aX
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eq
	cJ = Fn10146(m, b+304, b+288)
	a = m.M
	if cJ != 0 {
		goto e
	}
	goto b
aW:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eu
	cK = Fn10130(m, b+272, b+256)
	a = m.M
	if cK != 0 {
		goto b
	}
	goto e
aX:
	if base.I32_trunc_sat_f64_u(bY) != base.I32_trunc_sat_f64_u(bZ) {
		goto e
	}
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL != 195 {
		goto t
	}
	fj = *(*float64)(unsafe.Add(a, uint32(l3)))
	aU = c + base.I32_trunc_sat_f64_u(fj)
	cM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cM < 1 {
		goto t
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	b1 = base.F64_convert_i32_u(cN)
aY:
	if base.F64_eq(b1, float64(47)) != 0 {
		goto b
	}
	goto d
aU:
	if base.I32_wrap_i64(G) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(H) != 47 {
		goto d
	}
	goto s
aZ:
	if base.I32_wrap_i64(bw) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b0) != 47 {
		goto d
	}
	goto b
t:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ey
	Fn9869(m, b+3248, b+240, b+224)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if bw != 1 {
		goto aZ
	}
	b1 = b0
	goto aY
ad:
	y = base.I32_trunc_sat_f64_u(fk)
	goto ae
o:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eC
	Fn9162(m, b+3248, b+208, 451128, 4000560)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ag
ah:
	A = base.I32_trunc_sat_f64_u(fm)
	goto ai
p:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eK
	Fn9162(m, b+3248, b+160, 441936, 4000632)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto ak
al:
	C = base.I32_trunc_sat_f64_u(fo)
	goto am
q:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eU
	Fn9162(m, b+3248, b+80, 444080, 4000704)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ao
ap:
	k = base.I32_trunc_sat_f64_u(fq)
	goto aq
r:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1
	Fn9166(m, b+3248, b+16, 444976, b, 4000776, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, aw, ax, z, c, e, ay, f, r, az, A, B, C, aA, aB int32
	var D, g, aC, h, s, aD, E, F, G, aE, aF, H, i, aG, j, t int32
	var aH, I, J, K, aI, L, k, aJ, l, u, aK, N, O, P, aL, aM int32
	var aN, aO, aP, aQ, aR, v, w, aS, aT, aU, aV, Q, n, aW, o, x int32
	var aX, R, S, T, aY, aZ, U, p, a0, q, y, a1, V, W, X, a2 int32
	var a3, a4 int32
	var d, a5, a6, a7, a8, Y, Z, a9, ba, bb, bc, bd, be, aa, ab, ac int64
	var ad, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, ae, bv, bw, bx, af, by, bz, ag, ah, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, ai, bO, bP, bQ, bR, bS, bT, bU int64
	var aj, ak, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, al, am, an, ao, cb, cc, cd, ce, cf, cg, ap, aq, ar, as int64
	var ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, at, au, ct, cu, cv, cw float64
	av = m.G0
	b = av - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aw-(b+864)) < 131073 {
		goto b
	}
	Fn8678(m, b+864)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 7 {
		goto l
	}
	e = z
m:
	if e == 0 {
		f = z
		goto n
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ay
n:
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[24])))
	if int32(uint32(r)>>16) != f {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + az
	B = r & 65535
	C = B << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a6
	cm = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cm
o:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn9881(m, b+848, b+560, b+544)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto p
	}
	g = D
q:
	if g == 0 {
		h = D
		goto r
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aC
r:
	if h == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[25])))
	if int32(uint32(s)>>16) != h {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aD
	F = s & 65535
	G = F << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	co = *(*float64)(unsafe.Add(a, uint32(E+G+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = co
s:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ab
	ac = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	Fn9870(m, b+688, b+512, b+496, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bk
	H = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bl == 7 {
		goto t
	}
	i = H
u:
	if i == 0 {
		j = H
		goto v
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aG
v:
	if j == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[26])))
	if int32(uint32(t)>>16) != j {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	I = c + aH
	J = t & 65535
	K = J << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	cq = *(*float64)(unsafe.Add(a, uint32(I+K+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cq
w:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	L = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br == 7 {
		goto x
	}
	k = L
y:
	if k == 0 {
		l = L
		goto z
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aJ
z:
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[27])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	N = c + aK
	O = u & 65535
	P = O << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	cs = *(*float64)(unsafe.Add(a, uint32(N+P+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cs
A:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	bv = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bv
	if base.I32_wrap_i64(ae) != 6 {
		goto B
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	Fn8778(m, b+656, b+368)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(af+-1) {
		goto C
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+656))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto g
	}
h:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	v = Fn10049(m, aR, 72)
	a = m.M
	w = c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(v)
	bO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bQ
	Fn9302(m, b+752, b+272, b+256, b+240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bU
E:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	ak = 4688988557807714304
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bX
	Fn9876(m, b+688, b+224, b+208, b+192, b+176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b2
	aU = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if aU == 0 {
		goto F
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn9166(m, b+736, b+160, 162888, b+144, 3540840, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 7 {
		goto G
	}
	n = Q
H:
	if n == 0 {
		o = Q
		goto I
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aW
I:
	if o == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[28])))
	if int32(uint32(x)>>16) != o {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	R = c + aX
	S = x & 65535
	T = S << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	cu = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cu
J:
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = am
	an = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	Fn9870(m, b+688, b+112, b+96, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto K
	}
	p = U
L:
	if p == 0 {
		q = U
		goto M
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a0
M:
	if q == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[29])))
	if int32(uint32(y)>>16) != q {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	V = c + a1
	W = y & 65535
	X = W << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ce
	cw = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cw
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	as = 4682194400581779456
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ch
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		m.G0 = b + 2912
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(cl)
	goto m
c:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a8
	Fn9162(m, b+688, b+576, 244960, 3540480)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto o
p:
	g = base.I32_trunc_sat_f64_u(cn)
	goto q
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	Fn9162(m, b+688, b+528, 268080, 3540552)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(cp)
	goto u
e:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	Fn9162(m, b+688, b+464, 305432, 3540624)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(cr)
	goto y
f:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bu
	Fn9162(m, b+688, b+448, 307912, 3540696)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto A
B:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bH
	Fn10157(m, b+704, b+432, 207472, 6208368)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	Fn9870(m, b+768, b+416, b+400, b+384)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto E
g:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	Fn10157(m, b+720, b+336, 207472, 3540768)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bF
	Fn9870(m, b+752, b+320, b+304, b+288)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto D
C:
	if af == 0 {
		goto h
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	aM = Fn10003(m, b+352)
	a = m.M
	if aM == 0 {
		goto h
	}
	goto g
F:
	Fn10017(m, 42, 96824)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	n = base.I32_trunc_sat_f64_u(ct)
	goto H
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	Fn9162(m, b+688, b+128, 268080, 3540912)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto J
K:
	p = base.I32_trunc_sat_f64_u(cv)
	goto L
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	Fn9162(m, b+688, b+64, 245008, 3540984)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bE, b, bF, bG, V, c, e, bH, f, B, bI, W, X, Y, bJ, bK int32
	var bL, bM, bN, bO, Z, g, bP, h, C, bQ, aa, ab, ac, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, ad, b1, b2, b3, ae, i, b4, j, D int32
	var b5, af, ag, ah, b6, b7, b8, b9, ca, cb, cc, ai, k, cd, l, E int32
	var ce, aj, ak, al, cf, cg, ch, ci, am, n, cj, o, F, ck, an, ao int32
	var ap, cl, cm, cn, aq, p, co, q, G, cp, ar, as, at, cq, cr, cs int32
	var au, r, ct, s, H, cu, av, aw, ax, cv, cw, cx, cy, ay, t, cz int32
	var u, I, cA, az, aA, aB, cB, cC, cD, aC, v, cE, w, J, cF, aD int32
	var aE, aF, cG, cH, cI, cJ, aG, x, cK, y, K, cL, aH, aI, aJ, cM int32
	var cN, aK, z, cO, A, L, cP, aL, aM, aN, cQ, cR int32
	var d, cS, cT, cU, cV, cW, cX, N, O, aO, aP, cY, cZ, aQ, c0, c1 int64
	var aR, aS, c2, c3, aT, aU, c4, c5, c6, c7, c8, c9, da, db, aV, aW int64
	var dc, dd, de, df, dg, dh, aX, aY, di, dj, aZ, dk, dl, a0, a1, dm int64
	var dn, do, dp, a2, dq, a3, a4, a5, a6, dr, ds, dt, du, dv, dw, dx int64
	var dy, a7, a8, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, a9, ba, dN, dO, bb, bc, dP, dQ, bd, dR, dS, dT, dU, dV, dW int64
	var P, Q, be, bf, bg, bh, dX, dY, dZ, d0, d1, d2, bi, bj, R, S int64
	var bk, bl, d3, d4, d5, d6, d7, d8, d9, ea, bm, bn, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, bo, bp, ep, eq, er, es int64
	var et, eu, ev, ew, bq, br, bs, bt, ex, ey, ez, eA, eB, eC, bu, bv int64
	var eD, eE, eF, eG, eH, eI, T, U, bw, bx, eJ, eK, eL, eM int64
	var eN, eO, by, bz, eP, eQ, bA, bB, eR, eS, eT, eU, eV, bC, bD, eW float64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 float64
	bE = m.G0
	b = bE - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1504) {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bF-(b+1504)) < 131073 {
		goto b
	}
	Fn8678(m, b+1504)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d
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
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cT
	V = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eN = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto v
	}
	e = V
w:
	if e == 0 {
		f = V
		goto x
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bH
x:
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[30])))
	if int32(uint32(B)>>16) != f {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	W = c + bI
	X = B & 65535
	Y = X << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cV
	eO = *(*float64)(unsafe.Add(a, uint32(W+Y+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eO
y:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = N
	aO = 4637652085028945920
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aO
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cY
	Fn9870(m, b+1296, b+1056, b+1040, b+1024)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aQ+-1) {
		goto z
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto d
	}
e:
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aX
	aY = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aY
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aX
	Fn9906(m, b+1232, b+848, b+832)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(aZ+-1) {
		goto A
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto f
	}
g:
	ai = 0
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 7 {
		goto B
	}
	k = ai
C:
	if k == 0 {
		l = ai
		goto D
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cd
D:
	if l == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(E)>>16) != l {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + ce
	ak = E & 65535
	al = ak << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dK
	eV = *(*float64)(unsafe.Add(a, uint32(aj+al+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eV
E:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dO
	Fn9881(m, b+1312, b+560, b+544)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
i:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bb
	bc = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bc
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bb
	Fn9906(m, b+1152, b+528, b+512)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(bd+-1) {
		goto F
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto j
	}
k:
	aG = 0
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto G
	}
	x = aG
H:
	if x == 0 {
		y = aG
		goto I
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cK
I:
	if y == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[32])))
	if int32(uint32(K)>>16) != y {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aH = c + cL
	aI = K & 65535
	aJ = aI << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eA
	e7 = *(*float64)(unsafe.Add(a, uint32(aH+aJ+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e7
J:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eE
	Fn9881(m, b+1312, b+96, b+80)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
K:
	aK = 0
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eF == 7 {
		goto L
	}
	z = aK
M:
	if z == 0 {
		A = aK
		goto N
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cO
N:
	if A == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[33])))
	if int32(uint32(L)>>16) != A {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aL = c + cP
	aM = L & 65535
	aN = aM << 3
	eG = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eG
	e9 = *(*float64)(unsafe.Add(a, uint32(aL+aN+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e9
n:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = U
	bw = 4681588019919060992
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eM
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cR = m.ExcPending
	if cR == 0 {
		m.G0 = b + 3552
		return
	}
a:
	return
v:
	e = base.I32_trunc_sat_f64_u(eN)
	goto w
c:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cX
	Fn9162(m, b+1312, b+1072, 267832, 3543072)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto y
d:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM == 0 {
		goto O
	}
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aR
	aS = 4685274407529086976
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aS
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aR
	Fn9166(m, b+1440, b+992, 139696, b+976, 3543144, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aT
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aU
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aU
	Fn9166(m, b+1312, b+960, 175624, b+944, 3543216, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c7
	Z = 0
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto P
	}
	g = Z
Q:
	if g == 0 {
		h = Z
		goto R
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bP
R:
	if h == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[34])))
	if int32(uint32(C)>>16) != h {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aa = c + bQ
	ab = C & 65535
	ac = ab << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c9
	eQ = *(*float64)(unsafe.Add(a, uint32(aa+ac+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eQ
S:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aV
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	Fn9881(m, b+1408, b+912, b+896)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bT == 0 {
		goto T
	}
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dh
	Fn9166(m, b+1392, b+880, 111736, b+864, 3543360, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto i
z:
	if aQ == 0 {
		goto e
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c1
	bL = Fn10003(m, b+1008)
	a = m.M
	if bL == 0 {
		goto e
	}
	goto d
T:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	g = base.I32_trunc_sat_f64_u(eP)
	goto Q
o:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = db
	Fn9162(m, b+1312, b+928, 269720, 3543288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto S
f:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ == 0 {
		goto U
	}
	a0 = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a1
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a1
	Fn9166(m, b+1312, b+800, 139696, b+784, 3543432, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dp
	ad = c + l1
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	eR = *(*float64)(unsafe.Add(a, uint32(ad)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dq
	Fn10157(m, b+1312, b+768, 376, 3543504)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a3
	Fn8763(m, b+1184, b+752)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a5
	a6 = 4687632310214852608
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = du
	Fn9218(m, b+1376, b+736, b+720, b+704)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ae = 0
	eS = *(*float64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dv == 7 {
		goto V
	}
	i = ae
W:
	if i == 0 {
		j = ae
		goto X
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = b4
X:
	if j == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[35])))
	if int32(uint32(D)>>16) != j {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	af = c + b5
	ag = D & 65535
	ah = ag << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dw
	eT = *(*float64)(unsafe.Add(a, uint32(af+ah+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eT
Y:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	Fn10157(m, b+1344, b+672, 3152, 3543648)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dB
	Fn9870(m, b+1328, b+656, b+640, b+624)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if b9 == 0 {
		goto Z
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dI
	Fn9166(m, b+1312, b+608, 111736, b+592, 3543720, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto i
A:
	if aZ == 0 {
		goto g
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dl
	bY = Fn10003(m, b+816)
	a = m.M
	if bY == 0 {
		goto g
	}
	goto f
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i = base.I32_trunc_sat_f64_u(eS)
	goto W
p:
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dy
	Fn9162(m, b+1312, b+688, 245536, 3543576)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto Y
B:
	k = base.I32_trunc_sat_f64_u(eU)
	goto C
h:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dM
	Fn9162(m, b+1312, b+576, 227976, 3543792)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto E
j:
	am = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dT == 7 {
		goto aa
	}
	n = am
ab:
	if n == 0 {
		o = am
		goto ac
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cj
ac:
	if o == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[36])))
	if int32(uint32(F)>>16) != o {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	an = c + ck
	ao = F & 65535
	ap = ao << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dU
	eX = *(*float64)(unsafe.Add(a, uint32(an+ap+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eX
ad:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	Fn10157(m, b+1456, b+464, 214544, 3543936)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	be = 4652218415073722368
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = be
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	Fn9870(m, b+1312, b+448, b+432, b+416)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aq = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dZ == 7 {
		goto ae
	}
	p = aq
af:
	if p == 0 {
		q = aq
		goto ag
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = co
ag:
	if q == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[37])))
	if int32(uint32(G)>>16) != q {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + cp
	as = G & 65535
	at = as << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d0
	eZ = *(*float64)(unsafe.Add(a, uint32(ar+at+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eZ
ah:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bi
	Fn10157(m, b+1312, b+384, 214544, 3544080)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = S
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d4
	Fn9870(m, b+1312, b+368, b+352, b+336)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d6
	au = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto ai
	}
	r = au
aj:
	if r == 0 {
		s = au
		goto ak
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ct
ak:
	if s == 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[38])))
	if int32(uint32(H)>>16) != s {
		goto s
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + cu
	aw = H & 65535
	ax = aw << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d8
	e1 = *(*float64)(unsafe.Add(a, uint32(av+ax+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e1
al:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ec
	Fn9881(m, b+1312, b+304, b+288)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ee
	cx = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if cx == 0 {
		goto am
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ei
	Fn9166(m, b+1312, b+272, 127048, b+256, 3544224, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ek
	ay = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if el == 7 {
		goto an
	}
	t = ay
ao:
	if t == 0 {
		u = ay
		goto ap
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cz
ap:
	if u == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[39])))
	if int32(uint32(I)>>16) != u {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	az = c + cA
	aA = I & 65535
	aB = aA << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = em
	e3 = *(*float64)(unsafe.Add(a, uint32(az+aB+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e3
aq:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn10157(m, b+1472, b+224, 214584, 3544368)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = es
	Fn9881(m, b+1312, b+208, b+192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aC = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto ar
	}
	v = aC
as:
	if v == 0 {
		w = aC
		goto at
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cE
at:
	if w == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[40])))
	if int32(uint32(J)>>16) != w {
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aD = c + cF
	aE = J & 65535
	aF = aE << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eu
	e5 = *(*float64)(unsafe.Add(a, uint32(aD+aF+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = e5
au:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn10157(m, b+1312, b+160, 214584, 3544512)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	Fn9881(m, b+1312, b+144, b+128)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto K
F:
	if bd == 0 {
		goto k
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dS
	ci = Fn10003(m, b+496)
	a = m.M
	if ci == 0 {
		goto k
	}
	goto j
aa:
	n = base.I32_trunc_sat_f64_u(eW)
	goto ab
q:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dW
	Fn9162(m, b+1312, b+480, 268120, 3543864)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ad
ae:
	p = base.I32_trunc_sat_f64_u(eY)
	goto af
r:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	Fn9162(m, b+1312, b+400, 268136, 3544008)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto ah
ai:
	r = base.I32_trunc_sat_f64_u(e0)
	goto aj
s:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ea
	Fn9162(m, b+1312, b+320, 307992, 3544152)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto al
am:
	Fn10017(m, 42, 96824)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	t = base.I32_trunc_sat_f64_u(e2)
	goto ao
t:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eo
	Fn9162(m, b+1312, b+240, 268136, 3544296)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aq
ar:
	v = base.I32_trunc_sat_f64_u(e4)
	goto as
u:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ew
	Fn9162(m, b+1312, b+176, 268120, 3544440)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto au
G:
	x = base.I32_trunc_sat_f64_u(e6)
	goto H
l:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	Fn9162(m, b+1312, b+112, 268064, 3544584)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto J
L:
	z = base.I32_trunc_sat_f64_u(e8)
	goto M
m:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eI
	Fn9162(m, b+1312, b+64, 245008, 3544656)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, bd, b, P, q, r, s, t, Q, be, bf, bg, R, S, bh, T int32
	var F, v, U, G, x, bi, V, bj, bk, d, W, e, i, f, g, bl int32
	var bm, bn, bo, X, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, Y, Z, bI, bJ, aa, H, I, y, ab int32
	var bK, bL, ac, bM, ad, bN, ae, af, j, k, l, o, ag, z, A, bO int32
	var p, ah, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, B, C, bZ, b0 int32
	var b1, ai, aj, J, ak, al, b2, K, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb int32
	var u, am, an, ao, ap, aq, cc, c, cd, ce, ar, cf, as, at, cg, ch float64
	var ci, cj, au, av, aw, ax, n, ck, cl, ay, az, D, cm, aA, E, cn float64
	var aB, co float64
	var h, aC, cp, cq, aD, cr, cs, aE, ct, cu, cv, cw, cx, cy, cz, aF int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aG, aH, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, aI, aJ, cT, cU, cV, cW, L, cX, cY, cZ, aK int64
	var c0, aL, c1, c2, c3, c4, c5, c6, c7, aM, c8, aN, c9, aO, aP, da int64
	var db, dc, dd, de, df, aQ, dg, dh, aR, aS, aT, aU, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, aV, dG, dH, aW, aX, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, aY, dR, dS, aZ, a0, dT, dU, dV, dW, a1, a2, dX, dY, dZ int64
	var d0, a3, a4, a5, a6, d1, N, d2, d3, a7, a8, a9, ba, d4, O, bb int64
	var bc, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	_, _, _, _, _ = bH, bJ, bK, b8, ca
	w = 0
	bd = m.G0
	b = bd - 3392
	m.G0 = b
	P = -1
	q = w
	r = w
	s = w
	u = float64(0)
	t = w
	Q = w
y:
	if P == 1 {
		j = q
		k = r
		l = s
		n = u
		o = t
		ag = Q
		goto f
	}
	if 33030144 <= uint32(b+1296) {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(be-(b+1296)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = t
	Fn8678(m, b+1296)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
	aC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aC+-1) {
		goto z
	}
	am = *(*float64)(unsafe.Add(a, uint32(l5)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto h
	}
c:
	aD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(aD+-1) {
		goto A
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l5)))
	ap = float64(0)
	F = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
	v = t
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = v
	aq = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aq
	U = 2
	Fn9120(m, b+1264, U)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	x = G + base.I32_trunc_sat_f64_u(cc)
	bi = 514
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(x)+24)) = aq
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	if V != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = v
	bj = Fn10115(m, 468008)
	a = m.M
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = v
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aE
	Fn9394(m, b+1136, b+792, 2287752, b+776)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
C:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cx
	d = v
	W = G
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cz
	c = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	e = b + 1272
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	i = W + l1
	f = i + 64
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	g = i + 56
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aF
	cd = *(*float64)(unsafe.Add(a, uint32(i)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cd
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	Fn9164(m, b+1120, b+760, b+744)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_eq(ce, float64(0)) != 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	Fn10004(m, l0, b+248, b+232)
	a = m.M
b:
	m.G0 = b + 3392
	return
G:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = cb + -1
	goto b
H:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ed
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = b9 + -1
	goto b
a:
	b1 = int32(m.ExcTag)
	eb = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b1 == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
f:
	if ag != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = n
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int64)(unsafe.Add(a, uint32(l))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	ck = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dM
	z = b + 912
	A = b + 184
	bO = m.G0
	p = bO - 48
	m.G0 = p
	ah = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ah == 6 {
		goto L
	}
	if ah != 33 {
		goto M
	}
	dN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = dO
	Fn8721(m, p+32, p+16)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = dQ
	Fn8779(m, z, p)
	a = m.M
j:
	m.G0 = p + 48
	aY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(aY+-1) {
		goto N
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+912))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto d
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	Fn9120(m, b+1248, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dW
	Fn10157(m, b+896, b+152, 376, 4206696)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	Fn9306(m, b+880, b+136, b+120)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d0
	B = b + 104
	a3 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto k
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto P
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18444492273895866367 < uint64(a5) {
		goto Q
	}
	a6 = a5
R:
	N = a6
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	C = b + 88
	a7 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	a8 = a7 + -1
	if 3 < uint64(a8) {
		goto m
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto S
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(C)))
	if 18444492273895866367 < uint64(a9) {
		goto T
	}
	ba = a9
U:
	O = ba
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	Fn9895(m, b+1216, b+72, b+56, b+40, 2, b+864)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	goto G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	S = base.B2i32(uint32(R&-5) < 3) | base.B2i32(R&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(S)
	if S != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	d = t
	W = bh
	goto D
z:
	if aC == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = t
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cq
	bg = Fn10003(m, b+824)
	a = m.M
	if bg == 0 {
		goto c
	}
	goto h
A:
	if base.B2i32(aD == 0) != 0 {
		F = 0
		v = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = t
	cr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	T = Fn10003(m, b+808)
	a = m.M
	F = T
	v = T
	goto i
B:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(V)
	goto C
E:
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if cJ&4294967167 == 67 {
		goto V
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bn == 0 {
		goto W
	}
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aG
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aH
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
	Fn10004(m, l0, b+728, b+712)
	a = m.M
	goto b
F:
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cN
	Fn9872(m, b+1280, b+696)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = c
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	ar = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = base.I64_extend_i32_u(X) & 255
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if cO != 1 {
		goto o
	}
	if X&255 != 1 {
		goto o
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(cf, ar) != 0 {
		goto p
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	cV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	Fn10157(m, b+1056, b+648, 466240, 4206408)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cX
	if 1 < uint64(L+-1) {
		goto Y
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto q
	}
r:
	aM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = c
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c8
	ci = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aN
	cj = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c9
	Fn10157(m, b+1024, b+568, 466416, 4206552)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	da = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	Fn9878(m, b+1008, b+552, b+536)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dd
Z:
	by = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if by != 9 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	de = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	Fn8778(m, b+992, b+456)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aQ+-1) {
		goto ab
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+992))
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	Fn8800(m, b+960, b+360, b+344)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dD
ac:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dF
ad:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aV+-1) {
		goto ae
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto e
	}
af:
	bH = 0
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	Z = Y + 1
	*(*int32)(unsafe.Add(a, _consts[42])) = Z
	bI = *(*int32)(unsafe.Add(a, _consts[43]))
	if Y < bI {
		ad = Z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	bJ = 0
	aa = *(*int32)(unsafe.Add(a, _consts[42]))
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	if aa <= H {
		ab = H
		goto ag
	}
	I = H
ah:
	if I != 0 {
		goto ai
	}
	y = 8
aj:
	if y < aa {
		I = y
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = y
	ab = y
ag:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[44]))
	ac = Fn8674(m, bL, ab*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[44])) = ac
	if ac != 0 {
		goto ak
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
p:
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if br == 0 {
		goto al
	}
	aI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cU
	Fn10004(m, l0, b+280, b+264)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	bp = Fn10149(m, b+680, b+664)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 1 {
		goto X
	}
	goto p
al:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
q:
	aK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = c
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c0
	cg = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aL
	ch = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	Fn10157(m, b+1184, b+616, 466400, 4206480)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	Fn9878(m, b+1040, b+600, b+584)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c7
	goto Z
Y:
	if L == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cZ
	bt = Fn10003(m, b+632)
	a = m.M
	if bt == 0 {
		goto r
	}
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	do = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dp
	Fn10157(m, b+1168, b+520, 97168, 6238104)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dv
	Fn9870(m, b+944, b+504, b+488, b+472)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dx
	goto ad
s:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	Fn10157(m, b+1232, b+424, 97168, 4206624)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	di = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dl
	Fn9870(m, b+976, b+408, b+392, b+376)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dn
	goto ac
ab:
	if aQ == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dh
	bz = Fn10003(m, b+440)
	a = m.M
	if bz == 0 {
		goto t
	}
	goto s
e:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bG == 0 {
		goto am
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	Fn10004(m, l0, b+312, b+296)
	a = m.M
	goto b
ae:
	if aV == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = d
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dH
	bF = Fn10003(m, b+328)
	a = m.M
	if bF != 0 {
		goto af
	}
	goto e
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
u:
	bN = *(*int32)(unsafe.Add(a, _consts[44]))
	ae = bN + ad*164 + -164
	af = b + 844
	if af == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	j = g
	k = f
	l = e
	n = c
	o = d
	ag = 0
	goto f
ak:
	bM = *(*int32)(unsafe.Add(a, _consts[42]))
	ad = bM
	goto u
ai:
	y = I << 1
	goto aj
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = bV + -1
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == bU {
		goto ao
	}
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	Fn10004(m, l0, b+216, b+200)
	a = m.M
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(A)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+base.I32_trunc_sat_f64_u(cl))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[45]))))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(int32(uint32(bR)>>4) & 1)
	goto j
M:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	Fn10017(m, 42, 243456)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if aY == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3388)) = o
	dR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dS
	bS = Fn10003(m, b+168)
	a = m.M
	if bS != 0 {
		goto O
	}
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
v:
	N = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aA)) | -2251799813685248
	goto l
k:
	cm = *(*float64)(unsafe.Add(a, uint32(B)))
	aA = cm
	goto v
P:
	D = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_ge(D, float64(0)) == 0 {
		goto ap
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		aA = D
		goto v
	}
ap:
	d1 = Fn9997(m, D)
	a = m.M
	N = d1
	goto l
Q:
	a6 = 9221120237041090560
	goto R
w:
	O = a7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aB)) | -2251799813685248
	goto n
m:
	cn = *(*float64)(unsafe.Add(a, uint32(C)))
	aB = cn
	goto w
S:
	E = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_ge(E, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		aB = E
		goto w
	}
aq:
	d4 = Fn9997(m, E)
	a = m.M
	O = d4
	goto n
T:
	ba = 9221120237041090560
	goto U
I:
	ai = int32(eb)
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	J = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = b + 844
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if al == 0 {
		goto x
	}
	if ak == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if b2 == ak {
		goto ar
	}
	K = 0
as:
	if K != 0 {
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+3388))
		co = *(*float64)(unsafe.Add(a, uint32(b)+3376))
		b4 = *(*int32)(unsafe.Add(a, uint32(b)+3372))
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+3368))
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+3364))
		P = K
		q = b5
		r = b6
		s = b4
		u = co
		t = b3
		Q = aj
		goto y
	}
	Fn66(m, J, aj)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	K = al
	goto as
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, e, o, g, h, am, p, an, ao, ap, aq, f, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var c, q, r, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, s, t, bl, bm, bn, u int32
	var bo, bp, bq, br, bs, bt, bu, bv int32
	var d, bw, bx, v, by, bz, bA, w, x, bB, bC, bD, bE, bF, bG, bH int64
	var bI, y, bJ, bK, bL, bM, bN, z, bO, bP, bQ, bR, bS, A, bT, bU int64
	var bV, bW, bX, B, bY, bZ, b0, b1, b2, C, b3, b4, b5, b6, b7, D int64
	var b8, b9, ca, cb, cc, E, cd, ce, cf, cg, ch, F, ci, cj, ck, cl int64
	var cm, G, cn, co, cp, cq, cr, H, cs, ct, cu, cv, cw, I, cx, cy int64
	var cz, cA, cB, J, cC, cD, cE, cF, cG, K, cH, cI, cJ, cK, cL, L int64
	var cM, cN, cO, cP, cQ, N, cR, cS, cT, cU, cV, O, i, cW, j, cX int64
	var cY, cZ, k, c0, c1, c2, l, c3, c4, c5, P, c6, c7, Q, c8, c9 int64
	var R, da, db, S, dc, dd, T, de, df, U, dg, dh, V, di, dj, W int64
	var dk, dl, X, dm, dn, Y, do, dp, Z, dq, dr, aa, ds, dt, ab, du int64
	var dv, ac, dw, dx, ad, dy, dz, ae, dA, dB, af, dC, dD, dE, dF, ag int64
	var ah, dG, dH, n, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, ai int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea float64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej float64
	aj = m.G0
	b = aj - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+1440)) < 131073 {
		goto b
	}
	Fn8678(m, b+1440)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	e = Fn10114(m, l1, 21)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bx
	o = 2
	Fn9120(m, b+1408, o)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	h = g + base.I32_trunc_sat_f64_u(dV)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(am)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if p != 0 {
		goto e
	}
	an = Fn10115(m, 428496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(an)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	by = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bA
	Fn9394(m, b+1072, b+1024, 2252256, b+1008)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = w
	x = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = w
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bE
	Fn9304(m, b+1072, b+992, b+976, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	ar = Fn10113(m, f+2583, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as == aq {
		goto g
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bI
	Fn9166(m, b+1424, b+944, 428520, b+928, 3678720, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn10113(m, f+2588, e)
	a = m.M
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(au)
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = y
	Fn9166(m, b+1072, b+912, 217608, b+896, 3678864, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bN
	aw = Fn10113(m, f+2585, e)
	a = m.M
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(aw)
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	Fn9166(m, b+1072, b+880, 101728, b+864, 3679152, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bS
	ay = Fn10113(m, f+2593, e)
	a = m.M
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(ay)
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	Fn9166(m, b+1072, b+848, 102768, b+832, 3679656, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bX
	aA = Fn10113(m, f+2596, e)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aA)
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	Fn9166(m, b+1072, b+816, 428592, b+800, 3679800, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b2
	aC = Fn10113(m, f+2591, 0)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(aC)
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	Fn9166(m, b+1072, b+784, 428640, b+768, 3679944, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b7
	aE = Fn10113(m, f+2592, 0)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(aE)
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	Fn9166(m, b+1072, b+752, 428672, b+736, 3680232, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cc
	aG = Fn10113(m, f+2587, e)
	a = m.M
	E = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aG)
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	Fn9166(m, b+1072, b+720, 217712, b+704, 3680448, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ch
	aI = Fn10113(m, f+2581, e)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aI)
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	Fn9166(m, b+1072, b+688, 428560, b+672, 3681024, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cm
	aK = Fn10113(m, f+2582, e)
	a = m.M
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aK)
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	Fn9166(m, b+1072, b+656, 428688, b+640, 3681240, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cr
	aM = Fn10113(m, f+2594, e)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(aM)
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	Fn9166(m, b+1072, b+624, 107000, b+608, 3681528, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cw
	aO = Fn10113(m, f+2586, e)
	a = m.M
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(aO)
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I
	Fn9166(m, b+1072, b+592, 217728, b+576, 3681744, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cB
	aQ = Fn10113(m, f+2595, e)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aQ)
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	Fn9166(m, b+1072, b+560, 107152, b+544, 3682032, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cG
	aS = Fn10113(m, f+2584, e)
	a = m.M
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aS)
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	Fn9166(m, b+1072, b+528, 107328, b+512, 3682248, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cL
	aU = Fn10113(m, f+2590, 0)
	a = m.M
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aU)
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	Fn9166(m, b+1072, b+496, 428656, b+480, 3682464, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cQ
	aW = Fn10113(m, f+2589, e)
	a = m.M
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aW)
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn9166(m, b+1072, b+464, 217832, b+448, 3682608, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	c = g + e
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(q)
	r = g + q
	O = int64(*(*uint8)(unsafe.Add(a, uint32(r)+576)))
	dW = *(*float64)(unsafe.Add(a, uint32(r)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = dW
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = O
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	Fn9881(m, b+1136, b+432, b+416)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cX
	if j == 0 {
		goto c
	}
	if j != 7 {
		goto h
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(dX) == 0 {
		goto c
	}
h:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cZ
	Fn10157(m, b+1072, b+400, 217592, 3682680)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c0
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = dY
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c2
	Fn10157(m, b+1072, b+384, 217608, 3682752)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c3
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = dZ
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c5
	Fn10157(m, b+1072, b+368, 101464, 3682824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	P = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = d0
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c7
	Fn10157(m, b+1072, b+352, 101728, 3682896)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = d1
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c9
	Fn10157(m, b+1072, b+336, 102768, 3682968)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	R = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = d2
	if uint32(base.I32_wrap_i64(R)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	Fn10157(m, b+1072, b+320, 103864, 3683040)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = d3
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	Fn10157(m, b+1072, b+304, 103888, 3683112)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	T = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = d4
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
	Fn10157(m, b+1072, b+288, 104176, 3683184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	U = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = d5
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dh
	Fn10157(m, b+1072, b+272, 104480, 3683256)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	V = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = d6
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dj
	Fn10157(m, b+1072, b+256, 104688, 3683328)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	W = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = d7
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	Fn10157(m, b+1072, b+240, 105264, 3683400)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = d8
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto s
	}
	Fn10056(m, e)
	a = m.M
s:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dn
	Fn10157(m, b+1072, b+224, 105288, 3683472)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(Y)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d9
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dp
	Fn10157(m, b+1072, b+208, 105616, 3683544)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = ea
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dr
	Fn10157(m, b+1072, b+192, 106976, 3683616)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = eb
	if uint32(base.I32_wrap_i64(aa)) < 3 {
		goto v
	}
	Fn10056(m, e)
	a = m.M
v:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dt
	Fn10157(m, b+1072, b+176, 217712, 3683688)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ec
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto w
	}
	Fn10056(m, e)
	a = m.M
w:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	Fn10157(m, b+1072, b+160, 217728, 3683760)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = ed
	if uint32(base.I32_wrap_i64(ac)) < 3 {
		goto x
	}
	Fn10056(m, e)
	a = m.M
x:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dx
	Fn10157(m, b+1072, b+144, 107328, 3683832)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = ee
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto y
	}
	Fn10056(m, e)
	a = m.M
y:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	Fn10157(m, b+1072, b+128, 217832, 3683904)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = ef
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto z
	}
	Fn10056(m, e)
	a = m.M
z:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dB
	Fn10157(m, b+1072, b+112, 111328, 3683976)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	af = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = eg
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto A
	}
	Fn10056(m, e)
	a = m.M
A:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	Fn10157(m, b+1104, b+96, 216696, 3684048)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dF
	Fn10157(m, b+1072, b+80, 103840, 3684120)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = eh
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto B
	}
	Fn10056(m, e)
	a = m.M
B:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ah == 0 {
		goto d
	}
	if ah != 7 {
		goto C
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.I32_trunc_sat_f64_u(ei) == 0 {
		goto d
	}
C:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	Fn10157(m, b+1072, b+64, 220568, 3684192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dI
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = ej
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto D
	}
	Fn10056(m, e)
	a = m.M
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dK
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	bl = Fn10113(m, t+2597, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if bm == s {
		goto E
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	Fn9166(m, b+1072, b+48, 428768, b+32, 3684264, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dQ
	u = 0
	bo = Fn10113(m, t+2598, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if bp == u {
		goto F
	}
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	Fn9166(m, b+1072, b+16, 428904, b, 3684336, 1)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
		m.G0 = b + 3488
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(p)
	goto f
F:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96968)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bi, b, bj, bk, e, d, bl, bm, bn, w, bo, Q, g, bp, bq, R int32
	var br, bs, S, h, bt, bu, T, bv, bw, bx, q, U, by, bz, bA, bB int32
	var bC, V, W, x, y, bD, bE, bF, X, z, f, Y, bG, bH, Z, bI int32
	var A, bJ, bK, bL, aa, ab, bM, bN, bO, bP, o, r, i, bQ, ac, ad int32
	var B, bR, bS, bT, ae, bU, bV, bW, bX, bY, af, C, bZ, b0, b1, ag int32
	var b2, b3, b4, ah, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var c, ai, cf, cg, ch, ci, cj, ck, aj, ak, cl, cm, cn, co, cp, al int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, am, an, cB, cC, cD int64
	var cE, cF, cG, cH, cI, ao, cJ, cK, ap, cL, D, E, cM, cN, cO, cP int64
	var aq, ar, cQ, as, p, at, au, av, aw, cR, cS, cT, cU, j, cV, cW int64
	var cX, cY, k, ax, ay, cZ, c0, c1, c2, c3, az, s, aA, c4, c5, c6 int64
	var c7, c8, c9, aB, aC, aD, da, aE, db, dc, dd, de, F, G, aF, df int64
	var dg, aG, aH, H, aI, t, l, I, aJ, aK, dh, di, dj, dk, aL, aM int64
	var dl, dm, dn, do, dp, dq, aN, aO, dr, ds, dt, du, aP, aQ, dv, aR int64
	var dw, dx, dy, J, aS, aT, n, dz, K, aU, dA, dB, L, aV, aW, dC int64
	var dD, dE, dF, aX, aY, dG, dH, dI, dJ, dK, dL, aZ, dM, dN, a0, a1 int64
	var a2, dO, dP, a3, a4, u, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, d7, v, d8, d9, a5, a6, ea, eb, a7 int64
	var a8, ec, ed, ee, ef int64
	var eg, eh, a9, ei, ba, ej, ek, bb, el, N, bc, em, en, eo, ep, eq float64
	var er, bd, be, es, et, eu, O, ev, ew, bf, ex, P, bg, bh float64
	bi = m.G0
	b = bi - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1632) {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bj-(b+1632)) < 131073 {
		goto o
	}
	Fn8678(m, b+1632)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
o:
	c = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1120)))
	eg = *(*float64)(unsafe.Add(a, uint32(d)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ai
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cf
	Fn10157(m, b+3680, b+1088, 487464, 5870904)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cg
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eh
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ci
	Fn10157(m, b+1584, b+1072, 482320, 5870976)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ck
	Fn10157(m, b+1568, b+1056, 861272, 5871048)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a9 = base.F64_convert_i32_u(l1)
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if base.B2i32(aj == 0) == 0 {
		goto x
	}
	ba = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ba
	w = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	ej = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
	Q = 3
	Fn9120(m, b+1520, Q)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	g = e + base.I32_trunc_sat_f64_u(ek)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bo)
	bp = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bp)
	bq = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bq)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ej
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	if R != 0 {
		goto z
	}
	br = Fn10115(m, 861360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(br)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ak
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cn
	Fn9394(m, b+3680, b+1040, 2568480, b+1024)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
A:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cp
	Fn10112(m, w, 0, b+1008)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+w))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 72
	bb = base.F64_convert_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bb
	S = 3
	Fn9120(m, b+1488, S)
	a = m.M
	el = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	h = e + base.I32_trunc_sat_f64_u(el)
	bt = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bt)
	bu = 18439
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bu)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4695645688397037568
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = bb
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if T != 0 {
		goto B
	}
	bv = Fn10115(m, 861400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bv)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	Fn9394(m, b+3680, b+992, 2568552, b+976)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
C:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cA
	Fn9876(m, b+3680, b+960, b+944, b+928, b+912)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = am
	N = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = base.I64_extend_i32_u(q)
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = N
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if an != 1 {
		goto D
	}
	if q != 1 {
		goto b
	}
	if base.F64_eq(bc, N) != 0 {
		goto c
	}
b:
	em = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = em
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto E
	}
	Fn10056(m, l1)
	a = m.M
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = a9
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	Fn10157(m, b+3680, b+832, 482320, 5871120)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = en
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cL
	Fn10157(m, b+3680, b+816, 861272, 5871192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = E
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cP
	Fn9870(m, b+1552, b+800, b+784, b+768)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = eo
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = uint8(aq)
	V = d + 13552
	W = d + 13544
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		x = W
		y = V
		goto p
	}
	Fn10056(m, l1)
	a = m.M
	x = W
	y = V
p:
	ep = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = ep
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	Fn6066(m, b+1456, b, b+752)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = as
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = p
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = p
	au = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p
	Fn9121(m, b+1440, b+736, b+720, b+704)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = av
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1464)))
	if aw == 72 {
		goto F
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cS
	Fn9115(m, b+1616, b+688)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	Fn10116(m, b+672)
	a = m.M
F:
	X = base.I32_trunc_sat_f64_u(eq)
	z = e + X
	f = 0
e:
	if aw != 72 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y <= f {
		goto f
	}
	if uint32(Y) <= uint32(f) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bG) <= uint32(f) {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bH+f<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = j
h:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aD
	da = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = da
	if base.I32_wrap_i64(aD) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(X)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	db = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = db
	Fn9424(m, b+3680, b+528, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dd
I:
	o = f + 1
	r = b + 1584
i:
	de = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = de
	F = *(*int64)(unsafe.Add(a, uint32(r)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = F
	O = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = O
	i = base.I32_wrap_i64(F)
	if uint32(i+-80) < 12 {
		I = G
		goto q
	}
	aF = 0
	if i == 72 {
		t = aF
		goto r
	}
	if i == 195 {
		t = aF
		goto r
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dg
	Fn9115(m, b+3680, b+512)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aG
	Fn10116(m, b+496)
	a = m.M
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	ac = base.I32_trunc_sat_f64_u(ev)
	H = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	aI = H & 4294967295
	if aI != 0 {
		goto s
	}
	if ac != 0 {
		goto s
	}
	t = H
r:
	if i != 72 {
		I = t
		goto q
	}
	ad = base.I32_trunc_sat_f64_u(O)
	B = e + ad
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if bR == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bS == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bT)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = l
k:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aQ
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dv
	if base.I32_wrap_i64(aQ) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ad)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dw
	Fn9424(m, b+1536, b+480, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
K:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dy
	J = t
t:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aS
	if i != 72 {
		goto L
	}
	af = base.I32_trunc_sat_f64_u(O)
	C = e + af
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bZ) < 2 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(b0) < 2 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+b1)+8))
	if n == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(n) {
		goto M
	}
	L = 1
	P = base.F64_reinterpret_i64(n)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = P
v:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dL
	ah = 0
	aZ = J
N:
	if aZ != 0 {
		goto O
	}
	if ah == 0 {
		goto P
	}
O:
	Fn10117(m)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dN
	Fn9116(m, b+3680, b+288)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if b6 == 5 {
		f = o
		goto e
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a0
	Fn8778(m, b+1152, b+272)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(a2+-1) {
		goto Q
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto l
	}
w:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d7
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = v
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn8889(m, b+3680, b+96, b+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	Fn6059(m, b+3680, l1, b+64, b+48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = a8
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(b))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	Fn8759(m, b+3680, b+32, b+16, b)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		f = o
		goto e
	}
a:
	return
x:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	ba = base.F64_convert_i32_u(base.B2i32(aj != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ei) != 0))
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(R)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(T)
	goto C
c:
	x = d + 13544
	y = d + 13552
	goto p
D:
	U = base.I32_wrap_i64(an)
	if U&-129 != 67 {
		goto R
	}
	if q&127 == 67 {
		goto S
	}
R:
	if U != q {
		goto b
	}
	if q != 4 {
		goto T
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cE
	by = Fn10146(m, b+896, b+880)
	a = m.M
	if by == 0 {
		goto c
	}
	goto b
T:
	if base.I32_trunc_sat_f64_u(bc) == base.I32_trunc_sat_f64_u(N) {
		goto c
	}
	goto b
S:
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cI
	bz = Fn10130(m, b+864, b+848)
	a = m.M
	if bz == 0 {
		goto b
	}
	goto c
g:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aC
	goto h
f:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if c1 != 0 {
		goto U
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.I32_trunc_sat_f64_u(es) == 0 {
		goto V
	}
U:
	Fn10117(m)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c3
	Fn9116(m, b+3680, b+624)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
V:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = az
	et = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = et
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = s
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aA
	eu = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aA
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c9
	Fn9933(m, b+3680, b+608, b+592, b+576, b+560, b+544)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 3696
	return
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cW
	Fn9207(m, b+3680, b+656)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cY
	er = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	A = e + base.I32_trunc_sat_f64_u(er)
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bJ) < 3 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bK) <= 2 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bL)+16))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
n:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(ay+-1) {
		goto X
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		o = f
		r = b + 1552
		goto i
	}
	goto f
H:
	if j&4398046511104 != 0 {
		Z = b + 3680
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
m:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ax
	goto n
W:
	if k&4398046511104 != 0 {
		aa = b + 1264
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
X:
	ab = b + 1552
	if ay == 0 {
		o = f
		r = ab
		goto i
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c0
	bM = Fn10003(m, b+640)
	a = m.M
	if bM == 0 {
		o = f
		r = ab
		goto i
	}
	goto f
j:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aP
	goto k
s:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dq
	Fn9207(m, b+3680, b+464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aN
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ds
	Fn9207(m, b+3680, b+448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = du
	ah = base.B2i32(aI == 0) | base.B2i32(ac != 0)
	aZ = H
	goto N
q:
	if i&-129 != 67 {
		goto Y
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	Fn9060(m, b+3680, b+400, b+384)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dk
	J = I
	goto t
J:
	if l&4398046511104 != 0 {
		ae = b + 3680
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
Y:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aM
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	Fn9878(m, b+3680, b+432, b+416)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = do
	J = I
	goto t
L:
	if i&-129 != 67 {
		goto Z
	}
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aW
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn9060(m, b+3680, b+336, b+320)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dF
	goto v
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(af)
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dA
	Fn9424(m, b+3680, b+304, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	ex = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	L = dB
	P = ex
	goto u
M:
	if n&4398046511104 == 0 {
		goto aa
	}
	ag = b + 3680
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	ew = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	K = dz
	bf = ew
ab:
	if base.I32_wrap_i64(K) != 0 {
		L = K
		P = bf
		goto u
	}
	goto d
aa:
	K = int64(uint64(n)>>43) & 255
	bf = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto ab
Z:
	aX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aY
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	Fn9878(m, b+3680, b+368, b+352)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dJ
	goto v
l:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	Fn10157(m, b+1504, b+240, 3128, 5873136)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dT
	Fn8889(m, b+1392, b+224, b+208)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dX
	Fn6059(m, b+1376, l1, b+192, b+176)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d5
	Fn9876(m, b+3680, b+160, b+144, b+128, b+112)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	f = o
	goto e
Q:
	if a2 == 0 {
		goto w
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dP
	b7 = Fn10003(m, b+256)
	a = m.M
	if b7 == 0 {
		goto w
	}
	goto l
	goto l
}
func Fn7316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	a := m.M
	var ak, b, al, am, an, o, x, f, ao, y, i, ap, aq, ar, as, at int32
	var au, av, aw, z, j, ax, ay, az, A, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, B, k, aJ, aK, aL, C, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var p, r, D, aU, E, u, aV, aW, aX, aY, aZ, a0, a1, a2, q, s int32
	var F, a3, a4, a5, a6, a7, d, t, G, H, a8, a9 int32
	var c, I, ba, bb, J, bc, bd, K, L, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, N, l, bw, bx, by int64
	var bz, O, P, bA, Q, bB, bC, bD, R, bE, bF, S, T, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, n int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, U, V, cg, W, ch, ci, cj, ck, cl, v, w, cm, cn, co int64
	var cp, X, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, Y, cA, Z, aa int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, ab, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, ac, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, ad, dj int64
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, g, ae, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, af, ag, e, ah, ew, h, ex, ey, ez, eA, ai, aj, eB, eC, eD float64
	var eE, eF, eG, eH, eI, eJ, eK float64
	_, _ = ap, aE
	ak = m.G0
	b = ak - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(al-(b+1584)) < 131073 {
		goto k
	}
	Fn8678(m, b+1584)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
k:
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
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if I == c {
		goto l
	}
	if I != 7 {
		goto D
	}
	ev = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ev) == 0 {
		goto l
	}
D:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bb
	Fn10157(m, b+3648, b+1200, 438912, 3760008)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = J
	af = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = af
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	x = base.I32_trunc_sat_f64_u(af)
	f = o + x
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ag = base.F64_convert_i32_u(x)
	i = base.I32_wrap_i64(J)
	ap = base.B2i32(i&-129 != 67)
	e = float64(0)
E:
	if i == 72 {
		goto F
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bd
	Fn9872(m, b+3648, b+1184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	K = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = ah
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = L
	if K != L {
		goto G
	}
	if base.F64_lt(e, ah) != 0 {
		goto m
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto H
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
I:
	m.G0 = b + 3664
	return
a:
	return
l:
	Fn10017(m, 42, 96968)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if R == 0 {
		goto o
	}
	if R != 7 {
		goto J
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(ew) == 0 {
		goto o
	}
J:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bF
	Fn10157(m, b+3648, b+1024, 97256, 3760080)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = S
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	Fn10157(m, b+1472, b+1008, 438928, 3760152)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	h = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = h
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bN
	aE = base.B2i32(i != 72)
	if i != 72 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aF)
L:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if bS != 1 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if bT != 1 {
		goto p
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.F64_lt(ex, ey) != 0 {
		goto q
	}
b:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dv
	eH = *(*float64)(unsafe.Add(a, uint32(l11)))
	dw = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dy
	Fn10157(m, b+1376, b+480, 222232, 3761232)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if dw != 1 {
		goto r
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if dz != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_add(eH, eI)
M:
	eJ = *(*float64)(unsafe.Add(a, uint32(l12)))
	dE = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	Fn10157(m, b+1344, b+432, 222240, 3761304)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if dE != 1 {
		goto s
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if dH != 1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_add(eJ, eK)
t:
	d = Fn10049(m, ao, 72)
	a = m.M
	t = o + d
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 11
	G = 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d + G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dN
	Fn10109(m, d, H, b+384)
	a = m.M
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dP
	Fn10109(m, d, 1, b+368)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	Fn10109(m, d, 2, b+352)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	Fn10109(m, d, 3, b+336)
	a = m.M
	dU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	Fn10109(m, d, 4, b+320)
	a = m.M
	dW = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dX
	Fn10109(m, d, 5, b+304)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dZ
	Fn10109(m, d, 6, b+288)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d1
	Fn10109(m, d, 7, b+272)
	a = m.M
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d3
	Fn10109(m, d, 8, b+256)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d5
	Fn10109(m, d, 9, b+240)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn10109(m, d, 10, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 11
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	Fn7317(m, b+3648, l1, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+G, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e = h
	goto E
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto u
	}
	j = base.I32_trunc_sat_f64_u(e)
O:
	if 2147483646 < uint32(j) {
		goto v
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ax) <= uint32(j) {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ay) <= uint32(j) {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int64)(unsafe.Add(a, uint32(o+az+j<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = l
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = P
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bA
	if base.I32_wrap_i64(P) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ag
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bB
	Fn9424(m, b+1520, b+1040, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
Q:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bD
	goto d
F:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(e, base.F64_convert_i32_u(av)) != 0 {
		goto N
	}
	goto n
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = e
	if i&-129 != 67 {
		goto R
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bl
	Fn9060(m, b+3648, b+1104, b+1088)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bn
	goto d
G:
	be = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bh
	ar = Fn10149(m, b+1168, b+1152)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != -1 {
		goto n
	}
	goto m
R:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = br
	Fn9878(m, b+3648, b+1136, b+1120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bt
	goto d
H:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto I
u:
	if base.F64_gt(e, float64(0)) != 0 {
		goto S
	}
	z = 0
T:
	j = z
	goto O
S:
	z = -1
	goto T
h:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = O
	goto i
v:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bz
	Fn9878(m, b+1536, b+1072, b+1056)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
P:
	if l&4398046511104 != 0 {
		A = b + 3648
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
e:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	Fn10157(m, b+3648, b+832, 438928, 3760224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = v
	cm = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = w
	Fn10157(m, b+3648, b+816, 222232, 3760296)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = X
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if cr != 1 {
		goto w
	}
	if X != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_add(ez, eA)
U:
	p = Fn10049(m, y, 72)
	a = m.M
	r = o + p
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	cw = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	Fn10109(m, p, D, b+768)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	Fn10109(m, p, 1, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(p)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	Fn8762(m, b+1456, b+736)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l13)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if aa != 1 {
		goto V
	}
	if Z != 1 {
		goto c
	}
	if base.F64_eq(aj, ai) != 0 {
		goto f
	}
c:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if cJ != 1 {
		goto x
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if cK != 1 {
		goto x
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	eC = *(*float64)(unsafe.Add(a, uint32(l13)))
	if base.F64_lt(eB, eC) != 0 {
		goto y
	}
	goto b
g:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = V
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cg
	if base.I32_wrap_i64(V) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ag
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = W
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ch
	Fn9424(m, b+1408, b+848, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
W:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cj
	goto e
j:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = U
	goto g
o:
	Fn10017(m, 42, 96968)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bP
	Fn9872(m, b+3648, b+992)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bR
	goto L
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = h
	if i != 72 {
		goto X
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto z
	}
	k = base.I32_trunc_sat_f64_u(h)
Y:
	if 2147483646 < uint32(k) {
		goto A
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aJ) <= uint32(k) {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aK) <= uint32(k) {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int64)(unsafe.Add(a, uint32(o+aL+k<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = n
	goto g
p:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bX
	aH = Fn10149(m, b+976, b+960)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != -1 {
		goto b
	}
	goto q
X:
	if i&-129 != 67 {
		goto aa
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	Fn9060(m, b+3648, b+912, b+896)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b9
	goto e
z:
	if base.F64_gt(h, float64(0)) != 0 {
		goto ab
	}
	B = 0
ac:
	k = B
	goto Y
ab:
	B = -1
	goto ac
A:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b1
	Fn9878(m, b+3648, b+880, b+864)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b3
	goto e
Z:
	if n&4398046511104 != 0 {
		C = b + 3648
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
aa:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cd
	Fn9878(m, b+3648, b+944, b+928)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cf
	goto e
w:
	cs = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	Fn9558(m, b+1392, b+800, b+784)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto U
f:
	c1 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c6
	Fn10157(m, b+3648, b+656, 222240, 3760368)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ac
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if c8 != 1 {
		goto B
	}
	if ac != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_add(eF, eG)
ad:
	q = Fn10049(m, y, 72)
	a = m.M
	s = o + q
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = q + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	df = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dg
	Fn10109(m, q, F, b+608)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = di
	Fn10109(m, q, 1, b+592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(q)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dj
	Fn8762(m, b+1440, b+576)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
V:
	E = base.I32_wrap_i64(Z)
	u = base.I32_wrap_i64(aa)
	if u&-129 != 67 {
		goto ae
	}
	if E&-129 == 67 {
		goto af
	}
ae:
	if u != E {
		goto c
	}
	if u != 4 {
		goto ag
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cE
	aV = Fn10146(m, b+720, b+704)
	a = m.M
	if aV == 0 {
		goto f
	}
	goto c
ag:
	if base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(ai) {
		goto f
	}
	goto c
af:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cI
	aW = Fn10130(m, b+688, b+672)
	a = m.M
	if aW == 0 {
		goto c
	}
	goto f
y:
	cP = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cS
	Fn10157(m, b+3648, b+528, 222240, 3760440)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if cU != 1 {
		goto C
	}
	if ab != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_add(eD, eE)
	goto b
x:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cO
	aX = Fn10149(m, b+560, b+544)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != -1 {
		goto b
	}
	goto y
C:
	cV = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cY
	Fn9558(m, b+3648, b+512, b+496)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c0
	goto b
B:
	c9 = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	Fn9558(m, b+3648, b+640, b+624)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = de
	goto ad
r:
	dA = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	Fn9558(m, b+1360, b+464, b+448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto M
s:
	dI = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	Fn9558(m, b+1328, b+416, b+400)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn8820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, cL, b, e, cM, al, aX, q, d, am, an, j, f, aY, cN, cO int32
	var aZ, cP, cQ, cR, cS, a0, cT, cU, cV, a1, a2, h, cW, cX, cY, a3 int32
	var cZ, a4, a5, c0, a6, a7, a8, a9, ba, bb, bc, c, c1, c2, k, bd int32
	var ao, c3, c4, c5, c6, c7, c8, c9, l, be, ap, da, db, dc, dd, de int32
	var aa, bf, ab, df, J, r, aq, dg, dh, di, bg, dj, u, n, bh, ar int32
	var dk, dl, dm, dn, o, bi, as, do, dp, dq, dr, K, at, bj, bk, bl int32
	var bm, v, bn, bo, bp, ds, bq, S, w, br, L, dt, du, dv, bs, dw int32
	var bt, bu, bv, bw, ac, bx, dx, ad, by, au, dy, bz, bA, N, ae, av int32
	var aw, ax, bB, bC, dz, dA, ay, bD, dB int32
	var i, bE, dC, bF, bG, dD, dE, dF, dG, x, dH, dI, y, bH, bI, dJ int64
	var dK, dL, dM, dN, bJ, z, bK, dO, dP, bL, dQ, dR, dS, bM, dT, dU int64
	var dV, dW, az, bN, af, bO, T, bP, bQ, bR, A, bS, bT, dX, dY, dZ int64
	var bU, d0, d1, bV, bW, ag, bX, U, bY, bZ, b0, B, b1, b2, d2, d3 int64
	var d4, b3, d5, d6, b4, b5, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var C, eh, ei, ej, ek, el, em, b6, en, eo, b7, D, b8, b9, ca, cb int64
	var cc, cd, E, ce, cf, cg, ch, ci, cj, ep, eq, ck, aA, F, cl, er int64
	var es, et, eu, ev, cm, ew, ex, cn, co, ey, ez, eA, eB, eC, eD, eE int64
	var eF, cp, eG int64
	var eH, eI, g, cq, cr, O, cs, eJ, ah, ct, aB, cu, aC, G, cv, aD float64
	var cw, aE, H, eK, eL, cx, cy, cz, s, V, cA, P, eM, eN, aF, eO float64
	var eP, aG, aH, W, aI, aJ, t, X, cB, cC, Q, p, cD, aK, cE, cF float64
	var aL, I, aM, Y, ai, aj, Z, cG, aN, R, aO, cH, ak, aP, cI, cJ float64
	var aQ, aR, aS, aT, cK, aU, aV float64
	aW = 0
	i = 0
	cL = m.G0
	b = cL - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	e = Fn10106(m, aW, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(e)
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bE
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dC
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bF
	bG = bE & 4294967295
	if bG == bF {
		al = aW
		goto F
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dE
	Fn9115(m, b+992, b+640)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dG
	Fn10116(m, b+624)
	a = m.M
	eH = *(*float64)(unsafe.Add(a, uint32(b)+992))
	al = base.I32_trunc_sat_f64_u(eH)
F:
	aX = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = q + e
	am = q + al
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	an = q + base.I32_trunc_sat_f64_u(eI)
	g = float64(0)
	j = aX
	f = aX
m:
	if bG != 72 {
		goto G
	}
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	if aY <= f {
		goto n
	}
	if uint32(aY) <= uint32(f) {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(cN) <= uint32(f) {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	x = *(*int64)(unsafe.Add(a, uint32(q+cO+f<<3)))
	if x == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(x) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = x
p:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eq
	K = f + 1
q:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ck
	aA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aA
	if base.I32_wrap_i64(aA) != 1 {
		goto I
	}
	at = 4
	p = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(p, p) != 0 {
		v = at
		goto c
	}
	if base.F64_ne(p, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto J
	}
	if j == 3 {
		v = at
		goto c
	}
	bj = 4
	if j == bj {
		goto K
	}
	bk = 2
L:
	v = bk
c:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	cD = float64(0)
	if base.F64_eq(p, cD) != 0 {
		goto M
	}
	aK = cD
N:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aK
	if base.F64_ne(p, float64(0)) != 0 {
		I = aK
		goto O
	}
	cE = float64(1)
	cF = float64(0)
	if base.F64_lt(base.F64_div(cE, p), cF) != 0 {
		goto P
	}
	aL = cF
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aL
	I = aL
O:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bp = base.I32_trunc_sat_f64_s(I)
R:
	if bp|base.B2i32(1 < v) != 0 {
		j = v
		f = K
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if ds != 0 {
		goto S
	}
	N = 0
	aU = g
	aV = p
T:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	av = ae + e
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(aw) <= uint32(N) {
		ay = ae
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(ax) <= uint32(N) {
		ay = ae
		goto y
	}
	if uint32(aw) < uint32(ax) {
		goto U
	}
	bB = ax
V:
	bC = (bB - N) << 3
	if bC == 0 {
		goto W
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	base.MemoryFill(m, ae+dz+N<<3, int32(0), bC)
W:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = dA
y:
	*(*int32)(unsafe.Add(a, uint32(ay+e))) = N
	bD = 1
	if base.F64_eq(aV, float64(0)) != 0 {
		g = aU
		j = bD
		f = K
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aV
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	eG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = eG
	Fn10120(m, b+1040, e, b)
	a = m.M
	g = aU
	j = bD
	f = K
	goto m
a:
	return
I:
	Fn10017(m, 42, 56504)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cj
	goto p
n:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dL != 0 {
		goto X
	}
	if al == 0 {
		goto Y
	}
X:
	Fn10117(m)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dN
	Fn9116(m, b+1040, b+576)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
Y:
	switch j {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	O = base.F64_add(base.F64_convert_i32_u(cV), float64(-1))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto z
	}
	h = base.I32_trunc_sat_f64_s(O)
ad:
	cs = float64(0)
	if base.F64_eq(g, cs) != 0 {
		J = h
		W = cs
		goto g
	}
	if h < 0 {
		ah = float64(0)
		goto ae
	}
	if h == 2147483647 {
		goto af
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cW) <= uint32(h) {
		goto ag
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(h) < uint32(cX) {
		goto ah
	}
ag:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bJ
h:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dP
ai:
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ah = eJ
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = g
	ct = float64(0)
	a4 = base.F64_gt(g, ct)
	if a4 != 0 {
		goto aj
	}
	aB = ct
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aB
	if a4 == 0 {
		G = aB
		goto al
	}
	cu = float64(0)
	if base.F64_gt(ah, cu) != 0 {
		goto am
	}
	aC = cu
an:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aC
	G = aC
al:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	cv = float64(0)
	a5 = base.F64_lt(g, cv)
	if a5 != 0 {
		goto ao
	}
	aD = cv
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aD
	if a5 == 0 {
		H = aD
		goto aq
	}
	cw = float64(0)
	if base.F64_lt(ah, cw) != 0 {
		goto ar
	}
	aE = cw
as:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aE
	H = aE
aq:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bM != 1 {
		goto at
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cx = eK
au:
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto A
	}
	a8 = base.I32_trunc_sat_f64_s(G)
av:
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bb = base.I32_trunc_sat_f64_s(H)
aw:
	if a8|base.F64_gt(base.F64_abs(cx), float64(1))|bb == 0 {
		goto ax
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
b:
	m.G0 = b + 1056
	return
G:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dI
	Fn9207(m, b+944, b+608)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(cQ) < 3 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(cR) <= 2 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)+4))
	y = *(*int64)(unsafe.Add(a, uint32(q+cS)+16))
	if y == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(y) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(bI+-1) {
		goto aA
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) != 1 {
		K = f
		goto q
	}
	goto n
H:
	if x&4398046511104 != 0 {
		aZ = b + 1040
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto p
r:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bH
	goto s
az:
	if y&4398046511104 != 0 {
		a0 = b + 912
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto s
aA:
	if bI == 0 {
		K = f
		goto q
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dK
	cT = Fn10003(m, b+592)
	a = m.M
	if cT == 0 {
		K = f
		goto q
	}
	goto n
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
Z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	goto b
z:
	if base.F64_lt(O, float64(0)) != 0 {
		goto aB
	}
	a1 = 2147483647
aC:
	if base.F64_ne(O, O) != 0 {
		goto aD
	}
	a2 = a1
aE:
	h = a2
	goto ad
aB:
	a1 = -2147483648
	goto aC
aD:
	a2 = 0
	goto aE
g:
	if 0 <= J {
		goto aF
	}
	Q = W
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
af:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(h)
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	dS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dS
	Fn9290(m, b+1008, b+560, b+544)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto ai
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int64)(unsafe.Add(a, uint32(q+cY+h<<3)))
	if z == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bK
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bK
		goto h
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
		goto h
	}
	if z&4398046511104 != 0 {
		a3 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto h
aj:
	aB = float64(1)
	goto ak
am:
	aC = float64(1)
	goto an
ao:
	aD = float64(1)
	goto ap
ar:
	aE = float64(1)
	goto as
at:
	if base.I32_wrap_i64(bM) != 1 {
		goto aG
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dU
aH:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cx = eL
	goto au
aG:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dW
	Fn9062(m, b+1040, b+528)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aH
A:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aI
	}
	a6 = 2147483647
aJ:
	if base.F64_ne(G, G) != 0 {
		goto aK
	}
	a7 = a6
aL:
	a8 = a7
	goto av
aI:
	a6 = -2147483648
	goto aJ
aK:
	a7 = 0
	goto aL
B:
	if base.F64_lt(H, float64(0)) != 0 {
		goto aM
	}
	a9 = 2147483647
aN:
	if base.F64_ne(H, H) != 0 {
		goto aO
	}
	ba = a9
aP:
	bb = ba
	goto aw
aM:
	a9 = -2147483648
	goto aN
aO:
	ba = 0
	goto aP
ax:
	bc = -2147483648
	if h == bc {
		goto aQ
	}
	c = h + -1
aR:
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = g
	cy = base.F64_mul(g, float64(8.98846567431158e+307))
	cz = base.F64_mul(ah, float64(0.5))
	s = base.F64_add(cy, cz)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = s
	V = base.F64_add(s, s)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = V
	cA = base.F64_sub(cz, base.F64_sub(s, cy))
	P = base.F64_add(cA, cA)
	if base.F64_ne(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = s
	if base.F64_gt(s, float64(0)) == 0 {
		goto aT
	}
	bN = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	bO = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn9473(m, b+1040, b+224, b+208)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(s, eM) != 0 {
		goto i
	}
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = T
	bP = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = T
	bQ = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = P
	Fn9473(m, b+1040, b+192, b+176)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(P, base.F64_neg(eN)) != 0 {
		goto i
	}
	if c < 0 {
		goto i
	}
	aF = base.F64_convert_i32_u(c)
	if base.F64_ne(aF, aF) != 0 {
		goto aU
	}
	k = b + 976
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bd + e
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(c3) <= uint32(c) {
		goto aV
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(c) < uint32(c4) {
		goto aW
	}
aV:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(k))) = bR
e:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d1
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	c7 = Fn10148(m, b+128, b+112)
	a = m.M
	if c7 != -1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405311
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aQ:
	c = bc
	goto aR
aS:
	if base.F64_ne(P, float64(0)) != 0 {
		goto aX
	}
	J = c
	W = V
	goto g
aT:
	bW = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	bX = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	Fn9473(m, b+1040, b+352, b+336)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(s, base.F64_neg(eO)) != 0 {
		goto j
	}
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	bY = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	bZ = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = P
	Fn9473(m, b+1040, b+320, b+304)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(P, eP) != 0 {
		goto j
	}
	if c < 0 {
		goto j
	}
	aG = base.F64_convert_i32_u(c)
	if base.F64_ne(aG, aG) != 0 {
		goto aY
	}
	l = b + 976
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = be + e
	da = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(da) <= uint32(c) {
		goto aZ
	}
	db = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(c) < uint32(db) {
		goto a0
	}
aZ:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(l))) = b0
f:
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d6
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b3
	de = Fn10148(m, b+256, b+240)
	a = m.M
	if de != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370497
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aF
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bT
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dZ
	Fn9290(m, b+976, b+160, b+144)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto e
aW:
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	A = *(*int64)(unsafe.Add(a, uint32(bd+c5+c<<3)))
	if A == 0 {
		bS = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = bS
		*(*int64)(unsafe.Add(a, uint32(k))) = bS
		goto e
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = A
		goto e
	}
	if A&4398046511104 != 0 {
		Fn9998(m, k, A)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aG
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b2
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d4
	Fn9290(m, b+976, b+288, b+272)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto f
a0:
	dc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	B = *(*int64)(unsafe.Add(a, uint32(be+dc+c<<3)))
	if B == 0 {
		b1 = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = b1
		*(*int64)(unsafe.Add(a, uint32(l))) = b1
		goto f
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = B
		goto f
	}
	if B&4398046511104 != 0 {
		Fn9998(m, l, B)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto f
aX:
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b5
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = P
	aa = c + 1
	aH = base.F64_convert_i32_s(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aH
	if -2 < c {
		ab = aa
		goto a1
	}
	if base.F64_gt(aH, float64(0)) != 0 {
		goto a2
	}
	bf = 0
a3:
	ab = bf
a1:
	if 2147483646 < uint32(ab) {
		goto C
	}
	if base.F64_ne(aH, base.F64_convert_i32_u(ab)) != 0 {
		goto C
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d8
	Fn10112(m, e, ab, b+464)
	a = m.M
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ea
	J = aa
	W = V
	goto g
a2:
	bf = -1
	goto a3
C:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	Fn9292(m, b+976, b+512, b+496, b+480)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	J = aa
	W = V
	goto g
aF:
	r = J
	aq = q + J<<3
	aI = W
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(r)
	if 2147483646 < uint32(r) {
		goto a5
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(dg) <= uint32(r) {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dh) <= uint32(r) {
		goto t
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aq+di)))
	if C == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(C) {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
u:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eo
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aJ
	u = r + -1
	t = base.F64_add(aI, aJ)
	X = base.F64_sub(aJ, base.F64_sub(t, aI))
	if r == 0 {
		goto a8
	}
	if base.F64_eq(X, float64(0)) != 0 {
		r = u
		aq = aq + -8
		aI = t
		goto a4
	}
a8:
	if r+0 < 1 {
		Q = t
		goto d
	}
	if base.F64_lt(X, float64(0)) == 0 {
		goto a9
	}
	n = b + 1040
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bh + e
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(dk) <= uint32(u) {
		goto ba
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(u) < uint32(dl) {
		goto bb
	}
ba:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(n))) = b7
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ca
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cb
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b9
	dn = Fn10148(m, b+416, b+400)
	a = m.M
	if dn == -1 {
		goto bc
	}
a9:
	if base.F64_gt(X, float64(0)) == 0 {
		Q = t
		goto d
	}
	o = b + 1040
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bi + e
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(do) <= uint32(u) {
		goto bd
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(u) < uint32(dp) {
		goto be
	}
bd:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(o))) = cd
l:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cg
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cf
	dr = Fn10148(m, b+384, b+368)
	a = m.M
	if dr != 1 {
		Q = t
		goto d
	}
bc:
	cB = base.F64_add(X, X)
	cC = base.F64_add(t, cB)
	if base.F64_ne(cB, base.F64_sub(cC, t)) != 0 {
		Q = t
		goto d
	}
	Q = cC
	goto d
t:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b6
	goto u
a5:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ek
	Fn9290(m, b+1040, b+448, b+432)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = em
	goto a7
a6:
	if C&4398046511104 != 0 {
		bg = b + 1040
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto u
bb:
	dm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	D = *(*int64)(unsafe.Add(a, uint32(bh+dm+u<<3)))
	if D == 0 {
		b8 = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = b8
		*(*int64)(unsafe.Add(a, uint32(n))) = b8
		goto k
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = D
		goto k
	}
	if D&4398046511104 != 0 {
		Fn9998(m, n, D)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto k
be:
	dq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = *(*int64)(unsafe.Add(a, uint32(bi+dq+u<<3)))
	if E == 0 {
		ce = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = ce
		*(*int64)(unsafe.Add(a, uint32(o))) = ce
		goto l
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = E
		goto l
	}
	if E&4398046511104 != 0 {
		Fn9998(m, o, E)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto l
J:
	if base.F64_eq(p, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bf
	}
	v = j
	goto c
K:
	bk = bj
	goto L
bf:
	if j == 2 {
		v = at
		goto c
	}
	bl = 4
	if j == bl {
		goto bg
	}
	bm = 3
bh:
	v = bm
	goto c
bg:
	bm = bl
	goto bh
M:
	aK = float64(1)
	goto N
P:
	aL = cE
	goto Q
x:
	if base.F64_lt(I, float64(0)) != 0 {
		goto bi
	}
	bn = 2147483647
bj:
	if base.F64_ne(I, I) != 0 {
		goto bk
	}
	bo = bn
bl:
	bp = bo
	goto R
bi:
	bn = -2147483648
	goto bj
bk:
	bo = 0
	goto bl
S:
	bq = 0
	S = bq
	aM = g
	w = bq
	Y = p
	ai = float64(0)
bm:
	if -1 < S {
		L = S
		goto bn
	}
	if base.F64_gt(ai, float64(0)) != 0 {
		goto bo
	}
	br = 0
bp:
	L = br
bn:
	if 2147483646 < uint32(L) {
		goto D
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(L)) != 0 {
		goto D
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(dt) <= uint32(L) {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(du) <= uint32(L) {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int64)(unsafe.Add(a, uint32(q+dv+L<<3)))
	if F == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(F) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
w:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ex
br:
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cn
	aj = *(*float64)(unsafe.Add(a, uint32(b)+944))
	Z = base.F64_add(Y, aj)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = Z
	cG = base.F64_abs(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cG
	bt = base.F64_lt(cG, base.F64_abs(aj))
	if bt != 0 {
		goto bs
	}
	aN = Y
bt:
	if bt != 0 {
		goto bu
	}
	R = aj
bv:
	if base.F64_eq(base.F64_abs(Z), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bw
	}
	aQ = aM
	aR = Z
	aS = base.F64_sub(R, base.F64_sub(Z, aN))
bx:
	if base.F64_eq(aS, float64(0)) != 0 {
		ad = w
		goto by
	}
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aS
	aT = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aT
	bv = w + 1
	if -1 < w {
		ac = w
		goto bz
	}
	if base.F64_gt(aT, float64(0)) != 0 {
		goto bA
	}
	bw = 0
bB:
	ac = bw
bz:
	if bv < w {
		goto bC
	}
	bx = bv
bD:
	if 2147483646 < uint32(ac) {
		goto E
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(ac)) != 0 {
		goto E
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ez
	Fn10112(m, e, ac, b+16)
	a = m.M
bE:
	ad = bx
by:
	by = S + 1
	if by < S {
		goto bF
	}
	au = by
bG:
	cK = base.F64_convert_i32_s(au)
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(cK, base.F64_convert_i32_u(dy)) != 0 {
		S = au
		aM = aQ
		w = ad
		Y = aR
		ai = cK
		goto bm
	}
	bz = 0
	if bz < ad {
		goto bH
	}
	bA = bz
bI:
	N = bA
	aU = aQ
	aV = aR
	goto T
bo:
	br = -1
	goto bp
v:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cm
	goto w
D:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ai
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cl
	er = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	et = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = et
	Fn9290(m, b+1040, b+96, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ev
	goto br
bq:
	if F&4398046511104 != 0 {
		bs = b + 1040
		*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto w
bs:
	aN = aj
	goto bt
bu:
	R = Y
	goto bv
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	if base.F64_lt(Z, float64(0)) != 0 {
		goto bJ
	}
	aO = float64(1)
bK:
	cH = base.F64_mul(aO, float64(-8.98846567431158e+307))
	ak = base.F64_add(cH, base.F64_add(cH, aN))
	bu = base.F64_lt(base.F64_abs(ak), base.F64_abs(R))
	if bu != 0 {
		goto bL
	}
	aP = R
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aP
	cI = base.F64_add(R, ak)
	if bu != 0 {
		goto bN
	}
	cJ = ak
bO:
	aQ = base.F64_add(aM, aO)
	aR = cI
	aS = base.F64_sub(aP, base.F64_sub(cI, cJ))
	goto bx
bJ:
	aO = float64(-1)
	goto bK
bL:
	aP = ak
	goto bM
bN:
	cJ = R
	goto bO
bA:
	bw = -1
	goto bB
bC:
	bx = 2147483647
	goto bD
E:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	Fn9292(m, b+1040, b+64, b+48, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto bE
bF:
	au = 2147483647
	goto bG
bH:
	bA = ad
	goto bI
U:
	bB = aw
	goto V
}
func Fn9107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, bh, do, dp, dq, dr, aC, ds, dt, aD, du, dv, dw, dx, aE, o int64
	var bi, dy, dz, dA, dB, x, dC, dD, bj, bk, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, aF, p, bl, dN, dO, dP, dQ, dR, dS, y, dT, dU, bm int64
	var bn, dV, dW, dX, dY, dZ, d0, d1, bo, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, bp, ee, ef, eg, eh, ei, bq, br, ej, ek, el int64
	var em, bs, en, eo, ep, eq, er, q, bt, es, et, eu, ev, ew, bu, ex int64
	var ey, aa, ez, bv, eA, eB, eC, eD, eE, bw, eF, eG, eH, eI, eJ, aG int64
	var eK, bx, eL, eM, eN, eO, eP, eQ, eR, eS, by, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, bz, e5, e6, e7, e8, e9, bA int64
	var fa, b, fb, h, c, E, fc, fd, fe, ff, fg, bB, fh, e, f, fi int32
	var bC, bD, bE, aH, bF, bG, F, bH, fj, bI, fk, fl, fm, r, fn, fo int32
	var fp, ab, ac, aI, aJ, aK, bJ, bK, fq, fr, aL, G, bL, n, aM, fs int32
	var ft, fu, fv, bM, bN, bO, fw, bP, ad, fx, ae, af, bQ, H, bR, bS int32
	var I, bT, aN, fy, bU, aO, J, bV, bW, bX, fz, fA, fB, bY, K, bZ int32
	var L, b0, aP, i, fC, fD, fE, fF, b1, b2, b3, fG, b4, ag, fH, ah int32
	var ai, b5, N, b6, b7, O, b8, aQ, fI, b9, aR, P, ca, cb, cc, fJ int32
	var fK, fL, s, aS, fM, cd, aj, fN, fO, fP, ce, ak, cf, cg, fQ, fR int32
	var fS, ch, fT, ci, al, fU, am, an, cj, Q, ck, cl, R, cm, aT, fV int32
	var cn, aU, S, co, cp, aV, fW, cq, cr, fX, cs, j, fY, fZ, f0, aW int32
	var ct, f1, f2, f3, cu, cv, aX, cw, cx, k, cy, cz, cA, T, cB, g int32
	var cC, z, f4, f5, f6, f7, cD, f8, cE, ao, cF, cG, f9, cH, ap, ga int32
	var aq, ar, cI, U, cJ, cK, V, cL, aY, gb, cM, aZ, W, cN, cO, cP int32
	var gc, gd, ge, gf, t, a0, gg, cQ, as, gh, gi, gj, cR, at, cS, cT int32
	var gk, gl, gm, cU, gn, cV, au, gp, av, aw, cW, X, cX, cY, Y, cZ int32
	var a1, gq, c0, a2, Z, c1, c2, a3, gr, c3, c4, gs, c5, a4, gt, gu int32
	var gv, gw, gx, gy, gz int32
	var gA, gB, gC, A, a5, c6, c7, a6, d, c8, c9, gD, gE, da, a7, a8 float64
	var gF, B, gG, ax, db, gH, gI, a9, gJ, C, gK, ay, dc, ba, gL, gM float64
	var gN, u, dd, gO, gP, az, de, bb, df, gQ, gR, gS, D, bc, dg, dh float64
	var l, gT, bd, di, dj, gU, aA, be, dk, bf, gV, gW, gX, v, dl, gY float64
	var gZ, aB, dm, bg, dn float64
	w = 0
	fa = m.G0
	b = fa - 992
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w
	fb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fb != 0 {
		goto ab
	}
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(l3))) = bh
ab:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h+-92) <= 4294967283 {
		goto ac
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	gA = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = c + base.I32_trunc_sat_f64_u(gA)
	fc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(fc-fd+c)))
	if fe&2147483647 == 2147483646 {
		goto ad
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ff != 1 {
		goto ae
	}
	gB = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = gB
af:
	a5 = float64(0)
	if base.F64_gt(A, a5)|base.F64_lt(A, a5) != 1 {
		d = a5
		goto C
	}
	if base.F64_eq(base.F64_abs(A), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		a6 = A
		goto ag
	}
	c6 = float64(0)
	c7 = base.F64_trunc(A)
	if base.F64_eq(c7, c6) != 0 {
		d = c6
		goto C
	}
	a6 = c7
ag:
	if base.F64_lt(a6, float64(0)) != 0 {
		goto ah
	}
	d = a6
C:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dr
	bB = Fn9097(m, b+688)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = base.I32_wrap_i64(aC)
	if 11 < uint32(e+-80) {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dt
	f = Fn9097(m, b+352)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if base.F64_gt(base.F64_add(d, base.F64_convert_i32_u(f)), base.F64_convert_i32_u(bB)) != 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	if uint32(h+-87) < 2 {
		goto ak
	}
	c8 = float64(0)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c8
	if uint32(e+-87) < 2 {
		goto am
	}
	c9 = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = c9
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aD
	du = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dv
	bC = Fn10151(m, b+336, b+320)
	a = m.M
	if bC != 2 {
		goto ao
	}
ap:
	Fn10017(m, 42, 56728)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 42, 52456)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 56624)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dp
	Fn9062(m, b+976, b+704)
	a = m.M
	fg = m.ExcPending
	if fg == 0 {
		gC = *(*float64)(unsafe.Add(a, uint32(b)+976))
		A = gC
		goto af
	}
a:
	return
ah:
	Fn10017(m, 45, 56672)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 45, 56704)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn10017(m, 42, 56768)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn10017(m, 45, 56704)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	m.G0 = b + 992
	return
ai:
	if aC == 0 {
		goto D
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = base.I32_trunc_sat_f64_u(gQ)
	if aC != 7 {
		goto ar
	}
	if j == 0 {
		goto D
	}
ar:
	if e == 67 {
		goto as
	}
	if e == 195 {
		goto at
	}
	if e != 72 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(j)
	fY = *(*int32)(unsafe.Add(a, uint32(c+j)))
	k = fY
c:
	if base.F64_gt(base.F64_add(d, base.F64_convert_i32_s(k)), base.F64_convert_i32_u(bB)) != 0 {
		goto aq
	}
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto E
	}
	cA = base.I32_trunc_sat_f64_s(d)
av:
	if k < 1 {
		goto b
	}
	T = c + j
	gT = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = c + base.I32_trunc_sat_f64_u(gT)
	g = 0
aw:
	if 80 < e {
		goto ax
	}
	if e == 67 {
		goto F
	}
	if base.B2i32(e == 72) == 0 {
		goto G
	}
	bd = base.F64_convert_i32_s(g)
	if -1 < g {
		z = g
		goto ay
	}
	if base.F64_gt(bd, float64(0)) != 0 {
		goto az
	}
	cC = 0
aA:
	z = cC
ay:
	if 2147483646 < uint32(z) {
		goto H
	}
	if base.F64_ne(bd, base.F64_convert_i32_u(z)) != 0 {
		goto H
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(f4) <= uint32(z) {
		goto I
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(z) < uint32(f5) {
		goto aB
	}
I:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bw
h:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eG
aC:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eI
i:
	dk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eJ
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eK
	bx = aG & 4294967295
	if 4294967293 < uint32(h+-89) {
		goto J
	}
	if bx != 1 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dk
aD:
	t = g + cA
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a0 == 72 {
		goto aE
	}
	if a0 == 81 {
		goto aF
	}
	if a0 != 0 {
		goto aG
	}
	Fn10017(m, 42, 66240)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	c8 = float64(1)
	goto al
am:
	c9 = float64(1)
	goto an
aH:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto K
	}
	aH = base.I32_trunc_sat_f64_s(d)
aI:
	if e != h {
		goto aJ
	}
	if 83 <= uint32(h) {
		goto aK
	}
	F = 1
j:
	bH = F * f
	if bH == 0 {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bI = 4
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(gD))+4))
	base.MemoryCopy(m, c+fj+F*aH+bI, c+fk+bI, bH)
	goto b
ao:
	if bC == 0 {
		goto ap
	}
	goto aH
K:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aL
	}
	bD = 2147483647
aM:
	if base.F64_ne(d, d) != 0 {
		goto aN
	}
	bE = bD
aO:
	aH = bE
	goto aI
aL:
	bD = -2147483648
	goto aM
aN:
	bE = 0
	goto aO
aJ:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dx
	fl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gE = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = c + base.I32_trunc_sat_f64_u(gE)
	fn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fl-fm != fn-fo {
		goto aP
	}
	fp = 0
	ab = Fn10106(m, fp, f)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = ac + ab
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(aJ) <= uint32(f) {
		aL = ac
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(aK) <= uint32(f) {
		aL = ac
		goto L
	}
	if uint32(aJ) < uint32(aK) {
		goto aQ
	}
	bJ = aK
aR:
	bK = (bJ - f) << 3
	if bK == 0 {
		goto aS
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	base.MemoryFill(m, ac+fq+f<<3, int32(0), bK)
aS:
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = fr
L:
	*(*int32)(unsafe.Add(a, uint32(aL+ab))) = f
	da = base.F64_convert_i32_u(ab)
	if f == 0 {
		goto aT
	}
	G = e & 255
	bL = 0
	n = bL
	aM = bL
	a7 = float64(0)
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = da
	if 80 < G {
		goto aV
	}
	if G == 67 {
		goto M
	}
	if base.B2i32(G == 72) == 0 {
		goto N
	}
	a8 = float64(0)
	aE = 0
	fs = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(fs) <= uint32(n) {
		x = aE
		B = a8
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(ft) <= uint32(n) {
		x = aE
		B = a8
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+(aM+fu))))
	if o == 0 {
		x = aE
		B = a8
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto aW
	}
	x = 1
	B = base.F64_reinterpret_i64(o)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = B
k:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dK
	Fn10112(m, ab, n, b+224)
	a = m.M
	bY = n + 1
	if f != bY {
		n = bY
		aM = aM + 8
		a7 = base.F64_add(a7, float64(1))
		goto aU
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = da
aP:
	if f == 0 {
		goto b
	}
	gH = *(*float64)(unsafe.Add(a, uint32(b)+944))
	K = c + base.I32_trunc_sat_f64_u(gH)
	gI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = c + base.I32_trunc_sat_f64_u(gI)
	L = *(*int32)(unsafe.Add(a, uint32(b)+952))
	b0 = 0
	aP = b0
	i = b0
aX:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dM
	if 80 < L {
		goto aY
	}
	if L == 67 {
		goto O
	}
	if base.B2i32(L == 72) == 0 {
		goto P
	}
	a9 = float64(0)
	aF = 0
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(fC) <= uint32(i) {
		C = a9
		y = aF
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(fD) <= uint32(i) {
		C = a9
		y = aF
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+(aP+fE))))
	if p == 0 {
		C = a9
		y = aF
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto aZ
	}
	C = base.F64_reinterpret_i64(p)
	y = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = C
l:
	s = aH + i
	aS = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aS == 72 {
		goto a0
	}
	if aS == 81 {
		goto a1
	}
	if aS != 0 {
		goto a2
	}
	Fn10017(m, 42, 66240)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if !(85 <= uint32(h)) {
		F = 2
		goto j
	}
	if !(87 <= uint32(h)) {
		F = 4
		goto j
	}
	if h == 90 {
		goto a3
	}
	bF = 8
a4:
	if h == 89 {
		goto a5
	}
	bG = bF
a6:
	F = bG
	goto j
a3:
	bF = 4
	goto a4
a5:
	bG = 2
	goto a6
aQ:
	bJ = aJ
	goto aR
N:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(n)
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	Fn9290(m, b+976, b+256, b+240)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dI
	goto k
a7:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if bN != -1 {
		bX = bN
		goto a8
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dD
	bO = b + 304
	fw = 0
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	gG = *(*float64)(unsafe.Add(a, uint32(bO)))
	ad = bP + base.I32_trunc_sat_f64_u(gG)
	fx = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	af = *(*int32)(unsafe.Add(a, uint32(bP+(fx-ae)+-4)))
	if fw <= af {
		goto a9
	}
	J = -1
m:
	bV = 0
	if bV < J {
		goto ba
	}
	bW = bV
bb:
	bX = bW
a8:
	if uint32(n) < uint32(bX) {
		goto bc
	}
	bj = 0
	db = float64(0)
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = db
	goto k
aW:
	if o&4398046511104 == 0 {
		goto be
	}
	bM = b + 976
	*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+984))
	gF = *(*float64)(unsafe.Add(a, uint32(b)+976))
	x = dB
	B = gF
	goto f
M:
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = a7
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	Fn9060(m, b+928, b+288, b+272)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto k
aV:
	if G == 81 {
		goto a7
	}
	if base.B2i32(G == 195) == 0 {
		goto N
	}
	goto M
be:
	x = int64(uint64(o)>>43) & 255
	B = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
a9:
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if -1 < bQ {
		aO = bQ
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if 83 <= H {
		goto bf
	}
	I = 1
o:
	bT = -1
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bT < aN {
		goto bg
	}
	if af < ae {
		aO = bT
		goto n
	}
	ax = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(I)))
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	J = base.I32_trunc_sat_f64_s(ax)
	goto m
n:
	J = aO
	goto m
bf:
	if !(85 <= uint32(H)) {
		I = 2
		goto o
	}
	if !(87 <= uint32(H)) {
		I = 4
		goto o
	}
	if H == 90 {
		goto bh
	}
	bR = 8
bi:
	if H == 89 {
		goto bj
	}
	bS = bR
bk:
	I = bS
	goto o
bh:
	bR = 4
	goto bi
bj:
	bS = 2
	goto bk
bg:
	if af < aN*I+ae {
		goto bl
	}
	bU = aN
bm:
	aO = bU
	goto n
Q:
	fy = Fn10005(m, ax)
	a = m.M
	J = fy
	goto m
bl:
	bU = -1
	goto bm
ba:
	bW = J
	goto bb
bc:
	fz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c+(n+fz)+4))))
	bj = 1
	db = base.F64_convert_i32_u(fA)
	goto bd
P:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(i)
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	dV = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	dX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dX
	Fn9290(m, b+976, b+160, b+144)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dZ
	goto l
bn:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b2 != -1 {
		cc = b2
		goto bo
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	b3 = b + 208
	fG = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	gK = *(*float64)(unsafe.Add(a, uint32(b3)))
	ag = b4 + base.I32_trunc_sat_f64_u(gK)
	fH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(b4+(fH-ah)+-4)))
	if fG <= ai {
		goto bp
	}
	P = -1
p:
	ca = 0
	if ca < P {
		goto bq
	}
	cb = ca
br:
	cc = cb
bo:
	if uint32(i) < uint32(cc) {
		goto bs
	}
	dc = float64(0)
	bm = 0
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dc
	goto l
aZ:
	if p&4398046511104 == 0 {
		goto bu
	}
	b1 = b + 976
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	C = gJ
	y = dS
	goto g
O:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(i)
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	dN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	dP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dP
	Fn9060(m, b+976, b+192, b+176)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dR
	goto l
aY:
	if L == 81 {
		goto bn
	}
	if base.B2i32(L == 195) == 0 {
		goto P
	}
	goto O
bu:
	C = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	y = int64(uint64(p)>>43) & 255
	goto g
bp:
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if -1 < b5 {
		aR = b5
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 83 <= N {
		goto bv
	}
	O = 1
r:
	b8 = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if b8 < aQ {
		goto bw
	}
	if ai < ah {
		aR = b8
		goto q
	}
	ay = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ai-ah), base.F64_convert_i32_u(O)))
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto R
	}
	P = base.I32_trunc_sat_f64_s(ay)
	goto p
q:
	P = aR
	goto p
bv:
	if !(85 <= uint32(N)) {
		O = 2
		goto r
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto r
	}
	if N == 90 {
		goto bx
	}
	b6 = 8
by:
	if N == 89 {
		goto bz
	}
	b7 = b6
bA:
	O = b7
	goto r
bx:
	b6 = 4
	goto by
bz:
	b7 = 2
	goto bA
bw:
	if ai < aQ*O+ah {
		goto bB
	}
	b9 = aQ
bC:
	aR = b9
	goto q
R:
	fI = Fn10005(m, ay)
	a = m.M
	P = fI
	goto p
bB:
	b9 = -1
	goto bC
bq:
	cb = P
	goto br
bs:
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c+(i+fJ)+4))))
	dc = base.F64_convert_i32_u(fK)
	bm = 1
	goto bt
d:
	cs = i + 1
	if f != cs {
		aP = aP + 8
		i = cs
		goto aX
	}
	goto b
a2:
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(s)
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	eh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	Fn9292(m, b+976, b+32, b+16, b)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto d
a1:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if d7 != 1 {
		goto bD
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+928))
	u = gM
bE:
	dd = base.F64_convert_i32_s(s)
	if -1 < s {
		ak = s
		goto bF
	}
	if base.F64_gt(dd, float64(0)) != 0 {
		goto bG
	}
	ce = 0
bH:
	ak = ce
bF:
	if base.F64_ne(dd, base.F64_convert_i32_u(ak)) != 0 {
		goto d
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cf = c + base.I32_trunc_sat_f64_u(gO)
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg != -1 {
		aV = cg
		goto S
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(fQ-fR+c)))
	if fS&2147483647 == 2147483646 {
		aV = 0
		goto S
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ch = b + 112
	fT = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = *(*float64)(unsafe.Add(a, uint32(ch)))
	al = ci + base.I32_trunc_sat_f64_u(gP)
	fU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	an = *(*int32)(unsafe.Add(a, uint32(ci+(fU-am)+-4)))
	if fT <= an {
		goto bI
	}
	S = -1
s:
	co = 0
	if co < S {
		goto bJ
	}
	cp = co
bK:
	aV = cp
S:
	if uint32(aV) <= uint32(ak) {
		goto d
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto bL
	}
	cr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bM:
	*(*uint8)(unsafe.Add(a, uint32(c+fW+ak)+4)) = uint8(cr)
	goto d
a0:
	ba = base.F64_convert_i32_s(s)
	gL = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if -1 < s {
		aj = s
		goto bN
	}
	if base.F64_gt(ba, float64(0)) != 0 {
		goto bO
	}
	cd = 0
bP:
	aj = cd
bN:
	if 2147483646 < uint32(aj) {
		goto T
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(aj)) != 0 {
		goto T
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d1
	Fn10112(m, base.I32_trunc_sat_f64_u(gL), aj, b+48)
	a = m.M
	goto d
bO:
	cd = -1
	goto bP
T:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ba
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	Fn9292(m, b+976, b+96, b+80, b+64)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto d
bD:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if fO != 1 {
		goto bQ
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d9
bR:
	gN = *(*float64)(unsafe.Add(a, uint32(b)+976))
	u = gN
	goto bE
bQ:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	Fn9062(m, b+976, b+128)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto bR
bG:
	ce = -1
	goto bH
bI:
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if -1 < cj {
		aU = cj
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if 83 <= Q {
		goto bS
	}
	R = 1
u:
	cm = -1
	aT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if cm < aT {
		goto bT
	}
	if an < am {
		aU = cm
		goto t
	}
	az = base.F64_floor(base.F64_div(base.F64_convert_i32_s(an-am), base.F64_convert_i32_u(R)))
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto U
	}
	S = base.I32_trunc_sat_f64_s(az)
	goto s
t:
	S = aU
	goto s
bS:
	if !(85 <= uint32(Q)) {
		R = 2
		goto u
	}
	if !(87 <= uint32(Q)) {
		R = 4
		goto u
	}
	if Q == 90 {
		goto bU
	}
	ck = 8
bV:
	if Q == 89 {
		goto bW
	}
	cl = ck
bX:
	R = cl
	goto u
bU:
	ck = 4
	goto bV
bW:
	cl = 2
	goto bX
bT:
	if an < aT*R+am {
		goto bY
	}
	cn = aT
bZ:
	aU = cn
	goto t
U:
	fV = Fn10005(m, az)
	a = m.M
	S = fV
	goto s
bY:
	cn = -1
	goto bZ
bJ:
	cp = S
	goto bK
bL:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		cq = 0
		goto b0
	}
	de = float64(4.294967296e+09)
	bb = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), de)), u)
	if base.F64_lt(bb, float64(0)) != 0 {
		goto b1
	}
	df = bb
b2:
	cq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(df))
b0:
	cr = cq
	goto bM
b1:
	df = base.F64_add(bb, de)
	goto b2
au:
	aW = 0
	if e&-129 == 67 {
		k = aW
		goto c
	}
	if e < 6 {
		k = aW
		goto c
	}
	ct = 0
	if base.B2i32(e != 7)|base.B2i32(j != ct) == ct {
		k = aW
		goto c
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	br = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = br
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	Fn9290(m, b+960, b+672, b+656)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if f2 != 1 {
		goto b3
	}
	gR = *(*float64)(unsafe.Add(a, uint32(b)+960))
	D = gR
b4:
	bc = float64(0)
	if base.F64_gt(D, bc)|base.F64_lt(D, bc) != 1 {
		l = bc
		goto v
	}
	if base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b5
	}
	l = D
v:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aX = base.I32_trunc_sat_f64_s(l)
b6:
	cw = 0
	if cw < aX {
		goto b7
	}
	cx = cw
b8:
	k = cx
	goto c
at:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(j)
	f0 = *(*int32)(unsafe.Add(a, uint32(c+j)))
	k = f0
	goto c
as:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(j)
	fZ = *(*int32)(unsafe.Add(a, uint32(c+j)))
	k = fZ
	goto c
b3:
	el = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = em
	Fn9062(m, b+976, b+640)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+976))
	D = gS
	goto b4
b5:
	dg = float64(0)
	dh = base.F64_trunc(D)
	if base.F64_eq(dh, dg) != 0 {
		l = dg
		goto v
	}
	l = dh
	goto v
V:
	if base.F64_lt(l, float64(0)) != 0 {
		goto b9
	}
	cu = 2147483647
ca:
	if base.F64_ne(l, l) != 0 {
		goto cb
	}
	cv = cu
cc:
	aX = cv
	goto b6
b9:
	cu = -2147483648
	goto ca
cb:
	cv = 0
	goto cc
b7:
	cx = aX
	goto b8
E:
	if base.F64_lt(d, float64(0)) != 0 {
		goto cd
	}
	cy = 2147483647
ce:
	if base.F64_ne(d, d) != 0 {
		goto cf
	}
	cz = cy
cg:
	cA = cz
	goto av
cd:
	cy = -2147483648
	goto ce
cf:
	cz = 0
	goto cg
G:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(g)
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eA
	Fn9290(m, b+976, b+544, b+528)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eE
	goto i
ch:
	di = base.F64_convert_i32_s(g)
	if -1 < g {
		ao = g
		goto ci
	}
	if base.F64_gt(di, float64(0)) != 0 {
		goto cj
	}
	cE = 0
ck:
	ao = cE
ci:
	bu = 0
	dj = float64(0)
	if base.F64_ne(di, base.F64_convert_i32_u(ao)) != 0 {
		be = dj
		aa = bu
		goto W
	}
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if cF != -1 {
		cP = cF
		goto cl
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ey
	cG = b + 624
	f9 = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	gU = *(*float64)(unsafe.Add(a, uint32(cG)))
	ap = cH + base.I32_trunc_sat_f64_u(gU)
	ga = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(cH+(ga-aq)+-4)))
	if f9 <= ar {
		goto cm
	}
	W = -1
w:
	cN = 0
	if cN < W {
		goto cn
	}
	cO = cN
co:
	cP = cO
cl:
	if uint32(cP) <= uint32(ao) {
		be = dj
		aa = bu
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c+gc+ao)+4)))
	be = base.F64_convert_i32_u(gd)
	aa = 1
W:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	ez = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ez
	goto i
H:
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bd
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = es
	Fn9290(m, b+976, b+576, b+560)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ew
	goto aC
aB:
	f7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+f7+z<<3)))
	if q == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(q) {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = q
	goto h
F:
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(g)
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = en
	Fn9060(m, b+976, b+608, b+592)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = er
	goto i
ax:
	if e == 81 {
		goto ch
	}
	if base.B2i32(e == 195) == 0 {
		goto G
	}
	goto F
az:
	cC = -1
	goto aA
cp:
	if q&4398046511104 != 0 {
		cD = b + 976
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
cj:
	cE = -1
	goto ck
cm:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if -1 < cI {
		aZ = cI
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if 83 <= U {
		goto cq
	}
	V = 1
y:
	cL = -1
	aY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if cL < aY {
		goto cr
	}
	if ar < aq {
		aZ = cL
		goto x
	}
	aA = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ar-aq), base.F64_convert_i32_u(V)))
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto X
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto X
	}
	W = base.I32_trunc_sat_f64_s(aA)
	goto w
x:
	W = aZ
	goto w
cq:
	if !(85 <= uint32(U)) {
		V = 2
		goto y
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto y
	}
	if U == 90 {
		goto cs
	}
	cJ = 8
ct:
	if U == 89 {
		goto cu
	}
	cK = cJ
cv:
	V = cK
	goto y
cs:
	cJ = 4
	goto ct
cu:
	cK = 2
	goto cv
cr:
	if ar < aY*V+aq {
		goto cw
	}
	cM = aY
cx:
	aZ = cM
	goto x
X:
	gb = Fn10005(m, aA)
	a = m.M
	W = gb
	goto w
cw:
	cM = -1
	goto cx
cn:
	cO = W
	goto co
J:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = dk
	if bx != 1 {
		goto cy
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eM
cz:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eQ
	goto aD
cy:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eO
	Fn9062(m, b+752, b+512)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto cz
e:
	c5 = g + 1
	if c5 < g {
		goto cA
	}
	a4 = c5
cB:
	if a4 < k {
		g = a4
		goto aw
	}
	goto b
aG:
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(t)
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bz
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e5
	Fn9292(m, b+976, b+400, b+384, b+368)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto e
aF:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if eY != 1 {
		goto cC
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+928))
	v = gW
cD:
	dl = base.F64_convert_i32_s(t)
	if -1 < t {
		at = t
		goto cE
	}
	if base.F64_gt(dl, float64(0)) != 0 {
		goto cF
	}
	cR = 0
cG:
	at = cR
cE:
	if base.F64_ne(dl, base.F64_convert_i32_u(at)) != 0 {
		goto e
	}
	gY = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cS = c + base.I32_trunc_sat_f64_u(gY)
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if cT != -1 {
		a3 = cT
		goto Y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(gk-gl+c)))
	if gm&2147483647 == 2147483646 {
		a3 = 0
		goto Y
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e4
	cU = b + 480
	gn = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	gZ = *(*float64)(unsafe.Add(a, uint32(cU)))
	au = cV + base.I32_trunc_sat_f64_u(gZ)
	gp = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(cV+(gp-av)+-4)))
	if gn <= aw {
		goto cH
	}
	Z = -1
z:
	c1 = 0
	if c1 < Z {
		goto cI
	}
	c2 = c1
cJ:
	a3 = c2
Y:
	if uint32(a3) <= uint32(at) {
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto cK
	}
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
cL:
	*(*uint8)(unsafe.Add(a, uint32(c+gr+at)+4)) = uint8(c4)
	goto e
aE:
	bf = base.F64_convert_i32_s(t)
	gV = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if -1 < t {
		as = t
		goto cM
	}
	if base.F64_gt(bf, float64(0)) != 0 {
		goto cN
	}
	cQ = 0
cO:
	as = cQ
cM:
	if 2147483646 < uint32(as) {
		goto Z
	}
	if base.F64_ne(bf, base.F64_convert_i32_u(as)) != 0 {
		goto Z
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eS
	Fn10112(m, base.I32_trunc_sat_f64_u(gV), as, b+416)
	a = m.M
	goto e
cN:
	cQ = -1
	goto cO
Z:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bf
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = by
	eW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eT
	Fn9292(m, b+976, b+464, b+448, b+432)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto e
cC:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if gi != 1 {
		goto cP
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e0
cQ:
	gX = *(*float64)(unsafe.Add(a, uint32(b)+976))
	v = gX
	goto cD
cP:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	Fn9062(m, b+976, b+496)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto cQ
cF:
	cR = -1
	goto cG
cH:
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if -1 < cW {
		a2 = cW
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if 83 <= X {
		goto cR
	}
	Y = 1
B:
	cZ = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cZ < a1 {
		goto cS
	}
	if aw < av {
		a2 = cZ
		goto A
	}
	aB = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aw-av), base.F64_convert_i32_u(Y)))
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	Z = base.I32_trunc_sat_f64_s(aB)
	goto z
A:
	Z = a2
	goto z
cR:
	if !(85 <= uint32(X)) {
		Y = 2
		goto B
	}
	if !(87 <= uint32(X)) {
		Y = 4
		goto B
	}
	if X == 90 {
		goto cT
	}
	cX = 8
cU:
	if X == 89 {
		goto cV
	}
	cY = cX
cW:
	Y = cY
	goto B
cT:
	cX = 4
	goto cU
cV:
	cY = 2
	goto cW
cS:
	if aw < a1*Y+av {
		goto cX
	}
	c0 = a1
cY:
	a2 = c0
	goto A
aa:
	gq = Fn10005(m, aB)
	a = m.M
	Z = gq
	goto z
cX:
	c0 = -1
	goto cY
cI:
	c2 = Z
	goto cJ
cK:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		c3 = 0
		goto cZ
	}
	dm = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), dm)), v)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto c0
	}
	dn = bg
c1:
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dn))
cZ:
	c4 = c3
	goto cL
c0:
	dn = base.F64_add(bg, dm)
	goto c1
cA:
	a4 = 2147483647
	goto cB
}
func Fn9770(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aF, a, aG, aH, aI, aJ, aK, aL, aM, h, i, aN, aO, aP, aQ, aR int32
	var y, e, z, k, aS, aT, aU, A, aV, aW, aX, aY, B, C, l, aZ int32
	var a0, a1, D, a2, a3, a4, a5, a6, a7, n, a8, a9, ba, bb, bc, bd int32
	var o, be, bf, bg, bh, p, bi, bj, q, bk, bl, bm, bn, bo, bp, bq int32
	var br, r, bs, bt, bu, j, bv, E int32
	var c, bw, bx, by, bz, bA, bB, F, bC, bD, bE, bF, bG, G, bH, bI int64
	var bJ, bK, bL, f, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, H, I, b2, J, b3, b4, b5, g, K, L, b6, b7 int64
	var b8, b9, N, O, ca, cb, cc, cd, P, Q, ce, R, cf, cg, ch, S int64
	var T, ci, cj, ck, cl, U, cm, V, W, cn, co, cp, cq, cr, cs, X int64
	var Y, ct, cu, s, cv, Z, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, aa, ab, cK, cL, ac, cM, ad, ae, cN, cO, cP, cQ int64
	var cR, cS, af, ag, cT, cU, t, cV, ah, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, ai, da, aj, ak, db, dc, dd, de, df int64
	var dg, al, am, dh, di, an, dj, ao, ap, dk, dl, dm, dn, do, dp, aq int64
	var dq, dr, ar, ds, dt, du, dv, as, dw, dx, dy, dz, dA, u, at, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, au, dK, dL, v, dM, dN, dO, dP int64
	var av, dQ, aw, ax, dR, dS, dT, dU, dV, dW, ay, az, dX, dY, w, dZ int64
	var aA, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, aB int64
	var ee, d, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es float64
	var et, eu, ev, aC, x, aD, ew, ex, ey, aE float64
	_ = aN
	aF = m.G0
	a = aF - 3616
	m.G0 = a
	if 33030144 <= uint32(a+1552) {
		goto q
	}
	aG = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aG-(a+1552)) < 131073 {
		goto q
	}
	Fn8678(m, a+1552)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
q:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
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
	bw = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bx
	Fn9649(m, a+3600, a+1088)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bz
	Fn9692(m, a+1536, a+1072)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bB
	Fn10157(m, a+3600, a+1056, 1110856, 6337536)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = ee
	F = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = F
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bC
	Fn9650(m, a+1504, a+1040)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bE
	Fn9767(m, a+3600, a+1024)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	i = *(*int32)(unsafe.Add(b, uint32(a)+1512))
	aN = base.B2i32(i != 72)
	d = float64(0)
B:
	if i != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aO = *(*int32)(unsafe.Add(b, uint32(h+base.I32_trunc_sat_f64_u(ef))))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(aO)
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = d
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = G
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if bH != G {
		goto E
	}
	eg = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	if base.F64_lt(d, eg) != 0 {
		goto r
	}
F:
	dK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dL
	Fn10157(m, a+3600, a+960, 1110864, 6338760)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	v = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = x
	if 1 < uint64(v+-1) {
		goto G
	}
	aD = float64(0)
	if base.F64_gt(x, aD)|base.F64_lt(x, aD) == 1 {
		goto s
	}
b:
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if aB&-129 != 67 {
		goto H
	}
	j = -32
I:
	bv = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[59])))
	if bv != base.I32_trunc_sat_f64_u(aE) {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[60]))) = 0
J:
	E = j + 4
	if E != 0 {
		j = E
		goto I
	}
H:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aB
	*(*float64)(unsafe.Add(b, uint32(l0))) = aE
	m.G0 = a + 3616
	return
a:
	return
C:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bG
	Fn9872(m, a+1488, a+1008)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto D
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	if i != 72 {
		goto K
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	e = base.I32_trunc_sat_f64_u(d)
L:
	if 2147483646 < uint32(e) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto u
	}
	eh = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	z = base.I32_trunc_sat_f64_u(eh)
	k = h + z
	aS = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(aS) <= uint32(e) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aT) <= uint32(e) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(b, uint32(k)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+aU+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = f
d:
	I = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = I
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = b2
	if base.I32_wrap_i64(I) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(z)
	J = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = J
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = b3
	Fn9424(m, a+1424, a+688, e)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
N:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b5
e:
	B = *(*int32)(unsafe.Add(b, uint32(a)+1448))
	if B != 72 {
		goto O
	}
	ei = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	C = base.I32_trunc_sat_f64_u(ei)
	l = h + C
	aZ = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(aZ) < 2 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(a0) <= 1 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	g = *(*int64)(unsafe.Add(b, uint32(h+a1)+8))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = g
g:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = Q
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ce
	if base.I32_wrap_i64(Q) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(C)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = R
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cf
	Fn9424(m, a+1408, a+608, 1)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
Q:
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ch
v:
	S = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = S
	Fn10157(m, a+1456, a+592, 1110632, 6337680)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cj
	a6 = Fn10129(m, a+576, 1110624, 1)
	b = m.M
	if a6 == 0 {
		goto R
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cl
	Fn9651(m, a+3600, a+560)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = U
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cm
	n = base.I32_wrap_i64(U)
	if n < 6 {
		goto h
	}
	ej = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ej) == 0) != 0 {
		goto h
	}
	if n|128 == 195 {
		goto h
	}
	V = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = W
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = W
	Fn9293(m, a+3600, a+544, a+528)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cq
S:
	X = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = Y
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cu
	Fn9233(m, a+3600, a+512, a+496)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = s
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cv
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if Z&4294967167 != 67 {
		goto T
	}
	if s&4294967167 != 67 {
		goto i
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cz
	Fn10122(m, a+1392, a+448, a+432)
	b = m.M
w:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cH
x:
	d = base.F64_add(d, float64(1))
	goto B
E:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bL
	aQ = Fn10149(m, a+992, a+976)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != -1 {
		goto F
	}
	goto r
c:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = H
	goto d
K:
	if i&-129 != 67 {
		goto U
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bT
	Fn9060(m, a+3600, a+752, a+736)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bV
	goto e
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto V
	}
	y = 0
W:
	e = y
	goto L
V:
	y = -1
	goto W
u:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bP
	Fn9878(m, a+1440, a+720, a+704)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
M:
	if f&4398046511104 != 0 {
		A = a + 3600
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
U:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bZ
	Fn9878(m, a+3600, a+784, a+768)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b1
	goto e
f:
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = P
	goto g
O:
	if B&-129 != 67 {
		goto X
	}
	K = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = K
	L = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = L
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = L
	Fn9060(m, a+3600, a+640, a+624)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = b9
	goto v
P:
	if g&4398046511104 != 0 {
		D = a + 3600
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
X:
	N = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = O
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = O
	Fn9878(m, a+3600, a+672, a+656)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cd
	goto v
R:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cJ
	Fn10157(m, a+3600, a+416, 1110632, 6338112)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aa
	bc = Fn10129(m, a+400, 1110736, 1)
	b = m.M
	if bc == 0 {
		goto Y
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cL
	Fn9652(m, a+3600, a+384)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ac
	cM = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cM
	o = base.I32_wrap_i64(ac)
	if o < 6 {
		goto j
	}
	em = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(em) == 0) != 0 {
		goto j
	}
	if o|128 == 195 {
		goto j
	}
	ad = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ae
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ae
	Fn9293(m, a+3600, a+368, a+352)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cQ
Z:
	af = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ag
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cU
	Fn9233(m, a+3600, a+336, a+320)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	cV = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cV
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if ah&4294967167 != 67 {
		goto aa
	}
	if t&4294967167 != 67 {
		goto k
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cZ
	Fn10122(m, a+1376, a+272, a+256)
	b = m.M
y:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c7
	goto x
h:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cs
	goto S
i:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cD
	Fn9559(m, a+3600, a+480, a+464)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cF
	goto w
T:
	if Z != 1 {
		goto i
	}
	if s != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	ek = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	el = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_add(ek, el)
	goto w
Y:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c9
	Fn10157(m, a+3600, a+240, 1110632, 6338616)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ai
	da = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = da
	p = base.I32_wrap_i64(ai)
	if p < 6 {
		goto l
	}
	ep = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ep) == 0) != 0 {
		goto l
	}
	if p|128 == 195 {
		goto l
	}
	aj = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ak
	db = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ak
	Fn9293(m, a+3600, a+224, a+208)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = de
ab:
	al = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = am
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = di
	Fn9233(m, a+3600, a+192, a+176)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = an
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dj
	q = base.I32_wrap_i64(an)
	if q < 6 {
		goto m
	}
	eq = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eq) == 0) != 0 {
		goto m
	}
	if q|128 == 195 {
		goto m
	}
	ao = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ap
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ap
	Fn9293(m, a+3600, a+160, a+144)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dn
ac:
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aq
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dr
	ar = 4697520458801610752
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aq
	Fn9233(m, a+1360, a+128, a+112)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dt
	Fn10157(m, a+1344, a+96, 3152, 6338688)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if du != 1 {
		goto z
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if dv != 1 {
		goto z
	}
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = as
	er = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	es = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_add(er, es)
	u = as
ad:
	at = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if at&4294967167 != 67 {
		goto ae
	}
	if u&4294967167 != 67 {
		goto n
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a))) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dE
	Fn10122(m, a+3600, a+16, a)
	b = m.M
af:
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	ev = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	au = dJ
	aC = ev
ag:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = aC
	goto x
j:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cS
	goto Z
k:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c3
	Fn9559(m, a+3600, a+304, a+288)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c5
	goto y
aa:
	if ah != 1 {
		goto k
	}
	if t != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	en = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eo = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_add(en, eo)
	goto y
l:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dg
	goto ab
m:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dp
	goto ac
z:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dz
	Fn9558(m, a+1328, a+80, a+64)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	u = dA
	goto ad
n:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dI
	Fn9559(m, a+3600, a+48, a+32)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto af
ae:
	if at != 1 {
		goto n
	}
	if u != 1 {
		goto n
	}
	et = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eu = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	au = 1
	aC = base.F64_add(et, eu)
	goto ag
s:
	dO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = dP
	Fn10157(m, a+3600, a+928, 1110864, 6338832)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = av
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dQ
	r = base.I32_wrap_i64(av)
	if r < 6 {
		goto o
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ew) == 0) != 0 {
		goto o
	}
	if r|128 == 195 {
		goto o
	}
	aw = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ax
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dS
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ax
	Fn9293(m, a+3600, a+912, a+896)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dU
ah:
	ay = 4697522726544343040
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ay
	az = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = az
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dY
	Fn9233(m, a+3600, a+880, a+864)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = w
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dZ
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if aA&4294967167 != 67 {
		goto ai
	}
	if w&4294967167 != 67 {
		goto p
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = d3
	Fn10122(m, a+3600, a+816, a+800)
	b = m.M
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = d5
A:
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ed
	goto b
G:
	if v == 0 {
		goto b
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dN
	bq = Fn10003(m, a+944)
	b = m.M
	if bq == 0 {
		goto b
	}
	goto s
o:
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dW
	goto ah
p:
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = d9
	Fn9559(m, a+3600, a+848, a+832)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = eb
	goto A
ai:
	if aA != 1 {
		goto p
	}
	if w != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_add(ex, ey)
	goto A
}
