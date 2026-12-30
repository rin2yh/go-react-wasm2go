package p34

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p33"
	"math"
	"unsafe"
)

func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aL, b, aM, aN, aO, z, h, aP, aQ, c, A, q, aR, aS, aT, B int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, C, a3, a4, a5, a6, a7, a8 int32
	var D, i, a9, f, ba, E, r, bb, bc, F, bd, be, bf, G, H, I int32
	var s, k, bg, bh, bi, j, l, J, bj, K, bk, t, L, N, bl, bm int32
	var O, bn, bo, bp, P, Q, bq, br, bs, bt, bu, bv, bw, R, S, T int32
	var u, n, bx, by, bz, o, v, bA, bB, bC, bD, bE, bF int32
	var d, bG, bH, bI, bJ, U, g, V, W, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, X, bW, bX, bY, bZ, b0, b1, w, b2, b3, b4 int64
	var Y, b5, Z, aa, b6, b7, b8, b9, ab, ca, cb, cc, cd, ce, cf, cg int64
	var ch, ci, ac, ad, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, ae, cD, af, ag, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, ah, ai, aj, ak, al, p, am, an, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ao, c3, c4 int64
	var ap, c5, c6, aq, ar, x, y, c7, c8, c9, da, db, dc, dd, de, as int64
	var at, df, dg, dh, di, dj, dk, au, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, av, aw, dw, dx, ax, dy, dz, dA, ay, az, dB, dC, aA int64
	var aB, dD, dE, aC, aD, aE int64
	var dF, dG, aF, aG, dH, aH, aI, dI, dJ, dK, e, dL, aJ, aK float64
	aL = m.G0
	b = aL - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aM-(b+1232)) < 131073 {
		goto g
	}
	Fn936(m, b+1232)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bH
	Fn2647(m, b+1216, b+912, 107232, 1325960)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if z != 33 {
		goto o
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	h = b + 1024
	aP = 0
	aQ = m.G0
	c = aQ - 48
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(b+896)))
	q = A + base.I32_trunc_sat_f64_u(dF)
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if aR == aP {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aS != 0 {
		goto q
	}
p:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
b:
	W = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	bK = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bK
	B = base.I32_wrap_i64(W)
	if B == 33 {
		goto r
	}
	if B != 6 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665131079630323712
h:
	m.G0 = c + 48
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bO
	aU = Fn2628(m, b+880, 7648, 8)
	a = m.M
	aG = base.F64_convert_i32_s(aU)
t:
	if base.F64_eq(aG, float64(0)) != 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bQ
	Fn2647(m, b+1200, b+864, 106928, 1326032)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if aW != 1 {
		goto u
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(dH, float64(1))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bV
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	if base.I32_wrap_i64(X) == 0 {
		goto w
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bZ
	Fn1564(m, b+1152, b+832, 106928, b+816, 1326104, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b1
	Fn2647(m, b+1184, b+800, 107248, 1326176)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = w
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b2
	if 1 < uint64(w+-1) {
		goto x
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ao
	dL = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dL
	if ao != 6 {
		goto y
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	Fn1540(m, b+944, b+304)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(ap+-1) {
		goto z
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto i
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	S = 72
	T = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[5]))))
	u = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6])))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if uint32(bx) <= uint32(n) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[6]))) = n + T
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(by+int32(uint32(n)>>4)))) = uint8(S)
	o = n
B:
	v = P + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(o)
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dn
	Fn1171(m, b+1008, b+208, b+192, b+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dr
C:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dt
D:
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	Fn2647(m, b+1008, b+160, 107232, 1326752)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dx
	Fn1726(m, b+1008, b+144, b+128)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ax
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dy
	if base.I32_wrap_i64(ax) != 32 {
		goto E
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	Fn1454(m, b+1008, b+32, b+16, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
c:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 3280
	return
a:
	return
o:
	if z == 6 {
		goto F
	}
	aF = float64(0)
G:
	aG = aF
	goto t
q:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(A+aT)))
	if g == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = V
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		Fn2517(m, c+32, g)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(h))) = 4665148671816368128
	goto h
r:
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bM
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 195
	dG = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dG))
	goto h
F:
	aF = float64(1)
	goto G
u:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	Fn1022(m, b+1008, b+848)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto v
H:
	Fn2536(m, 42, 67584)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn2536(m, 42, 67584)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b5
	if base.I32_wrap_i64(Y) == 0 {
		goto H
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Z
	aa = 4682085548930629632
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aa
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Z
	Fn1557(m, b+1120, b+768, b+752, 1277624172, 1326248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b9
	Fn182(m, b+1104, b+736)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	C = base.I32_wrap_i64(ab)
	switch C + -58 {
	case 0, 9:
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto k
	default:
	}
	if C != 195 {
		goto k
	}
I:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	Fn1571(m, b+1088, b+720, b+704)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if a5 != 58 {
		goto J
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	ad = 4682085548930629632
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cm
	Fn1563(m, b+1072, b+624, b+608, 1277624172, b+592, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
K:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cs
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if a8 != 58 {
		goto L
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cu
	D = b + 1008
	i = b + 576
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ba != 58 {
		r = i
		goto M
	}
	cv = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cy
	E = f + 16
	Fn2626(m, E, f)
	a = m.M
	r = E
M:
	cz = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(D))) = cA
	m.G0 = f + 32
L:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cC
	Fn2647(m, b+1008, b+560, 106960, 1326392)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cD
	if base.I32_wrap_i64(ae) != 72 {
		goto N
	}
	bc = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	bd = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(dK))+12))
	if bd == bc {
		goto O
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af
	Fn2647(m, b+1056, b+480, 68536, 1326464)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cJ
	Fn1715(m, b+1008, b+464, b+448, b+432)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cL
P:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cU
	goto e
x:
	if w == 0 {
		goto d
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b4
	a0 = Fn2522(m, b+784)
	a = m.M
	if a0 != 0 {
		goto e
	}
	goto d
k:
	if ab != 1 {
		goto Q
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ce == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
		dI = *(*float64)(unsafe.Add(a, uint32(b)+1120))
		dJ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
		*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_add(dI, dJ)
		goto l
	}
Q:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ci
	Fn1534(m, b+1088, b+688, b+672)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto l
J:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cq
	Fn1564(m, b+1072, b+656, 106944, b+640, 1326320, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto K
N:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cW
	Fn2647(m, b+1040, b+544, 68536, 1478600)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c2
	Fn1715(m, b+1104, b+528, b+512, b+496)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto e
O:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	H = 72
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[5]))))
	s = G * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(bg) <= uint32(k) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = k + I
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(k)>>4)))) = uint8(H)
	j = k
S:
	l = F + j
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cN
	J = b + 416
	e = *(*float64)(unsafe.Add(a, uint32(J)))
	ah = *(*int64)(unsafe.Add(a, uint32(J)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto T
	}
	aj = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aj) {
		goto U
	}
	ak = aj
V:
	p = ak
m:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	O = bm + j
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	if p == 0 {
		goto W
	}
	am = p
X:
	*(*int64)(unsafe.Add(a, uint32(O+bl)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(j)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cQ
	Fn1169(m, b+1008, b+400, b+384)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cS
	goto P
R:
	bi = Fn2538(m, I, H)
	a = m.M
	j = bi
	goto S
f:
	p = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto m
T:
	if base.F64_ge(e, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto f
	}
Y:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto n
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
Z:
	p = base.I64_extend_i32_u(N) | -2212217395085312
	goto m
U:
	ak = 9221120237041090560
	goto V
n:
	bj = 0
	K = Fn2516(m, bj, 4)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	t = K + bk
	al = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(e, float64(0))
	if uint64(al) < 4294967296 {
		goto aa
	}
	L = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	N = K
	goto Z
aa:
	L = 1
	goto ab
W:
	am = -2243003720663040
	goto X
y:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	Fn2647(m, b+1008, b+368, 69360, 1478672)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = as
	df = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = di
	Fn1715(m, b+1008, b+352, b+336, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dk
	goto D
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aq
	Fn2647(m, b+1008, b+272, 69360, 1326680)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = x
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = da
	Fn1715(m, b+1008, b+256, b+240, b+224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dc
	goto C
z:
	if ap == 0 {
		goto j
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	bq = Fn2522(m, b+288)
	a = m.M
	if bq == 0 {
		goto j
	}
	goto i
A:
	bz = Fn2538(m, T, S)
	a = m.M
	o = bz
	goto B
E:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	Fn2647(m, b+1008, b+112, 31320, 1478744)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dE
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	Fn1722(m, b+1008, b+96, b+80, b+64, b+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, aQ, b, S, D, E, F, T, aR, aS, aT, i, s, t, U, aU int32
	var V, W, aV, aW, X, G, H, p, Y, aX, aY, Z, aZ, aa, a0, ab int32
	var ac, d, e, c, ad, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, ae, bf, af, ag, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, ah, bs, ai, aj, bt, bu, bv, u, j, k, l, ak, bw int32
	var v, w, x, y, z, n, bx, by, al, am, bz, bA, an, ao, I, ap int32
	var aq, bB, J, bC, bD, bE, bF int32
	var K, L, A, f, ar, as, at, au, bG, bH, bI, N, bJ, bK, o, O float64
	var B, q, bL, bM, av, bN, bO float64
	var g, h, bP, bQ, bR, bS, bT, bU, bV, bW, C, aw, ax, bX, bY, bZ int64
	var b0, b1, P, b2, b3, ay, az, b4, b5, b6, b7, Q, b8, b9, ca, aA int64
	var aB, cb, cc, cd, ce, aC, aD, aE, aF, aG, cf, cg, ch, ci, cj, aH int64
	var ck, cl, aI, aJ, cm, cn, aK, co, cp, cq, cr, cs, R, ct, cu, cv int64
	var aL, aM, cw, cx, cy, cz, cA, cB, aN, aO, cC, cD, aP, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP int64
	_, _, _, _, _ = aU, aW, aX, a3, a5
	r = 0
	aQ = m.G0
	b = aQ - 3072
	m.G0 = b
	S = -1
	D = r
	E = r
	F = r
	K = float64(0)
	T = r
r:
	if S == 1 {
		d = D
		e = E
		c = F
		f = K
		ad = T
		goto f
	}
	if 33030144 <= uint32(b+960) {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aR-(b+960)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = K
	Fn936(m, b+960)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aT + l1
	s = i + 496
	t = i + 488
	L = *(*float64)(unsafe.Add(a, uint32(i)+488))
	A = base.F64_convert_i32_u(l1)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+496)))
	if U != 0 {
		u = U
		j = t
		k = s
		l = i
		o = A
		O = L
		goto h
	}
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = L
	v = t
	w = s
	x = i
	B = A
b:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cB
	y = v
	z = w
	n = x
	q = B
t:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = 4680988786081923072
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	Fn1201(m, b+560, b+168, b+152)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	cE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = q
	if aP != 1 {
		goto i
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	bL = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bM = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(bL, bM)
	al = 1
u:
	av = *(*float64)(unsafe.Add(a, uint32(n)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = av
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(am) & 255
	if al == 0 {
		goto j
	}
	if am&255 != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, bN)
v:
	m.G0 = b + 3072
	return
a:
	bA = int32(m.ExcTag)
	cP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bA == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = base.I64_extend_i32_u(u) & 255
	ak = u & 255
	if uint32(ak) < 6 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(O) == 0)&base.B2i32(ak == 7) != 0 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	if (u|128)&255 == 195 {
		v = j
		w = k
		x = l
		B = o
		goto b
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = o
	cw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aL
	Fn1160(m, b+592, b+200, b+184)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	y = j
	z = k
	n = l
	q = o
	goto t
f:
	if ad != 0 {
		goto y
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Fn1017(m, b+816, b+72, b+56, b+40, b+24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bP = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn2534(m, b+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aU = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = V + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = W
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	if V < aV {
		aa = W
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = A
	aW = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if X <= G {
		Y = G
		goto z
	}
	H = G
A:
	if H != 0 {
		goto B
	}
	p = 8
C:
	if p < X {
		H = p
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = p
	Y = p
z:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = Fn932(m, aY, Y*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = Z
	if Z != 0 {
		goto D
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = a0 + aa*164 + -164
	ac = b + 540
	if ac == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	d = t
	e = s
	c = i
	f = A
	ad = 0
	goto f
D:
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = aZ
	goto k
B:
	p = H << 1
	goto C
E:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bR = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bR
	a5 = 8
	bS = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	Fn2647(m, b+912, b+520, 90888, 1146032)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	Fn1736(m, b+896, b+504)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = C
	aw = 4680983288523784192
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	Fn1196(m, b+880, b+488, b+472)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	bX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	Fn1737(m, b+928, b+456, b+440)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	P = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	if 1 < uint64(P+-1) {
		goto F
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+928))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto l
	}
c:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	if 1 < uint64(Q+-1) {
		goto G
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+896))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto d
	}
H:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d))) = bG
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	be = 0
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	if ae == be {
		goto e
	}
	if uint32(l1) < uint32(ae) {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	af = int32(uint32(l1) >> 5)
	ag = bf + af&134217472 + af&224
	cb = *(*int64)(unsafe.Add(a, uint32(ag)))
	cc = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if cb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cc^-1) == 0 {
		goto e
	}
J:
	bg = *(*int32)(unsafe.Add(a, _consts[16]))
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(bg+int32(uint32(l1)>>9)))) = uint8(bh)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ce
	Fn2647(m, b+672, b+360, 90888, 1146104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	aF = 4680984388035411968
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	Fn1729(m, b+656, b+344, b+328)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = -4616189618054758400
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aG
	cf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if cf != aG {
		goto K
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_gt(bH, float64(-1)) != 0 {
		goto m
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	Fn2647(m, b+864, b+280, 90888, 1146176)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	aJ = 4680987136814481408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aI
	Fn1729(m, b+624, b+264, b+248)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = -4616189618054758400
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aK
	co = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if co != aK {
		goto M
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(bI, float64(-1)) == 0 {
		goto n
	}
	N = float64(90968)
o:
	R = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = N
	ct = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(c)+504)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
N:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	br = 0
	ah = *(*int32)(unsafe.Add(a, _consts[14]))
	if ah == br {
		goto p
	}
	if uint32(l1) < uint32(ah) {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = int32(uint32(l1) >> 5)
	aj = bs + ai&134217472 + ai&224
	cu = *(*int64)(unsafe.Add(a, uint32(aj)))
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	if cu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(cv^-1) == 0 {
		goto p
	}
O:
	bt = *(*int32)(unsafe.Add(a, _consts[16]))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(l1)>>9)))) = uint8(bu)
p:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bK = *(*float64)(unsafe.Add(a, uint32(d)))
	u = bv
	j = d
	k = e
	l = c
	o = f
	O = bK
	goto h
l:
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ay
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ay
	Fn1716(m, b+704, b+408, b+392)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	goto c
F:
	if P == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	ba = Fn2522(m, b+424)
	a = m.M
	if ba == 0 {
		goto c
	}
	goto l
d:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	bd = 195
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bd)
	goto I
G:
	if Q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	bc = Fn2522(m, b+376)
	a = m.M
	if bc != 0 {
		goto H
	}
	goto d
m:
	bm = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(bm)
	aH = 4680985487547039744
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aH
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	bk = Fn2641(m, b+312, b+296)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto L
	}
	goto m
n:
	N = float64(0)
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = f
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cs
	bp = Fn2641(m, b+232, b+216)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != -1 {
		goto n
	}
	N = float64(90968)
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	Fn1534(m, b+848, b+136, b+120)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	al = base.B2i32(cK == 1)
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3056)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3052)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3060)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = q
	cL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	Fn1534(m, l0, b+104, b+88)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto v
w:
	an = int32(cP)
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	I = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = b + 540
	aq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aq == 0 {
		goto q
	}
	if ap == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if bB == ap {
		goto P
	}
	J = 0
Q:
	if J != 0 {
		bO = *(*float64)(unsafe.Add(a, uint32(b)+3064))
		bC = *(*int32)(unsafe.Add(a, uint32(b)+3060))
		bD = *(*int32)(unsafe.Add(a, uint32(b)+3056))
		bE = *(*int32)(unsafe.Add(a, uint32(b)+3052))
		S = J
		D = bD
		E = bE
		F = bC
		K = bO
		T = ao
		goto r
	}
	Fn21(m, I, ao)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	J = aq
	goto Q
}
func Fn543(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a8, a, a9, ba, bb, bc, Q, bd, be, bf, R, S, bg, n, bh, bi int32
	var T, o, p, bj, bk, bl, U, V, bm, W, X, Y, bn, bo, Z, aa int32
	var ab, ac, bp, bq, br, ad, ae, af, q, bs, bt, r, bu, bv, ag, s int32
	var t, bw, bx, by, ah, ai, bz, aj, ak, al, bA, bB, am, an, ao, ap int32
	var bC, bD, bE, aq, ar, as, u, bF, bG, v, bH, at, w, x, bI, bJ int32
	var bK, au, av, aw, bL, bM, bN int32
	var c, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, ax, ay, bY, bZ, b0 int64
	var b1, y, b2, b3, b4, b5, b6, z, A, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, az, cm, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, aA, B int64
	var cH, cI, C, D, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, aB, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, E, aC, F, aD, aE, dk int64
	var dl, dm, dn, do, aF, dp, dq, dr, aG, ds, dt, du int64
	var dv, aH, aI, aJ, aK, aL, aM, aN, dw, d, aO, G, aP, f, aQ, H float64
	var aR, g, aS, I, aT, h, aU, J, aV, dx, aW, aX, dy, e, aY, K float64
	var aZ, i, a0, L, a1, j, a2, N, a3, k, a4, O, a5, dz, l, a6 float64
	var P, a7 float64
	a8 = m.G0
	a = a8 - 2896
	m.G0 = a
	if 33030144 <= uint32(a+848) {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(a9-(a+848)) < 131073 {
		goto c
	}
	Fn936(m, a+848)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	bO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bP
	Fn2647(m, a+704, a+624, 87848, 1371824)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if bc == 7 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = 4607182418800017408
k:
	bQ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bR
	Fn2647(m, a+816, a+608, 87848, 1371896)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bT
	Fn2647(m, a+800, a+592, 87864, 1371968)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bX
	Fn2647(m, a+768, a+576, 87864, 1372040)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+800))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+776))
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+768))
	ay = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if ay != 1 {
		goto l
	}
	n = base.B2i32(ax == 1) & base.F64_eq(aI, aJ)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_s(n)
m:
	y = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = y
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b2
	if 1 < uint64(y+-1) {
		goto n
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+832))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto d
	}
e:
	cH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cI
	Fn2647(m, a+704, a+304, 87864, 1372616)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = C
	aW = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = aW
	if base.I32_wrap_i64(C) != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(aW) == 0 {
		goto f
	}
o:
	ag = 0
	s = ag
	t = ag
	D = C
g:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cK
	Fn2647(m, a+704, a+288, 88064, 1372688)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cL
	aX = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aX
	cM = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cN
	Fn2647(m, a+704, a+272, 88048, 1372760)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if cQ == 1 {
		e = aX
		goto p
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cS
	Fn1034(m, a+704, a+256)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+704))
	e = dy
p:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
r:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if cT == 1 {
		aj = a + 816
		goto s
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cV
	Fn1034(m, a+688, a+240)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aj = a + 688
s:
	i = *(*float64)(unsafe.Add(b, uint32(aj)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
u:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cX
	Fn2647(m, a+704, a+224, 88032, 1372832)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aB
	cY = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cY
	if aB == 1 {
		am = a + 800
		goto v
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c0
	Fn1034(m, a+704, a+208)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	am = a + 704
v:
	j = *(*float64)(unsafe.Add(b, uint32(am)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
x:
	ap = base.I32_wrap_i64(D)
	if ap != 9 {
		goto y
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c2
	Fn1132(m, a+704, a+176)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c4
z:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if c9 == 1 {
		aq = a + 784
		goto A
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = db
	Fn1034(m, a+704, a+160)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aq = a + 704
A:
	k = *(*float64)(unsafe.Add(b, uint32(aq)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
C:
	if ap == 0 {
		goto D
	}
	u = ai | al | t
	dc = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = df
	Fn1564(m, a+704, a+144, 4488, a+128, 1372976, 1)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dj
	Fn2647(m, a+704, a+112, 87832, 1373048)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = E
	aC = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = E
	v = ao | as | s
	F = E & 4294967295
	if F != 7 {
		s = v
		t = u
		D = F
		goto g
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.I32_trunc_sat_f64_u(dz) != 0 {
		s = v
		t = u
		D = F
		goto g
	}
	w = v
	x = u
h:
	bI = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if bI == 0 {
		goto E
	}
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aD
	aE = 4680785926186598400
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aE
	dk = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aD
	Fn1172(m, a+720, a+96, a+80, 1568779969)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+728))
	if dm == 1 {
		au = a + 720
		goto F
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = do
	Fn1034(m, a+688, a+64)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	au = a + 688
F:
	l = *(*float64)(unsafe.Add(b, uint32(au)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	aF = 1
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aF
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_s(aw | w)
	dp = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aF
	Fn1564(m, a+704, a+48, 88032, a+32, 1373120, 1)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aG
	*(*float64)(unsafe.Add(b, uint32(a)+640)) = base.F64_convert_i32_s(x)
	ds = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	dt = *(*int64)(unsafe.Add(b, uint32(l1)))
	du = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a))) = du
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ds
	Fn1564(m, a+704, a+16, 88048, a, 1373192, 1)
	b = m.M
	bM = m.ExcPending
	if bM == 0 {
		m.G0 = a + 2896
		return
	}
a:
	return
j:
	dv = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 2
	Q = base.I32_trunc_sat_f64_u(dv)
	if Q != 0 {
		goto I
	}
	aH = float64(0)
J:
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aH
	if Q == 0 {
		goto m
	}
	goto k
I:
	aH = float64(1)
	goto J
l:
	R = base.I32_wrap_i64(ax)
	S = base.I32_wrap_i64(ay)
	if S&-129 != 67 {
		goto K
	}
	if R&-129 == 67 {
		bY = *(*int64)(unsafe.Add(b, uint32(a)+808))
		*(*int64)(unsafe.Add(b, uint32(a)+568)) = bY
		bZ = *(*int64)(unsafe.Add(b, uint32(a)+800))
		*(*int64)(unsafe.Add(b, uint32(a)+560)) = bZ
		b0 = *(*int64)(unsafe.Add(b, uint32(a)+768))
		*(*int64)(unsafe.Add(b, uint32(a)+544)) = b0
		b1 = *(*int64)(unsafe.Add(b, uint32(a)+776))
		*(*int64)(unsafe.Add(b, uint32(a)+552)) = b1
		bg = Fn2629(m, a+560, a+544)
		b = m.M
		n = bg
		goto b
	}
K:
	if S != R {
		n = 0
		goto b
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(aI) == base.I32_trunc_sat_f64_u(aJ))
	goto b
f:
	at = 0
	w = at
	x = at
	goto h
d:
	b5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = b6
	Fn2647(m, a+704, a+512, 87864, 1372112)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = z
	aM = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = aM
	if base.I32_wrap_i64(z) != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		goto f
	}
L:
	T = 0
	o = T
	p = T
	A = z
i:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = b8
	Fn2647(m, a+704, a+496, 88064, 1372184)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b9
	aN = *(*float64)(unsafe.Add(b, uint32(a)+704))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = aN
	ca = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cb
	Fn2647(m, a+704, a+480, 88048, 1372256)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if ce == 1 {
		d = aN
		goto M
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cg
	Fn1034(m, a+704, a+464)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+704))
	d = dw
M:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
O:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if ch == 1 {
		W = a + 816
		goto P
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cj
	Fn1034(m, a+688, a+448)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	W = a + 688
P:
	f = *(*float64)(unsafe.Add(b, uint32(W)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
R:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cl
	Fn2647(m, a+704, a+432, 88032, 1372328)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = az
	cm = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cm
	if az == 1 {
		Z = a + 800
		goto S
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = co
	Fn1034(m, a+704, a+416)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Z = a + 704
S:
	g = *(*float64)(unsafe.Add(b, uint32(Z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
U:
	ac = base.I32_wrap_i64(A)
	if ac != 9 {
		goto V
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cq
	Fn1132(m, a+784, a+384)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
W:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if cv == 1 {
		ad = a + 784
		goto X
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cx
	Fn1034(m, a+704, a+368)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ad = a + 704
X:
	h = *(*float64)(unsafe.Add(b, uint32(ad)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
Z:
	if ac == 0 {
		goto aa
	}
	q = V | Y | p
	cy = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cB
	Fn1564(m, a+704, a+352, 4488, a+336, 1372472, 1)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cF
	Fn2647(m, a+736, a+320, 87832, 1372544)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cG
	aA = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aA
	r = (af|ab)&1206910976 | o
	B = aA & 4294967295
	if B != 7 {
		o = r
		p = q
		A = B
		goto i
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if base.I32_trunc_sat_f64_u(dx) != 0 {
		o = r
		p = q
		A = B
		goto i
	}
	w = r
	x = q
	goto h
n:
	if y == 0 {
		goto e
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b4
	bh = Fn2522(m, a+528)
	b = m.M
	if bh == 0 {
		goto e
	}
	goto d
aa:
	Fn2536(m, 42, 67584)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		U = 0
		goto ab
	}
	aO = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aO)), d)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ac
	}
	aP = G
ad:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
ab:
	V = U
	goto O
ac:
	aP = base.F64_add(G, aO)
	goto ad
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		X = 0
		goto ae
	}
	aQ = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aQ)), f)
	if base.F64_lt(H, float64(0)) != 0 {
		goto af
	}
	aR = H
ag:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
ae:
	Y = X
	goto R
af:
	aR = base.F64_add(H, aQ)
	goto ag
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aa = 0
		goto ah
	}
	aS = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aS)), g)
	if base.F64_lt(I, float64(0)) != 0 {
		goto ai
	}
	aT = I
aj:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aT))
ah:
	ab = aa
	goto U
ai:
	aT = base.F64_add(I, aS)
	goto aj
V:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = cs
	Fn2647(m, a+704, a+400, 32888, 1372400)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cu
	goto W
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		ae = 0
		goto ak
	}
	aU = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aU)), h)
	if base.F64_lt(J, float64(0)) != 0 {
		goto al
	}
	aV = J
am:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aV))
ak:
	af = ae
	goto Z
al:
	aV = base.F64_add(J, aU)
	goto am
D:
	Fn2536(m, 42, 67584)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ah = 0
		goto an
	}
	aY = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aY)), e)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ao
	}
	aZ = K
ap:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aZ))
an:
	ai = ah
	goto r
ao:
	aZ = base.F64_add(K, aY)
	goto ap
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ak = 0
		goto aq
	}
	a0 = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), a0)), i)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ar
	}
	a1 = L
as:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a1))
aq:
	al = ak
	goto u
ar:
	a1 = base.F64_add(L, a0)
	goto as
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		an = 0
		goto at
	}
	a2 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a2)), j)
	if base.F64_lt(N, float64(0)) != 0 {
		goto au
	}
	a3 = N
av:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
at:
	ao = an
	goto x
au:
	a3 = base.F64_add(N, a2)
	goto av
y:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c6
	Fn2647(m, a+704, a+192, 32888, 1372904)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c8
	goto z
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ar = 0
		goto aw
	}
	a4 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a4)), k)
	if base.F64_lt(O, float64(0)) != 0 {
		goto ax
	}
	a5 = O
ay:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
aw:
	as = ar
	goto C
ax:
	a5 = base.F64_add(O, a4)
	goto ay
E:
	Fn2536(m, 42, 67584)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		av = 0
		goto az
	}
	a6 = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a6)), l)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aA
	}
	a7 = P
aB:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
az:
	aw = av
	goto H
aA:
	a7 = base.F64_add(P, a6)
	goto aB
}
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, b, bL, bM, L, N, x, o, bN, bO, bP, bQ, c, bR, p, O int32
	var P, bS, Q, bT, R, y, bU, bV, S, bW, T, d, U, bX, V, bY int32
	var k, e, bZ, W, b0, X, Y, b1, b2, b3, Z, b4, aa, b5, b6, ab int32
	var b7, ac, ad, b8, b9, ca, ae, cb, af, ag, cc, ah, cd, ai, ce, aj int32
	var ak, cf, al, am, z, q, cg, ch, ci, cj, r, ck, cl, s, an, ao int32
	var ap, f, cm, cn, aq, co, cp, h, cq, l, A, ar, B, cr, cs, ct int32
	var C, D, E, cu, cv, as, at, cw, au, cx, av, aw, F, t, cy, cz int32
	var cA, cB, u, cC, cD, v, ax, ay, az, j, cE, cF, aA, cG, cH, i int32
	var cI, n, G, aB, H, cJ, cK, cL, I, J, K, cM, cN, aC, aD, cO int32
	var cP, aE, cQ, aF, aG, cR, cS, cT, cU, aH, cV, aI, aJ, cW, cX, cY int32
	var cZ, aK, c0, aL, aM, c1, c2, c3, c4, aN, c5, aO, aP, c6, c7, c8 int32
	var c9, aQ, da, aR, aS, db, dc, dd, de, df, aT, dg, aU, dh, di, dj int32
	var aV, dk, aW, dl, dm, dn, aX, do, aY, dp, dq, dr, aZ, ds, a0, dt int32
	var du, dv, a1, dw, a2, dx, dy, dz, a3, dA, a4, dB, dC, dD, a5, dE int32
	var a6, dF, dG, dH, a7, dI, a8, dJ, dK, dL, a9, dM, ba, dN, dO, dP int32
	var bb, dQ, bc, dR, dS, bd, be, dT, bf, dU, dV, dW, bg, dX, bh, dY int32
	var dZ, d0, bi, d1, bj, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei int32
	var bk, bl, ej, ek, el, em, w, bm, en, bn, bo, eo, bp, ep, eq, er int64
	var es, bq, br, bs, et, bt, eu, ev, ew, bu, ex, ey, bv, bw, bx, ez int64
	var eA, by, bz, bA, eB, eC, bB, bC, bD, eD, eE, eF, eG, bE, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, bF, bG, f3, f4, bH int64
	var f5, g, bI, bJ, f6, f7, f8, f9, ga, gb float64
	bK = m.G0
	b = bK - 2896
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bL-(b+848)) < 131073 {
		goto g
	}
	Fn936(m, b+848)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bk
	L = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[5]))))
	x = L * 12
	o = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	if uint32(bN) <= uint32(o) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[6]))) = o + N
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = 37
	*(*uint8)(unsafe.Add(a, uint32(bO+int32(uint32(o)>>4)))) = uint8(bP)
	c = o
k:
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bR+c))) = l1
	p = c + 32
	O = 0
