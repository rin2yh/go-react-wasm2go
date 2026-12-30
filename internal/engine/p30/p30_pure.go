package p30

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p29"
	"math"
	"unsafe"
)

func Fn212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bG, b, bH, bI, al, e, s, bJ, t, H, bK, am, an, ao, bL, ap int32
	var u, bM, v, I, bN, aq, ar, as, bO, bP, at, bQ, au, av, J, w int32
	var bR, bS, bT, bU, x, bV, bW, y, aw, ax, ay, z, bX, bY, az, bZ int32
	var b0, h, b1, p, K, aA, L, b2, b3, b4, N, O, P, b5, b6, aB int32
	var aC, b7, b8, aD, aE, Q, A, b9, ca, cb, cc, q, cd, aF, B, aG int32
	var aH, aI, f, ce, cf, cg, ch, ci, cj, aJ, i, aK, R, ck, cl, cm int32
	var aL, cn, co, cp, cq, cr, aM, cs, aN, aO, ct, C, cu, aP, aQ, cv int32
	var D, cw, cx, cy, aR, j, aS, S, cz, cA, cB, aT, cC, cD, cE, aU int32
	var k, aV, T, cF, cG, cH, aW, cI, cJ, cK, cL, aX, aY, U, E, cM int32
	var cN, cO, r, F, aZ, cP, a0, cQ, V, a1, a2, cR, cS, a3, cT, cU int32
	var cV, cW, W, X, Y int32
	var c, cX, cY, cZ, c0, a4, a5, c1, c2, c3, c4, a6, a7, a8, a9, c5 int64
	var ba, bb, c6, bc, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var Z, dj, dk, dl, dm, l, dn, aa, bd, do, dp, ab, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var be, dK, dL, ac, dM, bf, dN, dO, dP, dQ, dR, dS, dT, dU, ad, bg int64
	var dV, dW, dX, dY, ae, dZ, d0, bh, bi, d1, d2, n, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, o, ej, ek, el int64
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, bj int64
	var bk, eB, bl, eC, eD, eE, eF, eG, bm, bn, bo, bp, bq, G, br, bs int64
	var eH, eI, eJ, bt, bu, eK, bv, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, d, e8, e9, af, fa, fb, bw, fc, ag, bx float64
	var ah, by, bz, bA, ai, bB, aj, bC, bD, bE, ak, bF, fd, fe, g, ff float64
	_, _ = ce, cf
	bG = m.G0
	b = bG - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bH-(b+1088)) < 131073 {
		goto n
	}
	Fn935(m, b+1088)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
n:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	al = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cX == 7 {
		goto C
	}
	s = al
D:
	if s == 0 {
		t = al
		goto E
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+s)+6)))
	t = bJ
E:
	if t == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+t<<2&28)+uint32(_consts[2])))
	if int32(uint32(H)>>16) != t {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	am = e + bK
	an = H & 65535
	ao = an << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cY
	e3 = *(*float64)(unsafe.Add(a, uint32(am+ao+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e3
F:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a4
	ap = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto G
	}
	u = ap
H:
	if u == 0 {
		v = ap
		goto I
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(e+u)+6)))
	v = bM
I:
	if v == 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+v<<2&28)+uint32(_consts[3])))
	if int32(uint32(I)>>16) != v {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e+u)+12))
	aq = e + bN
	ar = I & 65535
	as = ar << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c2
	e5 = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e5
J:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a9
	Fn2643(m, b+3136, b+736, 103088, 1283624)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c5
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = e6
	at = b + 992
	bQ = 2
	au = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[5]))))
	J = au * 12
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(bR) <= uint32(w) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = w + av
	bS = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = 7
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(w)>>4)))) = uint8(bT)
	x = w
L:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(x)
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	y = bW + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bV)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aw = x + 16
	ax = 2147483647
	if uint32(aw) < uint32(ax) {
		goto M
	}
	ay = ax
N:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ay
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	z = e + base.I32_trunc_sat_f64_u(e7)
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4607182418800017408
	bY = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bY)
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if az != 0 {
		goto O
	}
	bZ = 0
	b0 = m.G0
	h = b0 - 32
	m.G0 = h
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[10])))
	K = Fn2603(m, p, p)
	a = m.M
	aA = p << 3
	if aA == bZ {
		goto P
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*int32)(unsafe.Add(a, uint32(L+K)+4))
	base.MemoryCopy(m, L+b2, L+103144, aA)
P:
	if p < 1 {
		goto Q
	}
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	N = 103144
	O = b3
	P = b4
R:
	ba = *(*int64)(unsafe.Add(a, uint32(P+N)))
	if ba&-8796093022208 != -1618481116086272 {
		aB = P
		goto S
	}
	b5 = Fn2612(m, base.I32_wrap_i64(ba))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(b5)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bb
	c6 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = c6
	Fn2609(m, K, O, h)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = b6
S:
	aC = O + 1
	if p != aC {
		N = N + 8
		O = aC
		P = aB
		goto R
	}
Q:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(K)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c9
	Fn1487(m, b+3136, b+720, 1066760, b+704)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
T:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = df
	Fn1713(m, b+1024, b+688, b+672, b+656)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[5]))))
	Q = aD * 12
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(b9) <= uint32(A) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = A + aE
	ca = *(*int32)(unsafe.Add(a, _consts[8]))
	cb = 72
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(A)>>4)))) = uint8(cb)
	q = A
V:
	cd = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aF + q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aG = q + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aF+aG, int32(0), int32(32))
	aH = e + q
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(q)
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	ce = base.B2i32(f != 72)
	cf = base.B2i32(f&-129 != 67)
	d = float64(0)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = d
	if f != 72 {
		goto W
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cg = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(e8))))
	Z = 1
	af = base.F64_convert_i32_u(cg)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Z
	if Z != 1 {
		goto Y
	}
	if base.F64_lt(d, af) != 0 {
		goto r
	}
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cW == 0 {
		goto aa
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eX
	W = b + 592
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X < 6 {
		goto s
	}
	if X&2147483519 == 67 {
		goto s
	}
	ff = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ff) != 0) != 0 {
		Y = W
		goto ab
	}
s:
	Y = b + 576
ab:
	eY = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eZ
ac:
	m.G0 = b + 3152
	return
a:
	return
C:
	s = base.I32_trunc_sat_f64_u(e2)
	goto D
o:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	Fn1556(m, b+3136, b+768, 99136, 1283480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto F
G:
	u = base.I32_trunc_sat_f64_u(e4)
	goto H
p:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c4
	Fn1556(m, b+3136, b+752, 99152, 1283552)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto J
K:
	bU = Fn2534(m, av, 7)
	a = m.M
	x = bU
	goto L
M:
	ay = aw
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(az)
	goto T
U:
	cc = Fn2534(m, aE, 72)
	a = m.M
	q = cc
	goto V
W:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dh
	Fn1721(m, b+3136, b+640)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	Z = di
	af = e9
	goto X
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d
	if f != 72 {
		goto ad
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_u(d)
ae:
	if 2147483646 < uint32(i) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto u
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aK = base.I32_trunc_sat_f64_u(fa)
	R = e + aK
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(ck) <= uint32(i) {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cl) <= uint32(i) {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+cm+i<<3)))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto af
	}
	ab = 1
	ag = base.F64_reinterpret_i64(l)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = ag
d:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dJ
	Fn2643(m, b+3136, b+448, 103152, 1283696)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	bx = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = bx
	if base.I32_wrap_i64(be) == 7 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4607182418800017408
ah:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dL
	Fn2643(m, b+3136, b+432, 82352, 1283768)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dM
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	by = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if ac != 1 {
		goto ai
	}
	C = base.B2i32(bf == 1) & base.F64_eq(bz, by)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	bA = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bA
	ai = bA
aj:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dS
	bB = float64(0)
	if base.F64_gt(ai, bB)|base.F64_lt(ai, bB) != 1 {
		goto ak
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dU
	Fn2643(m, b+3136, b+384, 83256, 1283840)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = aj
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if ad != 1 {
		goto al
	}
	D = base.B2i32(bg == 1) & base.F64_eq(aj, bC)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	bD = base.F64_convert_i32_s(D)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = bD
	ak = bD
am:
	bF = float64(0)
	if base.F64_gt(ak, bF)|base.F64_lt(ak, bF) != 1 {
		goto c
	}
an:
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if cx == 0 {
		goto ao
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	Fn2643(m, b+928, b+320, 68512, 1283912)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d2
	if f != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	j = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(j) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto x
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aS = base.I32_trunc_sat_f64_u(fd)
	S = e + aS
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(cz) <= uint32(j) {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cA) <= uint32(j) {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+cB+j<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = n
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bu
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eK
	if base.I32_wrap_i64(bu) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aS)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	eL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eL
	Fn1614(m, b+864, b+208, j)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
as:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eN
i:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eT
	Fn1713(m, b+3136, b+192, b+176, b+160)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto q
Y:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dm
	ci = Fn2637(m, b+624, b+608)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != -1 {
		goto Z
	}
	goto r
ad:
	if f&-129 != 67 {
		goto at
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	Fn1117(m, b+3136, b+528, b+512)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dB
	goto d
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto au
	}
	aJ = 0
av:
	i = aJ
	goto ae
au:
	aJ = -1
	goto av
u:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
	Fn1714(m, b+3136, b+496, b+480)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dv
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aK)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	do = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = do
	Fn1614(m, b+3136, b+464, i)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	fc = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	ab = dp
	ag = fc
	goto v
af:
	if l&4398046511104 == 0 {
		goto aw
	}
	aL = b + 3136
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	fb = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aa = dn
	bw = fb
ax:
	if base.I32_wrap_i64(aa) != 0 {
		ab = aa
		ag = bw
		goto v
	}
	goto b
aw:
	aa = int64(uint64(l)>>43) & 255
	bw = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto ax
at:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dF
	Fn1714(m, b+3136, b+560, b+544)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dH
	goto d
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	aM = base.I32_trunc_sat_f64_u(bx)
	if aM != 0 {
		goto ay
	}
	ah = float64(0)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ah
	if aM == 0 {
		ai = ah
		goto aj
	}
	goto ah
ay:
	ah = float64(1)
	goto az
ai:
	aN = base.I32_wrap_i64(bf)
	aO = base.I32_wrap_i64(ac)
	if aO&-129 != 67 {
		goto aA
	}
	if aN&-129 == 67 {
		dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = dN
		dO = *(*int64)(unsafe.Add(a, uint32(b)+992))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = dO
		dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
		dQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = dQ
		ct = Fn2625(m, b+416, b+400)
		a = m.M
		C = ct
		goto e
	}
aA:
	if aO != aN {
		C = 0
		goto e
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(bz) == base.I32_trunc_sat_f64_u(by))
	goto e
g:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bt
	goto h
c:
	d = base.F64_add(d, float64(1))
	goto q
ak:
	bE = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = bE
	if uint64(ae+-1) < 2 {
		ak = bE
		goto am
	}
	if ae == 0 {
		goto c
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d0
	cw = Fn2518(m, b+336)
	a = m.M
	if cw == 0 {
		goto c
	}
	goto an
al:
	aP = base.I32_wrap_i64(bg)
	aQ = base.I32_wrap_i64(ad)
	if aQ&-129 != 67 {
		goto aB
	}
	if aP&-129 == 67 {
		dV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = dV
		dW = *(*int64)(unsafe.Add(a, uint32(b)+3136))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(b)+1040))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = dY
		cv = Fn2625(m, b+368, b+352)
		a = m.M
		D = cv
		goto f
	}
aB:
	if aQ != aP {
		D = 0
		goto f
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(aj) == base.I32_trunc_sat_f64_u(bC))
	goto f
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	if f != 72 {
		goto aC
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto y
	}
	k = base.I32_trunc_sat_f64_u(d)
aD:
	if 2147483646 < uint32(k) {
		goto z
	}
	if base.F64_ne(d, base.F64_convert_i32_u(k)) != 0 {
		goto z
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aV = base.I32_trunc_sat_f64_u(fe)
	T = e + aV
	cF = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cF) <= uint32(k) {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cG) <= uint32(k) {
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+cH+k<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = o
k:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bk
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eB
	if base.I32_wrap_i64(bk) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aV)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	Fn1614(m, b+912, b+48, k)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
aF:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eE
l:
	aX = 72
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[5]))))
	U = aI * 12
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	cM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	if uint32(cM) <= uint32(E) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6]))) = E + aY
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(E)>>4)))) = uint8(aX)
	r = E
aH:
	F = e + r
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	eF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eG
	aZ = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(aZ)))
	bm = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto m
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aI
	}
	bo = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bo) {
		goto aJ
	}
	bp = bo
aK:
	G = bp
A:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = cS + r
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	if G == 0 {
		goto aL
	}
	br = G
aM:
	*(*int64)(unsafe.Add(a, uint32(a3+cR)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(r)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	eH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = eJ
	Fn1167(m, b+3136, b+16, b)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto c
ap:
	if f&-129 != 67 {
		goto aN
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ea
	Fn1117(m, b+3136, b+272, b+256)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ec
	goto i
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aO
	}
	aR = 0
aP:
	j = aR
	goto aq
aO:
	aR = -1
	goto aP
x:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	Fn1714(m, b+880, b+240, b+224)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto i
ar:
	if n&4398046511104 != 0 {
		aT = b + 3136
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
aN:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eg
	Fn1714(m, b+3136, b+304, b+288)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ei
	goto i
j:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bj
	goto k
aC:
	if f&-129 != 67 {
		goto aQ
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	Fn1117(m, b+3136, b+112, b+96)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eu
	goto l
y:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aR
	}
	aU = 0
aS:
	k = aU
	goto aD
aR:
	aU = -1
	goto aS
z:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	Fn1714(m, b+3136, b+80, b+64)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eo
	goto l
aE:
	if o&4398046511104 != 0 {
		aW = b + 3136
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aQ:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	Fn1714(m, b+3136, b+144, b+128)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eA
	goto l
aG:
	cO = Fn2534(m, aY, aX)
	a = m.M
	r = cO
	goto aH
m:
	G = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto A
aI:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aT:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	a2 = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aU:
	G = base.I64_extend_i32_u(a2) | -2212217395085312
	goto A
aJ:
	bp = 9221120237041090560
	goto aK
B:
	cP = 0
	a0 = Fn2512(m, cP, 4)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	V = a0 + cQ
	bq = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(g, float64(0))
	if uint64(bq) < 4294967296 {
		goto aV
	}
	a1 = 2
aW:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a1
	a2 = a0
	goto aU
aV:
	a1 = 1
	goto aW
aL:
	br = -2243003720663040
	goto aM
aa:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e1
	goto ac
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bd, b, be, bf, f, p, bg, bh, bi, A, B, C, t, q, bj, bk int32
	var c, ac, D, bl, bm, bn, ad, bo, E, u, ae, r, bp, bq, d, af int32
	var F, br, bs, bt, ag, ah, G, bu, H, I, J, bv, bw, ai, v, aj int32
	var bx, by, K, L, N, O, P, ak, Q, R, al, g, bz, bA, bB, am int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, an, h, bN, bO, bP int32
	var ao, bQ, bR, bS, bT, w, ap, i, bU, bV, bW, aq, bX, bY, bZ, b0 int32
	var b1, b2, b3, S, T, U, b4, b5, V, W, X int32
	var e, ar, b6, b7, b8, b9, ca, as, cb, cc, at, au, cd, ce, cf, cg int64
	var av, ch, ci, aw, j, ax, ay, cj, ck, cl, cm, cn, az, co, cp, aA int64
	var k, aB, aC, cq, cr, cs, ct, cu, aD, aE, cv, cw, cx, cy, cz, cA int64
	var cB, cC, aF, aG, cD, cE, cF, cG, l, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, aH, aI, cX, aJ, cY, cZ, c0 int64
	var c1, c2, aK, c3, c4, aL, c5, c6, aM, aN, aO, aP, c7, c8, c9, da int64
	var db, dc, aQ, aR, aS, aT, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, Y, dp, dq, dr, Z, n, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aU, aV, dK, aW, dL, dM int64
	var dN, dO, dP, o, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, aX, aY, d8, aZ, d9, ea, eb, z, ec, ed int64
	var ee, ef, eg, eh, a0, ei, ej, a1, a2, ek, el, em, en, eo, ep, a3 int64
	var a4, eq, er, es, et int64
	var eu, a5, a6, ev, ew, ex, ey, ez, eA, a7, eB, eC, eD, eE, eF, s float64
	var eG, a8, a9, aa, ba, eH, x, y, bb, bc, eI, eJ, ab, eK float64
	bd = m.G0
	b = bd - 3472
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(be-(b+1408)) < 131073 {
		goto q
	}
	Fn935(m, b+1408)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
q:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	p = f + l1
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1456)))
	eu = *(*float64)(unsafe.Add(a, uint32(p)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = e
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	b7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ca
	Fn1720(m, b+1232, b+992, b+976, b+960, b+944)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(as+-1) {
		goto Q
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto r
	}
s:
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = base.I32_wrap_i64(av)
	if t != 33 {
		goto R
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ci
	q = b + 1184
	bj = 0
	bk = m.G0
	c = bk - 48
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ew = *(*float64)(unsafe.Add(a, uint32(b+880)))
	D = ac + base.I32_trunc_sat_f64_u(ew)
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if bl == bj {
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if bm != 0 {
		goto T
	}
S:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
e:
	ay = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	cj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cj
	ad = base.I32_wrap_i64(ay)
	if ad == 33 {
		goto U
	}
	if ad != 6 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665034322607079424
t:
	m.G0 = c + 48
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	bo = Fn2624(m, b+864, 7576, 6)
	a = m.M
	if bo != 0 {
		goto u
	}
c:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bu == 0 {
		goto W
	}
	aD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aD
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	H = b + 16
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I < 6 {
		goto v
	}
	if I&2147483519 == 67 {
		goto v
	}
	eC = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.B2i32(I != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eC) != 0) != 0 {
		J = H
		goto X
	}
v:
	J = b
X:
	cx = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
b:
	m.G0 = b + 3472
	return
a:
	return
r:
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bi == 0 {
		goto Y
	}
	at = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = at
	au = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ce
	A = b + 912
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B < 6 {
		goto w
	}
	if B&2147483519 == 67 {
		goto w
	}
	ev = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ev) != 0) != 0 {
		C = A
		goto Z
	}
w:
	C = b + 896
Z:
	cf = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto b
Q:
	if as == 0 {
		goto s
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cc
	bh = Fn2518(m, b+928)
	a = m.M
	if bh == 0 {
		goto s
	}
	goto r
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
x:
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
	Fn1517(m, b+1376, b+816)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	Fn1517(m, b+1360, b+800)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ai = base.I32_trunc_sat_f64_u(eD)
	v = f + ai
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bx = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eE))))
	if aj == bx {
		goto aa
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if by == 0 {
		goto ab
	}
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aF
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cE
	K = b + 784
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if L < 6 {
		goto y
	}
	if L&2147483519 == 67 {
		goto y
	}
	eF = *(*float64)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eF) != 0) != 0 {
		N = K
		goto ac
	}
y:
	N = b + 768
ac:
	cF = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto b
u:
	ey = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = base.I32_trunc_sat_f64_u(ey)
	if av&4294967295 != 7 {
		goto ad
	}
	if E == 0 {
		goto c
	}
ad:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = base.I32_wrap_i64(az)
	if u == 33 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	ae = base.B2i32(uint32(u&-5) < 3) | base.B2i32(u&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ae)
	if ae == 0 {
		goto z
	}
	goto c
R:
	if uint32(t&-5) < 3 {
		goto c
	}
	if t&-129 == 67 {
		goto c
	}
	goto u
T:
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ac+bn)))
	if j == 0 {
		ax = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
		goto e
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
		goto e
	}
	if j&4398046511104 != 0 {
		Fn2513(m, c+32, j)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
V:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665051914793123840
	goto t
U:
	ck = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cl
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	ex = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ex))
	goto t
z:
	eB = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = base.I32_trunc_sat_f64_u(eB)
	if az&4294967295 != 7 {
		goto x
	}
	if G != 0 {
		goto x
	}
	goto c
ae:
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	r = b + 1168
	bp = 0
	bq = m.G0
	d = bq - 48
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ez = *(*float64)(unsafe.Add(a, uint32(b+848)))
	F = af + base.I32_trunc_sat_f64_u(ez)
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if br == bp {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bs != 0 {
		goto ag
	}
af:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aA
f:
	aC = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	cq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cq
	ag = base.I32_wrap_i64(aC)
	if ag == 33 {
		goto ah
	}
	if ag != 6 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665034322607079424
A:
	m.G0 = d + 48
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cu
	ah = Fn2624(m, b+832, 7576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	if ah != 0 {
		goto aj
	}
	a7 = float64(1)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = a7
	if ah == 0 {
		goto c
	}
	goto z
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = *(*int64)(unsafe.Add(a, uint32(af+bt)))
	if k == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aB
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aB
		goto f
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
		goto f
	}
	if k&4398046511104 != 0 {
		Fn2513(m, d+32, k)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
ai:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665051914793123840
	goto A
ah:
	cr = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	eA = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(eA))
	goto A
aj:
	a7 = float64(0)
	goto ak
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	if aj == 0 {
		goto B
	}
	O = f + G
	P = f + E
	ak = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	Q = -129
	R = 67
	s = float64(0)
al:
	if ak != 72 {
		goto am
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto C
	}
	g = base.I32_trunc_sat_f64_u(s)
an:
	if 2147483646 < uint32(g) {
		goto D
	}
	if base.F64_ne(s, base.F64_convert_i32_u(g)) != 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bz) <= uint32(g) {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(bA) <= uint32(g) {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+bB+g<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = l
h:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aI
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cX
	if base.I32_wrap_i64(aI) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(ai)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cY
	Fn1614(m, b+1328, b+656, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
ap:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c0
i:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c2
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(p)+848)))
	eG = *(*float64)(unsafe.Add(a, uint32(p)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aK
	if aK != 6 {
		goto aq
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	Fn1538(m, b+1104, b+560)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aL+-1) {
		goto ar
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto E
	}
F:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l5)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	Fn1713(m, b+3456, b+448, b+432, b+416)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
G:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = Y
	if 1 < uint64(Y+-1) {
		goto as
	}
	ba = float64(0)
	if base.F64_gt(aa, ba)|base.F64_lt(aa, ba) == 1 {
		goto H
	}
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 0 {
		goto at
	}
	a1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	S = b + 80
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T < 6 {
		goto I
	}
	if T&2147483519 == 67 {
		goto I
	}
	eI = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.B2i32(T != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eI) != 0) != 0 {
		U = S
		goto au
	}
I:
	U = b + 64
au:
	em = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = en
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		goto av
	}
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a3
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = er
	V = b + 48
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W < 6 {
		goto J
	}
	if W&2147483519 == 67 {
		goto J
	}
	eK = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.B2i32(W != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eK) != 0) != 0 {
		X = V
		goto aw
	}
J:
	X = b + 32
aw:
	es = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
g:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aH
	goto h
am:
	if ak&Q != R {
		goto ax
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cO
	Fn1117(m, b+3456, b+720, b+704)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cQ
	goto i
C:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ay
	}
	al = 0
az:
	g = al
	goto an
ay:
	al = -1
	goto az
D:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	Fn1714(m, b+1392, b+688, b+672)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto i
ao:
	if l&4398046511104 != 0 {
		am = b + 3456
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
ax:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cU
	Fn1714(m, b+3456, b+752, b+736)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cW
	goto i
aq:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	Fn2643(m, b+1264, b+640, 67040, 1470248)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aT
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aS
	df = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = di
	Fn1720(m, b+3456, b+624, b+608, b+592, b+576)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto G
E:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	Fn2643(m, b+1296, b+528, 67040, 1172672)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aP
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aO
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	Fn1720(m, b+3456, b+512, b+496, b+480, b+464)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto G
ar:
	if aL == 0 {
		goto F
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	bG = Fn2518(m, b+544)
	a = m.M
	if bG == 0 {
		goto F
	}
	goto E
K:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ab = base.F64_add(eJ, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ab
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(ab, base.F64_convert_i32_u(b4)) != 0 {
		s = ab
		goto al
	}
	goto B
H:
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dr
	eH = *(*float64)(unsafe.Add(a, uint32(p)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eH
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if t != 72 {
		goto aA
	}
	if Z != 1 {
		goto j
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto L
	}
	h = base.I32_trunc_sat_f64_u(x)
aB:
	if 2147483646 < uint32(h) {
		goto M
	}
	if base.F64_ne(x, base.F64_convert_i32_u(h)) != 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bN) <= uint32(h) {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bO) <= uint32(h) {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+bP+h<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = n
l:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aV
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dK
	if base.I32_wrap_i64(aV) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(E)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	Fn1614(m, b+1280, b+288, h)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
aD:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dN
	w = 1
m:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dP
	if u != 72 {
		goto aE
	}
	if w == 0 {
		goto N
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto O
	}
	i = base.I32_trunc_sat_f64_u(y)
aF:
	if 2147483646 < uint32(i) {
		goto P
	}
	if base.F64_ne(y, base.F64_convert_i32_u(i)) != 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bU) <= uint32(i) {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(bV) <= uint32(i) {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+bW+i<<3)))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = o
o:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aY
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d8
	if base.I32_wrap_i64(aY) != 0 {
		goto aH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(G)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	Fn1614(m, b+1248, b+176, i)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
aH:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eb
p:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eh
	Fn1720(m, b+1056, b+160, b+144, b+128, b+112)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(a0+-1) {
		goto aI
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto d
	}
	goto K
as:
	if Y == 0 {
		goto d
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dq
	bM = Fn2518(m, b+400)
	a = m.M
	if bM == 0 {
		goto d
	}
	goto H
k:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aU
	goto l
j:
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dH
	Fn1714(m, b+3456, b+352, b+336)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dJ
	w = base.B2i32(Z == 1)
	goto m
aA:
	if t&Q != R {
		goto j
	}
	if Z != 1 {
		goto j
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dB
	Fn1117(m, b+3456, b+384, b+368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dD
	w = 1
	goto m
L:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aJ
	}
	an = 0
aK:
	h = an
	goto aB
aJ:
	an = -1
	goto aK
M:
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dv
	Fn1714(m, b+3456, b+320, b+304)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dx
	w = 1
	goto m
aC:
	if n&4398046511104 != 0 {
		ao = b + 3456
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
n:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aX
	goto o
N:
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d5
	Fn1714(m, b+3456, b+240, b+224)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d7
	goto p
aE:
	if base.B2i32(u&Q == R)&w != 1 {
		goto N
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dZ
	Fn1117(m, b+3456, b+272, b+256)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d1
	goto p
O:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aL
	}
	ap = 0
aM:
	i = ap
	goto aF
aL:
	ap = -1
	goto aM
P:
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dT
	Fn1714(m, b+3456, b+208, b+192)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dV
	goto p
aG:
	if o&4398046511104 != 0 {
		aq = b + 3456
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
aI:
	if a0 == 0 {
		goto d
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	b2 = Fn2518(m, b+96)
	a = m.M
	if b2 != 0 {
		goto K
	}
	goto d
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b9, b, ca, cb, cc, cd, ce, X, Y, Z, cf, aa, ab, ac, cg, ch int32
	var ci, cj, ck, ad, ae, af, cl, ag, ah, ai, cm, cn, co, cp, cq, aj int32
	var ak, al, cr, cs, am, an, ao, ct, cu, ap, cv, cw, aq, ar, as, cx int32
	var at, au, av, cy, cz, aw, cA, cB, cC, ax, ay, az, cD, cE, cF, cG int32
	var cH, u, aA, cI, cJ, aB, cK, cL, aC, aD, aE, E, v, cM, cN, cO int32
	var cP, g, cQ, aF, w, aG, aH, cR, aI, cS, F, aJ, aK, cT, cU, aL int32
	var cV, cW, cX, cY, aM, aN, aO, G, x, cZ, c0, c1, t, y, aP, c2 int32
	var aQ, c3, H, aR, aS, c4, c5, aT, c6, c7, c8, c9, aU, aV, aW, da int32
	var db, dc, dd, de int32
	var c, aX, aY, df, dg, dh, di, dj, h, dk, dl, aZ, dm, dn, do, dp int64
	var dq, a0, a1, dr, ds, a2, dt, du, dv, dw, dx, a3, dy, dz, dA, dB int64
	var dC, dD, dE, dF, I, a4, a5, dG, dH, a6, dI, dJ, dK, dL, dM, a7 int64
	var dN, dO, dP, dQ, dR, J, dS, dT, a8, a9, ba, dU, dV, dW, dX, dY int64
	var dZ, d0, bb, d1, d2, d3, d4, d5, d6, d7, d8, d9, bc, bd, ea, eb int64
	var ec, ed, ee, be, bf, ef, eg, eh, ei, bg, bh, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, bi, bj, bk, z, ev, ew, ex, bl, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, bm, bn, bo, bp int64
	var bq, A, br, bs, eL, eM, eN, eO, eP, bt, bu, eQ, eR, eS, eT, eU int64
	var eV, eW, eX, bv, bw, bx, by, bz, B, bA, bB, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var i, bC, K, bD, j, bE, L, bF, bG, k, bH, N, bI, l, bJ, O float64
	var bK, bL, bM, f, n, bN, P, bO, o, bP, Q, bQ, fj, bR, p, bS float64
	var R, bT, q, bU, S, bV, fk, fl, bW, C, bX, r, bY, T, bZ, b0 float64
	var U, b1, V, b2, b3, fm, b4, fn, D, b5, fo, fp, b6, d, e, s float64
	var b7, W, b8 float64
	_ = cr
	b9 = m.G0
	b = b9 - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+1376)) < 131073 {
		goto e
	}
	Fn935(m, b+1376)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc == 0 {
		goto o
	}
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aX
	aY = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aY
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aX
	Fn1170(m, l0, b+944, b+928, -1595575382)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if dh == 1 {
		X = l0
		goto p
	}
	di = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dj
	Fn1032(m, b+1104, b+912)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	X = b + 1104
p:
	i = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
r:
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if h == 1 {
		aa = l4
		goto s
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dl
	Fn1032(m, b+1088, b+896)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aa = b + 1088
s:
	j = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
u:
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(ac | Z)
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	Fn1562(m, b+1136, b+880, 88040, b+864, 1140056, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dq
	Fn2643(m, b+1136, b+848, 87824, 1140128)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a0
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = bG
	switch base.I32_wrap_i64(a0) {
	case 0:
		goto v
	default:
	case 7:
		goto w
	}
x:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a1
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ds
	a2 = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	Fn1170(m, b+1312, b+832, b+816, -1595575382)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if dt == 1 {
		ad = b + 1312
		goto y
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dv
	Fn1032(m, b+1104, b+800)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ad = b + 1104
y:
	k = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
A:
	if h == 1 {
		ag = l4
		goto B
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dx
	Fn1032(m, b+1088, b+784)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ag = b + 1088
B:
	l = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(ai | af)
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a3
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a3
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dA
	Fn1562(m, b+1136, b+768, 88040, b+752, 1140200, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 0
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dE
	Fn2643(m, b+1136, b+736, 4488, 1140272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bL
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	bM = bL
	I = dF
	f = float64(0)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = I
	switch base.I32_wrap_i64(I) {
	case 0:
		goto G
	default:
	case 7:
		goto H
	}
I:
	a4 = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	Fn1170(m, b+1136, b+288, b+272, 652843861)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a6
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dI
	if a6 == 1 {
		aj = b + 1312
		goto J
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dK
	Fn1032(m, b+1104, b+256)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aj = b + 1104
J:
	n = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
L:
	cr = base.B2i32(h == 1)
	if h == 1 {
		am = l4
		goto M
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dM
	Fn1032(m, b+1088, b+240)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	am = b + 1088
M:
	o = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(ao | al)
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a7
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dP
	Fn1562(m, b+1136, b+224, 88024, b+208, 1140344, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	Fn2643(m, b+1136, b+192, 87824, 1140416)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = J
	dT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dT
	a8 = J & 4294967295
	if a8 != 7 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	ap = base.I32_trunc_sat_f64_u(fj)
	if ap != 0 {
		goto Q
	}
	bR = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bR
	if ap != 0 {
		goto f
	}
S:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d6
	Fn2643(m, b+1136, b+80, 87784, 1140560)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	fl = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aw = base.B2i32(d7 == 1) & base.F64_eq(fl, float64(22))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(aw)
	if aw != 1 {
		b2 = f
		goto T
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	Fn2643(m, b+1136, b+64, 87856, 1140632)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bc
	*(*float64)(unsafe.Add(a, uint32(l2))) = bW
	bd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bd
	C = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(bc) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bW) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = C
	bX = float64(0)
	if base.F64_gt(C, bX)|base.F64_lt(C, bX) != 0 {
		U = C
		bf = bd
		goto U
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	Fn2643(m, b+1264, b+48, 90656, 1140704)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if ec == 1 {
		ax = b + 1264
		goto V
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ee
	Fn1032(m, b+1136, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ax = b + 1136
V:
	r = *(*float64)(unsafe.Add(a, uint32(ax)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
X:
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = be
	b0 = base.F64_convert_i32_u(az & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = b0
	U = b0
	bf = be
U:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eg
	if 1 < uint64(bf+-1) {
		goto Y
	}
	b1 = float64(0)
	if base.F64_gt(U, b1)|base.F64_lt(U, b1) != 1 {
		goto g
	}
	V = f
h:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ek
	b2 = V
T:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l2))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	Fn2643(m, b+1136, b, 4488, 1140776)
	a = m.M
	cE = m.ExcPending
	if cE == 0 {
		b3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
		*(*float64)(unsafe.Add(a, uint32(b)+1328)) = b3
		ep = *(*int64)(unsafe.Add(a, uint32(b)+1144))
		bM = b3
		I = ep
		f = b2
		goto F
	}
a:
	return
Z:
	Fn2532(m, 42, 67560)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2532(m, 42, 67560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn2532(m, 42, 67560)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		Y = 0
		goto ab
	}
	bC = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bC)), i)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ac
	}
	bD = K
ad:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
ab:
	Z = Y
	goto r
ac:
	bD = base.F64_add(K, bC)
	goto ad
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ab = 0
		goto ae
	}
	bE = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bE)), j)
	if base.F64_lt(L, float64(0)) != 0 {
		goto af
	}
	bF = L
ag:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
ae:
	ac = ab
	goto u
af:
	bF = base.F64_add(L, bE)
	goto ag
w:
	if base.I32_trunc_sat_f64_u(bG) == 0 {
		goto E
	}
	goto x
v:
	Fn2532(m, 42, 67560)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ae = 0
		goto ah
	}
	bH = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bH)), k)
	if base.F64_lt(N, float64(0)) != 0 {
		goto ai
	}
	bI = N
aj:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bI))
ah:
	af = ae
	goto A
ai:
	bI = base.F64_add(N, bH)
	goto aj
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ah = 0
		goto ak
	}
	bJ = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bJ)), l)
	if base.F64_lt(O, float64(0)) != 0 {
		goto al
	}
	bK = O
am:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bK))
ak:
	ai = ah
	goto D
al:
	bK = base.F64_add(O, bJ)
	goto am
an:
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = er
	Fn2643(m, b+1136, b+720, 87784, 1140848)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if es != 1 {
		goto i
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(fm, float64(3)) != 0 {
		goto i
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eu
	Fn2643(m, b+1136, b+704, 87856, 1140920)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bi
	b4 = float64(0)
	if base.F64_gt(f, b4)|base.F64_lt(f, b4) != 1 {
		D = f
		goto ao
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fn = *(*float64)(unsafe.Add(a, uint32(l3)))
	D = base.F64_convert_i32_u(base.B2i32(cH != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fn) != 0))
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = D
	b5 = float64(0)
	if base.F64_gt(D, b5)|base.F64_lt(D, b5) != 1 {
		goto ap
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = u + l1
	fo = *(*float64)(unsafe.Add(a, uint32(aA)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = fo
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bk
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ex
	Fn1713(m, b+1136, b+688, b+672, b+656)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bl
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ey
	if bl == 1 {
		aB = b + 1264
		goto aq
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eA
	Fn1032(m, b+1136, b+640)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = b + 1136
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	fp = *(*float64)(unsafe.Add(a, uint32(aB)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_sub(float64(31), fp)
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eC
	Fn2643(m, b+1248, b+624, 90672, 1140992)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eG
	Fn1714(m, b+1360, b+608, b+592)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if aC == 72 {
		goto ar
	}
	if aC != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(b6) != 0 {
		goto j
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eI
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[5]))))
	E = aD * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if uint32(cM) <= uint32(v) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = v + aE
	cN = *(*int32)(unsafe.Add(a, _consts[8]))
	cO = 72
	*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(v)>>4)))) = uint8(cO)
	g = v
at:
	cQ = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aF + g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	aG = g + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, aF+aG, int32(0), int32(32))
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eK
	aH = b + 464
	d = *(*float64)(unsafe.Add(a, uint32(aH)))
	bm = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	bn = bm + -1
	if 3 < uint64(bn) {
		goto b
	}
	switch base.I32_wrap_i64(bn) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto au
	}
	bo = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bo) {
		goto av
	}
	bp = bo
aw:
	A = bp
k:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = cU + g
	*(*int32)(unsafe.Add(a, uint32(aL))) = 1
	if A == 0 {
		goto ax
	}
	br = A
ay:
	*(*int64)(unsafe.Add(a, uint32(aL+cT)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(u+g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(g)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eP
	Fn1716(m, b+1136, b+448, b+432, b+416)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
c:
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fa
	if h == 1 {
		aU = l4
		goto az
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fc
	Fn1032(m, b+1136, b+336)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aU = b + 1136
az:
	s = *(*float64)(unsafe.Add(a, uint32(aU)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	aW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_s(aW | 536870912)
	da = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if da == 0 {
		goto Z
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fg
	Fn1562(m, b+1200, b+320, 90368, b+304, 1141136, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
ap:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
aC:
	m.G0 = b + 3424
	return
H:
	if base.I32_trunc_sat_f64_u(bM) == 0 {
		goto an
	}
	goto I
G:
	Fn2532(m, 42, 67560)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ak = 0
		goto aD
	}
	bN = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bN)), n)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aE
	}
	bO = P
aF:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bO))
aD:
	al = ak
	goto L
aE:
	bO = base.F64_add(P, bN)
	goto aF
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		an = 0
		goto aG
	}
	bP = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bP)), o)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aH
	}
	bQ = Q
aI:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
aG:
	ao = an
	goto O
aH:
	bQ = base.F64_add(Q, bP)
	goto aI
f:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a9
	ba = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ba
	dU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	Fn1170(m, b+1296, b+176, b+160, 652843861)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dW == 1 {
		aq = b + 1296
		goto aJ
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dY
	Fn1032(m, b+1104, b+144)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aq = b + 1104
aJ:
	p = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aK
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aL:
	if h == 1 {
		at = l4
		goto aM
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d0
	Fn1032(m, b+1088, b+128)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	at = b + 1088
aM:
	q = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aN
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aO:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(av | as)
	d1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn1562(m, b+1136, b+112, 88024, b+96, 1140488, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d4
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = fk
	goto S
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4607182418800017408
	if a8 == 0 {
		goto aa
	}
	goto f
Q:
	bR = float64(1)
	goto R
aK:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ar = 0
		goto aP
	}
	bS = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bS)), p)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aQ
	}
	bT = R
aR:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bT))
aP:
	as = ar
	goto aL
aQ:
	bT = base.F64_add(R, bS)
	goto aR
aN:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		au = 0
		goto aS
	}
	bU = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bU)), q)
	if base.F64_lt(S, float64(0)) != 0 {
		goto aT
	}
	bV = S
aU:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bV))
aS:
	av = au
	goto aO
aT:
	bV = base.F64_add(S, bU)
	goto aU
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ay = 0
		goto aV
	}
	bY = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bY)), r)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aW
	}
	bZ = T
aX:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bZ))
aV:
	az = ay
	goto X
aW:
	bZ = base.F64_add(T, bY)
	goto aX
g:
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bg
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bg
	V = float64(1)
	goto h
Y:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei
	cD = Fn2518(m, b+16)
	a = m.M
	if cD != 0 {
		V = f
		goto h
	}
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto aC
j:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e2
	Fn2643(m, b+1168, b+400, 68512, 1468880)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e8
	Fn1713(m, b+1232, b+384, b+368, b+352)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto c
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(b6))+12))
	if cW == 0 {
		goto aY
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	Fn2643(m, b+1184, b+576, 68512, 1141064)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eV
	Fn1713(m, b+1216, b+560, b+544, b+528)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto c
as:
	cP = Fn2534(m, aE, 72)
	a = m.M
	g = cP
	goto at
b:
	A = bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto k
au:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
aZ:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto l
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
a0:
	A = base.I64_extend_i32_u(aK) | -2212217395085312
	goto k
av:
	bp = 9221120237041090560
	goto aw
l:
	cR = 0
	aI = Fn2512(m, cR, 4)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aI + cS
	bq = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(d, float64(0))
	if uint64(bq) < 4294967296 {
		goto a1
	}
	aJ = 2
a2:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aJ
	aK = aI
	goto a0
a1:
	aJ = 1
	goto a2
ax:
	br = -2243003720663040
	goto ay
aY:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aN = 72
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[5]))))
	G = aM * 12
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if uint32(cZ) <= uint32(x) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = x + aO
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(c0+int32(uint32(x)>>4)))) = uint8(aN)
	t = x
a4:
	y = u + t
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eX
	aP = b + 512
	e = *(*float64)(unsafe.Add(a, uint32(aP)))
	bv = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	bw = bv + -1
	if 3 < uint64(bw) {
		goto d
	}
	switch base.I32_wrap_i64(bw) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto a5
	}
	bx = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bx) {
		goto a6
	}
	by = bx
a7:
	B = by
m:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = c5 + t
	*(*int32)(unsafe.Add(a, uint32(aT))) = 1
	if B == 0 {
		goto a8
	}
	bA = B
a9:
	*(*int64)(unsafe.Add(a, uint32(aT+c4)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(t)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e0
	Fn1167(m, b+1216, b+496, b+480)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto c
a3:
	c1 = Fn2534(m, aO, aN)
	a = m.M
	t = c1
	goto a4
d:
	B = bv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
a5:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
ba:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	aS = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
bb:
	B = base.I64_extend_i32_u(aS) | -2212217395085312
	goto m
a6:
	by = 9221120237041090560
	goto a7
n:
	c2 = 0
	aQ = Fn2512(m, c2, 4)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aQ + c3
	bz = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(e, float64(0))
	if uint64(bz) < 4294967296 {
		goto bc
	}
	aR = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aR
	aS = aQ
	goto bb
bc:
	aR = 1
	goto bd
a8:
	bA = -2243003720663040
	goto a9
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aV = 0
		goto be
	}
	b7 = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), b7)), s)
	if base.F64_lt(W, float64(0)) != 0 {
		goto bf
	}
	b8 = W
bg:
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
be:
	aW = aV
	goto aB
bf:
	b8 = base.F64_add(W, b7)
	goto bg
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bQ, b, bR, bS, e, f, bT, ao, bU, bV, bW, ap, bX, aq, bY, ar int32
	var as, bZ, at, b0, au, b1, b2, b3, b4, b5, b6, av, b7, aw, ax, N int32
	var t, b8, b9, ca, cb, u, cc, cd, v, ay, az, aA, k, ce, cf, aB int32
	var cg, ch, g, ci, l, O, aC, P, cj, ck, cl, Q, R, S, cm, cn int32
	var aD, aE, co, aF, aG, T, w, cp, cq, cr, cs, n, ct, aH, x, aI int32
	var aJ, cu, aK, aL, U, y, cv, cw, cx, cy, z, cz, cA, A, aM, aN int32
	var aO, o, cB, cC, aP, cD, cE, h, cF, p, V, aQ, W, cG, cH, cI int32
	var X, Y, Z, cJ, cK, aR, aS, cL, aT, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, aU, aV, aW, aa, B, cV, cW, cX, q, C, aX, cY, aY, cZ int32
	var ab, aZ, a0, c0, c1, a1, c2, c3, a2, c4, a3, D, c5, c6, c7, E int32
	var a4, c8, c9, da, a5, F, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var ac, ad, ae, dl int32
	var c, a6, a7, dm, dn, a8, G, do, dp, af, dq, H, a9, r, ba, dr int64
	var ag, bb, ds, dt, ah, bc, du, dv, ai, dw, dx, dy, I, dz, bd, be int64
	var bf, bg, dA, dB, dC, dD, J, dE, dF, dG, dH, bh, bi, dI, dJ, dK int64
	var dL, dM, dN, dO, bj, bk, dP, bl, dQ, dR, dS, aj, bm, ak, dT, dU int64
	var K, al, dV, dW, bn, bo, dX, bp, dY, dZ, d0, d1, d2, bq, d3, d4 int64
	var d5, d6, d7, d8, d9, am, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var br, bs, ek, el, em, en, bt, bu, eo, ep, bv, bw, eq, er, bx, by int64
	var bz, bA, bB, L, bC, i, bD, es, bE, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, bF, an, eR, bG, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, bH, fp, fq, fr, fs, ft, fu, bI, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, bJ, bK, fK, fL, fM, fN, bL, fO, fP, fQ, fR, fS, bM, fT, bN float64
	var bO, fU, fV, d, fW, s, fX, fY, j, fZ, f0, bP, f1, f2 float64
	bQ = m.G0
	b = bQ - 3360
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bR-(b+1312)) < 131073 {
		goto f
	}
	Fn935(m, b+1312)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + l1
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	fJ = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a6
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dm
	Fn2643(m, b+1232, b+944, 87960, 1269944)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dn
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a8
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	G = a8 & 4294967295
	if G == 7 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
x:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dp
	Fn2643(m, b+1248, b+928, 89024, 1270016)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dq
	if base.B2i32(af == 0) == 0 {
		H = af
		goto g
	}
	r = 0
y:
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	fL = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ba
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dr
	Fn2643(m, b+1056, b+912, 87824, 1270088)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bb
	if base.I32_wrap_i64(ag) == 7 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
A:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dt
	Fn2643(m, b+1056, b+896, 87960, 1270160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bc
	if base.I32_wrap_i64(ah) == 7 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4607182418800017408
C:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dv
	Fn2643(m, b+1200, b+880, 89024, 1270232)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ai
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dw
	if ai != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 0
	ak = r
h:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dU
	K = ak
i:
	if K != 0 {
		al = K
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 4607182418800017408
E:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<1)+uint32(_consts[5]))))
	T = aF * 12
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	cp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	if uint32(cp) <= uint32(w) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6]))) = w + aG
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	cr = 72
	*(*uint8)(unsafe.Add(a, uint32(cq+int32(uint32(w)>>4)))) = uint8(cr)
	n = w
G:
	ct = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aH + n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	aI = n + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, aH+aI, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+n))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	bM = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bM
	aJ = b + 1056
	cu = 2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[5]))))
	U = aK * 12
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6])))
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	if uint32(cv) <= uint32(y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[6]))) = y + aL
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	cx = 7
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(y)>>4)))) = uint8(cx)
	z = y
I:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_convert_i32_u(z)
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	A = cA + z
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(cu)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cz)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = 65536
	aM = z + 16
	aN = 2147483647
	if uint32(aM) < uint32(aN) {
		goto J
	}
	aO = aN
K:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aO
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dW
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	o = e + base.I32_trunc_sat_f64_u(fT)
	cB = 328
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(cB)
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = bM
	cC = 2
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cC)
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if aP != 0 {
		goto L
	}
	cD = 0
	cE = m.G0
	h = cE - 32
	m.G0 = h
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[14])))
	V = Fn2603(m, p, p)
	a = m.M
	aQ = p << 3
	if aQ == cD {
		goto M
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	cG = *(*int32)(unsafe.Add(a, uint32(W+V)+4))
	base.MemoryCopy(m, W+cG, W+100576, aQ)
M:
	if p < 1 {
		goto N
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	X = 100576
	Y = cH
	Z = cI
O:
	bn = *(*int64)(unsafe.Add(a, uint32(Z+X)))
	if bn&-8796093022208 != -1618481116086272 {
		aR = Z
		goto P
	}
	cJ = Fn2612(m, base.I32_wrap_i64(bn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(cJ)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bo
	dX = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = dX
	Fn2609(m, V, Y, h)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = cK
P:
	aS = Y + 1
	if p != aS {
		X = X + 8
		Y = aS
		Z = aR
		goto O
	}
N:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(V)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d0
	Fn1487(m, b+1056, b+640, 1065320, b+624)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
Q:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d2
j:
	bN = base.F64_convert_i32_u(l1)
	if G == 7 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = 0
	am = G
k:
	if base.I32_wrap_i64(am) == 0 {
		goto S
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ed
	Fn1562(m, b+1264, b+576, 89024, b+560, 1270520, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ef
	Fn2643(m, b+1056, b+544, 73896, 1270592)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ej
	Fn2643(m, b+1056, b+528, 30856, 1270664)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bs
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = br
	Fn1714(m, b+1280, b+512, b+496)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if cS != 0 {
		goto b
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(fV) != 0 {
		goto b
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	Fn2643(m, b+1056, b+480, 73896, 1270736)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bt
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ep
	Fn2643(m, b+1056, b+464, 30856, 1270808)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bv
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aV = 72
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[5]))))
	aa = aU * 12
	B = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	if uint32(cV) <= uint32(B) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6]))) = B + aW
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(B)>>4)))) = uint8(aV)
	q = B
U:
	C = e + q
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = er
	aX = b + 448
	d = *(*float64)(unsafe.Add(a, uint32(aX)))
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	by = bx + -1
	if 3 < uint64(by) {
		goto d
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto V
	}
	bz = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bz) {
		goto W
	}
	bA = bz
X:
	L = bA
l:
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = c1 + q
	*(*int32)(unsafe.Add(a, uint32(a1))) = 1
	if L == 0 {
		goto Y
	}
	bC = L
Z:
	*(*int64)(unsafe.Add(a, uint32(a1+c0)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	es = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = es
	Fn1392(m, b+1184, b+432, b+416, b+400)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1256)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if c3 != 1 {
		goto aa
	}
	a2 = base.I32_wrap_i64(bE)
	if a2 == 72 {
		goto ab
	}
	if a2 != 0 {
		goto ac
	}
	Fn2532(m, 42, 67560)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fo
	Fn2643(m, b+1056, b+192, 30856, 1270880)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bH
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fp
	if base.I32_wrap_i64(bH) != 1 {
		goto ad
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fr
ae:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fu
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_add(f1, float64(1))
	if base.I32_wrap_i64(bI) == 0 {
		goto af
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fy
	Fn1562(m, b+1056, b+160, 30856, b+144, 1270952, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fA
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dk == 0 {
		goto ag
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fE
	ac = b + 128
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad < 6 {
		goto m
	}
	if ad&2147483519 == 67 {
		goto m
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.B2i32(ad != 7)|base.B2i32(base.I32_trunc_sat_f64_u(f2) != 0) != 0 {
		ae = ac
		goto ah
	}
m:
	ae = b + 112
ah:
	fF = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
ai:
	m.G0 = b + 3360
	return
aj:
	Fn2532(m, 42, 67560)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2532(m, 42, 67560)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2532(m, 42, 67560)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn2532(m, 42, 68376)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if al != 7 {
		goto j
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(fS) != 0 {
		goto j
	}
	goto E
g:
	a9 = 7
	if H != a9 {
		al = H
		goto c
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(fK) != 0 {
		al = H
		goto c
	}
	r = a9
	goto y
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	ao = base.I32_trunc_sat_f64_u(bJ)
	if ao != 0 {
		goto al
	}
	bK = float64(0)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bK
	if ao == 0 {
		H = a7
		goto g
	}
	goto x
al:
	bK = float64(1)
	goto am
z:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(fM) != 0 {
		goto A
	}
	K = r
	goto i
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	ap = base.I32_trunc_sat_f64_u(fN)
	if ap != 0 {
		goto an
	}
	bL = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bL
	if ap != 0 {
		goto C
	}
	K = r
	goto i
an:
	bL = float64(1)
	goto ao
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 2
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aq = base.B2i32(ai != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fO) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aq)
	if aq != 1 {
		ak = r
		goto h
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dy
	Fn2643(m, b+1168, b+864, 73896, 1270304)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dz
	if I == 0 {
		goto n
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	ar = base.I32_trunc_sat_f64_u(fP)
	if I != 7 {
		goto ap
	}
	if ar == 0 {
		goto n
	}
ap:
	as = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[15]))
	at = Fn2512(m, as, 6)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	au = at + b0
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ + 404
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(at)
	if base.I32_wrap_i64(I) != 72 {
		goto aq
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+ar)+12))
	if b1 == 0 {
		goto ar
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bd
	Fn2643(m, b+1104, b+784, 68896, 1270376)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dD
	Fn1713(m, b+1056, b+768, b+752, b+736)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
o:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	av = b + 1120
	b7 = 2
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[5]))))
	N = aw * 12
	t = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	if uint32(b8) <= uint32(t) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))) = t + ax
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ca = 7
	*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(t)>>4)))) = uint8(ca)
	u = t
at:
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_convert_i32_u(u)
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	v = cd + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(b7)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cc)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ay = u + 16
	az = 2147483647
	if uint32(ay) < uint32(az) {
		goto au
	}
	aA = az
av:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	k = e + base.I32_trunc_sat_f64_u(fR)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dO)
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = fQ
	cf = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cf)
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if aB != 0 {
		goto aw
	}
	cg = 0
	ch = m.G0
	g = ch - 32
	m.G0 = g
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[17])))
	O = Fn2603(m, l, l)
	a = m.M
	aC = l << 3
	if aC == cg {
		goto ax
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*int32)(unsafe.Add(a, uint32(P+O)+4))
	base.MemoryCopy(m, P+cj, P+100544, aC)
ax:
	if l < 1 {
		goto ay
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = 100544
	R = ck
	S = cl
az:
	bj = *(*int64)(unsafe.Add(a, uint32(S+Q)))
	if bj&-8796093022208 != -1618481116086272 {
		aD = S
		goto aA
	}
	cm = Fn2612(m, base.I32_wrap_i64(bj))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(cm)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	dP = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dP
	Fn2609(m, O, R, g)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = cn
aA:
	aE = R + 1
	if l != aE {
		Q = Q + 8
		R = aE
		S = aD
		goto az
	}
ay:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(O)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bl
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	Fn1487(m, b+1056, b+672, 1065248, b+656)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
aB:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aj
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aj
	ak = aj
	goto h
aq:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bh
	Fn2643(m, b+1072, b+848, 68896, 1476368)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	Fn1713(m, b+1056, b+832, b+816, b+800)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto o
ar:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = J
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	Fn1257(m, b+1056, b+720, b+704, b+688)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto o
as:
	cb = Fn2534(m, ax, 7)
	a = m.M
	u = cb
	goto at
au:
	aA = ay
	goto av
aw:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aB)
	goto aB
F:
	cs = Fn2534(m, aG, 72)
	a = m.M
	n = cs
	goto G
H:
	cy = Fn2534(m, aL, 7)
	a = m.M
	z = cy
	goto I
J:
	aO = aM
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aP)
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	aT = base.I32_trunc_sat_f64_u(bJ)
	if aT != 0 {
		goto aC
	}
	bO = float64(1)
aD:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bO
	if aT != 0 {
		am = G
		goto k
	}
	Fn651(m, b+1280)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bN
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2736)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bq
	fU = *(*float64)(unsafe.Add(a, uint32(f)+2728))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = fU
	if bq == 0 {
		goto ak
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d6
	Fn1562(m, b+1056, b+608, 87960, b+592, 1270448, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d8
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	am = d9
	goto k
aC:
	bO = float64(0)
	goto aD
T:
	cX = Fn2534(m, aW, aV)
	a = m.M
	q = cX
	goto U
d:
	L = bx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
V:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aE
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
aE:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aF:
	L = base.I64_extend_i32_u(a0) | -2212217395085312
	goto l
W:
	bA = 9221120237041090560
	goto X
p:
	cY = 0
	aY = Fn2512(m, cY, 4)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aY + cZ
	bB = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(ab))) = base.F64_lt(d, float64(0))
	if uint64(bB) < 4294967296 {
		goto aG
	}
	aZ = 2
aH:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aZ
	a0 = aY
	goto aF
