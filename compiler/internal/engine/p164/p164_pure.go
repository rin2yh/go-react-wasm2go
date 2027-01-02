package p164

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p163"
	"unsafe"
)

func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, bs, Y, d, q, Z, x, bt, bu, bv, bw, bx, by int32
	var y, bz, aa, bA, bB, bC, bD, bE, bF, ab, ac, ad, E, F, bG, G int32
	var z, ae, H, af, A, r, I, bH, bI, bJ, ag, ah, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, ai, g, bX, bY, bZ, aj, b0 int32
	var b1, b2, b3, b4, ak, f, J, b5, b6, b7, al, K, am, L, an, e int32
	var ao, b8, b9, ap, ca, cb, N, cc, cd, ce, aq, cf, s, cg, ch, ci int32
	var cj, ck, cl, cm, ar, h, cn, co, cp, as, cq, cr, cs, ct, cu, cv int32
	var c, t, cw, cx, cy, at, o, au, cz, cA, cB, cC, i, av, aw, cD int64
	var cE, cF, cG, cH, cI, ax, cJ, cK, cL, cM, ay, cN, cO, az, cP, cQ int64
	var aA, aB, aC, aD, cR, cS, cT, cU, cV, cW, aE, aF, aG, aH, cX, cY int64
	var cZ, c0, c1, c2, aI, aJ, c3, c4, c5, c6, O, c7, c8, c9, da, db int64
	var aK, j, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, aL, aM, ds, aN, dt, du, dv, dw, dx, B, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, aO, C, dI, dJ, dK, aP, aQ, dL, dM, dN int64
	var dO, k, dP, P, aR, dQ, dR, Q, dS, dT, dU, dV, l, aS, aT, dW int64
	var dX, dY, R, aU, dZ, d0, d1, aV, d2, d3, aW, aX, aY, aZ, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, a0, a1, a2, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, a3, a4, el, em, en, eo, ep, eq, er, es, a5, et, eu, ev int64
	var ew, ex, a6, n, ey, S, a7, ez, eA, T, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, D, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var u, a8, e4, p, e5, a9, ba, e6, bb, bc, U, bd, e7, v, V, be float64
	var bf, e8, e9, fa, bg, fb, W, fc, bh, bi, fd, bj, fe, bk, bl, ff float64
	var bm, bn, fg, w, fh, bo, fi, X, fj float64
	_, _ = bv, bC
	bp = m.G0
	b = bp - 3584
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1520)) < 131073 {
		goto v
	}
	Fn8678(m, b+1520)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
v:
	c = 0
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
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = u
	if 1 < uint64(t+-1) {
		goto K
	}
	a8 = float64(0)
	if base.F64_gt(u, a8)|base.F64_lt(u, a8) != 1 {
		goto h
	}
	p = u
	o = t
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = o
	Y = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	au = o & 4294967295
	if au != 7 {
		y = Y
		goto i
	}
	q = base.I32_trunc_sat_f64_u(p)
	Z = d + q
	x = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+6)))
	if x == 0 {
		y = q
		goto i
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cA
	bt = Fn9094(m, b+1120)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		y = q
		goto i
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bw+bx+x*24)+22)))
	if by == 0 {
		goto L
	}
	y = q
i:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	Fn8826(m, b+1488, b+1104)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aa = base.I32_trunc_sat_f64_u(e5)
	bA = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	ab = Y
	ac = y
	ad = aa
	E = 65536
	F = bA
M:
	bG = *(*int32)(unsafe.Add(a, _consts[3]))
	if F == 0 {
		goto N
	}
	G = d + ad
	z = d + l1
	ae = base.I32_trunc_sat_f64_u(p)
	H = d + ae
	af = base.I32_wrap_i64(o)
	A = 0
	r = ab + d + 4
	I = d
O:
	if E != 65536 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bH) <= uint32(A) {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bI) <= uint32(A) {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(I+bJ)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = i
k:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cE
R:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d+ac)+6)))
	if E == bM {
		goto c
	}
	if au != 7 {
		goto S
	}
	bN = *(*int32)(unsafe.Add(a, _consts[3]))
	if bN == bG {
		goto c
	}
S:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cI
	Fn9434(m, b+1296, b+1088, b+1072)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(ax+-1) {
		goto T
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto c
	}
b:
	ak = A + 1
	if F != ak {
		A = ak
		r = r + 12
		I = I + 8
		goto O
	}
N:
	f = d + l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	V = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto U
	}
	be = float64(0)
	if base.F64_gt(V, be)|base.F64_lt(V, be) == 1 {
		goto x
	}
d:
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e3
	m.G0 = b + 3584
	return
a:
	return
h:
	Fn9120(m, b+1504, 2)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cy
	at = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = at
	e4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = e4
	o = at
	goto w