l:
	P = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bS + p
	*(*uint8)(unsafe.Add(a, uint32(Q+-16))) = uint8(P)
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(Q+-24))) = bl
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	R = bT + p
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(R+-8))) = bl
	y = O + 2
	if 6 != y {
		p = p + 32
		O = y
		goto l
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	S = bV + c + y<<4
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+16)) = uint8(bU)
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bW+c)+4)) = 7
	T = 0
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	U = Fn2516(m, T, 6)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	V = U + bX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V))) = d + 107
	bY = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + k
	bZ = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bZ)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_convert_i32_u(U)
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	if W == bY {
		goto h
	}
	if uint32(c) < uint32(W) {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[15]))
	X = int32(uint32(c) >> 5)
	Y = b0 + X&134217472 + X&224
	ej = *(*int64)(unsafe.Add(a, uint32(Y)))
	ek = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if ej&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ek^-1) == 0 {
		goto h
	}
m:
	b1 = *(*int32)(unsafe.Add(a, _consts[16]))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(c)>>9)))) = uint8(b2)
h:
	b3 = 0
	Z = Fn2516(m, b3, 6)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Z + b4
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aa))) = d + 110
	b5 = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(b5)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(Z)
	b6 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	if ab == b6 {
		goto i
	}
	if uint32(c) < uint32(ab) {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[15]))
	ac = int32(uint32(c) >> 5)
	ad = b7 + ac&134217472 + ac&224
	el = *(*int64)(unsafe.Add(a, uint32(ad)))
	em = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if el&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(em^-1) == 0 {
		goto i
	}
n:
	b8 = *(*int32)(unsafe.Add(a, _consts[16]))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(c)>>9)))) = uint8(b9)
i:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = k + ca
	f5 = *(*float64)(unsafe.Add(a, uint32(ae)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = f5
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = w
	en = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = en
	Fn1726(m, b+832, b+624, b+608)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = 0
	ag = Fn2516(m, af, 6)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = ag + cc
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah))) = d + 108
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 6
	g = base.F64_convert_i32_u(ag)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = g
	cd = 0
	ai = Fn2516(m, cd, 6)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = ai + ce
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aj))) = d + 109
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	bI = base.F64_convert_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = bI
	ak = b + 784
	cf = 16
	al = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[5]))))
	z = al * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	if uint32(cg) <= uint32(q) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6]))) = q + am
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	ci = 7
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(q)>>4)))) = uint8(ci)
	r = q
p:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(r)
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	s = cl + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cf)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ck)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	an = r + 16
	ao = 2147483647
	if uint32(an) < uint32(ao) {
		goto q
	}
	ap = ao
r:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ap
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	f = k + base.I32_trunc_sat_f64_u(bJ)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 434041037028460038
	cm = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+88)) = uint8(cm)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bI
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = g
	*(*float64)(unsafe.Add(a, uint32(f)+96)) = g
	cn = 9
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cn)
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	if aq != 0 {
		goto s
	}
	co = 0
	cp = m.G0
	h = cp - 32
	m.G0 = h
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[21])))
	A = Fn2607(m, l, l)
	a = m.M
	ar = l << 3
	if ar == co {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*int32)(unsafe.Add(a, uint32(B+A)+4))
	base.MemoryCopy(m, B+cr, B+72360, ar)
t:
	if l < 1 {
		goto u
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	C = 72360
	D = cs
	E = ct
v:
	bn = *(*int64)(unsafe.Add(a, uint32(E+C)))
	if bn&-8796093022208 != -1618481116086272 {
		as = E
		goto w
	}
	cu = Fn2616(m, base.I32_wrap_i64(bn))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(cu)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bo
	eo = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = eo
	Fn2613(m, A, D, h)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	as = cv
w:
	at = D + 1
	if l != at {
		C = C + 8
		D = at
		E = as
		goto v
	}
u:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(A)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bp
	ep = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = er
	Fn1489(m, b+720, b+592, 1054808, b+576)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
x:
	es = *(*int64)(unsafe.Add(a, uint32(b)+792))
	au = b + 768
	cx = 3
	av = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[5]))))
	F = av * 12
	t = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6])))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	if uint32(cy) <= uint32(t) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[6]))) = t + aw
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	cA = 7
	*(*uint8)(unsafe.Add(a, uint32(cz+int32(uint32(t)>>4)))) = uint8(cA)
	u = t
z:
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_convert_i32_u(u)
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	v = cD + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(cx)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ax = u + 16
	ay = 2147483647
	if uint32(ax) < uint32(ay) {
		goto A
	}
	az = ay
B:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = az
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = k + base.I32_trunc_sat_f64_u(f6)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(es)
	cE = 1793
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(cE)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bJ
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bq
	cF = 3
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cF)
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if aA != 0 {
		goto C
	}
	cG = 0
	cH = m.G0
	i = cH - 32
	m.G0 = i
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[24])))
	G = Fn2607(m, n, n)
	a = m.M
	aB = n << 3
	if aB == cG {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+cJ, H+72480, aB)
D:
	if n < 1 {
		goto E
	}
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	I = 72480
	J = cK
	K = cL
F:
	br = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if br&-8796093022208 != -1618481116086272 {
		aC = K
		goto G
	}
	cM = Fn2616(m, base.I32_wrap_i64(br))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(cM)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bs
	et = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = et
	Fn2613(m, G, J, i)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cN
G:
	aD = J + 1
	if n != aD {
		I = I + 8
		J = aD
		K = aC
		goto F
	}
E:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(G)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	eu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ew
	Fn1489(m, b+720, b+560, 1054880, b+544)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
H:
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = f7
	if uint32(base.I32_wrap_i64(bu)) < 3 {
		goto b
	}
	cP = 0
	aE = *(*int32)(unsafe.Add(a, _consts[14]))
	if aE == cP {
		goto b
	}
	if uint32(c) < uint32(aE) {
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = int32(uint32(c) >> 5)
	aG = cQ + aF&134217472 + aF&224
	ex = *(*int64)(unsafe.Add(a, uint32(aG)))
	ey = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	if ex&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ey^-1) == 0 {
		goto b
	}
I:
	cR = *(*int32)(unsafe.Add(a, _consts[16]))
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(cR+int32(uint32(c)>>9)))) = uint8(cS)
b:
	bv = 4679351613268164608
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bw
	Fn1470(m, b+720, b+528)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(bx)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = f8
	if uint32(base.I32_wrap_i64(bx)) < 3 {
		goto c
	}
	cU = 0
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	if aH == cU {
		goto c
	}
	if uint32(c) < uint32(aH) {
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	aI = int32(uint32(c) >> 5)
	aJ = cV + aI&134217472 + aI&224
	ez = *(*int64)(unsafe.Add(a, uint32(aJ)))
	eA = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	if ez&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eA^-1) == 0 {
		goto c
	}
J:
	cW = *(*int32)(unsafe.Add(a, _consts[16]))
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(c)>>9)))) = uint8(cX)
c:
	by = 4679718850151841792
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn1470(m, b+720, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = f9
	if uint32(base.I32_wrap_i64(bA)) < 3 {
		goto d
	}
	cZ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[14]))
	if aK == cZ {
		goto d
	}
	if uint32(c) < uint32(aK) {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[15]))
	aL = int32(uint32(c) >> 5)
	aM = c0 + aL&134217472 + aL&224
	eB = *(*int64)(unsafe.Add(a, uint32(aM)))
	eC = *(*int64)(unsafe.Add(a, uint32(aM)+16))
	if eB&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eC^-1) == 0 {
		goto d
	}
K:
	c1 = *(*int32)(unsafe.Add(a, _consts[16]))
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(c)>>9)))) = uint8(c2)
d:
	bB = 4679720499419283456
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	Fn1470(m, b+720, b+496)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ga = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ga
	if uint32(base.I32_wrap_i64(bD)) < 3 {
		goto e
	}
	c4 = 0
	aN = *(*int32)(unsafe.Add(a, _consts[14]))
	if aN == c4 {
		goto e
	}
	if uint32(c) < uint32(aN) {
		goto L
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[15]))
	aO = int32(uint32(c) >> 5)
	aP = c5 + aO&134217472 + aO&224
	eD = *(*int64)(unsafe.Add(a, uint32(aP)))
	eE = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	if eD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eE^-1) == 0 {
		goto e
	}
L:
	c6 = *(*int32)(unsafe.Add(a, _consts[16]))
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(c)>>9)))) = uint8(c7)
e:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eG
	Fn2647(m, b+816, b+480, 69200, 1094480)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+96)) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(e)+88)) = gb
	if uint32(base.I32_wrap_i64(bE)) < 3 {
		goto f
	}
	c9 = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if aQ == c9 {
		goto f
	}
	if uint32(c) < uint32(aQ) {
		goto M
	}
	da = *(*int32)(unsafe.Add(a, _consts[15]))
	aR = int32(uint32(c) >> 5)
	aS = da + aR&134217472 + aR&224
	eH = *(*int64)(unsafe.Add(a, uint32(aS)))
	eI = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if eH&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(eI^-1) == 0 {
		goto f
	}
M:
	db = *(*int32)(unsafe.Add(a, _consts[16]))
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(c)>>9)))) = uint8(dc)
f:
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd == 0 {
		goto N
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eM
	Fn1564(m, b+720, b+464, 72552, b+448, 1094552, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eO
	df = 0
	aT = Fn2516(m, df, 6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = aT + dg
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 112
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aT)
	dh = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dh == 0 {
		goto O
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eS
	Fn1564(m, b+720, b+432, 72616, b+416, 1094624, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eU
	dj = 0
	aV = Fn2516(m, dj, 6)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = aV + dk
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + 113
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aV)
	dl = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dl == 0 {
		goto P
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eY
	Fn1564(m, b+720, b+400, 72680, b+384, 1094912, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e0
	dn = 0
	aX = Fn2516(m, dn, 6)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = aX + do
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = d + 114
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aX)
	dp = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dp == 0 {
		goto Q
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e4
	Fn1564(m, b+720, b+368, 72816, b+352, 1095560, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e6
	dr = 0
	aZ = Fn2516(m, dr, 6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = aZ + ds
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a0))) = d + 115
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aZ)
	dt = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dt == 0 {
		goto R
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fa
	Fn1564(m, b+720, b+336, 72832, b+320, 1095848, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fc
	dv = 0
	a1 = Fn2516(m, dv, 6)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = a1 + dw
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a2))) = d + 116
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a1)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dx == 0 {
		goto S
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fg
	Fn1564(m, b+720, b+304, 72888, b+288, 1096064, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fi
	dz = 0
	a3 = Fn2516(m, dz, 6)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = a3 + dA
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a4))) = d + 117
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a3)
	dB = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dB == 0 {
		goto T
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fm
	Fn1564(m, b+720, b+272, 72904, b+256, 1097216, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fo
	dD = 0
	a5 = Fn2516(m, dD, 6)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = a5 + dE
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a6))) = d + 118
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a5)
	dF = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dF == 0 {
		goto U
	}
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fs
	Fn1564(m, b+720, b+240, 73128, b+224, 1098296, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fu
	dH = 0
	a7 = Fn2516(m, dH, 6)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = a7 + dI
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a8))) = d + 119
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a7)
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dJ == 0 {
		goto V
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fy
	Fn1564(m, b+720, b+208, 73200, b+192, 1099880, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fA
	dL = 0
	a9 = Fn2516(m, dL, 6)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = a9 + dM
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ba))) = d + 120
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a9)
	dN = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dN == 0 {
		goto W
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fE
	Fn1564(m, b+720, b+176, 73376, b+160, 1101032, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fG
	dP = 0
	bb = Fn2516(m, dP, 6)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = bb + dQ
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bc))) = d + 121
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bb)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dR == 0 {
		goto X
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fK
	Fn1564(m, b+720, b+144, 73456, b+128, 1101248, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fM
	bd = 0
	be = Fn2516(m, bd, 6)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = be + dT
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf))) = d + 122
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(be)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dU == 0 {
		goto Y
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fQ
	Fn1564(m, b+720, b+112, 73480, b+96, 1101320, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fS
	dW = 0
	bg = Fn2516(m, dW, 6)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = bg + dX
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bh))) = d + 123
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bg)
	dY = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if dY == 0 {
		goto Z
	}
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	Fn1564(m, b+720, b+80, 73512, b+64, 1101536, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fY
	d0 = 0
	bi = Fn2516(m, d0, 6)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = bi + d1
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bj))) = d + 124
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(bi)
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if d2 == 0 {
		goto aa
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f2
	Fn1564(m, b+720, b+48, 73528, b+32, 1101752, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bF
	bG = 4679587458512322560
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bG
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f3
	Fn1564(m, b+720, b+16, 70576, b, 1101824, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
		*(*int64)(unsafe.Add(a, uint32(l0))) = bH
		m.G0 = b + 2896
		return
	}
a:
	return
j:
	bQ = Fn2538(m, N, 37)
	a = m.M
	c = bQ
	goto k
o:
	cj = Fn2538(m, am, 7)
	a = m.M
	r = cj
	goto p
q:
	ap = an
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aq)
	goto x
y:
	cB = Fn2538(m, aw, 7)
	a = m.M
	u = cB
	goto z
A:
	az = ax
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aA)
	goto H
aa:
	Fn2536(m, 42, 67584)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn2536(m, 42, 67584)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2536(m, 42, 67584)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2536(m, 42, 67584)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2536(m, 42, 67584)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2536(m, 42, 67584)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2536(m, 42, 67584)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2536(m, 42, 67584)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2536(m, 42, 67584)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn2536(m, 42, 67584)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2536(m, 42, 67584)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2536(m, 42, 67584)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2536(m, 42, 67584)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2536(m, 42, 67584)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aR, b, aS, aT, i, d, aU, aV, u, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, v, a6, a7, a8, a9, K, ba, L, N, w, l, bb, bc int32
	var bd, be, n, bf, bg, o, O, P, Q, h, bh, bi, R, bj, bk, f int32
	var bl, j, x, S, y, bm, bn, bo, z, A, B, bp, bq, T, U, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, V, bF, W int32
	var X, C, p, bG, bH, bI, bJ, q, bK, bL, r, Y, Z, aa, e, bM int32
	var bN, bO, ab, bP, bQ, g, bR, k, D, ac, E, bS, bT, bU, F, G int32
	var H, bV, bW, ad, ae, bX, bY, bZ int32
	var c, af, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ag, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, I, cp, cq, cr int64
	var ah, ai, cs, ct, cu, aj, ak, cv, cw, al, cx, cy, am, an, cz, cA int64
	var cB, cC, cD, cE, cF, cG, s, ao, cH, cI, cJ, cK, ap, aq, cL, ar int64
	var cM, cN, cO, cP, t, cQ, cR, cS, cT, cU, as, cV, cW, cX, J, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, at, au, c7, c8, c9, da, db, dc int64
	var av, aw, ax, dd, de, df, ay, az, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, aA, aB, dv, aC, dw, dx, dy, aD, aE int64
	var dz, dA, dB, dC, dD, dE, aF int64
	var aG, dF, dG, aH, aI, aJ, aK, aL, aM, dH, aN, aO, dI, dJ, dK, dL float64
	var aP, aQ, dM, dN, dO float64
	aR = m.G0
	b = aR - 5328
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aS-(b+1184)) < 131073 {
		goto g
	}
	Fn936(m, b+1184)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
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
	aG = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	dF = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = af
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b0
	Fn2647(m, b+1136, b+832, 72336, 1305224)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b8
	Fn1722(m, b+3280, b+816, b+800, b+784, b+768)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	dG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dG
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto n
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto h
	}
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bZ == 0 {
		goto o
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
p:
	m.G0 = b + 5328
	return
a:
	return
h:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ag+-1) {
		goto q
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto i
	}
	goto b
n:
	if u&255 == 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ca
	aW = Fn2522(m, b+752)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto h
i:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ce
	Fn165(m, b+1168, l1, b+720)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	Fn2647(m, b+1152, b+704, 104504, 1305296)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ck
	Fn187(m, b+1088, l1, b+688)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = co
	Fn1713(m, b+1072, b+672, b+656)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = I
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cp
	if 1 < uint64(I+-1) {
		goto r
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) != 1 {
		goto c
	}
	goto b
q:
	if ag == 0 {
		goto b
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	aX = Fn2522(m, b+736)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto i
c:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	Fn2647(m, b+3280, b+624, 97912, 1305368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ct
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 33030144 <= uint32(b+3280) {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a4-(b+3280)) < 131073 {
		goto j
	}
	Fn936(m, b+3280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
j:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aj
	v = base.I32_wrap_i64(cu)
	if v < 6 {
		goto d
	}
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dH) == 0) != 0 {
		goto d
	}
	if v|128 == 195 {
		goto d
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ak
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cw
	al = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ak
	Fn1160(m, b+3264, b+608, b+592)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
s:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = am
	an = 4681497859965583360
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cA
	Fn1201(m, b+1056, b+576, b+560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	Fn1715(m, b+3280, b+544, b+528, b+512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = s
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	if 1 < uint64(s+-1) {
		goto t
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) != 1 {
		goto e
	}
k:
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	du = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	V = b + 1024
	bF = 4
	W = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[5]))))
	C = W * 12
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6])))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	if uint32(bG) <= uint32(p) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[6]))) = p + X
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	bI = 7
	*(*uint8)(unsafe.Add(a, uint32(bH+int32(uint32(p)>>4)))) = uint8(bI)
	q = p
v:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_convert_i32_u(q)
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	r = bL + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(bF)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	Y = q + 16
	Z = 2147483647
	if uint32(Y) < uint32(Z) {
		goto w
	}
	aa = Z
x:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e = i + base.I32_trunc_sat_f64_u(dO)
	bM = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(du)
	bN = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(bN)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = dN
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4679756233547186176
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	bO = 4
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bO)
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if ab != 0 {
		goto y
	}
	bP = 0
	bQ = m.G0
	g = bQ - 32
	m.G0 = g
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	D = Fn2607(m, k, k)
	a = m.M
	ac = k << 3
	if ac == bP {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	base.MemoryCopy(m, E+bS, E+104832, ac)
z:
	if k < 1 {
		goto A
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	F = 104832
	G = bT
	H = bU
B:
	aA = *(*int64)(unsafe.Add(a, uint32(H+F)))
	if aA&-8796093022208 != -1618481116086272 {
		ad = H
		goto C
	}
	bV = Fn2616(m, base.I32_wrap_i64(aA))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(bV)
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aB
	dv = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = dv
	Fn2613(m, D, G, g)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = bW
C:
	ae = G + 1
	if k != ae {
		F = F + 8
		G = ae
		H = ad
		goto B
	}
A:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dy
	Fn1489(m, b+3280, b+64, 1067984, b+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
D:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aE
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dC
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1720(m, b+3280, b+32, b+16, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
r:
	if I == 0 {
		goto c
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	a2 = Fn2522(m, b+640)
	a = m.M
	if a2 != 0 {
		goto b
	}
	goto c
d:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cy
	goto s
e:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cJ
	dI = *(*float64)(unsafe.Add(a, uint32(d)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = dI
	dJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	K = b + 1008
	ba = 3
	L = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[5]))))
	w = L * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if uint32(bb) <= uint32(l) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6]))) = l + N
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = 7
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(l)>>4)))) = uint8(bd)
	n = l
F:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_convert_i32_u(n)
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	o = bg + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ba)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	O = n + 16
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto G
	}
	Q = P
H:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	h = i + base.I32_trunc_sat_f64_u(dK)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cK)
	bh = 49922
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bh)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dJ
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4681935465593438208
	bi = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bi)
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if R != 0 {
		goto I
	}
	bj = 0
	bk = m.G0
	f = bk - 32
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	x = Fn2607(m, j, j)
	a = m.M
	S = j << 3
	if S == bj {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bm, y+104792, S)
J:
	if j < 1 {
		goto K
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	z = 104792
	A = bn
	B = bo
L:
	ap = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ap&-8796093022208 != -1618481116086272 {
		T = B
		goto M
	}
	bp = Fn2616(m, base.I32_wrap_i64(ap))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(bp)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	cL = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = cL
	Fn2613(m, x, A, f)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	T = bq
M:
	U = A + 1
	if j != U {
		z = z + 8
		A = U
		B = T
		goto L
	}
K:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(x)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ar
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cO
	Fn1489(m, b+3280, b+480, 1067912, b+464)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
N:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = t
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = t
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cU
	Fn1722(m, l4, b+448, b+432, b+416, b+400)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dL = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dL
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	Fn1713(m, l5, b+384, b+368)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cY
	if 1 < uint64(J+-1) {
		goto O
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l5)))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto l
	}
f:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c6
	Fn2647(m, b+960, b+304, 69760, 1305440)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	at = 4679756233547186176
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = au
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = da
	Fn1715(m, b+3280, b+288, b+272, b+256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dc
	if 33030144 <= uint32(b+3280) {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(by-(b+3280)) < 131073 {
		goto m
	}
	Fn936(m, b+3280)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
m:
	dM = *(*float64)(unsafe.Add(a, uint32(d)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = dM
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = av
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aw
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ax
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	df = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	Fn1718(m, b+3232, b+240, b+224, b+208)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ay = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = az
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	Fn300(m, b+3280, l1, b+192, b+176, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	Fn2647(m, b+944, b+144, 88288, 1305512)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	Fn2647(m, b+928, b+128, 97312, 1305584)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	Fn1715(m, b+1040, b+112, b+96, b+80)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto k
t:
	if s == 0 {
		goto e
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	a9 = Fn2522(m, b+496)
	a = m.M
	if a9 != 0 {
		goto k
	}
	goto e
E:
	be = Fn2538(m, N, 7)
	a = m.M
	n = be
	goto F
G:
	Q = O
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(R)
	goto N
l:
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	Fn558(m, b+976, b+336, b+320)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto f
O:
	if J == 0 {
		goto f
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c0
	bu = Fn2522(m, b+352)
	a = m.M
	if bu == 0 {
		goto f
	}
	goto l
u:
	bJ = Fn2538(m, X, 7)
	a = m.M
	q = bJ
	goto v
w:
	aa = Y
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ab)
	goto D
o:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto p
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, a8, b, Z, g, aa, o, p, H, a9, ba, ab, bb, ac, ad, I int32
	var v, bc, bd, be, bf, w, bg, bh, x, ae, af, ag, c, d, bi, bj int32
	var bk, bl, ah, bm, bn, i, bo, q, J, ai, K, bp, bq, br, L, N int32
	var O, bs, bt, aj, ak, bu, bv, bw, bx, by, bz, bA, bB, bC, al, am int32
	var bD, bE, an, P, Q, r, ao, bF, bG, ap, bH, aq, bI, ar, as, y int32
	var z, at, R, bJ, au, bK, bL, av, S, T, s, aw, bM, bN, ax, bO int32
	var ay, bP, az, aA, e, f, aB, bQ, bR, bS, bT, A, bU, bV, bW, t int32
	var k, bX, j, aC, aD, bY, B, bZ, b0, b1, b2, b3, b4, C, D, b5 int32
	var b6, b7, l, n, b8, b9, ca, cb, cc, cd, ce, cf, aE, aF, U, aG int32
	var aH, cg, V, ch, ci, cj int32
	var h, ck, cl, cm, u, cn, aI, aJ, co, aK, cp, cq, cr, cs, ct, cu int64
	var cv, aL, cw, cx, cy, cz, cA, cB, cC, cD, aM, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, W, aN, cM, cN, X, Y, E, aO, aP, cO, cP, aQ, aR int64
	var cQ, cR, cS, cT, cU, cV, aS, F, cW, cX, cY, cZ, c0, aT, c1, c2 int64
	var aU, aV, c3, c4, c5, c6, c7, c8, aW, aX, aY, c9, aZ, da, db, dc int64
	var dd, de, a0, a1, a2, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, a3, a4, a5, dJ, dK, dL, dM, a6, a7, dN, dO, dP, dQ float64
	var dR, dS, dT float64
	_, _, _, _, _, _, _, _ = bE, bF, bJ, bL, bM, b0, b2, b3
	G = 0
	a8 = m.G0
	b = a8 - 5280
	m.G0 = b
	Z = 33030144
	g = b + 1112
	aa = -1
	o = G
	p = G
	H = G
s:
	switch aa + -1 {
	case 0:
		y = o
		z = p
		at = H
		goto g
	case 1:
		e = o
		f = p
		aB = H
		goto h
	default:
	}
	if uint32(Z) <= uint32(b+1136) {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a9-(b+1136)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = p
	Fn936(m, b+1136)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h
	dG = *(*float64)(unsafe.Add(a, uint32(l5)))
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = o
	ab = b + 1088
	bb = 7
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[5]))))
	I = ac * 12
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(bc) <= uint32(v) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = v + ad
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	be = 7
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(v)>>4)))) = uint8(be)
	w = v
u:
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_convert_i32_u(w)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	x = bh + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(bb)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bg)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	ae = w + 16
	af = 2147483647
	if uint32(ae) < uint32(af) {
		goto v
	}
	ag = af
w:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ag
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	d = c + base.I32_trunc_sat_f64_u(dH)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ck)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = u
	bi = 1793
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(bi)
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = dI
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cn)
	bj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bj)
	bk = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = u
	bl = 7
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bl)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if ah != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	bm = 0
	bn = m.G0
	i = bn - 32
	m.G0 = i
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[40])))
	J = Fn2607(m, q, q)
	a = m.M
	ai = q << 3
	if ai == bm {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, uint32(K+J)+4))
	base.MemoryCopy(m, K+bp, K+100008, ai)