aG:
	aZ = 1
	goto aH
Y:
	bC = -2243003720663040
	goto Z
e:
	bF = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a4 = base.I32_wrap_i64(an)
	j = float64(0)
aI:
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bG
	if eR != bG {
		goto aJ
	}
	if base.F64_lt(j, fX) != 0 {
		goto q
	}
	goto b
aa:
	if bE == 0 {
		goto aj
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eQ
	Fn1157(m, b+1088, b+384, b+368, b+352)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	E = b + 1088
	goto e
ac:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	Fn1157(m, b+1152, b+272, b+256, b+240)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	E = b + 1152
	goto e
ab:
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto r
	}
	D = base.I32_trunc_sat_f64_u(s)
aK:
	if 2147483646 < uint32(D) {
		goto s
	}
	if base.F64_ne(s, base.F64_convert_i32_u(D)) != 0 {
		goto s
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eu
	Fn2609(m, base.I32_trunc_sat_f64_u(fW), D, b+288)
	a = m.M
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ew
aL:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eE
	E = b + 1152
	goto e
r:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aM
	}
	a3 = 0
aN:
	D = a3
	goto aK
aM:
	a3 = -1
	goto aN
s:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eC
	Fn1157(m, b+1136, b+336, b+320, b+304)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aL
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bN
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3008)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eW
	fZ = *(*float64)(unsafe.Add(a, uint32(f)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = fZ
	if a4 == 72 {
		goto aO
	}
	if a4 != 0 {
		goto aP
	}
	Fn2532(m, 42, 67560)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	c8 = Fn2637(m, b+224, b+208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != -1 {
		goto b
	}
	goto q
t:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fm
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bP = base.F64_add(f0, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = bP
	j = bP
	goto aI
aP:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fg
	Fn1157(m, b+1056, b+32, b+16, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fi
	goto t
aO:
	if base.F64_gt(j, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto u
	}
	F = base.I32_trunc_sat_f64_u(j)
aQ:
	if 2147483646 < uint32(F) {
		goto v
	}
	if base.F64_ne(j, base.F64_convert_i32_u(F)) != 0 {
		goto v
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	Fn2609(m, base.I32_trunc_sat_f64_u(fY), F, b+48)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e0
aR:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fa
	goto t
u:
	if base.F64_gt(j, float64(0)) != 0 {
		goto aS
	}
	a5 = 0
aT:
	F = a5
	goto aQ
aS:
	a5 = -1
	goto aT
v:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e6
	Fn1157(m, b+1056, b+96, b+80, b+64)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e8
	goto aR
ad:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ft
	Fn1020(m, b+1056, b+176)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ae
af:
	Fn2532(m, 42, 67560)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto ai
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, aZ, c, a0, l, a1, G, a2, a3, H, I, J int32
	var a4, K, L, N, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, n, bn, bo, o, bp, bq, br, bs, bt int32
	var O, bu, p, bv, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, q, bR, bS, r, bT, bU int32
	var bV, bW, s, bX, bY, g, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, t, u, v, ci int32
	var d, P, cj, ck, cl, cm, cn, w, Q, R, j, co, cp, cq, cr, cs int64
	var ct, cu, k, S, cv, cw, cx, cy, cz, cA, cB, cC, x, T, U, cD int64
	var cE, cF, cG, cH, cI, V, W, cJ, cK, X, Y, cL, cM, cN, cO, cP int64
	var cQ, Z, cR, cS, aa, cT, cU, cV, cW, cX, cY, ab, cZ, c0, c1, c2 int64
	var ac, ad, ae, c3, c4, af, c5, ag, ah, c6, c7, c8, c9, da, db, ai int64
	var aj, dc, dd, y, de, ak, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, al, du, dv, am, an, dw, dx, ao, dy, dz, ap int64
	var dA, dB, dC, dD, aq, z, ar, as, dE, dF, dG, dH, dI, dJ, at, au int64
	var dK, dL, av, dM, aw, dN, dO, ax, dP, dQ, ay, az, dR, dS, dT, dU int64
	var aA, aB, dV, dW, dX, dY, dZ, d0, d1, d2, aC, d3, d4, aD, d5, d6 int64
	var aE, d7, d8, aF, aG, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em int64
	var en, aH, A, aI, eo, aJ, ep, h, aK, B, aL, eq, i, aM, C, aN float64
	var er, D, es, et, eu, ev, E, aO, aP, aQ, aR, ew, ex, ey, ez, aS float64
	var aT, F, eA, eB, eC, eD, aU, eE float64
	aV = m.G0
	b = aV - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1440)) < 131073 {
		goto i
	}
	Fn935(m, b+1440)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	d = 0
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
	Fn650(m, b+1424, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	c = aZ + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	en = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cj
	Fn2643(m, b+1360, b+896, 99096, 1265408)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	aH = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aH
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(l) & 255
	if 1 < uint32((l+-1)&255) {
		goto t
	}
	aI = float64(0)
	if base.F64_gt(A, aI)|base.F64_lt(A, aI) == 1 {
		goto j
	}
k:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3264)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ap
	ez = *(*float64)(unsafe.Add(a, uint32(c)+3256))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ez
	if ap != 1 {
		goto u
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = dB
v:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aq
	aS = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	aT = base.F64_add(aS, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aT
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3264)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(c)+3256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aS
	F = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if z&-129 != 67 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(F)
	bB = *(*int32)(unsafe.Add(a, _consts[18]))
	if bB != f {
		goto w
	}
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = bC
w:
	bD = *(*int32)(unsafe.Add(a, _consts[20]))
	if bD != f {
		goto x
	}
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = bE
x:
	bF = *(*int32)(unsafe.Add(a, _consts[22]))
	if bF != f {
		goto y
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bG
y:
	bH = *(*int32)(unsafe.Add(a, _consts[24]))
	if bH != f {
		goto z
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bI
z:
	bJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if bJ != f {
		goto A
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = bK
A:
	bL = *(*int32)(unsafe.Add(a, _consts[28]))
	if bL != f {
		goto B
	}
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = bM
B:
	bN = *(*int32)(unsafe.Add(a, _consts[30]))
	if bN != f {
		goto C
	}
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bO
C:
	bP = *(*int32)(unsafe.Add(a, _consts[32]))
	if bP != f {
		goto l
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bQ
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = z
	q = base.I32_wrap_i64(z)
	if q < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(F) == 0)&base.B2i32(q == 7) != 0 {
		goto b
	}
	if q|128 == 195 {
		goto b
	}
	ar = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn1158(m, b+3488, b+304, b+288)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dH
D:
	at = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dL
	Fn1199(m, b+3488, b+272, b+256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = av
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dM
	r = base.I32_wrap_i64(av)
	if r < 6 {
		goto c
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eA) == 0) != 0 {
		goto c
	}
	if r|128 == 195 {
		goto c
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aw
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	ax = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aw
	Fn1158(m, b+1280, b+240, b+224)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
E:
	ay = 4681618806244638720
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	Fn1199(m, b+3488, b+208, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dU
	aA = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	Fn1439(m, b+1248, b+176, b+160)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if dX != 1 {
		goto m
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if dY != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_add(eB, eC)
d:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d6
F:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	aF = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1199(m, b+1408, b+80, b+64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
G:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if aG&-129 != 67 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(aU)
	bZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if bZ != g {
		goto H
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = b0
H:
	b1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if b1 != g {
		goto I
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = b2
I:
	b3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b3 != g {
		goto J
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = b4
J:
	b5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b5 != g {
		goto K
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b6
K:
	b7 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b7 != g {
		goto L
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = b8
L:
	b9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b9 != g {
		goto M
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = ca
M:
	cb = *(*int32)(unsafe.Add(a, _consts[30]))
	if cb != g {
		goto N
	}
	cc = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = cc
N:
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	if cd != g {
		goto n
	}
	ce = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ce
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aU
	cf = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if cf == 0 {
		goto O
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	Fn1562(m, b+3488, b+48, 87936, b+32, 1265480, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ee
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ch == 0 {
		goto P
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ei
	t = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto o
	}
	if u&2147483519 == 67 {
		goto o
	}
	eE = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eE) != 0) != 0 {
		v = t
		goto Q
	}
o:
	v = b
Q:
	ej = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
R:
	m.G0 = b + 3504
	return
a:
	return
j:
	eo = *(*float64)(unsafe.Add(a, uint32(c)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eo
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1920)))
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(c)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aH
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(G) & 255
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	ep = *(*float64)(unsafe.Add(a, uint32(c)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j
	co = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Q
	Fn1713(m, b+1296, b+864, b+848, b+832)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if cp == 1 {
		H = b + 1376
		goto S
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cr
	Fn1032(m, b+3488, b+816)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	H = b + 3488
S:
	h = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
U:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if cs == 1 {
		K = b + 1296
		goto V
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cu
	Fn1032(m, b+1184, b+800)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = b + 1184
V:
	eq = *(*float64)(unsafe.Add(a, uint32(K)))
	i = base.F64_add(base.F64_sub(float64(32), eq), float64(-1))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_s(J & base.I32_rotl(int32(-2), N))
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	S = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cv
	Fn1439(m, b+1264, b+784, b+768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if cw != 1 {
		goto p
	}
	if G&255 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	er = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(aJ, er)
Y:
	D = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	x = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if x&-129 != 67 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(D)
	a7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a7 != e {
		goto Z
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = a8
Z:
	a9 = *(*int32)(unsafe.Add(a, _consts[20]))
	if a9 != e {
		goto aa
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ba
aa:
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	if bb != e {
		goto ab
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bc
ab:
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	if bd != e {
		goto ac
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = be
ac:
	bf = *(*int32)(unsafe.Add(a, _consts[26]))
	if bf != e {
		goto ad
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = bg
ad:
	bh = *(*int32)(unsafe.Add(a, _consts[28]))
	if bh != e {
		goto ae
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = bi
ae:
	bj = *(*int32)(unsafe.Add(a, _consts[30]))
	if bj != e {
		goto af
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = bk
af:
	bl = *(*int32)(unsafe.Add(a, _consts[32]))
	if bl != e {
		goto q
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = bm
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = x
	n = base.I32_wrap_i64(x)
	if n < 6 {
		goto e
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(D) == 0)&base.B2i32(n == 7) != 0 {
		goto e
	}
	if n|128 == 195 {
		goto e
	}
	T = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = U
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = U
	Fn1158(m, b+3488, b+720, b+704)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cG
ag:
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	W = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	Fn1199(m, b+1312, b+688, b+672)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if o < 6 {
		goto f
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(es) == 0) != 0 {
		goto f
	}
	if o|128 == 195 {
		goto f
	}
	X = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	Fn1158(m, b+3488, b+656, b+640)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cO
ah:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cS
	aa = 4681618256488824832
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	Fn1199(m, b+1280, b+624, b+608)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if cT != 1 {
		goto r
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if cU != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	et = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_add(et, eu)
ai:
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ab
	ev = *(*float64)(unsafe.Add(a, uint32(c)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ev
	if ab != 1 {
		goto aj
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c0
ak:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ac
	E = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	aO = float64(1)
	aP = base.F64_add(E, aO)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aP
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2960)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(c)+2952)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	aQ = float64(0)
	O = base.F64_gt(E, aQ)
	if O != 0 {
		goto al
	}
	aR = aQ
am:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = aR
	if O == 0 {
		goto an
	}
	ad = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ae
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	Fn1439(m, b+3488, b+544, b+528)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = af
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c5
	p = base.I32_wrap_i64(af)
	if p < 6 {
		goto g
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ew) == 0) != 0 {
		goto g
	}
	if p|128 == 195 {
		goto g
	}
	ag = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ah
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	Fn1158(m, b+3488, b+512, b+496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c9
ao:
	ai = 4679397792756531200
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	Fn1199(m, b+3488, b+480, b+464)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = y
	de = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = de
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if ak&4294967167 != 67 {
		goto ap
	}
	if y&4294967167 != 67 {
		goto h
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = di
	Fn2618(m, b+3488, b+416, b+400)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dk
s:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ds
an:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if dt&4294967167 != 67 {
		goto aq
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = al
	du = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dv
	am = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	Fn2618(m, b+1376, b+352, b+336)
	a = m.M
ar:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dz
	goto G
t:
	if l&255 == 0 {
		goto k
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
	a1 = Fn2518(m, b+880)
	a = m.M
	if a1 == 0 {
		goto k
	}
	goto j
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		I = 0
		goto as
	}
	aK = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aK)), h)
	if base.F64_lt(B, float64(0)) != 0 {
		goto at
	}
	aL = B
au:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
as:
	J = I
	goto U
at:
	aL = base.F64_add(B, aK)
	goto au
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		L = 0
		goto av
	}
	aM = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aM)), i)
	if base.F64_lt(C, float64(0)) != 0 {
		goto aw
	}
	aN = C
ax:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
av:
	N = L
	goto X
aw:
	aN = base.F64_add(C, aM)
	goto ax
p:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	Fn1532(m, b+3488, b+752, b+736)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cC
	goto Y
e:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cI
	goto ag
f:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cQ
	goto ah
r:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	Fn1532(m, b+1408, b+592, b+576)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ai
aj:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c2
	Fn1020(m, b+3488, b+560)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto ak
al:
	aR = aO
	goto am
g:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = db
	goto ao
h:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = do
	Fn1035(m, b+3488, b+448, b+432)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dq
	goto s
ap:
	if ak != 1 {
		goto h
	}
	if y != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(ex, ey)
	goto s
aq:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dx
	ao = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	Fn1035(m, b+1376, b+384, b+368)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto ar
u:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dD
	Fn1020(m, b+3488, b+320)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto v
b:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dJ
	goto D
c:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dQ
	goto E
m:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d2
	Fn1532(m, b+1232, b+144, b+128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if s < 6 {
		goto d
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eD) == 0) != 0 {
		goto d
	}
	if s|128 == 195 {
		goto d
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aC
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	aD = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	Fn1158(m, b+1216, b+112, b+96)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto F
O:
	Fn2532(m, 42, 67560)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = em
	goto R
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a9, b, ba, bb, bc, bd, be, Y, bf, Z, aa, F, v, bg, bh, bi int32
	var bj, w, bk, bl, x, ab, ac, ad, ae, e, r, af, y, bm, bn, bo int32
	var bp, bq, br, z, bs, ag, bt, bu, bv, bw, bx, by, ah, G, ai, A int32
	var H, bz, aj, I, ak, f, g, J, bA, bB, bC, al, bD, bE, bF, bG int32
	var bH, bI, bJ, K, bK, bL, bM, bN, l, bO, c, am, an, bP, L, bQ int32
	var ao, ap, aq, i, ar, N, bR, bS, bT, as, bU, bV, bW, bX, bY, at int32
	var B, bZ, b0, b1, au, b2, b3, b4, b5, b6, b7, d, b8, b9, ca, O int32
	var cb, cc, cd, P, ce, Q, cf, cg, ch, ci, cj, av, aw, ax, ay, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs int32
	var h, ct, cu, cv, cw, cx, cy, az, aA, aB, aC, cz, cA, aD, aE, aF int64
	var cB, aG, cC, cD, cE, cF, aH, j, aI, aJ, cG, cH, cI, cJ, cK, cL int64
	var aK, cM, cN, cO, C, cP, cQ, cR, s, aL, cS, cT, cU, k, cV, R int64
	var aM, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, S int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, aN, d2, d3, aO, D, d4, d5, d6, d7, aP int64
	var aQ, d8, d9, aR, ea, eb, ec, aS, ed, ee, ef, eg, eh, ei, n, o int64
	var aT, aU, ej, ek, el, em, en, eo, ep, eq, er, es, E, et, eu, ev int64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, aV, aW int64
	var eJ, eK, eL, eM, aX, aY, p, t, eN, eO, aZ, eP, eQ, eR, a0, eS float64
	var T, eT, eU, U, V, a1, W, u, a2, a3, a4, a5, a6, q, a7, X float64
	var a8, eV, eW, eX float64
	_, _ = bo, bv
	a9 = m.G0
	b = a9 - 5408
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ba-(b+1232)) < 131073 {
		goto l
	}
	Fn935(m, b+1232)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
l:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	ct = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cu
	Fn2643(m, b+1216, b+1040, 69848, 1441088)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	Fn2643(m, b+3280, b+1024, 68440, 1441160)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = az
	aB = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aC
	cz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	Fn1121(m, b+3280, b+1008, b+992)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.F64_eq(eJ, float64(0)) != 0 {
		goto z
	}
	Y = b + 3280
	bf = 2
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[5]))))
	F = Z * 12
	v = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	if uint32(bg) <= uint32(v) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6]))) = v + aa
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(v)>>4)))) = uint8(bi)
	w = v
B:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(w)
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	x = bl + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(bf)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	ab = w + 16
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto C
	}
	ad = ac
D:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ad
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aD
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aF
	cB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cB
	ae = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = aF & 4294967295
	if aG != 7 {
		z = ae
		goto g
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	r = base.I32_trunc_sat_f64_u(eK)
	af = e + r
	y = int32(*(*uint16)(unsafe.Add(a, uint32(af)+6)))
	if y == 0 {
		z = r
		goto g
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cD
	bm = Fn1189(m, b+976)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		z = r
		goto g
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = *(*int32)(unsafe.Add(a, _consts[34]))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bp+bq+y*24)+22)))
	if br == 0 {
		goto E
	}
	z = r
g:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cF
	Fn1036(m, b+3280, b+960)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ag = base.I32_trunc_sat_f64_u(eL)
	bt = *(*int32)(unsafe.Add(a, uint32(e+ag)))
	ah = ae
	G = z
	ai = ag
	A = 65536
	H = bt
F:
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	if H == 0 {
		goto m
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	aj = e + G
	I = e + ai
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ak = base.I32_wrap_i64(aH)
	f = ah + e + 9
	g = 0
	J = e
G:
	if A != 65536 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(bA) <= uint32(g) {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(bB) <= uint32(g) {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = *(*int64)(unsafe.Add(a, uint32(J+bC)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = j
i:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
J:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	if A == bF {
		goto d
	}
	if aG != 7 {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
	if bG == bz {
		goto d
	}
K:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cL
	Fn1554(m, b+1104, b+944, b+928)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aK+-1) {
		goto L
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto d
	}
b:
	au = g + 1
	if H != au {
		f = f + 12
		g = au
		J = J + 8
		goto G
	}
m:
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dB
	Fn111(m, b+3280, l1, b+592)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dH
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dN
	Fn125(m, l5, l1, b+576, b+560, b+544, b+528, b+512, b+496)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3280) {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b5-(b+3280)) < 131073 {
		goto n
	}
	Fn935(m, b+3280)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
n:
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	d = b7 + l1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2960)))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2960)) = uint8(b9)
	eT = *(*float64)(unsafe.Add(a, uint32(d)+2952))
	*(*int64)(unsafe.Add(a, uint32(d)+2952)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ca != 7 {
		goto o
	}
	eU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eU) != 0 {
		goto o
	}
	W = base.F64_convert_i32_u(l1)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = W
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	u = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = u
	aN = base.I64_extend_i32_u(P) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aN
	if 1 < uint32((P+-1)&255) {
		goto M
	}
	a2 = float64(0)
	Q = base.F64_gt(u, a2) | base.F64_lt(u, a2) ^ 1
N:
	if Q != 0 {
		goto O
	}
	a3 = base.F64_convert_i32_u(base.B2i32(b8 != 1) | base.F64_ne(eT, float64(0)))
P:
	if Q != 0 {
		goto Q
	}
	aO = 2
R:
	D = aO
	a4 = a3
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = D
	if 1 < uint64(D+-1) {
		goto T
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto q
	}
j:
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ch == 0 {
		goto U
	}
	aP = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aQ
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aQ
	Fn1170(m, b+3280, b+320, b+304, -1554927784)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aR
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ea
	if aR == 1 {
		av = b + 1136
		goto V
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ec
	Fn1032(m, b+5392, b+288)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	av = b + 5392
V:
	q = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
X:
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aS
	ay = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(ax | ay)
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aS
	Fn1562(m, b+3280, b+272, 32800, b+256, 1441232, ay)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eh
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = n
	if cl != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(eV) != 0 {
		goto r
	}
	eW = *(*float64)(unsafe.Add(a, uint32(d)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eW
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aT
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ek
	em = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ep
	Fn2471(m, b+3280, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
s:
	if ei == 0 {
		goto Y
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eG
	Fn1562(m, b+5328, b+32, 87840, b+16, 1404224, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	Fn2643(m, b+3280, b, 87840, 1441304)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
Z:
	m.G0 = b + 5408
	return
a:
	return
z:
	dy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dz
	goto m
A:
	bj = Fn2534(m, aa, 7)
	a = m.M
	w = bj
	goto B
C:
	ad = ab
	goto D
E:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*int32)(unsafe.Add(a, _consts[34]))
	by = *(*int32)(unsafe.Add(a, uint32(bw+bx+y*24)+8))
	ah = by + 8
	G = r
	ai = 0
	A = y
	H = bu
	goto F
aa:
	Fn2532(m, 42, 67560)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = aJ
	goto i
H:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	if bD&4 == 0 {
		goto b
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aI == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aI
	bE = *(*int32)(unsafe.Add(a, uint32(f+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(bE)
	goto J
I:
	if j&4398046511104 != 0 {
		al = b + 3280
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
d:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cO
	C = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	p = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bJ = Fn2624(m, b+896, 68440, 3)
	a = m.M
	if bJ != 0 {
		goto b
	}
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1176)))
	t = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	K = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if K == 72 {
		goto ab
	}
	if K != 7 {
		goto ac
	}
	eN = *(*float64)(unsafe.Add(a, uint32(l5)))
	if G != base.I32_trunc_sat_f64_u(eN) {
		goto c
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+6)))
	if A != bK {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+-5)))
	if bL != base.I32_trunc_sat_f64_u(p) {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.I32_wrap_i64(C) != bM {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	if bN&1 != 0 {
		goto c
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	l = b + 1152
	bO = m.G0
	c = bO - 48
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	eO = *(*float64)(unsafe.Add(a, uint32(b+832)))
	an = am + base.I32_trunc_sat_f64_u(eO)
	bP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	L = am + bP
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if bQ != 0 {
		goto ad
	}
	ao = L + g*20
	aZ = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+17)))
	if s != 58 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(c))) = aL
	Fn2622(m, c+32, c)
	a = m.M
	cS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l))) = cT
t:
	m.G0 = c + 48
af:
	if cP != 1 {
		goto ag
	}
	if ak == 72 {
		goto ah
	}
	if ak != 0 {
		goto ai
	}
	Fn2532(m, 42, 67560)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if aK == 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cN
	bI = Fn2518(m, b+912)
	a = m.M
	if bI == 0 {
		goto b
	}
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = T
	goto af
e:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	eS = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	S = c9
	T = eS
	goto k
c:
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c8
	Fn1714(m, b+3280, b+816, b+800)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto e
ac:
	if K&-129 != 67 {
		goto c
	}
	if C != 1 {
		goto c
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c4
	Fn1117(m, b+3280, b+784, b+768)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto e
ab:
	if C != 1 {
		goto c
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto u
	}
	i = base.I32_trunc_sat_f64_u(p)
aj:
	if 2147483646 < uint32(i) {
		goto v
	}
	if base.F64_ne(p, base.F64_convert_i32_u(i)) != 0 {
		goto v
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	ar = base.I32_trunc_sat_f64_u(eQ)
	N = e + ar
	bR = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(bR) <= uint32(i) {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(bS) <= uint32(i) {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bT+i<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ak
	}
	S = 1
	T = base.F64_reinterpret_i64(k)
	goto k
ad:
	ap = g << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(L+g+ap&-64))))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cU
	eP = *(*float64)(unsafe.Add(a, uint32(L+ap+g&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l))) = eP
	goto t
ae:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l))) = aZ
	goto t
u:
	if base.F64_gt(p, float64(0)) != 0 {
		goto al
	}
	aq = 0
am:
	i = aq
	goto aj
al:
	aq = -1
	goto am
v:
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c0
	Fn1714(m, b+3280, b+880, b+864)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ar)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aM
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cW
	Fn1614(m, b+3280, b+848, i)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
ak:
	if k&4398046511104 == 0 {
		goto an
	}
	as = b + 3280
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	R = cV
	a0 = eR
ao:
	if base.I32_wrap_i64(R) != 0 {
		S = R
		T = a0
		goto k
	}
	goto f
an:
	R = int64(uint64(k)>>43) & 255
	a0 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ao
ag:
	if aH&4294967295 == 0 {
		goto aa
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dv
	Fn1157(m, b+3280, b+752, b+736, b+720)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dx
	goto b
ai:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dp
	Fn1157(m, b+3280, b+640, b+624, b+608)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
ah:
	if base.F64_gt(t, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto w
	}
	B = base.I32_trunc_sat_f64_u(t)
ap:
	if 2147483646 < uint32(B) {
		goto x
	}
	if base.F64_ne(t, base.F64_convert_i32_u(B)) != 0 {
		goto x
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = db
	Fn2609(m, base.I32_trunc_sat_f64_u(eM), B, b+656)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dd
	goto b
w:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aq
	}
	at = 0
ar:
	B = at
	goto ap
aq:
	at = -1
	goto ar
x:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dj
	Fn1157(m, b+1136, b+704, b+688, b+672)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
Y:
	Fn2532(m, 42, 67560)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2532(m, 42, 67560)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	U = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = U
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	V = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = base.I64_extend_i32_u(O) & 255
	if 1 < uint32((O+-1)&255) {
		goto as
	}
	a1 = float64(0)
	if base.F64_gt(V, a1)|base.F64_lt(V, a1) == 1 {
		W = U
		goto p
	}
y:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dV
	Fn329(m, b+3280, b+464, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d1
	Fn134(m, l0, l1, b+416, b+400, b+384)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto Z
as:
	if O&255 == 0 {
		goto y
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dP
	cb = Fn2518(m, b+480)
	a = m.M
	if cb != 0 {
		W = U
		goto p
	}
	goto y
M:
	if P&255 == 0 {
		D = 0
		a4 = u
		goto S
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	ce = Fn2518(m, b+368)
	a = m.M
	Q = base.B2i32(ce == 0)
	goto N
O:
	a3 = u
	goto P
Q:
	aO = aN
	goto R
q:
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d7
	Fn780(m, b+3280, l1, b+336)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto j
T:
	if D == 0 {
		goto j
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d5
	cf = Fn2518(m, b+352)
	a = m.M
	if cf == 0 {
		goto j
	}
	goto q
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aw = 0
		goto at
	}
	a7 = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a7)), q)
	if base.F64_lt(X, float64(0)) != 0 {
		goto au
	}
	a8 = X
av:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
at:
	ax = aw
	goto X
au:
	a8 = base.F64_add(X, a7)
	goto av
r:
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eq
	eX = *(*float64)(unsafe.Add(a, uint32(d)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eX
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = es
	Fn2643(m, b+5376, b+240, 87840, 1404152)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = E
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ev
	ez = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eC
	Fn2471(m, b+3280, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, z, av, dD, dE, dF, dG, dH, dI, dJ, dK, l, bl, S, aw, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, ax, dW, ay, A, dX, dY int64
	var dZ, d0, az, n, bm, d1, d2, d3, d4, g, o, bn, d5, d6, d7, bo int64
	var d8, d9, bp, ea, eb, ec, ed, bq, ee, ef, br, eg, eh, bs, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, aA, ex, aB int64
	var ey, c, bt, bu, aC, T, ez, eA, eB, eC, U, eD, bv, V, bw, eE int32
	var eF, aD, eG, eH, eI, i, bx, by, bz, aE, W, eJ, eK, eL, B, X int32
	var bA, bB, bC, eM, Y, bD, bE, C, eN, eO, bF, bG, aF, bH, r, aG int32
	var bI, bJ, bK, bL, aH, bM, D, aI, bN, bO, bP, bQ, Z, aJ, E, bR int32
	var bS, bT, aK, aL, bU, bV, bW, bX, bY, aM, aa, bZ, b0, eP, b1, ab int32
	var aN, eQ, b2, aO, b3, b4, F, b5, b6, aP, eR, eS, b7, b8, aQ, eT int32
	var eU, eV, b9, eW, eX, ac, b, G, e, ad, j, ae, af, eY, ca, eZ int32
	var cb, H, e0, ag, cc, I, p, cd, s, e1, e2, e3, ce, e4, e5, cf int32
	var cg, t, e6, e7, e8, ch, e9, ci, cj, fa, ah, ck, ai, aR, cl, u int32
	var aS, cm, cn, co, cp, aT, cq, J, aU, cr, cs, ct, cu, aj, aV, K int32
	var cv, cw, cx, aW, aX, cy, cz, cA, cB, cC, aY, ak, cD, cE, fb, cF int32
	var al, aZ, fc, cG, a0, cH, cI, L, cJ, cK, k, cL, am, a1, a2, v int32
	var cM, cN, cO, cP, an, cQ, fd, fe, cR, cS, N, a3, ff, cT, fg, cU int32
	var a4, a5, ao, cV, cW, cX, ap, a6, aq, fh, cY, O, cZ, c0, fi, c1 int32
	var c2, fj, c3, a7, fk, fl, c4, a8, c5, c6, P, c7, fm, fn, a9, ba int32
	var bb, fo, c8, fp, w, fq, c9, fr, fs, ar, da, ft, fu, db, dc, dd int32
	var de, df, as, fv, bc, bd, fw, dg, dh, fx, di, dj, fy, dk, dl, fz int32
	var dm, dn, do, fA, fB, dp, dq, be, fC, bf, d, bg, bh, dr, ds, dt int32
	var du, bi, fD, fE, fF, dv, fG, fH, x, Q, R, fI int32
	var dw, fJ, fK, fL, fM, fN, fO, dx, dy, fP, fQ, at, bj, fR, f, au float64
	var dz, dA, bk, q, y, dB, fS, fT, dC float64
	_, _ = eR, fA
	h = 0
	ey = m.G0
	c = ey - 624
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = h
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if z == h {
		goto E
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if z != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(dw) != 0 {
		goto o
	}
E:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[5]))))
	aC = bt * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6])))
	ez = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	if uint32(ez) <= uint32(T) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[6]))) = T + bu
	eA = *(*int32)(unsafe.Add(a, _consts[8]))
	eB = 72
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(T)>>4)))) = uint8(eB)
	U = T