K:
	if t == 0 {
		goto h
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cx
	bs = Fn10003(m, b+1136)
	a = m.M
	if bs != 0 {
		p = u
		o = t
		goto w
	}
	goto h
L:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = *(*int32)(unsafe.Add(a, uint32(bD+bE+x*24)+8))
	ab = bF + 8
	ac = q
	ad = 0
	E = x
	F = bB
	goto M
j:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aw
	goto k
P:
	ah = 4
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(r+ah))))
	if bK&ah == 0 {
		goto b
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	if av == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = av
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(bL)
	goto R
Q:
	if i&4398046511104 != 0 {
		ag = b + 3568
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
c:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cM
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(z)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ay
	e6 = *(*float64)(unsafe.Add(a, uint32(z)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = e6
	if ay != 6 {
		goto V
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cO
	Fn8778(m, b+1280, b+960)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(az+-1) {
		goto W
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto y
	}
z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aI
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c3
	Fn9870(m, b+3568, b+848, b+832, b+816)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
A:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	U = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = O
	if 1 < uint64(O+-1) {
		goto X
	}
	bd = float64(0)
	if base.F64_gt(U, bd)|base.F64_lt(U, bd) == 1 {
		goto B
	}
	goto b
T:
	if ax == 0 {
		goto b
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cK
	bP = Fn10003(m, b+1056)
	a = m.M
	if bP == 0 {
		goto b
	}
	goto c
V:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	Fn10157(m, b+1360, b+1040, 96720, 6254016)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aH
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c2
	Fn9876(m, b+3568, b+1024, b+1008, b+992, b+976)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto A
y:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aA
	Fn10157(m, b+1392, b+928, 96720, 4477848)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aD
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cW
	Fn9876(m, b+3568, b+912, b+896, b+880, b+864)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto A
W:
	if az == 0 {
		goto z
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cQ
	bQ = Fn10003(m, b+944)
	a = m.M
	if bQ == 0 {
		goto z
	}
	goto y
B:
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(z)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c9
	e7 = *(*float64)(unsafe.Add(a, uint32(z)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = e7
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = db
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if af != 72 {
		goto Y
	}
	if aK != 1 {
		goto l
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto C
	}
	g = base.I32_trunc_sat_f64_u(v)
Z:
	if 2147483646 < uint32(g) {
		goto D
	}
	if base.F64_ne(v, base.F64_convert_i32_u(g)) != 0 {
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bX) <= uint32(g) {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bY) <= uint32(g) {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bZ+g<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = j
n:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aM
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ds
	if base.I32_wrap_i64(aM) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(ae)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dt
	Fn9424(m, b+3568, b+688, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dv
ab:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dx
o:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = B
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dF
	Fn9933(m, b+3568, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
X:
	if O == 0 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c8
	bW = Fn10003(m, b+800)
	a = m.M
	if bW == 0 {
		goto b
	}
	goto B
m:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aL
	goto n
l:
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dp
	Fn9878(m, b+3568, b+752, b+736)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dr
	goto o
Y:
	if af&-129 != 67 {
		goto l
	}
	if aK != 1 {
		goto l
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dj
	Fn9060(m, b+3568, b+784, b+768)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dl
	goto o
C:
	if base.F64_gt(v, float64(0)) != 0 {
		goto ac
	}
	ai = 0
ad:
	g = ai
	goto Z
ac:
	ai = -1
	goto ad
D:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = df
	Fn9878(m, b+1376, b+720, b+704)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto o
aa:
	if j&4398046511104 != 0 {
		aj = b + 3568
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	bf = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bf
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	e8 = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = e8
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dK
	Fn9870(m, b+1472, b+576, b+560, b+544)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aP
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1480)))
	if aQ == 72 {
		goto ae
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dM
	Fn9115(m, b+1440, b+528)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dO
	Fn10116(m, b+512)
	a = m.M
ae:
	al = base.I32_trunc_sat_f64_u(p)
	K = d + al
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	am = base.I32_trunc_sat_f64_u(e9)
	L = d + am
	an = base.I32_wrap_i64(o)
	e = 0
e:
	if aQ != 72 {
		goto af
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if ao <= e {
		goto p
	}
	if uint32(ao) <= uint32(e) {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(b8) <= uint32(e) {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+b9+e<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	Q = 1
	W = base.F64_reinterpret_i64(k)
E:
	s = e + 1
	R = Q
	bj = W
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aU
	fe = *(*float64)(unsafe.Add(a, uint32(f)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = fe
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dZ
	if aU != 6 {
		goto ai
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	Fn8778(m, b+1184, b+352)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(aV+-1) {
		goto aj
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto F
	}
G:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	en = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = el
	Fn9870(m, b+3568, b+240, b+224, b+208)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eq
ak:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = es
al:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(a5+-1) {
		goto am
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		e = s
		goto e
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bf
	ev = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ev
	fg = *(*float64)(unsafe.Add(a, uint32(f)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fg
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ex
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if an != 72 {
		goto ao
	}
	if a6 != 1 {
		goto q
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto H
	}
	h = base.I32_trunc_sat_f64_u(w)
ap:
	if 2147483646 < uint32(h) {
		goto I
	}
	if base.F64_ne(w, base.F64_convert_i32_u(h)) != 0 {
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cn) <= uint32(h) {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(co) <= uint32(h) {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+cp+h<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto aq
	}
	T = 1
	X = base.F64_reinterpret_i64(n)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = X
r:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = D
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eY
	Fn9933(m, b+3568, b+64, b+48, b+32, b+16, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e = s
	goto e
U:
	if J&255 == 0 {
		goto d
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dH
	b5 = Fn10003(m, b+592)
	a = m.M
	if b5 == 0 {
		goto d
	}
	goto x
p:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if eZ != 0 {
		goto ar
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(fj) == 0 {
		goto d
	}
ar:
	Fn10117(m)
	a = m.M
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e1
	Fn9116(m, b+3568, b+464)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto d
af:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	Fn9207(m, b+3568, b+496)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dV
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	N = d + base.I32_trunc_sat_f64_u(fc)
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cc) < 3 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(cd) <= 2 {
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+ce)+16))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
t:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aT+-1) {
		goto at
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto u
	}
	goto p
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(am)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aR
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
	Fn9424(m, b+3568, b+448, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	fb = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	Q = dR
	W = fb
	goto E
ag:
	if k&4398046511104 == 0 {
		goto au
	}
	ap = b + 3568
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	P = dP
	bg = fa
av:
	if base.I32_wrap_i64(P) != 0 {
		Q = P
		W = bg
		goto E
	}
	goto f
au:
	P = int64(uint64(k)>>43) & 255
	bg = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto av
s:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aS
	goto t
as:
	if l&4398046511104 != 0 {
		aq = b + 1200
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
u:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	s = e
	R = dY
	bj = fd
	goto ah
at:
	if aT == 0 {
		goto u
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dX
	cf = Fn10003(m, b+480)
	a = m.M
	if cf != 0 {
		goto p
	}
	goto u
ai:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	Fn10157(m, b+3568, b+432, 96720, 6254088)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ff
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a2
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	Fn9876(m, b+3568, b+416, b+400, b+384, b+368)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ek
	goto al
F:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	Fn10157(m, b+1344, b+320, 96720, 4477920)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aZ
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d9
	Fn9876(m, b+3568, b+304, b+288, b+272, b+256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eb
	goto ak
aj:
	if aV == 0 {
		goto G
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	cg = Fn10003(m, b+336)
	a = m.M
	if cg == 0 {
		goto G
	}
	goto F
am:
	if a5 == 0 {
		e = s
		goto e
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eu
	cm = Fn10003(m, b+192)
	a = m.M
	if cm == 0 {
		e = s
		goto e
	}
	goto an
q:
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eO
	Fn9878(m, b+3568, b+144, b+128)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eQ
	goto r
ao:
	if an&-129 != 67 {
		goto q
	}
	if a6 != 1 {
		goto q
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eI
	Fn9060(m, b+3568, b+176, b+160)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eK
	goto r
H:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aw
	}
	ar = 0
ax:
	h = ar
	goto ap
aw:
	ar = -1
	goto ax
I:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eE
	Fn9878(m, b+1328, b+112, b+96)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto r
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(al)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a7
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	Fn9424(m, b+3568, b+80, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	T = eA
	X = fi
	goto J
aq:
	if n&4398046511104 == 0 {
		goto ay
	}
	as = b + 3568
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	S = ey
	bo = fh
az:
	if base.I32_wrap_i64(S) != 0 {
		T = S
		X = bo
		goto J
	}
	goto g
ay:
	S = int64(uint64(n)>>43) & 255
	bo = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto az
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var bc, a, bd, be, d, e, f, bf, bg, bh, I, J, bi, bj, bk, bl int32
	var bm, bn, K, g, bo, h, s, bp, L, N, O, bq, br, P, bs, bt int32
	var Q, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, R, t, bN, bO, bP, bQ, bR, bS, bT, bU, S, bV int32
	var bW, i, bX, j, u, bY, T, U, V, bZ, b0, W, b1, X, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var c, Y, ch, ci, Z, aa, ab, cj, ck, cl, k, cm, cn, co, cp, ac int64
	var cq, cr, ad, ae, cs, ct, cu, cv, af, cw, cx, cy, cz, cA, cB, ag int64
	var ah, ai, aj, v, ak, al, am, an, cC, cD, cE, cF, l, cG, cH, cI int64
	var cJ, cK, cL, cM, cN, cO, cP, ao, cQ, cR, ap, aq, w, x, cS, cT int64
	var cU, cV, cW, cX, ar, as, cY, cZ, c0, c1, c2, c3, n, c4, c5, c6 int64
	var c7, c8, c9, da, db, y, dc, at, dd, de, au, df, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, dp, av, aw, dq, dr, ax, ay, ds, dt, az, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, z, dF, aA, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, aB, aC, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, aD, dY, dZ, A, d0, aE, d1, d2, d3, d4, d5, d6, d7, aF, aG int64
	var aH, aI, o, d8, aJ, aK, B, C, d9, ea, eb, ec, ed, ee, p, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, aL, ep, eq, aM, aN, D, E int64
	var er, es, et, eu, ev, ew, aO, aP, aQ, aR, ex, ey, ez, eA, eB, eC int64
	var q, eD, eE, eF, eG, eH, eI, eJ, eK, aS, eL, eM, aT, aU, F, G int64
	var eN, eO, eP, eQ int64
	var eR, eS, aV, aW, aX, eT, aY, aZ, a0, a1, eU, eV, eW, a2, a3, eX float64
	var a4, a5, a6, a7, eY, eZ, e0, e1, a8, a9, H, ba, bb, r float64
	bc = m.G0
	a = bc - 3792
	m.G0 = a
	if 33030144 <= uint32(a+1728) {
		goto i
	}
	bd = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bd-(a+1728)) < 131073 {
		goto i
	}
	Fn8678(m, a+1728)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	e = Fn10114(m, l1, 1)
	b = m.M
	f = d + e
	eR = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = eR
	Y = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(Y)
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto y
	}
	Fn10056(m, e)
	b = m.M
y:
	bf = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bf != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 1
	eS = *(*float64)(unsafe.Add(b, uint32(l3)))
	bg = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(eS))))
	aV = base.F64_convert_i32_u(bg)
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = aV
	aX = aV
A:
	if base.F64_eq(aX, float64(1)) != 0 {
		goto j
	}
b:
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = A
	d0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d0
	if A == 0 {
		goto k
	}
	if A != 7 {
		goto B
	}
	eY = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	if base.I32_trunc_sat_f64_u(eY) == 0 {
		goto k
	}
B:
	bU = 0
	S = *(*int32)(unsafe.Add(b, _consts[4]))
	bV = Fn10113(m, S+3890, e)
	b = m.M
	aE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aE
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(bV)
	d1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = d3
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aE
	Fn9892(m, a+3776, a+464, a+448)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	eZ = *(*float64)(unsafe.Add(b, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if d4 == 7 {
		goto C
	}
	i = 0
D:
	if i == 0 {
		j = bU
		goto E
	}
	bX = int32(*(*uint16)(unsafe.Add(b, uint32(d+i)+6)))
	j = bX
E:
	if j == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(u)>>16) != j {
		goto l
	}
	bY = *(*int32)(unsafe.Add(b, uint32(d+i)+12))
	T = d + bY
	U = u & 65535
	V = U << 3
	d5 = int64(*(*uint8)(unsafe.Add(b, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = d5
	e0 = *(*float64)(unsafe.Add(b, uint32(T+V+u&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = e0
F:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aG
	aH = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aI
	Fn9900(m, a+3776, a+416, a+400)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = o
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d8
	if o == 0 {
		goto m
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	W = base.I32_trunc_sat_f64_u(e1)
	if o != 7 {
		goto G
	}
	if W == 0 {
		goto m
	}
G:
	b1 = Fn10113(m, S+3891, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(b1)
	X = base.I32_wrap_i64(o)
	if X == 81 {
		goto H
	}
	if X != 72 {
		goto I
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(d+W)+12))
	if b2 == 0 {
		goto J
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aJ
	Fn10157(m, a+3776, a+240, 296120, 4259472)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = B
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ec
	Fn9870(m, a+3776, a+224, a+208, a+192)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ee
K:
	el = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = em
n:
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if 1 < uint64(aS+-1) {
		goto L
	}
	H = float64(0)
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	if base.F64_gt(ba, H)|base.F64_lt(ba, H) == 1 {
		goto d
	}
	r = H
e:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = a + 3792
	return
a:
	return
f:
	r = float64(1)
	goto e
j:
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 37
	I = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(I)
	aa = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aa
	ab = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ab
	J = d + I
	cj = int64(*(*uint8)(unsafe.Add(b, uint32(J)+96)))
	eT = *(*float64)(unsafe.Add(b, uint32(J)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	cl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ck
	Fn9878(m, a+1664, a+1296, a+1280)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = k
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cp
	Fn9870(m, a+1520, a+1264, a+1248, a+1232)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if 1 < uint64(ac+-1) {
		goto M
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto o
	}
	goto b
N:
	if base.I32_wrap_i64(Z) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aW) != 1 {
		goto b
	}
	goto j
z:
	ch = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ci
	Fn9872(m, a+1712, a+1312)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1712))
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	if Z != 1 {
		goto N
	}
	aX = aW
	goto A
o:
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ad
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ae
	cs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ad
	Fn9878(m, a+1696, a+1200, a+1184)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cv
	Fn3038(m, a+3776, a+1168)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	if 1 < uint64(af+-1) {
		goto O
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto p
	}
	goto b
M:
	if ac == 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cr
	bk = Fn10003(m, a+1216)
	b = m.M
	if bk == 0 {
		goto b
	}
	goto o
p:
	K = 0
	eU = *(*float64)(unsafe.Add(b, uint32(l2)))
	cy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if cy == 7 {
		goto P
	}
	g = K
Q:
	if g == 0 {
		h = K
		goto R
	}
	bo = int32(*(*uint16)(unsafe.Add(b, uint32(d+g)+6)))
	h = bo
R:
	if h == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(b, uint32(d+h<<2&28)+uint32(_consts[6])))
	if int32(uint32(s)>>16) != h {
		goto q
	}
	bp = *(*int32)(unsafe.Add(b, uint32(d+g)+12))
	L = d + bp
	N = s & 65535
	O = N << 3
	cz = int64(*(*uint8)(unsafe.Add(b, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = cz
	eV = *(*float64)(unsafe.Add(b, uint32(L+O+s&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = eV
S:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ah
	ai = 4683467085290930176
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aj
	Fn9900(m, a+1680, a+1120, a+1104)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if v == 0 {
		goto r
	}
	eW = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	P = base.I32_trunc_sat_f64_u(eW)
	if v != 7 {
		goto T
	}
	if P == 0 {
		goto r
	}
T:
	bs = *(*int32)(unsafe.Add(b, _consts[4]))
	bt = Fn10113(m, bs+3889, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(bt)
	Q = base.I32_wrap_i64(v)
	if Q == 81 {
		goto U
	}
	if Q != 72 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(b, uint32(d+P)+12))
	if bu == 0 {
		goto W
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ak
	Fn10157(m, a+1584, a+944, 296120, 4257024)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = am
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cF
	Fn9870(m, a+1616, a+928, a+912, a+896)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
X:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cN
s:
	y = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = y
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dc
	if y == 0 {
		goto Y
	}
	if y != 7 {
		goto t
	}
	eX = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	if base.I32_trunc_sat_f64_u(eX) != 0 {
		goto t
	}
Y:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = at
Z:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dr
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ax
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ay
	ds = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ay
	Fn9878(m, a+3776, a+704, a+688)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = az
	du = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = du
	if base.I32_wrap_i64(az) != 9 {
		goto aa
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dw
	Fn8799(m, a+3776, a+656)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dy
ab:
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dE
	Fn10157(m, a+3776, a+640, 3152, 4257456)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = z
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dF
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if aA != 1 {
		goto ac
	}
	if z != 1 {
		goto b
	}
	if base.F64_eq(a4, a5) != 0 {
		goto c
	}
	goto b
O:
	if af == 0 {
		goto b
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cx
	bn = Fn10003(m, a+1152)
	b = m.M
	if bn == 0 {
		goto b
	}
	goto p
P:
	g = base.I32_trunc_sat_f64_u(eU)
	goto Q
q:
	cA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cB
	Fn9162(m, a+3776, a+1136, 470560, 4256808)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto S
u:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = db
	goto s
g:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = n
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = n
	Fn9626(m, a+3776, a+992, a+976, a+960)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c9
	goto u
r:
	Fn10017(m, 42, 97192)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ar
	Fn10157(m, a+1552, a+832, 296120, 6241704)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c3
	Fn9870(m, a+1632, a+816, a+800, a+784)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto s
U:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cP
	Fn8778(m, a+1440, a+1088)
	b = m.M
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if 1 < uint64(ao+-1) {
		goto ad
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto v
	}
	goto g
W:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = l
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = l
	Fn8725(m, a+3776, a+880, a+864, a+848)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cL
	goto X
v:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ap
	Fn10157(m, a+3776, a+1056, 296120, 4257096)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = w
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cV
	Fn9870(m, a+3776, a+1040, a+1024, a+1008)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cX
	goto u
ad:
	if ao == 0 {
		goto g
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cR
	by = Fn10003(m, a+1072)
	b = m.M
	if by == 0 {
		goto g
	}
	goto v
t:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = de
	Fn10157(m, a+3776, a+768, 214592, 4257168)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = au
	df = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = df
	if base.I32_wrap_i64(au) != 9 {
		goto ae
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dh
	Fn8799(m, a+3776, a+736)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dj
af:
	do = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dp
	Fn10157(m, a+3776, a+720, 3152, 4257312)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = av
	goto Z
ae:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dl
	Fn10157(m, a+3776, a+752, 46288, 4257240)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dn
	goto af
aa:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dA
	Fn10157(m, a+3776, a+672, 46288, 4257384)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dC
	goto ab
c:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dP
	Fn10157(m, a+1600, a+560, 214592, 4259112)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aB
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aC
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	dT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dT
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dS
	Fn9878(m, a+1568, a+544, a+528)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(b, uint32(f)))
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dX
	Fn3039(m, a+3776, bR, a+512, a+496)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	if 1 < uint64(aD+-1) {
		goto ag
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+3776))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto b
	}
	goto f
ac:
	R = base.I32_wrap_i64(z)
	t = base.I32_wrap_i64(aA)
	if t&-129 != 67 {
		goto ah
	}
	if R&-129 == 67 {
		goto ai
	}
ah:
	if t != R {
		goto b
	}
	if t != 4 {
		goto aj
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dJ
	bN = Fn10146(m, a+624, a+608)
	b = m.M
	if bN == 0 {
		goto c
	}
	goto b
aj:
	if base.I32_trunc_sat_f64_u(a4) != base.I32_trunc_sat_f64_u(a5) {
		goto b
	}
	goto c
ai:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dN
	bO = Fn10130(m, a+592, a+576)
	b = m.M
	if bO == 0 {
		goto b
	}
	goto c
ag:
	if aD == 0 {
		goto b
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dZ
	bT = Fn10003(m, a+480)
	b = m.M
	if bT != 0 {
		goto f
	}
	goto b
w:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eK
	goto n
h:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = q
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	Fn9626(m, a+3776, a+288, a+272, a+256)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eI
	goto w
m:
	Fn10017(m, 42, 97192)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 97192)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	i = base.I32_trunc_sat_f64_u(eZ)
	goto D
l:
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d7
	Fn9162(m, a+3776, a+432, 470560, 4259256)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto F
I:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = aO
	Fn10157(m, a+3776, a+128, 296120, 6241920)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aQ
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eA
	Fn9870(m, a+3776, a+112, a+96, a+80)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eC
	goto n
H:
	en = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eo
	Fn8778(m, a+1344, a+384)
	b = m.M
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(aL+-1) {
		goto ak
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto x
	}
	goto h
J:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = p
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ei
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = p
	Fn8725(m, a+3776, a+176, a+160, a+144)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ek
	goto K
x:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aM
	Fn10157(m, a+3776, a+352, 296120, 4259544)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = D
	er = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eu
	Fn9870(m, a+3776, a+336, a+320, a+304)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ew
	goto w
ak:
	if aL == 0 {
		goto h
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eq
	b6 = Fn10003(m, a+368)
	b = m.M
	if b6 == 0 {
		goto h
	}
	goto x
d:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aT
	Fn10157(m, a+3776, a+48, 455488, 4259616)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = F
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = F
	eP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eQ
	Fn9870(m, a+3776, a+32, a+16, a)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto f
L:
	bb = float64(0)
	if aS == 0 {
		r = bb
		goto e
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eM
	ce = Fn10003(m, a+64)
	b = m.M
	if ce == 0 {
		r = bb
		goto e
	}
	goto d
	goto d
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bX, b, bY, bZ, c, f, e, b0, b1, b2, b3, K, ah, h, b4, i int32
	var L, b5, ai, aj, ak, b6, b7, al, am, b8, b9, an, j, ca, k, N int32
	var cb, ao, ap, aq, cc, cd, ce, cf, ar, l, cg, n, O, ch, as, at int32
	var au, ci, cj, ck, av, o, cl, p, P, cm, aw, ax, ay, cn, co, az int32
	var q, cp, r, Q, cq, aA, aB, aC, cr, cs, aD, s, ct, t, R, cu int32
	var aE, aF, aG, cv, u, aH, cw, cx, v, cy, w, S, cz, aI, aJ, aK int32
	var cA, cB, aL, x, cC, y, T, cD, aM, aN, aO, cE, cF, cG, cH, cI int32
	var aP, aQ, aR, cJ, aS, z, cK, A, U, cL, aT, aU, aV, cM, cN, cO int32
	var cP, cQ, cR, cS, B, cT, C, V, cU, aW, aX, aY, cV, cW, cX, aZ int32
	var D, cY, E, W, cZ, a0, a1, a2, c0, c1, a3, F, c2, G, X, c3 int32
	var a4, a5, a6, c4, c5, c6, c7, c8, c9 int32
	var d, a7, a8, a9, Y, ba, Z, da, db, dc, bb, bc, dd, de, bd, df int64
	var dg, dh, di, dj, dk, dl, dm, aa, ab, be, bf, bg, dn, do, dp, bh int64
	var dq, dr, ds, dt, du, dv, dw, dx, bi, bj, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, ac, ad, H, I, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, bk, bl, bm, dW, dX, dY, dZ, bn, bo, bp int64
	var bq, d0, d1, d2, d3, br, bs, d4, d5, d6, d7, d8, d9, ea, eb, ae int64
	var af, bt, bu, ec, ed, ee, ef, bv, bw, eg, eh, ei, ej, bx, by, ek int64
	var el, bz, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, bA, bB, bC, J, bD, bE, eC, eD, eE, eF, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, bF, bG, bH, bI, eT, eU, eV int64
	var eW, eX, eY, bJ, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bK int64
	var bL, bM, bN, fa, fb, bO int64
	var fc, fd, fe, ff, bP, bQ, bR, bS, fg, fh, fi, bT, bU, fj, fk, fl float64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, g, bV, ag, bW float64
	var fy, fz, fA, fB, fC, fD, fE, fF float64
	bX = m.G0
	b = bX - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bY-(b+1248)) < 131073 {
		goto c
	}
	Fn8678(m, b+1248)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 5)
	a = m.M
	e = c + f
	fc = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = fc
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(a7)
	if uint32(base.I32_wrap_i64(a7)) < 3 {
		goto v
	}
	Fn10056(m, f)
	a = m.M
v:
	fd = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = fd
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a8)
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto w
	}
	Fn10056(m, f)
	a = m.M
w:
	fe = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fe
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(a9)
	if uint32(base.I32_wrap_i64(a9)) < 3 {
		goto x
	}
	Fn10056(m, f)
	a = m.M
x:
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if Y != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = ba
	b0 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(b0)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ba
d:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Z
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = da
	if 1 < uint64(Z+-1) {
		goto z
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l4)))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto e
	}
b:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = di
	ah = 0
	fg = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto A
	}
	h = ah
B:
	if h == 0 {
		i = ah
		goto C
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = b4
C:
	if i == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[7])))
	if int32(uint32(L)>>16) != i {
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ai = c + b5
	aj = L & 65535
	ak = aj << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dk
	fh = *(*float64)(unsafe.Add(a, uint32(ai+ak+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fh
D:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	Fn10157(m, b+1184, b+864, 214544, 3353640)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bf
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = c + al
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(am)+1120)))
	fi = *(*float64)(unsafe.Add(a, uint32(am)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bf
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	Fn9870(m, b+1040, b+848, b+832, b+816)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(bh+-1) {
		goto E
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto g
	}
h:
	av = 0
	fn = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dS == 7 {
		goto F
	}
	o = av
G:
	if o == 0 {
		p = av
		goto H
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cl
H:
	if p == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(P)>>16) != p {
		goto i
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aw = c + cm
	ax = P & 65535
	ay = ax << 3
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dT
	fo = *(*float64)(unsafe.Add(a, uint32(aw+ay+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fo
I:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	Fn10157(m, b+1200, b+576, 124552, 3354000)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bm)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = fp
	if uint32(base.I32_wrap_i64(bm)) < 3 {
		goto J
	}
	Fn10056(m, f)
	a = m.M
J:
	az = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dW == 7 {
		goto K
	}
	q = az
L:
	if q == 0 {
		r = az
		goto M
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cp
M:
	if r == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[9])))
	if int32(uint32(Q)>>16) != r {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aA = c + cq
	aB = Q & 65535
	aC = aB << 3
	dX = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dX
	fr = *(*float64)(unsafe.Add(a, uint32(aA+aC+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fr
N:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	Fn10157(m, b+1040, b+544, 263216, 3354144)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bp
	aD = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 7 {
		goto O
	}
	s = aD
P:
	if s == 0 {
		t = aD
		goto Q
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = ct
Q:
	if t == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(R)>>16) != t {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aE = c + cu
	aF = R & 65535
	aG = aF << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	ft = *(*float64)(unsafe.Add(a, uint32(aE+aG+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ft
R:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = br
	u = 0
	aH = Fn10106(m, u, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aH))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(aH)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if cw == u {
		goto S
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d7
	Fn9166(m, b+1168, b+512, 263216, b+496, 3354288, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto T
	}
	v = 0
U:
	if v == 0 {
		w = u
		goto V
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cy
V:
	if w == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[11])))
	if int32(uint32(S)>>16) != w {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + cz
	aJ = S & 65535
	aK = aJ << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d9
	fv = *(*float64)(unsafe.Add(a, uint32(aI+aK+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fv
W:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ae
	Fn10157(m, b+1040, b+464, 214544, 3354432)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bt
	aL = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l2)))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ec == 7 {
		goto X
	}
	x = aL
Y:
	if x == 0 {
		y = aL
		goto Z
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cC
Z:
	if y == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[12])))
	if int32(uint32(T)>>16) != y {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + cD
	aN = T & 65535
	aO = aN << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ed
	fx = *(*float64)(unsafe.Add(a, uint32(aM+aO+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fx
aa:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	Fn10157(m, b+1136, b+432, 267608, 3354576)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ej
	Fn9881(m, b+1104, b+416, b+400)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if base.I32_wrap_i64(bx) != 4 {
		goto ab
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = el
	bz = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	Fn9070(m, b+1088, 7, b+368, b+352)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
ac:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = et
	Fn9870(m, b+1040, b+336, b+320, b+304)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ex
	aS = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l2)))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ey == 7 {
		goto ad
	}
	z = aS
ae:
	if z == 0 {
		A = aS
		goto af
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cK
af:
	if A == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[13])))
	if int32(uint32(U)>>16) != A {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aT = c + cL
	aU = U & 65535
	aV = aU << 3
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ez
	fz = *(*float64)(unsafe.Add(a, uint32(aT+aV+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fz
ag:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bA
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[4]))
	cP = Fn10113(m, cO+2021, f)
	a = m.M
	bC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(cP)
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eG
	Fn9933(m, b+1040, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eI
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if cR == 0 {
		goto ah
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eM
	Fn9166(m, b+1040, b+192, 127048, b+176, 3356016, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eO
	fA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eP == 7 {
		goto ai
	}
	B = 0
aj:
	if B == 0 {
		C = cN
		goto ak
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cT
ak:
	if C == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[14])))
	if int32(uint32(V)>>16) != C {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aW = c + cU
	aX = V & 65535
	aY = aX << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(aW+aX+aY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eQ
	fB = *(*float64)(unsafe.Add(a, uint32(aW+aY+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fB
al:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bF
	Fn10157(m, b+1040, b+144, 214584, 3356160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bH
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eU
	Fn9881(m, b+1040, b+128, b+112)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aZ = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto am
	}
	D = aZ
an:
	if D == 0 {
		E = aZ
		goto ao
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cY
ao:
	if E == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[15])))
	if int32(uint32(W)>>16) != E {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	a0 = c + cZ
	a1 = W & 65535
	a2 = a1 << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eW
	fD = *(*float64)(unsafe.Add(a, uint32(a0+a2+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fD
ap:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bJ
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eZ
	if base.I32_wrap_i64(bJ) == 0 {
		goto aq
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	Fn9166(m, b+1040, b+80, 263216, b+64, 3356304, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e5
ar:
	a3 = 0
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e6 == 7 {
		goto as
	}
	F = a3
at:
	if F == 0 {
		G = a3
		goto au
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = c2
au:
	if G == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[16])))
	if int32(uint32(X)>>16) != G {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a4 = c + c3
	a5 = X & 65535
	a6 = a5 << 3
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e7
	fF = *(*float64)(unsafe.Add(a, uint32(a4+a6+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fF
r:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn10157(m, b+1040, b+32, 214584, 3356448)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fb
	Fn9881(m, b+1040, b+16, b)
	a = m.M
	c6 = m.ExcPending
	if c6 == 0 {
		bO = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
		*(*int64)(unsafe.Add(a, uint32(l0))) = bO
		m.G0 = b + 3296
		return
	}
a:
	return
y:
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(Y)
	ff = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ff
	if uint32(base.I32_wrap_i64(Y)) < 3 {
		goto d
	}
	Fn10056(m, f)
	a = m.M
	goto d
e:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bb
	bc = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bb
	Fn9906(m, b+1072, b+928, b+912)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bd+-1) {
		goto av
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bS = float64(0)
	K = base.F64_gt(bR, bS) | base.F64_lt(bR, bS) ^ 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(K)
	goto b
z:
	if Z == 0 {
		goto b
	}
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dc
	b1 = Fn10003(m, b+944)
	a = m.M
	if b1 == 0 {
		goto b
	}
	goto e
av:
	if base.B2i32(bd == 0) != 0 {
		K = 1
		goto s
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dg
	b3 = Fn10003(m, b+896)
	a = m.M
	K = base.B2i32(b3 == 0)
	goto s
A:
	h = base.I32_trunc_sat_f64_u(fg)
	goto B
f:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dm
	Fn9162(m, b+1040, b+880, 268152, 3353568)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto D
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dt
	an = 0
	fj = *(*float64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if du == 7 {
		goto aw
	}
	j = an
ax:
	if j == 0 {
		k = an
		goto ay
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = ca
ay:
	if k == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[17])))
	if int32(uint32(N)>>16) != k {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ao = c + cb
	ap = N & 65535
	aq = ap << 3
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dv
	fk = *(*float64)(unsafe.Add(a, uint32(ao+aq+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fk
az:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bi
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dz
	Fn9881(m, b+1040, b+768, b+752)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dB
	ce = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if ce == 0 {
		goto aA
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	Fn9166(m, b+1168, b+736, 127048, b+720, 3353784, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dH
	ar = 0
	fl = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto aB
	}
	l = ar
aC:
	if l == 0 {
		n = ar
		goto aD
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cg
aD:
	if n == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[18])))
	if int32(uint32(O)>>16) != n {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	as = c + ch
	at = O & 65535
	au = at << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dJ
	fm = *(*float64)(unsafe.Add(a, uint32(as+au+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = fm
aE:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = H
	I = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = H
	Fn9924(m, b+1040, b+688, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto ar
E:
	if bh == 0 {
		goto h
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dr
	b9 = Fn10003(m, b+800)
	a = m.M
	if b9 == 0 {
		goto h
	}
	goto g
aw:
	j = base.I32_trunc_sat_f64_u(fj)
	goto ax
t:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dx
	Fn9162(m, b+1040, b+784, 279880, 3353712)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto az
aA:
	Fn10017(m, 42, 96824)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	l = base.I32_trunc_sat_f64_u(fl)
	goto aC
u:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dL
	Fn9162(m, b+1040, b+704, 279968, 3353856)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aE
F:
	o = base.I32_trunc_sat_f64_u(fn)
	goto G
i:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	Fn9162(m, b+1040, b+592, 245536, 3353928)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto I
K:
	q = base.I32_trunc_sat_f64_u(fq)
	goto L
j:
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dZ
	Fn9162(m, b+1040, b+560, 245536, 3354072)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto N
O:
	s = base.I32_trunc_sat_f64_u(fs)
	goto P
k:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	Fn9162(m, b+1040, b+528, 245536, 3354216)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto R
T:
	v = base.I32_trunc_sat_f64_u(fu)
	goto U
l:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eb
	Fn9162(m, b+1040, b+480, 268136, 3354360)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto W
X:
	x = base.I32_trunc_sat_f64_u(fw)
	goto Y
m:
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ef
	Fn9162(m, b+1040, b+448, 268136, 3354504)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aa
ab:
	if bx == 1 {
		aP = b + 1104
		goto aF
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = en
	Fn9067(m, b+1040, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aP = b + 1040
aF:
	g = *(*float64)(unsafe.Add(a, uint32(aP)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	aR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(aR | 4)
	goto ac
aG:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aQ = 0
		goto aI
	}
	bV = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bV)), g)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aJ
	}
	bW = ag
aK:
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aI:
	aR = aQ
	goto aH
aJ:
	bW = base.F64_add(ag, bV)
	goto aK
ad:
	z = base.I32_trunc_sat_f64_u(fy)
	goto ae
n:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eB
	Fn9162(m, b+1040, b+288, 291664, 3354648)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto ag
ai:
	B = base.I32_trunc_sat_f64_u(fA)
	goto aj
o:
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	Fn9162(m, b+1040, b+160, 268136, 3356088)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto al
am:
	D = base.I32_trunc_sat_f64_u(fC)
	goto an
p:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eY
	Fn9162(m, b+1040, b+96, 245536, 3356232)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto ap
as:
	F = base.I32_trunc_sat_f64_u(fE)
	goto at
q:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e9
	Fn9162(m, b+1040, b+48, 268152, 3356376)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn4508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, bq, br, bs, bt, bu, bv, bw, bx, by, D, E, bz, F, bA int64
	var bB, bC, bD, G, g, bE, v, H, bF, bG, w, bH, bI, x, h, bJ int64
	var bK, I, J, bL, bM, o, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, y, K, L, N, b4, b5, O, b6, b7 int64
	var b8, b9, P, ca, cb, Q, R, cc, cd, S, T, ce, cf, U, V, cg int64
	var ch, W, X, ci, cj, Y, Z, ck, cl, aa, ab, cm, cn, ac, co, cp int64
	var ad, ae, af, ag, cq, cr, cs, ct, ah, cu, cv, ai, aj, cw, cx, ak int64
	var al, cy, cz, am, an, cA, cB, ao, ap, cC, cD, aq, ar, cE, cF, as int64
	var at, cG, cH, au, av, cI, cJ, aw, ax, cK, cL, ay, az, cM, cN, aA int64
	var aB, cO, cP, aC, aD, cQ, cR, aE, cS, cT, cU, cV, aF, cW, cX, aG int64
	var cY, cZ, aH, aI, aJ, c0, c1, aK, aL, aM, c2, c3, c4, c5, c6, aN int64
	var aO, aP, aQ, aR, aS, i, aT, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, aU int64
	var dm, b, aV, dn, do, aW, dp, dq, dr, r, ds, dt, du, dv, dw, dx int32
	var dy, dz, aX, dA, dB, aY, s, t, z, aZ, A, e, dC, dD, dE, a0 int32
	var dF, dG, a1, dH, dI, dJ, dK, dL, a2, dM, dN, p, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, f, d2, c, a3, d3, d4 int32
	var a4, d5, d6, d7, d8, a5, a6, d9, ea, eb, ec, a7, a8, ed, ee, ef int32
	var eg, eh, ei, a9, ba, ej, ek, el, em, en, eo, ep, bb, bc, eq, er int32
	var es, et, eu, bd, be, ev, ew, ex, ey, ez, bf, bg, eA, eB, eC, eD int32
	var bh, eE, eF, eG, bi, eH, eI, eJ, eK, eL, eM, eN, eO, bj, eP, eQ int32
	var eR, j, k, l, q, eS, bk, eT, bl, bm, eU, eV int32
	var eW, eX, eY, bn, eZ, B, C, bo, bp, u, e0, e1, e2, e3 float64
	_ = dt
	d = 0
	dm = m.G0
	b = dm - 1824
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aV != 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= dn {
		goto p
	}
	y = -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
j:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = K
	Fn10157(m, b+1712, b+944, 139696, 4713936)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+1720))
	if f|128 != 195 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	c = d2 + base.I32_trunc_sat_f64_u(e2)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a3 + -2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
	case 9:
		goto y
	case 10:
		goto z
	}
a:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn10157(m, b+1680, b+96, 139696, 4714656)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto c
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if c2&4294967167 != 67 {
		goto A
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c4
k:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4693594068419084288
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4681425292198150144
	bj = b + 1808
	Fn10143(m, bj, 3, b+1200)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	aR = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aR
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aS
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = i
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	Fn9118(m, bj, b+64, b+48, b+32, b+16)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto c
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	Fn10015(m, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	m.G0 = b + 1824
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = l
	de = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = dj
	*(*int32)(unsafe.Add(a, uint32(l1)+220)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if q == 0 {
		goto b
	}
	eS = 0
	bk = *(*int32)(unsafe.Add(a, _consts[19]))
	if bk == eS {
		goto b
	}
	if uint32(q) < uint32(bk) {
		goto B
	}
	eT = *(*int32)(unsafe.Add(a, _consts[20]))
	bl = int32(uint32(q) >> 5)
	bm = eT + bl&134217472 + bl&224
	dk = *(*int64)(unsafe.Add(a, uint32(bm)))
	dl = *(*int64)(unsafe.Add(a, uint32(bm)+16))
	if dk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(dl^-1) == 0 {
		goto b
	}
B:
	eU = *(*int32)(unsafe.Add(a, _consts[21]))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(q)>>9)))) = uint8(eV)
	goto b
o:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bv
	switch aV + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	default:
	}
	dr = m.G0
	r = dr - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(r))) = 33554836
	ds = *(*int32)(unsafe.Add(a, _consts[22]))
	dt = Fn9991(m, ds, 33554854, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	n = *(*int64)(unsafe.Add(a, uint32(l1+do)+168))
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n
		goto j
	}
	if n&4398046511104 == 0 {
		y = n
		goto q
	}
	aW = b + 1808
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	goto j
g:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if b1 != 0 {
		goto I
	}
	if aZ == 0 {
		goto b
	}
I:
	Fn10117(m)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b3
	Fn9116(m, b+1808, b+1040)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto c
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dX != 0 {
		goto J
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dY
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dU != 0 {
		goto K
	}
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dV
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bW
	Fn10015(m, b+960)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bU
	Fn10015(m, b+976)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bS
	Fn10015(m, b+1152)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	z = t + s
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aZ = base.I32_trunc_sat_f64_u(eX)
	A = t + aZ
	e = aY
O:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dC != 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dD != 0 {
		goto Q
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dE
P:
	if G != 72 {
		goto R
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a0 <= e {
		goto g
	}
	if uint32(a0) <= uint32(e) {
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dF) <= uint32(e) {
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = *(*int64)(unsafe.Add(a, uint32(t+dG+e<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto S
	}
	w = 1
	B = base.F64_reinterpret_i64(g)
m:
	p = e + 1
	o = w
	u = B
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = o
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bN
	Fn10157(m, b+1808, b+1008, 97168, 4714296)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dP != 7 {
		goto T
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	if base.I32_trunc_sat_f64_u(e0) == 0 {
		e = p
		goto O
	}
T:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bP
	Fn10157(m, b+1808, b+992, 97168, 4714368)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto c
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bQ
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = e1
	j = p
	k = s
	l = 4
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dy != 0 {
		goto N
	}
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dz
	aX = l1 + 168
	bx = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = by
	Fn10157(m, b+1696, b+1136, 142104, 4714224)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto c
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = E
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bz
	F = E & 4294967295
	if F == 72 {
		goto U
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bB
	Fn9115(m, b+1664, b+1120)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bD
	Fn10116(m, b+1104)
	a = m.M
U:
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	aY = 0
	s = base.I32_trunc_sat_f64_u(eW)
	G = F
	goto l
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dw != 0 {
		goto M
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dx
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if du != 0 {
		goto L
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dv
	goto b
F:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1688)))
	aY = dp
	s = dq
	G = bw
	goto l
c:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(J+-1) {
		goto V
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		p = e
		o = x
		u = C
		goto h
	}
	goto g
i:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = I
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bK
	Fn10015(m, b+1088)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bI
	Fn9207(m, b+1808, b+1072)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	C = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(dJ) < 3 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(dK) <= 2 {
		goto i
	}
	dL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(t+dL)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(s)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bF
	Fn9424(m, b+1808, b+1024, e)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	w = bG
	B = eZ
	goto m
S:
	if g&4398046511104 == 0 {
		goto X
	}
	a1 = b + 1808
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	v = bE
	bn = eY
Y:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		B = bn
		goto m
	}
	goto e
X:
	v = int64(uint64(g)>>43) & 255
	bn = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto Y
W:
	if h&4398046511104 != 0 {
		a2 = b + 1264
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
V:
	if J == 0 {
		p = e
		o = x
		u = C
		goto h
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bM
	dN = Fn10003(m, b+1056)
	a = m.M
	if dN != 0 {
		goto g
	}
	p = e
	o = x
	u = C
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bY
	Fn10015(m, b+1184)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b0
	Fn10015(m, b+1168)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	Fn10157(m, b+1696, b+160, 97168, 4714080)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto c
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = dd
	j = 6
	k = 0
	l = 2
	goto d
aa:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aJ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c1
	aK = 4693387085355155456
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	eM = Fn10130(m, b+192, b+176)
	a = m.M
	if eM != 0 {
		goto Z
	}
	goto a
n:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cZ
	Fn10157(m, b+1808, b+256, 3152, 4714440)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto c
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aI
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aH
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aI
	j = a3
	k = 0
	l = 5
	goto d
ab:
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aF
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cX
	aG = 4663002425118949376
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	eK = Fn10130(m, b+288, b+272)
	a = m.M
	if eK == 0 {
		goto a
	}
	goto n
ac:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aD
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	aE = 4683239486383980544
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	eI = Fn10130(m, b+240, b+224)
	a = m.M
	if eI == 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	Fn10157(m, b+1696, b+208, 97168, 4714152)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto c
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cV
	j = 6
	k = 0
	l = 3
	goto d
z:
	if f != 195 {
		goto ad
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bi = eF
ae:
	if bi != 112 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aB
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cP
	aC = 4693593930980130816
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aB
	eH = Fn10130(m, b+928, b+912)
	a = m.M
	if eH == 0 {
		goto a
	}
	goto b
t:
	if f != 195 {
		goto af
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bh = eC
ag:
	if bh != 103 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = az
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cN
	aA = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	eE = Fn10130(m, b+896, b+880)
	a = m.M
	if eE == 0 {
		goto a
	}
	goto b
w:
	if f != 195 {
		goto ah
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bf = ey
ai:
	bg = bf & 65535
	if bg == 108 {
		goto aj
	}
	if bg != 116 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = av
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	aw = 4693414504426373120
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	eA = Fn10130(m, b+832, b+816)
	a = m.M
	if eA == 0 {
		goto a
	}
	goto b
x:
	if f != 195 {
		goto ak
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bd = et
al:
	be = bd & 65535
	switch be + -111 {
	case 0:
		goto am
	case 1, 2, 3:
		goto a
	case 4:
		goto an
	default:
	}
	if be != 100 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = at
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	au = 4693550294112403456
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	ex = Fn10130(m, b+800, b+784)
	a = m.M
	if ex == 0 {
		goto a
	}
	goto b
y:
	if f != 195 {
		goto ao
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bb = eo
ap:
	bc = bb & 65535
	if bc == 117 {
		goto aq
	}
	if bc != 109 {
		goto a
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aj
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cx
	ak = 4693591525798445056
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	eq = Fn10130(m, b+640, b+624)
	a = m.M
	if eq == 0 {
		goto a
	}
	goto b
s:
	if f != 195 {
		goto ar
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a9 = eh
as:
	ba = a9 & 65535
	if ba == 102 {
		goto at
	}
	if ba != 116 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ab
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	ac = 4683241685407236096
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	ej = Fn10130(m, b+576, b+560)
	a = m.M
	if ej == 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
	Fn10157(m, b+1808, b+544, 619704, 4714512)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ad
	el = Fn10154(m, b+528, b+512)
	a = m.M
	if el != 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	Fn10157(m, b+1680, b+496, 619704, 4714584)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto c
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ct
	j = 3
	k = 0
	l = 6
	goto d
u:
	if f != 195 {
		goto au
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a7 = eb
av:
	a8 = a7 & 65535
	switch a8 + -115 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2, 3:
		goto a
	case 4:
		goto ay
	default:
	}
	if a8 != 108 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = V
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	W = 4683786218540892160
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	ee = Fn10130(m, b+416, b+400)
	a = m.M
	if ee == 0 {
		goto a
	}
	goto b
v:
	if f != 195 {
		goto az
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a5 = d7
aA:
	a6 = a5 & 65535
	switch a6 + -98 {
	case 0:
		goto aa
	case 1, 2, 3:
		goto a
	case 4:
		goto aB
	default:
	}
	switch a6 + -114 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		goto a
	}
r:
	if f != 195 {
		goto aC
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a4 = d3
aD:
	if a4 != 105 {
		goto a
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = N
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	O = 4683238936628166656
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	d5 = Fn10130(m, b+144, b+128)
	a = m.M
	if d5 == 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	Fn10157(m, b+1696, b+112, 97168, 4714008)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = b9
	j = 2
	k = 0
	l = 1
	goto d
aC:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	a4 = d4
	goto aD
az:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	a5 = d8
	goto aA
aB:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	Q = 4687011086145159168
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	d9 = Fn10130(m, b+352, b+336)
	a = m.M
	if d9 != 0 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = R
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	S = 4687010536389345280
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	ea = Fn10130(m, b+320, b+304)
	a = m.M
	if ea == 0 {
		goto a
	}
	goto b
au:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	a7 = ec
	goto av
aw:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Z
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	aa = 4688349878990929920
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	eg = Fn10130(m, b+480, b+464)
	a = m.M
	if eg == 0 {
		goto a
	}
	goto b
ay:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = X
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	Y = 4683243884430491648
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = X
	ef = Fn10130(m, b+448, b+432)
	a = m.M
	if ef == 0 {
		goto a
	}
	goto b
ax:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = T
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cf
	U = 4683240585895608320
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = T
	ed = Fn10130(m, b+384, b+368)
	a = m.M
	if ed != 0 {
		goto n
	}
	goto a
ar:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	a9 = ei
	goto as
at:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ah
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cv
	ai = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	en = Fn10130(m, b+608, b+592)
	a = m.M
	if en == 0 {
		goto a
	}
	goto b
ao:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bb = ep
	goto ap
aq:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = al
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cz
	am = 4693593793541177344
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	er = Fn10130(m, b+704, b+688)
	a = m.M
	if er != 0 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = an
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cB
	ao = 4693533182962696192
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	es = Fn10130(m, b+672, b+656)
	a = m.M
	if es == 0 {
		goto a
	}
	goto b
ak:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bd = eu
	goto al
am:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ar
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	as = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ar
	ew = Fn10130(m, b+768, b+752)
	a = m.M
	if ew == 0 {
		goto a
	}
	goto b
an:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ap
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	aq = 4693408869429280768
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	ev = Fn10130(m, b+736, b+720)
	a = m.M
	if ev == 0 {
		goto a
	}
	goto b
ah:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bf = ez
	goto ai
aj:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ax
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cL
	ay = 4693418558875500544
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ax
	eB = Fn10130(m, b+864, b+848)
	a = m.M
	if eB == 0 {
		goto a
	}
	goto b
af:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bh = eD
	goto ag
ad:
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	bi = eG
	goto ae
A:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c6
	Fn9072(m, b+1808, b+80)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto c
	}
	goto k
	goto k
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var aD, a, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, q, aX, aY, aZ, a0, a1, a2, e, a3, a4, a5 int32
	var l, a6, F, a7 int32
	var c, G, a8, a9, ba, bb, H, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, I, bx, by, bz int64
	var bA, bB, bC, bD, f, J, K, bE, bF, r, bG, bH, bI, bJ, bK, bL int64
	var bM, n, L, N, O, P, bN, s, Q, R, S, T, bO, t, U, bP int64
	var u, V, W, X, Y, bQ, v, Z, aa, ab, ac, bR, w, bS, bT, bU int64
	var bV, bW, bX, bY, ad, bZ, b0, b1, b2, b3, x, ae, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, g, cd, ce, af, ag, y, cf, cg, ch, ci, cj int64
	var ah, ai, ck, cl, cm, cn, co, cp, aj, ak, cq, cr, z, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, A, cH, cI, cJ int64
	var al, am, cK, cL, cM, cN, an, ao, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var ap, cW, cX, aq, cY, cZ, c0, c1, ar, c2, B, as, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, o, C, at, dg, dh, di, dj int64
	var dk, dl int64
	var D, au, dm, dn, do, d, av, aw, h, i, j, k, dp, dq, dr, ds float64
	var E, ax, ay, dt, du, az, aA, dv, dw, dx, dy, aB, p, aC float64
	aD = m.G0
	a = aD - 3152
	m.G0 = a
	if 33030144 <= uint32(a+1104) {
		goto o
	}
	aE = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aE-(a+1104)) < 131073 {
		goto o
	}
	Fn8678(m, a+1104)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	a8 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = a9
	Fn9907(m, a+1072, a+792)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bb
	Fn10157(m, a+1056, a+776, 5512, 4501968)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if 1 < uint64(H+-1) {
		goto B
	}
	D = float64(0)
	au = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.F64_gt(au, D)|base.F64_lt(au, D) == 1 {
		C = G
		p = D
		goto p
	}
q:
	be = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bf
	Fn10157(m, a+1040, a+744, 585360, 4502040)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if bg&4294967167 != 67 {
		goto C
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bk
	Fn10122(m, a+1024, a+696, a+680)
	b = m.M
D:
	br = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bw
	Fn10157(m, a+944, a+664, 444304, 4502112)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = I
	bx = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if by != 1 {
		goto r
	}
	if I != 1 {
		goto r
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	dn = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	f = 1
	d = base.F64_add(dm, dn)
E:
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto F
	}
	K = J
b:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bF
	Fn10157(m, a+944, a+616, 5512, 4502184)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = r
	bG = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bG
	if 1 < uint64(r+-1) {
		goto G
	}
	av = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto d
	}
H:
	cU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cV
	Fn10157(m, a+944, a+584, 585360, 4502544)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ap
	cW = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cW
	if ap != 1 {
		goto s
	}
	cX = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if cX != 1 {
		goto s
	}
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aq
	dv = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	dw = *(*float64)(unsafe.Add(b, uint32(l5)))
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = base.F64_add(dv, dw)
	B = aq
I:
	as = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if as&4294967167 != 67 {
		goto J
	}
	if B&4294967167 != 67 {
		goto e
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c6
	Fn10122(m, a+944, a+504, a+488)
	b = m.M
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c8
t:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = df
	o = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = o
	aB = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if o&-129 != 67 {
		at = o
		aC = aB
		goto K
	}
	C = o
	p = aB
p:
	l = -32
L:
	a6 = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[24])))
	if a6 != base.I32_trunc_sat_f64_u(p) {
		goto M
	}
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[25]))) = 0
M:
	F = l + 4
	if F != 0 {
		l = F
		goto L
	}
	at = C
	aC = p
K:
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = aC
	a7 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a7 == 0 {
		goto N
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dj
	Fn10004(m, l0, a+472, a+456)
	b = m.M
O:
	m.G0 = a + 3152
	return
a:
	return
B:
	if H == 0 {
		goto q
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bd
	aI = Fn10003(m, a+760)
	b = m.M
	if aI == 0 {
		goto q
	}
	C = 195
	p = float64(0)
	goto p
C:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bo
	Fn9559(m, a+944, a+728, a+712)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bq
	goto D
r:
	bz = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bC
	Fn9558(m, a+944, a+648, a+632)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	do = *(*float64)(unsafe.Add(b, uint32(a)+944))
	f = bD
	d = do
	goto E
F:
	K = 9221120237041090560
	goto b
d:
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+1024)) = d
	bJ = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	bK = *(*int64)(unsafe.Add(b, uint32(l8)))
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bJ
	Fn10157(m, a+992, a+440, 3152, 4502256)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = n
	h = *(*float64)(unsafe.Add(b, uint32(a)+992))
	L = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	N = L + -1
	if 3 < uint64(N) {
		goto f
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto P
	}
	O = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(O) {
		goto Q
	}
	P = O
R:
	s = P
u:
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = s
	i = *(*float64)(unsafe.Add(b, uint32(l4)))
	Q = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	R = Q + -1
	if 3 < uint64(R) {
		goto g
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto S
	}
	S = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(S) {
		goto T
	}
	T = S
U:
	t = T
v:
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = t
	U = f + -1
	if 3 < uint64(U) {
		goto h
	}
	switch base.I32_wrap_i64(U) {
	default:
		u = K
	case 1, 2:
		goto h
	case 3:
		goto V
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = u
	j = *(*float64)(unsafe.Add(b, uint32(l6)))
	V = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	W = V + -1
	if 3 < uint64(W) {
		goto i
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	X = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(X) {
		goto X
	}
	Y = X
Y:
	v = Y
x:
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = v
	k = *(*float64)(unsafe.Add(b, uint32(l7)))
	Z = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	aa = Z + -1
	if 3 < uint64(aa) {
		goto j
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ab = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ab) {
		goto aa
	}
	ac = ab
ab:
	w = ac
y:
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = w
	bS = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bX
	Fn9895(m, a+976, a+424, a+408, a+392, 5, a+872)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if f != 1 {
		goto z
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if bY != 1 {
		goto z
	}
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ad
	dp = *(*float64)(unsafe.Add(b, uint32(a)+976))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_add(d, dp)
	x = ad
ac:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	if ae&4294967167 != 67 {
		goto ad
	}
	if x&4294967167 != 67 {
		goto k
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b7
	Fn10122(m, a+944, a+312, a+296)
	b = m.M
ae:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+952))
	ds = *(*float64)(unsafe.Add(b, uint32(a)+944))
	g = cc
	E = ds
af:
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = g
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = E
	cd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ce
	Fn9907(m, a+944, a+280)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = af
	Fn10157(m, a+944, a+264, 5512, 4502328)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = y
	cf = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cf
	if 1 < uint64(y+-1) {
		goto ag
	}
	ax = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto l
	}
ah:
	cF = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cG
	Fn10157(m, a+944, a+232, 56584, 4502472)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = A
	cH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cH
	if 1 < uint64(A+-1) {
		goto ai
	}
	az = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto b
	}
A:
	if g&4294967167 != 67 {
		goto aj
	}
	al = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = am
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = am
	Fn10122(m, a+944, a+168, a+152)
	b = m.M
	cM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cN
	e = a + 992
c:
	cS = *(*int64)(unsafe.Add(b, uint32(e)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cT
	goto b
G:
	if r == 0 {
		goto d
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bI
	aO = Fn10003(m, a+600)
	b = m.M
	if aO != 0 {
		goto H
	}
	goto d
f:
	s = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto u
P:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto f
	}
ak:
	bN = Fn9997(m, h)
	b = m.M
	s = bN
	goto u
Q:
	P = 9221120237041090560
	goto R
g:
	t = Q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto v
S:
	if base.F64_ge(i, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
al:
	bO = Fn9997(m, i)
	b = m.M
	t = bO
	goto v
T:
	T = 9221120237041090560
	goto U
h:
	u = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto w
V:
	if base.F64_ge(d, float64(0))&base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto h
	}
	bP = Fn9997(m, d)
	b = m.M
	u = bP
	goto w
i:
	v = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto x
W:
	if base.F64_ge(j, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
am:
	bQ = Fn9997(m, j)
	b = m.M
	v = bQ
	goto x
X:
	Y = 9221120237041090560
	goto Y
j:
	w = Z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto y
Z:
	if base.F64_ge(k, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
an:
	bR = Fn9997(m, k)
	b = m.M
	w = bR
	goto y
aa:
	ac = 9221120237041090560
	goto ab
z:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b2
	Fn9558(m, a+960, a+376, a+360)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	x = b3
	goto ac
k:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cb
	Fn9559(m, a+944, a+344, a+328)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto ae
ad:
	if ae != 1 {
		goto k
	}
	if x != 1 {
		goto k
	}
	dq = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	dr = *(*float64)(unsafe.Add(b, uint32(a)+960))
	g = 1
	E = base.F64_add(dq, dr)
	goto af
l:
	ci = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cj
	Fn10157(m, a+1008, a+136, 585376, 4502400)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if q < 6 {
		goto m
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dt) == 0) != 0 {
		goto m
	}
	if q|128 == 195 {
		goto m
	}
	ah = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ah
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ai
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ai
	Fn9293(m, a+944, a+120, a+104)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cn
ao:
	aj = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ak
	cq = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cr
	Fn9233(m, a+944, a+88, a+72)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = z
	cs = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cs
	if g&4294967167 != 67 {
		goto ap
	}
	if z&4294967167 != 67 {
		goto n
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cw
	Fn10122(m, a+944, a+24, a+8)
	b = m.M
	cx = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cy
	e = a + 960
	goto c
ag:
	if y == 0 {
		goto l
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ch
	aV = Fn10003(m, a+248)
	b = m.M
	if aV != 0 {
		goto ah
	}
	goto l
m:
	co = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cp
	goto ao
n:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cC
	Fn9559(m, a+944, a+56, a+40)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cE
	e = a + 960
	goto c
ap:
	if g != 1 {
		goto n
	}
	if z != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = 1
	du = *(*float64)(unsafe.Add(b, uint32(a)+976))
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_add(E, du)
	e = a + 960
	goto c
ai:
	if A == 0 {
		goto A
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cJ
	a1 = Fn10003(m, a+216)
	b = m.M
	if a1 != 0 {
		goto b
	}
	goto A
aj:
	an = 4676504427908038656
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ao
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ao
	Fn9559(m, a+944, a+200, a+184)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cR
	e = a + 992
	goto c
s:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c1
	Fn9558(m, a+944, a+568, a+552)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ar
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c2
	B = ar
	goto I
e:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dc
	Fn9559(m, a+944, a+536, a+520)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = de
	goto t
J:
	if as != 1 {
		goto e
	}
	if B != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	dx = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	dy = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_add(dx, dy)
	goto t
N:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dl
	goto O
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bq, b, br, bs, e, D, d, q, bt, E, bu, bv, bw, f, bx, F int32
	var j, by, G, bz, bA, bB, bC, bD, bE, bF, bG, bH, H, k, bI, I int32
	var bJ, bK, bL, bM, J, l, bN, K, bO, bP, bQ, bR, L, n, bS, N int32
	var bT, bU, bV, bW, O, o, bX, P, bY, bZ, b0, b1, b2, b3, Q, p int32
	var b4, R, b5, b6, b7, b8, b9, c, S, T, ca, U, V, cb, W, X int32
	var cc, Y, Z, cd, aa, ab, ce, ac, ad, cf, ae, af, cg, ag, ah, ch int32
	var ai, aj, ci, ak, al, cj, ck, cl, cm, cn, co, cp, am, h, cq, cr int32
	var an, cs, ct, cu, cv, cw, ao, i, cx, cy, ap, cz, cA, cB, cC int32
	var g, cD, cE, aq, cF, cG, cH, ar, as, cI, cJ, cK, cL, cM, cN, at int64
	var cO, cP, cQ, au, av, cR, cS, cT, cU, cV, cW, cX, cY, aw, cZ, c0 int64
	var c1, c2, c3, c4, c5, ax, c6, c7, c8, ay, az, c9, da, db, dc, dd int64
	var de, df, dg, aA, dh, di, dj, aB, aC, dk, dl, dm, dn, do, dp, dq int64
	var dr, aD, ds, dt, du, aE, aF, dv, dw, dx, dy, dz, dA, dB, dC, aG int64
	var dD, dE, dF, aH, aI, dG, dH, dI, dJ, aJ, dK, dL, dM, dN, dO, dP int64
	var dQ, aK, dR, dS, dT, aL, aM, dU, dV, dW, dX, aN, dY, dZ, d0, d1 int64
	var d2, aO, r, d3, aP, aQ, s, d4, aR, aS, t, d5, aT, aU, u, d6 int64
	var aV, aW, v, d7, aX, aY, w, d8, aZ, a0, x, d9, a1, a2, y, ea int64
	var a3, a4, z, eb, a5, ec, ed, a6, A, ee, ef, eg, eh, ei, ej, ek int64
	var B, el, em, a7, en, eo, ep, a8, C, eq, er, a9, es, et, eu, ba int64
	var bb int64
	var ev, bc, ew, bd, ex, be, ey, bf, ez, bg, eA, bh, eB, eC, eD, eE float64
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU float64
	var bi, bj, bk, bl, bm, bn, bo, bp float64
	bq = m.G0
	b = bq - 3744
	m.G0 = b
	if 33030144 <= uint32(b+1696) {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(br-(b+1696)) < 131073 {
		goto b
	}
	Fn8678(m, b+1696)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g
	e = Fn10114(m, l1, 11)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cE
	D = 2
	Fn9120(m, b+1664, D)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	q = d + base.I32_trunc_sat_f64_u(ev)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4607182418800017408
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bt)
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if E != 0 {
		goto c
	}
	bu = Fn10115(m, 475640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bu)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cH
	Fn9394(m, b+1520, b+1104, 2291640, b+1088)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ar
	as = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = as
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ar
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cL
	Fn9304(m, b+1520, b+1072, b+1056, b+1040)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cN
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = Fn10113(m, f+3972, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	bc = base.F64_convert_i32_u(bx)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bc
	F = 2
	Fn9120(m, b+1648, F)
	a = m.M
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	j = d + base.I32_trunc_sat_f64_u(ew)
	by = 1538
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(by)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if G != 0 {
		goto e
	}
	bz = Fn10115(m, 475664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(bz)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = at
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cQ
	Fn9394(m, b+1520, b+1024, 2291712, b+1008)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
f:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = au
	av = 4691895254234693632
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = av
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cU
	Fn9304(m, b+1520, b+992, b+976, b+960)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn10113(m, f+3983, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD == 0 {
		goto g
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cY
	Fn9166(m, b+1680, b+944, 475696, b+928, 4311528, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn10113(m, f+3980, 0)
	a = m.M
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bF)
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	Fn9166(m, b+1520, b+912, 477792, b+896, 4311672, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c3
	bH = Fn10113(m, f+3973, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	bd = base.F64_convert_i32_u(bH)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bd
	H = 2
	Fn9120(m, b+1520, H)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c5
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	k = d + base.I32_trunc_sat_f64_u(ex)
	bI = 1538
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(bI)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if I != 0 {
		goto h
	}
	bJ = Fn10115(m, 477848)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(bJ)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ax
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c8
	Fn9394(m, b+1520, b+880, 2292360, b+864)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
i:
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ay
	az = 4691952566278291456
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = az
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ay
	db = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dc
	Fn9304(m, b+1520, b+848, b+832, b+816)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = de
	bM = Fn10113(m, f+3974, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	be = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = be
	J = 2
	Fn9120(m, b+1520, J)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dg
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	l = d + base.I32_trunc_sat_f64_u(ey)
	bN = 1538
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(bN)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if K != 0 {
		goto j
	}
	bO = Fn10115(m, 477880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(bO)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dj
	Fn9394(m, b+1520, b+800, 2292432, b+784)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
k:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aB
	aC = 4691882472412020736
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aC
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aB
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dn
	Fn9304(m, b+1520, b+768, b+752, b+736)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dp
	bR = Fn10113(m, f+3975, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	bf = base.F64_convert_i32_u(bR)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bf
	L = 2
	Fn9120(m, b+1520, L)
	a = m.M
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dr
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	n = d + base.I32_trunc_sat_f64_u(ez)
	bS = 1538
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(bS)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if N != 0 {
		goto l
	}
	bT = Fn10115(m, 477912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bT)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn9394(m, b+1520, b+720, 2292504, b+704)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
m:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aE
	aF = 4691842340237606912
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aF
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dy
	Fn9304(m, b+1520, b+688, b+672, b+656)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dA
	bW = Fn10113(m, f+3976, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	bg = base.F64_convert_i32_u(bW)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bg
	O = 2
	Fn9120(m, b+1520, O)
	a = m.M
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dC
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	o = d + base.I32_trunc_sat_f64_u(eA)
	bX = 1538
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bX)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if P != 0 {
		goto n
	}
	bY = Fn10115(m, 477944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bY)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aG
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dF
	Fn9394(m, b+1520, b+640, 2292576, b+624)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
o:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aH
	aI = 4691888107409113088
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aI
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dJ
	Fn9304(m, b+1520, b+608, b+592, b+576)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn10113(m, f+3978, e)
	a = m.M
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(b1)
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	Fn9166(m, b+1520, b+560, 477976, b+544, 4318944, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dO
	b3 = Fn10113(m, f+3977, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 6
	bh = base.F64_convert_i32_u(b3)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bh
	Q = 2
	Fn9120(m, b+1520, Q)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dQ
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	p = d + base.I32_trunc_sat_f64_u(eB)
	b4 = 1538
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(b4)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if R != 0 {
		goto p
	}
	b5 = Fn10115(m, 478640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(b5)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aK
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dT
	Fn9394(m, b+1520, b+528, 2292936, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
q:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aL
	aM = 4691966310173638656
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aM
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aL
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dX
	Fn9304(m, b+1520, b+496, b+480, b+464)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn10113(m, f+3982, e)
	a = m.M
	aN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(b8)
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	Fn9166(m, b+1520, b+448, 478672, b+432, 4319808, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	c = d + e
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(S)
	T = d + S
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(T)+2688)))
	eC = *(*float64)(unsafe.Add(a, uint32(T)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aO
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	Fn9881(m, b+1520, b+416, b+400)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = eD
	if uint32(base.I32_wrap_i64(aP)) < 3 {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(U)
	V = d + U
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(V)+2752)))
	eE = *(*float64)(unsafe.Add(a, uint32(V)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aQ
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d4
	Fn9881(m, b+1520, b+384, b+368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = eF
	if uint32(base.I32_wrap_i64(aR)) < 3 {
		goto s
	}
	Fn10056(m, e)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(W)
	X = d + W
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(X)+2800)))
	eG = *(*float64)(unsafe.Add(a, uint32(X)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aS
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d5
	Fn9881(m, b+1520, b+352, b+336)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eH
	if uint32(base.I32_wrap_i64(aT)) < 3 {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(Y)
	Z = d + Y
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+2816)))
	eI = *(*float64)(unsafe.Add(a, uint32(Z)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aU
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d6
	Fn9881(m, b+1520, b+320, b+304)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(aV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = eJ
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(aa)
	ab = d + aa
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+2832)))
	eK = *(*float64)(unsafe.Add(a, uint32(ab)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aW
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d7
	Fn9881(m, b+1520, b+288, b+272)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(aX)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = eL
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto v
	}
	Fn10056(m, e)
	a = m.M
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ac)
	ad = d + ac
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+2784)))
	eM = *(*float64)(unsafe.Add(a, uint32(ad)+2776))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aY
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d8
	Fn9881(m, b+1520, b+256, b+240)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aZ)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = eN
	if uint32(base.I32_wrap_i64(aZ)) < 3 {
		goto w
	}
	Fn10056(m, e)
	a = m.M
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ae)
	af = d + ae
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(af)+2848)))
	eO = *(*float64)(unsafe.Add(a, uint32(af)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d9
	Fn9881(m, b+1520, b+224, b+208)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = eP
	if uint32(base.I32_wrap_i64(a1)) < 3 {
		goto x
	}
	Fn10056(m, e)
	a = m.M
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ag)
	ah = d + ag
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+2864)))
	eQ = *(*float64)(unsafe.Add(a, uint32(ah)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ea
	Fn9881(m, b+1520, b+192, b+176)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = eR
	if uint32(base.I32_wrap_i64(a3)) < 3 {
		goto y
	}
	Fn10056(m, e)
	a = m.M
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ai)
	aj = d + ai
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+2880)))
	eS = *(*float64)(unsafe.Add(a, uint32(aj)+2872))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a4
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	Fn9881(m, b+1520, b+160, b+144)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = eT
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto z
	}
	Fn10056(m, e)
	a = m.M
z:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(ak)
	al = d + ak
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(al)+2864)))
	eU = *(*float64)(unsafe.Add(a, uint32(al)+2856))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = eU
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ee
	Fn9881(m, b+1568, b+128, b+112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eg
	Fn10157(m, b+1552, b+96, 475128, 4319880)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if cl == 0 {
		goto A
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ek
	Fn9166(m, b+1520, b+80, 475128, b+64, 4319952, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = Fn10113(m, f+3984, e)
	a = m.M
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = B
	bi = base.F64_convert_i32_u(cn)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bi
	co = Fn10113(m, f+3985, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	bj = base.F64_convert_i32_u(co)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bj
	cp = Fn10113(m, f+3986, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = B
	bk = base.F64_convert_i32_u(cp)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bk
	am = 3
	Fn9120(m, b+1520, am)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = em
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	h = d + base.I32_trunc_sat_f64_u(bl)
	cq = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cq)
	cr = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(cr)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = bi
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = bj
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = bk
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if an != 0 {
		goto B
	}
	cs = Fn10115(m, 479224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cs)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	en = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	Fn9394(m, b+1520, b+48, 2293008, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
C:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = bl
	if uint32(base.I32_wrap_i64(a8)) < 3 {
		goto D
	}
	Fn10056(m, e)
	a = m.M
D:
	cu = Fn10113(m, f+3994, e)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = C
	bm = base.F64_convert_i32_u(cu)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bm
	cv = Fn10113(m, f+3995, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = C
	bn = base.F64_convert_i32_u(cv)
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = bn
	cw = Fn10113(m, f+3996, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = C
	bo = base.F64_convert_i32_u(cw)
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bo
	ao = 3
	Fn9120(m, b+1520, ao)
	a = m.M
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = er
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	i = d + base.I32_trunc_sat_f64_u(bp)
	cx = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cx)
	cy = 1542
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(cy)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = bm
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = bn
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = bo
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if ap != 0 {
		goto E
	}
	cz = Fn10115(m, 479688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(cz)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	es = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	Fn9394(m, b+1520, b+16, 2293080, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
F:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bp
	if uint32(base.I32_wrap_i64(ba)) < 3 {
		goto G
	}
	Fn10056(m, e)
	a = m.M
G:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	m.G0 = b + 3744
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(E)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(G)
	goto f
A:
	Fn10017(m, 42, 96824)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(K)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(N)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(P)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(R)
	goto q
B:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(an)
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ap)
	goto F
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a4, a, a5, a6, a7, f, c, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, x, y, z, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var A, bK, bL, bM, bN, bO, bP, bQ, bR, bS, B, h, bT, i, r, bU int32
	var C, D, E, bV, bW, bX, bY int32
	var d, bZ, b0, F, b1, G, j, H, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, I, cc, cd, ce, cf, cg, ch, ci, J, K, cj, ck, L, N int64
	var O, cl, cm, P, Q, s, cn, co, cp, cq, R, cr, cs, S, T, ct int64
	var cu, U, V, W, cv, k, cw, cx, cy, cz, cA, cB, X, cC, cD, Y int64
	var Z, cE, cF, aa, cG, cH, cI, cJ, cK, ab, ac, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, ad, ae, cT, cU, cV, cW, cX, cY, cZ, c0, af, ag, l int64
	var c1, c2, c3, c4, ah, ai, c5, c6, aj, c7, c8, c9, da, ak, al, am int64
	var db, dc, an, dd, ao, de, df, dg, dh, di, dj, ap, dk, dl, aq, dm int64
	var dn, do, dp, ar, dq, dr, ds, dt, as, at, au, du, t, av, dv, dw int64
	var aw, ax, ay, n, dx, dy, dz, dA, az, aA, u, v, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, aB, aC, o, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, aD, aE, dT, dU, dV, dW, aF, aG, p, dX, dY, dZ, d0, aH, aI int64
	var aJ, aK, d1, d2, d3, d4, aL, aM, d5, d6, aN, aO, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, aP, aQ, ej, ek, aR int64
	var el, e, em, en, eo, aS, aT, w, aU, aV, q, g, ep, eq, er, aW float64
	var aX, es, et, eu, ev, aY, aZ, a0, a1, a2, a3, ew, ex, ey, ez, eA float64
	var eB, eC, eD, eE float64
	a4 = m.G0
	a = a4 - 4176
	m.G0 = a
	if 33030144 <= uint32(a+2112) {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a5-(a+2112)) < 131073 {
		goto e
	}
	Fn8678(m, a+2112)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = d
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b0
	Fn10157(m, a+2080, a+1360, 368, 6102240)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = F
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = b1
	if base.I32_wrap_i64(F) != 7 {
		goto s
	}
	el = *(*float64)(unsafe.Add(b, uint32(a)+2096))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto f
	}
s:
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = e
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	c = f + l1
	G = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	em = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = em
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = G
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = j
	en = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = en
	H = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = G
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = j
	b3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b3
	Fn9876(m, a+2016, a+1344, a+1328, a+1312, a+1296)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = b7
	Fn10157(m, a+2000, a+1280, 593888, 6102312)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cb
	Fn9900(m, a+2064, a+1264, a+1248)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = I
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cc
	if base.I32_wrap_i64(I) != 0 {
		goto t
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+2080))
	if base.I32_trunc_sat_f64_u(eo) == 0 {
		goto u
	}
t:
	bb = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bb == 0 {
		goto v
	}
	cd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cg
	Fn9166(m, a+2048, a+1232, 368, a+1216, 6102384, 1)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(b, uint32(l0))) = aR
	m.G0 = a + 4176
	return
a:
	return
w:
	Fn10017(m, 42, 96824)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = a + 1488
	y = a + 1456
	z = a + 1616
	g = q
x:
	U = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = U
	ep = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = ep
	V = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = V
	eq = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = eq
	W = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[41]))))
	er = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = er
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = U
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = k
	cw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = W
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cz
	Fn9933(m, a+1968, a+1088, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if bm != 6 {
		goto y
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cB
	Fn8778(m, a+1696, a+928)
	b = m.M
	X = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	if 1 < uint64(X+-1) {
		goto z
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto g
	}
h:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ad
	cT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	cU = *(*int64)(unsafe.Add(b, uint32(l2)))
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cT
	Fn9870(m, a+4160, a+816, a+800, a+784)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = cY
A:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c0
B:
	bt = *(*int32)(unsafe.Add(b, uint32(a)+1960))
	if bt != 7 {
		goto c
	}
	et = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	if base.I32_trunc_sat_f64_u(et) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = e
	af = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = af
	eu = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = eu
	ag = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ag
	ev = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = ev
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = af
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = l
	c2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ag
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c4
	Fn9876(m, a+4160, a+768, a+752, a+736, a+720)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ah
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c6
	Fn9886(m, a+1664, a+704, a+688)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if 1 < uint64(aj+-1) {
		goto C
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto c
	}
i:
	aw = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aw
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = e
	ax = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ax
	ex = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = ex
	ay = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ay
	ey = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = ey
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ax
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = n
	dy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ay
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dA
	Fn9876(m, a+4160, a+528, a+512, a+496, a+480)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = az
	Fn10157(m, a+4160, a+464, 674048, 6102960)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = u
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dE
	Fn9870(m, a+4160, a+448, a+432, a+416)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dG
	Fn5526(m, a+1872, l1, a+400)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if bJ == 0 {
		goto w
	}
	dH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dK
	A = 368
	Fn9166(m, a+4160, a+384, A, a+A, 6103032, 1)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = e
	aB = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aB
	ez = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = ez
	aC = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[36]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aC
	eA = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = eA
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aB
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	dM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aC
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dO
	Fn9876(m, a+4160, a+352, a+336, a+320, a+304)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dS
	Fn10157(m, a+4160, a+288, 593888, 6103104)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aE
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dU
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aD
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dW
	Fn9901(m, a+4160, a+272, a+256, a+240)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = e
	aF = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aF
	eB = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = eB
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aG
	eC = *(*float64)(unsafe.Add(b, uint32(c)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = eC
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aF
	dX = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dX
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dZ
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aG
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d0
	Fn9876(m, a+4160, a+224, a+208, a+192, a+176)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aI
	aJ = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aH
	Fn9940(m, a+4160, a+160, a+144)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d4
	Fn10157(m, a+4160, a+128, 3152, 6103176)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aL
	d5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d6
	Fn10157(m, a+4160, a+112, 593888, 6103248)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aO
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aN
	Fn9901(m, a+4160, a+96, a+80, a+64)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	B = 0
	eD = *(*float64)(unsafe.Add(b, uint32(l2)))
	eb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if eb == 7 {
		goto D
	}
	h = B
E:
	if h == 0 {
		i = B
		goto F
	}
	bT = int32(*(*uint16)(unsafe.Add(b, uint32(f+h)+6)))
	i = bT
F:
	if i == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(b, uint32(f+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(r)>>16) != i {
		goto j
	}
	bU = *(*int32)(unsafe.Add(b, uint32(f+h)+12))
	C = f + bU
	D = r & 65535
	E = D << 3
	ec = int64(*(*uint8)(unsafe.Add(b, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ec
	eE = *(*float64)(unsafe.Add(b, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = eE
k:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ei
	Fn10157(m, a+4160, a+32, 3152, 6103392)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aQ
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ek
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aP
	Fn9887(m, a+4160, a+16, a)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto f
l:
	q = float64(1)
	goto b
d:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = co
	Fn10157(m, a+2048, a+1136, 3152, 6102600)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cq
	Fn5528(m, a+1776, a+1120)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if 1 < uint64(R+-1) {
		goto G
	}
	w = float64(0)
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	if base.F64_gt(aU, w)|base.F64_lt(aU, w) == 1 {
		goto m
	}
	q = w
	goto b
v:
	Fn10017(m, 42, 96824)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ci
	Fn10157(m, a+4160, a+1200, 3152, 6102456)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = J
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ck
	Fn10157(m, a+4160, a+1184, 3152, 6102528)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = L
	Fn5527(m, a+1840, a+1168)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(O+-1) {
		goto H
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto d
	}
I:
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = 4693148972368265216
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = s
	Fn10143(m, a+1984, 3, a+1792)
	b = m.M
	goto l
H:
	if O == 0 {
		goto d
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cm
	bg = Fn10003(m, a+1152)
	b = m.M
	if bg == 0 {
		goto d
	}
	goto I
m:
	S = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = S
	T = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = 4695925101789446144
	Fn10143(m, a+4160, 3, a+1728)
	b = m.M
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = cu
	goto l
G:
	aV = float64(0)
	if R == 0 {
		q = aV
		goto b
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cs
	bk = Fn10003(m, a+1104)
	b = m.M
	if bk == 0 {
		q = aV
		goto b
	}
	goto m
y:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ab
	Fn10157(m, a+1888, a+1008, 96720, 6323136)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	cQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cP
	Fn9876(m, a+1952, a+992, a+976, a+960, a+944)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto B
g:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = Y
	Fn10157(m, a+4160, a+896, 96720, 6102672)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = es
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cF
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aa
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cK
	Fn9876(m, a+1936, a+880, a+864, a+848, a+832)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto A
z:
	if X == 0 {
		goto h
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cD
	bn = Fn10003(m, a+912)
	b = m.M
	if bn == 0 {
		goto h
	}
	goto g
c:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = da
	Fn10157(m, a+4160, a+656, 3152, 6102744)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ak
	Fn5527(m, a+1648, a+640)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if 1 < uint64(am+-1) {
		goto J
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto n
	}
o:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dh
	Fn10157(m, a+1920, a+608, 3152, 6102816)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dj
	Fn5528(m, a+1584, a+592)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if 1 < uint64(ap+-1) {
		goto K
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto p
	}
q:
	do = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dp
	Fn10157(m, a+4160, a+560, 3152, 6102888)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = ew
	if ar&4294967167 != 67 {
		goto L
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dr
M:
	as = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1888)) = g
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = au
	*(*int64)(unsafe.Add(b, uint32(y))) = as
	*(*int64)(unsafe.Add(b, uint32(y)+8)) = at
	du = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(x))) = du
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = au
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = t
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = 4664559333583880192
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = av
	Fn10143(m, a+4160, 5, a+1440)
	b = m.M
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dw
r:
	g = base.F64_add(g, float64(1))
	goto x
C:
	if aj == 0 {
		goto i
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c8
	bw = Fn10003(m, a+672)
	b = m.M
	if bw == 0 {
		goto i
	}
	goto c
n:
	an = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = an
	*(*float64)(unsafe.Add(b, uint32(a)+1920)) = g
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(z))) = dd
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4693148972368265216
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = 0
	Fn10143(m, a+4160, 3, a+1600)
	b = m.M
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = df
	goto r
J:
	if am == 0 {
		goto o
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dc
	bz = Fn10003(m, a+624)
	b = m.M
	if bz == 0 {
		goto o
	}
	goto n
p:
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = 4695925101789446144
	Fn10143(m, a+4160, 3, a+1536)
	b = m.M
	dm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dn
	goto r
K:
	if ap == 0 {
		goto q
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dl
	bC = Fn10003(m, a+576)
	b = m.M
	if bC == 0 {
		goto q
	}
	goto p
L:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dt
	Fn9072(m, a+1520, a+544)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto M
D:
	h = base.I32_trunc_sat_f64_u(eD)
	goto E
j:
	ed = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ee
	Fn9162(m, a+4160, a+48, 261248, 6103320)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a0, a, a1, a2, a3, r, a4, a5, a6, a7, a8, e, d, x, y, g int32
	var z, a9, s, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, h int32
	var bm, A, B, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, C, bE, D, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, E, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var c, b0, b1, F, G, b2, b3, b4, b5, H, I, b6, b7, J, f, K int64
	var L, b8, b9, ca, cb, N, cc, cd, ce, O, cf, cg, ch, ci, cj, i int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, P, cu, cv, cw, cx, Q int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, R, cH, cI, cJ, cK, cL, j int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, t, cU, cV, S, T, U, V, cW int64
	var cX, cY, cZ, k, c0, c1, c2, c3, c4, c5, c6, W, c7, c8, X, Y int64
	var u, v, c9, da, db, dc, Z, aa, ab, ac, dd, de, df, dg, l, dh int64
	var di, dj, dk, dl, ad, dm, dn, do, ae, af, n, dp, dq, dr, ds, dt int64
	var du, ag, ah, o, dv, dw, w, ai, aj, ak, al, dx, dy, dz, dA, p int64
	var dB, dC, dD, dE, dF, dG, dH, dI, am, dJ, dK, an, ao, ap, aq, dL int64
	var dM, dN, dO, ar, as, at, au, dP, dQ, dR, dS, q, dT, dU, dV, dW int64
	var dX, dY, av, aw, ax, ay, az, aA, dZ, d0, aB, d1, d2, aC, d3, d4 int64
	var d5, d6, aD, d7, d8, aE, aF, aG, aH, aI, aJ, d9, ea, aK, aL, aM int64
	var aN, eb, ec, ed, ee, ef, eg, aO, eh, ei, aP, ej, ek int64
	var el, em, aQ, en, aR, aS, eo, ep, eq, aT, er, es, aU, aV, et, eu float64
	var ev, aW, aX, ew, aY, aZ float64
	a0 = m.G0
	a = a0 - 4368
	m.G0 = a
	if 33030144 <= uint32(a+2320) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a1-(a+2320)) < 131073 {
		goto h
	}
	Fn8678(m, a+2320)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = b1
	a3 = Fn10129(m, a+1552, 125352, 3)
	b = m.M
	if a3 != 0 {
		goto x
	}
	r = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if r < 6 {
		goto b
	}
	el = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(el) == 0) != 0 {
		goto b
	}
	if r|128 == 195 {
		goto b
	}
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = F
	G = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = G
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = F
	Fn9293(m, a+2304, a+128, a+112)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
y:
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = H
	I = 4692884539821785088
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = H
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b7
	Fn9233(m, a+2288, a+96, a+80)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = J
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = f
	K = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = f
	L = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b9
	Fn9118(m, a+1904, a+64, a+48, a+32, a+16)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a))) = cb
	Fn10015(m, a)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	N = 37
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(l1)
	a8 = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	d = e + l1
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(x)
	y = e + x
	cc = int64(*(*uint8)(unsafe.Add(b, uint32(y)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cc
	em = *(*float64)(unsafe.Add(b, uint32(y)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = em
	aQ = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = aQ
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = base.I64_extend_i32_u(g)
	if g == a8 {
		goto i
	}
	z = base.I32_trunc_sat_f64_u(aQ)
	if g != 7 {
		goto z
	}
	if z == 0 {
		goto i
	}
z:
	a9 = 0
	s = *(*int32)(unsafe.Add(b, _consts[4]))
	ba = Fn10113(m, s+4824, a9)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(ba)
	if g == 81 {
		goto A
	}
	if g != 72 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(b, uint32(e+z)+12))
	if bb == 0 {
		goto C
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ce
	Fn10157(m, a+1840, a+1392, 97256, 4477200)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = en
	O = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = O
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cj
	Fn9870(m, a+2208, a+1376, a+1360, a+1344)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
D:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cr
j:
	t = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = t
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cU
	if t == 0 {
		goto k
	}
	if t != 7 {
		goto E
	}
	eq = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	if base.I32_trunc_sat_f64_u(eq) == 0 {
		goto k
	}
E:
	aT = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = aT
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = base.I64_extend_i32_u(h)
	bm = *(*int32)(unsafe.Add(b, uint32(d)))
	A = e + bm
	cV = int64(*(*uint8)(unsafe.Add(b, uint32(A)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cV
	er = *(*float64)(unsafe.Add(b, uint32(A)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = er
	if h == 0 {
		goto l
	}
	B = base.I32_trunc_sat_f64_u(aT)
	if h != 7 {
		goto F
	}
	if B == 0 {
		goto l
	}
F:
	bn = Fn10113(m, s+4825, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2160)) = base.F64_convert_i32_u(bn)
	if h == 81 {
		goto G
	}
	if h != 72 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(b, uint32(e+B)+12))
	if bo == 0 {
		goto I
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	Fn10157(m, a+2112, a+1072, 97256, 4477344)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cZ
	Fn9870(m, a+1840, a+1056, a+1040, a+1024)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
J:
	es = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c4
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = es
m:
	eu = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = eu
	ad = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ad
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ad
	do = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = do
	Fn9891(m, a+1840, a+896, a+880)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = af
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = n
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ae
	Fn9870(m, a+2096, a+864, a+848, a+832)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = du
	Fn9891(m, a+1840, a+816, a+800)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ah
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = o
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ag
	Fn9870(m, a+2064, a+784, a+768, a+752)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	if w == 0 {
		goto n
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+2064))
	C = base.I32_trunc_sat_f64_u(ev)
	if w != 7 {
		goto K
	}
	if C == 0 {
		goto n
	}
K:
	bE = Fn10113(m, s+4826, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(bE)
	D = base.I32_wrap_i64(w)
	if D == 81 {
		goto L
	}
	if D != 72 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(b, uint32(e+C)+12))
	if bF == 0 {
		goto N
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ai
	Fn10157(m, a+2000, a+592, 97256, 4477488)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ak
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dA
	Fn9870(m, l0, a+576, a+560, a+544)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
O:
	dF = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dG
o:
	E = *(*int32)(unsafe.Add(b, uint32(a)+2040))
	if E == 81 {
		goto P
	}
	if E != 72 {
		goto Q
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+2032))
	bQ = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ew))+12))
	if bQ == 0 {
		goto R
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = av
	Fn10157(m, a+1984, a+288, 97264, 4477632)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = az
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = d0
	Fn9870(m, a+2016, a+272, a+256, a+240)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
S:
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(l0))) = d4
p:
	m.G0 = a + 4368
	return
b:
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = b5
	goto y
q:
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cT
	goto j
c:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = j
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = j
	Fn9106(m, a+1840, a+1440, a+1424, a+1408)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cR
	goto q
i:
	Fn10017(m, 42, 97192)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cG
	Fn10157(m, a+1840, a+1280, 97256, 6253728)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = ep
	R = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = R
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cL
	Fn9870(m, a+2224, a+1264, a+1248, a+1232)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto j
A:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ct
	Fn8778(m, a+1808, a+1536)
	b = m.M
	P = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	if 1 < uint64(P+-1) {
		goto T
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto r
	}
	goto c
C:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = i
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	Fn8733(m, a+1840, a+1328, a+1312, a+1296)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cp
	goto D
r:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cx
	Fn10157(m, a+1840, a+1504, 97256, 4477272)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = eo
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = Q
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cC
	Fn9870(m, a+1840, a+1488, a+1472, a+1456)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cE
	goto q
T:
	if P == 0 {
		goto c
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cv
	bf = Fn10003(m, a+1520)
	b = m.M
	if bf == 0 {
		goto c
	}
	goto r
s:
	et = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dl
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = et
	goto m
d:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = l
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = l
	Fn9106(m, a+1840, a+1120, a+1104, a+1088)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto s
l:
	Fn10017(m, 42, 97192)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 97192)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Z
	Fn10157(m, a+2080, a+960, 97256, 6253800)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ab
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dg
	Fn9870(m, a+2144, a+944, a+928, a+912)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto m
G:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c6
	Fn8778(m, a+1760, a+1216)
	b = m.M
	W = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	if 1 < uint64(W+-1) {
		goto U
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto t
	}
	goto d
I:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = k
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = k
	Fn8733(m, a+1840, a+1008, a+992, a+976)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto J
t:
	X = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = X
	Fn10157(m, a+1840, a+1184, 97256, 4477416)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = u
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dc
	Fn9870(m, a+1840, a+1168, a+1152, a+1136)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto s
U:
	if W == 0 {
		goto d
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c8
	bs = Fn10003(m, a+1200)
	b = m.M
	if bs == 0 {
		goto d
	}
	goto t
u:
	dX = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = dY
	goto o
e:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = q
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dW
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = q
	Fn9106(m, l0, a+640, a+624, a+608)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto u
n:
	Fn10017(m, 42, 97192)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ar
	Fn10157(m, a+1968, a+480, 97256, 6253872)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = at
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dS
	Fn9870(m, a+2032, a+464, a+448, a+432)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto o
L:
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dI
	Fn8778(m, a+1680, a+736)
	b = m.M
	am = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	if 1 < uint64(am+-1) {
		goto V
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1680))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto v
	}
	goto e
N:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = p
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = p
	Fn8733(m, l0, a+528, a+512, a+496)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto O
v:
	an = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = an
	Fn10157(m, a+2000, a+704, 97256, 4477560)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ap
	dL = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dO
	Fn9870(m, l0, a+688, a+672, a+656)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto u
V:
	if am == 0 {
		goto e
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dK
	bJ = Fn10003(m, a+720)
	b = m.M
	if bJ == 0 {
		goto e
	}
	goto v
w:
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ek
	goto p
f:
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aO
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ei
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aO
	Fn9179(m, a+2016, a+320, a+304)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto w
Q:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aK
	Fn10157(m, a+1952, a+192, 97264, 6253944)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aN
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ee
	Fn9870(m, a+1840, a+176, a+160, a+144)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eg
	goto p
P:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d6
	Fn8778(m, a+1616, a+416)
	b = m.M
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(aD+-1) {
		goto W
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto g
	}
	goto f
R:
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aB
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d2
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aB
	Fn9192(m, a+2016, a+224, a+208)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto S
g:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aE
	Fn10157(m, a+1984, a+384, 97264, 4477704)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aG
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aI
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ea
	Fn9870(m, a+2016, a+368, a+352, a+336)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto w
W:
	if aD == 0 {
		goto f
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d8
	bU = Fn10003(m, a+400)
	b = m.M
	if bU == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bc, a, bd, be, bf, bg, bh, bi, bj, bk, d, f, bl, bm, bn, bo int32
	var bp, Q, g, R, z, bq, br, bs, S, bt, bu, bv, bw, bx, by, A int32
	var T, bz, U, v, bA, bB, bC, V, w, W, X, B, bD, bE, p, Y int32
	var Z, bF, bG, bH, aa, ab, ac, ad, ae, bI, af, ag, bJ, C, bK, ah int32
	var ai, h, D, bL, bM, bN, aj, bO, bP, bQ, bR, bS, bT, ak, bU, bV int32
	var bW, bX, al, E, bY, am, i, an, F, bZ, b0, b1, b2, b3, b4, ao int32
	var x, ap, aq, G, b5, b6, q, ar, as, b7, b8, b9, at, au, av, aw int32
	var ax, ca, ay, az, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co int32
	var c, cp, cq, cr, cs, aA, ct, aB, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, aC, cD, cE, aD, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, o, j, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, aE, aF, H, aG, aH, c5, c6, c7, c8, c9, da, aI, aJ, db, aK int64
	var dc, dd, de, df, dg, aL, I, J, aM, aN, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, K, dM, dN, dO, dP, dQ, dR int64
	var dS, aO, k, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, aP, aQ, eb, aR, ec, ed, ee, ef, eg, L, eh int64
	var ei, ej, ek, aS, aT, el, aU, N, em, en, eo, ep, eq, er, es, et int64
	var aV, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, aW, e4, aX, e5, e6, aY, aZ, e7, e8, e9, fa int64
	var fb, fc, fd, fe, a0, a1, y, ff, fg, fh, fi, fj, fk, a2, a3, fl int64
	var fm, fn, fo, fp, fq, a4, a5, fr, fs, a6 int64
	var ft, fu, fv, fw, fx, fy, r, fz, fA, fB, s, fC, fD, l, t, fE float64
	var fF, a7, O, a8, fG, u, e, fH, fI, a9, fJ, fK, fL, fM, n, fN float64
	var fO, ba, P, bb, fP, fQ float64
	_ = bl
	bc = m.G0
	a = bc - 5552
	m.G0 = a
	if 33030144 <= uint32(a+1456) {
		goto m
	}
	bd = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bd-(a+1456)) < 131073 {
		goto m
	}
	Fn8678(m, a+1456)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
m:
	c = 0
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
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cs
	Fn7478(m, a+1440, a, a+1072, a+1056)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aA
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ct
	if base.I32_wrap_i64(aA) != 0 {
		goto E
	}
	ft = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto d
	}
E:
	if 33030144 <= uint32(a+3504) {
		goto n
	}
	bg = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bg-(a+3504)) < 131073 {
		goto n
	}
	Fn8678(m, a+3504)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	aB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aB == 0 {
		goto o
	}
	if aB != 7 {
		goto F
	}
	fu = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto o
	}
F:
	cu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cv
	Fn10157(m, a+1424, a+1040, 128576, 3768144)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cz
	Fn10157(m, a+1376, a+1024, 439816, 3768216)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if cC != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	fv = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_add(fv, float64(1))
H:
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	f = *(*int32)(unsafe.Add(b, uint32(a)+1416))
	bl = base.B2i32(f != 72)
I:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cG
	if f != 72 {
		goto J
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	fw = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	bm = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fw))))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(bm)
K:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if cL != 1 {
		goto p
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	if cM != 1 {
		goto p
	}
	fx = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	fy = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.F64_lt(fx, fy) != 0 {
		goto q
	}
L:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a1
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = y
	ff = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a1
	fh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fi
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = y
	Fn9873(m, a+3504, a+928, a+912, a+896)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if f != 72 {
		goto M
	}
	fQ = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	cj = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(fQ))+12))
	if cj == 0 {
		goto N
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fk
	Fn10157(m, a+3504, a+832, 212544, 3768288)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a2
	fl = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fm
	Fn9881(m, a+3504, a+816, a+800)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a6
	*(*int64)(unsafe.Add(b, uint32(l0))) = a6
	m.G0 = a + 5552
	return
a:
	return
o:
	Fn10017(m, 42, 96968)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cE
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = aC
	Fn9558(m, a+1360, a+1008, a+992)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto H
O:
	Fn10017(m, 42, 96824)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cI
	Fn9872(m, a+3504, a+976)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cK
	goto K
q:
	o = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if f != 72 {
		goto P
	}
	if o != 1 {
		goto e
	}
	r = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_u(r)
Q:
	if 2147483646 < uint32(g) {
		goto s
	}
	if base.F64_ne(r, base.F64_convert_i32_u(g)) != 0 {
		goto s
	}
	fz = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	R = base.I32_trunc_sat_f64_u(fz)
	z = d + R
	bq = *(*int32)(unsafe.Add(b, uint32(z)))
	if uint32(bq) <= uint32(g) {
		goto f
	}
	br = *(*int32)(unsafe.Add(b, uint32(z)+8))
	if uint32(br) <= uint32(g) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(b, uint32(z)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bs+g<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = j
g:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aJ
	db = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = db
	if base.I32_wrap_i64(aJ) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(R)
	aK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aK
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dc
	Fn9424(m, a+1328, a+624, g)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
S:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = de
t:
	df = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = dg
	aL = 1
	I = aL
	A = a + 1360
	J = aL
u:
	fA = *(*float64)(unsafe.Add(b, uint32(A)))
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_add(fA, float64(-1))
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aM
	aN = I
	T = base.B2i32(J == aM)
T:
	if f == 72 {
		goto U
	}
	if f == 81 {
		goto V
	}
	if f != 0 {
		goto W
	}
	Fn10017(m, 42, 96824)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cQ
	bo = Fn10149(m, a+960, a+944)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != -1 {
		goto L
	}
	goto q
f:
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aI
	goto g
e:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c4
	Fn9878(m, a+3504, a+736, a+720)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aE
	H = o & 4294967295
	if H != 4 {
		goto X
	}
	aG = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aG
	aH = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aH
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aH
	Fn9070(m, a+3504, 1, a+688, a+672)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c8
	aN = o
	T = 0
	goto T
P:
	if f&-129 != 67 {
		goto e
	}
	if o != 1 {
		goto e
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cY
	Fn9060(m, a+3504, a+768, a+752)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c0
	goto t
r:
	if base.F64_gt(r, float64(0)) != 0 {
		goto Y
	}
	Q = 0
Z:
	g = Q
	goto Q
Y:
	Q = -1
	goto Z
s:
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cU
	Fn9878(m, a+1344, a+656, a+640)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto t
R:
	if j&4398046511104 != 0 {
		S = a + 3504
		*(*int64)(unsafe.Add(b, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
X:
	if o == 1 {
		I = 1
		A = a + 1360
		J = H
		goto u
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = da
	Fn9067(m, a+3504, a+704)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	I = o
	A = a + 3504
	J = H
	goto u
h:
	K = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if K == 0 {
		goto v
	}
	dM = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1320)))
	fG = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	C = base.I32_trunc_sat_f64_u(fG)
	if K != 7 {
		goto aa
	}
	if C == 0 {
		goto v
	}
aa:
	if dM != 1 {
		goto ab
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dO
ac:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	ah = base.I32_wrap_i64(K)
	if ah != 72 {
		goto ad
	}
	if aO != 1 {
		goto i
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.F64_gt(u, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto w
	}
	h = base.I32_trunc_sat_f64_u(u)
ae:
	if 2147483646 < uint32(h) {
		goto x
	}
	if base.F64_ne(u, base.F64_convert_i32_u(h)) != 0 {
		goto x
	}
	D = d + C
	bL = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bL) <= uint32(h) {
		goto j
	}
	bM = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bM) <= uint32(h) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(b, uint32(D)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bN+h<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto af
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = k
k:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aQ
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eb
	if base.I32_wrap_i64(aQ) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = base.F64_convert_i32_u(C)
	aR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aR
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ec
	Fn9424(m, a+1280, a+352, h)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
ag:
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ee
l:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eg
	Fn9067(m, a+3504, a+336)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = L
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ej
	ek = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1352)))
	e = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	fH = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	ak = base.I32_wrap_i64(L)
	if ak != 4 {
		goto ah
	}
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aS
	aT = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aS
	Fn9085(m, a+1264, a+320)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	N = el
ai:
	if ak == 4 {
		goto aj
	}
	if N&4294967295 != 4 {
		goto ak
	}
aj:
	em = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ep
	Fn9070(m, a+1248, 1, a+272, a+256)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
al:
	aV = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1288)))
	if ek != 1 {
		goto am
	}
	E = base.I32_wrap_i64(aV)
	if E == 72 {
		goto an
	}
	if E == 81 {
		goto ao
	}
	if E != 0 {
		goto ap
	}
	Fn10017(m, 42, 96824)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dJ
	Fn9292(m, a+3504, a+512, a+496, a+480)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dL
	goto h
V:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if dt != 1 {
		goto aq
	}
	fC = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	l = fC
ar:
	t = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto y
	}
	w = base.I32_trunc_sat_f64_u(t)
as:
	if base.F64_ne(t, base.F64_convert_i32_u(w)) != 0 {
		goto z
	}
	fE = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	W = d + base.I32_trunc_sat_f64_u(fE)
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	if X != -1 {
		ae = X
		goto at
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dz
	B = a + 592
	bD = 0
	bE = m.G0
	p = bE - 16
	m.G0 = p
	Y = *(*int32)(unsafe.Add(b, _consts[1]))
	fF = *(*float64)(unsafe.Add(b, uint32(B)))
	Z = Y + base.I32_trunc_sat_f64_u(fF)
	bF = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	bG = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	bH = *(*int32)(unsafe.Add(b, uint32(bF-bG+Y)))
	if bH&2147483647 == 2147483646 {
		ad = bD
		goto au
	}
	dA = *(*int64)(unsafe.Add(b, uint32(B)+8))
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(B)))
	*(*int64)(unsafe.Add(b, uint32(p))) = dB
	aa = Fn9061(m, p)
	b = m.M
	ab = 0
	if ab < aa {
		goto av
	}
	ac = ab
aw:
	ad = ac
au:
	m.G0 = p + 16
	ae = ad
at:
	if uint32(ae) <= uint32(w) {
		goto z
	}
	bI = *(*int32)(unsafe.Add(b, uint32(W)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ay:
	*(*uint8)(unsafe.Add(b, uint32(d+bI+w)+4)) = uint8(ag)
z:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dD
	goto h
U:
	fB = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	s = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto A
	}
	v = base.I32_trunc_sat_f64_u(s)
az:
	if 2147483646 < uint32(v) {
		goto B
	}
	if base.F64_ne(s, base.F64_convert_i32_u(v)) != 0 {
		goto B
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = di
	Fn10112(m, base.I32_trunc_sat_f64_u(fB), v, a+528)
	b = m.M
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dk
aA:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ds
	goto h
A:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aB
	}
	U = 0
aC:
	v = U
	goto az
aB:
	U = -1
	goto aC
B:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dq
	Fn9292(m, a+1296, a+576, a+560, a+544)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto aA
aq:
	bB = *(*int32)(unsafe.Add(b, uint32(a)+1320))
	if bB != 1 {
		goto aD
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = dv
aE:
	fD = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	l = fD
	goto ar
aD:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dx
	Fn9062(m, a+3504, a+608)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto aE
y:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aF
	}
	V = 0
aG:
	w = V
	goto as
aF:
	V = -1
	goto aG
av:
	ac = aa
	goto aw
ax:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		af = 0
		goto aH
	}
	a7 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a7)), l)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aI
	}
	a8 = O
aJ:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
aH:
	ag = af
	goto ay
aI:
	a8 = base.F64_add(O, a7)
	goto aJ
j:
	aP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aP
	goto k
v:
	Fn10017(m, 42, 440040)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dQ
	Fn9074(m, a+3504, a+464)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = dS
	goto ac
i:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = d8
	Fn9878(m, a+3504, a+416, a+400)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ea
	goto l
ad:
	if ah&-129 != 67 {
		goto i
	}
	if aO != 1 {
		goto i
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = d2
	Fn9060(m, a+3504, a+448, a+432)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = d4
	goto l
w:
	if base.F64_gt(u, float64(0)) != 0 {
		goto aK
	}
	ai = 0
aL:
	h = ai
	goto ae
aK:
	ai = -1
	goto aL
x:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dW
	Fn9878(m, a+3504, a+384, a+368)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = dY
	goto l
af:
	if k&4398046511104 != 0 {
		aj = a + 3504
		*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
ah:
	aU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = 4607182418800017408
	N = aU
	goto ai
ak:
	if L == 1 {
		a9 = fH
		goto aM
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = er
	Fn9067(m, a+3504, a+304)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	fI = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	a9 = fI
aM:
	if N == 1 {
		al = a + 1264
		goto aN
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = et
	Fn9067(m, a+1136, a+288)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	al = a + 1136
aN:
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = 1
	fJ = *(*float64)(unsafe.Add(b, uint32(al)))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_sub(a9, fJ)
	goto al
b:
	if T != 0 {
		aX = aN
		goto aO
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e3
	Fn9067(m, a+3504, a+48)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aW
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = e4
	aX = aW & 4294967295
aO:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = e6
	if base.I32_wrap_i64(aX) != 4 {
		goto aP
	}
	aY = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aZ
	Fn9085(m, a+1120, a+32)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a))) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fa
	Fn9070(m, a+3504, 0, a+16, a)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fc
aQ:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fe
	goto I
am:
	if aV == 0 {
		goto O
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eZ
	Fn9292(m, a+3504, a+240, a+224, a+208)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = e1
	goto b
ap:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eT
	Fn9292(m, a+3504, a+96, a+80, a+64)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
ao:
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if eF != 1 {
		goto aR
	}
	fL = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	n = fL
aS:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto C
	}
	x = base.I32_trunc_sat_f64_u(e)
aT:
	if base.F64_ne(e, base.F64_convert_i32_u(x)) != 0 {
		goto b
	}
	fN = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	ap = d + base.I32_trunc_sat_f64_u(fN)
	aq = *(*int32)(unsafe.Add(b, uint32(ap)))
	if aq != -1 {
		ax = aq
		goto aU
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eL
	G = a + 176
	b5 = 0
	b6 = m.G0
	q = b6 - 16
	m.G0 = q
	ar = *(*int32)(unsafe.Add(b, _consts[1]))
	fO = *(*float64)(unsafe.Add(b, uint32(G)))
	as = ar + base.I32_trunc_sat_f64_u(fO)
	b7 = *(*int32)(unsafe.Add(b, uint32(as)+4))
	b8 = *(*int32)(unsafe.Add(b, uint32(as)+8))
	b9 = *(*int32)(unsafe.Add(b, uint32(b7-b8+ar)))
	if b9&2147483647 == 2147483646 {
		aw = b5
		goto aV
	}
	eM = *(*int64)(unsafe.Add(b, uint32(G)+8))
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(G)))
	*(*int64)(unsafe.Add(b, uint32(q))) = eN
	at = Fn9061(m, q)
	b = m.M
	au = 0
	if au < at {
		goto aW
	}
	av = au
aX:
	aw = av
aV:
	m.G0 = q + 16
	ax = aw
aU:
	if uint32(ax) <= uint32(x) {
		goto b
	}
	ca = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aY
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aZ:
	*(*uint8)(unsafe.Add(b, uint32(d+ca+x)+4)) = uint8(az)
	goto b
an:
	fK = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto D
	}
	i = base.I32_trunc_sat_f64_u(e)
a0:
	if 2147483646 < uint32(i) {
		goto c
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto c
	}
	an = base.I32_trunc_sat_f64_u(fK)
	F = d + an
	bZ = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(bZ) <= uint32(i) {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(b0) <= uint32(i) {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(F)+4))
	eu = *(*int64)(unsafe.Add(b, uint32(d+b1+i<<3)))
	if eu == 0 {
		goto c
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ew
	Fn10112(m, an, i, a+160)
	b = m.M
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ey
	goto b
D:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a1
	}
	am = 0
a2:
	i = am
	goto a0
a1:
	am = -1
	goto a2
c:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eE
	Fn9292(m, a+1232, a+144, a+128, a+112)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
aR:
	b3 = *(*int32)(unsafe.Add(b, uint32(a)+1256))
	if b3 != 1 {
		goto a3
	}
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = eH
a4:
	fM = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	n = fM
	goto aS
a3:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eJ
	Fn9062(m, a+3504, a+192)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto a4
C:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a5
	}
	ao = 0
a6:
	x = ao
	goto aT
a5:
	ao = -1
	goto a6
aW:
	av = at
	goto aX
aY:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ay = 0
		goto a7
	}
	ba = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ba)), n)
	if base.F64_lt(P, float64(0)) != 0 {
		goto a8
	}
	bb = P
a9:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
a7:
	az = ay
	goto aZ
a8:
	bb = base.F64_add(P, ba)
	goto a9
aP:
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	fP = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_add(fP, float64(1))
	goto aQ
M:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fq
	Fn10157(m, a+3504, a+880, 212544, 6217080)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a4
	fr = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fs
	Fn9881(m, a+3504, a+864, a+848)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
N:
	fn = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fo
	Fn8734(m, a+3504, a+784)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, aa, c, e, bN, f, D, bO, ab, ac, ad, bP, bQ int32
	var ae, g, bR, h, E, bS, af, ag, ah, bT, bU, bV, bW, ai, bX, aj int32
	var i, bY, j, F, bZ, ak, al, am, b0, b1, b2, b3, b4, an, k, b5 int32
	var l, G, b6, ao, ap, aq, b7, b8, b9, ca, ar, n, cb, o, H, cc int32
	var as, at, au, cd, ce, cf, av, p, cg, q, I, ch, aw, ax, ay, ci int32
	var cj, ck, cl, cm, r, s, az, cn, t, J, co, aA, aB, aC, cp, cq int32
	var cr, u, K, cs, aD, aE, aF, ct, cu, cv, cw, cx, aG, v, cy, w int32
	var L, cz, aH, aI, aJ, cA, aK, cB, cC, cD, cE, cF, aL, x, cG, y int32
	var N, cH, aM, aN, aO, cI, cJ, cK, cL, aP, z, cM, A, O, cN, aQ int32
	var aR, aS, cO, cP, aT, B, cQ, C, P, cR, aU, aV, aW, cS, cT int32
	var d, cU, cV, cW, cX, cY, cZ, Q, R, aX, aY, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, aZ, a0, c8, c9, da, db, dc, dd, a1, a2, de, df, dg int64
	var dh, di, dj, dk, dl, S, T, a3, a4, dm, dn, a5, do, dp, a6, a7 int64
	var dq, dr, a8, ds, dt, du, dv, dw, dx, dy, dz, a9, ba, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, U, V, bb, bc, dM, dN, bd int64
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, be, bf, d6, d7, bg, d8, d9, ea, eb, ec, ed, bh, bi, ee int64
	var ef, eg, eh, ei, ej, ek, bj, bk, bl, bm, el, em, bn, en, eo, bo int64
	var bp, ep, eq, bq, er, es, et, eu, ev, ew, ex, ey, ez, eA, br, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bs, bt int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, W, X, bu, bv, fa, fb, fc, fd, fe, ff, fg, fh int64
	var Y, Z, bw, bx, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, by, bz, bA, bB, fs, ft, fu, fv, bC, bD float64
	var fw, fx, bE, bF, fy, fz, fA, bG, bH, bI, bJ, fB, fC, fD, fE, fF float64
	var fG, fH, fI, fJ float64
	bK = m.G0
	b = bK - 3600
	m.G0 = b
	if 33030144 <= uint32(b+1552) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bL-(b+1552)) < 131073 {
		goto g
	}
	Fn8678(m, b+1552)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cV
	aa = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	fm = *(*float64)(unsafe.Add(a, uint32(l2)))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cW == 7 {
		goto y
	}
	e = aa
z:
	if e == 0 {
		f = aa
		goto A
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bN
A:
	if f == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[52])))
	if int32(uint32(D)>>16) != f {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ab = c + bO
	ac = D & 65535
	ad = ac << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cX
	fn = *(*float64)(unsafe.Add(a, uint32(ab+ad+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fn
B:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Q
	aX = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aX
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = R
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aX
	Fn9870(m, b+1360, b+1072, b+1056, b+1040)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c3
	ae = 0
	fo = *(*float64)(unsafe.Add(a, uint32(l2)))
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 7 {
		goto C
	}
	g = ae
D:
	if g == 0 {
		h = ae
		goto E
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bR
E:
	if h == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[53])))
	if int32(uint32(E)>>16) != h {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	af = c + bS
	ag = E & 65535
	ah = ag << 3
	c5 = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c5
	fp = *(*float64)(unsafe.Add(a, uint32(af+ah+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fp
F:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c9
	Fn9881(m, b+1504, b+1008, b+992)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	if bV == 0 {
		goto G
	}
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dd
	Fn9166(m, b+1488, b+976, 46288, b+960, 3365304, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai == 0 {
		goto H
	}
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a2
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a1
	Fn9166(m, b+1536, b+944, 149184, b+928, 3365376, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dh
	aj = 0
	fq = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if di == 7 {
		goto I
	}
	i = aj
J:
	if i == 0 {
		j = aj
		goto K
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bY
K:
	if j == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[54])))
	if int32(uint32(F)>>16) != j {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ak = c + bZ
	al = F & 65535
	am = al << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dj
	fr = *(*float64)(unsafe.Add(a, uint32(ak+am+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fr
L:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = S
	a3 = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dm
	Fn9870(m, b+1312, b+896, b+880, b+864)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(a5+-1) {
		goto M
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto k
	}
b:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e5
	aP = 0
	fG = *(*float64)(unsafe.Add(a, uint32(l2)))
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e6 == 7 {
		goto N
	}
	z = aP
O:
	if z == 0 {
		A = aP
		goto P
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cM
P:
	if A == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[55])))
	if int32(uint32(O)>>16) != A {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aQ = c + cN
	aR = O & 65535
	aS = aR << 3
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e7
	fH = *(*float64)(unsafe.Add(a, uint32(aQ+aS+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fH
Q:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = W
	bu = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	Fn9870(m, b+1360, b+112, b+96, b+80)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fd
	aT = 0
	fI = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fe == 7 {
		goto R
	}
	B = aT
S:
	if B == 0 {
		C = aT
		goto T
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cQ
T:
	if C == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[56])))
	if int32(uint32(P)>>16) != C {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aU = c + cR
	aV = P & 65535
	aW = aV << 3
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ff
	fJ = *(*float64)(unsafe.Add(a, uint32(aU+aW+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fJ
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Z
	bw = 4681743051058577408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fl
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cT = m.ExcPending
	if cT == 0 {
		m.G0 = b + 3600
		return
	}
a:
	return
y:
	e = base.I32_trunc_sat_f64_u(fm)
	goto z
h:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cZ
	Fn9162(m, b+1360, b+1088, 268080, 3365160)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto B
C:
	g = base.I32_trunc_sat_f64_u(fo)
	goto D
i:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
	Fn9162(m, b+1360, b+1024, 269568, 3365232)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto F
o:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eL
	aL = 0
	fE = *(*float64)(unsafe.Add(a, uint32(l2)))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eM == 7 {
		goto U
	}
	x = aL
V:
	if x == 0 {
		y = aL
		goto W
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cG
W:
	if y == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[57])))
	if int32(uint32(N)>>16) != y {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + cH
	aN = N & 65535
	aO = aN << 3
	eN = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eN
	fF = *(*float64)(unsafe.Add(a, uint32(aM+aO+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fF
X:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bs
	if ai != 9 {
		goto Y
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eR
	Fn8799(m, b+1360, b+752)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eT
Z:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e0
	Fn9870(m, b+1360, b+736, b+720, b+704)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn10017(m, 42, 96824)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	i = base.I32_trunc_sat_f64_u(fq)
	goto J
j:
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dl
	Fn9162(m, b+1360, b+912, 264544, 3365448)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto L
k:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	a7 = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a6
	Fn9906(m, b+1280, b+832, b+816)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(a8+-1) {
		goto ab
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto d
	}
	goto o
M:
	if a5 == 0 {
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dp
	b2 = Fn10003(m, b+848)
	a = m.M
	if b2 == 0 {
		goto b
	}
	goto k
d:
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dv
	an = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l2)))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dw == 7 {
		goto ac
	}
	k = an
ad:
	if k == 0 {
		l = an
		goto ae
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = b5
ae:
	if l == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[58])))
	if int32(uint32(G)>>16) != l {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ao = c + b6
	ap = G & 65535
	aq = ap << 3
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dx
	ft = *(*float64)(unsafe.Add(a, uint32(ao+aq+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ft
af:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a9
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dB
	Fn9881(m, b+1456, b+672, b+656)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if b9 == 0 {
		goto aa
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dF
	Fn9166(m, b+1440, b+640, 149184, b+624, 3365592, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dH
	ar = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l2)))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dI == 7 {
		goto ag
	}
	n = ar
ah:
	if n == 0 {
		o = ar
		goto ai
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cb
ai:
	if o == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[59])))
	if int32(uint32(H)>>16) != o {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	as = c + cc
	at = H & 65535
	au = at << 3
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dJ
	fv = *(*float64)(unsafe.Add(a, uint32(as+au+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fv
aj:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	bb = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bb
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dM
	Fn9870(m, b+1248, b+592, b+576, b+560)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bd+-1) {
		goto ak
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto s
	}
	goto b
ab:
	if a8 == 0 {
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dt
	b4 = Fn10003(m, b+800)
	a = m.M
	if b4 != 0 {
		goto o
	}
	goto d
ac:
	k = base.I32_trunc_sat_f64_u(fs)
	goto ad
q:
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	Fn9162(m, b+1360, b+688, 269568, 3365520)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto af
ag:
	n = base.I32_trunc_sat_f64_u(fu)
	goto ah
r:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dL
	Fn9162(m, b+1360, b+608, 264544, 3365664)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto aj
s:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dR
	av = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dS == 7 {
		goto al
	}
	p = av
am:
	if p == 0 {
		q = av
		goto an
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cg
an:
	if q == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[60])))
	if int32(uint32(I)>>16) != q {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aw = c + ch
	ax = I & 65535
	ay = ax << 3
	dT = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dT
	fx = *(*float64)(unsafe.Add(a, uint32(aw+ay+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fx
ao:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dZ
	Fn10157(m, b+1408, b+512, 149184, 3365808)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d2
	Fn9870(m, b+1360, b+496, b+480, b+464)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = be
	bf = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bf
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	Fn9906(m, b+1216, b+448, b+432)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(bg+-1) {
		goto ap
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
	goto b
ak:
	if bd == 0 {
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dP
	cf = Fn10003(m, b+544)
	a = m.M
	if cf == 0 {
		goto b
	}
	goto s
al:
	p = base.I32_trunc_sat_f64_u(fw)
	goto am
t:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dV
	Fn9162(m, b+1360, b+528, 290928, 3365736)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ao
e:
	fy = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto aq
	}
	r = 0
ar:
	s = c + r
f:
	az = 0
	if r == az {
		t = az
		goto as
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	t = cn
as:
	if t == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3365952+t<<2&28)))
	if int32(uint32(J)>>16) != t {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aA = c + co
	aB = J & 65535
	aC = aB << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eb
	fz = *(*float64)(unsafe.Add(a, uint32(aA+aC+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fz
at:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ef
	Fn9881(m, b+1360, b+384, b+368)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eh
	if r != 0 {
		goto au
	}
	u = 0
av:
	if u == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3365880+u<<2&28)))
	if int32(uint32(K)>>16) != u {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aD = c + cs
	aE = K & 65535
	aF = aE << 3
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ei
	fA = *(*float64)(unsafe.Add(a, uint32(aD+aF+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fA
aw:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bl
	bm = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	Fn9870(m, b+1184, b+336, b+320, b+304)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(bn+-1) {
		goto ax
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto w
	}
c:
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eu
	aG = 0
	fB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ev == 7 {
		goto ay
	}
	v = aG
az:
	if v == 0 {
		w = aG
		goto aA
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cy
aA:
	if w == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[61])))
	if int32(uint32(L)>>16) != w {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aH = c + cz
	aI = L & 65535
	aJ = aI << 3
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ew
	fC = *(*float64)(unsafe.Add(a, uint32(aH+aJ+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fC
aB:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eA
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	aK = c + l1
	fD = *(*float64)(unsafe.Add(a, uint32(aK)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = fD
	br = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eB
	Fn10157(m, b+1376, b+208, 235216, 3366096)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eE
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eJ
	Fn9876(m, b+1360, b+192, b+176, b+160, b+144)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
ap:
	if bg == 0 {
		goto e
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d9
	cm = Fn10003(m, b+416)
	a = m.M
	if cm != 0 {
		goto b
	}
	goto e
aq:
	r = base.I32_trunc_sat_f64_u(fy)
	goto ar
u:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ed
	Fn9162(m, b+1360, b+400, 269568, 3365952)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto at
au:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	u = cr
	goto av
v:
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ek
	Fn9162(m, b+1360, b+352, 264544, 3365880)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aw
w:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	bp = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bp
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	Fn9906(m, b+1152, b+272, b+256)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(bq+-1) {
		goto aC
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto f
	}
	goto c
ax:
	if bn == 0 {
		goto c
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eo
	cv = Fn10003(m, b+288)
	a = m.M
	if cv == 0 {
		goto c
	}
	goto w
aC:
	if bq == 0 {
		goto f
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = es
	cx = Fn10003(m, b+240)
	a = m.M
	if cx == 0 {
		goto f
	}
	goto c
ay:
	v = base.I32_trunc_sat_f64_u(fB)
	goto az
x:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ey
	Fn9162(m, b+1360, b+224, 245448, 3366024)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto aB
U:
	x = base.I32_trunc_sat_f64_u(fE)
	goto V
p:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eP
	Fn9162(m, b+1360, b+784, 290928, 3366168)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto X
Y:
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eV
	Fn10157(m, b+1360, b+768, 46288, 3366240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eX
	goto Z
N:
	z = base.I32_trunc_sat_f64_u(fG)
	goto O
l:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	Fn9162(m, b+1360, b+128, 268080, 3366312)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto Q
R:
	B = base.I32_trunc_sat_f64_u(fI)
	goto S
m:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	Fn9162(m, b+1360, b+64, 245008, 3366384)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn9222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, be, bf int64
	var en, eo, ep, eq, bg, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, bh, eF, eG, bi, d, bj, eH, eI, eJ, eK, bk, bl, eL int64
	var eM, bm, eN, eO, bn, eP, eQ, eR, eS, eT, bo, eU, eV, eW, bp, eX int64
	var eY, eZ, e0, e1, e2, e3, an, e4, e5, x, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, bq, br, bs, bt, fk, fl, fm, fn int64
	var bu, bv, fo, fp, bw, fq, fr, bx, fs, ft, fu, fv, fw, by, fx, fy int64
	var ao, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, ap, fL, aq int64
	var fM, fN, fO, fP, bz, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, bA, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bB, gd, ge int64
	var bC, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, ar, gs, gt int64
	var gu, gv int64
	var gw, b, i, gx, gy, bD, gz, gA, gB, bE, bF, bG, gC, gD, gE, gF int32
	var bH, c, j, O, gG, as, y, bI, bJ, bK, bL, P, bM, gH, gI, bN int32
	var bO, z, at, gJ, bP, gK, bQ, bR, gL, bS, Q, gM, au, av, R, bT int32
	var bU, gN, S, aw, T, gO, bV, A, bW, bX, gP, bY, bZ, gQ, b0, ax int32
	var gR, gS, b1, ay, b2, b3, B, b4, gT, gU, az, aA, aB, gV, b5, gW int32
	var k, gX, b6, gY, gZ, g0, U, aC, g1, g2, b7, b8, b9, ca, cb, l int32
	var g3, aD, aE, g4, cc, n, aF, cd, ce, V, W, aG, g5, cf, X, aH int32
	var o, g6, g7, g8, g9, ha, C, cg, Y, aI, hb, ch, ci, cj, ck, hc int32
	var aJ, cl, cm, cn, co, cp, cq, cr, hd, cs, ct, cu, aK, he, Z, cv int32
	var hf, cw, cx, hg, cy, cz, aL, cA, hh, hi, hj, cB, hk, cC, hl, hm int32
	var hn, cD, ho, hp, cE, hq, hr, p, cF, cG, aM, q, aa, hs, aN, D int32
	var cH, ab, cI, ht, hu, cJ, cK, E, aO, hv, cL, hw, cM, cN, hx, cO int32
	var ac, hy, aP, aQ, ad, cP, cQ, hz, ae, aR, af, hA, cR, F, cS, cT int32
	var hB, cU, cV, hC, cW, aS, hD, hE, cX, aT, cY, cZ, G, c0, hF, hG int32
	var aU, aV, aW, hH, c1, hI, r, hJ, c2, hK, hL, hM, aX, ag, hN, hO int32
	var c3, c4, c5, c6, c7, s, hP, aY, aZ, hQ, c8, t, a0, c9, da, ah int32
	var ai, a1, hR, db, aj, a2, u, hS, hT, hU, hV, hW, H, dc, ak, a3 int32
	var hX, dd, de, df, dg, hY, a4, dh, di, dj, dk, dl, dm, dn, hZ, do int32
	var dp, dq, a5, h0, al, dr, h1, ds, dt, h2, du, dv, a6, dw, h3, h4 int32
	var h5, dx, h6, dy, h7, h8, dz, dA, am, h9, dB, a7, dC, ia, I, dD int32
	var dE, dF, ib, ic, dG, dH, id, ie, a8, J, ig, dI, a9, dJ, ih, dK int32
	var dL, dM, ii, ij, dN, dO, ik, dP, il, im, ba, in, io, ip, iq, ir int32
	var K, g, dQ, dR, is, dS, dT, dU, it, dV, dW, iu, dX, dY, iv, iw int32
	var ix, dZ, iy, iz, bb, iA, iB, iC, bc, iD, iE, d0, iF, iG, iH int32
	var iI, e, iJ, d1, f, iK, L, v, iL, iM, iN, d2, d3, iO, d4, bd float64
	var iP, N, w, iQ, d5, iR, iS, iT, iU, d6, d7, iV, d8, iW, d9 float64
	h = 0
	gw = m.G0
	b = gw - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 33 {
		goto U
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	Fn9298(m, b+944, b+48, b+32, b+16, b)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ej
b:
	m.G0 = b + 960
	return
U:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = el
	if i != 9 {
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, _consts[1]))
	iI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = gy + base.I32_trunc_sat_f64_u(iI)
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+20)))
	if gz != 0 {
		goto e
	}
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em&4294967167 != 67 {
		goto e
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	bf = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bf
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	gA = Fn10130(m, b+832, b+816)
	a = m.M
	if gA == 0 {
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gB != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto V
	}
	if base.F64_lt(base.F64_div(float64(1), e), float64(0)) != 0 {
		goto e
	}
V:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bG = base.I32_trunc_sat_f64_s(e)
W:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bG
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto b
a:
	return
e:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(bg) == 7 {
		bi = bg
		goto o
	}
	if 11 < uint32(i+-80) {
		goto X
	}
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ew
	Fn9326(m, l0, b+752, b+736, b+720)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto b
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto Y
	}
	bE = 2147483647
Z:
	if base.F64_ne(e, e) != 0 {
		goto aa
	}
	bF = bE
ab:
	bG = bF
	goto W
Y:
	bE = -2147483648
	goto Z
aa:
	bF = 0
	goto ab
o:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bH = base.I32_trunc_sat_f64_u(d1)
	if bH == 0 {
		goto ac
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + bH
	O = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if O != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = d1
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	as = gG * 20
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = as + y
	if base.I32_wrap_i64(d) != 5 {
		goto ae
	}
	if as < 1 {
		goto d
	}
	bJ = base.I32_trunc_sat_f64_u(f)
	bK = 2147483647
	if uint32(bJ) < uint32(bK) {
		goto af
	}
	bL = bK
ag:
	P = y
ah:
	bM = c + P
	gH = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	if gH != bL {
		goto ai
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bM+18))))
	if gI&255 == 5 {
		k = P
		goto h
	}
ai:
	bN = P + 20
	if bN < bI {
		P = bN
		goto ah
	}
d:
	if i != 7 {
		goto aj
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	eP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eP
	cA = base.I32_wrap_i64(bn)
	if cA == 7 {
		goto p
	}
	if cA != 33 {
		goto ak
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eR
	Fn9297(m, b+928, b+512)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
q:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eW
al:
	x = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e6
	if x == 0 {
		goto g
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if x != 7 {
		goto am
	}
	if base.I32_trunc_sat_f64_u(d3) == 0 {
		goto g
	}
am:
	cE = base.I32_wrap_i64(x)
	if cE == 7 {
		bq = x
		d4 = d3
		goto r
	}
	if cE != 33 {
		goto an
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fe
	Fn9298(m, b+944, b+480, b+464, b+448, b+432)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
	goto b
X:
	if i != 36 {
		goto s
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eA
	Fn9343(m, b+848, b+800, b+784)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if gE != 0 {
		goto ao
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(iJ) == 0 {
		goto s
	}
ao:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
	goto b
s:
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eE
	Fn9295(m, b+896, b+768)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(bh) == 7 {
		bi = bh
		goto o
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG
	goto b
t:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gr
	iW = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = base.I32_trunc_sat_f64_u(iW)
	dQ = c + g
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(dQ)+6)))
	if is != 0 {
		goto ap
	}
	dS = c + dR + K*20
	*(*uint8)(unsafe.Add(a, uint32(dS)+17)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(dS)+8)) = d9
aq:
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto f
	}
	if g == 0 {
		goto f
	}
	it = 0
	dV = *(*int32)(unsafe.Add(a, _consts[19]))
	if dV == it {
		goto f
	}
	dW = int32(uint32(g) >> 4)
	if uint32(g) < uint32(dV) {
		goto ar
	}
	iu = *(*int32)(unsafe.Add(a, _consts[20]))
	dX = int32(uint32(g) >> 5)
	dY = iu + dX&134217472 + dX&224
	gs = *(*int64)(unsafe.Add(a, uint32(dY)))
	gt = *(*int64)(unsafe.Add(a, uint32(dY)+16))
	if gs&(int64(1)<<(uint(base.I64_extend_i32_u(dW))%64))&(gt^-1) == 0 {
		goto as
	}
ar:
	iv = *(*int32)(unsafe.Add(a, _consts[21]))
	iw = 1
	*(*uint8)(unsafe.Add(a, uint32(iv+int32(uint32(g)>>9)))) = uint8(iw)
as:
	ix = *(*int32)(unsafe.Add(a, _consts[62]))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ix+dW))))
	if dZ == 7 {
		goto f
	}
	if dZ == 246 {
		goto f
	}
	iy = 7
	iz = *(*int32)(unsafe.Add(a, _consts[63]))
	bb = int32(uint32(g) >> 13)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz+bb))))
	switch iA + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
f:
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	goto b
g:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gc
	bB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	dP = base.I32_wrap_i64(bB)
	if dP == 7 {
		goto u
	}
	if dP != 33 {
		goto av
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ge
	Fn8776(m, b+944, b+128)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(bC+-1) {
		goto aw
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	d7 = float64(0)
	ba = base.F64_gt(d6, d7) | base.F64_lt(d6, d7) ^ 1
v:
	d8 = base.F64_convert_i32_u(ba)
ax:
	if base.F64_eq(d8, float64(0)) != 0 {
		goto w
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gk
	goto b
x:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f0
	ig = *(*int32)(unsafe.Add(a, _consts[2]))
	iT = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dI = c + base.I32_trunc_sat_f64_u(iT)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+6)))
	if a9 != 0 {
		goto ay
	}
	dJ = dI + 12
az:
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if a9 != 0 {
		goto aA
	}
	dK = 20
aB:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c+ih+J*dK+16))))
	if dL&1 == 0 {
		goto aC
	}
	iU = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dM = c + base.I32_trunc_sat_f64_u(iU)
	ii = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(dM)+6)))
	if ij != 0 {
		goto aD
	}
	dN = J*20 + 8
aE:
	dO = *(*int32)(unsafe.Add(a, uint32(c+dN+ii)+4))
	if dO != 0 {
		goto aF
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f2
	goto b
k:
	J = a8 + -1
	goto x
ac:
	Fn10017(m, 42, 6824)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fN
	h9 = *(*int32)(unsafe.Add(a, _consts[2]))
	iR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dB = c + base.I32_trunc_sat_f64_u(iR)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(dB)+6)))
	if a7 != 0 {
		goto aG
	}
	dC = dB + 12
aH:
	ia = *(*int32)(unsafe.Add(a, uint32(dC)))
	I = am + -1
	if a7 != 0 {
		goto aI
	}
	dD = 20
aJ:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c+ia+I*dD+16))))
	if dE&1 == 0 {
		goto aK
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dF = c + base.I32_trunc_sat_f64_u(iS)
	ib = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+6)))
	if ic != 0 {
		goto aL
	}
	dG = I*20 + 8
aM:
	dH = *(*int32)(unsafe.Add(a, uint32(c+dG+ib)+4))
	if dH != 0 {
		goto aN
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP
	goto b
aO:
	am = aC + 1
	goto j
y:
	if aL != 0 {
		am = aL
		goto j
	}
	goto d
z:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aP
	}
	cy = 2147483647
aQ:
	if base.F64_ne(v, v) != 0 {
		goto aR
	}
	cz = cy
aS:
	aL = cz
	goto y
ad:
	if base.I32_wrap_i64(d) != 5 {
		goto aT
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if b6 == 0 {
		goto d
	}
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[2]))
	g0 = *(*int32)(unsafe.Add(a, uint32(c+gZ+O*24)+8))
	U = g0 + c + 17
	aC = gY
aU:
	g1 = *(*int32)(unsafe.Add(a, uint32(U+-5)))
	if g1 != base.I32_trunc_sat_f64_u(f) {
		goto aV
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if g2&255 == 5 {
		goto aO
	}
aV:
	b7 = aC + 1
	if b6 != b7 {
		U = U + 12
		aC = b7
		goto aU
	}
	goto d
h:
	if k == 0 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-gX), float64(20)), float64(1))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aL = base.I32_trunc_sat_f64_s(v)
	goto y
ae:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bO&8 != 0 {
		goto aW
	}
	if as < 1 {
		goto d
	}
	z = y
aX:
	at = c + z
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if gJ != l4 {
		goto aY
	}
	bP = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if bP == base.I32_trunc_sat_f64_u(f) {
		k = z
		goto h
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(at+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(bP)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bj
	eH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eI
	gK = Fn10130(m, b+624, b+608)
	a = m.M
	if gK != 0 {
		k = z
		goto h
	}
aY:
	bQ = z + 20
	if bQ < bI {
		z = bQ
		goto aX
	}
	goto d
af:
	bL = bJ
	goto ag
aW:
	if bO&32 == 0 {
		goto aZ
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eK
	bR = b + 944
	gL = 0
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	iK = *(*float64)(unsafe.Add(a, uint32(b+672)))
	Q = bS + base.I32_trunc_sat_f64_u(iK)
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	au = bS + gM
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+19)))
	R = av & 31
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	bU = int32(1) << (uint(av) % 32)
	if bU < 16 {
		S = gL
		goto A
	}
	if 15 < uint32(R) {
		goto a0
	}
	L = base.F64_convert_i32_u(int32(5) << (uint(R) % 32))
a1:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto B
	}
	S = base.I32_trunc_sat_f64_s(L)
A:
	aw = int32(int64(au) + int64(int32(20)<<(uint(av)%32)))
	if S == 0 {
		goto a2
	}
	base.MemoryFill(m, aw, int32(0), S)
a2:
	if bT < 1 {
		goto a3
	}
	T = 0
a4:
	gO = *(*int32)(unsafe.Add(a, uint32(au+T*20)))
	bV = gO
a5:
	A = bV & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if bU < 32769 {
		goto a6
	}
	bW = 2
	bX = aw + int32(uint32(A)>>(uint(bW)%32))*20 + A<<(uint(bW)%32)&12
	gP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gP != 0 {
		goto C
	}
	bY = T + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	ax = bY
a7:
	if ax != bT {
		T = ax
		goto a4
	}
a3:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(bR))) = bk
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = bk
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	gS = gR & 223
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(gS)
aZ:
	b1 = c + y
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+19)))
	b2 = int32(int64(b1) + int64(int32(20)<<(uint(ay)%32)))
	b3 = l4
a8:
	B = b3 & int32(int64(int32(2)<<(uint(ay)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ay)%32) < 32769 {
		goto a9
	}
	b4 = 2
	gT = *(*int32)(unsafe.Add(a, uint32(b2+int32(uint32(B)>>(uint(b4)%32))*20+B<<(uint(b4)%32)&12)))
	az = gT
ba:
	if az == 0 {
		goto d
	}
	aA = y + -20 + az*20
	aB = c + aA
	gV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if gV != l4 {
		goto bb
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if b5 == base.I32_trunc_sat_f64_u(f) {
		k = aA
		goto h
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bl
	eL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eM
	gW = Fn10130(m, b+656, b+640)
	a = m.M
	if gW != 0 {
		k = aA
		goto h
	}
bb:
	b3 = B + 1
	goto a8
B:
	gN = Fn10005(m, L)
	a = m.M
	S = gN
	goto A
a0:
	L = base.F64_convert_i32_s(int32(10) << (uint(R) % 32))
	goto a1
bc:
	b0 = T + 1
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(b0)
	ax = b0
	goto a7
C:
	bV = A + 1
	goto a5
a6:
	bZ = aw + A>>3*20 + A<<1&14
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if gQ == 0 {
		goto bc
	}
	goto C
a9:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(b2+B>>3*20+B<<1&14))))
	az = gU
	goto ba
aT:
	if O == 1 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[2]))
	b9 = O * 24
	ca = b8 + b9
	cb = c + ca
	l = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+6)))
	if 11 < uint32(l) {
		goto bd
	}
	if l == 0 {
		goto d
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aD = c + g3 + 8
	aE = 0
be:
	g4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if g4 == l4 {
		goto bf
	}
	cc = aE + 1
	if l != cc {
		aD = aD + 12
		aE = cc
		goto be
	}
	goto d
D:
	hf = *(*int32)(unsafe.Add(a, uint32(c+cv+b9)+8))
	cw = c + hf + Z*12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx == base.I32_trunc_sat_f64_u(f) {
		am = Z
		goto j
	}
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(cw+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(cx)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bm
	eN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eO
	hg = Fn10130(m, b+704, b+688)
	a = m.M
	if hg == 0 {
		goto d
	}
	am = Z
	goto j
bf:
	Z = aE + 1
	cv = b8
	goto D
bd:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = n + ca
	cd = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	V = 32
bg:
	W = V << 1
	if V < l<<1 {
		V = W
		goto bg
	}
	aG = V + -1
	if cd != 0 {
		cl = cd
		goto bh
	}
	if uint32(W) < 8193 {
		goto bi
	}
	g5 = Fn10019(m, W, 0)
	a = m.M
	C = g5
l:
	cg = 2147483647
	if uint32(C) < uint32(cg) {
		goto bj
	}
	Y = cg
bk:
	if l < 1 {
		goto bl
	}
	aI = 0
bm:
	hb = *(*int32)(unsafe.Add(a, uint32(n+ce+8+aI*12)))
	ch = hb
bn:
	ci = ch & aG
	cj = 1
	ck = n + Y + ci<<(uint(cj)%32)
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if hc != 0 {
		ch = ci + cj
		goto bn
	}
	aJ = aI + 1
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(aJ)
	if aJ < l {
		aI = aJ
		goto bm
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = Y
	cl = Y
bh:
	cm = n + cl
	cn = l4 & aG
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cm+cn<<1))))
	if co == 0 {
		goto E
	}
	cp = co
	cq = cn
bo:
	cr = cp & 65535
	hd = *(*int32)(unsafe.Add(a, uint32(n+ce+-4+cr*12)))
	if hd == l4 {
		goto bp
	}
	cs = 1
	ct = (cq + cs) & aG
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(cm+ct<<(uint(cs)%32)))))
	if cu == 0 {
		goto E
	}
	cp = cu
	cq = ct
	goto bo
F:
	if aK == 0 {
		goto d
	}
	he = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = aK
	cv = he
	goto D
bi:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W)>>3))+uint32(_consts[64]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[65]))))
	aH = cf * 12
	o = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[66])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	if uint32(g6) <= uint32(o) {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[66]))) = o + X
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[62]))
	g9 = 254
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(o)>>4)))) = uint8(g9)
	if X == g7 {
		C = o
		goto l
	}
	base.MemoryFill(m, n+o, int32(0), X)
	C = o
	goto l
bq:
	ha = Fn10019(m, X, 0)
	a = m.M
	C = ha
	goto l
bj:
	Y = C
	goto bk
E:
	aK = 0
	goto F
bp:
	aK = cr
	goto F
aP:
	cy = -2147483648
	goto aQ
aR:
	cz = 0
	goto aS
aj:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bp
	eX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eX
	cC = base.I32_wrap_i64(bp)
	if cC == 7 {
		goto G
	}
	if cC != 33 {
		goto br
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eZ
	Fn9297(m, b+928, b+544)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+928))
	an = e0
	d2 = iM
bs:
	if base.I32_wrap_i64(an) == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d2
bt:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e5
	goto al
p:
	iL = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cB = c + base.I32_trunc_sat_f64_u(iL)
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eU
	hk = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(hk)
	goto q
ak:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eT
	Fn9295(m, b+944, b+496)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if hj == 7 {
		goto p
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bo
	goto q
H:
	Fn9435(m, b+944, i)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto bt
G:
	iN = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cD = c + base.I32_trunc_sat_f64_u(iN)
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+5)))
	ho = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	an = e3
	d2 = base.F64_convert_i32_s(ho)
	goto bs
br:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e2
	Fn9295(m, b+944, b+528)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if hn != 7 {
		goto H
	}
	goto G
r:
	p = base.I32_trunc_sat_f64_u(f)
	cF = 2147483647
	if uint32(p) < uint32(cF) {
		goto bu
	}
	cG = cF
bv:
	br = d & 4294967295
	bs = bq
	bd = d4
bw:
	aM = base.I32_trunc_sat_f64_u(bd)
	if aM == 0 {
		goto c
	}
	q = c + aM
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	if aa != 0 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bd
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	aN = hs * 20
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cH = aN + D
	if br != 5 {
		goto by
	}
	if aN < 1 {
		goto c
	}
	ab = D
bz:
	cI = c + ab
	ht = *(*int32)(unsafe.Add(a, uint32(cI+4)))
	if ht != cG {
		goto bA
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(cI+18))))
	if hu&255 == 5 {
		r = ab
		goto i
	}
bA:
	cJ = ab + 20
	if cJ < cH {
		ab = cJ
		goto bz
	}
c:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	fs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fs
	dw = base.I32_wrap_i64(bx)
	if dw == 7 {
		goto I
	}
	if dw != 33 {
		goto bB
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fu
	Fn9297(m, b+928, b+240)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
J:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fy
	ao = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	dy = base.I32_wrap_i64(ao)
	if dy == 7 {
		aq = ao
		goto K
	}
	if dy != 33 {
		goto bC
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fG
	Fn9298(m, b+944, b+208, b+192, b+176, b+160)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto b
an:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fi
	Fn9295(m, b+880, b+416)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bq = fj
	d4 = iO
	goto r
bu:
	cG = p
	goto bv
L:
	if a6 != 0 {
		a8 = a6
		goto k
	}
	goto c
M:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bD
	}
	du = 2147483647
bE:
	if base.F64_ne(w, w) != 0 {
		goto bF
	}
	dv = du
bG:
	a6 = dv
	goto L
bx:
	if br != 5 {
		goto bH
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if c2 == 0 {
		goto c
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[2]))
	hM = *(*int32)(unsafe.Add(a, uint32(c+hL+aa*24)+8))
	aX = hK
	ag = c + 17 + hM
bI:
	hN = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	if hN != p {
		goto bJ
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if hO&255 == 5 {
		J = aX
		goto x
	}
bJ:
	c3 = aX + 1
	if c2 != c3 {
		aX = c3
		ag = ag + 12
		goto bI
	}
	goto c
i:
	if r == 0 {
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = base.F64_add(base.F64_div(base.F64_convert_i32_s(r-hJ), float64(20)), float64(1))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto M
	}
	a6 = base.I32_trunc_sat_f64_s(w)
	goto L
by:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cK&8 != 0 {
		goto bK
	}
	if aN < 1 {
		goto c
	}
	E = D
bL:
	aO = c + E
	hv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if hv != l4 {
		goto bM
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if cL == p {
		r = E
		goto i
	}
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(aO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(cL)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bt
	fk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	hw = Fn10130(m, b+320, b+304)
	a = m.M
	if hw != 0 {
		r = E
		goto i
	}
bM:
	cM = E + 20
	if cM < cH {
		E = cM
		goto bL
	}
	goto c
bK:
	if cK&32 == 0 {
		goto bN
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fn
	cN = b + 944
	hx = 0
	cO = *(*int32)(unsafe.Add(a, _consts[1]))
	iP = *(*float64)(unsafe.Add(a, uint32(b+368)))
	ac = cO + base.I32_trunc_sat_f64_u(iP)
	hy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aP = cO + hy
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+19)))
	ad = aQ & 31
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	cQ = int32(1) << (uint(aQ) % 32)
	if cQ < 16 {
		ae = hx
		goto N
	}
	if 15 < uint32(ad) {
		goto bO
	}
	N = base.F64_convert_i32_u(int32(5) << (uint(ad) % 32))
bP:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ae = base.I32_trunc_sat_f64_s(N)
N:
	aR = int32(int64(aP) + int64(int32(20)<<(uint(aQ)%32)))
	if ae == 0 {
		goto bQ
	}
	base.MemoryFill(m, aR, int32(0), ae)
bQ:
	if cP < 1 {
		goto bR
	}
	af = 0
bS:
	hA = *(*int32)(unsafe.Add(a, uint32(aP+af*20)))
	cR = hA
bT:
	F = cR & int32(int64(int32(2)<<(uint(ad)%32))+int64(int32(-1)))
	if cQ < 32769 {
		goto bU
	}
	cS = 2
	cT = aR + int32(uint32(F)>>(uint(cS)%32))*20 + F<<(uint(cS)%32)&12
	hB = *(*int32)(unsafe.Add(a, uint32(cT)))
	if hB != 0 {
		goto P
	}
	cU = af + 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	aS = cU
bV:
	if aS != cP {
		af = aS
		goto bS
	}
bR:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(cN))) = bu
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = bu
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	hE = hD & 223
	*(*uint8)(unsafe.Add(a, uint32(ac)+4)) = uint8(hE)
bN:
	cX = c + D
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+19)))
	cY = int32(int64(cX) + int64(int32(20)<<(uint(aT)%32)))
	cZ = l4
bW:
	G = cZ & int32(int64(int32(2)<<(uint(aT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aT)%32) < 32769 {
		goto bX
	}
	c0 = 2
	hF = *(*int32)(unsafe.Add(a, uint32(cY+int32(uint32(G)>>(uint(c0)%32))*20+G<<(uint(c0)%32)&12)))
	aU = hF
bY:
	if aU == 0 {
		goto c
	}
	aV = D + -20 + aU*20
	aW = c + aV
	hH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hH != l4 {
		goto bZ
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if c1 == p {
		r = aV
		goto i
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(c1)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bv
	fo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fp
	hI = Fn10130(m, b+352, b+336)
	a = m.M
	if hI != 0 {
		r = aV
		goto i
	}
bZ:
	cZ = G + 1
	goto bW
O:
	hz = Fn10005(m, N)
	a = m.M
	ae = hz
	goto N
bO:
	N = base.F64_convert_i32_s(int32(10) << (uint(ad) % 32))
	goto bP
b0:
	cW = af + 1
	*(*uint16)(unsafe.Add(a, uint32(cV))) = uint16(cW)
	aS = cW
	goto bV
P:
	cR = F + 1
	goto bT
bU:
	cV = aR + F>>3*20 + F<<1&14
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	if hC == 0 {
		goto b0
	}
	goto P
bX:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(cY+G>>3*20+G<<1&14))))
	aU = hG
	goto bY
bH:
	if aa == 1 {
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	c5 = aa * 24
	c6 = c4 + c5
	c7 = c + c6
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c7)+6)))
	if 11 < uint32(s) {
		goto b1
	}
	if s == 0 {
		goto c
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	aY = 0
	aZ = c + hP + 8
b2:
	hQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if hQ == l4 {
		goto b3
	}
	c8 = aY + 1
	if s != c8 {
		aY = c8
		aZ = aZ + 12
		goto b2
	}
	goto c
Q:
	h1 = *(*int32)(unsafe.Add(a, uint32(c+dr+c5)+8))
	ds = c + h1 + al*12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt == p {
		a8 = al
		goto k
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(ds+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(dt)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	fq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fr
	h2 = Fn10130(m, b+400, b+384)
	a = m.M
	if h2 == 0 {
		goto c
	}
	a8 = al
	goto k
b3:
	al = aY + 1
	dr = c4
	goto Q
b1:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = t + c6
	c9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	ah = 32
b4:
	ai = ah << 1
	if ah < s<<1 {
		ah = ai
		goto b4
	}
	a1 = ah + -1
	if c9 != 0 {
		dh = c9
		goto b5
	}
	if uint32(ai) < 8193 {
		goto b6
	}
	hR = Fn10019(m, ai, 0)
	a = m.M
	H = hR
m:
	dc = 2147483647
	if uint32(H) < uint32(dc) {
		goto b7
	}
	ak = dc
b8:
	if s < 1 {
		goto b9
	}
	a3 = 0
ca:
	hX = *(*int32)(unsafe.Add(a, uint32(t+da+8+a3*12)))
	dd = hX
cb:
	de = dd & a1
	df = 1
	dg = t + ak + de<<(uint(df)%32)
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	if hY != 0 {
		dd = de + df
		goto cb
	}
	a4 = a3 + 1
	*(*uint16)(unsafe.Add(a, uint32(dg))) = uint16(a4)
	if a4 < s {
		a3 = a4
		goto ca
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ak
	dh = ak
b5:
	di = t + dh
	dj = l4 & a1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(di+dj<<1))))
	if dk == 0 {
		goto R
	}
	dl = dk
	dm = dj
cc:
	dn = dl & 65535
	hZ = *(*int32)(unsafe.Add(a, uint32(t+da+-4+dn*12)))
	if hZ == l4 {
		goto cd
	}
	do = 1
	dp = (dm + do) & a1
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(di+dp<<(uint(do)%32)))))
	if dq == 0 {
		goto R
	}
	dl = dq
	dm = dp
	goto cc
S:
	if a5 == 0 {
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[2]))
	al = a5
	dr = h0
	goto Q
b6:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>3))+uint32(_consts[64]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[65]))))
	a2 = db * 12
	u = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	hS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[67])))
	if uint32(hS) <= uint32(u) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66]))) = u + aj
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[62]))
	hV = 254
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(u)>>4)))) = uint8(hV)
	if aj == hT {
		H = u
		goto m
	}
	base.MemoryFill(m, t+u, int32(0), aj)
	H = u
	goto m