y:
	if q < 1 {
		goto z
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 100008
	N = bq
	O = br
A:
	aI = *(*int64)(unsafe.Add(a, uint32(O+L)))
	if aI&-8796093022208 != -1618481116086272 {
		aj = O
		goto B
	}
	bs = Fn2616(m, base.I32_wrap_i64(aI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(bs)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aJ
	co = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = co
	Fn2613(m, J, N, i)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bt
B:
	ak = N + 1
	if q != ak {
		L = L + 8
		N = ak
		O = aj
		goto A
	}
z:
	m.G0 = i + 32
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aK
	*(*float64)(unsafe.Add(a, uint32(b)+1000)) = base.F64_convert_i32_u(J)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	Fn1489(m, b+984, b+656, 1063880, b+640)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
C:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cv
	Fn744(m, b+3184, l1, b+624)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if 1 < uint64(aL+-1) {
		goto D
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cD
	Fn2647(m, b+952, b+560, 87848, 1263032)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aM
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+952))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cF
	Fn2647(m, b+936, b+544, 88064, 1263104)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	if cG != 1 {
		goto b
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+936))
	if base.F64_ne(dJ, float64(0)) != 0 {
		goto b
	}
	if base.I32_wrap_i64(aM) != 7 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto F
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	Fn2647(m, b+1104, b+528, 88064, 1263176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if cJ != 1 {
		goto b
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	if base.F64_ne(dK, float64(0)) != 0 {
		goto b
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	Fn2647(m, b+920, b+512, 89192, 1263248)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	aN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	if base.I32_wrap_i64(W) != 7 {
		goto G
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(dL) == 0 {
		goto b
	}
G:
	bC = 0
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = al + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bC
	bD = *(*int32)(unsafe.Add(a, _consts[10]))
	if al < bD {
		aq = am
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	bE = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	if an <= P {
		ao = P
		goto H
	}
	Q = P
I:
	if Q != 0 {
		goto J
	}
	r = 8
K:
	if r < an {
		Q = r
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = r
	ao = r
H:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = Fn932(m, bG, ao*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = ap
	if ap != 0 {
		goto L
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 5280
	return
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
m:
	goto N
a:
	cf = int32(m.ExcTag)
	dF = int64(m.ExcVals[0])
	m.ExcPending = 0
	if cf == 0 {
		goto O
	}
	m.ExcPending = 1
P:
	return
n:
	if uint32(Z) <= uint32(b+3216) {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b8-(b+3216)) < 131073 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	Fn936(m, b+3216)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	Fn381(m, b+3200, l1, b+160, b+144, b+128, b+112)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	Fn733(m, l4, l1, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cc != 7 {
		goto Q
	}
	dT = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto m
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
	Fn749(m, b+696, l1, b+80, b+64, b+48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	Fn750(m, b+680, l1, b+32, b+16, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto M
b:
	l = c
	n = g
	goto n
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if b5 != 1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = D
	df = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	Fn2534(m, b+176)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = b4 + -2
	C = e
	D = f
	goto e
S:
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = R + -1
	a1 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	a2 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 1
	C = y
	D = z
	goto e
h:
	if aB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cN
	Fn2647(m, b+904, b+496, 89216, 1263320)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Y
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cP
	Fn1722(m, b+1016, b+480, b+464, b+448, b+432)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aQ
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	Fn1564(m, b+856, b+416, 90432, b+400, 1063952, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	Fn1564(m, b+840, b+384, 90456, b+368, 1064024, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	A = e + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(A)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	dM = *(*float64)(unsafe.Add(a, uint32(A)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = dM
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = F
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn1722(m, b+824, b+352, b+336, b+320, b+304)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	if 1 < uint64(aT+-1) {
		goto T
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+824))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) == 1 {
		goto p
	}
	goto c
g:
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	if at != 0 {
		goto S
	}
	bJ = 0
	au = R + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = au
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	if R < bK {
		ay = au
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = z
	bL = 0
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	if av <= S {
		aw = S
		goto U
	}
	T = S
V:
	if T != 0 {
		goto W
	}
	s = 8
X:
	if s < av {
		T = s
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = s
	aw = s
U:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = Fn932(m, bN, aw*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = ax
	if ax != 0 {
		goto Y
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bf = Fn2538(m, ad, 7)
	a = m.M
	w = bf
	goto u
v:
	ag = ae
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ah)
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cB
	Fn748(m, b+968, l1, b+592, b+576)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto m
D:
	if aL == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = g
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cx
	bw = Fn2522(m, b+608)
	a = m.M
	if bw == 0 {
		goto k
	}
	goto j
l:
	bI = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = bI + aq*164 + -164
	as = b + 676
	if as == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	y = c
	z = g
	at = 0
	goto g
L:
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = bH
	goto l
J:
	r = Q << 1
	goto K
Z:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	az = bP + ay*164 + -164
	aA = b + 676
	if aA == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	e = y
	f = z
	aB = 0
	goto h
Y:
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = bO
	goto q
W:
	s = T << 1
	goto X
aa:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aU
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c5
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aV
	Fn381(m, b+776, l1, b+272, b+256, b+240, b+224)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(A)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	dN = *(*float64)(unsafe.Add(a, uint32(A)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+744)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aY
	t = b + 208
	k = b + 192
	bX = m.G0
	j = bX - 32
	m.G0 = j
	aZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if aZ != 1 {
		goto ab
	}
	da = *(*int64)(unsafe.Add(a, uint32(k)+8))
	dO = *(*float64)(unsafe.Add(a, uint32(t)))
	dP = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(da == 1) & base.F64_eq(dO, dP)
f:
	m.G0 = j + 32
	if B == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	Fn452(m, b+728, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ac:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = b1 + -2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 0
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	dS = *(*float64)(unsafe.Add(a, uint32(b)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1048)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 2
	C = e
	D = f
	goto e
T:
	if aT == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = f
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c2
	bV = Fn2522(m, b+288)
	a = m.M
	if bV == 0 {
		goto c
	}
	goto p
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = base.I32_wrap_i64(aZ)
	if aD&-129 != 67 {
		goto ad
	}
	if aC&-129 == 67 {
		db = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = db
		dc = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = dc
		dd = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(j))) = dd
		de = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = de
		bY = Fn2629(m, j+16, j)
		a = m.M
		B = bY
		goto f
	}
ad:
	if aD != aC {
		B = 0
		goto f
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(t)))
	dR = *(*float64)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(dQ) == base.I32_trunc_sat_f64_u(dR))
	goto f
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if b7 != 2 {
		l = C
		n = D
		goto n
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto d
O:
	aE = int32(dF)
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = b + 676
	aH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aH == 0 {
		goto r
	}
	if aG == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if cg == aG {
		goto ae
	}
	V = 0
af:
	if V != 0 {
		ch = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		ci = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		aa = V
		o = ch
		p = ci
		H = aF
		goto s
	}
	Fn21(m, U, aF)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	V = aH
	goto af
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bw, b, bx, by, bz, bA, bB, bC, bD, bE, S, T, U, bF, V, W int32
	var X, bG, Y, Z, aa, bH, bI, bJ, ab, ac, ad, bK, ae, af, bL, bM int32
	var c, t, ag, bN, u, bO, ah, ai, bP, aj, ak, al, bQ, y, bR, bS int32
	var am, an, bT, bU, ao, bV, ap, bW, bX, aq, ar, bY, bZ, as, at, b0 int32
	var au, av, aw, b1, b2, ax, ay, b3, az, aA, aB, b4, v, w, b5, b6 int32
	var b7, b8, b9 int32
	var d, ca, cb, aC, cc, cd, ce, cf, aD, aE, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, s, cq, cr, aF, cs, ct, cu, aG, aH, cv, cw, aI int64
	var cx, cy, cz, cA, cB, aJ, cC, cD, cE, aK, cF, cG, cH, cI, aL, cJ int64
	var cK, cL, cM, z, cN, cO, cP, aM, cQ, cR, x, aN, cS, cT, cU, cV int64
	var cW, cX, aO, cY, cZ, aP, aQ, c0, c1, aR, c2, c3, c4, c5, aS, c6 int64
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, aT int64
	var aU, j, aV, A, aW, k, aX, B, aY, l, aZ, C, a0, n, a1, D float64
	var a2, o, a3, E, a4, F, G, a5, a6, di, e, a7, H, a8, p, a9 float64
	var I, ba, dj, bb, bc, bd, be, dk, f, bf, J, bg, dl, dm, bh, dn float64
	var do, bi, bj, dp, g, bk, K, bl, bm, dq, h, bn, L, bo, q, bp float64
	var N, bq, br, dr, i, bs, O, bt, r, bu, P, bv, Q, R float64
	_ = bR
	bw = m.G0
	b = bw - 2912
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bx-(b+832)) < 131073 {
		goto e
	}
	Fn936(m, b+832)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	d = 0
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
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	Fn2647(m, b+2896, b+576, 105680, 1365056)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	aU = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aU
	if base.I32_wrap_i64(aC) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto k
	}
j:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cf
	Fn1734(m, b+2896, b+560, b+544)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
k:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bB == 0 {
		goto l
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	aE = 4680963497314484224
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aD
	Fn1172(m, b+800, b+528, b+512, 1918158314)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cj
	Fn2647(m, b+784, b+496, 90592, 1480328)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if ck == 1 {
		S = b + 800
		goto m
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	Fn1034(m, b+2880, b+480)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	S = b + 2880
m:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
o:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if cn == 1 {
		V = b + 784
		goto p
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cp
	Fn1034(m, b+672, b+464)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	V = b + 672
p:
	k = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
r:
	s = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if s == 1 {
		Y = l6
		goto s
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cr
	Fn1034(m, b+656, b+448)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Y = b + 656
s:
	l = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
u:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(aa&X | U)
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	Fn1564(m, b+2896, b+432, 90616, b+416, 1365128, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aG = 4680970644140064768
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aH
	Fn1172(m, b+2896, b+400, b+384, 602325391)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cx
	if aI == 1 {
		ab = b + 800
		goto v
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	Fn1034(m, b+2880, b+368)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ab = b + 2880
v:
	n = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
x:
	cA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cB
	Fn1034(m, b+672, b+352)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
z:
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_s(ad & (af ^ -1))
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aJ
	Fn1564(m, b+2896, b+336, 90720, b+320, 1365200, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bM + l1
	F = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = F
	G = base.F64_convert_i32_u(l1)
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if t != 1 {
		goto A
	}
	u = base.B2i32(aK == 1) & base.F64_eq(F, a5)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(u)
	if u == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = G
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
	a6 = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = a6
	if aL == 1 {
		e = a6
		goto B
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cK
	Fn1034(m, b+2896, b+272)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	e = di
B:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
D:
	if s == 1 {
		aj = l6
		goto E
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	Fn1034(m, b+2880, b+256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aj = b + 2880
E:
	p = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
G:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	dj = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.B2i32(s == 1) & base.F64_eq(dj, base.F64_convert_i32_s(al&ai)))
g:
	z = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = z
	cN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cN
	if 1 < uint64(z+-1) {
		goto H
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto h
	}
b:
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = df
	Fn752(m, b+2896, l1, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 0 {
		goto I
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
J:
	m.G0 = b + 2912
	return
a:
	return
l:
	Fn2536(m, 42, 67584)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto K
	}
	aV = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aV)), j)
	if base.F64_lt(A, float64(0)) != 0 {
		goto L
	}
	aW = A
M:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
K:
	U = T
	goto o
L:
	aW = base.F64_add(A, aV)
	goto M
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		W = 0
		goto N
	}
	aX = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), aX)), k)
	if base.F64_lt(B, float64(0)) != 0 {
		goto O
	}
	aY = B
P:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
N:
	X = W
	goto r
O:
	aY = base.F64_add(B, aX)
	goto P
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Z = 0
		goto Q
	}
	aZ = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aZ)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto R
	}
	a0 = C
S:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
Q:
	aa = Z
	goto u
R:
	a0 = base.F64_add(C, aZ)
	goto S
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ac = 0
		goto T
	}
	a1 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a1)), n)
	if base.F64_lt(D, float64(0)) != 0 {
		goto U
	}
	a2 = D
V:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
T:
	ad = ac
	goto x
U:
	a2 = base.F64_add(D, a1)
	goto V
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ae = 0
		goto W
	}
	a3 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), a3)), o)
	if base.F64_lt(E, float64(0)) != 0 {
		goto X
	}
	a4 = E
Y:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
W:
	af = ae
	goto z
X:
	a4 = base.F64_add(E, a3)
	goto Y
A:
	ag = base.I32_wrap_i64(aK)
	if t&127 != 67 {
		goto Z
	}
	if ag&-129 == 67 {
		cF = *(*int64)(unsafe.Add(a, uint32(b)+2904))
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = cF
		cG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
		*(*int64)(unsafe.Add(a, uint32(b)+304)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
		cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = cI
		bN = Fn2629(m, b+304, b+288)
		a = m.M
		u = bN
		goto f
	}
Z:
	if t != ag {
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+800)) = 0
		goto g
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(a5))
	goto f
C:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ah = 0
		goto aa
	}
	a7 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), a7)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ab
	}
	a8 = H
ac:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
aa:
	ai = ah
	goto D
ab:
	a8 = base.F64_add(H, a7)
	goto ac
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ak = 0
		goto ad
	}
	a9 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), a9)), p)
	if base.F64_lt(I, float64(0)) != 0 {
		goto ae
	}
	ba = I
af:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
ad:
	al = ak
	goto G
ae:
	ba = base.F64_add(I, a9)
	goto af
h:
	bd = *(*float64)(unsafe.Add(a, uint32(c)+3352))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3360)))
	bR = base.B2i32(y != 1)
	if y != 1 {
		goto ag
	}
	if base.F64_eq(bd, float64(4)) != 0 {
		goto ah
	}
ag:
	if y != 1 {
		goto c
	}
	if base.F64_ne(bd, float64(3)) != 0 {
		goto c
	}
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	be = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = be
	if aM == 1 {
		f = be
		goto ai
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	Fn1034(m, b+2896, b+224)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	f = dk
ai:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto aj
	}
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
ak:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	if bT != 1 {
		goto c
	}
	dl = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	if base.F64_ne(dl, base.F64_convert_i32_u(an&62914560)) != 0 {
		goto c
	}
	dm = *(*float64)(unsafe.Add(a, uint32(c)+2328))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dm
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = x
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	cS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	Fn1726(m, b+736, b+208, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bh
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(ao) & 255
	cT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if cT == 1 {
		ap = b + 736
		goto al
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	Fn1034(m, b+2896, b+176)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ap = b + 2896
al:
	dn = *(*float64)(unsafe.Add(a, uint32(ap)))
	if ao&255 == 1 {
		bi = bh
		goto am
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cX
	Fn1034(m, b+2880, b+160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bi = do
am:
	if base.F64_lt(base.F64_sub(dn, bi), float64(300)) == 0 {
		goto c
	}
ah:
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aO
	bj = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bj
	if aO == 1 {
		g = bj
		goto an
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	Fn1034(m, b+2896, b+144)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	g = dp
an:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
ap:
	if ar&2 != 0 {
		goto aq
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aQ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	Fn89(m, b+2896, l1, b+96, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
i:
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2584))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2592)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+3528))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3536)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = base.I64_extend_i32_u(v) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = Q
	if w != 1 {
		goto ar
	}
	if v&255 != 1 {
		goto b
	}
	if base.F64_eq(R, Q) != 0 {
		goto d
	}
	goto b
H:
	if z == 0 {
		goto b
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	bQ = Fn2522(m, b+240)
	a = m.M
	if bQ == 0 {
		goto b
	}
	goto h
c:
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aS
	br = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = br
	if aS == 1 {
		i = br
		goto as
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	Fn1034(m, b+2896, b+64)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	i = dr
as:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
au:
	if s == 1 {
		az = l6
		goto av
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	Fn1034(m, b+2880, b+48)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	az = b + 2880
av:
	r = *(*float64)(unsafe.Add(a, uint32(az)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
ax:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(b4)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = base.F64_convert_i32_s(aB | ay)
	goto i
aj:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		am = 0
		goto ay
	}
	bf = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), bf)), f)
	if base.F64_lt(J, float64(0)) != 0 {
		goto az
	}
	bg = J
aA:
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
ay:
	an = am
	goto ak
az:
	bg = base.F64_add(J, bf)
	goto aA
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aq = 0
		goto aB
	}
	bk = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), bk)), g)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aC
	}
	bl = K
aD:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bl))
aB:
	ar = aq
	goto ap
aC:
	bl = base.F64_add(K, bk)
	goto aD
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aR
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bm
	if aR == 1 {
		h = bm
		goto aE
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	Fn1034(m, b+2896, b+128)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	h = dq
aE:
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aG:
	if s == 1 {
		au = l6
		goto aH
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	Fn1034(m, b+2880, b+112)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	au = b + 2880
aH:
	q = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
aJ:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(b1)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = base.F64_convert_i32_s(aw | at)
	goto i
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		as = 0
		goto aK
	}
	bn = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bn)), h)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aL
	}
	bo = L
aM:
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bo))
aK:
	at = as
	goto aG
aL:
	bo = base.F64_add(L, bn)
	goto aM
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		av = 0
		goto aN
	}
	bp = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bp)), q)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aO
	}
	bq = N
aP:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
aN:
	aw = av
	goto aJ
aO:
	bq = base.F64_add(N, bp)
	goto aP
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		ax = 0
		goto aQ
	}
	bs = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bs)), i)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aR
	}
	bt = O
aS:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
aQ:
	ay = ax
	goto au
aR:
	bt = base.F64_add(O, bs)
	goto aS
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aA = 0
		goto aT
	}
	bu = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bu)), r)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aU
	}
	bv = P
aV:
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bv))
aT:
	aB = aA
	goto ax
aU:
	bv = base.F64_add(P, bu)
	goto aV
d:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = G
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3536)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(c)+3528)) = 0
	goto b
ar:
	if w&127 != 67 {
		goto aW
	}
	if v&127 == 67 {
		goto aX
	}
aW:
	if w != v&255 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(Q) {
		goto d
	}
	goto b
aX:
	da = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dd
	b5 = Fn2629(m, b+32, b+16)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto d
I:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto J
}
func Fn765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) {
	a := m.M
	var b2, b, b3, b4, B, ae, r, C, b5, c, af, b6, ag, D, b7, b8 int32
	var b9, ca, cb, cc, cd, ah, ce, ai, aj, E, t, cf, cg, ch, ci, u int32
	var cj, ck, v, ak, al, am, cl, cm, cn, an, co, F, ao, ap, cp, aq int32
	var cq, G, ar, as, cr, at, cs, H, au, av, ct, aw, cu, I, ax, ay int32
	var cv, az, cw, J, aA, aB, cx, aC, cy, K, aD, aE, cz, aF, cA, L int32
	var aG, aH, cB, aI, cC, N, aJ, aK, cD, aL, cE, O, aM, aN, cF, cG int32
	var aO, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aP, cU int32
	var aQ, aR, P, w, cV, cW, cX, cY, x, cZ, c0, y, aS, aT, aU, n int32
	var c1, aV, c2, c3, o, c4, s, Q, aW, R, c5, c6, c7, S, T, U int32
	var c8, c9, aX, aY, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var q, aZ, dk, a0, p, a1, a2, a3, a4, dl, dm, dn, do, dp, dq, dr int64
	var ds, a5, a6, a7, a8, a9, V, ba, bb, bc, bd, be, W, bf, bg, bh int64
	var bi, bj, X, bk, bl, bm, bn, bo, Y, bp, bq, br, bs, bt, Z, bu int64
	var bv, bw, bx, by, aa, bz, bA, bB, bC, bD, ab, bE, bF, bG, bH, bI int64
	var ac, bJ, bK, bL, bM, bN, ad, bO, bP, dt, du, z, A, bQ, bR, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, bS, dJ, dK int64
	var dL, dM, dN, dO, bT, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, bU, d3, d4, d5, d6, d7, d8, bV, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, bW, bX, eo, bY, ep, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, bZ, b0, d, e, f, g, h, i, j, k, l, eD, b1 float64
	var eE, eF, eG, eH, eI, eJ float64
	b2 = m.G0
	b = b2 - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(b3-(b+752)) < 131073 {
		goto l
	}
	Fn936(m, b+752)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
l:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = B + l1
	eA = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = eA
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	dk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dk
	r = b + 656
	C = b + 488
	b5 = m.G0
	c = b5 - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if af == 6 {
		goto I
	}
	if af != 33 {
		goto J
	}
	b6 = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*float64)(unsafe.Add(a, uint32(C)))
	D = ag + base.I32_trunc_sat_f64_u(eB)
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if b7 == b6 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if b8 != 0 {
		goto L
	}
K:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a0
b:
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(c))) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	Fn1254(m, r, c)
	a = m.M
m:
	m.G0 = c + 48
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(a4+-1) {
		goto M
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto n
	}
o:
	Fn2536(m, 42, 68128)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
I:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	eC = *(*float64)(unsafe.Add(a, uint32(C)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+base.I32_trunc_sat_f64_u(eC))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[47]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(cc)>>4) & 1)
	goto m
J:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto m
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ag+b9)))
	if p == 0 {
		a1 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = a1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = a1
		goto b
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto b
	}
	if p&4398046511104 != 0 {
		Fn2517(m, c+32, p)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto b
n:
	ah = b + 704
	ce = 32
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[5]))))
	E = ai * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if uint32(cf) <= uint32(t) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = t + aj
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = 7
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(t)>>4)))) = uint8(ch)
	u = t
O:
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(u)
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ck + u
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ce)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 65536
	ak = u + 16
	al = 2147483647
	if uint32(ak) < uint32(al) {
		goto P
	}
	am = al
Q:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = am
	dn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	Fn2647(m, b+688, b+456, 328, 1312928)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ds
	Fn1181(m, b+640, b+440, b+424)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto c
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto R
	}
	a7 = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(a7) {
		goto S
	}
	a8 = a7
T:
	V = a8
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bb = ba + -1
	if 3 < uint64(bb) {
		goto d
	}
	switch base.I32_wrap_i64(bb) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto U
	}
	bc = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bc) {
		goto V
	}
	bd = bc
W:
	W = bd
q:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto e
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto X
	}
	bh = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bh) {
		goto Y
	}
	bi = bh
Z:
	X = bi
r:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	g = *(*float64)(unsafe.Add(a, uint32(l8)))
	bk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto f
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aa
	}
	bm = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bm) {
		goto ab
	}
	bn = bm
ac:
	Y = bn
s:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Y
	h = *(*float64)(unsafe.Add(a, uint32(l10)))
	bp = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto g
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ad
	}
	br = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(br) {
		goto ae
	}
	bs = br
af:
	Z = bs
t:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	i = *(*float64)(unsafe.Add(a, uint32(l11)))
	bu = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto h
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ag
	}
	bw = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bw) {
		goto ah
	}
	bx = bw
ai:
	aa = bx
u:
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	j = *(*float64)(unsafe.Add(a, uint32(l12)))
	bz = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto i
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aj
	}
	bB = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bB) {
		goto ak
	}
	bC = bB
al:
	ab = bC
v:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	k = *(*float64)(unsafe.Add(a, uint32(l13)))
	bE = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto j
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto am
	}
	bG = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bG) {
		goto an
	}
	bH = bG
ao:
	ac = bH
w:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	l = *(*float64)(unsafe.Add(a, uint32(l9)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	bK = bJ + -1
	if 3 < uint64(bK) {
		goto k
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ap
	}
	bL = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bL) {
		goto aq
	}
	bM = bL
ar:
	ad = bM
x:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	dt = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	Fn1751(m, l2, b+408, b+392, b+376, 9, b+568)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4607182418800017408
	cG = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cG == 2 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 0
y:
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	bQ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dw
	Fn808(m, l7, l1, b+360, b+344, b+328, b+312)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cI == 0 {
		goto at
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	Fn1564(m, b+736, b+296, 69816, b+280, 1313000, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if cK == 0 {
		goto au
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dE
	Fn1564(m, b+640, b+264, 87880, b+248, 1313072, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dG
	Fn736(m, l3, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dI
	Fn2647(m, b+640, b+232, 99456, 1313144)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bS
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dJ
	if base.I32_wrap_i64(bS) != 1 {
		goto av
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	eE = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(eE, float64(1))
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dO
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	if base.I32_wrap_i64(bT) == 0 {
		goto ax
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	Fn1564(m, b+640, b+200, 99456, b+184, 1313216, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	Fn1564(m, b+640, b+168, 99440, b+152, 1313288, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d2
	Fn2647(m, b+640, b+136, 99456, 1313360)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	if base.I32_wrap_i64(bU) != 1 {
		goto ay
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
az:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	eF = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(eF, float64(1))
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d8
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	if base.I32_wrap_i64(bV) == 0 {
		goto aA
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ec
	Fn1564(m, b+640, b+104, 99456, b+88, 1313432, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ek
	aP = b + 672
	cU = 3
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[5]))))
	P = aQ * 12
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	cV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	if uint32(cV) <= uint32(w) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6]))) = w + aR
	cW = *(*int32)(unsafe.Add(a, _consts[8]))
	cX = 7
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(w)>>4)))) = uint8(cX)
	x = w
aC:
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_convert_i32_u(x)
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	y = c0 + x
	*(*uint16)(unsafe.Add(a, uint32(y)+2)) = uint16(cU)
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 65536
	aS = x + 16
	aT = 2147483647
	if uint32(aS) < uint32(aT) {
		goto aD
	}
	aU = aT
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aU
	eG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	n = B + base.I32_trunc_sat_f64_u(eG)
	eH = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = eH
	el = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(el)
	eI = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = eI
	em = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(em)
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = eJ
	en = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(en)
	c1 = 3
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(c1)
	aV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	if aV != 0 {
		goto aF
	}
	c2 = 0
	c3 = m.G0
	o = c3 - 32
	m.G0 = o
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[50])))
	Q = Fn2607(m, s, s)
	a = m.M
	aW = s << 3
	if aW == c2 {
		goto aG
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*int32)(unsafe.Add(a, uint32(R+Q)+4))
	base.MemoryCopy(m, R+c5, R+105744, aW)
aG:
	if s < 1 {
		goto aH
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = 105744
	T = c6
	U = c7
aI:
	bW = *(*int64)(unsafe.Add(a, uint32(U+S)))
	if bW&-8796093022208 != -1618481116086272 {
		aX = U
		goto aJ
	}
	c8 = Fn2616(m, base.I32_wrap_i64(bW))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(c8)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bX
	eo = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = eo
	Fn2613(m, Q, T, o)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = c9
aJ:
	aY = T + 1
	if s != aY {
		S = S + 8
		T = aY
		U = aX
		goto aI
	}
aH:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(Q)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	ep = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = er
	Fn1489(m, b+640, b+72, 1068560, b+56)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
aK:
	db = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if db == 0 {
		goto aL
	}
	es = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ev
	Fn1564(m, b+640, b+40, 87960, b+24, 1313504, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ex
	Fn739(m, b+640, b+8)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ez
	m.G0 = b + 2800
	return
M:
	if a4 == 0 {
		goto o
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dm
	cd = Fn2522(m, b+472)
	a = m.M
	if cd == 0 {
		goto o
	}
	goto n
N:
	ci = Fn2538(m, aj, 7)
	a = m.M
	u = ci
	goto O
P:
	am = ak
	goto Q
c:
	V = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto p
R:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
aM:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
aN:
	V = base.I64_extend_i32_u(ap) | -2212217395085312
	goto p
S:
	a8 = 9221120237041090560
	goto T
z:
	cn = 0
	an = Fn2516(m, cn, 4)
	a = m.M
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	F = an + co
	a9 = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(d, float64(0))
	if uint64(a9) < 4294967296 {
		goto aO
	}
	ao = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ao
	ap = an
	goto aN
aO:
	ao = 1
	goto aP
d:
	W = ba<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto q
U:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
aQ:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	as = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
aR:
	W = base.I64_extend_i32_u(as) | -2212217395085312
	goto q
V:
	bd = 9221120237041090560
	goto W
A:
	cp = 0
	aq = Fn2516(m, cp, 4)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aq + cq
	be = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(G))) = base.F64_lt(e, float64(0))
	if uint64(be) < 4294967296 {
		goto aS
	}
	ar = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ar
	as = aq
	goto aR
aS:
	ar = 1
	goto aT
e:
	X = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
X:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
aU:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	av = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aV:
	X = base.I64_extend_i32_u(av) | -2212217395085312
	goto r
Y:
	bi = 9221120237041090560
	goto Z
B:
	cr = 0
	at = Fn2516(m, cr, 4)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	H = at + cs
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(f, float64(0))
	if uint64(bj) < 4294967296 {
		goto aW
	}
	au = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = au
	av = at
	goto aV
aW:
	au = 1
	goto aX
f:
	Y = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto s
aa:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
aY:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	ay = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aZ:
	Y = base.I64_extend_i32_u(ay) | -2212217395085312
	goto s
ab:
	bn = 9221120237041090560
	goto ac
C:
	ct = 0
	aw = Fn2516(m, ct, 4)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aw + cu
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(g, float64(0))
	if uint64(bo) < 4294967296 {
		goto a0
	}
	ax = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ax
	ay = aw
	goto aZ
a0:
	ax = 1
	goto a1
g:
	Z = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto t
ad:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
a2:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	aB = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a3:
	Z = base.I64_extend_i32_u(aB) | -2212217395085312
	goto t
ae:
	bs = 9221120237041090560
	goto af
D:
	cv = 0
	az = Fn2516(m, cv, 4)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	J = az + cw
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(J))) = base.F64_lt(h, float64(0))
	if uint64(bt) < 4294967296 {
		goto a4
	}
	aA = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aA
	aB = az
	goto a3
a4:
	aA = 1
	goto a5
h:
	aa = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto u
ag:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
a6:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	aE = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a7:
	aa = base.I64_extend_i32_u(aE) | -2212217395085312
	goto u
ah:
	bx = 9221120237041090560
	goto ai
E:
	cx = 0
	aC = Fn2516(m, cx, 4)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	K = aC + cy
	by = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(i, float64(0))
	if uint64(by) < 4294967296 {
		goto a8
	}
	aD = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	aE = aC
	goto a7
a8:
	aD = 1
	goto a9
i:
	ab = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto v
aj:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto i
	}
ba:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aH = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bb:
	ab = base.I64_extend_i32_u(aH) | -2212217395085312
	goto v
ak:
	bC = 9221120237041090560
	goto al
F:
	cz = 0
	aF = Fn2516(m, cz, 4)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aF + cA
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(j, float64(0))
	if uint64(bD) < 4294967296 {
		goto bc
	}
	aG = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aG
	aH = aF
	goto bb
bc:
	aG = 1
	goto bd
j:
	ac = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto w
am:
	if base.F64_ge(k, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto j
	}
be:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	aK = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bf:
	ac = base.I64_extend_i32_u(aK) | -2212217395085312
	goto w
an:
	bH = 9221120237041090560
	goto ao
G:
	cB = 0
	aI = Fn2516(m, cB, 4)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aI + cC
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(k, float64(0))
	if uint64(bI) < 4294967296 {
		goto bg
	}
	aJ = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aJ
	aK = aI
	goto bf
bg:
	aJ = 1
	goto bh
k:
	ad = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto x
ap:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto k
	}
bi:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bj:
	ad = base.I64_extend_i32_u(aN) | -2212217395085312
	goto x
aq:
	bM = 9221120237041090560
	goto ar
H:
	cD = 0
	aL = Fn2516(m, cD, 4)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aL + cE
	bN = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(l, float64(0))
	if uint64(bN) < 4294967296 {
		goto bk
	}
	aM = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aM
	aN = aL
	goto bj
bk:
	aM = 1
	goto bl
as:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	eD = *(*float64)(unsafe.Add(a, uint32(l7)))
	aO = base.I32_trunc_sat_f64_u(eD)
	if aO == 1 {
		goto bm
	}
	b1 = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = b1
	if aO != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4627730092099895296
	goto y
bm:
	b1 = float64(1)
	goto bn
aL:
	Fn2536(m, 42, 67584)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn2536(m, 42, 67584)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2536(m, 42, 67584)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn2536(m, 42, 67584)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn2536(m, 42, 67584)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dN
	Fn1022(m, b+640, b+216)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto aw
ay:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d7
	Fn1022(m, b+640, b+120)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto az
aB:
	cY = Fn2538(m, aR, 7)
	a = m.M
	x = cY
	goto aC
aD:
	aU = aS
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aV)
	goto aK
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, aE, b, A, h, i, l, B, aF, aG, C, D, p, n, aH, aI int32
	var aJ, aK, g, aL, E, aM, F, aN, aO, aP, G, H, aQ, aR, aS, o int32
	var aT, I, J, K, L, aU, aV, N, q, r, j, O, aW, aX, P, aY int32
	var Q, aZ, R, S, d, e, c, s, a0, a1, a2, a3, a4, T, a5, U int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, V, bs, W, bt, bu, bv, X, Y, t, Z int32
	var aa, bw, u, bx, by, bz, bA int32
	var f, bB, bC, bD, bE, ab, ac, bF, bG, bH, bI, bJ, bK, v, w, ad int64
	var ae, af, ag, ah, bL, bM, bN, bO, bP, bQ, bR, bS, x, bT, bU, bV int64
	var ai, aj, bW, bX, bY, bZ, b0, b1, b2, b3, ak, b4, b5, al, am, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, an, ao, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, y, z, cE, cF, ap, aq, ar, as, at, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, au int64
	var av, aw, ax, ay, az, aA, aB, aC, cQ, aD float64
	_, _, _, _, _ = aR, aV, aW, bi, bl
	k = 0
	aE = m.G0
	b = aE - 3120
	m.G0 = b
	A = -1
	h = k
	i = k
	l = k
	B = k
l:
	if A == 1 {
		d = h
		e = i
		c = l
		s = B
		goto d
	}
	if 33030144 <= uint32(b+1056) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aF-(b+1056)) < 131073 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = l
	Fn936(m, b+1056)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[5]))))
	p = C * 12
	n = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(aH) <= uint32(n) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = n + D
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	aJ = 37
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(n)>>4)))) = uint8(aJ)
	g = n
n:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aL+g))) = 0
	E = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aM + g + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(E)
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aN+g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	Fn2647(m, b+1040, b+608, 94840, 1288952)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bE
	Fn2647(m, b+1024, b+592, 95400, 1289024)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if ac != 1 {
		goto o
	}
	if ab != 1 {
		goto b
	}
	if base.F64_ne(aw, av) != 0 {
		goto b
	}
f:
	au = 2
	aD = float64(1)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*float64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 3120
	return
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	cQ = *(*float64)(unsafe.Add(a, uint32(d)))
	au = cP
	aD = cQ
	goto p
a:
	bv = int32(m.ExcTag)
	cO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bv == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
d:
	if s != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	Fn2647(m, b+848, b+544, 94840, 1289096)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = w
	Fn2647(m, b+992, b+528, 82136, 1289168)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if a2 == 6 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[18]))
	T = Fn2516(m, a3, 6)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = T + a5
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = a4 + 784
	ax = base.F64_convert_i32_u(T)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ax
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ad
v:
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	af = 4680892578814492672
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	bP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ah
	Fn2474(m, b+792, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	Fn2647(m, b+960, b+432, 89584, 1289240)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = x
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bT
	if 1 < uint64(x+-1) {
		goto w
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+960))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto c
	}
g:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if bc != 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn1540(m, b+760, b+272)
	a = m.M
	ak = *(*int64)(unsafe.Add(a, uint32(b)+768))
	if 1 < uint64(ak+-1) {
		goto y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+760))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