G:
	eD = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bv + U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 4
	bw = U + 16
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	base.MemoryFill(m, bv+bw, int32(0), int32(32))
	x = l0
	Q = c
	R = U
f:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(R)
	m.G0 = Q + 624
	return
p:
	Fn2532(m, 42, 5760)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto p
	}
	if av != 7 {
		goto H
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fJ) == 0 {
		goto p
	}
H:
	if base.I32_wrap_i64(av) != 33 {
		goto I
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = dE
	Fn1037(m, c+608, c+400, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
J:
	fK = *(*float64)(unsafe.Add(a, uint32(c)+608))
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = dI
	aD = base.I32_trunc_sat_f64_u(fK)
	eG = Fn1189(m, c+384)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		x = l0
		Q = c
		R = aD
		goto f
	}
	eI = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	by = 7
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[5]))))
	aE = bx * 12
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	if uint32(eJ) <= uint32(W) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6]))) = W + bz
	eK = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(eK+int32(uint32(W)>>4)))) = uint8(by)
	B = W
L:
	X = i + B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(X))) = 281474976841728
	bA = B + 16
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto M
	}
	bC = bB
N:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = 7
	*(*float64)(unsafe.Add(a, uint32(c)+560)) = base.F64_convert_i32_u(B)
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = dK
	Fn1177(m, c+608, c+368, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	fL = *(*float64)(unsafe.Add(a, uint32(c)+608))
	Y = i + base.I32_trunc_sat_f64_u(fL)
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bD < 1 {
		goto O
	}
	bE = bD
	C = eI
P:
	if uint32(bE) <= uint32(C) {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(eN) <= uint32(C) {
		goto g
	}
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(i+eO+C<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = l
h:
	S = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = S
	aw = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = aw
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = S
	bG = base.I32_wrap_i64(S)
	if bG == 5 {
		aP = 0
		goto q
	}
	fM = *(*float64)(unsafe.Add(a, uint32(c)+512))
	aF = base.I32_trunc_sat_f64_u(fM)
	bH = 2147483647
	if uint32(aF) < uint32(bH) {
		goto R
	}
	r = bH
S:
	aG = *(*int32)(unsafe.Add(a, uint32(i+aF)))
	if bG != 67 {
		goto T
	}
	bI = 1
	bJ = aG << (uint(bI) % 32)
	if bI <= bJ {
		goto U
	}
	F = 374761393
i:
	b5 = (int32(uint32(F)>>15) ^ F) * -2048144777
	b6 = (int32(uint32(b5)>>13) ^ b5) * -1028477379
	aP = int32(uint32(b6)>>16) ^ b6
q:
	dL = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = dO
	eR = Fn1545(m, c+352, c+336, aP, 14)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b7 = C + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b7 < b8 {
		bE = b8
		C = b7
		goto P
	}
O:
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = z
	*(*float64)(unsafe.Add(a, uint32(c)+576)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = z
	dP = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = dP
	aQ = base.I32_wrap_i64(z)
	if aQ == 7 {
		goto r
	}
	if aQ != 33 {
		goto V
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = dR
	Fn1162(m, c+592, c+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(c)+600))
	fN = *(*float64)(unsafe.Add(a, uint32(c)+592))
	dx = fN
	ax = dS
W:
	if base.I32_wrap_i64(ax) == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = dx
X:
	dW = *(*int64)(unsafe.Add(a, uint32(c)+608))
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = dW
	ay = *(*int64)(unsafe.Add(a, uint32(c)+616))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = ay
	if ay == 0 {
		x = l0
		Q = c
		R = aD
		goto f
	}
	ac = l0
	b = c
	A = ay
	G = aD
	e = i
	ad = B
	j = X
	ae = i + 17
	af = i + 4
Y:
	dy = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if A != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(dy) == 0 {
		x = ac
		Q = b
		R = G
		goto f
	}
Z:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dY
	Fn1177(m, b+608, b+288, 1)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 72
	fP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ca = base.I32_trunc_sat_f64_u(fP)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(ca)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d0
	Fn1177(m, b+608, b+272, 5)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 72
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	cb = base.I32_trunc_sat_f64_u(fQ)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(cb)
	H = e + ca
	e0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if e0 == 0 {
		bf = ac
		d = b
		bg = G
		bh = e
		dr = ad
		ds = j
		dt = ae
		du = af
		goto aa
	}
	ag = e + cb
	cc = 0
	at = float64(0)
	I = cc
	p = cc
ab:
	if -1 < I {
		s = I
		goto ac
	}
	if base.F64_gt(at, float64(0)) != 0 {
		goto ad
	}
	cd = 0
ae:
	s = cd
ac:
	if 2147483646 < uint32(s) {
		goto t
	}
	if base.F64_ne(at, base.F64_convert_i32_u(s)) != 0 {
		goto t
	}
	bj = float64(0)
	az = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(e1) <= uint32(s) {
		f = bj
		g = az
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(e2) <= uint32(s) {
		f = bj
		g = az
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+e3+s<<3)))
	if n == 0 {
		f = bj
		g = az
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto af
	}
	f = base.F64_reinterpret_i64(n)
	g = 1
c:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = f
	au = base.F64_convert_i32_s(p)
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	cf = base.F64_lt(au, base.F64_convert_i32_u(e5))
	if cf != 0 {
		goto ag
	}
	if cf != 0 {
		goto ah
	}
	dz = float64(0)
ai:
	bk = dz
aj:
	ck = p + 1
	ai = base.I32_wrap_i64(g)
	if ai == 5 {
		k = 0
		goto u
	}
	aR = base.I32_trunc_sat_f64_u(f)
	cl = 2147483647
	if uint32(aR) < uint32(cl) {
		goto ak
	}
	u = cl
al:
	aS = *(*int32)(unsafe.Add(a, uint32(e+aR)))
	if ai != 67 {
		goto am
	}
	cm = 1
	cn = aS << (uint(cm) % 32)
	if cm <= cn {
		goto an
	}
	L = 374761393
j:
	cJ = (int32(uint32(L)>>15) ^ L) * -2048144777
	cK = (int32(uint32(cJ)>>13) ^ cJ) * -1028477379
	k = int32(uint32(cK)>>16) ^ cK
u:
	if ck < p {
		goto ao
	}
	cL = ck
ap:
	if ad == 0 {
		goto b
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if am != 0 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = a1 * 20
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = a2 + v
	if ai != 5 {
		goto ar
	}
	if a2 < 1 {
		goto b
	}
	cN = base.I32_trunc_sat_f64_u(f)
	cO = 2147483647
	if uint32(cN) < uint32(cO) {
		goto as
	}
	cP = cO
at:
	an = v
au:
	cQ = e + an
	fd = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	if fd != cP {
		goto av
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+18))))
	if fe&255 == 5 {
		w = an
		goto d
	}
av:
	cR = an + 20
	if cR < cM {
		an = cR
		goto au
	}
b:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	fA = Fn1545(m, b+64, b+48, k, 14)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if base.F64_eq(bk, float64(0)) != 0 {
		goto e
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ep
	Fn2617(m, b+608, G, b+32)
	a = m.M
e:
	if base.F64_ne(bk, float64(0)) != 0 {
		goto aw
	}
	dp = p
ax:
	dq = I + 1
	if dq < I {
		goto ay
	}
	be = dq
az:
	dB = base.F64_convert_i32_s(be)
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(dB, base.F64_convert_i32_u(fC)) != 0 {
		at = dB
		I = be
		p = dp
		goto ab
	}
	bf = ac
	d = b
	bg = G
	bh = e
	dr = ad
	ds = j
	dt = ae
	du = af
aa:
	*(*int64)(unsafe.Add(a, uint32(d)+584)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+576)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = A
	eq = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+608)) = eq
	bi = base.I32_wrap_i64(A)
	if bi == 7 {
		goto k
	}
	if bi != 33 {
		goto aA
	}
	er = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = er
	es = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = es
	Fn1162(m, d+592, d+16)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(d)+600))
	fS = *(*float64)(unsafe.Add(a, uint32(d)+592))
	dC = fS
	aA = et
aB:
	if base.I32_wrap_i64(aA) == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d)+616)) = aA
	*(*float64)(unsafe.Add(a, uint32(d)+608)) = dC
aC:
	ex = *(*int64)(unsafe.Add(a, uint32(d)+608))
	*(*int64)(unsafe.Add(a, uint32(d)+496)) = ex
	aB = *(*int64)(unsafe.Add(a, uint32(d)+616))
	*(*int64)(unsafe.Add(a, uint32(d)+504)) = aB
	if aB != 0 {
		ac = bf
		b = d
		A = aB
		G = bg
		e = bh
		ad = dr
		j = ds
		ae = dt
		af = du
		goto Y
	}
	x = bf
	Q = d
	R = bg
	goto f
F:
	eC = Fn2534(m, bu, 72)
	a = m.M
	U = eC
	goto G
I:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dG
	Fn1177(m, c+608, c+416, 5)
	a = m.M
	eF = m.ExcPending
	if eF == 0 {
		goto J
	}
a:
	return
K:
	eL = Fn2534(m, bz, by)
	a = m.M
	B = eL
	goto L
M:
	bC = bA
	goto N
g:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = bl
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = bl
	goto h
Q:
	if l&4398046511104 != 0 {
		bF = c + 608
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
R:
	r = aF
	goto S
T:
	aM = r + aG
	if aG < 4 {
		ab = r
		aN = 374761393
		goto aD
	}
	aa = r
	bZ = 374761393
aE:
	b0 = aa + 4
	eP = *(*int32)(unsafe.Add(a, uint32(i+4+aa)))
	b1 = base.I32_rotl(eP*-1028477379+bZ, int32(17)) * 668265263
	if aa+8 <= aM {
		aa = b0
		bZ = b1
		goto aE
	}
	ab = b0
	aN = b1
aD:
	if aM == ab {
		aO = aN
		goto aF
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i+ab)+4))
	b2 = -1
	aO = base.I32_rotl(eQ&int32(int64(b2<<(uint((aM-ab)<<3)%32))^int64(b2))*-1028477379+aN, int32(17)) * 668265263
aF:
	b3 = (int32(uint32(aO)>>15) ^ aO) * -2048144777
	b4 = (int32(uint32(b3)>>13) ^ b3) * -1028477379
	aP = int32(uint32(b4)>>16) ^ b4
	goto q
U:
	bK = r + bJ
	bL = 0
	aH = bL
	bM = bL
	D = r + 2
	aI = 374761393
aG:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i+D+2))))
	bO = int32(int64(bN&255<<(uint(aH)%32)) | int64(bM))
	bP = aH + 8
	if bP != 32 {
		Z = bP
		aJ = bO
		E = aI
		goto aH
	}
	bQ = 0
	Z = bQ
	aJ = bQ
	E = base.I32_rotl(bO*-1028477379+aI, int32(17)) * 668265263
aH:
	bR = int32(uint32(bN) >> 8)
	if bR == 0 {
		aK = Z
		aL = aJ
		goto aI
	}
	bS = int32(int64(bR<<(uint(Z)%32)) | int64(aJ))
	bT = Z + 8
	if bT == 32 {
		goto aJ
	}
	aK = bT
	aL = bS
aI:
	if bK <= D {
		goto aK
	}
	bW = aK
	bX = aL
	bY = E
aL:
	aH = bW
	bM = bX
	D = D + 2
	aI = bY
	goto aG
aK:
	if aK == 0 {
		F = E
		goto i
	}
	F = base.I32_rotl(aL*-1028477379+E, int32(17)) * 668265263
	goto i
aJ:
	bU = base.I32_rotl(bS*-1028477379+E, int32(17)) * 668265263
	bV = 0
	if D < bK {
		bW = bV
		bX = bV
		bY = bU
		goto aL
	}
	F = bU
	goto i
s:
	Fn1443(m, c+608, aQ)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto X
r:
	fO = *(*float64)(unsafe.Add(a, uint32(c)+608))
	b9 = i + base.I32_trunc_sat_f64_u(fO)
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+5)))
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	dx = base.F64_convert_i32_s(eW)
	ax = dV
	goto W
V:
	dT = *(*int64)(unsafe.Add(a, uint32(c)+584))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+576))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dU
	Fn1160(m, c+608, c+304)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+616))
	if eV != 7 {
		goto s
	}
	goto r
ad:
	cd = -1
	goto ae
w:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+608))
	f = fR
	g = d4
	goto c
t:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = at
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bm
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	Fn1152(m, b+608, b+256, b+240)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto w
af:
	if n&4398046511104 != 0 {
		ce = b + 608
		*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto w
	}
	f = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	g = int64(uint64(n)>>43) & 255
	goto c
ag:
	if -1 < p {
		t = p
		goto aM
	}
	if base.F64_gt(au, float64(0)) != 0 {
		goto aN
	}
	cg = 0
aO:
	t = cg
aM:
	if 2147483646 < uint32(t) {
		goto x
	}
	if base.F64_ne(au, base.F64_convert_i32_u(t)) != 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(e6) <= uint32(t) {
		goto l
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(e7) <= uint32(t) {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+e8+t<<3)))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
m:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d9
aQ:
	dA = *(*float64)(unsafe.Add(a, uint32(b)+544))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bp != 1 {
		goto aR
	}
	ah = base.B2i32(g == 1) & base.F64_eq(dA, f)
n:
	bk = base.F64_convert_i32_s(ah)
	goto aj
ah:
	dz = float64(1)
	goto ai
aN:
	cg = -1
	goto aO
l:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	goto m
x:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = au
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d7
	Fn1152(m, b+544, b+224, b+208)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aQ
aP:
	if o&4398046511104 != 0 {
		ch = b + 608
		*(*int64)(unsafe.Add(a, uint32(ch)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ch))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
aR:
	ci = base.I32_wrap_i64(g)
	cj = base.I32_wrap_i64(bp)
	if cj&-129 != 67 {
		goto aS
	}
	if ci&-129 == 67 {
		ea = *(*int64)(unsafe.Add(a, uint32(b)+552))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = ea
		eb = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
		ec = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ec
		ed = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
		fa = Fn2625(m, b+192, b+176)
		a = m.M
		ah = fa
		goto n
	}
aS:
	if cj != ci {
		ah = 0
		goto n
	}
	ah = base.B2i32(base.I32_trunc_sat_f64_u(dA) == base.I32_trunc_sat_f64_u(f))
	goto n
ak:
	u = aR
	goto al
am:
	aY = aS + u
	if aS < 4 {
		al = u
		aZ = 374761393
		goto aT
	}
	ak = u
	cD = 374761393
aU:
	cE = ak + 4
	fb = *(*int32)(unsafe.Add(a, uint32(af+ak)))
	cF = base.I32_rotl(fb*-1028477379+cD, int32(17)) * 668265263
	if ak+8 <= aY {
		ak = cE
		cD = cF
		goto aU
	}
	al = cE
	aZ = cF
aT:
	if aY == al {
		a0 = aZ
		goto aV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e+al)+4))
	cG = -1
	a0 = base.I32_rotl(fc&int32(int64(cG<<(uint((aY-al)<<3)%32))^int64(cG))*-1028477379+aZ, int32(17)) * 668265263
aV:
	cH = (int32(uint32(a0)>>15) ^ a0) * -2048144777
	cI = (int32(uint32(cH)>>13) ^ cH) * -1028477379
	k = int32(uint32(cI)>>16) ^ cI
	goto u
an:
	co = cn + u
	cp = 0
	aT = cp
	cq = cp
	J = u + 2
	aU = 374761393
aW:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e+J+2))))
	cs = int32(int64(cr&255<<(uint(aT)%32)) | int64(cq))
	ct = aT + 8
	if ct != 32 {
		aj = ct
		aV = cs
		K = aU
		goto aX
	}
	cu = 0
	aj = cu
	aV = cu
	K = base.I32_rotl(cs*-1028477379+aU, int32(17)) * 668265263
aX:
	cv = int32(uint32(cr) >> 8)
	if cv == 0 {
		aW = aj
		aX = aV
		goto aY
	}
	cw = int32(int64(cv<<(uint(aj)%32)) | int64(aV))
	cx = aj + 8
	if cx == 32 {
		goto aZ
	}
	aW = cx
	aX = cw
aY:
	if co <= J {
		goto a0
	}
	cA = aW
	cB = aX
	cC = K
a1:
	aT = cA
	cq = cB
	J = J + 2
	aU = cC
	goto aW
a0:
	if aW == 0 {
		L = K
		goto j
	}
	L = base.I32_rotl(aX*-1028477379+K, int32(17)) * 668265263
	goto j
aZ:
	cy = base.I32_rotl(cw*-1028477379+K, int32(17)) * 668265263
	cz = 0
	if J < co {
		cA = cz
		cB = cz
		cC = cy
		goto a1
	}
	L = cy
	goto j
ao:
	cL = 2147483647
	goto ap
y:
	if do != 0 {
		goto e
	}
	goto b
z:
	if base.F64_lt(y, float64(0)) != 0 {
		goto a2
	}
	dm = 2147483647
a3:
	if base.F64_ne(y, y) != 0 {
		goto a4
	}
	dn = dm
a5:
	do = dn
	goto y
aq:
	if ai != 5 {
		goto a6
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if c9 == 0 {
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, _consts[34]))
	fs = *(*int32)(unsafe.Add(a, uint32(e+fr+am*24)+8))
	ar = ae + fs
	da = c9
a7:
	ft = *(*int32)(unsafe.Add(a, uint32(ar+-5)))
	if ft != base.I32_trunc_sat_f64_u(f) {
		goto a8
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fu&255 == 5 {
		goto e
	}
a8:
	db = da + -1
	if db == 0 {
		goto b
	}
	ar = ar + 12
	da = db
	goto a7
d:
	if w == 0 {
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-fq), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto z
	}
	do = base.I32_trunc_sat_f64_s(y)
	goto y
ar:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cS&8 != 0 {
		goto a9
	}
	if a2 < 1 {
		goto b
	}
	N = v
ba:
	a3 = e + N
	ff = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ff != k {
		goto bb
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if cT == base.I32_trunc_sat_f64_u(f) {
		w = N
		goto d
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(a3+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cT)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	ee = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ef
	fg = Fn2625(m, b+96, b+80)
	a = m.M
	if fg != 0 {
		w = N
		goto d
	}
bb:
	cU = N + 20
	if cU < cM {
		N = cU
		goto ba
	}
	goto b
as:
	cP = cN
	goto at
a9:
	if cS&32 == 0 {
		goto bc
	}
	a4 = e + v
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+19)))
	ao = a5 & 31
	cV = int32(1) << (uint(a5) % 32)
	if cV < 16 {
		ap = 0
		goto A
	}
	if 15 < uint32(ao) {
		goto bd
	}
	q = base.F64_convert_i32_u(int32(5) << (uint(ao) % 32))
be:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ap = base.I32_trunc_sat_f64_s(q)
A:
	a6 = int32(int64(a4) + int64(int32(20)<<(uint(a5)%32)))
	if ap == 0 {
		goto bf
	}
	base.MemoryFill(m, a6, int32(0), ap)
bf:
	if a1 < 1 {
		goto bg
	}
	aq = 0
bh:
	fh = *(*int32)(unsafe.Add(a, uint32(a4+aq*20)))
	cY = fh
bi:
	O = cY & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if cV < 32769 {
		goto bj
	}
	cZ = 2
	c0 = a6 + int32(uint32(O)>>(uint(cZ)%32))*20 + O<<(uint(cZ)%32)&12
	fi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if fi != 0 {
		goto C
	}
	c1 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	a7 = c1
bk:
	if a7 != a1 {
		aq = a7
		goto bh
	}
bg:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	fl = fk & 223
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(fl)
bc:
	c4 = e + v
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+19)))
	c5 = int32(int64(c4) + int64(int32(20)<<(uint(a8)%32)))
	c6 = k
bl:
	P = c6 & int32(int64(int32(2)<<(uint(a8)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a8)%32) < 32769 {
		goto bm
	}
	c7 = 2
	fm = *(*int32)(unsafe.Add(a, uint32(c5+int32(uint32(P)>>(uint(c7)%32))*20+P<<(uint(c7)%32)&12)))
	a9 = fm
bn:
	if a9 == 0 {
		goto b
	}
	ba = v + -20 + a9*20
	bb = e + ba
	fo = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fo != k {
		goto bo
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if c8 == base.I32_trunc_sat_f64_u(f) {
		w = ba
		goto d
	}
	br = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(c8)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	eg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	fp = Fn2625(m, b+128, b+112)
	a = m.M
	if fp != 0 {
		w = ba
		goto d
	}
bo:
	c6 = P + 1
	goto bl
B:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bp
	}
	cW = 2147483647
bq:
	if base.F64_ne(q, q) != 0 {
		goto br
	}
	cX = cW
bs:
	ap = cX
	goto A
bd:
	q = base.F64_convert_i32_s(int32(10) << (uint(ao) % 32))
	goto be
bp:
	cW = -2147483648
	goto bq
br:
	cX = 0
	goto bs
bt:
	c3 = aq + 1
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(c3)
	a7 = c3
	goto bk
C:
	cY = O + 1
	goto bi
bj:
	c2 = a6 + O>>3*20 + O<<1&14
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if fj == 0 {
		goto bt
	}
	goto C
bm:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c5+P>>3*20+P<<1&14))))
	a9 = fn
	goto bn
a6:
	if am == 1 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	dd = am * 24
	de = dc + dd
	df = e + de
	as = int32(*(*uint16)(unsafe.Add(a, uint32(df)+6)))
	if 11 < uint32(as) {
		goto bu
	}
	if as == 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(df)+8))
	bc = e + fv + 8
	bd = 0
bv:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fw == k {
		goto bw
	}
	dg = bd + 1
	if as != dg {
		bc = bc + 12
		bd = dg
		goto bv
	}
	goto b
D:
	fy = *(*int32)(unsafe.Add(a, uint32(e+dj+dd)+8))
	dk = e + fy + di*12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl == base.I32_trunc_sat_f64_u(f) {
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(dk+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(dl)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	fz = Fn2625(m, b+160, b+144)
	a = m.M
	if fz == 0 {
		goto b
	}
	goto e
bw:
	di = bd + 1
	dj = dc
	goto D
bu:
	dh = Fn1616(m, de, as, k)
	a = m.M
	if dh == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, _consts[34]))
	di = dh
	dj = fx
	goto D
a2:
	dm = -2147483648
	goto a3
a4:
	dn = 0
	goto a5
aw:
	dp = cL
	goto ax
ay:
	be = 2147483647
	goto az
v:
	Fn1443(m, d+608, bi)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto aC
k:
	fT = *(*float64)(unsafe.Add(a, uint32(d)+608))
	dv = bh + base.I32_trunc_sat_f64_u(fT)
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(dv)+5)))
	fG = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dC = base.F64_convert_i32_s(fG)
	aA = ew
	goto aB
aA:
	eu = *(*int64)(unsafe.Add(a, uint32(d)+584))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d))) = ev
	Fn1160(m, d+608, d)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+616))
	if fF != 7 {
		goto v
	}
	goto k
	goto k
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dk, dl, b, c, e, dm, a3, a4, Q, F, a5, ap, a6, a7, dn, u int32
	var G, do, dp, dq, aq, dr, a8, ar, R, ds, dt, a9, du, dv, dw, dx int32
	var ba, bb, as, S, dy, dz, dA, bc, dB, v, H, dC, dD, dE, at, dF int32
	var bd, au, T, dG, dH, be, dI, dJ, dK, dL, I, U, dM, bf, bg, bh int32
	var dN, bi, d, bj, V, dO, dP, bk, dQ, bl, bm, bn, bo, av, aw, bp int32
	var bq, ax, W, dR, dS, dT, dU, w, dV, br, X, bs, bt, dW, dX, dY int32
	var dZ, d0, bu, d1, bv, d2, d3, d4, bw, d5, d6, d7, d8, d9, bx, by int32
	var ay, bz, x, az, bA, bB, bC, bD, aA, bE, J, aB, bF, bG, bH, bI int32
	var Y, aC, K, bJ, bK, bL, aD, aE, bM, bN, bO, bP, bQ, aF, Z, bR int32
	var bS, ea, bT, aa, aG, eb, bU, aH, bV, bW, L, bX, bY, j, bZ, h int32
	var ab, aI, aJ, y, b0, b1, b2, b3, ac, b4, ec, ed, b5, b6, N, aK int32
	var ee, b7, ef, b8, aL, aM, ad, b9, ca, cb, ae, aN, af, eg, cc, O int32
	var cd, ce, eh, cf, cg, ei, ch, aO, ej, ek, ci, aP, cj, ck, P, cl int32
	var el, em, aQ, aR, aS, en, cm, eo, z, ep, cn, eq, er, ag, co, es int32
	var et, cp, cq, cr, cs, ct, ah, eu, aT, aU, ev, cu, cv, ew, cw, cx int32
	var ex, cy, cz, ey, cA, cB, cC, ez, eA, eB, cD, eC, eD, eE, cE, cF int32
	var i, eF, eG, cG, aV, eH, eI, cH, cI, aW, cJ, aX, cK, cL, ai, cM int64
	var cN, cO, eJ, eK, eL, cP, aY, eM, eN, cQ, cR, aZ, cS, a0, cT, cU int64
	var aj, cV, cW, cX, eO, ak, cY, eP, k, cZ, eQ, eR, eS, c0, eT, eU int64
	var al, eV, eW, c1, am, eX, eY, eZ, c2, an, e0, e1, e2, e3, e4, e5 int64
	var e6, l, c3, e7, e8, e9, fa, fb, n, c4, fc, fd, fe, c5, ff, c6 int64
	var fg, fh, fi, c7, o, fj, a1, p, c8, fk, f, A, c9, fl, fm, da int64
	var fn, fo, db, fp, fq, q, dc, fr, fs, ft, dd, fu, fv, ao, fw, fx int64
	var fy, fz, de, fA, fB, fC, fD, fE, fF, fG, fH int64
	var r, df, s, B, fI, fJ, dg, dh, fK, C, a2, di, fL, g, D, fM float64
	var t, E, dj float64
	_, _, _, _, _, _ = dp, du, dx, dD, dI, dL
	dk = 0
	i = 0
	dl = m.G0
	b = dl - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.F64_mul(base.F64_convert_i32_u(dm), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	if base.F64_gt(r, float64(-2.147483649e+09)) == dk {
		goto p
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto p
	}
	Q = base.I32_trunc_sat_f64_s(r)
E:
	if 8 < Q {
		goto F
	}
	F = Q
G:
	a5 = 9
	if F < a5 {
		goto H
	}
	ap = F * a5
I:
	a6 = ap + 16
	if uint32(a6) < 8193 {
		goto J
	}
	a7 = 7
	dn = m.G0
	u = dn - 32
	m.G0 = u
	G = a6
q:
	do = *(*int32)(unsafe.Add(a, _consts[44]))
	if do != 0 {
		goto K
	}
	Fn2536(m)
	a = m.M
	goto q
p:
	if base.F64_lt(r, float64(0)) != 0 {
		goto L
	}
	a3 = 2147483647
M:
	if base.F64_ne(r, r) != 0 {
		goto N
	}
	a4 = a3
O:
	Q = a4
	goto E
L:
	a3 = -2147483648
	goto M
N:
	a4 = 0
	goto O
f:
	U = c + I
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(F)
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	bf = I + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto P
	}
	bh = bg