ce:
	hW = Fn10019(m, aj, 0)
	a = m.M
	H = hW
	goto m
b7:
	ak = H
	goto b8
R:
	a5 = 0
	goto S
cd:
	a5 = dn
	goto S
bD:
	du = -2147483648
	goto bE
bF:
	dv = 0
	goto bG
I:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	dx = c + base.I32_trunc_sat_f64_u(iQ)
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(dx)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fx
	h6 = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_s(h6)
	goto J
bB:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fw
	Fn9295(m, b+944, b+224)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if h5 == 7 {
		goto I
	}
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = by
	goto J
K:
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	dz = base.I32_trunc_sat_f64_u(d5)
	if dz == aM {
		goto g
	}
	dA = 0
	if base.B2i32(aq == 7)&base.B2i32(dz == dA) == dA {
		bs = aq
		bd = d5
		goto bw
	}
	goto g
bC:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fK
	Fn9295(m, b+944, b+144)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	fL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fL
	if ap == 0 {
		goto g
	}
	aq = ap
	goto K
aK:
	if dE&8 != 0 {
		K = I
		goto t
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fY
	goto b
aG:
	dC = c + h9 + a7*24 + 8
	goto aH
aI:
	dD = 12
	goto aJ
aL:
	dG = I<<3 + I&-8 + 8
	goto aM
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dH)
	bz = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fU
	Fn9870(m, b+944, b+592, b+576, b+560)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
	goto b