i:
	an = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	Fn1715(m, b+728, b+160, b+144, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
z:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cB
A:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bm + -1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cD
	Fn2647(m, b+696, b+112, 94840, 1289528)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn2647(m, b+680, b+96, 82168, 1289600)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cF
	bp = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bp == 6 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	V = Fn2516(m, bq, 6)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	W = V + bs
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(W))) = br + 784
	aC = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(a, uint32(b)+696)) = aC
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
C:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = 4680892578814492672
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	cK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	Fn2474(m, b+632, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	Fn2534(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto q
m:
	aK = Fn2538(m, D, 37)
	a = m.M
	g = aK
	goto n
b:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	o = aS + g
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aT)
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = I + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = J
	K = o + 16
	L = o + 8
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	if I < aU {
		Q = J
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	aV = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if N <= q {
		O = q
		goto D
	}
	r = q
E:
	if r != 0 {
		goto F
	}
	j = 8
G:
	if j < N {
		r = j
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	O = j
D:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	P = Fn932(m, aX, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = P
	if P != 0 {
		goto H
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = base.I32_wrap_i64(ab)
	H = base.I32_wrap_i64(ac)
	if H&-129 != 67 {
		goto I
	}
	if G&-129 == 67 {
		goto J
	}
I:
	if H != G {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aw) == base.I32_trunc_sat_f64_u(av) {
		goto f
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = g
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	aQ = Fn2629(m, b+576, b+560)
	a = m.M
	if aQ != 0 {
		goto f
	}
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, _consts[11]))
	R = aZ + Q*164 + -164
	S = b + 628
	if S == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	d = L
	e = K
	c = g
	s = 0
	goto d
H:
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = aY
	goto j
F:
	j = r << 1
	goto G
K:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bj + -1
	cs = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ct
	goto B
c:
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ai
	aj = 4681845855395774464
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aj
	Fn1543(m, b+928, b+400, -2136182069)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	Fn2647(m, b+912, b+384, 328, 1289312)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	Fn2647(m, b+896, b+368, 89584, 1289384)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b1
	goto g
w:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	a8 = Fn2522(m, b+416)
	a = m.M
	if a8 != 0 {
		goto g
	}
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ch
	Fn2647(m, b+864, b+352, 67064, 1477664)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	ci = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cp
	Fn1722(m, b+712, b+336, b+320, b+304, b+288)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cr
	goto A
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	Fn2647(m, b+880, b+240, 67064, 1289456)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	Fn1722(m, b+744, b+224, b+208, b+192, b+176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	goto z
y:
	if ak == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b5
	bd = Fn2522(m, b+256)
	a = m.M
	if bd == 0 {
		goto i
	}
	goto h
s:
	X = int32(cO)
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	t = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = b + 628
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aa == 0 {
		goto k
	}
	if Z == 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if bw == Z {
		goto L
	}
	u = 0
M:
	if u != 0 {
		bx = *(*int32)(unsafe.Add(a, uint32(b)+3116))
		by = *(*int32)(unsafe.Add(a, uint32(b)+3112))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+3108))
		A = u
		h = by
		i = bz
		l = bx
		B = Y
		goto l
	}
	Fn21(m, t, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	u = aa
	goto M
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, aU, b, P, Q, l, c, n, o, R, aV, aW, aX, aY, aZ, a0 int32
	var S, a1, a2, T, U, D, x, a3, a4, a5, a6, e, a7, V, y, W int32
	var a8, f, X, k, a9, ba, bb, bc, bd, be, bf, Y, Z, E, z, bg int32
	var bh, bi, v, A, aa, bj, ab, bk, F, ac, ad, bl, bm, ae, bn, bo int32
	var af, ag, ah, bp, bq, ai, G, H, w, aj, br, bs, ak, bt, al, bu int32
	var am, an, i, j, g, h, ao, bv, bw, bx, ap, by, aq, I, bz, bA int32
	var bB, ar, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, as, at int32
	var J, au, av, bO, K, bP, bQ, bR, bS, bT int32
	var d, L, bU, aw, bV, bW, bX, bY, bZ, b0, ax, s, b1, b2, b3, ay int64
	var b4, b5, b6, b7, b8, b9, az, aA, ca, cb, aB, cc, cd, ce, cf, cg int64
	var ch, ci, aC, cj, ck, cl, aD, aE, aF, aG, aH, B, aI, aJ, cm, cn int64
	var co, cp, cq, N, aK, q, cr, cs, ct, cu, r, O, cv, cw, aL, cx int64
	var cy, aM, cz, cA, cB, aN, aO, C, cC, cD, aP, aQ, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, aR, aS, cM, cN, cO, aT int64
	var cP, cQ, cR, t, cS, p, cT, cU, cV float64
	_, _, _, _, _ = bo, bq, br, bC, bK
	u = 0
	aU = m.G0
	b = aU - 5040
	m.G0 = b
	P = 33030144
	Q = -1
	l = u
	c = u
	n = u
	o = u
	R = u
r:
	if Q == 1 {
		i = l
		j = c
		g = n
		h = o
		ao = R
		goto f
	}
	if uint32(P) <= uint32(b+896) {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aV-(b+896)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	Fn936(m, b+896)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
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
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bU
	if L == 1 {
		goto s
	}
	if base.I32_wrap_i64(L) == 1 {
		goto h
	}
t:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if aw == 1 {
		goto u
	}
	if base.I32_wrap_i64(aw) == 1 {
		goto i
	}
v:
	S = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = S
	if a1 == S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	Fn935(m, b+656)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, _consts[57])) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, _consts[58])) = b2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	T = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	D = T * 12
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	if uint32(a3) <= uint32(x) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6]))) = x + U
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = 72
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(x)>>4)))) = uint8(a5)
	e = x
y:
	a7 = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	y = V + e
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	W = e + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, V+W, int32(0), int32(32))
	a8 = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f+e))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(e)
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	k = b + 840
	t = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = t
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ay
	if b3 != ay {
		goto A
	}
	if base.F64_lt(t, cR) != 0 {
		goto j
	}
B:
	bo = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = af + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = ag
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	ah = b + 760
	bp = *(*int32)(unsafe.Add(a, _consts[10]))
	if af < bp {
		al = ag
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	bq = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if ai <= G {
		aj = G
		goto C
	}
	H = G
D:
	if H != 0 {
		goto E
	}
	w = 8
F:
	if w < ai {
		H = w
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = w
	aj = w
C:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = Fn932(m, bs, aj*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = ak
	if ak != 0 {
		goto G
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	m.G0 = b + 5040
	return
b:
	goto H
a:
	bN = int32(m.ExcTag)
	cO = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bN == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
f:
	if ao != 0 {
		goto K
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(P) <= uint32(b+2976) {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bv-(b+2976)) < 131073 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	Fn936(m, b+2976)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
l:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aK
	bx = *(*int32)(unsafe.Add(a, _consts[59]))
	ap = base.I32_trunc_sat_f64_u(cU)
	if uint32(bx) <= uint32(ap) {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	q = *(*int64)(unsafe.Add(a, uint32(by+ap<<3)))
	if q == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(q) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = q
n:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cs
m:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	I = g + h
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if bz == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bA == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = *(*int64)(unsafe.Add(a, uint32(g+bB)))
	if r == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(r) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
d:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cy
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF != 0 {
		goto N
	}
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = base.F64_convert_i32_u(h)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aM
	cz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cz
	Fn1616(m, b+832, b+152, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
N:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aO
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn1265(m, b+552, b+136, b+120, b+104)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	cE = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn1576(m, b+800, b+88, b+72, b+56)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	Fn942(m, b+504, b+40)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bL + -1
	cK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cL
O:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	cM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	Fn943(m, b+448, b+24, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	Fn983(m, b+736)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
s:
	cP = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(cP, float64(-2)) != 0 {
		goto t
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	bV = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	Fn2647(m, b+864, b+424, 65040, 1051560)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	bZ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b0
	Fn1726(m, b+720, b+408, b+392)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	Fn938(m, b+672, b+376, b+360)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
u:
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_ne(cQ, float64(-1)) != 0 {
		goto v
	}
	goto i
x:
	a6 = Fn2538(m, U, 72)
	a = m.M
	e = a6
	goto y
j:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b9
	cS = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bb = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(cS))+12))
	if bb == 0 {
		goto P
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	Fn2647(m, b+816, b+312, 64064, 1051632)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	Fn944(m, b+768, b+296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	Fn1715(m, b+864, b+280, b+264, b+248)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
Q:
	t = base.F64_add(t, float64(1))
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	a9 = Fn2641(m, b+344, b+328)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != -1 {
		goto B
	}
	goto j
P:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	Fn944(m, b+816, b+232)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	Y = 72
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[5]))))
	E = X * 12
	z = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	if uint32(bg) <= uint32(z) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = z + Z
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(z)>>4)))) = uint8(Y)
	v = z
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	A = f + v
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	aa = b + 216
	p = *(*float64)(unsafe.Add(a, uint32(aa)))
	aD = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	aE = aD + -1
	if 3 < uint64(aE) {
		goto e
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto T
	}
	aF = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aF) {
		goto U
	}
	aG = aF
V:
	B = aG
o:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = bm + v
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	if B == 0 {
		goto W
	}
	aI = B
X:
	*(*int64)(unsafe.Add(a, uint32(ae+bl)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(v)
	cm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn1169(m, b+640, b+200, b+184)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cq
	goto Q
R:
	bi = Fn2538(m, Z, Y)
	a = m.M
	v = bi
	goto S
e:
	B = aD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto o
T:
	if base.F64_ge(p, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto e
	}
Y:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto p
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto p
	}
	ad = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
Z:
	B = base.I64_extend_i32_u(ad) | -2212217395085312
	goto o
U:
	aG = 9221120237041090560
	goto V
p:
	bj = 0
	ab = Fn2516(m, bj, 4)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	F = ab + bk
	aH = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(F))) = base.F64_lt(p, float64(0))
	if uint64(aH) < 4294967296 {
		goto aa
	}
	ac = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ac
	ad = ab
	goto Z
aa:
	ac = 1
	goto ab
W:
	aI = -2243003720663040
	goto X
k:
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	am = bu + al*164 + -164
	an = b + 444
	if an == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	i = k
	j = ah
	g = f
	h = e
	ao = 0
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, _consts[9]))
	al = bt
	goto k
E:
	w = H << 1
	goto F
ac:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	goto d
K:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = bD + -1
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = O
	cV = *(*float64)(unsafe.Add(a, uint32(b)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cV
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
	cv = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	Fn985(m, b+480, b+168)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto O
L:
	if q&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
		aq = b + 2960
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto n
M:
	if r&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = h
		ar = b + 584
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto d
I:
	as = int32(cO)
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	au = b + 444
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av == 0 {
		goto q
	}
	if au == 0 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if bO == au {
		goto ad
	}
	K = 0
ae:
	if K != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		Q = K
		l = bR
		c = bS
		n = bQ
		o = bP
		R = at
		goto r
	}
	Fn21(m, J, at)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	K = av
	goto ae
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aV, aW, C, j, aX, aY, aZ, a0, V, W, X, Y, t, k, Z int64
	var a1, a2, a3, aa, a4, a5, D, E, a6, a7, a8, ab, a9, ba, bb, F int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, l, ac, bo, bp int64
	var bq, ad, br, bs, bt, G, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, af, bV, bW, bX, bY, bZ, ag, b0, b1, b2 int64
	var b3, b, H, b4, b5, q, ah, b6, ai, aj, b7, b8, b9, h, ca, cb int32
	var cc, ak, cd, al, ce, I, am, J, an, ao, ap, cf, aq, ar, w, K int32
	var as, cg, L, ch, ci, cj, ck, cl, at, au, n, f, x, av, aw, N int32
	var o, ax, r, cm, cn, co, ay, cp, y, cq, cr, az, aA, aB, cs, ct int32
	var cu, aC, p, aD, aE, aF, u, g, cv, cw, cx, aG, s, cy, cz, cA int32
	var aH, cB, cC, cD, aI, z, cE, aJ, A, cF, aK, O, cG, cH, cI, aL int32
	var P, cJ, cK, cL int32
	var cM, Q, cN, R, cO, aM, i, S, cP, e, aN, B, T, cQ, aO, aP float64
	var aQ, cR, d, U, aR, cS, aS, aT, v, aU float64
	c = 0
	b3 = m.G0
	b = b3 - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if C == c {
		goto j
	}
	if C != 7 {
		goto w
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cM) == 0 {
		goto j
	}
w:
	H = base.I32_wrap_i64(C)
	if uint32(H+-1) < 2 {
		goto k
	}
	if H == 195 {
		goto k
	}
	if H != 67 {
		goto x
	}
k:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aY
	Fn1398(m, b+640, b+544, b+528, b+512)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
y:
	V = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	Fn1253(m, l0, b+496, b+480)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 72 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(Q))+12))
	n = b6
	f = ah
b:
	cO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	x = f + base.I32_trunc_sat_f64_u(cO)
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 0 <= av {
		goto A
	}
	aU = float64(0)
B:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aU
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn1539(m, b+816, b+16, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.G0 = b + 832
	return
j:
	Fn2536(m, 42, 5200)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a0
	goto y
a:
	return
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
	if aj == 0 {
		b7 = 0
		b8 = *(*int32)(unsafe.Add(a, _consts[0]))
		n = b7
		f = b8
		goto b
	}
	b9 = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&28)+uint32(_consts[64])))
	if int32(uint32(ca)>>(uint(q)%32))&1 == b9 {
		n = ai
		f = h
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+aj)))
	if cb == 0 {
		n = ai
		f = h
		goto b
	}
	cc = 0
	ak = *(*int32)(unsafe.Add(a, _consts[65]))
	if ak != 0 {
		al = ak
		goto C
	}
	Fn1255(m, b+816)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[65]))
	al = cd
C:
	ce = *(*int32)(unsafe.Add(a, _consts[66]))
	I = base.I32_trunc_sat_f64_u(Q)
	am = 2147483647
	if uint32(I) < uint32(am) {
		goto D
	}
	J = am
E:
	an = (int32(uint32(J)>>16) ^ J) * 2146121005
	ao = (ce + -1) & (int32(uint32(an)>>15) ^ q ^ an)
	ap = *(*int32)(unsafe.Add(a, uint32(h+al+ao<<2)))
	if ap == 0 {
		n = cc
		f = h
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[63]))
	aq = ap
	ar = ao
	w = cf
F:
	K = h + w + aq<<4
	t = *(*int64)(unsafe.Add(a, uint32(K+-8)))
	if 18444492273895866367 < uint64(t) {
		goto G
	}
	L = w
	R = base.F64_reinterpret_i64(t)
l:
	if base.I32_trunc_sat_f64_u(R) != I {
		goto m
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if q != ch {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(K)))
	n = ci
	f = h
	goto b
D:
	J = I
	goto E
H:
	n = cj
	f = h
	goto b
G:
	if t&4398046511104 != 0 {
		as = b + 816
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		cg = *(*int32)(unsafe.Add(a, _consts[63]))
		cN = *(*float64)(unsafe.Add(a, uint32(b)+816))
		L = cg
		R = cN
		goto l
	}
	L = w
	R = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
m:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[65]))
	cl = *(*int32)(unsafe.Add(a, _consts[66]))
	at = (cl + -1) & (ar + 1)
	au = *(*int32)(unsafe.Add(a, uint32(h+ck+at<<2)))
	if au != 0 {
		aq = au
		ar = at
		w = L
		goto F
	}
	goto H
I:
	Fn2536(m, 42, 37240)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aw = base.B2i32(q != 72) | base.B2i32(n != 0)
	N = base.I32_trunc_sat_f64_u(Q)
	aM = base.F64_convert_i32_u(N)
	o = -1
	i = float64(0)
J:
	if o != -1 {
		goto K
	}
	y = b + 768
n:
	D = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = D
	E = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn1203(m, b+816, b+432)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cP, float64(0)) != 0 {
		goto L
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a7
	Fn1155(m, b+816, b+368)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aN = base.F64_add(i, e)
	if base.F64_gt(aN, float64(9.007199254740991e+15)) != 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	az = base.B2i32(a8&4294967295 != 72)
	if (base.F64_gt(aN, float64(4.294967295e+09))^-1|az|aw)&1 == 0 {
		goto N
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	if ((base.F64_le(e, float64(2.147483647e+09))^-1)&base.B2i32(aB != aA)|az|aw)&1 == aA {
		goto O
	}
	if base.F64_gt(e, float64(0)) == 0 {
		v = i
		goto d
	}
	B = float64(0)
	T = i
P:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = B
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn1156(m, b+816, b+128, b+112)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cQ, float64(0)) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = B
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn1157(m, b+656, b+96, b+80)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	Fn1158(m, b+816, b+64, b+48, b+32)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
Q:
	aO = float64(1)
	aP = base.F64_add(T, aO)
	aQ = base.F64_add(B, aO)
	if base.F64_lt(aQ, e) != 0 {
		B = aQ
		T = aP
		goto P
	}
	v = aP
d:
	aL = o + 1
	if aL < o {
		goto R
	}
	P = aL
S:
	if P < av {
		o = P
		i = v
		goto J
	}
	aU = v
	goto B
K:
	S = base.F64_convert_i32_s(o)
	if -1 < o {
		r = o
		goto T
	}
	if base.F64_gt(S, float64(0)) != 0 {
		goto U
	}
	ax = 0
V:
	r = ax
T:
	if 2147483646 < uint32(r) {
		goto o
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(cm) <= uint32(r) {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(cn) <= uint32(r) {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+co+r<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
f:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	y = b + 720
	goto n
U:
	ax = -1
	goto V
e:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aa
	goto f
o:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = S
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	Fn1154(m, b+720, b+464, b+448)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	y = b + 720
	goto n
W:
	if k&4398046511104 != 0 {
		ay = b + 816
		*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
L:
	if base.F64_ge(i, float64(9.007199254740991e+15)) != 0 {
		goto I
	}
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	Fn1158(m, b+816, b+416, b+400, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	v = base.F64_add(i, float64(1))
	goto d
M:
	Fn2536(m, 42, 37240)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn2536(m, 45, 37288)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	cR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aC = base.I32_trunc_sat_f64_u(cR)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aC)
	p = f + aC
	if aB != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(e, base.F64_convert_i32_s(aD)) == 0 {
		u = aD
		goto p
	}
X:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto q
	}
	u = base.I32_trunc_sat_f64_s(e)
p:
	if u < 1 {
		aT = i
		goto Y
	}
	g = 0
	d = i
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cv) <= uint32(g) {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cw) <= uint32(g) {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(f+cx+g<<3)))
	if bn == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	U = base.F64_convert_i32_s(g)
	if -1 < g {
		s = g
		goto aa
	}
	if base.F64_gt(U, float64(0)) != 0 {
		goto ab
	}
	aG = 0
ac:
	s = aG
aa:
	if 2147483646 < uint32(s) {
		goto r
	}
	if base.F64_ne(U, base.F64_convert_i32_u(s)) != 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cy) <= uint32(s) {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cz) <= uint32(s) {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+cA+s<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
i:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bK
ae:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto s
	}
	A = base.I32_trunc_sat_f64_u(d)
af:
	if 2147483646 < uint32(A) {
		goto t
	}
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto t
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	Fn2613(m, N, A, b+272)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bO
c:
	aS = base.F64_add(d, float64(1))
	aK = g + 1
	if aK < g {
		goto ag
	}
	O = aK
ah:
	if O < u {
		g = O
		d = aS
		goto Z
	}
	aT = aS
Y:
	v = base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(u)), aT)
	goto d
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ai
	}
	aE = 2147483647
aj:
	if base.F64_ne(e, e) != 0 {
		goto ak
	}
	aF = aE
al:
	u = aF
	goto p
ai:
	aE = -2147483648
	goto aj
ak:
	aF = 0
	goto al
h:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ae
	goto i
g:
	aR = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aR
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn1156(m, b+816, b+256, b+240)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(cS, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = aM
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Fn1154(m, b+816, b+224, b+208)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	if base.F64_gt(d, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto u
	}
	z = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(z) {
		goto v
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto v
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn2613(m, N, z, b+144)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bC
	goto c
ab:
	aG = -1
	goto ac
r:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	bq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	Fn1154(m, b+688, b+352, b+336)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ae
ad:
	if l&4398046511104 != 0 {
		aH = b + 816
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto i
u:
	if base.F64_gt(d, float64(0)) != 0 {
		goto an
	}
	aI = 0
ao:
	z = aI
	goto am
an:
	aI = -1
	goto ao
v:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bI
	Fn1159(m, b+672, b+192, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto c
s:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ap
	}
	aJ = 0
aq:
	A = aJ
	goto af
ap:
	aJ = -1
	goto aq
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	Fn1159(m, b+672, b+320, b+304, b+288)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto c
ag:
	O = 2147483647
	goto ah
R:
	P = 2147483647
	goto S
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, bL, bM, as, bN, bO, bP, bQ, bR, bS, bT, bU, P, at, au, bV int64
	var bW, bX, g, bY, bZ, b0, b1, Q, av, b2, b3, R, aw, ax, b4, b5 int64
	var b6, h, b7, b8, b9, ca, ay, az, cb, cc, cd, ce, i, aA, cf, aB int64
	var cg, ch, ci, cj, aC, aD, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, aE, cw, cx, aF, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aG int64
	var cW, b, cX, aH, aI, x, cY, cZ, aJ, c0, aK, S, aL, d, y, T int32
	var aM, aN, aO, aP, U, j, aQ, V, aR, aS, aT, aU, z, W, k, aV int32
	var aW, aX, X, Y, aY, aZ, a0, a1, a2, c1, a3, c2, c3, Z, a4, A int32
	var a5, c4, a6, aa, B, c5, a7, ab, a8, a9, l, ba, bb, n, bc, e int32
	var ac, c6, ad, o, bd, be, bf, bg, C, bh, c7, c8, bi, bj, p, ae int32
	var c9, bk, da, bl, bm, db, bn, D, dc, af, ag, E, bo, bp, dd, F int32
	var ah, G, de, bq, q, br, bs, df, bt, bu, dg, bv, ai, dh, di, bw int32
	var aj, bx, by, r, bz, dj, dk, ak, al, am, dl, bA, dm, f, s, bB int32
	var bC, H, an, ao, dn, do, dp, bD, I, dq, bE, dr, ds, dt, du, dv int32
	var bF, J, dw, dx, dy, bG, bH, K, dz, dA, dB int32
	var dC, dD, t, ap, dE, L, dF, aq, dG, N, bI, u, dH, v, dI, c float64
	var bJ, bK, dJ, O, dK, w float64
	ar = 0
	cW = m.G0
	b = cW - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ar
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cX != 72 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn1540(m, b+640, b+480)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if as == 0 {
		goto B
	}
	if as != 7 {
		goto i
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(dC) != 0 {
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aH = base.I32_trunc_sat_f64_u(dD)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aH)
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto j
	}
	x = base.I32_trunc_sat_f64_u(t)
C:
	if 2147483646 < uint32(x) {
		goto k
	}
	if base.F64_ne(t, base.F64_convert_i32_u(x)) != 0 {
		goto k
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	Fn2613(m, aH, x, b)
	a = m.M
b:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 704
	return
D:
	Fn2536(m, 42, 6160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2536(m, 42, 6112)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bI = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bc = base.I32_trunc_sat_f64_u(bI)
	if bc == 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+616))
	u = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bI
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cf
	Fn1537(m, b+688, b+416)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = e + bc
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = c6 * 20
	o = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bd = ad + o
	if base.I32_wrap_i64(i) != 5 {
		goto F
	}
	if ad < 1 {
		goto c
	}
	be = base.I32_trunc_sat_f64_u(u)
	bf = 2147483647
	if uint32(be) < uint32(bf) {
		goto G
	}
	bg = bf
H:
	C = o
I:
	bh = e + C
	c7 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if c7 != bg {
		goto J
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+18))))
	if c8&255 == 5 {
		f = C
		goto d
	}
J:
	bi = C + 20
	if bi < bd {
		C = bi
		goto I
	}
c:
	dI = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(dI)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	H = base.I32_trunc_sat_f64_s(c)
K:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = an + s
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(dn) <= uint32(H) {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(do) <= uint32(H) {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cm = *(*int64)(unsafe.Add(a, uint32(an+dp+H<<3)))
	if cm == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	I = base.I32_trunc_sat_f64_u(c)
L:
	if 2147483646 < uint32(I) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(I)) != 0 {
		goto n
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	Fn2613(m, s, I, b+176)
	a = m.M
	goto b
e:
	ba = (int32(uint32(l)>>15) ^ l) * -2048144777
	bb = (int32(uint32(ba)>>13) ^ ba) * -1028477379
	n = int32(uint32(bb)>>16) ^ bb
	goto f
M:
	Z = d + T
	if T < 4 {
		aa = 374761393
		B = d
		goto N
	}
	a4 = 374761393
	A = d
O:
	a5 = A + 4
	c4 = *(*int32)(unsafe.Add(a, uint32(y+4+A)))
	a6 = base.I32_rotl(c4*-1028477379+a4, int32(17)) * 668265263
	if A+8 <= Z {
		a4 = a6
		A = a5
		goto O
	}
	aa = a6
	B = a5
N:
	if Z == B {
		ab = aa
		goto P
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y+B)+4))
	a7 = -1
	ab = base.I32_rotl(c5&int32(int64(a7<<(uint((Z-B)<<3)%32))^int64(a7))*-1028477379+aa, int32(17)) * 668265263
P:
	a8 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	a9 = (int32(uint32(a8)>>13) ^ a8) * -1028477379
	n = int32(uint32(a9)>>16) ^ a9
	goto f
A:
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(R) != 7 {
		h = R
		N = aq
		goto o
	}
	if base.I32_trunc_sat_f64_u(aq) == 0 {
		h = R
		N = aq
		goto o
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	Fn1160(m, b+672, b+576, b+560)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+672))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = b6
	N = dG
o:
	a3 = base.I32_wrap_i64(h)
	if a3 != 5 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = N
p:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ay
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	Fn1549(m, b+688, b+528, b+512, b+496, 14)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
i:
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(P) != 7 {
		g = P
		L = ap
		goto q
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		g = P
		L = ap
		goto q
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	au = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	Fn1160(m, b+672, b+464, b+448)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+680))
	g = bX
	L = dE
q:
	aJ = base.I32_wrap_i64(g)
	if aJ != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = L
r:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Q
	av = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	aK = base.I32_wrap_i64(Q)
	if aK == 5 {
		n = 0
		goto f
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+592))
	S = base.I32_trunc_sat_f64_u(dF)
	aL = 2147483647
	if uint32(S) < uint32(aL) {
		goto S
	}
	d = aL
T:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(y+S)))
	if aK != 67 {
		goto M
	}
	aM = 1
	aN = T << (uint(aM) % 32)
	if aM <= aN {
		goto U
	}
	l = 374761393
	goto e
j:
	if base.F64_gt(t, float64(0)) != 0 {
		goto V
	}
	aI = 0
W:
	x = aI
	goto C
V:
	aI = -1
	goto W
k:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	Fn1159(m, b+608, b+48, b+32, b+16)
	a = m.M
	cY = m.ExcPending
	if cY == 0 {
		goto b
	}
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = L
	if aJ&-129 == 67 {
		bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = bY
		bZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = bZ
		goto r
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b1
	Fn1015(m, b+672, b+432)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto r
S:
	d = S
	goto T
U:
	aO = aN + d
	aP = 0
	U = aP
	j = d + 2
	aQ = aP
	V = 374761393
X:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(y+j+2))))
	aS = int32(int64(aR&255<<(uint(U)%32)) | int64(aQ))
	aT = U + 8
	if aT != 32 {
		z = aT
		W = aS
		k = V
		goto Y
	}
	aU = 0
	z = aU
	W = aU
	k = base.I32_rotl(aS*-1028477379+V, int32(17)) * 668265263
Y:
	aV = int32(uint32(aR) >> 8)
	if aV == 0 {
		X = z
		Y = W
		goto Z
	}
	aW = int32(int64(aV<<(uint(z)%32)) | int64(W))
	aX = z + 8
	if aX == 32 {
		goto aa
	}
	X = aX
	Y = aW
Z:
	if aO <= j {
		goto ab
	}
	a0 = X
	a1 = Y
	a2 = k
ac:
	U = a0
	j = j + 2
	aQ = a1
	V = a2
	goto X
ab:
	if X == 0 {
		l = k
		goto e
	}
	l = base.I32_rotl(Y*-1028477379+k, int32(17)) * 668265263
	goto e
aa:
	aY = base.I32_rotl(aW*-1028477379+k, int32(17)) * 668265263
	aZ = 0
	if j < aO {
		a0 = aZ
		a1 = aZ
		a2 = aY
		goto ac
	}
	l = aY
	goto e
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = N
	if a3&-129 == 67 {
		b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
		goto p
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ca
	Fn1015(m, b+672, b+544)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto p
ad:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+16)))
	if dx&2 == 0 {
		goto D
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cN
	Fn1168(m, b+688, b+320, b+304)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = base.I32_trunc_sat_f64_u(dK)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bG)
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto s
	}
	K = base.I32_trunc_sat_f64_u(w)
ae:
	if 2147483646 < uint32(K) {
		goto t
	}
	if base.F64_ne(w, base.F64_convert_i32_u(K)) != 0 {
		goto t
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cP
	Fn2613(m, bG, K, b+240)
	a = m.M
	goto b
d:
	if f != 0 {
		goto ad
	}
	goto c
F:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bj&8 != 0 {
		goto af
	}
	if ad < 1 {
		goto c
	}
	p = o
ag:
	ae = e + p
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if c9 != n {
		goto ah
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if bk == base.I32_trunc_sat_f64_u(u) {
		f = p
		goto d
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ae+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bk)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aB
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	da = Fn2629(m, b+352, b+336)
	a = m.M
	if da != 0 {
		f = p
		goto d
	}
ah:
	bl = p + 20
	if bl < bd {
		p = bl
		goto ag
	}
	goto c
G:
	bg = be
	goto H
af:
	if bj&32 == 0 {
		goto ai
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	bm = b + 688
	db = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*float64)(unsafe.Add(a, uint32(b+400)))
	D = bn + base.I32_trunc_sat_f64_u(dH)
	dc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	af = bn + dc
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+19)))
	E = ag & 31
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	bp = int32(1) << (uint(ag) % 32)
	if bp < 16 {
		F = db
		goto u
	}
	if 15 < uint32(E) {
		goto aj
	}
	v = base.F64_convert_i32_u(int32(5) << (uint(E) % 32))
ak:
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto v
	}
	F = base.I32_trunc_sat_f64_s(v)
u:
	ah = int32(int64(af) + int64(int32(20)<<(uint(ag)%32)))
	if F == 0 {
		goto al
	}
	base.MemoryFill(m, ah, int32(0), F)
al:
	if bo < 1 {
		goto am
	}
	G = 0
an:
	de = *(*int32)(unsafe.Add(a, uint32(af+G*20)))
	bq = de
ao:
	q = bq & int32(int64(int32(2)<<(uint(E)%32))+int64(int32(-1)))
	if bp < 32769 {
		goto ap
	}
	br = 2
	bs = ah + int32(uint32(q)>>(uint(br)%32))*20 + q<<(uint(br)%32)&12
	df = *(*int32)(unsafe.Add(a, uint32(bs)))
	if df != 0 {
		goto w
	}
	bt = G + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	ai = bt
aq:
	if ai != bo {
		G = ai
		goto an
	}
am:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bm))) = aC
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = aC
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	di = dh & 223
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(di)
ai:
	bw = e + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+19)))
	bx = int32(int64(bw) + int64(int32(20)<<(uint(aj)%32)))
	by = n