Q:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bh
	df = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = df
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	eP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eP
	Fn1179(m, b+768, b+496, b+480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi == 0 {
		goto R
	}
	d = 0
	s = float64(0)
	bj = bi
S:
	V = d | 1
	if d == 2147483646 {
		goto T
	}
	if uint32(bj) <= uint32(V) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dO) <= uint32(V) {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dP+V<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
h:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eU
V:
	B = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bn = base.I32_trunc_sat_f64_s(B)
W:
	bo = c + l2 + bn<<3
	av = *(*int32)(unsafe.Add(a, uint32(bo)))
	if av == -1 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if aw == -1 {
		goto s
	}
	fI = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(fI, float64(0)) != 0 {
		goto X
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[5]))))
	ax = bp * 12
	W = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6])))
	dR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	if uint32(dR) <= uint32(W) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[6]))) = W + bq
	dS = *(*int32)(unsafe.Add(a, _consts[8]))
	dT = 72
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(W)>>4)))) = uint8(dT)
	w = W
Z:
	dV = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	X = br + w
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	bs = w + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, br+bs, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(av)
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	eV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eV
	bt = b + 768
	Fn2617(m, bt, w, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	eW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eW
	Fn2617(m, bt, w, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(w)
aa:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e6
	if base.F64_ne(s, base.F64_convert_i32_u(d)) != 0 {
		goto ab
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(dY) <= uint32(d) {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dZ) <= uint32(d) {
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+d0+d<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
j:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fB
ad:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fH
	Fn1547(m, b+768, b+32, b+16, b, 14)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
c:
	cE = d + 2
	dj = base.F64_convert_i32_u(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(dj, base.F64_convert_i32_u(cF)) != 0 {
		d = cE
		s = dj
		bj = cF
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = df
	m.G0 = b + 784
	return
J:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+23)>>3))+uint32(_consts[45]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<1)+uint32(_consts[5]))))
	as = ba * 12
	S = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
	if uint32(dy) <= uint32(S) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6]))) = S + bb
	dz = *(*int32)(unsafe.Add(a, _consts[8]))
	dA = 7
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(S)>>4)))) = uint8(dA)
	I = S
	goto f
F:
	F = (Q + 7) & 2147483640
	goto G
H:
	ap = F<<3 + 8
	goto I
af:
	I = a9
	goto f
ag:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	eJ = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(eJ) >> 20)
	dw = *(*int32)(unsafe.Add(a, _consts[48]))
	dx = Fn2506(m, dw, 33561962, u)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = u + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = R + a8
	dt = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(R)>>4)))) = uint8(a7)
	a9 = R
	goto t
K:
	dp = 0
	eF = *(*int64)(unsafe.Add(a, _consts[49]))
	eG = *(*int64)(unsafe.Add(a, _consts[50]))
	cG = eF + eG
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	eH = *(*int64)(unsafe.Add(a, _consts[52]))
	if eH < 51 {
		aX = aV
		goto ai
	}
	eI = *(*int64)(unsafe.Add(a, _consts[53]))
	cH = eI << 1
	cI = 134217728
	if cH < cI {
		goto aj
	}
	aW = cI
ak:
	if aV < aW {
		goto al
	}
	cJ = aV
am:
	aX = cJ
ai:
	cK = 134217728
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(cL) < uint64(cK) {
		goto an
	}
	ai = 0
ao:
	cM = 1048576
	if uint64(cM) < uint64(ai) {
		goto ap
	}
	cN = cM
aq:
	if uint64(ai) < uint64(aX) {
		goto ar
	}
	cO = aX
as:
	if cG < cO {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[49])) = 0
	Fn2555(m, cG)
	a = m.M
at:
	if uint32(G) < 8193 {
		goto au
	}
	dq = Fn2556(m, G, a7)
	a = m.M
	a9 = dq
	goto t
aj:
	aW = cH
	goto ak
al:
	cJ = aW
	goto am
an:
	ai = int64(uint64(cK-cL) >> 2)
	goto ao
ap:
	cN = ai
	goto aq
ar:
	cO = cN
	goto as
au:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[45]))))
	dr = Fn2554(m, aq)
	a = m.M
	if dr == 0 {
		goto ag
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[5]))))
	ar = aq * 12
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	if uint32(ds) <= uint32(R) {
		G = a8
		goto q
	}
	goto ah
ae:
	bc = 7
	dB = m.G0
	v = dB - 32
	m.G0 = v
	H = bb
u:
	dC = *(*int32)(unsafe.Add(a, _consts[44]))
	if dC != 0 {
		goto av
	}
	Fn2536(m)
	a = m.M
	goto u
aw:
	I = be
	goto f
ax:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	eO = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(eO) >> 20)
	dK = *(*int32)(unsafe.Add(a, _consts[48]))
	dL = Fn2506(m, dK, 33561962, v)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = v + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))) = T + bd
	dH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(T)>>4)))) = uint8(bc)
	be = T
	goto v
av:
	dD = 0
	eK = *(*int64)(unsafe.Add(a, _consts[49]))
	eL = *(*int64)(unsafe.Add(a, _consts[50]))
	cP = eK + eL
	aY = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	eM = *(*int64)(unsafe.Add(a, _consts[52]))
	if eM < 51 {
		a0 = aY
		goto az
	}
	eN = *(*int64)(unsafe.Add(a, _consts[53]))
	cQ = eN << 1
	cR = 134217728
	if cQ < cR {
		goto aA
	}
	aZ = cR
aB:
	if aY < aZ {
		goto aC
	}
	cS = aY
aD:
	a0 = cS
az:
	cT = 134217728
	cU = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(cU) < uint64(cT) {
		goto aE
	}
	aj = 0
aF:
	cV = 1048576
	if uint64(cV) < uint64(aj) {
		goto aG
	}
	cW = cV
aH:
	if uint64(aj) < uint64(a0) {
		goto aI
	}
	cX = a0
aJ:
	if cP < cX {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[49])) = 0
	Fn2555(m, cP)
	a = m.M
aK:
	if uint32(H) < 8193 {
		goto aL
	}
	dE = Fn2556(m, H, bc)
	a = m.M
	be = dE
	goto v
aA:
	aZ = cQ
	goto aB
aC:
	cS = aZ
	goto aD
aE:
	aj = int64(uint64(cT-cU) >> 2)
	goto aF
aG:
	cW = aj
	goto aH
aI:
	cX = cW
	goto aJ
aL:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[45]))))
	dF = Fn2554(m, at)
	a = m.M
	if dF == 0 {
		goto ax
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[5]))))
	au = at * 12
	T = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	dG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	if uint32(dG) <= uint32(T) {
		H = bd
		goto u
	}
	goto ay
P:
	bh = bf
	goto Q
b:
	return
g:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	goto h
T:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(V)
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	eS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eS
	Fn1152(m, b+688, b+464, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	goto V
U:
	if k&4398046511104 != 0 {
		bk = b + 768
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
r:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aM
	}
	bl = 2147483647
aN:
	if base.F64_ne(B, B) != 0 {
		goto aO
	}
	bm = bl
aP:
	bn = bm
	goto W
aM:
	bl = -2147483648
	goto aN
aO:
	bm = 0
	goto aP
i:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = de
	goto j
s:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fb
	bv = base.F64_ne(s, base.F64_convert_i32_u(d))
	if bv != 0 {
		goto aQ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d2) <= uint32(d) {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d3) <= uint32(d) {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+d4+d<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	fj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fj
	C = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a2 = float64(0)
	a1 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d7) <= uint32(d) {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d8) <= uint32(d) {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+d9+d<<3)))
	if p == 0 {
		f = o
		g = C
		D = a2
		A = a1
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto aS
	}
	f = o
	g = C
	D = base.F64_reinterpret_i64(p)
	A = 1
d:
	by = base.I32_wrap_i64(A)
	if by == 5 {
		j = 0
		goto w
	}
	ay = base.I32_trunc_sat_f64_u(D)
	bz = 2147483647
	if uint32(ay) < uint32(bz) {
		goto aT
	}
	x = bz
aU:
	az = *(*int32)(unsafe.Add(a, uint32(c+ay)))
	if by != 67 {
		goto aV
	}
	bA = 1
	bB = az << (uint(bA) % 32)
	if bA <= bB {
		goto aW
	}
	L = 374761393
m:
	bX = (int32(uint32(L)>>15) ^ L) * -2048144777
	bY = (int32(uint32(bX)>>13) ^ bX) * -1028477379
	j = int32(uint32(bY)>>16) ^ bY
w:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bZ = base.I32_trunc_sat_f64_u(fM)
	if bZ == 0 {
		goto a
	}
	h = c + bZ
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if ab != 0 {
		goto aX
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = aI * 20
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b0 = aJ + y
	if base.I32_wrap_i64(f) != 5 {
		goto aY
	}
	if aJ < 1 {
		goto a
	}
	b1 = base.I32_trunc_sat_f64_u(g)
	b2 = 2147483647
	if uint32(b1) < uint32(b2) {
		goto aZ
	}
	b3 = b2
a0:
	ac = y
a1:
	b4 = c + ac
	ec = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if ec != b3 {
		goto a2
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	if ed&255 == 5 {
		z = ac
		goto e
	}
a2:
	b5 = ac + 20
	if b5 < b0 {
		ac = b5
		goto a1
	}
a:
	if bv != 0 {
		goto a3
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ez) <= uint32(d) {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eA) <= uint32(d) {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+eB+d<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
o:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fv
a5:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	fw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	Fn1547(m, b+768, b+240, b+224, b+208, 14)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto b
	}
	goto c
X:
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fJ))
	dg = base.F64_convert_i32_s(aw)
	dh = base.F64_convert_i32_s(av)
	if l4 != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = am
	eX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	eY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	Fn1593(m, b+592, b+144, b+128, b+112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
a7:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e4
	goto aa
Y:
	dU = Fn2534(m, bq, 72)
	a = m.M
	w = dU
	goto Z
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c2 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e2
	Fn1142(m, b+592, b+192, b+176, b+160)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	goto a7
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e9
	Fn1152(m, b+656, b+64, b+48)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	goto ad
ac:
	if l&4398046511104 != 0 {
		bu = b + 768
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
x:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = c8
	g = di
	D = fL
	A = fk
	goto d
k:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	goto l
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = s
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	fc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	fe = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fe
	Fn1152(m, b+768, b+432, b+416)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = s
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	ff = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ff
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	fg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fi
	fK = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Fn1152(m, b+768, b+400, b+384)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	c8 = c5
	di = fK
	goto x
aR:
	if n&4398046511104 != 0 {
		bw = b + 768
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
aS:
	if p&4398046511104 != 0 {
		bx = b + 768
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		c8 = o
		di = C
		goto x
	}
	f = o
	g = C
	D = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	A = int64(uint64(p)>>43) & 255
	goto d
aT:
	x = ay
	goto aU
aV:
	aF = az + x
	if az < 4 {
		aa = x
		aG = 374761393
		goto a8
	}
	Z = x
	bR = 374761393
a9:
	bS = Z + 4
	ea = *(*int32)(unsafe.Add(a, uint32(c+4+Z)))
	bT = base.I32_rotl(ea*-1028477379+bR, int32(17)) * 668265263
	if Z+8 <= aF {
		Z = bS
		bR = bT
		goto a9
	}
	aa = bS
	aG = bT
a8:
	if aF == aa {
		aH = aG
		goto ba
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+aa)+4))
	bU = -1
	aH = base.I32_rotl(eb&int32(int64(bU<<(uint((aF-aa)<<3)%32))^int64(bU))*-1028477379+aG, int32(17)) * 668265263
ba:
	bV = (int32(uint32(aH)>>15) ^ aH) * -2048144777
	bW = (int32(uint32(bV)>>13) ^ bV) * -1028477379
	j = int32(uint32(bW)>>16) ^ bW
	goto w
aW:
	bC = bB + x
	bD = 0
	aA = bD
	bE = bD
	J = x + 2
	aB = 374761393
bb:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+J+2))))
	bG = int32(int64(bF&255<<(uint(aA)%32)) | int64(bE))
	bH = aA + 8
	if bH != 32 {
		Y = bH
		aC = bG
		K = aB
		goto bc
	}
	bI = 0
	Y = bI
	aC = bI
	K = base.I32_rotl(bG*-1028477379+aB, int32(17)) * 668265263
bc:
	bJ = int32(uint32(bF) >> 8)
	if bJ == 0 {
		aD = Y
		aE = aC
		goto bd
	}
	bK = int32(int64(bJ<<(uint(Y)%32)) | int64(aC))
	bL = Y + 8
	if bL == 32 {
		goto be
	}
	aD = bL
	aE = bK
bd:
	if bC <= J {
		goto bf
	}
	bO = aD
	bP = aE
	bQ = K
bg:
	aA = bO
	bE = bP
	J = J + 2
	aB = bQ
	goto bb
bf:
	if aD == 0 {
		L = K
		goto m
	}
	L = base.I32_rotl(aE*-1028477379+K, int32(17)) * 668265263
	goto m
be:
	bM = base.I32_rotl(bK*-1028477379+K, int32(17)) * 668265263
	bN = 0
	if J < bC {
		bO = bN
		bP = bN
		bQ = bM
		goto bg
	}
	L = bM
	goto m
y:
	if cC != 0 {
		goto c
	}
	goto a
z:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bh
	}
	cA = 2147483647
bi:
	if base.F64_ne(E, E) != 0 {
		goto bj
	}
	cB = cA
bk:
	cC = cB
	goto y
aX:
	if base.I32_wrap_i64(f) != 5 {
		goto bl
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cn == 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[34]))
	er = *(*int32)(unsafe.Add(a, uint32(c+eq+ab*24)+8))
	ag = c + 17 + er
	co = cn
bm:
	es = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	if es != base.I32_trunc_sat_f64_u(g) {
		goto bn
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if et&255 == 5 {
		goto c
	}
bn:
	cp = co + -1
	if cp == 0 {
		goto a
	}
	ag = ag + 12
	co = cp
	goto bm
e:
	if z == 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = base.F64_add(base.F64_div(base.F64_convert_i32_s(z-ep), float64(20)), float64(1))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cC = base.I32_trunc_sat_f64_s(E)
	goto y
aY:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b6&8 != 0 {
		goto bo
	}
	if aJ < 1 {
		goto a
	}
	N = y
bp:
	aK = c + N
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ee != j {
		goto bq
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if b7 == base.I32_trunc_sat_f64_u(g) {
		z = N
		goto e
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	fl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fm
	ef = Fn2625(m, b+304, b+288)
	a = m.M
	if ef != 0 {
		z = N
		goto e
	}
bq:
	b8 = N + 20
	if b8 < b0 {
		N = b8
		goto bp
	}
	goto a
aZ:
	b3 = b1
	goto a0
bo:
	if b6&32 == 0 {
		goto br
	}
	aL = c + y
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+19)))
	ad = aM & 31
	b9 = int32(1) << (uint(aM) % 32)
	if b9 < 16 {
		ae = 0
		goto A
	}
	if 15 < uint32(ad) {
		goto bs
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(ad) % 32))
bt:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ae = base.I32_trunc_sat_f64_s(t)
A:
	aN = int32(int64(aL) + int64(int32(20)<<(uint(aM)%32)))
	if ae == 0 {
		goto bu
	}
	base.MemoryFill(m, aN, int32(0), ae)
bu:
	if aI < 1 {
		goto bv
	}
	af = 0
bw:
	eg = *(*int32)(unsafe.Add(a, uint32(aL+af*20)))
	cc = eg
bx:
	O = cc & int32(int64(int32(2)<<(uint(ad)%32))+int64(int32(-1)))
	if b9 < 32769 {
		goto by
	}
	cd = 2
	ce = aN + int32(uint32(O)>>(uint(cd)%32))*20 + O<<(uint(cd)%32)&12
	eh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if eh != 0 {
		goto C
	}
	cf = af + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	aO = cf
bz:
	if aO != aI {
		af = aO
		goto bw
	}
bv:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ek = ej & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(ek)
br:
	ci = c + y
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+19)))
	cj = int32(int64(ci) + int64(int32(20)<<(uint(aP)%32)))
	ck = j
bA:
	P = ck & int32(int64(int32(2)<<(uint(aP)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aP)%32) < 32769 {
		goto bB
	}
	cl = 2
	el = *(*int32)(unsafe.Add(a, uint32(cj+int32(uint32(P)>>(uint(cl)%32))*20+P<<(uint(cl)%32)&12)))
	aQ = el
bC:
	if aQ == 0 {
		goto a
	}
	aR = y + -20 + aQ*20
	aS = c + aR
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	if en != j {
		goto bD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cm == base.I32_trunc_sat_f64_u(g) {
		z = aR
		goto e
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cm)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	fn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	eo = Fn2625(m, b+336, b+320)
	a = m.M
	if eo != 0 {
		z = aR
		goto e
	}
bD:
	ck = P + 1
	goto bA
B:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bE
	}
	ca = 2147483647
bF:
	if base.F64_ne(t, t) != 0 {
		goto bG
	}
	cb = ca
bH:
	ae = cb
	goto A
bs:
	t = base.F64_convert_i32_s(int32(10) << (uint(ad) % 32))
	goto bt
bE:
	ca = -2147483648
	goto bF
bG:
	cb = 0
	goto bH
bI:
	ch = af + 1
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(ch)
	aO = ch
	goto bz
C:
	cc = O + 1
	goto bx
by:
	cg = aN + O>>3*20 + O<<1&14
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if ei == 0 {
		goto bI
	}
	goto C
bB:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(cj+P>>3*20+P<<1&14))))
	aQ = em
	goto bC
bl:
	if ab == 1 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, _consts[34]))
	cr = ab * 24
	cs = cq + cr
	ct = c + cs
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ct)+6)))
	if 11 < uint32(ah) {
		goto bJ
	}
	if ah == 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	aT = c + eu + 8
	aU = 0
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ev == j {
		goto bL
	}
	cu = aU + 1
	if ah != cu {
		aT = aT + 12
		aU = cu
		goto bK
	}
	goto a
D:
	ex = *(*int32)(unsafe.Add(a, uint32(c+cx+cr)+8))
	cy = c + ex + cw*12
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if cz == base.I32_trunc_sat_f64_u(g) {
		goto c
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(cy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	fp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fq
	ey = Fn2625(m, b+368, b+352)
	a = m.M
	if ey == 0 {
		goto a
	}
	goto c
bL:
	cw = aU + 1
	cx = cq
	goto D
bJ:
	cv = Fn1616(m, cs, ah, j)
	a = m.M
	if cv == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, _consts[34]))
	cw = cv
	cx = ew
	goto D
bh:
	cA = -2147483648
	goto bi
bj:
	cB = 0
	goto bk
n:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	goto o
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = s
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	fr = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	ft = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ft
	Fn1152(m, b+640, b+272, b+256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	goto a5
a4:
	if q&4398046511104 != 0 {
		cD = b + 768
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c6, c7, c8, c9, da, db, bd, aD, dc, dd, be, bf, aE, bg, aF int64
	var bh, bi, T, bj, bk, bl, de, df, dg, bm, aG, dh, di, bn, bo, aH int64
	var bp, aI, bq, br, U, bs, bt, bu, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, bv, dt, du, dv, dw, dx, dy, dz, dA, bw, dB, bx, V, dC int64
	var dD, dE, by, W, dF, dG, dH, bz, bA, dI, dJ, bB, X, dK, dL, dM int64
	var bC, Y, dN, dO, dP, bD, bE, Z, dQ, dR, bF, bG, bH, bI, dS, dT int64
	var bJ, bK, dU, dV, dW, dX, dY, dZ, bL, bM, bN, d0, d1, bO, bP, d2 int64
	var d3, d4, d5, aa, d6, d7, bQ, d8, ab, d9, ea, bR, eb, ac, ec, ed int64
	var bS, bT, bU, ee, ef, bV, bW, eg, eh, ei, ej, bX, bY, ek, el, em int64
	var en, eo, ep int64
	var eq, b, r, s, e, bZ, g, h, aJ, b0, J, t, u, b1, v, aK int32
	var er, b2, b3, ad, b4, aL, b5, b6, b7, o, es, w, K, et, eu, ev int32
	var aM, ew, ae, aN, x, ex, ey, ez, eA, eB, aO, eC, eD, eE, eF, b8 int32
	var af, aP, y, eG, eH, eI, eJ, eK, z, L, eL, eM, eN, aQ, eO, ag int32
	var aR, A, eP, eQ, eR, eS, eT, aS, eU, eV, eW, eX, N, eY, b9, ca int32
	var aT, cb, eZ, cc, cd, e0, aU, d, ce, cf, aV, cg, O, B, c, aW int32
	var aX, e1, ch, p, e2, ci, P, e3, C, ah, cj, e4, ck, aY, aZ, a0 int32
	var e5, cl, D, Q, a1, e6, e7, cm, cn, a2, co, f, cp, e8, E, e9 int32
	var fa, cq, R, ai, F, fb, fc, cr, a3, aj, fd, ak, al, cs, am, an int32
	var ct, fe, cu, cv, a4, ao, ff, fg, fh, fi, G, cw, cx, ap, cy, fj int32
	var fk, aq, cz, cA, cB, fl, fm, cC, fn, fo, fp, ar, fq, fr, a5, as int32
	var cD, at, au, cE, fs, cF, cG, a6, av, ft, fu, fv, fw, k, cH, cI int32
	var aw, cJ, cK, cL, a7, ax, fx, fy, fz, fA, H, fB, cM, ay, cN, a8 int32
	var cO, az, cP, cQ, cR, cS, a9, aA, fC, fD, fE, fF, I, fG, cT, aB int32
	var cU, ba, cV, fH, fI, fJ, fK int32
	var fL, fM, cW, cX, fN, l, cY, cZ, bb, c0, c1, c2, fO, n, fP, S float64
	var i, q, c3, bc, aC, fQ, c4, c5, fR, fS float64
	_, _, _, _, _, _, _ = eu, eC, eF, eM, eU, eX, eY
	j = 0
	eq = m.G0
	b = eq - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	fL = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(fL)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	fM = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if h == 67 {
		goto w
	}
	cW = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cW
	aJ = base.I32_trunc_sat_f64_u(fM)
	b0 = 2147483647
	if uint32(aJ) < uint32(b0) {
		goto y
	}
	J = b0
z:
	t = r + J
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	b1 = g & 144
	if b1 != 0 {
		goto A
	}
	cX = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cX
	if b1 == 0 {
		goto C
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
C:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	v = r + bZ
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	b4 = (ad+e)<<3 + 1536
	aL = *(*int32)(unsafe.Add(a, _consts[54]))
	if aL < b4 {
		goto D
	}
	fN = *(*float64)(unsafe.Add(a, _consts[55]))
	cZ = fN
E:
	*(*int32)(unsafe.Add(a, _consts[56])) = base.I32_trunc_sat_f64_u(cZ)
	if u < l4+b3 {
		goto b
	}
	aT = bZ + 40
	if g&32 == 0 {
		goto F
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	cb = Fn1618(m, aT, J, u, b+800, b+784, g, e, ad, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if cb == -1 {
		goto b
	}
	ai = l4
	F = cb
k:
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ai
	if g&33 == fb {
		cr = ai
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	fc = *(*int32)(unsafe.Add(a, _consts[57]))
	cr = fc
G:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dA
	Fn1046(m, b+1104, b+704, b+688, cr, F, e)
	a = m.M
	switch l3 + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a3 = 0
	aj = *(*int32)(unsafe.Add(a, _consts[56]))
	fd = *(*int32)(unsafe.Add(a, _consts[57]))
	ak = e + 1
	if a3 < ak {
		goto J
	}
	al = a3
K:
	cs = 4
	if cs < al {
		goto L
	}
	am = cs
M:
	if 16777217 <= al {
		goto N
	}
	an = am << 3
	ct = an + 16
	if uint32(ct) < 8193 {
		goto O
	}
	fe = Fn2534(m, ct, 72)
	a = m.M
	G = fe
l:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = cx + G
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = am
	cy = G + 16
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3
	if an == cw {
		goto P
	}
	base.MemoryFill(m, cx+cy, int32(0), an)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(G)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bw
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	c3 = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	bc = base.F64_convert_i32_s(F)
	aC = base.F64_convert_i32_s(fd)
	if h != 195 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	Fn1593(m, b+944, b+624, b+608, b+592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
R:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn2617(m, b+1104, base.I32_trunc_sat_f64_u(fQ), b+576)
	a = m.M
	if e == 0 {
		goto S
	}
	aq = r + aj
	cz = e
T:
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cA == -1 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if cB == -1 {
		goto m
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	c4 = base.F64_convert_i32_s(cB)
	c5 = base.F64_convert_i32_s(cA)
	if h != 195 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bB
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn1593(m, b+944, b+496, b+480, b+464)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
V:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn2617(m, b+1104, base.I32_trunc_sat_f64_u(fR), b+448)
	a = m.M
W:
	cC = cz + -1
	if cC != 0 {
		aq = aq + 8
		cz = cC
		goto T
	}
S:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn1160(m, b+1104, b+432)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aC
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fS))
	bF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bF
	bG = 4674210846652497920
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bH
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	Fn1343(m, b+1104, b+416, b+400, b+384, 14)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bJ = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	dU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	Fn1343(m, b+1104, b+368, b+352, b+336, 14)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dZ
	if ar != 0 {
		goto X
	}
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bL
Y:
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	bP = 4674219642745520128
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bP
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bO
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	Fn1343(m, b+1104, b+288, b+272, b+256, 14)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if g&64 == 0 {
		goto Z
	}
	a5 = 0
	if a5 < ak {
		goto aa
	}
	as = a5
ab:
	cD = 4
	if cD < as {
		goto ac
	}
	at = cD
ad:
	if 16777217 <= as {
		goto ae
	}
	au = at << 3
	cE = au + 16
	if uint32(cE) < 8193 {
		goto af
	}
	fs = Fn2534(m, cE, 72)
	a = m.M
	k = fs
n:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = cI + k
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	cJ = k + 16
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5
	if au == cH {
		goto ag
	}
	base.MemoryFill(m, cI+cJ, int32(0), au)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(k)
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[5]))))
	a7 = cK * 12
	ax = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6])))
	fx = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	if uint32(fx) <= uint32(ax) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6]))) = ax + cL
	fy = *(*int32)(unsafe.Add(a, _consts[8]))
	fz = 72
	*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(ax)>>4)))) = uint8(fz)
	H = ax
ai:
	fB = 0
	cM = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = cM + H
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 4
	cN = H + 16
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	base.MemoryFill(m, cM+cN, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d6
	a8 = b + 1104
	Fn2617(m, a8, H, b+240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn2617(m, a8, H, b+224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	Fn2617(m, a8, k, b+208)
	a = m.M
	if e == 0 {
		goto aj
	}
	cO = e
	az = r + aj
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if cP == -1 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if cQ == -1 {
		goto o
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[5]))))
	a9 = cR * 12
	aA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	if uint32(fC) <= uint32(aA) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6]))) = aA + cS
	fD = *(*int32)(unsafe.Add(a, _consts[8]))
	fE = 72
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(aA)>>4)))) = uint8(fE)
	I = aA