aC:
	if dL&8 != 0 {
		goto g
	}
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gb
	goto b
ay:
	dJ = c + ig + a9*24 + 8
	goto az
aA:
	dK = 12
	goto aB
aD:
	dN = J<<3 + J&-8 + 8
	goto aE
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dO)
	bA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bA
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f7
	Fn9870(m, b+944, b+288, b+272, b+256)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	goto b
w:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gp
	iq = Fn9137(m, b+80, b+64, l4, 14)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	K = iq
	goto t
u:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iV))+4)))
	d8 = base.F64_convert_i32_u(ip & 1)
	goto ax
av:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gi
	Fn9295(m, b+928, b+96)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if io != 7 {
		goto w
	}
	goto u
aw:
	if base.B2i32(bC == 0) != 0 {
		ba = 1
		goto v
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gg
	im = Fn10003(m, b+112)
	a = m.M
	ba = base.B2i32(im == 0)
	goto v
ap:
	dT = c + dR
	dU = K << 3
	*(*float64)(unsafe.Add(a, uint32(dT+dU+K&-8+8))) = d9
	*(*uint8)(unsafe.Add(a, uint32(dT+K+dU&-64))) = uint8(ar)
	goto aq
T:
	iH = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*uint8)(unsafe.Add(a, uint32(iH+int32(uint32(g)>>4)))) = uint8(iy)
	goto f
au:
	if g&8191 != 0 {
		goto f
	}
	goto T
at:
	iB = 0
	iC = *(*int32)(unsafe.Add(a, _consts[68]))
	bc = iC + bb*12
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+2)))
	if iD&8 == iB {
		d0 = bb
		goto cf
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	d0 = iE
cf:
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	iG = base.I32_rem_u_s(g-d0<<13, iF)
	if iG == 0 {
		goto T
	}
	goto f
	goto f
}