ar:
	r = by & int32(int64(int32(2)<<(uint(aj)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aj)%32) < 32769 {
		goto as
	}
	bz = 2
	dj = *(*int32)(unsafe.Add(a, uint32(bx+int32(uint32(r)>>(uint(bz)%32))*20+r<<(uint(bz)%32)&12)))
	ak = dj
at:
	if ak == 0 {
		goto c
	}
	al = o + -20 + ak*20
	am = e + al
	dl = *(*int32)(unsafe.Add(a, uint32(am)))
	if dl != n {
		goto au
	}
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bA == base.I32_trunc_sat_f64_u(u) {
		f = al
		goto d
	}
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(am)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aD
	ck = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	dm = Fn2629(m, b+384, b+368)
	a = m.M
	if dm != 0 {
		f = al
		goto d
	}
au:
	by = r + 1
	goto ar
v:
	dd = Fn2525(m, v)
	a = m.M
	F = dd
	goto u
aj:
	v = base.F64_convert_i32_s(int32(10) << (uint(E) % 32))
	goto ak
av:
	bv = G + 1
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(bv)
	ai = bv
	goto aq
w:
	bq = q + 1
	goto ao
ap:
	bu = ah + q>>3*20 + q<<1&14
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dg == 0 {
		goto av
	}
	goto w
as:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(bx+r>>3*20+r<<1&14))))
	ak = dk
	goto at
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aw
	}
	bB = 2147483647
ax:
	if base.F64_ne(c, c) != 0 {
		goto ay
	}
	bC = bB
az:
	H = bC
	goto K
aw:
	bB = -2147483648
	goto ax
ay:
	bC = 0
	goto az
g:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aE
	bE = base.I32_wrap_i64(aE)
	if bE == 7 {
		goto x
	}
	if bE != 33 {
		goto aA
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	Fn1278(m, b+688, b+160)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aF+-1) {
		goto aB
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bK = float64(0)
	O = base.F64_convert_i32_u(base.F64_gt(bJ, bK) | base.F64_lt(bJ, bK) ^ 1)
h:
	if base.F64_ne(O, float64(0)) != 0 {
		goto E
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(s)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto y
	}
	J = base.I32_trunc_sat_f64_u(c)
aD:
	if 2147483646 < uint32(J) {
		goto z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(J)) != 0 {
		goto z
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	Fn2613(m, s, J, b+64)
	a = m.M
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aE
	}
	bD = 0
aF:
	I = bD
	goto L
aE:
	bD = -1
	goto aF
n:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	Fn1159(m, b+608, b+224, b+208, b+192)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
x:
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+672))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(dJ))+4)))
	O = base.F64_convert_i32_u(dv & 1)
	goto h
aA:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cB
	Fn1162(m, b+672, b+128)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if du != 7 {
		goto aC
	}
	goto x
aB:
	if base.B2i32(aF == 0) != 0 {
		O = base.F64_convert_i32_u(int32(1))
		goto h
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cz
	ds = Fn2522(m, b+144)
	a = m.M
	O = base.F64_convert_i32_u(base.B2i32(ds == 0))
	goto h
y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aG
	}
	bF = 0
aH:
	J = bF
	goto aD
aG:
	bF = -1
	goto aH
z:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	Fn1159(m, b+608, b+112, b+96, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
s:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aI
	}
	bH = 0
aJ:
	K = bH
	goto ae
aI:
	bH = -1
	goto aJ
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cV
	Fn1159(m, b+608, b+288, b+272, b+256)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, af, ag, bX, bY, ah, bZ, b0, b1, b2, b3, b4, ai, i, aj, ak int64
	var al, b5, H, b6, b7, am, an, b8, b9, ca, u, cb, I, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, ao, ap, cl, cm, aq, ar, cn, co, cp, cq int64
	var as, at, cr, cs, au, av, ct, cu, aw, cv, ax, ay, cw, cx, az, cy int64
	var cz, cA, cB, cC, aA, aB, cD, cE, aC, aD, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, aE, cN, aF, aG, aH, cO, aI, aJ, aK, cP, aL, aM, cQ, cR int64
	var cS, b, aN, aO, J, v, cT, cU, cV, cW, d, cX, w, aP, aQ, cY int32
	var aR, cZ, aS, aT, c0, aU, c, g, c1, aV, c2, aW, aX, c3, c4, c5 int32
	var aY, c6, aZ, a0, c7, c8, c9, da, a1, db, a2, a3, dc, dd, n, K int32
	var de, e, a4, df, a5, L, dg, dh, di, dj, dk, dl, dm, dn, a6, do int32
	var a7, dp, a8, dq, a9, ba, dr, ds, dt, du, dv, x, bb, bc, N, y int32
	var dw, dx, dy, z, h, dz, bd, be, bf, bg, dA, dB, dC, dD, dE, dF int32
	var dG, dH, bh, bi, O, A, dI, dJ, dK, B, j, dL, bj, bk, bl, bm int32
	var dM, dN, dO, bn, P, bo, C, bp, dP, bq, br, Q, R, dQ, bs, S int32
	var bt, bu, bv, T, o, U, p, bw, bx, q, V, dR, by, dS, bz, W int32
	var X, D, bA, bB, bC, E, Y, F, dT, bD, r, bE, bF, dU, bG, bH int32
	var dV, bI, Z, dW, dX, bJ, aa, bK, bL, s, bM, dY, dZ, ab, ac, ad int32
	var d0, bN, d1, t, bO, d2, d3, d4, d5 int32
	var d6, bP, d7, bQ, d8, d9, ea, eb, ec, bR, ed, ee, ef, eg, l, ae float64
	var bS, bT, G, bU, bV, bW, k float64
	_ = du
	f = 0
	cS = m.G0
	b = cS - 768
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[5]))))
	J = aN * 12
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	cT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	if uint32(cT) <= uint32(v) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6]))) = v + aO
	cU = *(*int32)(unsafe.Add(a, _consts[8]))
	cV = 37
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(v)>>4)))) = uint8(cV)
	d = v
p:
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(cX+d))) = 0
	w = d + 32
	aP = 0
q:
	aQ = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = cY + w
	*(*uint8)(unsafe.Add(a, uint32(aR+-16))) = uint8(aQ)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(aR+-24))) = af
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = cZ + w
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(aS+-8))) = af
	aT = aP + 2
	if 4 != aT {
		w = w + 32
		aP = aT
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c0+d)+4)) = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == 6 {
		goto r
	}
	if aU != 33 {
		goto s
	}
r:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + d
	d6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = d6
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto e
	}
	c1 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	if aV == c1 {
		goto e
	}
	if uint32(d) < uint32(aV) {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[15]))
	aW = int32(uint32(d) >> 5)
	aX = c2 + aW&134217472 + aW&224
	bX = *(*int64)(unsafe.Add(a, uint32(aX)))
	bY = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(bY^-1) == 0 {
		goto e
	}
t:
	c3 = *(*int32)(unsafe.Add(a, _consts[16]))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3+int32(uint32(d)>>9)))) = uint8(c4)
e:
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(ah)
	bP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = bP
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto f
	}
	c5 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	if aY == c5 {
		goto f
	}
	if uint32(d) < uint32(aY) {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[15]))
	aZ = int32(uint32(d) >> 5)
	a0 = c6 + aZ&134217472 + aZ&224
	bZ = *(*int64)(unsafe.Add(a, uint32(a0)))
	b0 = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if bZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b0^-1) == 0 {
		goto f
	}
u:
	c7 = *(*int32)(unsafe.Add(a, _consts[16]))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c7+int32(uint32(d)>>9)))) = uint8(c8)
f:
	c9 = 6
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(c9)
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d7))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bQ
	da = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a1 == da {
		goto h
	}
	if uint32(d) < uint32(a1) {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = int32(uint32(d) >> 5)
	a3 = db + a2&134217472 + a2&224
	b1 = *(*int64)(unsafe.Add(a, uint32(a3)))
	b2 = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if b1&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b2^-1) == 0 {
		goto h
	}
v:
	dc = *(*int32)(unsafe.Add(a, _consts[16]))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(d)>>9)))) = uint8(dd)
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b4
	n = b + 752
	K = b + 480
	de = m.G0
	e = de - 48
	m.G0 = e
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if a4 == 6 {
		goto w
	}
	if a4 != 33 {
		goto x
	}
	df = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = *(*float64)(unsafe.Add(a, uint32(K)))
	L = a5 + base.I32_trunc_sat_f64_u(d8)
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if dg == df {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if dh != 0 {
		goto z
	}
y:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ai
c:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(e))) = al
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ak
	Fn1254(m, n, e)
	a = m.M
i:
	m.G0 = e + 48
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[69]))
	ea = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a6 = Fn2516(m, dm, 6)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = a6 + do
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(a7))) = dn + base.F64_eq(ea, float64(0))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(a6)
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	H = 6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(H)
	eb = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eb
	dp = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a8 == dp {
		goto j
	}
	if uint32(d) < uint32(a8) {
		goto A
	}
	dq = *(*int32)(unsafe.Add(a, _consts[15]))
	a9 = int32(uint32(d) >> 5)
	ba = dq + a9&134217472 + a9&224
	b6 = *(*int64)(unsafe.Add(a, uint32(ba)))
	b7 = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if b6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(b7^-1) == 0 {
		goto j
	}
A:
	dr = *(*int32)(unsafe.Add(a, _consts[16]))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(d)>>9)))) = uint8(ds)
j:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	Fn1172(m, b+688, b+464, b+448, -2059810993)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	u = *(*int64)(unsafe.Add(a, uint32(b)+696))
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 4674852961443119104
	du = base.B2i32(u&4294967167 == 67)
	if u&4294967167 == 67 {
		goto B
	}
	bR = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bR
	if u&4294967167 == 67 {
		goto D
	}
	I = 195
E:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	if I&4294967167 == 67 {
		goto F
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cd
	Fn1015(m, b+752, b+432)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cf
F:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cj
	Fn1200(m, b+752, b+416, b+400)
	a = m.M
	ed = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+760))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	bb = 7
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	N = x * 12
	y = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	if uint32(dw) <= uint32(y) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6]))) = y + bc
	dx = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(y)>>4)))) = uint8(bb)
	z = y
H:
	h = c + z
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841730
	dz = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(dz)
	bd = z + 16
	be = 2147483647
	if uint32(bd) < uint32(be) {
		goto I
	}
	bf = be
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bf
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ed
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(z)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if bg != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = 4505180175335426
	ao = 4697255923175915520
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ap
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cm
	Fn1489(m, b+752, b+384, 1048784, b+368)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
L:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aq
	ar = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ar
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	cp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cq
	Fn1173(m, b+752, b+352, b+336, b+320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	at = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	Fn1174(m, b+656, b+304, b+288)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if dD != 0 {
		goto M
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.I32_trunc_sat_f64_u(ee) == 0 {
		goto k
	}
M:
	au = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn1172(m, b+752, b+272, b+256, 344506837)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	cv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cv
	if base.I32_wrap_i64(aw) != 1 {
		goto k
	}
	ax = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	cw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	Fn1172(m, b+752, b+240, b+224, 344506837)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = az
	cy = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	if base.I32_wrap_i64(az) != 1 {
		goto N
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = ef
O:
	ae = float64(0)
	if base.F64_gt(l, ae)|base.F64_lt(l, ae) != 1 {
		G = ae
		goto g
	}
	if base.F64_ne(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto P
	}
	G = l
g:
	dH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(bP))))
	bU = base.F64_sub(G, base.F64_convert_i32_u(dH))
	if base.F64_lt(bU, float64(0)) == 0 {
		bV = bU
		goto Q
	}
k:
	bV = float64(0)
Q:
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
	bh = 7
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[5]))))
	O = x * 12
	A = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	dI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	if uint32(dI) <= uint32(A) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6]))) = A + bi
	dJ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(dJ+int32(uint32(A)>>4)))) = uint8(bh)
	B = A
S:
	j = c + B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 281474976841730
	dL = 513
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dL)
	bj = B + 16
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto T
	}
	bl = bk
U:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bl
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(B)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if bm != 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 2
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = 4505317614288898
	aA = 4697256060614868992
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aB
	cD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cE
	Fn1489(m, b+752, b+192, 1048856, b+176)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
W:
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	aD = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aD
	cF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aC
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	Fn1173(m, b+752, b+160, b+144, b+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	Fn1162(m, b+640, b+112)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	bn = 328
	P = *(*int32)(unsafe.Add(a, uint32(c)+328))
	bo = P + bn
	if P < 4 {
		Q = bn
		R = 374761393
		goto X
	}
	C = 332
	bp = 374761393
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bq = base.I32_rotl(dP*-1028477379+bp, int32(17)) * 668265263
	br = C + 4
	if br <= bo {
		C = br
		bp = bq
		goto Y
	}
	Q = C + 0
	R = bq
X:
	if Q == bo {
		S = R
		goto Z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+Q)+4))
	bs = -1
	S = base.I32_rotl(dQ&int32(int64(bs<<(uint(P<<3)%32))^int64(bs))*-1028477379+R, int32(17)) * 668265263
Z:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bt = base.I32_trunc_sat_f64_u(bW)
	if bt == 0 {
		goto b
	}
	bu = (int32(uint32(S)>>15) ^ S) * -2048144777
	bv = (int32(uint32(bu)>>13) ^ bu) * -1028477379
	T = int32(uint32(bv)>>16) ^ bv
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	Fn1537(m, b+752, b+96)
	a = m.M
	o = c + bt
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bw&8 != 0 {
		goto aa
	}
	bx = U * 20
	if bx < 1 {
		goto b
	}
	q = p
ab:
	V = c + q
	dR = *(*int32)(unsafe.Add(a, uint32(V)))
	if dR != T {
		goto ac
	}
	by = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if by == 328 {
		t = q
		goto d
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(V+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(by)
	aG = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aF
	cO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	dS = Fn2629(m, b+48, b+32)
	a = m.M
	if dS != 0 {
		t = q
		goto d
	}
ac:
	bz = q + 20
	if bz < bx+p {
		q = bz
		goto ab
	}
b:
	m.G0 = b + 768
	return
o:
	cW = Fn2538(m, aO, 37)
	a = m.M
	d = cW
	goto p
s:
	Fn2536(m, 42, 33408)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	d9 = *(*float64)(unsafe.Add(a, uint32(K)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+base.I32_trunc_sat_f64_u(d9))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[47]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(dl)>>4) & 1)
	goto i
x:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto i
z:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(a5+di)))
	if i == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aj
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aj
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2517(m, e+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
B:
	bR = ec
	goto C
D:
	I = u
	goto E
G:
	dy = Fn2538(m, bc, bb)
	a = m.M
	z = dy
	goto H
I:
	bf = bd
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bg)
	goto L
N:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	Fn1022(m, b+752, b+208)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+752))
	l = eg
	goto O
P:
	bS = float64(0)
	bT = base.F64_trunc(l)
	if base.F64_eq(bT, bS) != 0 {
		G = bS
		goto g
	}
	G = bT
	goto g
R:
	dK = Fn2538(m, bi, bh)
	a = m.M
	B = dK
	goto S
T:
	bl = bj
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bm)
	goto W
d:
	if t == 0 {
		goto b
	}
	bO = c + t
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	d3 = d2 | 2
	*(*uint8)(unsafe.Add(a, uint32(bO)+16)) = uint8(d3)
	aL = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	Fn1168(m, b+752, b+16, b)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto b
aa:
	if bw&32 == 0 {
		goto ad
	}
	W = c + p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+19)))
	D = X & 31
	bA = int32(1) << (uint(X) % 32)
	if bA < 16 {
		E = 0
		goto l
	}
	if 15 < uint32(D) {
		goto ae
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
af:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto m
	}
	E = base.I32_trunc_sat_f64_s(k)
l:
	Y = int32(int64(W) + int64(int32(20)<<(uint(X)%32)))
	if E == 0 {
		goto ag
	}
	base.MemoryFill(m, Y, int32(0), E)
ag:
	if U < 1 {
		goto ah
	}
	F = 0
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(W+F*20)))
	bD = dT
aj:
	r = bD & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if bA < 32769 {
		goto ak
	}
	bE = 2
	bF = Y + int32(uint32(r)>>(uint(bE)%32))*20 + r<<(uint(bE)%32)&12
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dU != 0 {
		goto n
	}
	bG = F + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	Z = bG
al:
	if Z != U {
		F = Z
		goto ai
	}
ah:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	dX = dW & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dX)
ad:
	bJ = c + p
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+19)))
	bK = int32(int64(bJ) + int64(int32(20)<<(uint(aa)%32)))
	bL = T
am:
	s = bL & int32(int64(int32(2)<<(uint(aa)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aa)%32) < 32769 {
		goto an
	}
	bM = 2
	dY = *(*int32)(unsafe.Add(a, uint32(bK+int32(uint32(s)>>(uint(bM)%32))*20+s<<(uint(bM)%32)&12)))
	ab = dY
ao:
	if ab == 0 {
		goto b
	}
	ac = p + -20 + ab*20
	ad = c + ac
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if d0 != T {
		goto ap
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bN == 328 {
		t = ac
		goto d
	}
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ad)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bN)
	aJ = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	d1 = Fn2629(m, b+80, b+64)
	a = m.M
	if d1 != 0 {
		t = ac
		goto d
	}
ap:
	bL = s + 1
	goto am
m:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aq
	}
	bB = 2147483647
ar:
	if base.F64_ne(k, k) != 0 {
		goto as
	}
	bC = bB
at:
	E = bC
	goto l
ae:
	k = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto af
aq:
	bB = -2147483648
	goto ar
as:
	bC = 0
	goto at
au:
	bI = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(bI)
	Z = bI
	goto al
n:
	bD = r + 1
	goto aj
ak:
	bH = Y + r>>3*20 + r<<1&14
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if dV == 0 {
		goto au
	}
	goto n
an:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK+s>>3*20+s<<1&14))))
	ab = dZ
	goto ao
}
func Fn1232(m *base.Module) int32 {
	a := m.M
	var fz, fA, b, aD, fB, fC, by, fD, fE, fF, bz, fG, c, j, fH, bA int32
	var g, bB, fI, fJ, H, bC, fK, I, fL, fM, bD, bE, aE, bF, bG, bH int32
	var aF, aG, bI, fN, fO, fP, fQ, fR, bJ, bK, J, fS, fT, bL, bM, fU int32
	var bN, fV, fW, bO, h, n, fX, o, e, p, fY, bP, K, aH, aI, bQ int32
	var fZ, f0, aJ, aK, L, N, f1, f2, bR, bS, f3, bT, bU, bV, bW, f4 int32
	var bX, bY, q, f5, f6, aL, f7, f8, f9, O, P, ga, bZ, b0, b1, b2 int32
	var gb, gc, aM, gd, b3, b4, ge, gf, gg, b5, b6, b7, gh, b8, b9, gi int32
	var aN, r, ca, gj, cb, gk, gl, aO, gm, Q, gn, gp, aP, R, aQ, gq int32
	var gr, aR, cc, k, gs, aS, gt, gu, gv, S, T, gw, cd, ce, cf, cg int32
	var gx, gy, aT, gz, ch, ci, gA, gB, gC, cj, ck, cl, gD, cm, cn, v int32
	var gE, aU, gF, gG, gH, U, V, gI, co, cp, cq, cr, gJ, gK, aV, gL int32
	var cs, ct, gM, gN, gO, cu, cv, cw, gP, cx, cy, gQ, gR, gS, aW, aX int32
	var gT, cz, aY, gU, gV, cA, w, gW, aZ, gX, gY, gZ, W, X, g0, cB int32
	var cC, cD, cE, g1, g2, a0, g3, cF, cG, g4, g5, g6, cH, cI, cJ, g7 int32
	var cK, cL, g8, Y, x, y, g9, a1, ha, hb, hc, Z, aa, hd, cM, cN int32
	var cO, cP, he, hf, a2, hg, cQ, cR, hh, hi, hj, cS, cT, cU, hk, cV int32
	var cW, z, hl, a3, hm, hn, ho, ab, ac, hp, cX, cY, cZ, c0, hq, hr int32
	var a4, hs, c1, c2, ht, hu, hv, c3, c4, c5, hw, c6, c7, A, hx, a5 int32
	var hy, hz, hA, ad, ae, hB, c8, c9, da, db, hC, hD, a6, hE, dc, dd int32
	var hF, hG, hH, de, df, dg, hI, dh, di, B, hJ, a7, hK, hL, hM, af int32
	var ag, hN, dj, dk, dl, dm, hO, hP, a8, hQ, dn, do, hR, hS, hT, dp int32
	var dq, dr, hU, ds, dt, C, hV, a9, hW, hX, hY, ah, ai, hZ, du, dv int32
	var dw, dx, h0, h1, ba, h2, dy, dz, h3, h4, h5, dA, dB, dC, h6, dD int32
	var dE, s, h7, bb, h8, h9, ia, aj, ak, ib, dF, dG, dH, dI, ic, id int32
	var bc, ie, dJ, dK, ig, ih, ii, dL, dM, dN, ij, dO, dP, D, ik, bd int32
	var il, im, in, al, am, io, dQ, dR, dS, dT, ip, iq, be, ir, dU, dV int32
	var is, it, iu, dW, dX, dY, iv, dZ, d0, t, iw, bf, ix, iy, iz, an int32
	var ao, iA, d1, d2, d3, d4, iB, iC, bg, iD, d5, d6, iE, iF, iG, d7 int32
	var d8, d9, iH, ea, eb, E, iI, bh, iJ, iK, iL, ap, aq, iM, ec, ed int32
	var ee, ef, iN, iO, bi, iP, eg, eh, iQ, iR, iS, ei, ej, ek, iT, el int32
	var em, iU, iV, iW, iX, iY, iZ, i0, i1, en, bj, i2, eo, F, i3, bk int32
	var i4, i5, i6, ar, as, i7, ep, eq, er, es, i8, i9, bl, ja, et, eu int32
	var jb, jc, jd, ev, ew, ex, je, ey, ez, jf, G, jg, bm, jh, ji, jj int32
	var at, au, jk, eA, eB, eC, eD, jl, jm, bn, jn, eE, eF, jo, jp, jq int32
	var eG, eH, eI, jr, eJ, eK, eL, eM, eN, js, u, jt, eO, ju, jv, jw int32
	var jx, jy, jz, l, jA, jB, bo, jC, jD, jE, jF, jG, jH, bp, i, jI int32
	var jJ, jK, jL, bq, jM, jN, jO, av, aw, jP, eP, eQ, eR, eS, jQ, jR int32
	var br, jS, eT, eU, jT, jU, jV, eV, eW, eX, jW, eY, eZ, jX, jY, jZ int32
	var j0, j1, j2, j3, bs, ax, bt, j4, j5, bu, ay, az, j6, j7, bv, e0 int32
	var f, j8, bw, j9, ka, kb, aA, aB, kc, e1, e2, e3, e4, kd, ke, bx int32
	var kf, e5, e6, kg, kh, ki, e7, e8, e9, kj, fa, fb, d int32
	var fc, fd, fe, ff, fg, fh, fi, kk, kl, fj, km, kn, fk, ko, fl, fm int64
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, aC, ky, kz, kA, kB, kC, kD float64
	var kE, kF, fx, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS float64
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 float64
	var k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo float64
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE float64
	var lF, lG, fy, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT float64
	var lU, lV float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fz, fC, fF, fH, fS, fT, fX, fY, f5, f9, gi, gj, gm, gv, gH, gQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gT, gZ, g8, hc, ho, hA, hM, hY, ia, in, iz, iL, iW, iZ, i2, i6
	_, _, _, _, _, _, _, _, _, _ = jf, jj, jt, ju, jx, jC, jF, jI, jO, kb
	fz = 0
	fc = 0
	fA = m.G0
	b = fA - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fc
	aD = *(*int32)(unsafe.Add(a, _consts[81]))
	fB = *(*int32)(unsafe.Add(a, _consts[82]))
	if fB <= aD {
		goto I
	}
	kp = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(kp, float64(0)) != 0 {
		goto J
	}
	fC = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	kq = *(*float64)(unsafe.Add(a, _consts[84]))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(kq)+aD<<1)+4)))
	c = fD
	j = by
K:
	fH = 0
	bA = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[86])) = 1
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	bB = Fn1633(m, c)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	if bB < 0 {
		goto L
	}
	ff = 2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ff
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ff
	fJ = 0
	H = Fn1212(m, g, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[85]))
	if bC&2 == fJ {
		I = H
		goto h
	}
	if H < 1 {
		I = H
		goto h
	}
	fK = Fn1211(m, g, H, base.B2i32(bC&144 == 0))
	a = m.M
	I = fK
h:
	ks = *(*float64)(unsafe.Add(a, uint32(b+32)))
	if base.F64_ne(ks, float64(0)) != 0 {
		goto M
	}
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = I
	aG = fL
N:
	if aF != 1 {
		goto e
	}
	ku = *(*float64)(unsafe.Add(a, _consts[89]))
	bI = aG + base.I32_trunc_sat_f64_u(ku) + g<<3
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fN != 0 {
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if fO < 1114111 {
		goto e
	}
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = g
	fQ = Fn1051(m, 3, fP)
	a = m.M
	J = fQ
O:
	fh = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = fh
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fi
	fS = 0
	kk = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kk
	fT = 8
	kl = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fh
	kw = *(*float64)(unsafe.Add(a, _consts[87]))
	fj = int64(*(*uint32)(unsafe.Add(a, _consts[86])))
	bL = Fn2642(m, b+16, b)
	a = m.M
	if bL != 2 {
		bN = bL
		goto P
	}
	if fj == 2 {
		goto i
	}
	if fj&4294967167 != 67 {
		goto i
	}
	bM = base.I32_trunc_sat_f64_u(kw)
	if bM == 0 {
		d = J
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(j+bM)))
	bN = base.B2i32(fU == 0)
P:
	if bN != 0 {
		d = J
		goto a
	}
i:
	fV = Fn1062(m, J)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto b
	}
	d = fV
a:
	m.G0 = b + 368
	return d
J:
	fF = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	kr = *(*float64)(unsafe.Add(a, _consts[84]))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(kr)+aD)+4)))
	c = fG
	j = bz
	goto K
I:
	fd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fd
	fe = 4665509311630278656
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	Fn1207(m, b, b+176)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
L:
	bO = 1
	h = int32(uint32(bA)>>7) & bO
	n = int32(uint32(bA)>>4) & bO
	if 8 < uint32(c+-49) {
		goto Q
	}
	fX = 0
	kx = *(*float64)(unsafe.Add(a, _consts[84]))
	o = j + base.I32_trunc_sat_f64_u(kx)
	aC = *(*float64)(unsafe.Add(a, _consts[83]))
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	fY = base.B2i32(p <= e)
	if p <= e {
		N = -1
		goto j
	}
	bP = o + 4
	K = 0
	aH = e
	aI = e << 1
	bQ = -1
R:
	if base.F64_eq(aC, float64(0)) != 0 {
		goto S
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bP+aI))))
	aJ = fZ
T:
	if uint32(aJ+-58) < 4294967286 {
		N = bQ
		goto j
	}
	aK = aH + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = aK
	if K < 214748364 {
		goto U
	}
	L = K
V:
	if p != aK {
		K = L
		aH = aK
		aI = aI + 2
		bQ = L
		goto R
	}
	N = L
j:
	f1 = *(*int32)(unsafe.Add(a, _consts[90]))
	if f1 < N {
		goto W
	}
	f2 = 0
	bR = Fn1051(m, 5, f2)
	a = m.M
	ky = *(*float64)(unsafe.Add(a, _consts[91]))
	bS = j + bR*24 + base.I32_trunc_sat_f64_u(ky)
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = N
	f3 = *(*int32)(unsafe.Add(a, _consts[85]))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = int32(uint32(f3)>>(uint(bT)%32)) & bT
	d = bR
	goto a
M:
	fM = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = Fn1212(m, g, I)
	a = m.M
	aE = Fn1214(m, g, bE, 1114111)
	a = m.M
	bF = aE << 3
	if bF == fM {
		goto X
	}
	kt = *(*float64)(unsafe.Add(a, _consts[89]))
	bG = bD + base.I32_trunc_sat_f64_u(kt)
	bH = 3
	base.MemoryCopy(m, bG+g<<(uint(bH)%32), bG+(bE+g)<<(uint(bH)%32), bF)
X:
	*(*int32)(unsafe.Add(a, _consts[88])) = aE + g
	aF = aE
	aG = bD
	goto N
e:
	fR = 0
	bJ = Fn1051(m, 2, fR)
	a = m.M
	kv = *(*float64)(unsafe.Add(a, _consts[91]))
	bK = aG + bJ*24 + base.I32_trunc_sat_f64_u(kv)
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = g
	J = bJ
	goto O
c:
	j8 = m.G0
	bw = j8 - 16
	m.G0 = bw
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if j9&2 != 0 {
		goto Y
	}
	ka = *(*int32)(unsafe.Add(a, _consts[0]))
	e9 = ka
Z:
	kj = 0
	fa = Fn1051(m, 1, kj)
	a = m.M
	lV = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(e9+fa*24+base.I32_trunc_sat_f64_u(lV))+4)) = f
	fb = fa
aa:
	m.G0 = bw + 16
	d = fb
	goto a
k:
	if uint32(bs+-56) < 4294967288 {
		f = bU
		goto c
	}
	ax = e + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = ax
	bt = bs + -48
	if p <= ax {
		f = bt
		goto c
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto ab
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ax)+4)))
	bu = j4
ac:
	if uint32(bu+-56) < 4294967288 {
		f = bt
		goto c
	}
	ay = e + 2
	*(*int32)(unsafe.Add(a, _consts[81])) = ay
	az = bu + bt<<3 + -48
	if p <= ay {
		f = az
		goto c
	}
	if base.F64_ne(aC, float64(0)) != 0 {
		goto ad
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay)+4)))
	bv = j6
ae:
	if uint32(bv+-56) < 4294967288 {
		f = az
		goto c
	}
	e0 = bv + az<<3 + -48
	if 255 < uint32(e0) {
		f = az
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = e + 3
	f = e0
	goto c
af:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	bs = j3
	goto k
ag:
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fv
	fw = 4673738056652554240
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fv
	Fn1207(m, b, b+64)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ft = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ft
	fu = 4673727061536276480
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ft
	Fn1207(m, b, b+112)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fr
	fs = 4673716066419998720
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	Fn1207(m, b, b+96)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fp
	fq = 4673705071303720960
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fp
	Fn1207(m, b, b+80)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fn
	fo = 4673628105489776640
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fn
	Fn1207(m, b, b+128)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fl
	fm = 4673617110373498880
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	Fn1207(m, b, b+48)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if c == 107 {
		goto am
	}
	if c != 48 {
		goto an
	}
	gi = 0
	aN = *(*int32)(unsafe.Add(a, _consts[81]))
	r = aN + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = r
	ca = *(*int32)(unsafe.Add(a, _consts[82]))
	if ca <= r {
		goto f
	}
	gj = 0
	kD = *(*float64)(unsafe.Add(a, _consts[84]))
	cb = j + base.I32_trunc_sat_f64_u(kD)
	kE = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(kE, float64(0)) != 0 {
		goto ao
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(cb+r<<1)+4)))
	aO = gk