am:
	fG = 0
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cT + I
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 4
	cU = I + 16
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	base.MemoryFill(m, cT+cU, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cP)
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	ba = b + 1104
	Fn2617(m, ba, I, b+176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cQ)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ea
	Fn2617(m, ba, I, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(I)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	Fn2617(m, ba, k, b+144)
	a = m.M
an:
	cV = cO + -1
	if cV != 0 {
		cO = cV
		az = az + 8
		goto ak
	}
aj:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn1160(m, b+1024, b+128)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if ar != 0 {
		goto ao
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
p:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = 4674219642745520128
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	Fn1343(m, b+1104, b+80, b+64, b+48, 14)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	bX = 4674224040792031232
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	ek = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn1343(m, b+1104, b+32, b+16, b, 14)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
Z:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
d:
	m.G0 = b + 1120
	return
w:
	cW = float64(1)
	goto x
y:
	J = aJ
	goto z
A:
	cX = float64(1)
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	if aL != 0 {
		goto ap
	}
	l = float64(1024)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = l
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b7 = base.I32_trunc_sat_f64_s(l)
ar:
	o = b7
as:
	if o < b4 {
		o = o << 1
		goto as
	}
	if uint32(o) < 8193 {
		goto at
	}
	es = m.G0
	w = es - 32
	m.G0 = w
	K = o
r:
	et = *(*int32)(unsafe.Add(a, _consts[44]))
	if et != 0 {
		goto au
	}
	Fn2536(m)
	a = m.M
	goto r
ap:
	l = base.F64_convert_i32_s(aL)
	goto aq
q:
	if base.F64_lt(l, float64(0)) != 0 {
		goto av
	}
	b5 = 2147483647
aw:
	if base.F64_ne(l, l) != 0 {
		goto ax
	}
	b6 = b5
ay:
	b7 = b6
	goto ar
av:
	b5 = -2147483648
	goto aw
ax:
	b6 = 0
	goto ay
e:
	*(*int64)(unsafe.Add(a, _consts[58])) = 195
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = o
	b9 = 2147483647
	if uint32(N) < uint32(b9) {
		goto az
	}
	ca = b9
aA:
	cY = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, _consts[55])) = cY
	cZ = cY
	goto E
at:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[45]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[5]))))
	aP = b8 * 12
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	eG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	if uint32(eG) <= uint32(y) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6]))) = y + af
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[8]))
	eJ = 254
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(y)>>4)))) = uint8(eJ)
	if af == eH {
		N = y
		goto e
	}
	base.MemoryFill(m, r+y, int32(0), af)
	N = y
	goto e
aC:
	N = aO
	goto e
aD:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = eD
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	de = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(de) >> 20)
	eE = *(*int32)(unsafe.Add(a, _consts[48]))
	eF = Fn2506(m, eE, 33561962, w)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = w + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6]))) = x + ae
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	ez = -2
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(x)>>4)))) = uint8(ez)
	if ae == 0 {
		aO = x
		goto h
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eB+x, eA, ae)
	aO = x
	goto h
au:
	eu = 0
	da = *(*int64)(unsafe.Add(a, _consts[49]))
	db = *(*int64)(unsafe.Add(a, _consts[50]))
	bd = da + db
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	dc = *(*int64)(unsafe.Add(a, _consts[52]))
	if dc < 51 {
		aF = aD
		goto aF
	}
	dd = *(*int64)(unsafe.Add(a, _consts[53]))
	be = dd << 1
	bf = 134217728
	if be < bf {
		goto aG
	}
	aE = bf
aH:
	if aD < aE {
		goto aI
	}
	bg = aD
aJ:
	aF = bg
aF:
	bh = 134217728
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(bi) < uint64(bh) {
		goto aK
	}
	T = 0
aL:
	bj = 1048576
	if uint64(bj) < uint64(T) {
		goto aM
	}
	bk = bj
aN:
	if uint64(T) < uint64(aF) {
		goto aO
	}
	bl = aF
aP:
	if bd < bl {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[49])) = 0
	Fn2555(m, bd)
	a = m.M
aQ:
	if uint32(K) < 8193 {
		goto aR
	}
	ev = Fn2556(m, K, 0)
	a = m.M
	aO = ev
	goto h
aG:
	aE = be
	goto aH
aI:
	bg = aE
	goto aJ
aK:
	T = int64(uint64(bh-bi) >> 2)
	goto aL
aM:
	bk = T
	goto aN
aO:
	bl = bk
	goto aP
aR:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[45]))))
	ew = Fn2554(m, aM)
	a = m.M
	if ew == 0 {
		goto aD
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[5]))))
	aN = aM * 12
	x = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	ex = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	if uint32(ex) <= uint32(x) {
		K = ae
		goto r
	}
	goto aE
aB:
	eK = m.G0
	z = eK - 32
	m.G0 = z
	L = af
s:
	eL = *(*int32)(unsafe.Add(a, _consts[44]))
	if eL != 0 {
		goto aS
	}
	Fn2536(m)
	a = m.M
	goto s
aT:
	N = aS
	goto e
aU:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eV
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	dj = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(dj) >> 20)
	eW = *(*int32)(unsafe.Add(a, _consts[48]))
	eX = Fn2506(m, eW, 33561962, z)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = z + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6]))) = A + ag
	eQ = *(*int32)(unsafe.Add(a, _consts[8]))
	eR = -2
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(A)>>4)))) = uint8(eR)
	if ag == 0 {
		aS = A
		goto i
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eT+A, eS, ag)
	aS = A
	goto i
aS:
	eM = 0
	df = *(*int64)(unsafe.Add(a, _consts[49]))
	dg = *(*int64)(unsafe.Add(a, _consts[50]))
	bm = df + dg
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	dh = *(*int64)(unsafe.Add(a, _consts[52]))
	if dh < 51 {
		aI = aG
		goto aW
	}
	di = *(*int64)(unsafe.Add(a, _consts[53]))
	bn = di << 1
	bo = 134217728
	if bn < bo {
		goto aX
	}
	aH = bo
aY:
	if aG < aH {
		goto aZ
	}
	bp = aG
a0:
	aI = bp
aW:
	bq = 134217728
	br = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(br) < uint64(bq) {
		goto a1
	}
	U = 0
a2:
	bs = 1048576
	if uint64(bs) < uint64(U) {
		goto a3
	}
	bt = bs
a4:
	if uint64(U) < uint64(aI) {
		goto a5
	}
	bu = aI
a6:
	if bm < bu {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[49])) = 0
	Fn2555(m, bm)
	a = m.M
a7:
	if uint32(L) < 8193 {
		goto a8
	}
	eN = Fn2556(m, L, 0)
	a = m.M
	aS = eN
	goto i
aX:
	aH = bn
	goto aY
aZ:
	bp = aH
	goto a0
a1:
	U = int64(uint64(bq-br) >> 2)
	goto a2
a3:
	bt = U
	goto a4
a5:
	bu = bt
	goto a6
a8:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[45]))))
	eO = Fn2554(m, aQ)
	a = m.M
	if eO == 0 {
		goto aU
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	aR = aQ * 12
	A = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	if uint32(eP) <= uint32(A) {
		L = ag
		goto s
	}
	goto aV
az:
	ca = N
	goto aA
b:
	if g&33 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
a9:
	switch l3 + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if g&4 != 0 {
		goto t
	}
	if b2&255 != 1 {
		goto t
	}
	if l4 != 0 {
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	cc = 0
	cd = Fn1618(m, aT, J, u, b+736, b+720, g, e, ad, cc)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cd != -1 {
		ai = cc
		F = cd
		goto k
	}
	goto b
a:
	return
t:
	aU = b2 & 255
	if aU != 2 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	n = float64(2)
bd:
	d = u - b3
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aV = base.I32_trunc_sat_f64_s(n)
be:
	if d < l4 {
		goto b
	}
	cg = v + 8
	O = t + 4
	B = d + 1
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	c = l4
	S = n
bf:
	switch aV + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	if aV != 1 {
		f = c
		q = S
		goto c
	}
	if c == 0 {
		f = c
		q = S
		goto c
	}
	if d < c {
		goto b
	}
	Q = c
	a1 = t + 2 + c<<1
bi:
	if h != 67 {
		goto bj
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	i = base.F64_convert_i32_u(e6)
bk:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto v
	}
	a2 = base.I32_trunc_sat_f64_s(i)
bl:
	switch a2 + -10 {
	case 0, 3:
		f = Q
		q = i
		goto c
	case 1, 2:
		goto bm
	default:
	}
	if uint32(a2+-8232) < 2 {
		f = Q
		q = i
		goto c
	}
bm:
	co = Q + 1
	if B != co {
		Q = co
		a1 = a1 + 2
		goto bi
	}
	goto b
bc:
	if aU == 1 {
		goto bn
	}
	bb = float64(0)
bo:
	if er&255 != 0 {
		goto bp
	}
	c0 = float64(3)
bq:
	if h == 67 {
		goto br
	}
	c1 = float64(3)
bs:
	if aU == 3 {
		goto bt
	}
	c2 = bb
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c2
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bv
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	n = fO
	goto bd
bn:
	bb = float64(1)
	goto bo
bp:
	c0 = bb
	goto bq
br:
	c1 = c0
	goto bs
bt:
	c2 = c1
	goto bu
u:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bv
	}
	ce = 2147483647
bw:
	if base.F64_ne(n, n) != 0 {
		goto bx
	}
	cf = ce
by:
	aV = cf
	goto be
bv:
	ce = -2147483648
	goto bw
bx:
	cf = 0
	goto by
c:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dw
	cp = Fn1618(m, aT, J, u, b+768, b+752, g, e, ad, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if cp == -1 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = q
	ai = f
	F = cp
	goto k
bh:
	if h == 67 {
		goto bA
	}
	if d < c {
		D = c
		goto f
	}
	ah = c
bB:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O+ah))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(cj)>>3)))))
	if int32(uint32(e4)>>(uint(cj&7)%32))&1 != 0 {
		D = ah
		goto f
	}
	ck = ah + 1
	if B != ck {
		ah = ck
		goto bB
	}
bC:
	D = B
f:
	if d < D {
		goto b
	}
	f = D
	q = S
	goto c
bg:
	if h != 67 {
		goto bD
	}
	if d < c {
		C = c
		goto g
	}
	aW = c
	aX = O + c<<1
bE:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if e1 == aK {
		C = aW
		goto g
	}
	ch = aW + 1
	if B != ch {
		aW = ch
		aX = aX + 2
		goto bE
	}
bF:
	C = B
g:
	if C <= d {
		f = C
		q = S
		goto c
	}
	goto b
bD:
	p = c
bG:
	if d < p+3 {
		goto bH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+p)))
	ci = e2 ^ aK*16843009
	if (ci^-1)&(ci+-16843009)&-2139062144 == 0 {
		p = p + 4
		goto bG
	}
bH:
	if !(p <= d) {
		C = p
		goto g
	}
	P = p
bI:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	if aK == e3 {
		C = P
		goto g
	}
	if P < d {
		P = P + 1
		goto bI
	}
	goto bF
bA:
	if d < c {
		D = c
		goto f
	}
	aY = c
	aZ = O + c<<1
bJ:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if 255 < uint32(a0) {
		goto bK
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(a0)>>3)))))
	if int32(uint32(e5)>>(uint(a0&7)%32))&1 != 0 {
		D = aY
		goto f
	}
bK:
	cl = aY + 1
	if B != cl {
		aY = cl
		aZ = aZ + 2
		goto bJ
	}
	goto bC
bj:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+3+Q))))
	i = base.F64_convert_i32_u(e7)
	goto bk
v:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bL
	}
	cm = 2147483647
bM:
	if base.F64_ne(i, i) != 0 {
		goto bN
	}
	cn = cm
bO:
	a2 = cn
	goto bl
bL:
	cm = -2147483648
	goto bM
bN:
	cn = 0
	goto bO
bz:
	E = f + 1
	if base.F64_ne(fP, float64(0)) != 0 {
		goto bP
	}
	R = E
j:
	if R <= d {
		c = R
		S = q
		goto bf
	}
	goto b
bP:
	if !(E < u) {
		R = E
		goto j
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(t+E<<1)+4)))
	if e9&64512 != 56320 {
		R = E
		goto j
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(t+f<<1)+4)))
	if fa&64512 == 55296 {
		goto bQ
	}
	cq = E
bR:
	R = cq
	goto j
bQ:
	cq = f + 2
	goto bR
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto d
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(F)
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
J:
	al = ak
	goto K
L:
	am = al
	goto M
N:
	Fn2602(m, base.I64_extend_i32_u(am))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+23)>>3))+uint32(_consts[45]))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[5]))))
	a4 = cu * 12
	ao = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6])))
	ff = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	if !(uint32(ff) <= uint32(ao)) {
		*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[6]))) = ao + cv
		fg = *(*int32)(unsafe.Add(a, _consts[8]))
		fh = 72
		*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(ao)>>4)))) = uint8(fh)
		G = ao
		goto l
	}
	fi = Fn2534(m, cv, 72)
	a = m.M
	G = fi
	goto l
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bc
	by = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dH
	Fn1142(m, b+944, b+672, b+656, b+640)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto R
m:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	Fn2617(m, b+1104, G, b+560)
	a = m.M
	goto W
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bC = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	Fn1142(m, b+944, b+544, b+528, b+512)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto V
X:
	bM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bN
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bM
	Fn1044(m, b+1008, ar, aj, b+320, h, b+304)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto Y
aa:
	as = ak
	goto ab
ac:
	at = as
	goto ad
ae:
	Fn2602(m, base.I64_extend_i32_u(at))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+23)>>3))+uint32(_consts[45]))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[5]))))
	a6 = cF * 12
	av = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6])))
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7])))
	if !(uint32(ft) <= uint32(av)) {
		*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[6]))) = av + cG
		fu = *(*int32)(unsafe.Add(a, _consts[8]))
		fv = 72
		*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(av)>>4)))) = uint8(fv)
		k = av
		goto n
	}
	fw = Fn2534(m, cG, 72)
	a = m.M
	k = fw
	goto n
ah:
	fA = Fn2534(m, cL, 72)
	a = m.M
	H = fA
	goto ai
o:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn2617(m, b+1104, k, b+192)
	a = m.M
	goto an
al:
	fF = Fn2534(m, cS, 72)
	a = m.M
	I = fF
	goto am
ao:
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn1044(m, b+1008, ar, aj, b+112, h, b+96)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, ad, ae, af, bL, bM, O, bN, ag, bO, bP, ah, ai, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, aj, ak, al, bY, bZ, am, j, an, ao, b0, ap int64
	var b1, b2, aq, b3, b4, b5, b6, b7, b8, b9, ar, ca, as, k, at, au int64
	var cb, cc, cd, ce, cf, av, l, aw, ax, cg, ch, ci, cj, ck, ay, n int64
	var az, aA, cl, cm, cn, co, cp, aB, o, aC, aD, cq, cr, cs, ct, cu int64
	var aE, p, aF, aG, cv, cw, cx, cy, cz, aH, q, aI, aJ, cA, cB, cC int64
	var cD, cE, aK, r, aL, aM, cF, cG, cH, cI, cJ, P, cK, aN, x, cL int64
	var cM, cN, aO, s, cO, cP, cQ, f, cR, cS, Q, cT, cU, R, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, aP, c3, aQ, c4, c5, aR, aS, c6, c7, c8 int64
	var c9, da, db int64
	var dc, b, dd, S, de, E, df, aT, dg, dh, di, dj, T, aU, dk, e int32
	var c, t, U, dl, F, dm, aV, dn, do, dp, dq, aW, dr, ds, dt, du int32
	var dv, dw, dx, aX, dy, dz, dA, dB, aY, dC, dD, dE, dF, aZ, dG, dH int32
	var dI, dJ, a0, dK, dL, dM, dN, a1, dO, dP, dQ, dR, a2, dS, dT, dU int32
	var dV, a3, dW, G, u, dX, g, a4, dY, V, a5, a6, W, a7, a8, dZ int32
	var d0, d1, h, d2, d3, a9, d4, d5, ba, d6, d7, bb, d8, d9, bc, bd int32
	var be, X, H, ea, eb, ec, Y, ed, ee, Z, bf, ef int32
	var bg, bh, eg, eh, ei, ej, ek, el, bi, v, em, I, J, bj, K, bk float64
	var bl, bm, aa, bn, bo, en, y, z, A, B, C, bp, bq, D, br, eo float64
	var ab, bs, bt, i, bu, bv, bw, L, N, ep, eq, bx, by, bz, er, es float64
	var bA, bB, bC, bD, ac, bE, w, bF, et, bG, eu, bH, bI, bJ, bK, ev float64
	var ew float64
	_ = dY
	d = 0
	dc = m.G0
	b = dc - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dd != 0 {
		goto u
	}
	S = b + 768
	de = m.G0
	E = de - 16
	m.G0 = E
	df = *(*int32)(unsafe.Add(a, _consts[59]))
	aT = Fn1075(m, df, 1, E+8)
	a = m.M
	if aT == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = aT
w:
	m.G0 = E + 16
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dh = base.I32_div_s(dg, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bM), float64(1000)), base.F64_convert_i32_s(dh))
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn1088(m, b+688, b+80)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(O) < uint64(ag+-1) {
		goto x
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto p
	}
b:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
y:
	m.G0 = b + 784
	return
u:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(ei)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dw != 0 {
		goto B
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = as
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	if base.I32_wrap_i64(au) != 1 {
		goto C
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
D:
	v = *(*float64)(unsafe.Add(a, uint32(b)+768))
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dz) < 2 {
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(dA) {
		goto F
	}
E:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	if base.I32_wrap_i64(ax) != 1 {
		goto G
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
H:
	em = *(*float64)(unsafe.Add(a, uint32(b)+768))
	I = float64(0)
	if t < 3 {
		y = float64(1)
		z = I
		A = I
		B = I
		C = I
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dD) < 3 {
		goto I
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(dE) {
		goto J
	}
I:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
h:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	if base.I32_wrap_i64(aA) != 1 {
		goto K
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
L:
	J = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 3 {
		goto M
	}
	bj = float64(0)
	bk = bj
	bl = bj
N:
	bm = float64(0)
	y = J
	z = bk
	A = bl
	B = bm
	C = bm
g:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = v
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	cK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
	G = b + 768
	u = b + 368
	dX = m.G0
	g = dX - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	if aN == P {
		goto O
	}
	bp = float64(0)
P:
	*(*float64)(unsafe.Add(a, uint32(G))) = bp
	if aN != 1 {
		goto Q
	}
	bq = *(*float64)(unsafe.Add(a, uint32(u)))
	x = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	cL = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cN
	a4 = Fn2638(m, g+16, g)
	a = m.M
	if a4 != 2 {
		h = a4
		goto c
	}
	dY = base.B2i32(base.I32_wrap_i64(x) == 2)
	if base.I32_wrap_i64(x) == 2 {
		goto R
	}
	D = bq
S:
	if base.I32_wrap_i64(x) == 2 {
		goto T
	}
	aO = x
U:
	V = base.I32_wrap_i64(aO)
	a5 = V & -129
	if a5 != 67 {
		goto q
	}
	if V != 1 {
		goto q
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto V
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	if h != 0 {
		goto W
	}
	br = float64(1)
X:
	*(*float64)(unsafe.Add(a, uint32(G))) = br
Q:
	m.G0 = g + 32
	eo = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(eo, float64(0)) != 0 {
		bw = math.Float64frombits(uint64(0x7ff8000000000000))
		goto Y
	}
	ab = float64(0)
	if base.F64_gt(v, ab)|base.F64_lt(v, ab) != 1 {
		i = ab
		goto n
	}
	if base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Z
	}
	i = v
n:
	if base.F64_le(i, float64(99)) != 0 {
		goto aa
	}
	bu = i
ab:
	if base.F64_ge(i, float64(0)) != 0 {
		goto ac
	}
	bv = i
ad:
	bw = bv
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = em
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	cO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cQ
	Fn1091(m, b+768, b+352, b+336, b+320)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = B
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	cR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	L = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	cT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	cU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	Fn1659(m, b+768, b+304, b+288, b+272, b+256)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+776))
	N = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a9 = 1
	if base.I32_wrap_i64(Q) != a9 {
		ba = a9
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	if Q != 1 {
		goto af
	}
	bx = L
	by = L
ag:
	bz = base.F64_sub(by, bx)
	ba = base.F64_ne(bz, bz)
ae:
	if base.I32_wrap_i64(R) != 1 {
		bb = 1
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	if R != 1 {
		goto ai
	}
	bA = N
	bB = N
aj:
	bC = base.F64_sub(bB, bA)
	bb = base.F64_ne(bC, bC)
ah:
	bD = math.Float64frombits(uint64(0x7ff8000000000000))
	if bb|ba != 0 {
		w = bD
		goto r
	}
	ac = base.F64_add(base.F64_mul(L, float64(8.64e+07)), N)
	bE = base.F64_sub(ac, ac)
	if base.F64_ne(bE, bE) != 0 {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	w = ac
r:
	bF = base.F64_sub(w, w)
	if base.F64_ne(bF, bF) != 0 {
		bG = bD
		goto ak
	}
	et = Fn2527(m, w, 0)
	a = m.M
	bG = base.F64_sub(w, et)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bG
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c3
	Fn1071(m, b+768, b+176)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
al:
	eu = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bH = eu
am:
	d9 = 1
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	bd = 10
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<(uint(d9)%32))+uint32(_consts[5]))))
	X = bc * 12
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	ea = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(ea) <= uint32(H) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = H + be
	eb = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(H)>>4)))) = uint8(bd)
	Y = H
ao:
	*(*float64)(unsafe.Add(a, uint32(e+Y))) = bH
	bI = base.F64_convert_i32_u(Y)
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aQ+-1) {
		goto ap
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto o
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*float64)(unsafe.Add(a, uint32(l0))) = bI
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(E)+8))
	ae = 1000000000
	af = base.I64_div_u_s(ad, ae)
	*(*int64)(unsafe.Add(a, uint32(S))) = af
	bL = ad - af*ae
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(bL)
	goto w
p:
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eg) == 57568 {
		goto b
	}
	ah = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ai
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	Fn1170(m, b+768, b+48, b+32, 132808088)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if T&-129 == 67 {
		goto b
	}
	if T < 6 {
		goto b
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aU = 0
	if base.B2i32(T != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eh) != aU) == aU {
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	Fn1179(m, b+736, b+16, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
x:
	if ag == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	di = Fn2518(m, b+64)
	a = m.M
	if di == 0 {
		goto b
	}
	goto p
a:
	return
A:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dp != 0 {
		goto aq
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = am
i:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b0
	if base.I32_wrap_i64(ao) != 10 {
		goto ar
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ek = *(*float64)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ej))))
	bi = ek
as:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bi
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ca
	Fn1071(m, b+768, b+496)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto al
z:
	U = b + 768
	dl = m.G0
	F = dl - 16
	m.G0 = F
	dm = *(*int32)(unsafe.Add(a, _consts[59]))
	aV = Fn1075(m, dm, 1, F+8)
	a = m.M
	if aV == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = aV
au:
	m.G0 = F + 16
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+776))
	do = base.I32_div_s(dn, int32(1000000))
	bH = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bZ), float64(1000)), base.F64_convert_i32_s(do))
	goto am
at:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	aj = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ak = 1000000000
	al = base.I64_div_u_s(aj, ak)
	*(*int64)(unsafe.Add(a, uint32(U))) = al
	bY = aj - al*ak
	*(*uint32)(unsafe.Add(a, uint32(U)+8)) = uint32(bY)
	goto au
aq:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+dq)))
	if j == 0 {
		an = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = an
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
		goto i
	}
	if j&4398046511104 != 0 {
		aW = b + 768
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
ar:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	aq = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ap
	Fn1158(m, b+672, b+560, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if b3&4294967167 != 67 {
		goto av
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b5
	Fn1089(m, b+768, b+512)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
s:
	el = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bi = el
	goto as
av:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dt == 1 {
		b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = b7
		goto s
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	Fn1020(m, b+768, b+528)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto s
B:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+dx)))
	if k == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
		goto e
	}
	if k&4398046511104 != 0 {
		aX = b + 768
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
C:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cf
	Fn1020(m, b+768, b+480)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto D
F:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dB)+8))
	if l == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		aY = b + 768
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
G:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ck
	Fn1020(m, b+768, b+464)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto H
J:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+dF)+16))
	if n == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
		goto h
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
		goto h
	}
	if n&4398046511104 != 0 {
		aZ = b + 768
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
K:
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	Fn1020(m, b+768, b+448)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto L
aw:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dL) < 5 {
		goto ax
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(dM) {
		goto ay
	}
ax:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
j:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cv
	if base.I32_wrap_i64(aG) != 1 {
		goto az
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
aA:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 5 {
		goto aB
	}
	bn = float64(0)
	y = J
	z = bn
	A = K
	B = aa
	C = bn
	goto g
M:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dH) < 4 {
		goto aC
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(dI) {
		goto aD
	}
aC:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
k:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cq
	if base.I32_wrap_i64(aD) != 1 {
		goto aE
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
aF:
	K = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 5 <= uint32(t) {
		goto aw
	}
	bk = float64(0)
	bl = K
	goto N
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dJ)+24))
	if o == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
		goto k
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
		goto k
	}
	if o&4398046511104 != 0 {
		a0 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aE:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cu
	Fn1020(m, b+768, b+432)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto aF
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+dN)+32))
	if p == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
		goto j
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
		goto j
	}
	if p&4398046511104 != 0 {
		a1 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
az:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cz
	Fn1020(m, b+768, b+416)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aA
aB:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dP) < 6 {
		goto aG
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 < uint32(dQ) {
		goto aH
	}
aG:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
l:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	if base.I32_wrap_i64(aJ) != 1 {
		goto aI
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
aJ:
	bo = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 7 <= uint32(t) {
		goto aK
	}
	y = J
	z = bo
	A = K
	B = aa
	C = float64(0)
	goto g
aH:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+dR)+40))
	if q == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
		goto l
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
		goto l
	}
	if q&4398046511104 != 0 {
		a2 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
aI:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cE
	Fn1020(m, b+768, b+400)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aJ
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dT) < 7 {
		goto aL
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(dU) {
		goto aM
	}
aL:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aM
	cF = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cF
	if base.I32_wrap_i64(aM) != 1 {
		goto aN
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cH
aO:
	en = *(*float64)(unsafe.Add(a, uint32(b)+768))
	y = J
	z = bo
	A = K
	B = aa
	C = en
	goto g
aM:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+dV)+48))
	if r == 0 {
		aL = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aL
		goto m
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
		goto m
	}
	if r&4398046511104 != 0 {
		a3 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
aN:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cJ
	Fn1020(m, b+768, b+384)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto aO
O:
	bp = float64(1)
	goto P
R:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bq))
	goto S
t:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+a8)))
	h = base.B2i32(d1 == dZ)
	goto c
q:
	W = 0
	if V != 1 {
		h = W
		goto c
	}
	if a5 != 67 {
		h = W
		goto c
	}
	if base.F64_ne(D, float64(0)) != 0 {
		h = W
		goto c
	}
	a7 = base.I32_trunc_sat_f64_u(D)
	if a7 != 0 {
		a8 = a7
		goto t
	}
	h = 1
	goto c
T:
	aO = 1
	goto U
V:
	a6 = base.I32_trunc_sat_f64_u(D)
	if a6 != 0 {
		a8 = a6
		goto t
	}
	h = 1
	goto c
W:
	br = float64(0)
	goto X
Z:
	bs = float64(0)
	bt = base.F64_trunc(v)
	if base.F64_eq(bt, bs) != 0 {
		i = bs
		goto n
	}
	i = bt
	goto n
aa:
	bu = base.F64_add(i, float64(1900))
	goto ab
ac:
	bv = bu
	goto ad
af:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	Fn1032(m, b+768, b+240)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	ep = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1032(m, b+752, b+224)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bx = eq
	by = ep
	goto ag
ai:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	Fn1032(m, b+768, b+208)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	er = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1032(m, b+752, b+192)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bA = es
	bB = er
	goto aj
an:
	ec = Fn2534(m, be, bd)
	a = m.M
	Y = ec
	goto ao
o:
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ev) == 57568 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 10
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bI
	aR = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	Fn1170(m, b+768, b+144, b+128, 132808088)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if Z&-129 == 67 {
		goto d
	}
	if Z < 6 {
		goto d
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bf = 0
	if base.B2i32(Z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ew) != bf) == bf {
		goto d
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = db
	Fn1179(m, b+736, b+112, b+96)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto d
ap:
	if aQ == 0 {
		goto d
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c5
	ed = Fn2518(m, b+160)
	a = m.M
	if ed == 0 {
		goto d
	}
	goto o
	goto o
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, cO, b, bb, bc, au, W, cP, cQ, cR, cS, o, cT, bd, X, be int32
	var bf, bg, av, Y, cU, cV, cW, cX, e, cY, bh, Z, bi, f, aw, ax int32
	var cZ, bj, aa, bk, bl, k, r, c0, c1, c2, bm, bn, ab, bo, c3, J int32
	var bp, ay, x, c4, bq, ac, c5, ad, ae, br, bs, bt, K, az, bu, bv int32
	var aA, aB, bw, bx, aC, y, by, bz, af, bA, c6, aD, bB, p, c7, bC int32
	var z, bD, bE, ag, bF, c8, aE, bG, d, c9, da, db, bH, aF, L, aG int32
	var dc, dd, de, bI, df, bJ, c, l, dg, dh, di, s, aH, bK, aI, bL int32
	var A, aJ, dj, dk, dl, bM, dm, bN, bO, bP, bQ, aK, ah, g, B, N int32
	var dn, bR, do, dp, bS, bT, bU, dq, dr, bV, ds, bW, dt, O, du, bX int32
	var bY, ai, bZ, dv, q, P, b0, dw, Q, aL, b1, C, aM, aj, dx, dy int32
	var dz, b2, dA, b3, ak, b4, dB, aN, b5, al, b6, n, aO, am, R, dC int32
	var b7, dD, dE, b8, b9, ca, dF, dG, cb, dH, cc, dI, dJ, dK, cd, ce int32
	var an, cf, dL, S, cg, T, h, aP, ch, aQ, aR, ci, cj, ck, dM, dN int32
	var dO, aS, dP, cl, cm, cn, co, cp, ao, cq, dQ, D, cr, E, cs, F int32
	var ap, aT, aU, aV, ct, cu, dR, dS, aW int32
	var i, dT, aX, dU, cv, dV, dW, dX, dY, dZ, aY, d0, cw, d1, d2, d3 int64
	var d4, d5, aZ, d6, cx, d7, d8, d9, ea, eb, ec, ed, ee, ef, t, cy int64
	var cz, cA, aq, eg, eh, cB, u, cC, ei, ej, cD, ek, el, em, en, eo int64
	var cE, ep, eq, a0, er, cF, es, et, eu, ev, ew, ex, ey, v, cG, cH int64
	var cI, ar, ez, eA, eB, eC, eD, eE, eF, eG, cJ, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, cK, cL, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2 int64
	var cM, e3, a1, a2, as, e4, G, j, U, a3, e5, V, a4, e6, e7, a5 float64
	var e8, w, H, a6, cN, a7, I, a8, e9, a9, ba float64
	at = 0
	i = 0
	cO = m.G0
	b = cO - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[5]))))
	au = bb * 12
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	if uint32(cP) <= uint32(W) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))) = W + bc
	cQ = *(*int32)(unsafe.Add(a, _consts[8]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(W)>>4)))) = uint8(cR)
	o = W
G:
	cT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	X = bd + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	be = o + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	cM = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cM
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[5]))))
	av = bf * 12
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	if uint32(cU) <= uint32(Y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6]))) = Y + bg
	cV = *(*int32)(unsafe.Add(a, _consts[8]))
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(Y)>>4)))) = uint8(cW)
	e = Y
I:
	cY = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = bh + e
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 4
	bi = e + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	base.MemoryFill(m, bh+bi, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = l2 & 1
	ax = aw & int32(uint32(l2^-1)>>3)
	if ax == 0 {
		x = at
		goto q
	}
	if f != 72 {
		x = at
		goto q
	}
	cZ = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	e3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = bj + base.I32_trunc_sat_f64_u(e3)
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bk < 1 {
		p = cZ
		goto b
	}
	bl = 0
	k = bl
	r = bl
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c0) <= uint32(r) {
		J = k
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(c1) <= uint32(r) {
		J = k
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dT = *(*int64)(unsafe.Add(a, uint32(bj+c2+r<<3)))
	if dT == 0 {
		J = k
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a1 = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a1
	bm = k + 1
	if -1 < k {
		ab = k
		goto K
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto L
	}
	bn = 0
M:
	ab = bn
K:
	if bm < k {
		goto N
	}
	bo = bm
O:
	a2 = base.F64_convert_i32_s(r)
	if 2147483646 < uint32(ab) {
		goto r
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(ab)) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a2
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	dU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dU
	Fn2609(m, e, ab, b+544)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aX
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a2
P:
	J = bo
h:
	bp = r + 1
	if bp < r {
		goto Q
	}
	ay = bp
R:
	if ay < bk {
		k = J
		r = ay
		goto J
	}
	x = J
q:
	if ax == 0 {
		p = x
		goto b
	}
	if uint32(f+-92) < 4294967284 {
		p = x
		goto b
	}
	as = float64(0)
	c4 = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = bq + base.I32_trunc_sat_f64_u(e4)
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(bq+(c5-ad)+-4)))
	if ae < c4 {
		j = as
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < br {
		aB = br
		goto s
	}
	if 83 <= uint32(f) {
		goto S
	}
	K = 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if -1 < az {
		goto T
	}
	if ae < ad {
		j = as
		goto c
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ae-ad), base.F64_convert_i32_u(K)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aA = base.I32_trunc_sat_f64_s(G)
U:
	if aA < 0 {
		j = as
		goto c
	}
	aB = aA
s:
	j = base.F64_convert_i32_u(aB)
c:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aC = base.I32_trunc_sat_f64_s(j)
V:
	if aC < 1 {
		p = x
		goto b
	}
	y = x
	by = aC
	U = float64(0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a3 = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a3
	if -1 < y {
		af = y
		goto X
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto Y
	}
	bz = 0
Z:
	af = bz
X:
	bA = y + 1
	if 2147483646 < uint32(af) {
		goto v
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(af)) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = U
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	Fn2609(m, e, af, b+480)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = U
aa:
	if bA < y {
		goto ab
	}
	aD = bA
ac:
	bB = by + -1
	if bB != 0 {
		y = aD
		by = bB
		U = base.F64_add(U, float64(1))
		goto W
	}
	p = aD
b:
	if aw == 0 {
		d = p
		goto j
	}
	if base.B2i32(f == 36)|base.B2i32(f&-129 == 67) == 0 {
		d = p
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(c7+base.I32_trunc_sat_f64_u(e5))))
	if bC < 1 {
		d = p
		goto j
	}
	z = p
	bD = bC
	V = float64(0)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a4 = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a4
	if -1 < z {
		ag = z
		goto ae
	}
	if base.F64_gt(a4, float64(0)) != 0 {
		goto af
	}
	bE = 0
ag:
	ag = bE
ae:
	bF = z + 1
	if 2147483646 < uint32(ag) {
		goto w
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ag)) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d6
	Fn2609(m, e, ag, b+416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
ah:
	if bF < z {
		goto ai
	}
	aE = bF
aj:
	bG = bD + -1
	if bG != 0 {
		z = aE
		bD = bG
		V = base.F64_add(V, float64(1))
		goto ad
	}
	d = aE
j:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	Fn1160(m, b+688, b+400)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if da == 7 {
		goto ak
	}
	if d < 1 {
		E = d
		goto d
	}
	db = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = bH + e
	L = db
	aG = bH
al:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ef
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(dc) <= uint32(L) {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(dd) <= uint32(L) {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aG+de)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
l:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cA
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn1439(m, b+816, b+384, b+368)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eh
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn2609(m, base.I32_trunc_sat_f64_u(e6), L, b+352)
	a = m.M
	bJ = L + 1
	if d != bJ {
		L = bJ
		aG = aG + 8
		goto al
	}
	E = d
d:
	cs = 0
	if cs < E {
		goto an
	}
	F = cs
ao:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = ap + o
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aU) <= uint32(F) {
		aW = ap
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aV) <= uint32(F) {
		aW = ap
		goto x
	}
	if uint32(aU) < uint32(aV) {
		goto ap
	}
	ct = aV
aq:
	cu = (ct - F) << 3
	if cu == 0 {
		goto ar
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	base.MemoryFill(m, ap+dR+F<<3, int32(0), cu)
ar:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = dS
x:
	*(*int32)(unsafe.Add(a, uint32(aW+o))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 912
	return
F:
	cS = Fn2534(m, bc, 72)
	a = m.M
	o = cS
	goto G
H:
	cX = Fn2534(m, bg, 72)
	a = m.M
	e = cX
	goto I
L:
	bn = -1
	goto M
N:
	bo = 2147483647
	goto O
r:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a2
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cv
	dV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dZ
	Fn1157(m, b+848, b+592, b+576, b+560)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		goto P
	}
a:
	return
Q:
	ay = 2147483647
	goto R
S:
	if !(85 <= uint32(f)) {
		K = 2
		goto i
	}
	if !(87 <= uint32(f)) {
		K = 4
		goto i
	}
	if f == 90 {
		goto as
	}
	bs = 8
at:
	if f == 89 {
		goto au
	}
	bt = bs
av:
	K = bt
	goto i
as:
	bs = 4
	goto at
au:
	bt = 2
	goto av
t:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aw
	}
	bu = 2147483647
ax:
	if base.F64_ne(G, G) != 0 {
		goto ay
	}
	bv = bu
az:
	aA = bv
	goto U
T:
	if az*K+ad <= ae {
		aB = az
		goto s
	}
	j = as
	goto c
aw:
	bu = -2147483648
	goto ax
ay:
	bv = 0
	goto az
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aA
	}
	bw = 2147483647
aB:
	if base.F64_ne(j, j) != 0 {
		goto aC
	}
	bx = bw
aD:
	aC = bx
	goto V
aA:
	bw = -2147483648
	goto aB
aC:
	bx = 0
	goto aD
Y:
	bz = -1
	goto Z
v:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = U
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cw
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d5
	Fn1157(m, b+848, b+528, b+512, b+496)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aa
ab:
	aD = 2147483647
	goto ac
af:
	bE = -1
	goto ag
w:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = V
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cx
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	eb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	Fn1157(m, b+848, b+464, b+448, b+432)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ah
ai:
	aE = 2147483647
	goto aj
ak:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = c + base.I32_trunc_sat_f64_u(e7)
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if dg != 0 {
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	s = dh
aF:
	aH = int32(uint32(l2)>>2) & 1
	if ax != 0 {
		goto aG
	}
	Q = d
m:
	if 1 <= Q {
		goto aH
	}
	al = 0
aI:
	if aw == 0 {
		T = al
		goto y
	}
	if s < 1 {
		T = al
		goto y
	}
	b6 = l + 12
	n = al
	aO = c + 8
	am = 0
aJ:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if R != 0 {
		goto aK
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = c + dC + am*20
	b9 = b7 + 18
	ca = b7
aL:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(b9))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	dF = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dF)
	if cJ == 5 {
		S = n
		goto n
	}
	if aH == 0 {
		goto aM
	}
	dG = *(*int32)(unsafe.Add(a, _consts[34]))
	if R != 0 {
		goto aN
	}
	cb = b6
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if R != 0 {
		goto aP
	}
	cc = 20
aQ:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(c+dH+am*cc+16))))
	if dI&4 == 0 {
		S = n
		goto n
	}
aM:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eI
	dJ = Fn1114(m, b+128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		S = n
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a9 = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a9
	cd = n + 1
	if -1 < n {
		an = n
		goto aR
	}
	if base.F64_gt(a9, float64(0)) != 0 {
		goto aS
	}
	ce = 0
aT:
	an = ce
aR:
	if cd < n {
		goto aU
	}
	cf = cd
aV:
	if 2147483646 < uint32(an) {
		goto z
	}
	if base.F64_ne(a9, base.F64_convert_i32_u(an)) != 0 {
		goto z
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	Fn2609(m, o, an, b+64)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eM
aW:
	S = cf
n:
	cg = am + 1
	if s != cg {
		n = S
		aO = aO + 12
		am = cg
		goto aJ
	}
	T = S
y:
	if l2&2 == 0 {
		E = T
		goto d
	}
	if s < 1 {
		E = T
		goto d
	}
	h = T
	aP = 0
	ch = s
	aQ = c
	aR = c + 18
aX:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ci != 0 {
		goto aY
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ck = aR + cj
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	dM = *(*int32)(unsafe.Add(a, uint32(ck+-14)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dM)
	if cK != 5 {
		D = h
		goto e
	}
	cl = c + cj + aP*20
aZ:
	cm = 16
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cm))))
	if cn&cm != 0 {
		D = h
		goto e
	}
	if aH == 0 {
		goto a0
	}
	if cn&4 == 0 {
		D = h
		goto e
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	ba = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ba
	co = h + 1
	if -1 < h {
		ao = h
		goto a1
	}
	if base.F64_gt(ba, float64(0)) != 0 {
		goto a2
	}
	cp = 0
a3:
	ao = cp
a1:
	if co < h {
		goto a4
	}
	cq = co
a5:
	if 2147483646 < uint32(ao) {
		goto A
	}
	if base.F64_ne(ba, base.F64_convert_i32_u(ao)) != 0 {
		goto A
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn2609(m, o, ao, b)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eW
a6:
	D = cq
e:
	cr = ch + -1
	if cr != 0 {
		h = D
		aP = aP + 1
		ch = cr
		aQ = aQ + 12
		aR = aR + 20
		goto aX
	}
	E = D
	goto d
k:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	goto l
am:
	if t&4398046511104 != 0 {
		bI = b + 688
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
aE:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	s = di
	goto aF
aG:
	if d != 0 {
		goto a7
	}
	w = float64(0)
a8:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bP = base.I32_trunc_sat_f64_s(w)
a9:
	if 1 <= s {
		goto ba
	}
	Q = d
	goto m
a7:
	bK = -1
	aI = d + bK
	a5 = base.F64_convert_i32_s(aI)
	if bK < aI {
		A = aI
		goto bb
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto bc
	}
	bL = 0
bd:
	A = bL
bb:
	if 2147483646 < uint32(A) {
		goto C
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(A)) != 0 {
		goto C
	}
	aJ = c + e
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dj) <= uint32(A) {
		goto be
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(A) < uint32(dk) {
		goto bf
	}
be:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cB
f:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ej
bg:
	en = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eo
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	w = e8
	goto a8
bc:
	bL = -1
	goto bd
C:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a5
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	ek = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	em = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	Fn1152(m, b+848, b+336, b+320)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto bg
bf:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dl+A<<3)))
	if u == 0 {
		cC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		bM = b + 688
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
B:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bh
	}
	bN = 2147483647
bi:
	if base.F64_ne(w, w) != 0 {
		goto bj
	}
	bO = bN
bk:
	bP = bO
	goto a9
bh:
	bN = -2147483648
	goto bi
bj:
	bO = 0
	goto bk
ba:
	bQ = l + 12
	aK = c + 8
	H = float64(1)
	ah = 0
	g = d
	B = bP
bl:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if N != 0 {
		goto bm
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = c + dn + ah*20
	bT = bR + 18
	bU = bR
bn:
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(bT))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cE
	dq = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dq)
	if cE == 5 {
		I = H
		q = g
		P = B
		goto g
	}
	if aH == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, _consts[34]))
	if N != 0 {
		goto bp
	}
	bV = bQ
bq:
	ds = *(*int32)(unsafe.Add(a, uint32(bV)))
	if N != 0 {
		goto br
	}
	bW = 20
bs:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+ds+ah*bW+16))))
	if dt&4 == 0 {
		I = H
		q = g
		P = B
		goto g
	}
bo:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	O = Fn1114(m, b+304)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if O == -1 {
		I = H
		q = g
		P = B
		goto g
	}
	if base.B2i32(f == 36)&base.B2i32(O < d) != 0 {
		I = H
		q = g
		P = B
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a6 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a6
	bX = g + 1
	if -1 < g {
		ai = g
		goto bt
	}
	if base.F64_gt(a6, float64(0)) != 0 {
		goto bu
	}
	bY = 0
bv:
	ai = bY
bt:
	if bX < g {
		goto bw
	}
	bZ = bX
bx:
	if O < B {
		goto by
	}
	cN = H
bz:
	a7 = base.F64_convert_i32_s(O)
	if 2147483646 < uint32(ai) {
		goto D
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ai)) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a7
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	er = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	Fn2609(m, e, ai, b+240)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a7
bA:
	I = cN
	q = bZ
	P = O
g:
	b0 = ah + 1
	if s != b0 {
		aK = aK + 12
		H = I
		ah = b0
		g = q
		B = P
		goto bl
	}
	if base.F64_ne(I, float64(0)) != 0 {
		Q = q
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c+e)+4))
	Fn912(m, c+dw, q, 8, 3)
	a = m.M
	Q = q
	goto m
bm:
	do = *(*int32)(unsafe.Add(a, _consts[34]))
	dp = *(*int32)(unsafe.Add(a, uint32(c+do+N*24)+8))
	bS = aK + dp
	bT = bS + 9
	bU = bS
	goto bn
bp:
	bV = c + dr + N*24 + 8
	goto bq
br:
	bW = 12
	goto bs
bu:
	bY = -1
	goto bv
bw:
	bZ = 2147483647
	goto bx
by:
	cN = float64(0)
	goto bz
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a7
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cF
	es = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	ew = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	Fn1157(m, b+848, b+288, b+272, b+256)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto bA
aH:
	aL = c + e
	b1 = 0
	C = b1
	aM = c
	aj = b1
bB:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a8 = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a8
	dx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dx) <= uint32(aj) {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(dy) <= uint32(aj) {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aM+dz)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn1439(m, b+800, b+224, b+208)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if -1 < C {
		ak = C
		goto bD
	}
	if base.F64_gt(a8, float64(0)) != 0 {
		goto bE
	}
	b3 = 0
bF:
	ak = b3
bD:
	b4 = C + 1
	if 2147483646 < uint32(ak) {
		goto E
	}
	if base.F64_ne(a8, base.F64_convert_i32_u(ak)) != 0 {
		goto E
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eA
	Fn2609(m, base.I32_trunc_sat_f64_u(e9), ak, b+144)
	a = m.M
bG:
	if b4 < C {
		goto bH
	}
	aN = b4
bI:
	b5 = aj + 1
	if Q != b5 {
		C = aN
		aM = aM + 8
		aj = b5
		goto bB
	}
	al = aN
	goto aI
o:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	goto p
bC:
	if v&4398046511104 != 0 {
		b2 = b + 688
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
bE:
	b3 = -1
	goto bF
E:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eG
	Fn1157(m, b+688, b+192, b+176, b+160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bG
bH:
	aN = 2147483647
	goto bI
aK:
	dD = *(*int32)(unsafe.Add(a, _consts[34]))
	dE = *(*int32)(unsafe.Add(a, uint32(c+dD+R*24)+8))
	b8 = aO + dE
	b9 = b8 + 9
	ca = b8
	goto aL
aN:
	cb = c + dG + R*24 + 8
	goto aO
aP:
	cc = 12
	goto aQ
aS:
	ce = -1
	goto aT
aU:
	cf = 2147483647
	goto aV
z:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eS
	Fn1157(m, b+848, b+112, b+96, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aW
aY:
	dN = *(*int32)(unsafe.Add(a, _consts[34]))
	dO = *(*int32)(unsafe.Add(a, uint32(c+dN+ci*24)+8))
	aS = aQ + dO
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aS+17))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cL
	dP = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dP)
	if cL != 5 {
		D = h
		goto e
	}
	cl = aS
	goto aZ
a2:
	cp = -1
	goto a3
a4:
	cq = 2147483647
	goto a5
A:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
	Fn1157(m, b+848, b+48, b+32, b+16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto a6
an:
	F = E
	goto ao
ap:
	ct = aU
	goto aq
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f int32
	var g, h, c, d, i, j, k int64
	var l float64
	e = m.G0
	b = e - 80
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn1165(m, b+64, b+32)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(l, float64(0)) != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
b:
	m.G0 = b + 80
	return
a:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_s(l2)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1152(m, l0, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto b
	}
	return
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ab, az, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aA, ce int64
	var cf, aB, ac, aC, cg, ch, ci, cj, ck, cl, aD, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, aE, aF, cv, cw, cx, cy, cz, cA, cB, aG, aH, ad int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aI, cP, cQ int64
	var aJ, cR, cS, cT, cU, cV, cW, ae, aK, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, aL, aM, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, aN, dn, do, aO, dp, aP, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, aQ, w, dA, dB, dC, aR, x, dD, dE, dF, aS int64
	var aT, dG, dH, dI, dJ, dK, dL, aU, y, dM, dN, dO, aV, z, dP, dQ int64
	var dR, aW, aX int64
	var dS, b, af, aY, dT, dU, dV, aZ, dW, dX, dY, dZ, d0, ag, d1, a0 int32
	var d2, a1, a2, ah, A, d3, d4, d5, d6, B, d7, a3, C, a4, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, a5, a6, ai, D, eh, ei, ej, ek, e int32
	var el, a7, E, a8, a9, em, en, h, F, aj, G, ba, eo, H, I, bb int32
	var bc, r, ak, bd, be, al, bf, bg, bh, f, bi, ep, eq, J, am, er int32
	var bj, es, et, eu, ev, bk, K, ew, s, bl, bm, bn, ex, bo, ey, ez int32
	var bp, bq, eA, eB, br, bs, eC, bt, eD, eE, eF, eG, bu, L, eH, t int32
	var bv, bw, bx, eI, by, eJ, eK, bz, bA, eL, eM, bB, bC, eN, eO, bD int32
	var bE, N, eP, O, eQ, bF, an, u, ao, eR, eS int32
	var bG, eT, eU, eV, ap, bH, aq, bI, ar, bJ, v, bK, bL, eW, P, as float64
	var bM, bN, at, bO, au, av, Q, eX, R, l, d, eY, S, aw, bP, i float64
	var eZ, e0, bQ, T, n, e1, e2, U, bR, bS, V, e3, j, e4, e5, e6 float64
	var o, ax, bT, bU, W, bV, bW, p, g, bX, X, q, e7, e8, Y, bY float64
	var bZ, Z, e9, k, fa, b0, fb, b1, ay, fc, aa, b2 float64
	c = 0
	dS = m.G0
	b = dS - 1168
	m.G0 = b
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
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = base.I32_wrap_i64(ab)
	if af&-129 == 67 {
		goto f
	}
	if af < 6 {
		goto f
	}
	az = ab & 4294967295
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = base.I32_trunc_sat_f64_u(bG)
	if base.B2i32(az == 7)&base.B2i32(aY == 0) != 0 {
		goto f
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3&4294967167 != 67 {
		goto G
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b5
H:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	Fn1568(m, b+1072, b+880)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if dV != 6 {
		goto b
	}
	if af != 9 {
		goto b
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(eT) != 57656 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bG
	if az != 9 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	Fn1538(m, b+1152, b+864)
	a = m.M
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aZ = base.I32_trunc_sat_f64_u(eU)
	if aZ == 0 {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW+aZ))))
	if dX != 0 {
		goto b
	}
I:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aA
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	aB = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	Fn1195(m, b+1136, b+848, b+832)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if dZ != 6 {
		goto b
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(eV) != 62872 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = d0 + aY
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if d1&32 != 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aC = ac & 4294967295
	if aC != 0 {
		goto J
	}
	a0 = base.I32_trunc_sat_f64_u(ap)
	if a0 != 0 {
		goto K
	}
	v = float64(4.294967295e+09)
g:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[5]))))
	ah = a1 * 12
	A = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	if uint32(d3) <= uint32(A) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[6]))) = A + a2
	d4 = *(*int32)(unsafe.Add(a, _consts[8]))
	d5 = 72
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(A)>>4)))) = uint8(d5)
	B = A
M:
	d7 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	C = a3 + B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	a4 = B + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(B)
	if base.F64_ne(v, float64(0)) != 0 {
		goto N
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
n:
	m.G0 = b + 1168
	return
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	goto n
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aj = base.I32_trunc_sat_f64_u(eX)
	G = F + aj
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba != -1 {
		f = ba
		goto o
	}
	R = float64(0)
	eo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(F+(eo-H)+-4)))
	if I < 0 {
		d = R
		goto d
	}
	if 83 <= h {
		goto O
	}
	r = 1
i:
	ak = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ak {
		goto P
	}
	if I < H {
		d = R
		goto d
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(r)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	al = base.I32_trunc_sat_f64_s(l)
Q:
	if al < 0 {
		d = R
		goto d
	}
	bf = al
R:
	d = base.F64_convert_i32_u(bf)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto q
	}
	f = base.I32_trunc_sat_f64_s(d)
o:
	if f == 0 {
		goto S
	}
	bi = 0
	if bi < f {
		goto T
	}
	ao = bi
	aa = base.F64_convert_i32_s(f)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	b2 = base.F64_convert_i32_s(ao)
	if h != 195 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aa
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aU
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	Fn1593(m, b+1104, b+176, b+160, b+144)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
s:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn2617(m, b+1152, e, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
t:
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if 9218868437227405312 <= base.I64_reinterpret_f64(bN)&9223372036854775807 {
		goto V
	}
	at = base.F64_trunc(bN)
	bO = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), bO)), at)
	if base.F64_lt(au, float64(0)) != 0 {
		goto W
	}
	av = au
X:
	if base.F64_ne(av, float64(0)) != 0 {
		Q = av
		goto h
	}
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
u:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c0
	Fn1020(m, b+1152, b+624)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto t
f:
	Fn2532(m, 42, 37352)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	Fn1013(m, b+1152, b+896)
	a = m.M
	dT = m.ExcPending
	if dT == 0 {
		goto H
	}
a:
	return
b:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aE
	aF = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aE
	Fn1195(m, b+1040, b+816, b+800)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if cx&4294967167 != 67 {
		goto Y
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cz
Z:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aG
	Fn1124(m, b+1152, b+768, 117)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	if 1 < uint64(ad+-1) {
		goto aa
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto j
	}
v:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cM
	Fn1124(m, b+1152, b+720, 121)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(eW, float64(0)) != 0 {
		goto ab
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
ac:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	Fn1053(m, b+992, b+672, b+656, b+640)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[5]))))
	ai = a5 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	if uint32(eh) <= uint32(D) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = D + a6
	ei = *(*int32)(unsafe.Add(a, _consts[8]))
	ej = 72
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(D)>>4)))) = uint8(ej)
	e = D
ae:
	el = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	E = a7 + e
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	a8 = e + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, a7+a8, int32(0), int32(32))
	P = base.F64_convert_i32_u(e)
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = ae & 4294967295
	if aK != 0 {
		goto af
	}
	bM = float64(4.294967295e+09)
	a9 = base.I32_trunc_sat_f64_u(as)
	if a9 == 0 {
		Q = bM
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = as
	if a9 == 0 {
		Q = bM
		goto h
	}
	goto u
w:
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I64_reinterpret_f64(bH)&9223372036854775807 <= 9218868437227405311 {
		goto ag
	}
	v = float64(0)
	goto g
x:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn1020(m, b+1152, b+64)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto w
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ap
	if aC != 1 {
		goto x
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ch
	goto w
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ap
	if a0 != 0 {
		goto x
	}
	v = float64(4.294967295e+09)
	goto g
ag:
	aq = base.F64_trunc(bH)
	bI = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), bI)), aq)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto ah
	}
	bJ = ar
ai:
	v = bJ
	goto g
ah:
	bJ = base.F64_add(ar, bI)
	goto ai