ap:
	if 9 < uint32(aO+-48) {
		goto f
	}
	if n|h != 0 {
		goto ak
	}
	if 55 < uint32(aO) {
		goto f
	}
	gm = 0
	kF = *(*float64)(unsafe.Add(a, _consts[84]))
	Q = j + base.I32_trunc_sat_f64_u(kF)
	fx = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(fx, float64(0)) != 0 {
		goto aq
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(Q+r<<1)+4)))
	aP = gn
ar:
	if uint32(aP+-56) < 4294967288 {
		k = 0
		goto g
	}
	R = aN + 2
	*(*int32)(unsafe.Add(a, _consts[81])) = R
	aQ = aP + -48
	if ca <= R {
		k = aQ
		goto g
	}
	if base.F64_ne(fx, float64(0)) != 0 {
		goto as
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R)+4)))
	aR = gq
at:
	if uint32(aR+-56) < 4294967288 {
		k = aQ
		goto g
	}
	cc = 3
	*(*int32)(unsafe.Add(a, _consts[81])) = aN + cc
	k = aR + aQ<<(uint(cc)%32) + -48
g:
	gs = m.G0
	aS = gs - 16
	m.G0 = aS
	gt = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if gt&2 != 0 {
		goto au
	}
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = gu
av:
	gD = 0
	cm = Fn1051(m, 1, gD)
	a = m.M
	kJ = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(cl+cm*24+base.I32_trunc_sat_f64_u(kJ))+4)) = k
	cn = cm
aw:
	m.G0 = aS + 16
	d = cn
	goto a
S:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bP+aH))))
	aJ = f0
	goto T
U:
	L = K*10 + aJ + -48
	goto V
W:
	if n|h != 0 {
		goto al
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = e
	if p <= e {
		f = bU
		goto c
	}
	if base.F64_eq(aC, float64(0)) != 0 {
		goto ax
	}
	bV = o + e<<1
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	if 56 <= uint32(bW) {
		q = bW
		goto l
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	bs = f4
	goto k
l:
	f5 = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = e + 1
	f6 = m.G0
	aL = f6 - 16
	m.G0 = aL
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if f7&2 != 0 {
		goto ay
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = f8
az:
	gh = 0
	b8 = Fn1051(m, 1, gh)
	a = m.M
	kC = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b7+b8*24+base.I32_trunc_sat_f64_u(kC))+4)) = q
	b9 = b8
aA:
	m.G0 = aL + 16
	d = b9
	goto a
ax:
	bX = o + e
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if uint32(bY) < 56 {
		goto af
	}
	q = bY
	goto l
ay:
	f9 = 0
	O = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, aL, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = *(*int32)(unsafe.Add(a, _consts[88]))
	kz = *(*float64)(unsafe.Add(a, _consts[89]))
	bZ = ga<<3 + base.I32_trunc_sat_f64_u(kz)
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aB
	}
	b1 = b0
aC:
	b2 = P + b1
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b2))) = q
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[88]))
	aM = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = gc + aM
	gd = *(*int32)(unsafe.Add(a, _consts[85]))
	b3 = Fn1211(m, O, aM, base.B2i32(gd&144 == gb))
	a = m.M
	if aM < b3 {
		goto m
	}
	kA = *(*float64)(unsafe.Add(a, _consts[89]))
	b4 = P + base.I32_trunc_sat_f64_u(kA) + O<<3
	ge = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ge != q {
		goto m
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if gf == q {
		goto aD
	}
m:
	gg = 0
	b5 = Fn1051(m, 2, gg)
	a = m.M
	kB = *(*float64)(unsafe.Add(a, _consts[91]))
	b6 = P + b5*24 + base.I32_trunc_sat_f64_u(kB)
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = O
	b9 = b5
	goto aA
aB:
	b1 = bZ
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[88])) = O
	b7 = P
	goto az
an:
	g8 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	x = Y + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = x
	switch c + -99 {
	case 0:
		goto aE
	default:
	case 3:
		goto aF
	case 11:
		goto aG
	case 15:
		goto aH
	case 17:
		goto aI
	case 18:
		goto aJ
	case 19:
		goto aK
	case 21:
		goto aL
	}
	if n|h == 0 {
		u = Y
		goto aM
	}
	if h != 0 {
		goto aN
	}
	fy = base.F64_convert_i32_u(h)
aO:
	eN = b + 352
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(eN))) = base.F64_convert_i32_u((base.B2i32(uint32(c+-123) < 3) | (base.B2i32(c == 93) | (base.B2i32(c == 91) | (base.B2i32(c&-2 == 40) | (base.B2i32(c == 63) | (base.B2i32(c == 43) | (base.B2i32(c&-5 == 42) | (base.B2i32(c == 36) | base.B2i32(c&-3 == 92))))))))) & 1)
	if c == 47 {
		goto n
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+352))
	if base.F64_ne(lH, float64(0)) != 0 {
		goto n
	}
	if base.F64_eq(fy, float64(0)) != 0 {
		goto ag
	}
n:
	js = *(*int32)(unsafe.Add(a, _consts[81]))
	u = js + -1
aM:
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = u
	eO = *(*int32)(unsafe.Add(a, _consts[82]))
	if eO <= u {
		l = -1
		goto o
	}
	lI = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(lI, float64(0)) != 0 {
		goto aP
	}
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	lJ = *(*float64)(unsafe.Add(a, _consts[84]))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+base.I32_trunc_sat_f64_u(lJ)+u<<1)+4)))
	l = jw
o:
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	if l&-1024 != 55296 {
		i = l
		goto d
	}
	jA = 0
	jB = *(*int32)(unsafe.Add(a, _consts[85]))
	if jB&144 == jA {
		i = l
		goto d
	}
	bo = u + 1
	if eO <= bo {
		i = l
		goto d
	}
	lL = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(lL, float64(0)) != 0 {
		goto aQ
	}
	jC = 0
	jD = *(*int32)(unsafe.Add(a, _consts[0]))
	lM = *(*float64)(unsafe.Add(a, _consts[84]))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD+base.I32_trunc_sat_f64_u(lM)+bo<<1)+4)))
	bp = jE
aR:
	if bp&64512 != 56320 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 2
	i = l<<10 + bp + -56613888
d:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, _consts[92]))
	jK = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = jJ + jK
	jL = m.G0
	bq = jL - 16
	m.G0 = bq
	jM = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if jM&2 != 0 {
		goto aS
	}
	jN = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = jN
aT:
	jW = 0
	eY = Fn1051(m, 1, jW)
	a = m.M
	lR = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(eX+eY*24+base.I32_trunc_sat_f64_u(lR))+4)) = i
	eZ = eY
aU:
	m.G0 = bq + 16
	d = eZ
	goto a
am:
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = gR + 1
	kO = *(*float64)(unsafe.Add(a, _consts[93]))
	if base.F64_ne(kO, float64(0)) != 0 {
		goto p
	}
	if n != 0 {
		goto p
	}
	if h == 0 {
		goto aV
	}
p:
	Fn1233(m, b+320)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto b
	}
	aW = 1
	aX = Fn1051(m, 5, aW)
	a = m.M
	gT = 0
	kP = *(*float64)(unsafe.Add(a, _consts[91]))
	cz = j + aX*24 + base.I32_trunc_sat_f64_u(kP)
	kQ = *(*float64)(unsafe.Add(a, _consts[94]))
	aY = base.I32_trunc_sat_f64_u(kQ)
	gU = *(*int32)(unsafe.Add(a, uint32(j+aY)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gU
	gV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = int32(uint32(gV)>>(uint(aW)%32)) & aW
	km = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kn
	cA = b + 352
	Fn2621(m, cA, aY, b+160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_s(aX)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fk
	ko = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ko
	Fn2621(m, cA, aY, b+144)
	a = m.M
	d = aX
	goto a
f:
	v = 0
	gE = m.G0
	aU = gE - 16
	m.G0 = aU
	gF = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if gF&2 != 0 {
		goto aW
	}
	gG = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = gG
aX:
	gP = 0
	cx = Fn1051(m, 1, gP)
	a = m.M
	kN = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(cw+cx*24+base.I32_trunc_sat_f64_u(kN))+4)) = v
	cy = cx
aY:
	m.G0 = aU + 16
	d = cy
	goto a
ao:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(cb+r)+4)))
	aO = gl
	goto ap
aq:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(Q+r)+4)))
	aP = gp
	goto ar
as:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(Q+R<<1)+4)))
	aR = gr
	goto at
au:
	gv = 0
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, aS, 1)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	gw = *(*int32)(unsafe.Add(a, _consts[88]))
	kG = *(*float64)(unsafe.Add(a, _consts[89]))
	cd = gw<<3 + base.I32_trunc_sat_f64_u(kG)
	ce = 2147483647
	if uint32(cd) < uint32(ce) {
		goto aZ
	}
	cf = ce
a0:
	cg = T + cf
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(cg))) = k
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[88]))
	aT = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = gy + aT
	gz = *(*int32)(unsafe.Add(a, _consts[85]))
	ch = Fn1211(m, S, aT, base.B2i32(gz&144 == gx))
	a = m.M
	if aT < ch {
		goto q
	}
	kH = *(*float64)(unsafe.Add(a, _consts[89]))
	ci = T + base.I32_trunc_sat_f64_u(kH) + S<<3
	gA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if gA != k {
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gB == k {
		goto a1
	}
q:
	gC = 0
	cj = Fn1051(m, 2, gC)
	a = m.M
	kI = *(*float64)(unsafe.Add(a, _consts[91]))
	ck = T + cj*24 + base.I32_trunc_sat_f64_u(kI)
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = S
	cn = cj
	goto aw
aZ:
	cf = cd
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[88])) = S
	cl = T
	goto av
aW:
	gH = 0
	U = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, aU, 1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	gI = *(*int32)(unsafe.Add(a, _consts[88]))
	kK = *(*float64)(unsafe.Add(a, _consts[89]))
	co = gI<<3 + base.I32_trunc_sat_f64_u(kK)
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto a2
	}
	cq = cp
a3:
	cr = V + cq
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(cr))) = v
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[88]))
	aV = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = gK + aV
	gL = *(*int32)(unsafe.Add(a, _consts[85]))
	cs = Fn1211(m, U, aV, base.B2i32(gL&144 == gJ))
	a = m.M
	if aV < cs {
		goto r
	}
	kL = *(*float64)(unsafe.Add(a, _consts[89]))
	ct = V + base.I32_trunc_sat_f64_u(kL) + U<<3
	gM = *(*int32)(unsafe.Add(a, uint32(ct)))
	if gM != v {
		goto r
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if gN == v {
		goto a4
	}
r:
	gO = 0
	cu = Fn1051(m, 2, gO)
	a = m.M
	kM = *(*float64)(unsafe.Add(a, _consts[91]))
	cv = V + cu*24 + base.I32_trunc_sat_f64_u(kM)
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = U
	cy = cu
	goto aY
a2:
	cq = co
	goto a3
a4:
	*(*int32)(unsafe.Add(a, _consts[88])) = U
	cw = V
	goto aX
aV:
	w = 107
	gW = m.G0
	aZ = gW - 16
	m.G0 = aZ
	gX = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if gX&2 != 0 {
		goto a5
	}
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = gY
a6:
	g7 = 0
	cK = Fn1051(m, 1, g7)
	a = m.M
	kU = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(cJ+cK*24+base.I32_trunc_sat_f64_u(kU))+4)) = w
	cL = cK
a7:
	m.G0 = aZ + 16
	d = cL
	goto a
a5:
	gZ = 0
	W = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, aZ, 1)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	g0 = *(*int32)(unsafe.Add(a, _consts[88]))
	kR = *(*float64)(unsafe.Add(a, _consts[89]))
	cB = g0<<3 + base.I32_trunc_sat_f64_u(kR)
	cC = 2147483647
	if uint32(cB) < uint32(cC) {
		goto a8
	}
	cD = cC
a9:
	cE = X + cD
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(cE))) = w
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[88]))
	a0 = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = g2 + a0
	g3 = *(*int32)(unsafe.Add(a, _consts[85]))
	cF = Fn1211(m, W, a0, base.B2i32(g3&144 == g1))
	a = m.M
	if a0 < cF {
		goto s
	}
	kS = *(*float64)(unsafe.Add(a, _consts[89]))
	cG = X + base.I32_trunc_sat_f64_u(kS) + W<<3
	g4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if g4 != w {
		goto s
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if g5 == w {
		goto ba
	}
s:
	g6 = 0
	cH = Fn1051(m, 2, g6)
	a = m.M
	kT = *(*float64)(unsafe.Add(a, _consts[91]))
	cI = X + cH*24 + base.I32_trunc_sat_f64_u(kT)
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = W
	cL = cH
	goto a7
a8:
	cD = cB
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[88])) = W
	cJ = X
	goto a6
aE:
	iU = *(*int32)(unsafe.Add(a, _consts[82]))
	if iU <= x {
		goto t
	}
	iV = *(*int32)(unsafe.Add(a, _consts[82]))
	if iV <= x {
		en = -1
		goto u
	}
	lv = *(*float64)(unsafe.Add(a, _consts[83]))
	if base.F64_eq(lv, float64(0)) != 0 {
		goto bb
	}
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[0]))
	lw = *(*float64)(unsafe.Add(a, _consts[84]))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(iX+base.I32_trunc_sat_f64_u(lw)+x<<1)+4)))
	bj = iY
bc:
	if uint32(bj&-33+-91) < 4294967270 {
		goto t
	}
	i2 = 0
	eo = 2
	*(*int32)(unsafe.Add(a, _consts[81])) = Y + eo
	F = bj & 31
	i3 = m.G0
	bk = i3 - 16
	m.G0 = bk
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if i4&eo != 0 {
		goto bd
	}
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ex = i5
be:
	je = 0
	ey = Fn1051(m, 1, je)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(ex+ey*24+base.I32_trunc_sat_f64_u(lB))+4)) = F
	ez = ey
bf:
	m.G0 = bk + 16
	d = ez
	goto a
aJ:
	t = Fn1630(m, 117)
	a = m.M
	if t < 0 {
		goto bg
	}
	iw = m.G0
	bf = iw - 16
	m.G0 = bf
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ix&2 != 0 {
		goto bh
	}
	iy = *(*int32)(unsafe.Add(a, _consts[0]))
	d9 = iy
bi:
	iH = 0
	ea = Fn1051(m, 1, iH)
	a = m.M
	lq = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(d9+ea*24+base.I32_trunc_sat_f64_u(lq))+4)) = t
	eb = ea
bj:
	m.G0 = bf + 16
	d = eb
	goto a
aL:
	s = Fn1630(m, 120)
	a = m.M
	if s < 0 {
		goto bk
	}
	h7 = m.G0
	bb = h7 - 16
	m.G0 = bb
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if h8&2 != 0 {
		goto bl
	}
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = h9
bm:
	ij = 0
	dO = Fn1051(m, 1, ij)
	a = m.M
	li = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(dN+dO*24+base.I32_trunc_sat_f64_u(li))+4)) = s
	dP = dO
bn:
	m.G0 = bb + 16
	d = dP
	goto a
aF:
	C = 12
	hV = m.G0
	a9 = hV - 16
	m.G0 = a9
	hW = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if hW&2 != 0 {
		goto bo
	}
	hX = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = hX
bp:
	h6 = 0
	dD = Fn1051(m, 1, h6)
	a = m.M
	le = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(dC+dD*24+base.I32_trunc_sat_f64_u(le))+4)) = C
	dE = dD
bq:
	m.G0 = a9 + 16
	d = dE
	goto a
aK:
	B = 11
	hJ = m.G0
	a7 = hJ - 16
	m.G0 = a7
	hK = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if hK&2 != 0 {
		goto br
	}
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	dr = hL
bs:
	hU = 0
	ds = Fn1051(m, 1, hU)
	a = m.M
	la = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(dr+ds*24+base.I32_trunc_sat_f64_u(la))+4)) = B
	dt = ds
bt:
	m.G0 = a7 + 16
	d = dt
	goto a
aI:
	A = 9
	hx = m.G0
	a5 = hx - 16
	m.G0 = a5
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if hy&2 != 0 {
		goto bu
	}
	hz = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = hz
bv:
	hI = 0
	dh = Fn1051(m, 1, hI)
	a = m.M
	k6 = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(dg+dh*24+base.I32_trunc_sat_f64_u(k6))+4)) = A
	di = dh
bw:
	m.G0 = a5 + 16
	d = di
	goto a
aH:
	z = 13
	hl = m.G0
	a3 = hl - 16
	m.G0 = a3
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if hm&2 != 0 {
		goto bx
	}
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = hn
by:
	hw = 0
	c6 = Fn1051(m, 1, hw)
	a = m.M
	k2 = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(c5+c6*24+base.I32_trunc_sat_f64_u(k2))+4)) = z
	c7 = c6
bz:
	m.G0 = a3 + 16
	d = c7
	goto a
aG:
	y = 10
	g9 = m.G0
	a1 = g9 - 16
	m.G0 = a1
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if ha&2 != 0 {
		goto bA
	}
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = hb
bB:
	hk = 0
	cV = Fn1051(m, 1, hk)
	a = m.M
	kY = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(cU+cV*24+base.I32_trunc_sat_f64_u(kY))+4)) = y
	cW = cV
bC:
	m.G0 = a1 + 16
	d = cW
	goto a
bA:
	hc = 0
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, a1, 1)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	hd = *(*int32)(unsafe.Add(a, _consts[88]))
	kV = *(*float64)(unsafe.Add(a, _consts[89]))
	cM = hd<<3 + base.I32_trunc_sat_f64_u(kV)
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bD
	}
	cO = cN
bE:
	cP = aa + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(cP))) = y
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[88]))
	a2 = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = hf + a2
	hg = *(*int32)(unsafe.Add(a, _consts[85]))
	cQ = Fn1211(m, Z, a2, base.B2i32(hg&144 == he))
	a = m.M
	if a2 < cQ {
		goto v
	}
	kW = *(*float64)(unsafe.Add(a, _consts[89]))
	cR = aa + base.I32_trunc_sat_f64_u(kW) + Z<<3
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if hh != y {
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if hi == y {
		goto bF
	}
v:
	hj = 0
	cS = Fn1051(m, 2, hj)
	a = m.M
	kX = *(*float64)(unsafe.Add(a, _consts[91]))
	cT = aa + cS*24 + base.I32_trunc_sat_f64_u(kX)
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = Z
	cW = cS
	goto bC
bD:
	cO = cM
	goto bE
bF:
	*(*int32)(unsafe.Add(a, _consts[88])) = Z
	cU = aa
	goto bB
bx:
	ho = 0
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, a3, 1)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	hp = *(*int32)(unsafe.Add(a, _consts[88]))
	kZ = *(*float64)(unsafe.Add(a, _consts[89]))
	cX = hp<<3 + base.I32_trunc_sat_f64_u(kZ)
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto bG
	}
	cZ = cY
bH:
	c0 = ac + cZ
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c0))) = z
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[88]))
	a4 = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = hr + a4
	hs = *(*int32)(unsafe.Add(a, _consts[85]))
	c1 = Fn1211(m, ab, a4, base.B2i32(hs&144 == hq))
	a = m.M
	if a4 < c1 {
		goto w
	}
	k0 = *(*float64)(unsafe.Add(a, _consts[89]))
	c2 = ac + base.I32_trunc_sat_f64_u(k0) + ab<<3
	ht = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ht != z {
		goto w
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if hu == z {
		goto bI
	}
w:
	hv = 0
	c3 = Fn1051(m, 2, hv)
	a = m.M
	k1 = *(*float64)(unsafe.Add(a, _consts[91]))
	c4 = ac + c3*24 + base.I32_trunc_sat_f64_u(k1)
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ab
	c7 = c3
	goto bz
bG:
	cZ = cX
	goto bH
bI:
	*(*int32)(unsafe.Add(a, _consts[88])) = ab
	c5 = ac
	goto by
bu:
	hA = 0
	ad = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, a5, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	hB = *(*int32)(unsafe.Add(a, _consts[88]))
	k3 = *(*float64)(unsafe.Add(a, _consts[89]))
	c8 = hB<<3 + base.I32_trunc_sat_f64_u(k3)
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto bJ
	}
	da = c9
bK:
	db = ae + da
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(db))) = A
	hC = 0
	hD = *(*int32)(unsafe.Add(a, _consts[88]))
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = hD + a6
	hE = *(*int32)(unsafe.Add(a, _consts[85]))
	dc = Fn1211(m, ad, a6, base.B2i32(hE&144 == hC))
	a = m.M
	if a6 < dc {
		goto x
	}
	k4 = *(*float64)(unsafe.Add(a, _consts[89]))
	dd = ae + base.I32_trunc_sat_f64_u(k4) + ad<<3
	hF = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hF != A {
		goto x
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if hG == A {
		goto bL
	}
x:
	hH = 0
	de = Fn1051(m, 2, hH)
	a = m.M
	k5 = *(*float64)(unsafe.Add(a, _consts[91]))
	df = ae + de*24 + base.I32_trunc_sat_f64_u(k5)
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = ad
	di = de
	goto bw
bJ:
	da = c8
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[88])) = ad
	dg = ae
	goto bv
br:
	hM = 0
	af = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, a7, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	hN = *(*int32)(unsafe.Add(a, _consts[88]))
	k7 = *(*float64)(unsafe.Add(a, _consts[89]))
	dj = hN<<3 + base.I32_trunc_sat_f64_u(k7)
	dk = 2147483647
	if uint32(dj) < uint32(dk) {
		goto bM
	}
	dl = dk
bN:
	dm = ag + dl
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(dm))) = B
	hO = 0
	hP = *(*int32)(unsafe.Add(a, _consts[88]))
	a8 = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = hP + a8
	hQ = *(*int32)(unsafe.Add(a, _consts[85]))
	dn = Fn1211(m, af, a8, base.B2i32(hQ&144 == hO))
	a = m.M
	if a8 < dn {
		goto y
	}
	k8 = *(*float64)(unsafe.Add(a, _consts[89]))
	do = ag + base.I32_trunc_sat_f64_u(k8) + af<<3
	hR = *(*int32)(unsafe.Add(a, uint32(do)))
	if hR != B {
		goto y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if hS == B {
		goto bO
	}
y:
	hT = 0
	dp = Fn1051(m, 2, hT)
	a = m.M
	k9 = *(*float64)(unsafe.Add(a, _consts[91]))
	dq = ag + dp*24 + base.I32_trunc_sat_f64_u(k9)
	*(*int32)(unsafe.Add(a, uint32(dq)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = af
	dt = dp
	goto bt
bM:
	dl = dj
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[88])) = af
	dr = ag
	goto bs
bo:
	hY = 0
	ah = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, a9, 1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	hZ = *(*int32)(unsafe.Add(a, _consts[88]))
	lb = *(*float64)(unsafe.Add(a, _consts[89]))
	du = hZ<<3 + base.I32_trunc_sat_f64_u(lb)
	dv = 2147483647
	if uint32(du) < uint32(dv) {
		goto bP
	}
	dw = dv
bQ:
	dx = ai + dw
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(dx))) = C
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[88]))
	ba = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = h1 + ba
	h2 = *(*int32)(unsafe.Add(a, _consts[85]))
	dy = Fn1211(m, ah, ba, base.B2i32(h2&144 == h0))
	a = m.M
	if ba < dy {
		goto z
	}
	lc = *(*float64)(unsafe.Add(a, _consts[89]))
	dz = ai + base.I32_trunc_sat_f64_u(lc) + ah<<3
	h3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if h3 != C {
		goto z
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if h4 == C {
		goto bR
	}
z:
	h5 = 0
	dA = Fn1051(m, 2, h5)
	a = m.M
	ld = *(*float64)(unsafe.Add(a, _consts[91]))
	dB = ai + dA*24 + base.I32_trunc_sat_f64_u(ld)
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = ah
	dE = dA
	goto bq
bP:
	dw = du
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[88])) = ah
	dC = ai
	goto bp
bk:
	if n|h != 0 {
		goto aj
	}
	D = 120
	ik = m.G0
	bd = ik - 16
	m.G0 = bd
	il = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if il&2 != 0 {
		goto bS
	}
	im = *(*int32)(unsafe.Add(a, _consts[0]))
	dY = im
bT:
	iv = 0
	dZ = Fn1051(m, 1, iv)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(dY+dZ*24+base.I32_trunc_sat_f64_u(lm))+4)) = D
	d0 = dZ
bU:
	m.G0 = bd + 16
	d = d0
	goto a
bl:
	ia = 0
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bb, 1)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	ib = *(*int32)(unsafe.Add(a, _consts[88]))
	lf = *(*float64)(unsafe.Add(a, _consts[89]))
	dF = ib<<3 + base.I32_trunc_sat_f64_u(lf)
	dG = 2147483647
	if uint32(dF) < uint32(dG) {
		goto bV
	}
	dH = dG
bW:
	dI = ak + dH
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(dI))) = s
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[88]))
	bc = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = id + bc
	ie = *(*int32)(unsafe.Add(a, _consts[85]))
	dJ = Fn1211(m, aj, bc, base.B2i32(ie&144 == ic))
	a = m.M
	if bc < dJ {
		goto A
	}
	lg = *(*float64)(unsafe.Add(a, _consts[89]))
	dK = ak + base.I32_trunc_sat_f64_u(lg) + aj<<3
	ig = *(*int32)(unsafe.Add(a, uint32(dK)))
	if ig != s {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if ih == s {
		goto bX
	}
A:
	ii = 0
	dL = Fn1051(m, 2, ii)
	a = m.M
	lh = *(*float64)(unsafe.Add(a, _consts[91]))
	dM = ak + dL*24 + base.I32_trunc_sat_f64_u(lh)
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = aj
	dP = dL
	goto bn
bV:
	dH = dF
	goto bW
bX:
	*(*int32)(unsafe.Add(a, _consts[88])) = aj
	dN = ak
	goto bm
bS:
	in = 0
	al = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bd, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	io = *(*int32)(unsafe.Add(a, _consts[88]))
	lj = *(*float64)(unsafe.Add(a, _consts[89]))
	dQ = io<<3 + base.I32_trunc_sat_f64_u(lj)
	dR = 2147483647
	if uint32(dQ) < uint32(dR) {
		goto bY
	}
	dS = dR
bZ:
	dT = am + dS
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	ip = 0
	iq = *(*int32)(unsafe.Add(a, _consts[88]))
	be = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = iq + be
	ir = *(*int32)(unsafe.Add(a, _consts[85]))
	dU = Fn1211(m, al, be, base.B2i32(ir&144 == ip))
	a = m.M
	if be < dU {
		goto B
	}
	lk = *(*float64)(unsafe.Add(a, _consts[89]))
	dV = am + base.I32_trunc_sat_f64_u(lk) + al<<3
	is = *(*int32)(unsafe.Add(a, uint32(dV)))
	if is != D {
		goto B
	}
	it = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if it == D {
		goto b0
	}
B:
	iu = 0
	dW = Fn1051(m, 2, iu)
	a = m.M
	ll = *(*float64)(unsafe.Add(a, _consts[91]))
	dX = am + dW*24 + base.I32_trunc_sat_f64_u(ll)
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = al
	d0 = dW
	goto bU
bY:
	dS = dQ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, _consts[88])) = al
	dY = am
	goto bT
bg:
	if n|h != 0 {
		goto ai
	}
	E = 117
	iI = m.G0
	bh = iI - 16
	m.G0 = bh
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if iJ&2 != 0 {
		goto b1
	}
	iK = *(*int32)(unsafe.Add(a, _consts[0]))
	ek = iK
b2:
	iT = 0
	el = Fn1051(m, 1, iT)
	a = m.M
	lu = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(ek+el*24+base.I32_trunc_sat_f64_u(lu))+4)) = E
	em = el
b3:
	m.G0 = bh + 16
	d = em
	goto a
bh:
	iz = 0
	an = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bf, 1)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	iA = *(*int32)(unsafe.Add(a, _consts[88]))
	ln = *(*float64)(unsafe.Add(a, _consts[89]))
	d1 = iA<<3 + base.I32_trunc_sat_f64_u(ln)
	d2 = 2147483647
	if uint32(d1) < uint32(d2) {
		goto b4
	}
	d3 = d2
b5:
	d4 = ao + d3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d4))) = t
	iB = 0
	iC = *(*int32)(unsafe.Add(a, _consts[88]))
	bg = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = iC + bg
	iD = *(*int32)(unsafe.Add(a, _consts[85]))
	d5 = Fn1211(m, an, bg, base.B2i32(iD&144 == iB))
	a = m.M
	if bg < d5 {
		goto C
	}
	lo = *(*float64)(unsafe.Add(a, _consts[89]))
	d6 = ao + base.I32_trunc_sat_f64_u(lo) + an<<3
	iE = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iE != t {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if iF == t {
		goto b6
	}
C:
	iG = 0
	d7 = Fn1051(m, 2, iG)
	a = m.M
	lp = *(*float64)(unsafe.Add(a, _consts[91]))
	d8 = ao + d7*24 + base.I32_trunc_sat_f64_u(lp)
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = an
	eb = d7
	goto bj
b4:
	d3 = d1
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[88])) = an
	d9 = ao
	goto bi
b1:
	iL = 0
	ap = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bh, 1)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	iM = *(*int32)(unsafe.Add(a, _consts[88]))
	lr = *(*float64)(unsafe.Add(a, _consts[89]))
	ec = iM<<3 + base.I32_trunc_sat_f64_u(lr)
	ed = 2147483647
	if uint32(ec) < uint32(ed) {
		goto b7
	}
	ee = ed
b8:
	ef = aq + ee
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ef))) = E
	iN = 0
	iO = *(*int32)(unsafe.Add(a, _consts[88]))
	bi = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = iO + bi
	iP = *(*int32)(unsafe.Add(a, _consts[85]))
	eg = Fn1211(m, ap, bi, base.B2i32(iP&144 == iN))
	a = m.M
	if bi < eg {
		goto D
	}
	ls = *(*float64)(unsafe.Add(a, _consts[89]))
	eh = aq + base.I32_trunc_sat_f64_u(ls) + ap<<3
	iQ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if iQ != E {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if iR == E {
		goto b9
	}
D:
	iS = 0
	ei = Fn1051(m, 2, iS)
	a = m.M
	lt = *(*float64)(unsafe.Add(a, _consts[91]))
	ej = aq + ei*24 + base.I32_trunc_sat_f64_u(lt)
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ap
	em = ei
	goto b3
b7:
	ee = ec
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[88])) = ap
	ek = aq
	goto b2
t:
	if n|h != 0 {
		goto ah
	}
	jf = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = Y
	G = 92
	jg = m.G0
	bm = jg - 16
	m.G0 = bm
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if jh&2 != 0 {
		goto ca
	}
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = ji
cb:
	jr = 0
	eJ = Fn1051(m, 1, jr)
	a = m.M
	lF = *(*float64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(eI+eJ*24+base.I32_trunc_sat_f64_u(lF))+4)) = G
	eK = eJ
cc:
	m.G0 = bm + 16
	d = eK
	goto a
u:
	bj = en
	goto bc
bb:
	iZ = 0
	i0 = *(*int32)(unsafe.Add(a, _consts[0]))
	lx = *(*float64)(unsafe.Add(a, _consts[84]))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0+base.I32_trunc_sat_f64_u(lx)+x)+4)))
	en = i1
	goto u
bd:
	i6 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bk, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	i7 = *(*int32)(unsafe.Add(a, _consts[88]))
	ly = *(*float64)(unsafe.Add(a, _consts[89]))
	ep = i7<<3 + base.I32_trunc_sat_f64_u(ly)
	eq = 2147483647
	if uint32(ep) < uint32(eq) {
		goto cd
	}
	er = eq
ce:
	es = as + er
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(es))) = F
	i8 = 0
	i9 = *(*int32)(unsafe.Add(a, _consts[88]))
	bl = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = i9 + bl
	ja = *(*int32)(unsafe.Add(a, _consts[85]))
	et = Fn1211(m, ar, bl, base.B2i32(ja&144 == i8))
	a = m.M
	if bl < et {
		goto E
	}
	lz = *(*float64)(unsafe.Add(a, _consts[89]))
	eu = as + base.I32_trunc_sat_f64_u(lz) + ar<<3
	jb = *(*int32)(unsafe.Add(a, uint32(eu)))
	if jb != F {
		goto E
	}
	jc = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if jc == F {
		goto cf
	}
E:
	jd = 0
	ev = Fn1051(m, 2, jd)
	a = m.M
	lA = *(*float64)(unsafe.Add(a, _consts[91]))
	ew = as + ev*24 + base.I32_trunc_sat_f64_u(lA)
	*(*int32)(unsafe.Add(a, uint32(ew)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = ar
	ez = ev
	goto bf
cd:
	er = ep
	goto ce
cf:
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
	ex = as
	goto be
ca:
	jj = 0
	at = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bm, 1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	jk = *(*int32)(unsafe.Add(a, _consts[88]))
	lC = *(*float64)(unsafe.Add(a, _consts[89]))
	eA = jk<<3 + base.I32_trunc_sat_f64_u(lC)
	eB = 2147483647
	if uint32(eA) < uint32(eB) {
		goto cg
	}
	eC = eB
ch:
	eD = au + eC
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(eD))) = G
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[88]))
	bn = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = jm + bn
	jn = *(*int32)(unsafe.Add(a, _consts[85]))
	eE = Fn1211(m, at, bn, base.B2i32(jn&144 == jl))
	a = m.M
	if bn < eE {
		goto F
	}
	lD = *(*float64)(unsafe.Add(a, _consts[89]))
	eF = au + base.I32_trunc_sat_f64_u(lD) + at<<3
	jo = *(*int32)(unsafe.Add(a, uint32(eF)))
	if jo != G {
		goto F
	}
	jp = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if jp == G {
		goto ci
	}
F:
	jq = 0
	eG = Fn1051(m, 2, jq)
	a = m.M
	lE = *(*float64)(unsafe.Add(a, _consts[91]))
	eH = au + eG*24 + base.I32_trunc_sat_f64_u(lE)
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = eE
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = at
	eK = eG
	goto cc
cg:
	eC = eA
	goto ch
ci:
	*(*int32)(unsafe.Add(a, _consts[88])) = at
	eI = au
	goto cb
aN:
	eL = b + 352
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = 2
	eM = 3
	*(*float64)(unsafe.Add(a, uint32(eL))) = base.F64_convert_i32_u((base.B2i32(c == 126) | (base.B2i32(c == 96) | (base.B2i32(c == 94) | (base.B2i32(uint32(c+-58) < 7) | (base.B2i32(c == 46) | (base.B2i32(uint32(c+-36) < uint32(eM)) | base.B2i32(uint32(c+-42) < uint32(eM)) | base.B2i32(c&-3 == 33))))))) & 1)
	lG = *(*float64)(unsafe.Add(a, uint32(b)+352))
	fy = lG
	goto aO
aP:
	jx = 0
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	lK = *(*float64)(unsafe.Add(a, _consts[84]))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(jy+base.I32_trunc_sat_f64_u(lK)+u)+4)))
	l = jz
	goto o
aQ:
	jF = 0
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = *(*float64)(unsafe.Add(a, _consts[84]))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG+base.I32_trunc_sat_f64_u(lN)+bo)+4)))
	bp = jH
	goto aR
aS:
	jO = 0
	av = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bq, 1)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	jP = *(*int32)(unsafe.Add(a, _consts[88]))
	lO = *(*float64)(unsafe.Add(a, _consts[89]))
	eP = jP<<3 + base.I32_trunc_sat_f64_u(lO)
	eQ = 2147483647
	if uint32(eP) < uint32(eQ) {
		goto cj
	}
	eR = eQ
ck:
	eS = aw + eR
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(eS))) = i
	jQ = 0
	jR = *(*int32)(unsafe.Add(a, _consts[88]))
	br = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = jR + br
	jS = *(*int32)(unsafe.Add(a, _consts[85]))
	eT = Fn1211(m, av, br, base.B2i32(jS&144 == jQ))
	a = m.M
	if br < eT {
		goto G
	}
	lP = *(*float64)(unsafe.Add(a, _consts[89]))
	eU = aw + base.I32_trunc_sat_f64_u(lP) + av<<3
	jT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if jT != i {
		goto G
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if jU == i {
		goto cl
	}
G:
	jV = 0
	eV = Fn1051(m, 2, jV)
	a = m.M
	lQ = *(*float64)(unsafe.Add(a, _consts[91]))
	eW = aw + eV*24 + base.I32_trunc_sat_f64_u(lQ)
	*(*int32)(unsafe.Add(a, uint32(eW)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = av
	eZ = eV
	goto aU
cj:
	eR = eP
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[88])) = av
	eX = aw
	goto aT
ab:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ax<<1)+4)))
	bu = j5
	goto ac
ad:
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(o+ay<<1)+4)))
	bv = j7
	goto ae
Y:
	kb = 0
	aA = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn1053(m, bw, 1)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	kc = *(*int32)(unsafe.Add(a, _consts[88]))
	lS = *(*float64)(unsafe.Add(a, _consts[89]))
	e1 = kc<<3 + base.I32_trunc_sat_f64_u(lS)
	e2 = 2147483647
	if uint32(e1) < uint32(e2) {
		goto cm
	}
	e3 = e2
cn:
	e4 = aB + e3
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e4))) = f
	kd = 0
	ke = *(*int32)(unsafe.Add(a, _consts[88]))
	bx = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = ke + bx
	kf = *(*int32)(unsafe.Add(a, _consts[85]))
	e5 = Fn1211(m, aA, bx, base.B2i32(kf&144 == kd))
	a = m.M
	if bx < e5 {
		goto H
	}
	lT = *(*float64)(unsafe.Add(a, _consts[89]))
	e6 = aB + base.I32_trunc_sat_f64_u(lT) + aA<<3
	kg = *(*int32)(unsafe.Add(a, uint32(e6)))
	if kg != f {
		goto H
	}
	kh = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if kh == f {
		goto co
	}
H:
	ki = 0
	e7 = Fn1051(m, 2, ki)
	a = m.M
	lU = *(*float64)(unsafe.Add(a, _consts[91]))
	e8 = aB + e7*24 + base.I32_trunc_sat_f64_u(lU)
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e5
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = aA
	fb = e7
	goto aa
cm:
	e3 = e1
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[88])) = aA
	e9 = aB
	goto Z
}
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, J, j, a8, a9, ba, bb, ah, ai, bc, bd, be, bf, aj, bg, bh int64
	var bi, bj, bk, bl, bm, bn, ak, l, bo, bp, bq, br, al, bs, bt, bu int64
	var K, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, am, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, an, bU, bV, bW, L int64
	var bX, bY, bZ, ao, ap, b0, b1, b2, b3, aq, b4, b5, b6, b7, b8 int64
	var b9, b, N, ca, cb, cc, cd, ce, cf, cg, ch, ci, k, c, cj, x int32
	var ar, as, O, at, au, P, Q, ck, o, cl, cm, av, R, aw, cn, ax int32
	var ay, az, co, aA, aB, S, cp, aC, aD, cq, aE, aF, cr, cs, ct, aG int32
	var cu, cv, T, cw, cx, cy, U, cz, cA, aH, cB, cC, cD, aI, p, y int32
	var V, W, X, aJ, aK, cE, cF, Y, q, aL, aM, z, cG, cH, cI, aN int32
	var r, cJ, cK, cL, aO, cM, cN, cO, aP, A, cP, aQ, B, cQ, aR, s int32
	var C, Z, aa, ab, aS, aT, cR, cS, ac, cT, cU, cV, cW, cX int32
	var cY, n, cZ, c0, t, ad, aU, aV, D, E, aW, g, c1, c2, u, ae float64
	var aX, aY, F, G, aZ, e, af, a0, h, c3, c4, H, v, i, f, c5 float64
	var a1, a2, a3, w, ag, I, c6, a4, a5, a6, a7 float64
	d = 0
	b9 = m.G0
	b = b9 - 672
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == d {
		goto k
	}
	if J != 7 {
		goto F
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		goto k
	}
F:
	N = base.I32_wrap_i64(J)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto G
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	Fn1398(m, b+496, b+480, b+464, b+448)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
H:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	Fn1155(m, b+656, b+432)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+656))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc != 1 {
		goto I
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = cZ
J:
	ad = float64(0)
	if base.F64_gt(t, ad)|base.F64_lt(t, ad) != 1 {
		E = ad
		goto m
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		D = t
		goto K
	}
	aU = float64(0)
	aV = base.F64_trunc(t)
	if base.F64_eq(aV, aU) != 0 {
		E = aU
		goto m
	}
	D = aV
K:
	if base.F64_lt(D, float64(0)) != 0 {
		goto L
	}
	E = D
m:
	if base.F64_gt(E, n) == 0 {
		g = E
		goto e
	}
	g = n
e:
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = n
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cf != 1 {
		goto N
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = c1
O:
	ae = float64(0)
	if base.F64_gt(u, ae)|base.F64_lt(u, ae) != 1 {
		G = ae
		goto n
	}
	if base.F64_eq(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = u
		goto P
	}
	aX = float64(0)
	aY = base.F64_trunc(u)
	if base.F64_eq(aY, aX) != 0 {
		G = aX
		goto n
	}
	F = aY
P:
	if base.F64_lt(F, float64(0)) != 0 {
		goto Q
	}
	G = F
n:
	if base.F64_gt(G, n) == 0 {
		e = G
		goto f
	}
M:
	e = n
f:
	af = float64(0)
	a0 = base.F64_sub(e, g)
	if base.F64_lt(a0, af) != 0 {
		goto R
	}
	h = a0
S:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = h
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aj
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn1253(m, b+592, b+384, b+368)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if ci != 72 {
		goto g
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+600)))
	if bj != 72 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = base.I32_trunc_sat_f64_u(c3)
	cj = *(*int32)(unsafe.Add(a, uint32(k+c)+12))
	if cj != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	x = base.I32_trunc_sat_f64_u(c4)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(x)
	H = base.F64_convert_i32_u(c)
	if base.F64_le(e, float64(2.147483647e+09)) == 0 {
		goto c
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = e
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto o
	}
	O = base.I32_trunc_sat_f64_s(g)
T:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto p
	}
	P = base.I32_trunc_sat_f64_s(e)
U:
	if P <= O {
		goto V
	}
	Q = k + x
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = O
W:
	if uint32(ck) <= uint32(o) {
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cl) <= uint32(o) {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(k+cm+o<<3)))
	if bk == 0 {
		goto c
	}
	av = o + 1
	if av < o {
		goto X
	}
	R = av
Y:
	if R < P {
		o = R
		goto W
	}
V:
	aw = 0
	cn = Fn2612(m, x, aw)
	a = m.M
	if base.F64_gt(h, float64(-2.147483649e+09)) == aw {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	az = base.I32_trunc_sat_f64_s(h)
Z:
	co = Fn2612(m, c, az)
	a = m.M
	v = base.F64_mul(h, float64(8))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	S = base.I32_trunc_sat_f64_s(v)
aa:
	if S == 0 {
		goto ab
	}
	base.MemoryCopy(m, k+co, k+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_mul(g, float64(8)), base.F64_convert_i32_u(cn))), S)
ab:
	if c == 0 {
		goto b
	}
	cp = 0
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	if aC == cp {
		goto b
	}
	aD = int32(uint32(c) >> 4)
	if uint32(c) < uint32(aC) {
		goto ac
	}
	cq = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = int32(uint32(c) >> 5)
	aF = cq + aE&134217472 + aE&224
	bl = *(*int64)(unsafe.Add(a, uint32(aF)))
	bm = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	if bl&(int64(1)<<(uint(base.I64_extend_i32_u(aD))%64))&(bm^-1) == 0 {
		goto ad
	}
ac:
	cr = *(*int32)(unsafe.Add(a, _consts[16]))
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(c)>>9)))) = uint8(cs)
ad:
	ct = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ct+aD))))
	if aG == 72 {
		goto b
	}
	if aG == 246 {
		goto b
	}
	cu = 72
	cv = *(*int32)(unsafe.Add(a, _consts[95]))
	T = int32(uint32(c) >> 13)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+T))))
	switch cw + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
b:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto s
	}
	p = base.I32_trunc_sat_f64_u(h)
ag:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	V = y + c
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(p) {
		Y = y
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(p) {
		Y = y
		goto t
	}
	if uint32(W) < uint32(X) {
		goto ah
	}
	aJ = X
ai:
	aK = (aJ - p) << 3
	if aK == 0 {
		goto aj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, y+cE+p<<3, int32(0), aK)
aj:
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = cF
t:
	*(*int32)(unsafe.Add(a, uint32(Y+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
u:
	m.G0 = b + 672
	return
g:
	if base.F64_lt(g, e) == 0 {
		a7 = af
		goto ak
	}
	ag = float64(0)
	I = g
al:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = I
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bW = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	Fn1156(m, b+656, b+352, b+336)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c6, float64(0)) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	bX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	Fn1157(m, b+656, b+320, b+304)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ap
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn1158(m, b+656, b+288, b+272, b+256)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
am:
	a4 = float64(1)
	a5 = base.F64_add(ag, a4)
	a6 = base.F64_add(I, a4)
	if base.F64_lt(a6, e) != 0 {
		ag = a5
		I = a6
		goto al
	}
	a7 = a5
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = a7
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn1539(m, b+656, b+240, b+224)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto u
k:
	Fn2536(m, 42, 5200)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	goto H
a:
	return
I:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn1022(m, b+656, b+416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = c0
	goto J
L:
	aW = base.F64_add(n, D)
	if base.F64_lt(aW, float64(0)) == 0 {
		g = aW
		goto e
	}
	g = float64(0)
	goto e
Q:
	aZ = base.F64_add(n, F)
	if base.F64_lt(aZ, float64(0)) == 0 {
		e = aZ
		goto f
	}
	e = float64(0)
	goto f
N:
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn1022(m, b+656, b+400)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = c2
	goto O
R:
	h = af
	goto S
c:
	if base.F64_lt(g, e) == 0 {
		w = float64(0)
		goto an
	}
	q = k + x
	i = float64(0)
	f = g
ao:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto v
	}
	z = base.I32_trunc_sat_f64_s(f)
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cG) <= uint32(z) {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cH) <= uint32(z) {
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(k+cI+z<<3)))
	if bn == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = H
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto w
	}
	r = base.I32_trunc_sat_f64_u(f)
aq:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(f, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(cJ) <= uint32(r) {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cK) <= uint32(r) {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+cL+r<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = l
j:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
as:
	if base.F64_gt(i, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto y
	}
	B = base.I32_trunc_sat_f64_u(i)
at:
	if 2147483646 < uint32(B) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(B)) != 0 {
		goto z
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	Fn2613(m, c, B, b+128)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
d:
	a1 = float64(1)
	a2 = base.F64_add(i, a1)
	a3 = base.F64_add(f, a1)
	if base.F64_lt(a3, e) != 0 {
		i = a2
		f = a3
		goto ao
	}
	w = a2
an:
	if base.F64_gt(w, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto A
	}
	s = base.I32_trunc_sat_f64_u(w)
au:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = C + c
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aa) <= uint32(s) {
		ac = C
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(ab) <= uint32(s) {
		ac = C
		goto B
	}
	if uint32(aa) < uint32(ab) {
		goto av
	}
	aS = ab
aw:
	aT = (aS - s) << 3
	if aT == 0 {
		goto ax
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryFill(m, C+cR+s<<3, int32(0), aT)
ax:
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = cS
B:
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto u
o:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ay
	}
	ar = 2147483647
az:
	if base.F64_ne(g, g) != 0 {
		goto aA
	}
	as = ar
aB:
	O = as
	goto T
ay:
	ar = -2147483648
	goto az
aA:
	as = 0
	goto aB
p:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aC
	}
	at = 2147483647
aD:
	if base.F64_ne(e, e) != 0 {
		goto aE
	}
	au = at
aF:
	P = au
	goto U
aC:
	at = -2147483648
	goto aD
aE:
	au = 0
	goto aF
X:
	R = 2147483647
	goto Y
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aG
	}
	ax = 2147483647
aH:
	if base.F64_ne(h, h) != 0 {
		goto aI
	}
	ay = ax
aJ:
	az = ay
	goto Z
aG:
	ax = -2147483648
	goto aH
aI:
	ay = 0
	goto aJ
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aK
	}
	aA = 2147483647
aL:
	if base.F64_ne(v, v) != 0 {
		goto aM
	}
	aB = aA
aN:
	S = aB
	goto aa
aK:
	aA = -2147483648
	goto aL
aM:
	aB = 0
	goto aN
C:
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(c)>>4)))) = uint8(cu)
	goto b
af:
	if c&8191 != 0 {
		goto b
	}
	goto C
ae:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[96]))
	U = cy + T*12
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if cz&8 == cx {
		aH = T
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aH = cA
aO:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	cC = base.I32_rem_u_s(c-aH<<13, cB)
	if cC == 0 {
		goto C
	}
	goto b
s:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aP
	}
	aI = 0
aQ:
	p = aI
	goto ag
aP:
	aI = -1
	goto aQ
ah:
	aJ = W
	goto ai
v:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aR
	}
	aL = 2147483647
aS:
	if base.F64_ne(f, f) != 0 {
		goto aT
	}
	aM = aL
aU:
	z = aM
	goto ap
aR:
	aL = -2147483648
	goto aS
aT:
	aM = 0
	goto aU
i:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = am
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = f
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = al
	bs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	Fn1156(m, b+656, b+112, b+96)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	if base.F64_eq(c5, float64(0)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = H
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = K
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = i
	Fn1154(m, b+656, b+80, b+64)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bz
	if base.F64_gt(i, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto D
	}
	A = base.I32_trunc_sat_f64_u(i)
aV:
	if 2147483646 < uint32(A) {
		goto E
	}
	if base.F64_ne(i, base.F64_convert_i32_u(A)) != 0 {
		goto E
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	Fn2613(m, c, A, b)
	a = m.M
	goto d
w:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aW
	}
	aN = 0
aX:
	r = aN
	goto aq
aW:
	aN = -1
	goto aX
x:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	Fn1154(m, b+528, b+208, b+192)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto as
ar:
	if l&4398046511104 != 0 {
		aO = b + 656
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
D:
	if base.F64_gt(i, float64(0)) != 0 {
		goto aY
	}
	aP = 0
aZ:
	A = aP
	goto aV
aY:
	aP = -1
	goto aZ
E:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	Fn1159(m, b+656, b+48, b+32, b+16)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto d
y:
	if base.F64_gt(i, float64(0)) != 0 {
		goto a0
	}
	aQ = 0
a1:
	B = aQ
	goto at
a0:
	aQ = -1
	goto a1
z:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn1159(m, b+512, b+176, b+160, b+144)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto d
A:
	if base.F64_gt(w, float64(0)) != 0 {
		goto a2
	}
	aR = 0
a3:
	s = aR
	goto au
a2:
	aR = -1
	goto a3
av:
	aS = aa
	goto aw
}
func Fn1300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aB, T, aC, aD, bX, bY, bZ, t, b0, b1, b2, b3, f, b4, U, b5 int64
	var u, b6, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf, aF, cg, ch, aG int64
	var ci, cj, aH, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, V, cv int64
	var E, W, g, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, j int64
	var cN, b, cO, aI, cP, k, X, aJ, l, F, Y, aK, aL, aM, aN, Z int32
	var aO, aa, v, aP, aQ, aR, aS, G, ab, w, aT, aU, aV, ac, ad, aW int32
	var aX, aY, aZ, a0, ae, H, a1, a2, cQ, a3, I, af, cR, a4, ag, a5 int32
	var a6, x, a7, a8, h, n, a9, ba, c, cS, bb, y, cT, cU, cV, bc int32
	var d, z, ah, ai, o, bd, J, be, cW, cX, bf, bg, A, aj, cY, bh int32
	var cZ, bi, ak, al, K, bj, bk, bl, L, am, N, c0, bm, B, bn, bo int32
	var c1, bp, bq, c2, br, an, c3, c4, bs, ao, bt, bu, C, bv, c5, c6 int32
	var ap, aq, ar, c7, bw, c8, p, c9, bx, da, db, dc, O, as, dd, de int32
	var by, bz, bA, bB, bC, P, df, at, au, dg, bD, bE, dh, Q, bF, di int32
	var bG, bH, dj, bI, bJ, av, aw, dk, D, bK, bL, bM, bN, dl, dm, dn int32
	var do, dp, dq, bO, bP, bQ, dr, ds, dt, du, bR, dv, dw, bS, bT, q int32
	var bU, ax, dx, dy, dz, bV, dA, dB, dC, dD int32
	var ay, dE, R, e, dF, az, dG, i, r, dH, dI, bW, dJ, S, aA, dK float64
	var dL, s float64
	_, _ = cS, cT
	aB = 0
	cN = m.G0
	b = cN - 480
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	ay = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(T) != 7 {
		R = ay
		t = T
		goto j
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		R = ay
		t = T
		goto j
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aC
	Fn1160(m, b+448, b+384, b+368)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	R = dE
	t = bZ
j:
	aI = base.I32_wrap_i64(t)
	if aI != 5 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = R
k:
	f = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b4
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_wrap_i64(f)
	if k == 5 {
		h = 0
		goto l
	}
	X = base.I32_trunc_sat_f64_u(e)
	aJ = 2147483647
	if uint32(X) < uint32(aJ) {
		goto y
	}
	l = aJ
z:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(F+X)))
	if k != 67 {
		goto A
	}
	aK = 1
	aL = Y << (uint(aK) % 32)
	if aK <= aL {
		goto B
	}
	x = 374761393
g:
	a7 = (int32(uint32(x)>>15) ^ x) * -2048144777
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477379
	h = int32(uint32(a8)>>16) ^ a8
l:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	if U == 0 {
		goto c
	}
	n = base.I32_trunc_sat_f64_u(e)
	a9 = 2147483647
	if uint32(n) < uint32(a9) {
		goto C
	}
	ba = a9
D:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+416))
	cS = base.B2i32(k != 5)
	az = dF
	u = U
E:
	bb = base.I32_trunc_sat_f64_u(az)
	if u != 7 {
		goto F
	}
	if bb == 0 {
		goto c
	}
F:
	y = base.I32_wrap_i64(u)
	cT = base.B2i32(y != 33)
	if y != 33 {
		goto G
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn1161(m, l0, b+160, b+144, b+128)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
h:
	m.G0 = b + 480
	return
b:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = R
	if aI&-129 == 67 {
		b0 = *(*int64)(unsafe.Add(a, uint32(b)+472))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b3
	Fn1015(m, b+448, b+352)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto k
y:
	l = X
	goto z
A:
	ae = Y + l
	if Y < 4 {
		I = l
		af = 374761393
		goto H
	}
	H = l
	a1 = 374761393
I:
	a2 = H + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(F+4+H)))
	a3 = base.I32_rotl(cQ*-1028477379+a1, int32(17)) * 668265263
	if H+8 <= ae {
		H = a2
		a1 = a3
		goto I
	}
	I = a2
	af = a3
H:
	if ae == I {
		ag = af
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F+I)+4))
	a4 = -1
	ag = base.I32_rotl(cR&int32(int64(a4<<(uint((ae-I)<<3)%32))^int64(a4))*-1028477379+af, int32(17)) * 668265263
J:
	a5 = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	a6 = (int32(uint32(a5)>>13) ^ a5) * -1028477379
	h = int32(uint32(a6)>>16) ^ a6
	goto l
B:
	aM = aL + l
	aN = 0
	Z = aN
	aO = aN
	aa = 374761393
	v = l + 2
K:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(F+v+2))))
	aQ = int32(int64(aP&255<<(uint(Z)%32)) | int64(aO))
	aR = Z + 8
	if aR != 32 {
		G = aR
		ab = aQ
		w = aa
		goto L
	}
	aS = 0
	G = aS
	ab = aS
	w = base.I32_rotl(aQ*-1028477379+aa, int32(17)) * 668265263
L:
	aT = int32(uint32(aP) >> 8)
	if aT == 0 {
		ac = G
		ad = ab
		goto M
	}
	aU = int32(int64(aT<<(uint(G)%32)) | int64(ab))
	aV = G + 8
	if aV == 32 {
		goto N
	}
	ac = aV
	ad = aU
M:
	if aM <= v {
		goto O
	}
	aY = ac
	aZ = ad
	a0 = w
P:
	Z = aY
	aO = aZ
	aa = a0
	v = v + 2
	goto K
O:
	if ac == 0 {
		x = w
		goto g
	}
	x = base.I32_rotl(ad*-1028477379+w, int32(17)) * 668265263
	goto g
N:
	aW = base.I32_rotl(aU*-1028477379+w, int32(17)) * 668265263
	aX = 0
	if v < aM {
		aY = aX
		aZ = aX
		a0 = aW
		goto P
	}
	x = aW
	goto g
c:
	if k != 1 {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bS + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto R
	case 5:
		goto S
	default:
	}
	if bS == 195 {
		goto m
	}
R:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn1154(m, b+464, b+16, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
f:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+464))
	s = dL
	j = cM
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto h
C:
	ba = n
	goto D
G:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	Fn1162(m, b+464, b+336)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bc = base.I32_trunc_sat_f64_u(dG)
	if bc == 0 {
		goto a
	}
	d = c + bc
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if z != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah * 20
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = ai + o
	if k != 5 {
		goto U
	}
	if ai < 1 {
		goto a
	}
	J = o
V:
	be = c + J
	cW = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if cW != ba {
		goto W
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(be+18))))
	if cX&255 == 5 {
		p = J
		goto e
	}
W:
	bf = J + 20
	if bf < bd {
		J = bf
		goto V
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	co = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = co
	if y == 7 {
		goto n
	}
	if y != 33 {
		goto X
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	Fn1164(m, b+448, b+192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bW = dH
	V = cr
Y:
	if base.I32_wrap_i64(V) != 0 {
		S = bW
		E = V
		goto Z
	}
aa:
	Fn1445(m, b+464, y)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+472))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+464))
	S = dJ
	E = cv
Z:
	if base.I32_trunc_sat_f64_u(S) == bb {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	if E != 0 {
		az = S
		u = E
		goto E
	}
	goto c
o:
	bL = bK & 65535
	if bL != 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = D * 20
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+bM+bN+16))))
	if dl&1 == 0 {
		goto c
	}
	bO = bM
	bP = bN + 8
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 6
	bQ = *(*int32)(unsafe.Add(a, uint32(c+bP+bO)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(bQ)
	if bQ != 0 {
		goto ad
	}
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto h
i:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	D = aw + -1
	bK = dk
	goto o
p:
	if av == 0 {
		goto a
	}
	aw = av
	goto i
q:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ae
	}
	bI = 2147483647
af:
	if base.F64_ne(r, r) != 0 {
		goto ag
	}
	bJ = bI
ah:
	av = bJ
	goto p
T:
	if k != 5 {
		goto ai
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bx == 0 {
		goto a
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[97]))
	dc = *(*int32)(unsafe.Add(a, uint32(c+db+z*24)+8))
	O = c + 17 + dc
	as = da
aj:
	dd = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if dd != n {
		goto ak
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if de&255 == 5 {
		D = as
		bK = z
		goto o
	}
ak:
	by = as + 1
	if bx != by {
		O = O + 12
		as = by
		goto aj
	}
	goto a
e:
	if p == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-c9), float64(20)), float64(1))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto q
	}
	av = base.I32_trunc_sat_f64_s(r)
	goto p
U:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bg&8 != 0 {
		goto al
	}
	if ai < 1 {
		goto a
	}
	A = o
am:
	aj = c + A
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cY != h {
		goto an
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bh == n {
		p = A
		goto e
	}
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(aj+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	ce = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cZ = Fn2629(m, b+256, b+240)
	a = m.M
	if cZ != 0 {
		p = A
		goto e
	}
an:
	bi = A + 20
	if bi < bd {
		A = bi
		goto am
	}
	goto a
al:
	if bg&32 == 0 {
		goto ao
	}
	ak = c + o
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+19)))
	K = al & 31
	bj = int32(1) << (uint(al) % 32)
	if bj < 16 {
		L = 0
		goto r
	}
	if 15 < uint32(K) {
		goto ap
	}
	i = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aq:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto s
	}
	L = base.I32_trunc_sat_f64_s(i)
r:
	am = int32(int64(ak) + int64(int32(20)<<(uint(al)%32)))
	if L == 0 {
		goto ar
	}
	base.MemoryFill(m, am, int32(0), L)
ar:
	if ah < 1 {
		goto as
	}
	N = 0
at:
	c0 = *(*int32)(unsafe.Add(a, uint32(ak+N*20)))
	bm = c0
au:
	B = bm & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bj < 32769 {
		goto av
	}
	bn = 2
	bo = am + int32(uint32(B)>>(uint(bn)%32))*20 + B<<(uint(bn)%32)&12
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if c1 != 0 {
		goto t
	}
	bp = N + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	an = bp
aw:
	if an != ah {
		N = an
		goto at
	}
as:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	c4 = c3 & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c4)
ao:
	bs = c + o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+19)))
	bt = int32(int64(bs) + int64(int32(20)<<(uint(ao)%32)))
	bu = h