L:
	d6 = Fn2534(m, a2, 72)
	a = m.M
	B = d6
	goto M
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = v
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aD
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = co
	Fn1062(m, b+1152, b+48, b+32, b+16, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d8
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	goto n
Y:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cB
	Fn1013(m, b+1152, b+784)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto Z
j:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	Fn1124(m, b+1152, b+736, 118)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cI
	goto v
aa:
	if ad == 0 {
		goto j
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	ed = Fn2518(m, b+752)
	a = m.M
	if ed != 0 {
		goto v
	}
	goto j
ab:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cQ
	aJ = 4678036047605530624
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	Fn1198(m, b+1040, b+704, b+688)
	a = m.M
	goto ac
ad:
	ek = Fn2534(m, a6, 72)
	a = m.M
	e = ek
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = as
	if aK != 1 {
		goto u
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	goto t
W:
	av = base.F64_add(au, bO)
	goto X
O:
	if !(85 <= uint32(h)) {
		r = 2
		goto i
	}
	if !(87 <= uint32(h)) {
		r = 4
		goto i
	}
	if h == 90 {
		goto aj
	}
	bb = 8
ak:
	if h == 89 {
		goto al
	}
	bc = bb
am:
	r = bc
	goto i
aj:
	bb = 4
	goto ak
al:
	bc = 2
	goto am
p:
	if base.F64_lt(l, float64(0)) != 0 {
		goto an
	}
	bd = 2147483647
ao:
	if base.F64_ne(l, l) != 0 {
		goto ap
	}
	be = bd
aq:
	al = be
	goto Q
P:
	if ak*r+H <= I {
		bf = ak
		goto R
	}
	d = R
	goto d
an:
	bd = -2147483648
	goto ao
ap:
	be = 0
	goto aq
q:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ar
	}
	bg = 2147483647
as:
	if base.F64_ne(d, d) != 0 {
		goto at
	}
	bh = bg
au:
	f = bh
	goto o
ar:
	bg = -2147483648
	goto as
at:
	bh = 0
	goto au
T:
	S = base.F64_convert_i32_u(f)
	J = 0
av:
	aw = base.F64_convert_i32_s(J)
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	am = J
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	i = base.F64_convert_i32_s(am)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	er = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if er != 9 {
		goto y
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bj = F + base.I32_trunc_sat_f64_u(eZ)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+20)))
	if es != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = am
ax:
	db = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = de
	Fn1567(m, b+976, b+560, b+544)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if ev != 7 {
		goto z
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(e0) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bP, float64(0)) != 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bQ = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bQ
	j = bQ
az:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	u = base.I32_trunc_sat_f64_s(j)
k:
	if u < f {
		am = u
		goto aw
	}
	ao = J
	aa = S
	goto r
S:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn1567(m, b+912, b+112, b+96)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eq != 7 {
		goto aA
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(eY) == 0 {
		goto aB
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aB:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	Fn2617(m, b+1152, e, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
y:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aL
	aM = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aM
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = da
	Fn1157(m, b+1136, b+608, b+592, b+576)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto ax
z:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if eC != 9 {
		goto B
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bt = F + base.I32_trunc_sat_f64_u(e4)
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+20)))
	if eD != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	eE = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(eE)
aC:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dp
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aP
	if base.I32_wrap_i64(aP) != 1 {
		goto aD
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	o = e5
aE:
	ax = float64(0)
	if base.F64_gt(o, ax)|base.F64_lt(o, ax) != 1 {
		p = ax
		goto e
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		W = o
		goto aF
	}
	bT = float64(0)
	bU = base.F64_trunc(o)
	if base.F64_eq(bU, bT) != 0 {
		p = bT
		goto e
	}
	W = bU
aF:
	bV = float64(0)
	if base.F64_le(W, bV) != 0 {
		p = bV
		goto e
	}
	bW = float64(9.007199254740991e+15)
	if base.F64_gt(W, bW) != 0 {
		p = bW
		goto e
	}
	p = W
e:
	if base.F64_gt(p, S) != 0 {
		goto aG
	}
	g = p
aH:
	if base.F64_ne(g, aw) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bP, float64(0)) != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bX = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bX
	k = bX
aK:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto C
	}
	u = base.I32_trunc_sat_f64_s(k)
	goto k
ay:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	bk = b + 1136
	K = b + 272
	ew = m.G0
	s = ew - 16
	m.G0 = s
	T = *(*float64)(unsafe.Add(a, uint32(b+256)))
	n = base.F64_add(T, float64(1))
	e1 = *(*float64)(unsafe.Add(a, uint32(b+240)))
	if base.F64_eq(e1, float64(0)) != 0 {
		V = n
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = *(*float64)(unsafe.Add(a, uint32(K)))
	bm = base.I32_trunc_sat_f64_u(e2)
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm)))
	if bn != -1 {
		bo = bn
		goto aL
	}
	dl = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dm
	ex = Fn1098(m, s)
	a = m.M
	bo = ex
aL:
	if base.F64_ge(n, base.F64_convert_i32_s(bo)) != 0 {
		V = n
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ey != 67 {
		V = n
		goto l
	}
	U = base.F64_add(base.F64_add(T, T), base.F64_convert_i32_u(bm))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bp = base.I32_trunc_sat_f64_s(U)
aM:
	bq = bl + bp
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+6)))
	if uint32((eA+8192)&65535) < 64512 {
		goto aN
	}
	bR = base.F64_add(T, float64(2))
aO:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+4)))
	if eB&64512 != 55296 {
		goto aP
	}
	bS = bR
aQ:
	V = bS
l:
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bk))) = V
	m.G0 = s + 16
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	j = e3
	goto az
D:
	ez = Fn2521(m, U)
	a = m.M
	bp = ez
	goto aM
aN:
	bR = n
	goto aO
aP:
	bS = n
	goto aQ
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aR
	}
	br = 2147483647
aS:
	if base.F64_ne(j, j) != 0 {
		goto aT
	}
	bs = br
aU:
	u = bs
	goto k
aR:
	br = -2147483648
	goto aS
aT:
	bs = 0
	goto aU
B:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	dn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = do
	aO = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	Fn1152(m, b+1136, b+528, b+512)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aC
aD:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dr
	Fn1020(m, b+1152, b+496)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	o = e6
	goto aE
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if h != 195 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aQ
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	Fn1593(m, b+1104, b+432, b+416, b+400)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
aW:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	Fn2617(m, b+1152, e, b+384)
	a = m.M
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(Q, base.F64_trunc(fa)) != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aG:
	g = S
	goto aH
aJ:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dx
	bu = b + 1136
	L = b + 320
	eH = m.G0
	t = eH - 16
	m.G0 = t
	X = *(*float64)(unsafe.Add(a, uint32(b+304)))
	q = base.F64_add(X, float64(1))
	e7 = *(*float64)(unsafe.Add(a, uint32(b+288)))
	if base.F64_eq(e7, float64(0)) != 0 {
		Z = q
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	e8 = *(*float64)(unsafe.Add(a, uint32(L)))
	bw = base.I32_trunc_sat_f64_u(e8)
	bx = *(*int32)(unsafe.Add(a, uint32(bv+bw)))
	if bx != -1 {
		by = bx
		goto aY
	}
	dy = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dz
	eI = Fn1098(m, t)
	a = m.M
	by = eI
aY:
	if base.F64_ge(q, base.F64_convert_i32_s(by)) != 0 {
		Z = q
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eJ != 67 {
		Z = q
		goto m
	}
	Y = base.F64_add(base.F64_add(X, X), base.F64_convert_i32_u(bw))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bz = base.I32_trunc_sat_f64_s(Y)
aZ:
	bA = bv + bz
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+6)))
	if uint32((eL+8192)&65535) < 64512 {
		goto a0
	}
	bY = base.F64_add(X, float64(2))
a1:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+4)))
	if eM&64512 != 55296 {
		goto a2
	}
	bZ = bY
a3:
	Z = bZ
m:
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bu))) = Z
	m.G0 = t + 16
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	k = e9
	goto aK
E:
	eK = Fn2521(m, Y)
	a = m.M
	bz = eK
	goto aZ
a0:
	bY = q
	goto a1
a2:
	bZ = q
	goto a3
C:
	if base.F64_lt(k, float64(0)) != 0 {
		goto a4
	}
	bB = 2147483647
a5:
	if base.F64_ne(k, k) != 0 {
		goto a6
	}
	bC = bB
a7:
	u = bC
	goto k
a4:
	bB = -2147483648
	goto a5
a6:
	bC = 0
	goto a7
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aR = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aR
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	Fn1142(m, b+1104, b+480, b+464, b+448)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aW
aX:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto F
	}
	N = base.I32_trunc_sat_f64_s(g)
a8:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	Fn1153(m, b+1152, b+368)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	b0 = float64(0)
	fb = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	b1 = base.F64_add(fb, float64(-1))
	if base.F64_lt(b1, b0) != 0 {
		goto a9
	}
	ay = b1
ba:
	if base.F64_ge(ay, float64(1)) == 0 {
		goto bb
	}
	O = 1
bc:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dJ
	Fn1623(m, b+960, b+352, O)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	Fn2617(m, b+1152, e, b+336)
	a = m.M
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(Q, base.F64_trunc(fc)) != 0 {
		goto bd
	}
	bF = O + 1
	if bF < O {
		goto be
	}
	an = bF
bf:
	if base.F64_ge(ay, base.F64_convert_i32_s(an)) != 0 {
		O = an
		goto bc
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = P
	if f <= N {
		ao = N
		aa = S
		goto r
	}
	J = N
	goto av
F:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bg
	}
	bD = 2147483647
bh:
	if base.F64_ne(g, g) != 0 {
		goto bi
	}
	bE = bD
bj:
	N = bE
	goto a8
bg:
	bD = -2147483648
	goto bh
bi:
	bE = 0
	goto bj
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
a9:
	ay = b0
	goto ba
be:
	an = 2147483647
	goto bf
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aa
	aV = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aV
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	Fn1142(m, b+1104, b+224, b+208, b+192)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, X, aL, aM, cU, cV, cW, s, cX, cY, cZ, c0, f, c1, Y, c2 int64
	var aN, Z, c3, c4, c5, c6, c7, c8, c9, da, aO, db, dc, aP, aQ, dd int64
	var de, aR, aS, df, dg, aT, dh, di, aU, aV, dj, dk, dl, aW, dm, dn int64
	var aX, do, dp, aY, dq, dr, aZ, ds, dt, du, dv, dw, aa, a0, dx, dy int64
	var dz, dA, dB, dC, ab, dD, C, dE, dF, dG, dH, a1, dI, dJ, a2, dK int64
	var dL, dM, a3, a4, a5, a6, a7, a8, a9, D, ba, bb, bc, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, ac, bd, be, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3 int64
	var d4, b, d5, bf, d6, bg, ad, bh, n, E, ae, bi, bj, bk, bl, af int32
	var t, bm, ag, bn, bo, bp, bq, F, ah, u, br, bs, bt, ai, aj, bu int32
	var bv, bw, bx, by, ak, bz, G, bA, d7, bB, al, H, d8, bC, am, bD int32
	var bE, v, bF, bG, k, c, I, an, d9, bH, ao, ea, eb, ec, ed, ee int32
	var ef, eg, bI, d, w, ap, aq, o, bJ, bK, bL, bM, J, bN, eh, ei int32
	var bO, bP, x, ar, ej, bQ, ek, bR, as, at, K, bS, bT, bU, L, au int32
	var N, el, bV, y, bW, bX, em, bY, bZ, en, b0, av, eo, ep, b1, aw int32
	var b2, b3, z, b4, eq, er, ax, ay, az, es, b5, et, p, eu, b6, ev int32
	var ew, ex, O, aA, ey, ez, b7, b8, b9, ca, cb, P, eA, aB, aC, eB int32
	var cc, cd, eC, Q, ce, eD, cf, cg, eE, ch, ci, aD, aE, eF, A, cj int32
	var ck, cl, cm, cn, eG, eH, co, cp, eI, cq, cr, cs, eJ, ct, eK, eL int32
	var eM, cu, eN, eO, aF, cv, aG, eP, eQ, eR, eS, B, cw, cx, cy, aH int32
	var R, eT, eU, eV, S, q, cz, cA, cB, cC, cD, eW, cE, eX, aI, cF int32
	var cG, cH, eY, eZ, i, cI, cJ, cK, aJ, T, e0, e1, e2, U, e, e3 int32
	var e4, cL, cM, cN, cO, e5, e6, e7 int32
	var aK, e8, V, e9, fa, cP, cQ, cR, fb, cS, j, l, r, fc, fd, cT float64
	var fe, W, ff, fg, fh, fi, fj, g, fk float64
	h = 0
	d4 = m.G0
	b = d4 - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(X) != 7 {
		V = aK
		s = X
		goto l
	}
	if base.I32_trunc_sat_f64_u(aK) == 0 {
		V = aK
		s = X
		goto l
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	aM = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aL
	Fn1158(m, b+816, b+640, b+624)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+824))
	V = e8
	s = cW
l:
	bf = base.I32_wrap_i64(s)
	if bf != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = V
m:
	f = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c1
	bg = base.I32_wrap_i64(f)
	if bg == 5 {
		k = 0
		goto n
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = base.I32_trunc_sat_f64_u(e9)
	bh = 2147483647
	if uint32(ad) < uint32(bh) {
		goto B
	}
	n = bh
C:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(E+ad)))
	if bg != 67 {
		goto D
	}
	bi = 1
	bj = ae << (uint(bi) % 32)
	if bi <= bj {
		goto E
	}
	v = 374761393
g:
	bF = (int32(uint32(v)>>15) ^ v) * -2048144777
	bG = (int32(uint32(bF)>>13) ^ bF) * -1028477379
	k = int32(uint32(bG)>>16) ^ bG
n:
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Y
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c2
	if Y == 0 {
		goto e
	}
	aN = f & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+784))
	cP = fa
	Z = Y
F:
	I = base.I32_trunc_sat_f64_u(cP)
	if Z != 7 {
		goto G
	}
	if I == 0 {
		goto e
	}
G:
	an = base.I32_wrap_i64(Z)
	switch an + -33 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dk
	Fn1160(m, b+832, b+416)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bI = base.I32_trunc_sat_f64_u(cS)
	if bI == 0 {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = c + bI
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if w != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = ap * 20
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = aq + o
	if aN != 5 {
		goto L
	}
	if aq < 1 {
		goto b
	}
	bK = base.I32_trunc_sat_f64_u(j)
	bL = 2147483647
	if uint32(bK) < uint32(bL) {
		goto M
	}
	bM = bL
N:
	J = o
O:
	bN = c + J
	eh = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if eh != bM {
		goto P
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bN+18))))
	if ei&255 == 5 {
		p = J
		goto d
	}
P:
	bO = J + 20
	if bO < bJ {
		J = bO
		goto O
	}
b:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a0
	ct = base.I32_wrap_i64(aa)
	if ct == 7 {
		goto o
	}
	if ct != 33 {
		goto Q
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dy
	Fn1162(m, b+816, b+256)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	fc = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cT = fc
	ab = dz
R:
	if base.I32_wrap_i64(ab) != 0 {
		W = cT
		C = ab
		goto S
	}
T:
	Fn1443(m, b+832, an)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	fe = *(*float64)(unsafe.Add(a, uint32(b)+832))
	W = fe
	C = dD
S:
	if base.I32_trunc_sat_f64_u(W) == I {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = C
	if C != 0 {
		cP = W
		Z = C
		goto F
	}
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aF&-129 == 67 {
		goto p
	}
	if aF < 6 {
		goto p
	}
	ff = *(*float64)(unsafe.Add(a, uint32(l4)))
	cv = 0
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ff) == cv) == cv {
		goto U
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 848
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = V
	if bf&-129 == 67 {
		cX = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = cX
		cY = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = cY
		goto m
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c0
	Fn1013(m, b+816, b+608)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto m
B:
	n = ad
	goto C
D:
	ak = n + ae
	if ae < 4 {
		al = 374761393
		H = n
		goto V
	}
	bz = 374761393
	G = n
W:
	bA = G + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	bB = base.I32_rotl(d7*-1028477379+bz, int32(17)) * 668265263
	if G+8 <= ak {
		bz = bB
		G = bA
		goto W
	}
	al = bB
	H = bA
V:
	if ak == H {
		am = al
		goto X
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	bC = -1
	am = base.I32_rotl(d8&int32(int64(bC<<(uint((ak-H)<<3)%32))^int64(bC))*-1028477379+al, int32(17)) * 668265263
X:
	bD = (int32(uint32(am)>>15) ^ am) * -2048144777
	bE = (int32(uint32(bD)>>13) ^ bD) * -1028477379
	k = int32(uint32(bE)>>16) ^ bE
	goto n
E:
	bk = bj + n
	bl = 0
	af = bl
	t = n + 2
	bm = bl
	ag = 374761393
Y:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(E+t+2))))
	bo = int32(int64(bn&255<<(uint(af)%32)) | int64(bm))
	bp = af + 8
	if bp != 32 {
		F = bp
		ah = bo
		u = ag
		goto Z
	}
	bq = 0
	F = bq
	ah = bq
	u = base.I32_rotl(bo*-1028477379+ag, int32(17)) * 668265263
Z:
	br = int32(uint32(bn) >> 8)
	if br == 0 {
		ai = F
		aj = ah
		goto aa
	}
	bs = int32(int64(br<<(uint(F)%32)) | int64(ah))
	bt = F + 8
	if bt == 32 {
		goto ab
	}
	ai = bt
	aj = bs
aa:
	if bk <= t {
		goto ac
	}
	bw = ai
	bx = aj
	by = u
ad:
	af = bw
	t = t + 2
	bm = bx
	ag = by
	goto Y
ac:
	if ai == 0 {
		v = u
		goto g
	}
	v = base.I32_rotl(aj*-1028477379+u, int32(17)) * 668265263
	goto g
ab:
	bu = base.I32_rotl(bs*-1028477379+u, int32(17)) * 668265263
	bv = 0
	if t < bk {
		bw = bv
		bx = bv
		by = bu
		goto ad
	}
	v = bu
	goto g
h:
	Fn2532(m, 42, 37512)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c+I)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dc
	ao = Fn1114(m, b+592)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if ao == -1 {
		goto ae
	}
	if bH <= ao {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(I)
	cR = base.F64_convert_i32_s(ao)
	if an != 195 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cR
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	dd = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	de = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = de
	Fn1117(m, b+720, b+544, b+528)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
i:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ef != 0 {
		goto ag
	}
	fb = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(fb) == 0 {
		goto J
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
H:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = da
	Fn1163(m, l0, b+480, b+464, b+448, b+432)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto c
f:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	goto i
ae:
	if base.I32_wrap_i64(aO) != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cQ
	ed = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))))
	if ed != 6 {
		goto f
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	dh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
	aU = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	ee = Fn2625(m, b+512, b+496)
	a = m.M
	if ee == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(bH)
	goto i
af:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cR
	aR = 67
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aS
	df = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	dg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dg
	Fn1117(m, b+720, b+576, b+560)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cS
	ck = cj & 65535
	if ck != 0 {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = A * 20
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c+cl+cm+16))))
	if cn&1 == 0 {
		cp = cn
		goto r
	}
	cq = cm + 8
	cr = cl
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(c+cq+cr)+4))
	if cs != 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
j:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	A = aE + -1
	cj = eF
	goto q
s:
	if aD == 0 {
		goto b
	}
	aE = aD
	goto j
t:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ak
	}
	ch = 2147483647
al:
	if base.F64_ne(r, r) != 0 {
		goto am
	}
	ci = ch
an:
	aD = ci
	goto s
K:
	if aN != 5 {
		goto ao
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if b6 == 0 {
		goto b
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[34]))
	ex = *(*int32)(unsafe.Add(a, uint32(c+ew+w*24)+8))
	O = c + 17 + ex
	aA = ev
ap:
	ey = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if ey != base.I32_trunc_sat_f64_u(j) {
		goto aq
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ez&255 == 5 {
		A = aA
		cj = w
		goto q
	}
aq:
	b7 = aA + 1
	if b6 != b7 {
		O = O + 12
		aA = b7
		goto ap
	}
	goto b
d:
	if p == 0 {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-eu), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aD = base.I32_trunc_sat_f64_s(r)
	goto s
L:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bP&8 != 0 {
		goto ar
	}
	if aq < 1 {
		goto b
	}
	x = o
as:
	ar = c + x
	ej = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ej != k {
		goto at
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if bQ == base.I32_trunc_sat_f64_u(j) {
		p = x
		goto d
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ar+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(bQ)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	dm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	ek = Fn2625(m, b+336, b+320)
	a = m.M
	if ek != 0 {
		p = x
		goto d
	}
at:
	bR = x + 20
	if bR < bJ {
		x = bR
		goto as
	}
	goto b
M:
	bM = bK
	goto N
ar:
	if bP&32 == 0 {
		goto au
	}
	as = c + o
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+19)))
	K = at & 31
	bS = int32(1) << (uint(at) % 32)
	if bS < 16 {
		L = 0
		goto u
	}
	if 15 < uint32(K) {
		goto av
	}
	l = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aw:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto v
	}
	L = base.I32_trunc_sat_f64_s(l)
u:
	au = int32(int64(as) + int64(int32(20)<<(uint(at)%32)))
	if L == 0 {
		goto ax
	}
	base.MemoryFill(m, au, int32(0), L)
ax:
	if ap < 1 {
		goto ay
	}
	N = 0
az:
	el = *(*int32)(unsafe.Add(a, uint32(as+N*20)))
	bV = el
aA:
	y = bV & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bS < 32769 {
		goto aB
	}
	bW = 2
	bX = au + int32(uint32(y)>>(uint(bW)%32))*20 + y<<(uint(bW)%32)&12
	em = *(*int32)(unsafe.Add(a, uint32(bX)))
	if em != 0 {
		goto w
	}
	bY = N + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	av = bY
aC:
	if av != ap {
		N = av
		goto az
	}
ay:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ep = eo & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ep)
au:
	b1 = c + o
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+19)))
	b2 = int32(int64(b1) + int64(int32(20)<<(uint(aw)%32)))
	b3 = k
aD:
	z = b3 & int32(int64(int32(2)<<(uint(aw)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aw)%32) < 32769 {
		goto aE
	}
	b4 = 2
	eq = *(*int32)(unsafe.Add(a, uint32(b2+int32(uint32(z)>>(uint(b4)%32))*20+z<<(uint(b4)%32)&12)))
	ax = eq
aF:
	if ax == 0 {
		goto b
	}
	ay = o + -20 + ax*20
	az = c + ay
	es = *(*int32)(unsafe.Add(a, uint32(az)))
	if es != k {
		goto aG
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if b5 == base.I32_trunc_sat_f64_u(j) {
		p = ay
		goto d
	}
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(az)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aX
	do = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	et = Fn2625(m, b+368, b+352)
	a = m.M
	if et != 0 {
		p = ay
		goto d
	}
aG:
	b3 = z + 1
	goto aD
v:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aH
	}
	bT = 2147483647
aI:
	if base.F64_ne(l, l) != 0 {
		goto aJ
	}
	bU = bT
aK:
	L = bU
	goto u
av:
	l = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aw
aH:
	bT = -2147483648
	goto aI
aJ:
	bU = 0
	goto aK
aL:
	b0 = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(b0)
	av = b0
	goto aC
w:
	bV = y + 1
	goto aA
aB:
	bZ = au + y>>3*20 + y<<1&14
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if en == 0 {
		goto aL
	}
	goto w
aE:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b2+z>>3*20+z<<1&14))))
	ax = er
	goto aF
ao:
	if w == 1 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[34]))
	b9 = w * 24
	ca = b8 + b9
	cb = c + ca
	P = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+6)))
	if 11 < uint32(P) {
		goto aM
	}
	if P == 0 {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aB = c + eA + 8
	aC = 0
aN:
	eB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eB == k {
		goto aO
	}
	cc = aC + 1
	if P != cc {
		aB = aB + 12
		aC = cc
		goto aN
	}
	goto b
x:
	eD = *(*int32)(unsafe.Add(a, uint32(c+ce+b9)+8))
	cf = c + eD + Q*12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg == base.I32_trunc_sat_f64_u(j) {
		aE = Q
		goto j
	}
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(cf+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(cg)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	dq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dr
	eE = Fn2625(m, b+400, b+384)
	a = m.M
	if eE == 0 {
		goto b
	}
	aE = Q
	goto j
aO:
	Q = aC + 1
	ce = b8
	goto x
aM:
	cd = Fn1616(m, ca, P, k)
	a = m.M
	if cd == 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, _consts[34]))
	Q = cd
	ce = eC
	goto x
ak:
	ch = -2147483648
	goto al
am:
	ci = 0
	goto an
aP:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cq = A<<3 + A&-8 + 8
	cr = eI
	goto ai
r:
	if cp&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ah:
	eG = *(*int32)(unsafe.Add(a, _consts[34]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+eG+ck*24)+8))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c+eH+A*12+16))))
	if co&1 != 0 {
		goto aP
	}
	cp = co
	goto r
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(cs)
	aZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	ds = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dw
	Fn1713(m, b+832, b+304, b+288, b+272)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
o:
	fd = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cu = c + base.I32_trunc_sat_f64_u(fd)
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(cu)+5)))
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	cT = base.F64_convert_i32_s(eN)
	ab = dC
	goto R
Q:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dB
	Fn1160(m, b+832, b+240)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if eM != 7 {
		goto T
	}
	goto o
U:
	aG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aG&-129 == 67 {
		goto h
	}
	if aG < 6 {
		goto h
	}
	fg = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fg) == 0) != 0 {
		goto h
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dH
	Fn1172(m, b+752, b+224, b+208)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if eQ != 0 {
		goto aQ
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(fh) == 0 {
		goto aR
	}
aQ:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	dI = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dJ
	a2 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	Fn1170(m, b+768, b+192, b+176, 1217607948)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if eS != 2 {
		goto aS
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(fi) == 1 {
		goto aT
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aR:
	fk = *(*float64)(unsafe.Add(a, uint32(l3)))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = 7
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[5]))))
	aJ = cJ * 12
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	if uint32(e0) <= uint32(T) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6]))) = T + cK
	e1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(T)>>4)))) = uint8(cI)
	U = T
aV:
	e = i + U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dV)
	e3 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(e3)
	e4 = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(e4)
	cL = U + 16
	cM = 2147483647
	if uint32(cL) < uint32(cM) {
		goto aW
	}
	cN = cM
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cN
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fk
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(U)
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	if cO != 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68]))) = 4
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))) = 4506210967486468
	bd = 4697256953968066560
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bd
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	dW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dX
	Fn1487(m, b+832, b+64, 1049064, b+48)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
aZ:
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	Fn1270(m, l0, b+32, b+16, b)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto c
aT:
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	fj = *(*float64)(unsafe.Add(a, uint32(l3)))
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cx = 7
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[5]))))
	aH = cw * 12
	R = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	eT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	if uint32(eT) <= uint32(R) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6]))) = R + cy
	eU = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(R)>>4)))) = uint8(cx)
	S = R
a1:
	q = B + S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 281474976841729
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(dM)
	cz = S + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto a2
	}
	cB = cA
a3:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cB
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(S)
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	if cC != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71]))) = 2
	*(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))) = 4506073528532992
	a3 = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	cD = b + 160
	g = *(*float64)(unsafe.Add(a, uint32(cD)))
	a5 = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto k
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto a5
	}
	a7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a7) {
		goto a6
	}
	a8 = a7
a7:
	D = a8
y:
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[72]))) = 1
	if D == 0 {
		goto a8
	}
	ba = D
a9:
	*(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[73]))) = ba
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))) = 1
	bb = 4697256816529113088
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bb
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	dN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn1487(m, b+832, b+144, 1048992, b+128)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
ba:
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	Fn1270(m, l0, b+112, b+96, b+80)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto c
a0:
	eV = Fn2534(m, cy, cx)
	a = m.M
	S = eV
	goto a1
a2:
	cB = cz
	goto a3
a4:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(cC)
	goto ba
k:
	D = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto y
a5:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
bb:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
bc:
	D = base.I64_extend_i32_u(cG) | -2212217395085312
	goto y
a6:
	a8 = 9221120237041090560
	goto a7
z:
	eW = 0
	cE = Fn2512(m, eW, 4)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = cE + eX
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(g, float64(0))
	if uint64(a9) < 4294967296 {
		goto bd
	}
	cF = 2
be:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cF
	cG = cE
	goto bc
bd:
	cF = 1
	goto be
a8:
	ba = -2243003720663040
	goto a9
aU:
	e2 = Fn2534(m, cK, cI)
	a = m.M
	U = e2
	goto aV
aW:
	cN = cL
	goto aX
aY:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(cO)
	goto aZ
}