ax:
	C = bu & int32(int64(int32(2)<<(uint(ao)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ao)%32) < 32769 {
		goto ay
	}
	bv = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(C)>>(uint(bv)%32))*20+C<<(uint(bv)%32)&12)))
	ap = c5
az:
	if ap == 0 {
		goto a
	}
	aq = o + -20 + ap*20
	ar = c + aq
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c7 != h {
		goto aA
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bw == n {
		p = aq
		goto e
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	cg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	c8 = Fn2629(m, b+288, b+272)
	a = m.M
	if c8 != 0 {
		p = aq
		goto e
	}
aA:
	bu = C + 1
	goto ax
s:
	if base.F64_lt(i, float64(0)) != 0 {
		goto aB
	}
	bk = 2147483647
aC:
	if base.F64_ne(i, i) != 0 {
		goto aD
	}
	bl = bk
aE:
	L = bl
	goto r
ap:
	i = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aq
aB:
	bk = -2147483648
	goto aC
aD:
	bl = 0
	goto aE
aF:
	br = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(br)
	an = br
	goto aw
t:
	bm = B + 1
	goto au
av:
	bq = am + B>>3*20 + B<<1&14
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if c2 == 0 {
		goto aF
	}
	goto t
ay:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+C>>3*20+C<<1&14))))
	ap = c6
	goto az
ai:
	if z == 1 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[97]))
	bA = z * 24
	bB = bz + bA
	bC = c + bB
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(P) {
		goto aG
	}
	if P == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	at = c + df + 8
	au = 0
aH:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if dg == h {
		goto aI
	}
	bD = au + 1
	if P != bD {
		at = at + 12
		au = bD
		goto aH
	}
	goto a
u:
	di = *(*int32)(unsafe.Add(a, uint32(c+bF+bA)+8))
	bG = c + di + Q*12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == n {
		aw = Q
		goto i
	}
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(bG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aG
	ci = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	dj = Fn2629(m, b+320, b+304)
	a = m.M
	if dj == 0 {
		goto a
	}
	aw = Q
	goto i
aI:
	Q = au + 1
	bF = bz
	goto u
aG:
	bE = Fn1618(m, bB, P, h)
	a = m.M
	if bE == 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, _consts[97]))
	Q = bE
	bF = dh
	goto u
ae:
	bI = -2147483648
	goto af
ag:
	bJ = 0
	goto ah
ab:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[97]))
	do = *(*int32)(unsafe.Add(a, uint32(c+dn+bL*24)+8))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+do+D*12+16))))
	if dp&1 == dm {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dq
	bP = D<<3 + D&-8 + 8
	goto ac
ad:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn1726(m, l0, b+224, b+208)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	goto h
n:
	dI = *(*float64)(unsafe.Add(a, uint32(b)+464))
	bR = c + base.I32_trunc_sat_f64_u(dI)
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bR)+5)))
	dv = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = base.F64_convert_i32_s(dv)
	V = cu
	goto Y
X:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	Fn1162(m, b+464, b+176)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if du != 7 {
		goto aa
	}
	goto n
m:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	Fn1119(m, b+464, b+80, b+64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	goto f
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	Fn1154(m, b+464, b+112, b+96)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	goto f
S:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto v
	}
	q = base.I32_trunc_sat_f64_u(e)
aJ:
	if 2147483646 < uint32(q) {
		goto w
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto w
	}
	aA = float64(0)
	W = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ax = bU + base.I32_trunc_sat_f64_u(dK)
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(dx) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(dy) <= uint32(q) {
		s = aA
		j = W
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g = *(*int64)(unsafe.Add(a, uint32(bU+dz+q<<3)))
	if g == 0 {
		s = aA
		j = W
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto aK
	}
	s = base.F64_reinterpret_i64(g)
	j = 1
	goto d
v:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aL
	}
	bT = 0
aM:
	q = bT
	goto aJ
aL:
	bT = -1
	goto aM
w:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn1154(m, b+464, b+48, b+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	goto f
aK:
	if g&4398046511104 != 0 {
		bV = b + 464
		*(*int64)(unsafe.Add(a, uint32(bV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	s = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	j = int64(uint64(g)>>43) & 255
	goto d
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a0, a1, b, c, e, a2, a3, a4, L, a5, N, a6, a7, a8, O, P int32
	var Q, G, u, a9, ba, bb, bc, v, bd, R, w, S, be, T, bf, U int32
	var V, H, x, bg, bh, bi, bj, y, bk, bl, z, W, X, Y, g, bm int32
	var bn, bo, Z, bp, bq, br, bs, bt, aa, bu, bv, bw, ab, ac, ad, bx int32
	var ae, af, I, A, by, bz, bA, bB, B, bC, bD, C, ag, ah, ai, bE int32
	var aj, t, bF, J, ak, i, bG, al, r, bH, bI, bJ, am, bK, an, s int32
	var bL, bM, bN, ao, bO, bP, bQ, bR, bS, ap, K, bT, D, bU, bV, bW int32
	var aq, bX int32
	var d, bY, bZ, ar, j, as, at, b0, b1, b2, au, b3, av, k, aw, ax int64
	var ay, az, aA, aB, f, aC, b4, b5, b6, b7, b8, b9, aD, aE, aF, ca int64
	var cb, aG, aH, cc, cd, ce, cf, aI, l, aJ, aK, cg, aL, n, aM, ch int64
	var ci, E, aN, cj, o, aO, ck, cl, cm, aP, cn, co, cp, p, aQ, cq int64
	var cr, cs, aR, ct, cu, cv, cw, cx, aS, cy, cz, cA, aT, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, aU, q, aV, aW, aX, F, cX, cY, aY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, h, aZ float64
	_ = bG
	a0 = 0
	d = 0
	a1 = m.G0
	b = a1 - 848
	m.G0 = b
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
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bZ
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = c + base.I32_trunc_sat_f64_u(cZ)
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == a0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 != 0 {
		goto r
	}
q:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
b:
	at = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b0
	if at == 1 {
		N = b + 816
		goto s
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b2
	Fn1034(m, b+688, b+480)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = b + 688
s:
	c0 = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(c0, float64(-1))
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b3
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn2613(m, base.I32_trunc_sat_f64_u(c1), 0, b+464)
	a = m.M
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_ne(c2, float64(0)) != 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(a6) < 2 {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(a7) {
		goto v
	}
u:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
c:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	if l2 != 3 {
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[5]))))
	G = P * 12
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	if uint32(a9) <= uint32(u) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))) = u + Q
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	bb = 72
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(u)>>4)))) = uint8(bb)
	v = u
y:
	bd = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	w = R + v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	S = v + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, R+S, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(v)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	aA = 4678141600721797120
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aA
	aB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	aC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	Fn1014(m, b+768, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	T = b + 800
	bf = 4
	U = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[5]))))
	H = U * 12
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	if uint32(bg) <= uint32(x) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[6]))) = x + V
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(x)>>4)))) = uint8(bi)
	y = x
A:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_convert_i32_u(y)
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	z = bl + y
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(bf)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 65536
	W = y + 16
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto B
	}
	Y = X
C:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Y
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	g = c + base.I32_trunc_sat_f64_u(c3)
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bm)
	bn = 514
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bn)
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(b9)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = aD
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = c4
	bo = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bo)
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if Z != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = -536561674350296
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = -536561674348424
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = 4507138680422404
	aE = 4697257881681002496
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	Fn1489(m, b+688, b+112, 1049312, b+96)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
E:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = 4674186657396686848
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cf
	Fn1173(m, b+688, b+80, b+64, b+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = b + 768
k:
	cV = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cW
F:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bU) < 3 {
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(bV) {
		goto H
	}
G:
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aU
d:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aX
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	cX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn1715(m, b+688, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
t:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0))) = aY
	m.G0 = b + 848
	return
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+a4)))
	if j == 0 {
		as = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
		goto b
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
		goto b
	}
	if j&4398046511104 != 0 {
		L = b + 688
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(L))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto b
a:
	return
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+a8)+8))
	if k == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
		goto c
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
		goto c
	}
	if k&4398046511104 != 0 {
		O = b + 688
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto c
w:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(br) < 4 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bs) {
		goto J
	}
I:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aI
e:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	if base.I32_wrap_i64(aK) != 0 {
		goto K
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto F
	}
K:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bu) < 4 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 3 < uint32(bv) {
		goto M
	}
L:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
f:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ac = base.I32_trunc_sat_f64_u(c6)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ac)
	ad = b + 688
	bx = 4
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[5]))))
	I = ae * 12
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	by = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if uint32(by) <= uint32(A) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6]))) = A + af
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	bA = 7
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(A)>>4)))) = uint8(bA)
	B = A
O:
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_convert_i32_u(B)
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	C = bD + B
	*(*uint16)(unsafe.Add(a, uint32(C)+2)) = uint16(bx)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 65536
	ag = B + 16
	ah = 2147483647
	if uint32(ag) < uint32(ah) {
		goto P
	}
	ai = ah
Q:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ai
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(c7))
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = E
	cj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cj
	Fn1181(m, b+688, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aj = b + 736
	t = c + ac
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if bF == 0 {
		D = aj
		goto k
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	J = c + base.I32_trunc_sat_f64_u(c8)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+792))
	i = 0
	h = float64(0)
R:
	bG = base.B2i32(-1 < i)
	if -1 < i {
		r = i
		goto S
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto T
	}
	al = 0
U:
	r = al
S:
	if 2147483646 < uint32(r) {
		goto l
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(bH) <= uint32(r) {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bI) <= uint32(r) {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+bJ+r<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
i:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = co
W:
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	switch ak + -67 {
	case 0:
		goto m
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	default:
	}
	if ak == 195 {
		goto m
	}
X:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = h
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	ct = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aR
	cv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cv
	Fn1154(m, b+688, b+320, b+304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cx
n:
	if cp != 1 {
		goto Z
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cK
	Fn1159(m, b+688, b+240, b+224, b+208)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cM
aa:
	ap = i + 1
	if ap < i {
		goto ab
	}
	K = ap
ac:
	aZ = base.F64_convert_i32_s(K)
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(aZ, base.F64_convert_i32_u(bT)) != 0 {
		i = K
		h = aZ
		goto R
	}
	D = aj
	goto k
x:
	bc = Fn2538(m, Q, 72)
	a = m.M
	v = bc
	goto y
z:
	bj = Fn2538(m, V, 7)
	a = m.M
	y = bj
	goto A
B:
	Y = W
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Z)
	goto E
J:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bt)+24))
	if l == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		aa = b + 688
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
M:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+bw)+24))
	if n == 0 {
		aM = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		ab = b + 688
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
N:
	bB = Fn2538(m, af, 7)
	a = m.M
	B = bB
	goto O
P:
	ai = ag
	goto Q
T:
	al = -1
	goto U
h:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aP
	goto i
l:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = h
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aO
	cm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cm
	Fn1154(m, b+800, b+416, b+400)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto W
V:
	if o&4398046511104 != 0 {
		am = b + 688
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
o:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	goto n
g:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	goto o
j:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aT
	goto g
m:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = h
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	cy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	cA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cA
	Fn1119(m, b+720, b+384, b+368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto n
Y:
	if -1 < i {
		s = i
		goto ad
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto ae
	}
	an = 0
af:
	s = an
ad:
	if 2147483646 < uint32(s) {
		goto p
	}
	if base.F64_ne(h, base.F64_convert_i32_u(s)) != 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bL) <= uint32(s) {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bM) <= uint32(s) {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+bN+s<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	goto g
ae:
	an = -1
	goto af
p:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = h
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	cq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	cs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cs
	Fn1154(m, b+704, b+352, b+336)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
ag:
	if p&4398046511104 != 0 {
		ao = b + 688
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
Z:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cS
	Fn1159(m, b+688, b+288, b+272, b+256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cU
	goto aa
ab:
	K = 2147483647
	goto ac
H:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+bW)+16))
	if q == 0 {
		aV = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = aV
		goto d
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
		goto d
	}
	if q&4398046511104 != 0 {
		aq = b + 688
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto d
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, cm, b, aD, cn, aE, V, aF, co, cp, cq, B, W, aG, l, C int32
	var X, aH, aI, aJ, aK, Y, aL, r, Z, aM, aN, aO, aP, D, aa, s int32
	var aQ, aR, aS, ab, ac, aT, aU, aV, aW, aX, ad, E, aY, aZ, cr, a0 int32
	var F, ae, cs, a1, af, a2, a3, t, a4, a5, g, e, c, f, G, ct int32
	var ag, u, a6, a7, a8, a9, H, ba, cu, cv, bb, bc, v, ah, cw, bd int32
	var cx, be, bf, cy, bg, I, cz, ai, aj, J, bh, bi, cA, K, ak, L int32
	var cB, bj, w, bk, bl, cC, bm, bn, cD, bo, al, cE, cF, bp, am, bq int32
	var br, x, bs, cG, cH, an, ao, ap, cI, bt, cJ, n, cK, bu, cL, cM int32
	var cN, N, aq, cO, cP, bv, bw, bx, by, bz, O, cQ, ar, as, cR, bA int32
	var bB, cS, P, bC, cT, bD, bE, cU, bF, bG, at, bH, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, Q, c4, o, bI, c5, h, bJ, au, bK, R, c6 int32
	var d, c7, bL, bM, bN, c8, c9, da, av, bO, db, dc, dd, de, df, dg int32
	var dh, y, p, bP, bQ, di, bR, bS, bT, dj, bU, bV, dk, bW, bX, dl int32
	var dm, dn, bY, do, dp, aw, dq, dr, ds, ax, dt, du, bZ, dv, dw, dx int32
	var b0, dy, dz, dA, dB int32
	var b1, b2, dC, dD, dE, dF, S, b3, dG, dH, dI, dJ, dK, dL, dM, T int64
	var dN, dO, dP, dQ, ay, dR, az, k, b4, dS, dT, dU, dV, b5, b6, dW int64
	var dX, b7, dY, dZ, d0, b8, d1, d2, b9, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, z, ca, eb, ec, ed, cb, cc, ee, ef, cd, eg, eh, ei, ej, aA int64
	var ek, el, ce int64
	var aB, em, en, cf, i, aC, eo, A, q, cg, ch, ep, U, ci, eq, cj float64
	var ck, cl float64
	_ = df
	j = l4
	b1 = 0
	cm = m.G0
	b = cm - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aD = base.I32_wrap_i64(b2)
	if aD == 7 {
		az = b2
		goto m
	}
	if aD != 36 {
		goto n
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dF
	Fn1550(m, b+432, b+352, b+336)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+432))
	S = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if S == 1 {
		goto A
	}
	aE = base.I32_trunc_sat_f64_u(aB)
	V = base.I32_wrap_i64(S)
	if V != 0 {
		goto B
	}
	if aE == 0 {
		goto n
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aB
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b3
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	aF = base.I32_wrap_i64(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	if V&-129 != 67 {
		goto o
	}
	if aF&-129 != 67 {
		goto o
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dK
	co = Fn2629(m, b+320, b+304)
	a = m.M
	if co != 0 {
		goto i
	}
d:
	Fn2536(m, 42, 4864)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2536(m, 42, 4864)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2536(m, 42, 4896)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
	m.G0 = b + 448
	return
m:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = base.I32_wrap_i64(k)
	if B == 5 {
		g = 0
		goto p
	}
	W = base.I32_trunc_sat_f64_u(i)
	aG = 2147483647
	if uint32(W) < uint32(aG) {
		goto D
	}
	l = aG
E:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(C+W)))
	if B != 67 {
		goto F
	}
	aH = 1
	aI = X << (uint(aH) % 32)
	if aH <= aI {
		goto G
	}
	t = 374761393
j:
	a4 = (int32(uint32(t)>>15) ^ t) * -2048144777
	a5 = (int32(uint32(a4)>>13) ^ a4) * -1028477379
	g = int32(uint32(a5)>>16) ^ a5
p:
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aC)
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + e
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if G != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aC
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = ct * 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = ag + u
	if B != 5 {
		goto I
	}
	if ag < 1 {
		goto a
	}
	a7 = base.I32_trunc_sat_f64_u(i)
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto J
	}
	a9 = a8
K:
	H = u
L:
	ba = c + H
	cu = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if cu != a9 {
		goto M
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ba+18))))
	if cv&255 == 5 {
		n = H
		goto f
	}
M:
	bb = H + 20
	if bb < a6 {
		H = bb
		goto L
	}
a:
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d0
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	bH = base.I32_wrap_i64(b8)
	if bH == 7 {
		goto q
	}
	if bH != 33 {
		goto N
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	Fn1278(m, b+432, b+64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(b9+-1) {
		goto O
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ch = float64(0)
	U = base.F64_convert_i32_u(base.F64_gt(cg, ch) | base.F64_lt(cg, ch) ^ 1)
k:
	if base.F64_ne(U, float64(0)) != 0 {
		goto C
	}
P:
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = Fn1547(m, b+16, b, g, j)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	y = c1
	p = c2
r:
	bP = y + e
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cl = *(*float64)(unsafe.Add(a, uint32(l3)))
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+6)))
	if di != 0 {
		goto Q
	}
	bR = y + bQ + p*20
	*(*uint8)(unsafe.Add(a, uint32(bR)+17)) = uint8(aA)
	*(*float64)(unsafe.Add(a, uint32(bR)+8)) = cl
R:
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto c
	}
	if e == 0 {
		goto c
	}
	dj = 0
	bU = *(*int32)(unsafe.Add(a, _consts[14]))
	if bU == dj {
		goto c
	}
	bV = int32(uint32(e) >> 4)
	if uint32(e) < uint32(bU) {
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, _consts[15]))
	bW = int32(uint32(e) >> 5)
	bX = dk + bW&134217472 + bW&224
	ek = *(*int64)(unsafe.Add(a, uint32(bX)))
	el = *(*int64)(unsafe.Add(a, uint32(bX)+16))
	if ek&(int64(1)<<(uint(base.I64_extend_i32_u(bV))%64))&(el^-1) == 0 {
		goto T
	}
S:
	dl = *(*int32)(unsafe.Add(a, _consts[16]))
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(e)>>9)))) = uint8(dm)
T:
	dn = *(*int32)(unsafe.Add(a, _consts[8]))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(dn+bV))))
	if bY == 7 {
		goto c
	}
	if bY == 246 {
		goto c
	}
	do = 7
	dp = *(*int32)(unsafe.Add(a, _consts[95]))
	aw = int32(uint32(e) >> 13)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+aw))))
	switch dq + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
c:
	if j&8 != 0 {
		goto g
	}
	b0 = int32(uint32(g)>>3) & 252
	dy = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[105]))) = int32(int64(dy) | int64(int32(1)<<(uint(g)%32)))
	goto g
n:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dQ
	Fn1162(m, b+432, b+256)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ay
	dR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dR
	if base.I32_wrap_i64(ay) != 7 {
		goto g
	}
	az = ay
	goto m
b:
	return
i:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_s(j)
	if base.I32_wrap_i64(S) == 1 {
		goto W
	}
	cf = float64(4)
X:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cf
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = T
	dN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dO
	cp = Fn2642(m, b+288, b+272)
	a = m.M
	switch cp {
	case 0, 2:
		goto d
	default:
		goto g
	}
o:
	if V != aF {
		goto d
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if aE != base.I32_trunc_sat_f64_u(en) {
		goto d
	}
	goto i
A:
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dM != 1 {
		goto d
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+432))
	if base.F64_ne(aB, em) != 0 {
		goto d
	}
	goto i
W:
	cf = float64(0)
	goto X
D:
	l = W
	goto E
F:
	ad = X + l
	if X < 4 {
		F = l
		ae = 374761393
		goto Y
	}
	E = l
	aY = 374761393
Z:
	aZ = E + 4
	cr = *(*int32)(unsafe.Add(a, uint32(C+4+E)))
	a0 = base.I32_rotl(cr*-1028477379+aY, int32(17)) * 668265263
	if E+8 <= ad {
		E = aZ
		aY = a0
		goto Z
	}
	F = aZ
	ae = a0
Y:
	if ad == F {
		af = ae
		goto aa
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C+F)+4))
	a1 = -1
	af = base.I32_rotl(cs&int32(int64(a1<<(uint((ad-F)<<3)%32))^int64(a1))*-1028477379+ae, int32(17)) * 668265263
aa:
	a2 = (int32(uint32(af)>>15) ^ af) * -2048144777
	a3 = (int32(uint32(a2)>>13) ^ a2) * -1028477379
	g = int32(uint32(a3)>>16) ^ a3
	goto p
G:
	aJ = aI + l
	aK = 0
	Y = aK
	aL = aK
	r = l + 2
	Z = 374761393
ab:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(C+r+2))))
	aN = int32(int64(aM&255<<(uint(Y)%32)) | int64(aL))
	aO = Y + 8
	if aO != 32 {
		D = aO
		aa = aN
		s = Z
		goto ac
	}
	aP = 0
	D = aP
	aa = aP
	s = base.I32_rotl(aN*-1028477379+Z, int32(17)) * 668265263
ac:
	aQ = int32(uint32(aM) >> 8)
	if aQ == 0 {
		ab = D
		ac = aa
		goto ad
	}
	aR = int32(int64(aQ<<(uint(D)%32)) | int64(aa))
	aS = D + 8
	if aS == 32 {
		goto ae
	}
	ab = aS
	ac = aR
ad:
	if aJ <= r {
		goto af
	}
	aV = ab
	aW = ac
	aX = s
ag:
	Y = aV
	aL = aW
	r = r + 2
	Z = aX
	goto ab
af:
	if ab == 0 {
		t = s
		goto j
	}
	t = base.I32_rotl(ac*-1028477379+s, int32(17)) * 668265263
	goto j
ae:
	aT = base.I32_rotl(aR*-1028477379+s, int32(17)) * 668265263
	aU = 0
	if r < aJ {
		aV = aU
		aW = aU
		aX = aT
		goto ag
	}
	t = aT
	goto j
h:
	c4 = *(*int32)(unsafe.Add(a, _consts[97]))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if o != 0 {
		goto ah
	}
	bI = f + 12
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	h = Q + -1
	if o != 0 {
		goto aj
	}
	bJ = 20
ak:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+c5+h*bJ+16))))
	if au&2 != 0 {
		av = o
		goto l
	}
	if au&5 != j&7 {
		goto e
	}
	if au&8 != 0 {
		av = o
		goto l
	}
	if j&8 != 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto al
	}
	R = b + 432
	c6 = m.G0
	d = c6 - 48
	m.G0 = d
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = c7 + (bK + h*20)
	ci = *(*float64)(unsafe.Add(a, uint32(bL)+8))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+17)))
	if z != 58 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	ca = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ca
	*(*int64)(unsafe.Add(a, uint32(d))) = ca
	Fn2626(m, d+32, d)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(R))) = ec
an:
	m.G0 = d + 48
ao:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	ee = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	Fn1115(m, b+368, b+128, b+112)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(cd+-1) {
		goto ap
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+368))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto s
	}
	goto e
aq:
	Q = aq + 1
	goto h
t:
	if at != 0 {
		Q = at
		goto h
	}
	goto a
u:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ar
	}
	bF = 2147483647
as:
	if base.F64_ne(q, q) != 0 {
		goto at
	}
	bG = bF
au:
	at = bG
	goto t
H:
	if B != 5 {
		goto av
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bu == 0 {
		goto a
	}
	cL = 0
	cM = *(*int32)(unsafe.Add(a, _consts[97]))
	cN = *(*int32)(unsafe.Add(a, uint32(c+cM+G*24)+8))
	N = cN + c + 17
	aq = cL
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(N+-5)))
	if cO != base.I32_trunc_sat_f64_u(i) {
		goto ax
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cP&255 == 5 {
		goto aq
	}
ax:
	bv = aq + 1
	if bu != bv {
		N = N + 12
		aq = bv
		goto aw
	}
	goto a
f:
	if n == 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-cK), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto u
	}
	at = base.I32_trunc_sat_f64_s(q)
	goto t
I:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bc&8 != 0 {
		goto ay
	}
	if ag < 1 {
		goto a
	}
	v = u
az:
	ah = c + v
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cw != g {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if bd == base.I32_trunc_sat_f64_u(i) {
		n = v
		goto f
	}
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(ah+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	dS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	cx = Fn2629(m, b+160, b+144)
	a = m.M
	if cx != 0 {
		n = v
		goto f
	}
aA:
	be = v + 20
	if be < a6 {
		v = be
		goto az
	}
	goto a
J:
	a9 = a7
	goto K
ay:
	if bc&32 == 0 {
		goto aB
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dV
	bf = b + 432
	cy = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	eo = *(*float64)(unsafe.Add(a, uint32(b+208)))
	I = bg + base.I32_trunc_sat_f64_u(eo)
	cz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ai = bg + cz
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	J = aj & 31
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = int32(1) << (uint(aj) % 32)
	if bi < 16 {
		K = cy
		goto v
	}
	if 15 < uint32(J) {
		goto aC
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(J) % 32))
aD:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto w
	}
	K = base.I32_trunc_sat_f64_s(A)
v:
	ak = int32(int64(ai) + int64(int32(20)<<(uint(aj)%32)))
	if K == 0 {
		goto aE
	}
	base.MemoryFill(m, ak, int32(0), K)
aE:
	if bh < 1 {
		goto aF
	}
	L = 0
aG:
	cB = *(*int32)(unsafe.Add(a, uint32(ai+L*20)))
	bj = cB
aH:
	w = bj & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if bi < 32769 {
		goto aI
	}
	bk = 2
	bl = ak + int32(uint32(w)>>(uint(bk)%32))*20 + w<<(uint(bk)%32)&12
	cC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cC != 0 {
		goto x
	}
	bm = L + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	al = bm
aJ:
	if al != bh {
		L = al
		goto aG
	}
aF:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = b5
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = b5
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	cF = cE & 223
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(cF)
aB:
	bp = c + u
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+19)))
	bq = int32(int64(bp) + int64(int32(20)<<(uint(am)%32)))
	br = g
aK:
	x = br & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if int32(1)<<(uint(am)%32) < 32769 {
		goto aL
	}
	bs = 2
	cG = *(*int32)(unsafe.Add(a, uint32(bq+int32(uint32(x)>>(uint(bs)%32))*20+x<<(uint(bs)%32)&12)))
	an = cG
aM:
	if an == 0 {
		goto a
	}
	ao = u + -20 + an*20
	ap = c + ao
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cI != g {
		goto aN
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bt == base.I32_trunc_sat_f64_u(i) {
		n = ao
		goto f
	}
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	dW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	cJ = Fn2629(m, b+192, b+176)
	a = m.M
	if cJ != 0 {
		n = ao
		goto f
	}
aN:
	br = x + 1
	goto aK
w:
	cA = Fn2525(m, A)
	a = m.M
	K = cA
	goto v
aC:
	A = base.F64_convert_i32_s(int32(10) << (uint(J) % 32))
	goto aD
aO:
	bo = L + 1
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(bo)
	al = bo
	goto aJ
x:
	bj = w + 1
	goto aH
aI:
	bn = ak + w>>3*20 + w<<1&14
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cD == 0 {
		goto aO
	}
	goto x
aL:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bq+x>>3*20+x<<1&14))))
	an = cH
	goto aM
av:
	if G == 1 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[97]))
	bx = G * 24
	by = bw + bx
	bz = c + by
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bz)+6)))
	if 11 < uint32(O) {
		goto aP
	}
	if O == 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	ar = c + cQ + 8
	as = 0
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cR == g {
		goto aR
	}
	bA = as + 1
	if O != bA {
		ar = ar + 12
		as = bA
		goto aQ
	}
	goto a
y:
	cT = *(*int32)(unsafe.Add(a, uint32(c+bC+bx)+8))
	bD = c + cT + P*12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == base.I32_trunc_sat_f64_u(i) {
		Q = P
		goto h
	}
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(bD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(bE)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	dY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	cU = Fn2629(m, b+240, b+224)
	a = m.M
	if cU == 0 {
		goto a
	}
	Q = P
	goto h
aR:
	P = as + 1
	bC = bw
	goto y
aP:
	bB = Fn1618(m, by, O, g)
	a = m.M
	if bB == 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[97]))
	P = bB
	bC = cS
	goto y
ar:
	bF = -2147483648
	goto as
at:
	bG = 0
	goto au
q:
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(ep))+4)))
	U = base.F64_convert_i32_u(c0 & 1)
	goto k
N:
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d6
	Fn1162(m, b+416, b+32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cY != 7 {
		goto P
	}
	goto q
O:
	if base.B2i32(b9 == 0) != 0 {
		U = base.F64_convert_i32_u(int32(1))
		goto k
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d4
	cW = Fn2522(m, b+48)
	a = m.M
	U = base.F64_convert_i32_u(base.B2i32(cW == 0))
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aC
	bO = av & 65535
	if bO == 0 {
		goto aS
	}
	db = *(*int32)(unsafe.Add(a, _consts[97]))
	dc = *(*int32)(unsafe.Add(a, uint32(c+db+bO*24)+8))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c+dc+h*12+16))))
	if j == dd {
		y = c
		p = h
		goto r
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ej
	Fn1537(m, b+432, b+80)
	a = m.M
aS:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if de&16 == 0 {
		goto aT
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = dg + 1
aT:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(c+dh+h*20)+16)) = uint8(j)
	y = c
	p = h
	goto r
ah:
	bI = c + c4 + o*24 + 8
	goto ai
aj:
	bJ = 12
	goto ak
al:
	bM = c + bK
	bN = h << 3
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(bM+h+bN&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ed
	eq = *(*float64)(unsafe.Add(a, uint32(bM+bN+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = eq
	goto ao
am:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(R))) = ci
	goto an
s:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	av = da
	goto l
ap:
	if cd == 0 {
		goto e
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	c9 = Fn2522(m, b+96)
	a = m.M
	if c9 == 0 {
		goto e
	}
	goto s
Q:
	bS = y + bQ
	bT = p << 3
	*(*float64)(unsafe.Add(a, uint32(bS+bT+p&-8+8))) = cl
	*(*uint8)(unsafe.Add(a, uint32(bS+p+bT&-64))) = uint8(aA)
	goto R
z:
	dx = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(e)>>4)))) = uint8(do)
	goto c
V:
	if e&8191 != 0 {
		goto c
	}
	goto z
U:
	dr = 0
	ds = *(*int32)(unsafe.Add(a, _consts[96]))
	ax = ds + aw*12
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+2)))
	if dt&8 == dr {
		bZ = aw
		goto aU
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bZ = du
aU:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	dw = base.I32_rem_u_s(e-bZ<<13, dv)
	if dw == 0 {
		goto z
	}
	goto c
	goto c
}
func Fn2566(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d, g, h int32
	var i, j int64
	e = 0
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == e {
		goto a
	}
	if uint32(l0) < uint32(b) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	c = int32(uint32(l0) >> 5)
	d = f + c&134217472 + c&224
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	j = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if i&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(j^-1) == 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(l0)>>9)))) = uint8(h)
a:
	return
}
