package p176

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p175"
	"unsafe"
)

func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aP, a, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, v, a0, e, a1 int32
	var a2, w, a3, x, a4, a5, a6, y, z, a7, a8, A, B, a9, C, D int32
	var ba, E, k, F, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, f, bs, G, bt, bu, g, bv, H, bw int32
	var c, bx, by, bz, bA, bB, bC, bD, I, J, K, bE, bF, bG, bH, L int64
	var d, bI, bJ, bK, bL, bM, l, bN, bO, bP, N, O, P, Q, R, bQ int64
	var bR, bS, S, h, bT, bU, bV, bW, bX, bY, bZ, b0, b1, T, b2, b3 int64
	var U, V, n, o, W, b4, b5, b6, b7, b8, X, Y, Z, aa, ab, b9 int64
	var ca, cb, ac, i, cc, cd, ce, cf, cg, ch, ci, ad, ae, af, ag, ah int64
	var ai, cj, ck, aj, ak, cl, cm, cn, co, cp, cq, cr, cs, al, ct, cu int64
	var am, an, p, q, ao, ap, cv, cw, cx, cy, aq, ar, as, at, cz, cA int64
	var cB, cC, cD, cE, au, av, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, aw, ax, ay, r, cQ, az, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, aA, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, aB, aC, dh, di, dj, dk, dl, dm, dn, s, do, dp, dq, dr int64
	var aD, aE, j, aF, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, t int64
	var dD, dE, dF, dG, aG, aH, u, aI, dH, dI int64
	var dJ, dK, dL, dM, aJ, aK, dN, dO, dP, dQ, aL, aM, dR, dS, dT, aN float64
	var aO float64
	aP = m.G0
	a = aP - 3696
	m.G0 = a
	if 33030144 <= uint32(a+1648) {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aQ-(a+1648)) < 131073 {
		goto e
	}
	Fn8678(m, a+1648)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = by
	Fn10157(m, a+1616, a+944, 111736, 4651872)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if bz&4294967167 != 67 {
		goto o
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bB
p:
	I = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = 4672772685443366912
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = 4672774884466622464
	Fn10143(m, a+1632, 3, a+1376)
	b = m.M
	bE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bF
	Fn10157(m, a+1424, a+912, 3152, 4697664)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bH
	aV = *(*int32)(unsafe.Add(b, _consts[1]))
	aW = Fn10113(m, aV+7316, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(aW)
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = L
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = d
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bK
	Fn6144(m, a+1584, a+896, l1, a+880, a+864, a+848)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bM
	Fn10157(m, a+1424, a+832, 594648, 4697736)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = l
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bN
	if l == 0 {
		goto f
	}
	if l != 7 {
		goto q
	}
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.I32_trunc_sat_f64_u(dJ) == 0 {
		goto f
	}
q:
	bO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bP
	Fn10157(m, a+1600, a+816, 594648, 4697808)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+1608))
	if v == 81 {
		goto r
	}
	if v != 72 {
		goto s
	}
	a0 = 0
	e = *(*int32)(unsafe.Add(b, _consts[2]))
	dK = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	a1 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(dK))+12))
	if a1 == a0 {
		goto t
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = N
	Fn10157(m, a+1504, a+656, 97256, 4697880)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(l1)
	P = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = Q
	w = e + l1
	R = int64(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[3]))))
	dL = *(*float64)(unsafe.Add(b, uint32(w)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dL
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = P
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = R
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bS
	Fn9870(m, a+1536, a+640, a+624, a+608)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
u:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bZ
	k = e
g:
	F = *(*int32)(unsafe.Add(b, uint32(a)+1560))
	if F == 81 {
		goto v
	}
	if F != 72 {
		goto w
	}
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	bb = *(*int32)(unsafe.Add(b, uint32(k+base.I32_trunc_sat_f64_u(dQ))+12))
	if bb == 0 {
		goto x
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ad
	Fn10157(m, a+1488, a+352, 97264, 4698024)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = 4693606781522280448
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ah
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ck
	Fn9870(m, a+1520, a+336, a+320, a+304)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
y:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cq
h:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if cL&4294967167 != 67 {
		goto z
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cN
A:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = 4693606781522280448
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = 0
	Fn10143(m, a+1424, 3, a+1152)
	b = m.M
	r = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = r
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cQ
	az = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if az&4294967167 != 67 {
		goto B
	}
	if r&4294967167 != 67 {
		goto b
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cU
	Fn10122(m, a+1424, a+144, a+128)
	b = m.M
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cW
i:
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c4
f:
	c5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c6
	Fn10157(m, a+1424, a+112, 594632, 4698168)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aA
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c7
	if base.I32_wrap_i64(aA) != 7 {
		goto C
	}
	dT = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.I32_trunc_sat_f64_u(dT) == 0 {
		goto D
	}
C:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if c8&4294967167 != 67 {
		goto E
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = da
F:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dg
	Fn10157(m, a+1424, a+80, 594632, 4698240)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aB
	Fn1984(m, a+1536, l1, a+64)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if dh&4294967167 != 67 {
		goto G
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dj
H:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dn
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	s = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if s&-129 != 67 {
		goto I
	}
	f = -32
J:
	bs = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[5])))
	if bs != base.I32_trunc_sat_f64_u(aN) {
		goto K
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[6]))) = 0
K:
	G = f + 4
	if G != 0 {
		f = G
		goto J
	}
I:
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = s
	if s&4294967167 != 67 {
		goto L
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dp
M:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aE
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = j
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aF
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dt
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = 4676634170280116224
	du = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = 4691968096880033792
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aF
	Fn10143(m, l0, 7, a+1040)
	b = m.M
N:
	m.G0 = a + 3696
	return
a:
	return
o:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bD
	Fn9072(m, a+1424, a+928)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
j:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ci
	k = E
	goto g
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(l1)
	C = *(*int32)(unsafe.Add(b, _consts[2]))
	D = C + l1
	ac = int64(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[3]))))
	dP = *(*float64)(unsafe.Add(b, uint32(D)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dP
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ac
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = i
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ce
	Fn9106(m, a+1424, a+704, a+688, a+672)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cg
	E = C
	goto j
s:
	X = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = X
	Fn10157(m, a+1472, a+544, 97256, 6271296)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aa
	A = *(*int32)(unsafe.Add(b, _consts[2]))
	B = A + l1
	dO = *(*float64)(unsafe.Add(b, uint32(B)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = dO
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Z
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ab
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cb
	Fn9870(m, a+1552, a+528, a+512, a+496)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	k = A
	goto g
r:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b1
	Fn8778(m, a+1312, a+800)
	b = m.M
	T = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(T+-1) {
		goto O
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto k
	}
	goto c
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(l1)
	x = e + l1
	S = int64(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[3]))))
	dM = *(*float64)(unsafe.Add(b, uint32(x)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+1504)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = S
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = h
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = h
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bV
	Fn8733(m, a+1424, a+592, a+576, a+560)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bX
	goto u
k:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = U
	Fn10157(m, a+1424, a+768, 97256, 4697952)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = o
	y = *(*int32)(unsafe.Add(b, _consts[2]))
	z = y + l1
	W = int64(*(*uint8)(unsafe.Add(b, uint32(z)+uint32(_consts[3]))))
	dN = *(*float64)(unsafe.Add(b, uint32(z)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dN
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = W
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = b6
	Fn9870(m, a+1424, a+752, a+736, a+720)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = b8
	E = y
	goto j
O:
	if T == 0 {
		goto c
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = b3
	a5 = Fn10003(m, a+784)
	b = m.M
	if a5 == 0 {
		goto c
	}
	goto k
l:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cK
	goto h
d:
	au = 4693606781522280448
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = au
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = av
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = av
	Fn9179(m, a+1424, a+384, a+368)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cI
	goto l
w:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aq
	Fn10157(m, a+1456, a+256, 97264, 6271368)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = 4693606781522280448
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = at
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cC
	Fn9870(m, a+1424, a+240, a+224, a+208)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cE
	goto h
v:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cs
	Fn8778(m, a+1248, a+480)
	b = m.M
	al = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if 1 < uint64(al+-1) {
		goto P
	}
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1248))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto m
	}
	goto d
x:
	aj = 4693606781522280448
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ak
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ak
	Fn9192(m, a+1424, a+288, a+272)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = co
	goto y
m:
	am = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = am
	Fn10157(m, a+1424, a+448, 97264, 4698096)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = p
	ao = 4693606781522280448
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = p
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cw
	Fn9870(m, a+1424, a+432, a+416, a+400)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cy
	goto l
P:
	if al == 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cu
	bf = Fn10003(m, a+464)
	b = m.M
	if bf == 0 {
		goto d
	}
	goto m
z:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cP
	Fn9072(m, a+1424, a+192)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto A
b:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c0
	Fn9559(m, a+1424, a+176, a+160)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c2
	goto i
B:
	if az != 1 {
		goto b
	}
	if r != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	dR = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	dS = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_add(dR, dS)
	goto i
D:
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	if dw&4294967167 != 67 {
		goto Q
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dy
R:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dC
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	t = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	if t&-129 != 67 {
		goto S
	}
	g = -32
T:
	bv = *(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	if bv != base.I32_trunc_sat_f64_u(aO) {
		goto U
	}
	*(*int32)(unsafe.Add(b, uint32(g)+uint32(_consts[6]))) = 0
U:
	H = g + 4
	if H != 0 {
		g = H
		goto T
	}
S:
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = t
	if t&4294967167 != 67 {
		goto V
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dE
n:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aH
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = u
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aI
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dI
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = u
	Fn10143(m, l0, 5, a+960)
	b = m.M
	goto N
E:
	db = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dc
	Fn9072(m, a+1424, a+96)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto F
G:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dl
	Fn9072(m, a+1424, a+48)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto H
L:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dr
	Fn9072(m, a+1424, a+32)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto M
Q:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dA
	Fn9072(m, a+1424, a+16)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto R
V:
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a))) = dG
	Fn9072(m, a+1424, a)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a2, b, a3, a4, a5, J, d, k, a6, l, x, a7, K, L, N, a8 int32
	var O, a9, i, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, P, n, bk int32
	var o, y, bl, Q, R, S, bm, bn, T, bo, bp, bq, br, bs, U, z int32
	var e, V, bt, bu, W, bv, A, bw, bx, by, X, Y, bz, bA, bB, j int32
	var f, bC, bD, bE, bF, bG, bH, bI, Z, p, bJ, q, B, bK, aa, ab int32
	var ac, bL, ad, ae, bM, bN, bO, af, r, bP, s, C, bQ, ag, ah, ai int32
	var bR, aj, bS, bT, bU, bV, ak, t, bW, u, D, bX, al, am, an, bY int32
	var bZ, ao, b0, b1 int32
	var c, b2, b3, b4, b5, b6, v, b7, b8, ap, b9, ca, cb, cc, cd, aq int64
	var ar, ce, cf, cg, ch, ci, cj, ck, cl, cm, E, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, as, cB, cC, cD, cE, F, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, at, au, av, cR, cS int64
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aw, ax, ay, c4, c5 int64
	var az, aA, g, c6, c7, h, aB, aC, c8, c9, da, db, dc, aD, aE, dd int64
	var aF, de, w, aG, df, dg, dh, di, dj, dk, G, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, aH, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, aI int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var H, aJ, aK, dU, dV, dW, dX, dY, dZ, d0, aL, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, aM, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, aN, el, aO, aP, aQ, aR, I, aS, em, en, eo, aT, ep, aU, aV float64
	var eq, er, aW, aX, aY, aZ, es, et, eu, ev, ew, a0, a1, ex, ey, ez float64
	a2 = m.G0
	b = a2 - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+1280)) < 131073 {
		goto n
	}
	Fn8678(m, b+1280)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if a5 != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
A:
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto B
	}
	k = J
C:
	if k == 0 {
		l = J
		goto D
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = a6
D:
	if l == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(x)>>16) != l {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	K = d + a7
	L = x & 65535
	N = L << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	O = K + N + x&65528 + 8
	v = b3
E:
	aN = *(*float64)(unsafe.Add(a, uint32(O)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = v
	if v == 0 {
		goto p
	}
	if v != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto p
	}
F:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b8
	Fn10157(m, b+1232, b+896, 263464, 3571584)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	i = d + l1
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	el = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = el
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ap
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
	Fn10157(m, b+1216, b+880, 376, 3571656)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	Fn8763(m, b+992, b+864)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	ar = 4688797105345527808
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	ce = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	Fn9218(m, b+1200, b+848, b+832, b+816)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cm
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = E
	if 1 < uint64(E+-1) {
		goto G
	}
	aO = *(*float64)(unsafe.Add(a, uint32(l5)))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != 1 {
		goto e
	}
q:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	Fn9933(m, l0, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(as+-1) {
		goto H
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto r
	}
c:
	m.G0 = b + 3344
	return
a:
	return
B:
	k = base.I32_trunc_sat_f64_u(ek)
	goto C
o:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b5
	Fn9162(m, b+3328, b+912, 245536, 3571512)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	O = b + 3328
	v = b6
	goto E
f:
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c3
	Fn10157(m, b+3328, b+512, 143416, 3571944)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ax
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aT
	ay = ax & 4294967295
	if ay == 72 {
		goto I
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c5
	Fn9115(m, b+3328, b+496)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = az
	Fn10116(m, b+480)
	a = m.M
I:
	U = base.I32_trunc_sat_f64_u(aT)
	z = d + U
	e = 0
b:
	if ay != 72 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V <= e {
		goto g
	}
	if uint32(V) <= uint32(e) {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bt) <= uint32(e) {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+bu+e<<3)))
	if g == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(g) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = g
i:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aE
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dd
	if base.I32_wrap_i64(aE) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(U)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aF
	de = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = de
	Fn9424(m, b+1168, b+416, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
L:
	j = b + 1168
	f = e + 1
j:
	w = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = w
	aG = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = w
	if w == 0 {
		goto s
	}
	if w != 7 {
		goto M
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(er) == 0 {
		goto s
	}
M:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dg
	Fn10157(m, b+3328, b+400, 111736, 3572016)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	Fn10157(m, b+1152, b+384, 127168, 3572088)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = G
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dl
	if 1 < uint64(G+-1) {
		goto N
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		e = f
		goto b
	}
O:
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dp
	bF = Fn10129(m, b+352, 123776, 3)
	a = m.M
	if bF != 0 {
		goto d
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dr
	bG = Fn10129(m, b+336, 124288, 3)
	a = m.M
	if bG != 0 {
		goto d
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	Fn10157(m, b+1136, b+320, 127912, 3572160)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(aH+-1) {
		goto P
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto d
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dO
	af = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto Q
	}
	r = af
R:
	if r == 0 {
		s = af
		goto S
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = bP
S:
	if s == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+3574032+s<<2&28)))
	if int32(uint32(C)>>16) != s {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	ag = d + bQ
	ah = C & 65535
	ai = ah << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	aj = ag + ai + C&65528 + 8
	H = dQ
T:
	ew = *(*float64)(unsafe.Add(a, uint32(aj)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	aJ = 4687650727034617856
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dV
	Fn9870(m, b+1072, b+176, b+160, b+144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d0
	Fn2074(m, b+3328, bT, b+128, b+112)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(aL+-1) {
		goto U
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		e = f
		goto b
	}
v:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d4
	ak = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto V
	}
	t = ak
W:
	if t == 0 {
		u = ak
		goto X
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = bW
X:
	if u == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+3574104+u<<2&28)))
	if int32(uint32(D)>>16) != u {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	al = d + bX
	am = D & 65535
	an = am << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d6
	ey = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = ey
x:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = d + bZ
	ez = *(*float64)(unsafe.Add(a, uint32(ao)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ez
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+1232)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	Fn10157(m, b+1008, b+64, 243152, 3574176)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ee
	Fn9876(m, b+3328, b+48, b+32, b+16, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	e = f
	goto b
p:
	Fn10017(m, 42, 96968)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cq
	goto q
G:
	if E == 0 {
		goto e
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = co
	bd = Fn10003(m, b+800)
	a = m.M
	if bd != 0 {
		goto q
	}
	goto e
r:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cE
	Fn10157(m, b+3328, b+688, 135424, 3571728)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	F = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = I
	if 1 < uint64(F+-1) {
		goto Y
	}
	aS = float64(0)
	if base.F64_gt(I, aS)|base.F64_lt(I, aS) != 1 {
		goto k
	}
	goto f
H:
	if as == 0 {
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cC
	bf = Fn10003(m, b+704)
	a = m.M
	if bf == 0 {
		goto c
	}
	goto r
k:
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cI
	bi = Fn10129(m, b+656, 143552, 5)
	a = m.M
	if bi != 0 {
		goto Z
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	bj = Fn10129(m, b+640, 143568, 11)
	a = m.M
	if bj == 0 {
		goto f
	}
Z:
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cM
	P = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cN == 7 {
		goto aa
	}
	n = P
ab:
	if n == 0 {
		o = P
		goto ac
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bk
ac:
	if o == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(y)>>16) != o {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	Q = d + bl
	R = y & 65535
	S = R << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cO
	en = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = en
ad:
	at = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = at
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	T = d + bn
	av = int64(*(*uint8)(unsafe.Add(a, uint32(T)+1232)))
	eo = *(*float64)(unsafe.Add(a, uint32(T)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	Fn10157(m, b+1136, b+608, 303272, 3571872)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c1
	Fn9933(m, b+3328, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
Y:
	if F == 0 {
		goto k
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	bh = Fn10003(m, b+672)
	a = m.M
	if bh != 0 {
		goto f
	}
	goto k
aa:
	n = base.I32_trunc_sat_f64_u(em)
	goto ab
y:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cQ
	Fn9162(m, b+3328, b+624, 266560, 3571800)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ad
h:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aD
	goto i
g:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if da != 0 {
		goto ae
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(eq) == 0 {
		goto c
	}
ae:
	Fn10117(m)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	Fn9116(m, b+3328, b+432)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
J:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	Fn9207(m, b+1104, b+464)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	A = d + base.I32_trunc_sat_f64_u(ep)
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bw) < 3 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bx) <= 2 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+by)+16))
	if h == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(h) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
m:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(aC+-1) {
		goto ag
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		j = b + 1104
		f = e
		goto j
	}
	goto g
K:
	if g&4398046511104 != 0 {
		W = b + 3328
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto i
l:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aB
	goto m
af:
	if h&4398046511104 != 0 {
		X = b + 944
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto m
ag:
	Y = b + 1104
	if aC == 0 {
		j = Y
		f = e
		goto j
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	bz = Fn10003(m, b+448)
	a = m.M
	if bz == 0 {
		j = Y
		f = e
		goto j
	}
	goto g
s:
	Fn10017(m, 42, 96968)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if G == 0 {
		e = f
		goto b
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dn
	bE = Fn10003(m, b+368)
	a = m.M
	if bE == 0 {
		e = f
		goto b
	}
	goto O
d:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dx
	Z = 0
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto ah
	}
	p = Z
ai:
	if p == 0 {
		q = Z
		goto aj
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bJ
aj:
	if q == 0 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+3572232+q<<2&28)))
	if int32(uint32(B)>>16) != q {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	aa = d + bK
	ab = B & 65535
	ac = ab << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dz
	et = *(*float64)(unsafe.Add(a, uint32(aa+ac+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = et
ak:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dD
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = d + ad
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+1232)))
	eu = *(*float64)(unsafe.Add(a, uint32(ae)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aI
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dE
	Fn10157(m, b+1056, b+272, 301992, 3572304)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dI = *(*int64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dH
	Fn9876(m, b+3328, b+256, b+240, b+224, b+208)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = f
	goto b
P:
	if aH == 0 {
		goto t
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dv
	bI = Fn10003(m, b+304)
	a = m.M
	if bI == 0 {
		goto t
	}
	goto d
ah:
	p = base.I32_trunc_sat_f64_u(es)
	goto ai
z:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dB
	Fn9162(m, b+3328, b+288, 245448, 3572232)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto ak
Q:
	r = base.I32_trunc_sat_f64_u(ev)
	goto R
u:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	Fn9162(m, b+3328, b+192, 245184, 3574032)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	aj = b + 3328
	H = dT
	goto T
U:
	if aL == 0 {
		goto v
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d2
	bV = Fn10003(m, b+96)
	a = m.M
	if bV != 0 {
		e = f
		goto b
	}
	goto v
V:
	t = base.I32_trunc_sat_f64_u(ex)
	goto W
w:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	Fn9162(m, b+3328, b+80, 245448, 3574104)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn2265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bg, b, bh, bi, T, c, e, bj, f, A, bk, U, V, W, bl, bm int32
	var X, g, bn, h, B, bo, Y, Z, aa, bp, bq, i, ab, br, bs, j int32
	var bt, k, C, bu, ac, ad, ae, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var af, l, bE, n, D, bF, ag, ah, ai, bG, bH, o, p, bI, aj, bJ int32
	var q, E, bK, ak, al, am, bL, bM, bN, bO, bP, bQ, bR, r, s, an int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, t, F, b0, ao, ap, aq, b1, b2 int32
	var b3, b4, ar, u, b5, v, G, b6, as, at, au, b7, b8, av, w, b9 int32
	var x, H, ca, aw, ax, ay, cb, cc, az, y, cd, z, I, ce, aA, aB int32
	var aC, cf, cg, ch int32
	var d, ci, cj, ck, cl, aD, aE, cm, cn, co, cp, cq, cr, aF, aG, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aH, cE, aI, aJ, cF int64
	var cG, cH, cI, aK, aL, cJ, cK, aM, cL, cM, aN, aO, cN, cO, aP, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, aQ, aR, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, J, K, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, aS, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, L, dG, dH, dI, aT, aU, dJ int64
	var dK, aV, dL, dM, dN, dO, dP, dQ, dR, N, O, aW, aX, dS, dT, aY int64
	var aZ, dU, dV, a0, dW, dX, dY, dZ, d0, d1, d2, d3, P, Q, a1, a2 int64
	var d4, d5, d6, d7, d8, d9, a3, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, R, S, a4, a5, en, eo, ep, eq int64
	var er, es, et, eu, ev, ew, a6, a7, a8, a9, ex, ey, ez, eA, eB, ba float64
	var bb, bc, bd, eC, be, bf, eD, eE, eF, eG, eH, eI float64
	bg = m.G0
	b = bg - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bh-(b+1328)) < 131073 {
		goto h
	}
	Fn8678(m, b+1328)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	d = 0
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
	T = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	er = *(*float64)(unsafe.Add(a, uint32(l1)))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ci == 7 {
		goto u
	}
	e = T
v:
	if e == 0 {
		f = T
		goto w
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bj
w:
	if f == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[9])))
	if int32(uint32(A)>>16) != f {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	U = c + bk
	V = A & 65535
	W = V << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cj
	es = *(*float64)(unsafe.Add(a, uint32(U+W+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = es
x:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	Fn10157(m, b+1280, b+928, 263400, 3140808)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cn
	X = 0
	et = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co == 7 {
		goto y
	}
	g = X
z:
	if g == 0 {
		h = X
		goto A
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bn
A:
	if h == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[10])))
	if int32(uint32(B)>>16) != h {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	Y = c + bo
	Z = B & 65535
	aa = Z << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cp
	eu = *(*float64)(unsafe.Add(a, uint32(Y+aa+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eu
B:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aF
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ct
	Fn9881(m, b+1264, b+896, b+880)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cv
	i = 0
	ab = Fn10106(m, i, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ab)
	br = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if br == i {
		goto C
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cz
	Fn9166(m, b+1248, b+864, 135176, b+848, 3140952, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cA == 7 {
		goto D
	}
	j = 0
E:
	if j == 0 {
		k = i
		goto F
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bt
F:
	if k == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(C)>>16) != k {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ac = c + bu
	ad = C & 65535
	ae = ad << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cB
	ew = *(*float64)(unsafe.Add(a, uint32(ac+ae+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ew
G:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cE
	if base.I32_wrap_i64(aH) == 0 {
		goto H
	}
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	Fn9166(m, b+1168, b+816, 263400, b+800, 3141096, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	aK = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aL
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aL
	Fn9906(m, b+1136, b+784, b+768)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(aM+-1) {
		goto I
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto b
	}
c:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cS
	Fn9907(m, b+1168, b+688)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 0
	ez = *(*float64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cZ == 7 {
		goto K
	}
	o = 0
L:
	p = c + o
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
d:
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c1
	aj = 0
	if o == aj {
		q = aj
		goto M
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	q = bJ
M:
	if q == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3141240+q<<2&28)))
	if int32(uint32(E)>>16) != q {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ak = c + bK
	al = E & 65535
	am = al << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c2
	eA = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eA
N:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c8
	Fn9870(m, b+1216, b+608, b+592, b+576)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	Fn10157(m, b+1296, b+560, 135176, 3141312)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bO != 72 {
		goto O
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(eB))+12))
	if bP == 0 {
		goto P
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dc
	Fn10157(m, b+1200, b+480, 111680, 3141384)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = di
	Fn9870(m, b+1168, b+464, b+448, b+432)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dk
Q:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dt
R:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dF
	Fn10157(m, b+1168, b+368, 6328, 3141456)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = L
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dG
	if 1 < uint64(L+-1) {
		goto S
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto m
	}
e:
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aT
	aU = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aU
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aT
	Fn9906(m, b+1056, b+336, b+320)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aV+-1) {
		goto T
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) != 1 {
		goto f
	}
n:
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	aZ = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aZ
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	Fn9906(m, b+1008, b+224, b+208)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(a0+-1) {
		goto U
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) != 1 {
		goto d
	}
V:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dZ
	ar = 0
	eD = *(*float64)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d0 == 7 {
		goto W
	}
	u = ar
X:
	if u == 0 {
		v = ar
		goto Y
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b5
Y:
	if v == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[13])))
	if int32(uint32(G)>>16) != v {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	as = c + b6
	at = G & 65535
	au = at << 3
	d1 = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d1
	eE = *(*float64)(unsafe.Add(a, uint32(as+au+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eE
Z:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = P
	a1 = 4631952216750555136
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a1
	Fn9870(m, b+1168, b+160, b+144, b+128)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	av = 0
	eF = *(*float64)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d6 == 7 {
		goto aa
	}
	w = av
ab:
	if w == 0 {
		x = av
		goto ac
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b9
ac:
	if x == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[14])))
	if int32(uint32(H)>>16) != x {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aw = c + ca
	ax = H & 65535
	ay = ax << 3
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d7
	eG = *(*float64)(unsafe.Add(a, uint32(aw+ay+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eG
ad:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a3
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ea
	if base.I32_wrap_i64(a3) == 0 {
		goto ae
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ee
	Fn9166(m, b+1168, b+96, 263400, b+80, 3141744, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ei
	az = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l1)))
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ej == 7 {
		goto af
	}
	y = az
ag:
	if y == 0 {
		z = az
		goto ah
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cd
ah:
	if z == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[15])))
	if int32(uint32(I)>>16) != z {
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aA = c + ce
	aB = I & 65535
	aC = aB << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ek
	eI = *(*float64)(unsafe.Add(a, uint32(aA+aC+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eI
r:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	a4 = 4681831561744613376
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(b))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		m.G0 = b + 3376
		return
	}
a:
	return
u:
	e = base.I32_trunc_sat_f64_u(er)
	goto v
i:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cl
	Fn9162(m, b+1168, b+944, 245536, 3140736)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto x
y:
	g = base.I32_trunc_sat_f64_u(et)
	goto z
j:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cr
	Fn9162(m, b+1168, b+912, 244960, 3140880)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto B
g:
	af = 0
	ex = *(*float64)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cT == 7 {
		goto ai
	}
	l = af
aj:
	if l == 0 {
		n = af
		goto ak
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bE
ak:
	if n == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[16])))
	if int32(uint32(D)>>16) != n {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ag = c + bF
	ah = D & 65535
	ai = ah << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cU
	ey = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = ey
al:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aQ
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cY
	Fn9881(m, b+1168, b+656, b+640)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto J
H:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	j = base.I32_trunc_sat_f64_u(ev)
	goto E
k:
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cD
	Fn9162(m, b+1168, b+832, 245536, 3141024)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto G
b:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aN
	aO = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aO
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aN
	Fn9906(m, b+1104, b+736, b+720)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aP+-1) {
		goto am
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto c
	}
	goto g
I:
	if aM == 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cM
	by = Fn10003(m, b+752)
	a = m.M
	if by != 0 {
		goto c
	}
	goto b
am:
	if aP == 0 {
		goto g
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cQ
	bA = Fn10003(m, b+704)
	a = m.M
	if bA == 0 {
		goto g
	}
	goto c
ai:
	l = base.I32_trunc_sat_f64_u(ex)
	goto aj
s:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cW
	Fn9162(m, b+1168, b+672, 227976, 3141168)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto al
K:
	o = base.I32_trunc_sat_f64_u(ez)
	goto L
l:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c4
	Fn9162(m, b+1168, b+624, 278312, 3141240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto N
O:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dv
	Fn10157(m, b+1184, b+544, 111680, 6201024)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	Fn9870(m, b+1168, b+528, b+512, b+496)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dD
	goto R
P:
	r = Fn10049(m, bI, 72)
	a = m.M
	s = c + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dm
	Fn10109(m, r, an, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(r)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dp
	Fn9301(m, b+1168, b+400, b+384)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dr
	goto Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = 4607182418800017408
	goto e
S:
	if L == 0 {
		goto e
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dI
	bW = Fn10003(m, b+352)
	a = m.M
	if bW == 0 {
		goto e
	}
	goto m
f:
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dO
	if o != 0 {
		goto an
	}
	t = 0
ao:
	if t == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3141528+t<<2&28)))
	if int32(uint32(F)>>16) != t {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ao = c + b0
	ap = F & 65535
	aq = ap << 3
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dP
	eC = *(*float64)(unsafe.Add(a, uint32(ao+aq+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eC
ap:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = N
	aW = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aW
	Fn9870(m, b+1168, b+272, b+256, b+240)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto n
T:
	if aV == 0 {
		goto f
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dM
	bY = Fn10003(m, b+304)
	a = m.M
	if bY != 0 {
		goto n
	}
	goto f
an:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	t = bZ
	goto ao
t:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dR
	Fn9162(m, b+1168, b+288, 268080, 3141528)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ap
U:
	if a0 == 0 {
		goto d
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dX
	b4 = Fn10003(m, b+192)
	a = m.M
	if b4 == 0 {
		goto d
	}
	goto V
W:
	u = base.I32_trunc_sat_f64_u(eD)
	goto X
o:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d3
	Fn9162(m, b+1168, b+176, 268080, 3141600)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto Z
aa:
	w = base.I32_trunc_sat_f64_u(eF)
	goto ab
p:
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	Fn9162(m, b+1168, b+112, 245536, 3141672)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ad
ae:
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	y = base.I32_trunc_sat_f64_u(eH)
	goto ag
q:
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = em
	Fn9162(m, b+1168, b+64, 245008, 3141816)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, bG, bH, ag, c, g, bI, h, G, bJ, ah, ai, aj, bK, bL int32
	var ak, i, bM, j, H, bN, al, am, an, bO, bP, k, bQ, bR, ao, l int32
	var bS, n, I, bT, ap, aq, ar, bU, bV, bW, as, o, bX, p, J, bY int32
	var at, au, av, bZ, aw, b0, b1, ax, q, b2, r, K, b3, ay, az, aA int32
	var b4, b5, b6, aB, s, b7, t, L, b8, aC, aD, aE, b9, ca, cb, aF int32
	var aG, aH, aI, u, cc, v, N, cd, aJ, aK, aL, ce, cf, cg, ch, aM int32
	var w, ci, x, O, cj, aN, aO, aP, ck, cl, cm, cn, aQ, y, co, z int32
	var P, cp, aR, aS, aT, cq, cr, f, aU, A, cs, B, Q, ct, aV, aW int32
	var aX, cu, cv, cw, aY, C, cx, D, R, cy, aZ, a0, a1, cz, a2, cA int32
	var cB, cC, a3, E, cD, F, S, cE, a4, a5, a6, cF, cG, cH, cI int32
	var d, cJ, cK, cL, cM, cN, cO, T, U, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, V, W, cX, cY, a7, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, X, Y, a8, a9, de, df, ba, dg, dh, di, dj int64
	var dk, dl, dm, dn, do, bb, bc, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, bd, be, bf, dC, dD, dE, dF, dG, dH, Z, dI, bg int64
	var dJ, dK, bh, dL, dM, dN, dO, dP, dQ, bi, bj, dR, dS, bk, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int64
	var bl, bm, aa, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, ab int64
	var bn, bo, bp, bq, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, ac, ad, br, bs, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, bt, bu, eL, eM, eN, eO, eP, bv, bw float64
	var eQ, eR, eS, e, bx, ae, by, bz, af, bA, eT, eU, bB, bC, eV, eW float64
	var eX, eY, bD, bE, eZ, e0, e1, e2 float64
	bF = m.G0
	b = bF - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bG-(b+1088)) < 131073 {
		goto g
	}
	Fn8678(m, b+1088)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cK
	ag = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	eE = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto y
	}
	g = ag
z:
	if g == 0 {
		h = ag
		goto A
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bI
A:
	if h == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[17])))
	if int32(uint32(G)>>16) != h {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ah = c + bJ
	ai = G & 65535
	aj = ai << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cM
	eF = *(*float64)(unsafe.Add(a, uint32(ah+aj+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eF
B:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = U
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	Fn9870(m, b+1072, b+800, b+784, b+768)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ak = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto C
	}
	i = ak
D:
	if i == 0 {
		j = ak
		goto E
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bM
E:
	if j == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[18])))
	if int32(uint32(H)>>16) != j {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	al = c + bN
	am = H & 65535
	an = am << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cU
	eH = *(*float64)(unsafe.Add(a, uint32(al+an+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eH
F:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	Fn10157(m, b+1024, b+736, 267384, 3362208)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cY
	k = c + l1
	eI = *(*float64)(unsafe.Add(a, uint32(k)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eI
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a7
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cZ
	Fn10157(m, b+976, b+720, 234032, 3362280)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c7
	Fn9876(m, b+3168, b+704, b+688, b+672, b+656)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c9
	ao = 0
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if da == 7 {
		goto G
	}
	l = ao
H:
	if l == 0 {
		n = ao
		goto I
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bS
I:
	if n == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(I)>>16) != n {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ap = c + bT
	aq = I & 65535
	ar = aq << 3
	db = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = db
	eK = *(*float64)(unsafe.Add(a, uint32(ap+ar+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eK
J:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = X
	a8 = 4632937379169042432
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = de
	Fn9870(m, b+928, b+624, b+608, b+592)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ba+-1) {
		goto K
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto k
	}
b:
	ax = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy == 7 {
		goto L
	}
	q = ax
M:
	if q == 0 {
		r = ax
		goto N
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = b2
N:
	if r == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[20])))
	if int32(uint32(K)>>16) != r {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ay = c + b3
	az = K & 65535
	aA = az << 3
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dz
	eP = *(*float64)(unsafe.Add(a, uint32(ay+aA+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eP
O:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	Fn10157(m, b+1040, b+448, 261424, 3362640)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(bf+-1) {
		goto P
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto c
	}
d:
	aU = 0
	eX = *(*float64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d7 == 7 {
		goto Q
	}
	A = aU
R:
	if A == 0 {
		B = aU
		goto S
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cs
S:
	if B == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[21])))
	if int32(uint32(Q)>>16) != B {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aV = c + ct
	aW = Q & 65535
	aX = aW << 3
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d8
	eY = *(*float64)(unsafe.Add(a, uint32(aV+aX+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eY
T:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+3168, b+208, 263552, 3363072)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eb
	if 1 < uint64(aa+-1) {
		goto U
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto e
	}
n:
	a3 = 0
	e1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ew == 7 {
		goto V
	}
	E = a3
W:
	if E == 0 {
		F = a3
		goto X
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = cD
X:
	if F == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[22])))
	if int32(uint32(S)>>16) != F {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a4 = c + cE
	a5 = S & 65535
	a6 = a5 << 3
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ex
	e2 = *(*float64)(unsafe.Add(a, uint32(a4+a6+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = e2
p:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ad
	br = 4681471471686516736
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eD
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		m.G0 = b + 3184
		return
	}
a:
	return
y:
	g = base.I32_trunc_sat_f64_u(eE)
	goto z
h:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cO
	Fn9162(m, b+3168, b+816, 269176, 3362064)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto B
C:
	i = base.I32_trunc_sat_f64_u(eG)
	goto D
i:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	Fn9162(m, b+3168, b+752, 268152, 3362136)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto F
G:
	l = base.I32_trunc_sat_f64_u(eJ)
	goto H
j:
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dd
	Fn9162(m, b+3168, b+640, 264544, 3362352)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto J
k:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dj
	as = 0
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dk == 7 {
		goto Y
	}
	o = as
Z:
	if o == 0 {
		p = as
		goto aa
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bX
aa:
	if p == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[23])))
	if int32(uint32(J)>>16) != p {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	at = c + bY
	au = J & 65535
	av = au << 3
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	aw = at + av + J&65528 + 8
	bb = dl
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	eM = *(*float64)(unsafe.Add(a, uint32(aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(k)+144)))
	eN = *(*float64)(unsafe.Add(a, uint32(k)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bc
	dp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dp
	Fn10157(m, b+944, b+544, 236648, 3362496)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ds
	Fn9876(m, b+3168, b+528, b+512, b+496, b+480)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
K:
	if ba == 0 {
		goto b
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dh
	bW = Fn10003(m, b+576)
	a = m.M
	if bW == 0 {
		goto b
	}
	goto k
Y:
	o = base.I32_trunc_sat_f64_u(eL)
	goto Z
q:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dn
	Fn9162(m, b+3168, b+560, 245448, 3362424)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	aw = b + 3168
	bb = do
	goto ab
L:
	q = base.I32_trunc_sat_f64_u(eO)
	goto M
l:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dB
	Fn9162(m, b+3168, b+464, 268120, 3362568)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto O
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = 0
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dE == 7 {
		goto ae
	}
	s = aB
af:
	if s == 0 {
		t = aB
		goto ag
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b7
ag:
	if t == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[24])))
	if int32(uint32(L)>>16) != t {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aC = c + b8
	aD = L & 65535
	aE = aD << 3
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dF
	eR = *(*float64)(unsafe.Add(a, uint32(aC+aE+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eR
ah:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Z
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dI
	if base.I32_wrap_i64(Z) != 4 {
		goto ai
	}
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn9070(m, b+1008, 6, b+384, b+368)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	af = eS
aj:
	bA = float64(0)
	if base.F64_gt(af, bA)|base.F64_lt(af, bA) != 0 {
		goto d
	}
	aI = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto ak
	}
	u = aI
al:
	if u == 0 {
		v = aI
		goto am
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cc
am:
	if v == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[25])))
	if int32(uint32(N)>>16) != v {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aJ = c + cd
	aK = N & 65535
	aL = aK << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dO
	eU = *(*float64)(unsafe.Add(a, uint32(aJ+aL+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = eU
an:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dS
	Fn9881(m, b+880, b+336, b+320)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(bk+-1) {
		goto ao
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto t
	}
u:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cn == 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4607182418800017408
	aQ = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d0 == 7 {
		goto ap
	}
	y = aQ
aq:
	if y == 0 {
		z = aQ
		goto ar
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = co
ar:
	if z == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[26])))
	if int32(uint32(P)>>16) != z {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aR = c + cp
	aS = P & 65535
	aT = aS << 3
	*(*int64)(unsafe.Add(a, uint32(aR+aT+P&65528)+8)) = 4607182418800017408
	cq = 2
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))) = uint8(cq)
	f = b + 3152
f:
	d5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d6
	goto d
P:
	if bf == 0 {
		goto c
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dD
	b6 = Fn10003(m, b+432)
	a = m.M
	if b6 != 0 {
		goto d
	}
	goto c
ae:
	s = base.I32_trunc_sat_f64_u(eQ)
	goto af
r:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	Fn9162(m, b+3168, b+416, 244056, 3362712)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ah
ai:
	if Z == 1 {
		aF = b + 1024
		goto as
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dM
	Fn9067(m, b+3168, b+400)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aF = b + 3168
as:
	e = *(*float64)(unsafe.Add(a, uint32(aF)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	bz = base.F64_convert_i32_u(aH & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bz
	af = bz
	goto aj
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aG = 0
		goto av
	}
	bx = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bx)), e)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aw
	}
	by = ae
ax:
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(by))
av:
	aH = aG
	goto au
aw:
	by = base.F64_add(ae, bx)
	goto ax
ak:
	u = base.I32_trunc_sat_f64_u(eT)
	goto al
s:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dQ
	Fn9162(m, b+3168, b+352, 289952, 3362784)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto an
t:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ch == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4607182418800017408
	aM = 0
	eV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dV == 7 {
		goto az
	}
	w = aM
aA:
	if w == 0 {
		x = aM
		goto aB
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ci
aB:
	if x == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[27])))
	if int32(uint32(O)>>16) != x {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aN = c + cj
	aO = O & 65535
	aP = aO << 3
	*(*int64)(unsafe.Add(a, uint32(aN+aP+O&65528)+8)) = 4607182418800017408
	ck = 2
	*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))) = uint8(ck)
	f = b + 3136
	goto f
ao:
	if bk == 0 {
		goto u
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dU
	cg = Fn10003(m, b+304)
	a = m.M
	if cg == 0 {
		goto u
	}
	goto t
ay:
	Fn10017(m, 42, 96824)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	w = base.I32_trunc_sat_f64_u(eV)
	goto aA
w:
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
	Fn9166(m, b+3168, b+288, 262216, b+272, 3362856, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	f = b + 3136
	goto f
ap:
	y = base.I32_trunc_sat_f64_u(eW)
	goto aq
v:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d4
	Fn9166(m, b+3168, b+256, 262192, b+240, 3362928, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	f = b + 3152
	goto f
Q:
	A = base.I32_trunc_sat_f64_u(eX)
	goto R
m:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ea
	Fn9162(m, b+3168, b+224, 245536, 3363000)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto T
e:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eh
	aY = 0
	eZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ei == 7 {
		goto aC
	}
	C = aY
aD:
	if C == 0 {
		D = aY
		goto aE
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cx
aE:
	if D == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[28])))
	if int32(uint32(R)>>16) != D {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aZ = c + cy
	a0 = R & 65535
	a1 = a0 << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	a2 = aZ + a1 + R&65528 + 8
	ab = ej
aF:
	e0 = *(*float64)(unsafe.Add(a, uint32(a2)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ab
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bo
	bp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bp
	bq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	en = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eo
	Fn9876(m, b+3168, b+160, b+144, b+128, b+112)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = er
	cB = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if cB == 0 {
		goto ac
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ev
	Fn9166(m, b+960, b+96, 141216, b+80, 3363216, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto n
U:
	if aa == 0 {
		goto e
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ed
	cw = Fn10003(m, b+192)
	a = m.M
	if cw != 0 {
		goto n
	}
	goto e
aC:
	C = base.I32_trunc_sat_f64_u(eZ)
	goto aD
x:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = el
	Fn9162(m, b+3168, b+176, 290040, 3363144)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	a2 = b + 3168
	ab = em
	goto aF
V:
	E = base.I32_trunc_sat_f64_u(e1)
	goto W
o:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	Fn9162(m, b+3168, b+64, 245008, 3363288)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var aR, a, aS, aT, j, k, d, F, G, v, H, aU, aV, aW, l, aX int32
	var aY, aZ, a0, a1, I, a2, a3, J, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, n, o, K, bl, bm, bn, bo int32
	var L, N, bp, bq, br, O, w, bs, e, P, bt, bu, Q, bv, x, bw int32
	var bx, by, R, bz, bA, bB, i, bC, bD, bE, bF, bG, bH, bI, p, q int32
	var S, bJ, bK, bL, T, U, bM, bN int32
	var c, y, bO, bP, bQ, bR, bS, f, V, bT, bU, bV, bW, bX, bY, bZ int64
	var W, b0, b1, b2, b3, r, b4, b5, b6, b7, X, z, Y, Z, aa, ab int64
	var b8, b9, ca, cb, s, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, ac int64
	var cm, cn, ad, ae, A, B, co, cp, cq, cr, cs, ct, af, ag, ah, ai int64
	var cu, cv, cw, cx, cy, cz, t, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, aj, ak, al, am, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, an, c0, c1, c2, c3, c4, C, c5, c6, c7, c8 int64
	var ao, c9, da, ap, db, dc, dd, aq, de, df, dg, ar, as, dh, at, di int64
	var dj, au, av, g, dk, dl, dm, dn, h, aw, ax, do, dp, dq, dr, ds int64
	var ay, az, dt, aA, du, aB, dv, aC, dw, aD, aE, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, aF, dV, dW, dX, dY, dZ, aG, aH, d0, D, E, u, d1 int64
	var d2 int64
	var aI, aJ, d3, d4, aK, aL, d5, aM, aN, d6, aO, d7, d8, aP, aQ, d9 float64
	var ea, eb float64
	aR = m.G0
	a = aR - 3712
	m.G0 = a
	if 33030144 <= uint32(a+1664) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aS-(a+1664)) < 131073 {
		goto k
	}
	Fn8678(m, a+1664)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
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
	j = Fn10114(m, l1, 1)
	b = m.M
	k = 0
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	F = 2
	G = Fn10106(m, k, F)
	b = m.M
	v = d + G
	*(*int32)(unsafe.Add(b, uint32(v))) = k
	y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(G)
	H = Fn10106(m, k, F)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+H))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(H)
	bO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = y
	Fn2380(m, a+1616, a+1152, a+1136, a+1120)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, _consts[1]))
	aW = Fn10113(m, aV+3455, j)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(aW)
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = f
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = V
	l = d + j
	aX = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = f
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bZ
	Fn2381(m, a+1600, a+1104, aX, a+1088, a+1072, a+1056, a+1040, a+1024)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(W+-1) {
		goto u
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto l
	}
b:
	C = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if base.I32_wrap_i64(C) != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	bm = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(d5))))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(bm)
w:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if 1 < uint64(ao+-1) {
		goto x
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto m
	}
c:
	bL = *(*int32)(unsafe.Add(b, uint32(v)))
	if bL != 0 {
		goto y
	}
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(b, uint32(l0))) = aG
n:
	m.G0 = a + 3712
	return
a:
	return
l:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b3
	Fn10157(m, a+1552, a+992, 183584, 4040304)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = r
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = b4
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = r
	Fn2380(m, a+1360, a+976, a+960, a+944)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	X = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*uint8)(unsafe.Add(b, uint32(l)+16)) = uint8(X)
	*(*float64)(unsafe.Add(b, uint32(l)+8)) = d3
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto z
	}
	Fn10056(m, j)
	b = m.M
z:
	z = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if z == 0 {
		goto o
	}
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	I = base.I32_trunc_sat_f64_u(d4)
	if z != 7 {
		goto A
	}
	if I == 0 {
		goto o
	}
A:
	a2 = *(*int32)(unsafe.Add(b, _consts[1]))
	a3 = Fn10113(m, a2+3450, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(a3)
	J = base.I32_wrap_i64(z)
	if J == 81 {
		goto B
	}
	if J != 72 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(d+I)+12))
	if a4 == 0 {
		goto D
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Y
	Fn10157(m, a+1504, a+784, 129848, 4040376)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aa
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cb
	Fn9870(m, a+1536, a+768, a+752, a+736)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
E:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cj
p:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cJ
	bf = *(*int32)(unsafe.Add(b, uint32(v)+12))
	if bf == 0 {
		goto F
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ak
	al = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = al
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = am
	Fn9303(m, a+1360, a+608, a+592, -378767545)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cN
	Fn10157(m, a+1520, a+576, 127912, 4040520)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cT
	Fn9870(m, a+1568, a+560, a+544, a+528)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
u:
	if W == 0 {
		goto b
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b1
	aZ = Fn10003(m, a+1008)
	b = m.M
	if aZ == 0 {
		goto b
	}
	goto l
q:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cH
	goto p
d:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = t
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = t
	Fn9052(m, a+1360, a+832, a+816, a+800)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cF
	goto q
o:
	Fn10017(m, 42, 97192)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = af
	Fn10157(m, a+1472, a+672, 129848, 6227952)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ah
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cx
	Fn9870(m, a+1360, a+656, a+640, a+624)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cz
	goto p
B:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cl
	Fn8778(m, a+1312, a+928)
	b = m.M
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if 1 < uint64(ac+-1) {
		goto G
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto r
	}
	goto d
D:
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = s
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = s
	Fn8724(m, a+1360, a+720, a+704, a+688)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ch
	goto E
r:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ad
	Fn10157(m, a+1360, a+896, 129848, 4040448)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = A
	co = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cr
	Fn9870(m, a+1360, a+880, a+864, a+848)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ct
	goto q
G:
	if ac == 0 {
		goto d
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cn
	a8 = Fn10003(m, a+912)
	b = m.M
	if a8 == 0 {
		goto d
	}
	goto r
F:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cV
	Fn10157(m, a+1360, a+512, 127912, 4040592)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cX
	bk = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	n = Fn10049(m, bk, 72)
	b = m.M
	o = d + n
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = n + 16
	K = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = K
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cZ
	Fn10109(m, n, K, a+496)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = base.F64_convert_i32_u(n)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = an
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c2
	Fn9301(m, a+1360, a+480, a+464)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c4
	goto b
v:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c6
	Fn9872(m, a+1360, a+448)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c8
	goto w
m:
	if C == 0 {
		goto s
	}
	if C != 7 {
		goto H
	}
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto s
	}
H:
	L = 0
	N = Fn10106(m, L, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+N))) = L
	aO = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = aO
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ap
	db = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dd
	Fn9212(m, a+1360, a+416, a+400)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = aO
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aq
	de = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dg
	Fn9899(m, a+1360, a+384, a+368)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = as
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dh
	at = as & 4294967295
	if at == 72 {
		goto I
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dj
	Fn9115(m, a+1360, a+352)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = au
	Fn10116(m, a+336)
	b = m.M
I:
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	O = base.I32_trunc_sat_f64_u(d7)
	w = d + O
	bs = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	e = 0
t:
	if at != 72 {
		goto J
	}
	P = *(*int32)(unsafe.Add(b, uint32(w)))
	if P <= e {
		goto e
	}
	if uint32(P) <= uint32(e) {
		goto f
	}
	bt = *(*int32)(unsafe.Add(b, uint32(w)+8))
	if uint32(bt) <= uint32(e) {
		goto f
	}
	bu = *(*int32)(unsafe.Add(b, uint32(w)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+bu+e<<3)))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto K
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = g
g:
	az = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = az
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dt
	if base.I32_wrap_i64(az) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1216)) = base.F64_convert_i32_u(O)
	aA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aA
	du = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = du
	Fn9424(m, a+1488, a+272, e)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
L:
	i = e + 1
h:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dv
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aC
	ea = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	bC = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ea))+12))
	if bC == 0 {
		goto M
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aD
	Fn10157(m, a+1440, a+256, 111680, 4040664)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dy
	Fn10157(m, a+1424, a+240, 453800, 4040736)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dC
	Fn9881(m, a+1408, a+224, a+208)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dI
	Fn9870(m, a+1360, a+192, a+176, a+160)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dK
	e = i
	goto t
x:
	if ao == 0 {
		goto c
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = da
	bo = Fn10003(m, a+432)
	b = m.M
	if bo == 0 {
		goto c
	}
	goto m
s:
	Fn10017(m, 42, 97192)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ay
	goto g
e:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if dq != 0 {
		goto N
	}
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	if base.I32_trunc_sat_f64_u(d9) == 0 {
		goto c
	}
N:
	Fn10117(m)
	b = m.M
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ds
	Fn9116(m, a+1360, a+288)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
J:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dl
	Fn9207(m, a+1360, a+320)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dn
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	x = d + base.I32_trunc_sat_f64_u(d8)
	bw = *(*int32)(unsafe.Add(b, uint32(x)))
	if uint32(bw) < 3 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if uint32(bx) <= 2 {
		goto i
	}
	by = *(*int32)(unsafe.Add(b, uint32(x)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+by)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto O
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = h
j:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(ax+-1) {
		goto P
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		i = e
		goto h
	}
	goto e
K:
	if g&4398046511104 != 0 {
		Q = a + 1360
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
i:
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aw
	goto j
O:
	if h&4398046511104 != 0 {
		R = a + 1200
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
P:
	if ax == 0 {
		i = e
		goto h
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dp
	bz = Fn10003(m, a+304)
	b = m.M
	if bz == 0 {
		i = e
		goto h
	}
	goto e
M:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dM
	Fn10157(m, a+1456, a+144, 453800, 4040808)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dQ
	Fn9881(m, a+1360, a+128, a+112)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dS
	p = Fn10049(m, bs, 72)
	b = m.M
	q = d + p
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = p + 16
	S = 0
	*(*int32)(unsafe.Add(b, uint32(q))) = S
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dU
	Fn10109(m, p, S, a+96)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(q))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(p)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aF
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dX
	Fn9301(m, a+1360, a+80, a+64)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dZ
	e = i
	goto t
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 37
	T = *(*int32)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(T)
	U = d + T
	aH = int64(*(*uint8)(unsafe.Add(b, uint32(U)+64)))
	eb = *(*float64)(unsafe.Add(b, uint32(U)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aH
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d0
	Fn10157(m, a+1360, a+48, 453560, 4040880)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = E
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a))) = d2
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aV, a, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, d, e, a7 int32
	var p, a8, a9, ba, bb, bc, f, bd, q, be, bf, bg, bh, bi, bj, bk int32
	var bl, g, bm, bn, bo, bp, bq, br, h, bs, bt, r, bu, bv, bw, bx int32
	var by, i, bz, bA, s, bB, bC, bD, bE, bF, bG, bH, j, bI, t, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, u, bU int32
	var c, bV, bW, bX, bY, bZ, b0, v, w, b1, b2, x, y, z, A, b3 int64
	var b4, B, C, b5, b6, D, E, F, G, b7, b8, H, I, J, b9, ca int64
	var cb, cc, cd, K, ce, cf, cg, ch, ci, cj, ck, cl, cm, L, cn, co int64
	var cp, cq, N, O, cr, cs, ct, P, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, Q, cD, cE, cF, cG, R, cH, cI, cJ, cK, cL, cM, S, T, cN int64
	var cO, U, cP, cQ, cR, V, cS, cT, W, k, cU, X, cV, cW, cX, cY int64
	var Y, l, Z, aa, cZ, c0, ab, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var ac, da, db, dc, dd, de, df, ad, ae, dg, dh, af, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, ag, dr, ds, dt, du, dv, dw, ah, dx, dy, ai int64
	var aj, ak, dz, dA, al, am, dB, dC, dD, dE, dF, dG, dH, an, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, ao, dR, dS, ap, dT, dU, aq, ar, dV int64
	var dW, as, at, au, av, dX, dY, aw, dZ, d0, ax, d1, d2, ay, az, o int64
	var aA, aB, aC, n, d3, d4, d5 int64
	var d6, d7, aD, aE, d8, d9, aF, aG, aH, aI, ea, aJ, aK, eb, ec, aL float64
	var aM, ed, aN, aO, aP, aQ, ee, ef, aR, aS, aT, aU, eg float64
	aV = m.G0
	a = aV - 3760
	m.G0 = a
	if 33030144 <= uint32(a+1712) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aW-(a+1712)) < 131073 {
		goto h
	}
	Fn8678(m, a+1712)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	bV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bW
	Fn10157(m, a+1680, a+1168, 214592, 4039224)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bY
	Fn10157(m, a+1664, a+1152, 131160, 4039296)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = b0
	v = 4683747185878106112
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = w
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = w
	Fn9900(m, a+1648, a+1136, a+1120)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = x
	Fn10157(m, a+1648, a+1104, 317072, 4039368)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = z
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = b4
	Fn9881(m, a+1648, a+1088, a+1072)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = B
	C = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = C
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	b6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = C
	Fn9900(m, a+1632, a+1056, a+1040)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = D
	Fn10157(m, a+1632, a+1024, 317072, 4039440)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = F
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b8
	Fn9881(m, a+1632, a+1008, a+992)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = J
	Fn10157(m, a+1600, a+976, 104176, 4039512)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = cc
	Fn9120(m, a+1584, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	e = d + base.I32_trunc_sat_f64_u(d6)
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	*(*float64)(unsafe.Add(b, uint32(e)+24)) = d7
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(cd)
	a7 = 1
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(a7)
	p = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[29])))
	if p != 0 {
		goto t
	}
	a8 = Fn10115(m, 453752)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(a8)
	K = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = K
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cg
	Fn9394(m, a+1408, a+960, 2268456, a+944)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
u:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cm
	Fn9870(m, a+1392, a+928, a+912, a+896)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if 1 < uint64(L+-1) {
		goto v
	}
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto i
	}
j:
	N = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = N
	Fn10157(m, a+1552, a+864, 104176, 4039584)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cs
	d8 = *(*float64)(unsafe.Add(b, uint32(l2)))
	ct = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Fn9120(m, a+1520, 2)
	b = m.M
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	f = d + base.I32_trunc_sat_f64_u(d9)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(ct)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = d8
	bd = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(bd)
	q = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	if q != 0 {
		goto w
	}
	be = Fn10115(m, 453776)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(be)
	P = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = P
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cw
	Fn9394(m, a+1408, a+848, 2268528, a+832)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
x:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cC
	Fn9870(m, a+1360, a+816, a+800, a+784)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if 1 < uint64(Q+-1) {
		goto y
	}
	aF = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto k
	}
c:
	R = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(R+-1) {
		goto z
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto l
	}
m:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cW
	bp = Fn10129(m, a+592, 127520, 3)
	b = m.M
	if bp != 0 {
		goto n
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cY
	bq = Fn10129(m, a+576, 127512, 2)
	b = m.M
	if bq != 0 {
		goto n
	}
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(b, uint32(l0))) = Y
b:
	m.G0 = a + 3760
	return
a:
	return
t:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(p)
	goto u
i:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cq
	goto c
v:
	if L == 0 {
		goto j
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = co
	bb = Fn10003(m, a+880)
	b = m.M
	if bb == 0 {
		goto j
	}
	goto i
w:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(q)
	goto x
k:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cG
	goto c
y:
	if Q == 0 {
		goto c
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cE
	bh = Fn10003(m, a+768)
	b = m.M
	if bh == 0 {
		goto c
	}
	goto k
l:
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cK
	bj = Fn10129(m, a+736, 127520, 3)
	b = m.M
	if bj == 0 {
		goto A
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cM
	Fn10157(m, a+1408, a+720, 453800, 4039656)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = S
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cO
	Fn9881(m, l0, a+704, a+688)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
z:
	if R == 0 {
		goto m
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cI
	bi = Fn10003(m, a+752)
	b = m.M
	if bi == 0 {
		goto m
	}
	goto l
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(l1)
	g = d + l1
	U = int64(*(*uint8)(unsafe.Add(b, uint32(g)+80)))
	ea = *(*float64)(unsafe.Add(b, uint32(g)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = ea
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = U
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cR
	Fn9889(m, a+1344, a+672, a+656)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if 1 < uint64(V+-1) {
		goto B
	}
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto o
	}
p:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(l0))) = X
	goto b
o:
	W = int64(*(*uint8)(unsafe.Add(b, uint32(g)+32)))
	eb = *(*float64)(unsafe.Add(b, uint32(g)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = eb
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = k
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cU
	Fn9881(m, l0, a+624, a+608)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
B:
	if V == 0 {
		goto p
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cT
	bn = Fn10003(m, a+640)
	b = m.M
	if bn == 0 {
		goto p
	}
	goto o
n:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = l
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aa
	Fn10157(m, a+1408, a+560, 111176, 4039728)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c0
	Fn9120(m, a+1600, 2)
	b = m.M
	ec = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	h = d + base.I32_trunc_sat_f64_u(ec)
	bs = 195
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(bs)
	*(*int64)(unsafe.Add(b, uint32(h)+24)) = 4683252130767699968
	bt = 1
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(bt)
	r = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[31])))
	if r != 0 {
		goto C
	}
	bu = Fn10115(m, 453824)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(bu)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ab
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c3
	Fn9394(m, a+1408, a+544, 2268600, a+528)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
D:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c9
	Fn9870(m, a+1296, a+512, a+496, a+480)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if 1 < uint64(ac+-1) {
		goto E
	}
	aL = *(*float64)(unsafe.Add(b, uint32(a)+1296))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto q
	}
r:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ad
	Fn10157(m, a+1568, a+448, 111176, 4039800)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dh
	Fn9120(m, a+1536, 2)
	b = m.M
	ed = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	i = d + base.I32_trunc_sat_f64_u(ed)
	bz = 195
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(bz)
	*(*int64)(unsafe.Add(b, uint32(i)+24)) = 4683252130767699968
	bA = 1
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(bA)
	s = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[32])))
	if s != 0 {
		goto F
	}
	bB = Fn10115(m, 453848)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(bB)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = af
	di = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dk
	Fn9394(m, a+1408, a+432, 2268672, a+416)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
G:
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dq
	Fn9870(m, a+1264, a+400, a+384, a+368)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(ag+-1) {
		goto H
	}
	aN = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto s
	}
d:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if 1 < uint64(ah+-1) {
		goto I
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto e
	}
J:
	aj = 4684092157651320832
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ak
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ak
	Fn9900(m, a+1408, a+320, a+304)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = al
	Fn10157(m, a+1408, a+288, 104176, 4039872)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dE
	Fn9120(m, a+1408, 2)
	b = m.M
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dG
	ee = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	j = d + base.I32_trunc_sat_f64_u(ee)
	ef = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = ef
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(dH)
	bI = 1
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(bI)
	t = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[33])))
	if t != 0 {
		goto K
	}
	bJ = Fn10115(m, 453872)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(bJ)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = an
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dK
	Fn9394(m, a+1408, a+272, 2268744, a+256)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
L:
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = dQ
	Fn9870(m, a+1216, a+240, a+224, a+208)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	if 1 < uint64(ao+-1) {
		goto M
	}
	aR = *(*float64)(unsafe.Add(b, uint32(a)+1216))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto f
	}
N:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dU
	Fn10157(m, a+1408, a+176, 317072, 4039944)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aq
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dW
	Fn9881(m, a+1408, a+160, a+144)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = as
	Fn10157(m, a+1408, a+128, 105560, 4040016)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = au
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dY
	Fn9881(m, a+1200, a+112, a+96)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	if 1 < uint64(aw+-1) {
		goto O
	}
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto g
	}
P:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d2
	Fn10157(m, a+1408, a+64, 214592, 4040088)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ay
	Fn10157(m, a+1408, a+48, 3152, 4040160)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = o
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aA
	if o&4294967167 == 67 {
		goto Q
	}
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(b, uint32(l0))) = aB
	goto b
C:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(r)
	goto D
q:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = df
	goto d
E:
	if ac == 0 {
		goto r
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = db
	bx = Fn10003(m, a+464)
	b = m.M
	if bx == 0 {
		goto r
	}
	goto q
F:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(s)
	goto G
s:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dw
	goto d
H:
	if ag == 0 {
		goto d
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ds
	bE = Fn10003(m, a+352)
	b = m.M
	if bE == 0 {
		goto d
	}
	goto s
e:
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(b, uint32(l0))) = ai
	goto b
I:
	if ah == 0 {
		goto e
	}
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dy
	bF = Fn10003(m, a+336)
	b = m.M
	if bF != 0 {
		goto J
	}
	goto e
K:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(t)
	goto L
f:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(b, uint32(l0))) = ap
	goto b
M:
	if ao == 0 {
		goto f
	}
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dS
	bM = Fn10003(m, a+192)
	b = m.M
	if bM != 0 {
		goto N
	}
	goto f
g:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(b, uint32(l0))) = ax
	goto b
O:
	if aw == 0 {
		goto g
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d0
	bR = Fn10003(m, a+80)
	b = m.M
	if bR != 0 {
		goto P
	}
	goto g
Q:
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(l1)
	u = d + l1
	aC = int64(*(*uint8)(unsafe.Add(b, uint32(u)+96)))
	eg = *(*float64)(unsafe.Add(b, uint32(u)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = eg
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = n
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a))) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d5
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a0, b, a1, a2, N, c, l, a3, n, y, a4, O, P, Q, a5, a6 int32
	var R, o, a7, p, z, a8, S, T, U, a9, ba, bb, bc, V, j, bd int32
	var be, bf, bg, bh, bi, W, f, X, A, bj, bk, bl, Y, bm, bn, bo int32
	var bp, bq, br, bs, bt, Z, g, aa, B, bu, bv, bw, ab, bx, by, bz int32
	var bA, bB, bC, bD, bE, ac, ad, q, bF, r, C, bG, ae, af, ag, bH int32
	var bI, ah, s, bJ, t, D, bK, ai, aj, ak, bL, bM, al, u, bN, v int32
	var E, bO, am, an, ao, bP, bQ, bR, ap, k, bS, w, F, bT, aq, ar int32
	var as, at, bU, bV, bW int32
	var d, bX, bY, bZ, b0, au, av, b1, b2, b3, b4, b5, b6, b7, b8, G int64
	var H, b9, ca, cb, cc, aw, cd, ce, cf, cg, ax, ch, ci, cj, ck, cl int64
	var ay, cm, cn, az, co, cp, cq, cr, cs, ct, cu, cv, h, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aA, aB, aC int64
	var aD, aE, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, aF int64
	var aG, cZ, aH, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, i, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, aI int64
	var aJ, dr, aK, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var aL, dF, dG, aM, aN, dH, dI, aO, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var I, J, x, aP, dR, dS, dT, dU, dV, dW, dX, aQ, aR, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, K, L, d6, d7, d8, d9, ea, aS, eb, ec, ed int64
	var ee, ef, eg, aT int64
	var eh, ei, ej, ek, el, e, em, en, aU, aV, eo, ep, aW, aX, eq, er float64
	var aY, aZ, es, et, eu, ev, ew, ex, ey, ez float64
	_, _ = bd, be
	a0 = m.G0
	b = a0 - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+1248)) < 131073 {
		goto i
	}
	Fn8678(m, b+1248)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	N = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	eh = *(*float64)(unsafe.Add(a, uint32(l3)))
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bX == 7 {
		goto y
	}
	l = N
z:
	if l == 0 {
		n = N
		goto A
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a3
A:
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[34])))
	if int32(uint32(y)>>16) != n {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	O = c + a4
	P = y & 65535
	Q = P << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bY
	ei = *(*float64)(unsafe.Add(a, uint32(O+Q+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ei
B:
	au = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = au
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	Fn9881(m, b+1232, b+912, b+896)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b4
	R = 0
	ej = *(*float64)(unsafe.Add(a, uint32(l3)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b5 == 7 {
		goto C
	}
	o = R
D:
	if o == 0 {
		p = R
		goto E
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a7
E:
	if p == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[35])))
	if int32(uint32(z)>>16) != p {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	S = c + a8
	T = z & 65535
	U = T << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b6
	ek = *(*float64)(unsafe.Add(a, uint32(S+U+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ek
F:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = H
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cc
	Fn9870(m, b+1200, b+864, b+848, b+832)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aw != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	el = *(*float64)(unsafe.Add(a, uint32(l4)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(el))))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(bb)
H:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cg
	V = c + l1
	j = base.I32_wrap_i64(aw)
	bd = base.B2i32(j != 72)
	be = base.B2i32(j&-129 != 67)
	e = float64(0)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = e
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ax
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if ch != ax {
		goto J
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_lt(e, em) != 0 {
		goto l
	}
K:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d1
	al = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l3)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d2 == 7 {
		goto L
	}
	u = al
M:
	if u == 0 {
		v = al
		goto N
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bN
N:
	if v == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[36])))
	if int32(uint32(E)>>16) != v {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	am = c + bO
	an = E & 65535
	ao = an << 3
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d3
	ex = *(*float64)(unsafe.Add(a, uint32(am+ao+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ex
O:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = L
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d9
	Fn9870(m, b+3296, b+752, b+736, b+720)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR == 0 {
		goto P
	}
	ap = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l3)))
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ea == 7 {
		goto Q
	}
	k = ap
R:
	if k == 0 {
		w = ap
		goto S
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	w = bS
S:
	if w == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[37])))
	if int32(uint32(F)>>16) != w {
		goto n
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	bT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aq = c + bT
	ar = F & 65535
	as = 3
	at = ar << (uint(as) % 32)
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(aq+at+F&65528)+8)) = ez
	*(*uint8)(unsafe.Add(a, uint32(aq+ar+at&524224))) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < uint32(as) {
		goto o
	}
	Fn10056(m, k)
	a = m.M
o:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto T
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eg
U:
	m.G0 = b + 3312
	return
a:
	return
y:
	l = base.I32_trunc_sat_f64_u(eh)
	goto z
j:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b0
	Fn9162(m, b+3296, b+928, 444096, 3838056)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(ej)
	goto D
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b8
	Fn9162(m, b+3296, b+880, 444136, 3838128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto F
G:
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ce
	Fn9872(m, b+1216, b+816)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto H
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(l1)
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(V)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	en = *(*float64)(unsafe.Add(a, uint32(V)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = en
	if ay != 6 {
		goto V
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cn
	Fn8778(m, b+1008, b+560)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(az+-1) {
		goto W
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e
	if j != 72 {
		goto X
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto r
	}
	g = base.I32_trunc_sat_f64_u(e)
Y:
	if 2147483646 < uint32(g) {
		goto s
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto s
	}
	ep = *(*float64)(unsafe.Add(a, uint32(l4)))
	aa = base.I32_trunc_sat_f64_u(ep)
	B = c + aa
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bu) <= uint32(g) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bv) <= uint32(g) {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bw+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
e:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aJ
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dr
	if base.I32_wrap_i64(aJ) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(aa)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	ds = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ds
	Fn9424(m, b+1088, b+240, g)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
aa:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = du
f:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dx
	Fn9870(m, b+3296, b+224, b+208, b+192)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dC
ab:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dE
ac:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aL+-1) {
		goto ad
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) != 1 {
		goto g
	}
t:
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dM
	ad = 0
	es = *(*float64)(unsafe.Add(a, uint32(l3)))
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dN == 7 {
		goto ae
	}
	q = ad
af:
	if q == 0 {
		r = ad
		goto ag
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bF
ag:
	if r == 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+3838776+r<<2&28)))
	if int32(uint32(C)>>16) != r {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ae = c + bG
	af = C & 65535
	ag = af << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dO
	et = *(*float64)(unsafe.Add(a, uint32(ae+ag+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = et
ah:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	aP = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn9876(m, b+3296, b+96, b+80, b+64, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l3)))
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dU == 7 {
		goto ai
	}
	s = ah
aj:
	if s == 0 {
		t = ah
		goto ak
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bJ
ak:
	if t == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3838848+t<<2&28)))
	if int32(uint32(D)>>16) != t {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ai = c + bK
	aj = D & 65535
	ak = aj << 3
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = dV
	ev = *(*float64)(unsafe.Add(a, uint32(ai+ak+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ev
al:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dZ
	Fn9881(m, b+3296, b+16, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
am:
	e = base.F64_add(e, float64(1))
	goto I
J:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	bf = Fn10149(m, b+800, b+784)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != -1 {
		goto K
	}
	goto l
b:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c7
	Fn9876(m, b+1136, b+400, b+384, b+368, b+352)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto ab
c:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	if base.I32_wrap_i64(aG) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(X)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c0
	Fn9424(m, b+1040, b+416, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
an:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c2
	goto b
h:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aF
	goto c
V:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	Fn10157(m, b+3296, b+672, 96720, 6218952)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = e
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aC
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aE
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cP
	Fn9878(m, b+1024, b+656, b+640)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cV
	Fn9876(m, b+1168, b+624, b+608, b+592, b+576)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ac
p:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cr
	Fn10157(m, b+1120, b+528, 96720, 3838704)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = e
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cv
	if j != 72 {
		goto ao
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto w
	}
	f = base.I32_trunc_sat_f64_u(e)
ap:
	if 2147483646 < uint32(f) {
		goto x
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto x
	}
	eo = *(*float64)(unsafe.Add(a, uint32(l4)))
	X = base.I32_trunc_sat_f64_u(eo)
	A = c + X
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bj) <= uint32(f) {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bk) <= uint32(f) {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bl+f<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = h
	goto c
W:
	if az == 0 {
		goto q
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cp
	bh = Fn10003(m, b+544)
	a = m.M
	if bh == 0 {
		goto q
	}
	goto p
ao:
	if j&-129 != 67 {
		goto ar
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	Fn9060(m, b+3296, b+480, b+464)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
	goto b
w:
	if base.F64_gt(e, float64(0)) != 0 {
		goto as
	}
	W = 0
at:
	f = W
	goto ap
as:
	W = -1
	goto at
x:
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cz
	Fn9878(m, b+1056, b+448, b+432)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
aq:
	if h&4398046511104 != 0 {
		Y = b + 3296
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
ar:
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	Fn9878(m, b+3296, b+512, b+496)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	goto b
d:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aI
	goto e
X:
	if j&-129 != 67 {
		goto au
	}
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	Fn9060(m, b+3296, b+304, b+288)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dk
	goto f
r:
	if base.F64_gt(e, float64(0)) != 0 {
		goto av
	}
	Z = 0
aw:
	g = Z
	goto Y
av:
	Z = -1
	goto aw
s:
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = de
	Fn9878(m, b+1104, b+272, b+256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto f
Z:
	if i&4398046511104 != 0 {
		ab = b + 3296
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
au:
	dl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	Fn9878(m, b+3296, b+336, b+320)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dq
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if base.I32_wrap_i64(aM) != 4 {
		goto ax
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aN
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dI
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn9070(m, b+1184, 1, b+144, b+128)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aZ = eq
ay:
	if base.F64_lt(e, aZ) == 0 {
		goto am
	}
	goto t
ad:
	if aL == 0 {
		goto g
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dG
	bC = Fn10003(m, b+176)
	a = m.M
	if bC != 0 {
		goto t
	}
	goto g
ax:
	if aM == 1 {
		ac = b + 1152
		goto az
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	Fn9067(m, b+3296, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ac = b + 3296
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	er = *(*float64)(unsafe.Add(a, uint32(ac)))
	aY = base.F64_add(er, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = aY
	aZ = aY
	goto ay
ae:
	q = base.I32_trunc_sat_f64_u(es)
	goto af
u:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	Fn9162(m, b+3296, b+112, 444056, 3838776)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ah
ai:
	s = base.I32_trunc_sat_f64_u(eu)
	goto aj
v:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dX
	Fn9162(m, b+3296, b+32, 444040, 3838848)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto al
L:
	u = base.I32_trunc_sat_f64_u(ew)
	goto M
m:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d5
	Fn9162(m, b+3296, b+768, 444056, 3838920)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto O
P:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	k = base.I32_trunc_sat_f64_u(ey)
	goto R
n:
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ee
	Fn9166(m, b+3296, b+704, 444168, b+688, 3838992, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto o
T:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto U
}
func Fn5765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, b, aO, aP, d, F, e, f, G, H, I, J, j, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, K, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, L, k, bf, l, w, bg, N, O, P int32
	var bh, bi, bj, bk, bl, Q, R, S, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, T, n, bw, o, x, bx, U, V, W, by, bz, X, p, bA int32
	var q, y, bB, Y, Z, aa, bC, bD, bE, bF int32
	var c, ab, r, s, bG, g, ac, ad, ae, bH, z, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, af, ag, ah, ai, bS, bT, bU, bV, t, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aj, co, cp, cq, cr, cs int64
	var ct, ak, al, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, A, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, am, c1, c2, c3, c4, c5, c6, c7, c8, an, ao int64
	var c9, da, db, dc, ap, aq, dd, de, df, dg, ar, dh, di, dj, dk, as int64
	var at, B, dl, u, au, av, aw, dm, C, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, ax, ay, dz, dA, dB, dC, dD, dE, v, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, D, E, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, d2, az, aA, d3, d4, aB, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, aC int64
	var eh, h, ei, aD, aE, aF, ej, aG, aH, ek, el, aI, aJ, aK, i, em float64
	var en, eo, ep, aL, aM float64
	aN = m.G0
	b = aN - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+1520)) < 131073 {
		goto g
	}
	Fn8678(m, b+1520)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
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
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	F = 3
	e = Fn10114(m, l1, F)
	a = m.M
	f = d + e
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eh
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ab)
	if uint32(base.I32_wrap_i64(ab)) < uint32(F) {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = h
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto u
	}
	Fn10056(m, e)
	a = m.M
u:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = s
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bG
	if s == 0 {
		goto h
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	G = base.I32_trunc_sat_f64_u(ei)
	if s != 7 {
		goto v
	}
	if G == 0 {
		goto h
	}
v:
	H = 0
	I = Fn10106(m, H, 2)
	a = m.M
	J = d + I
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 72
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g
	aD = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aD
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = r + -1
	if 3 < uint64(ac) {
		goto c
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	ad = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ad) {
		goto x
	}
	ae = ad
y:
	z = ae
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = z
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bN
	Fn9927(m, b+1328, 2, j+7349, b+1072, aQ, b+1056, b+1040, 1, b+1272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bR
	Fn9212(m, b+1256, b+1024, b+1008)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = aD
	aT = Fn10113(m, j+8305, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aU == 0 {
		goto z
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = af
	Fn10157(m, b+1408, b+992, 97256, 6139680)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ah
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	Fn9870(m, b+1440, b+976, b+960, b+944)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
A:
	K = base.I32_wrap_i64(s)
	if K == 81 {
		goto B
	}
	if K != 72 {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+G)+12))
	if aY == 0 {
		goto D
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	Fn10157(m, b+1376, b+752, 97264, 6139752)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b8
	Fn9870(m, b+1256, b+736, b+720, b+704)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cd
E:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cl
j:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cQ
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = A
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto F
	}
	Fn10056(m, e)
	a = m.M
F:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	Fn10157(m, b+1488, b+592, 3152, 6139896)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cU
	Fn10157(m, b+1472, b+576, 139696, 6139968)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cW
	bb = Fn10129(m, b+560, 98904, 14)
	a = m.M
	if bb != 0 {
		goto G
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cY
	bc = Fn10129(m, b+544, 599464, 10)
	a = m.M
	if bc == 0 {
		goto H
	}
G:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c0
	Fn10157(m, b+1456, b+528, 594632, 6140040)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(am+-1) {
		goto I
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto k
	}
b:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dY
	X = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dZ == 7 {
		goto J
	}
	p = X
K:
	if p == 0 {
		q = X
		goto L
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = bA
L:
	if q == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[38])))
	if int32(uint32(y)>>16) != q {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	Y = d + bB
	Z = y & 65535
	aa = Z << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d0
	ep = *(*float64)(unsafe.Add(a, uint32(Y+aa+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = ep
M:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = az
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d4
	Fn5660(m, b+1088, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aB+-1) {
		goto N
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto d
	}
m:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = d8
O:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eg
	Fn9876(m, b+1256, b+128, b+112, b+96, b+80)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
n:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 3568
	return
a:
	return
o:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cP
	goto j
e:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cL
	Fn9179(m, b+1256, b+784, b+768)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cN
	goto o
h:
	Fn10017(m, 42, 97192)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto i
w:
	if base.F64_ge(h, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	bH = Fn9997(m, h)
	a = m.M
	z = bH
	goto i
x:
	ae = 9221120237041090560
	goto y
z:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = t
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	Fn8733(m, b+1256, b+928, b+912, b+896)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b1
	goto A
C:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	Fn10157(m, b+1360, b+656, 97264, 6326016)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cE
	Fn9870(m, b+1424, b+640, b+624, b+608)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto j
B:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cn
	Fn8778(m, b+1224, b+880)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	if 1 < uint64(aj+-1) {
		goto Q
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1224))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto p
	}
	goto e
D:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	Fn9192(m, b+1256, b+688, b+672)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cj
	goto E
p:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	Fn10157(m, b+1256, b+848, 97264, 6139824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ak
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	Fn9870(m, b+1256, b+832, b+816, b+800)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cz
	goto o
Q:
	if aj == 0 {
		goto e
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cp
	a2 = Fn10003(m, b+864)
	a = m.M
	if a2 == 0 {
		goto e
	}
	goto p
H:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dM
	T = 0
	em = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto R
	}
	n = T
S:
	if n == 0 {
		o = T
		goto T
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bw
T:
	if o == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != o {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	U = d + bx
	V = x & 65535
	W = V << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dO
	en = *(*float64)(unsafe.Add(a, uint32(U+W+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = en
U:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn9876(m, b+1256, b+48, b+32, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto n
k:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c4
	L = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l2)))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c5 == 7 {
		goto V
	}
	k = L
W:
	if k == 0 {
		l = L
		goto X
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = bf
X:
	if l == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[40])))
	if int32(uint32(w)>>16) != l {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	N = d + bg
	O = w & 65535
	P = O << 3
	c6 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c6
	el = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = el
Y:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = an
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	Fn10157(m, b+1392, b+480, 594632, 6140184)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	Fn10157(m, b+1256, b+464, 183536, 6140256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aq
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = df
	Fn9870(m, b+1208, b+448, b+432, b+416)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	if 1 < uint64(ar+-1) {
		goto Z
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1208))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto b
	}
aa:
	Q = 0
	R = Fn10106(m, Q, 2)
	a = m.M
	S = d + R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dk
	Fn10157(m, b+1256, b+384, 3152, 6140328)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = as
	Fn10157(m, b+1256, b+368, 459608, 6140400)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = B
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 72
	aK = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1192)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 4696579173769019392
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = u
	i = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	au = B + -1
	if 3 < uint64(au) {
		goto f
	}
	switch base.I32_wrap_i64(au) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ab
	}
	av = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(av) {
		goto ac
	}
	aw = av
ad:
	C = aw
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = C
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	Fn9927(m, b+1176, 2, j+7353, b+352, 0, b+336, b+320, 1, b+1120)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dw
	Fn9212(m, b+1256, b+304, b+288)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aK
	bq = Fn10113(m, j+8308, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bq)
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if br == 0 {
		goto ae
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dy
	Fn10157(m, b+1256, b+272, 167048, 6140616)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dC
	Fn9870(m, b+1256, b+256, b+240, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dE
af:
	Fn5766(m, b+1256, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto n
I:
	if am == 0 {
		goto b
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	be = Fn10003(m, b+512)
	a = m.M
	if be == 0 {
		goto b
	}
	goto k
V:
	k = base.I32_trunc_sat_f64_u(ek)
	goto W
r:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c8
	Fn9162(m, b+1256, b+496, 897472, 6140112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Y
Z:
	if ar == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = di
	bl = Fn10003(m, b+400)
	a = m.M
	if bl == 0 {
		goto b
	}
	goto aa
f:
	C = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto s
ab:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
ag:
	dm = Fn9997(m, i)
	a = m.M
	C = dm
	goto s
ac:
	aw = 9221120237041090560
	goto ad
ae:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	Fn9190(m, b+1256, b+208, b+192, b+176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dK
	goto af
R:
	n = base.I32_trunc_sat_f64_u(em)
	goto S
q:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	Fn9162(m, b+1256, b+64, 872088, 6142416)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto U
J:
	p = base.I32_trunc_sat_f64_u(eo)
	goto K
l:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	Fn9162(m, b+1256, b+160, 872088, 6141696)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto M
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 4694205465603604480
	goto O
N:
	if aB == 0 {
		goto m
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d6
	bE = Fn10003(m, b+144)
	a = m.M
	if bE == 0 {
		goto m
	}
	goto d
	goto d
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bu, b, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, l, s int32
	var bH, f, W, bI, bJ, bK, bL, bM, bN, X, bO, bP, c, e, bQ, t int32
	var G, bR, Y, Z, aa, ab, bS, bT, bU, u, H, bV, ac, ad, ae, af int32
	var bW, bX, bY, v, I, bZ, ag, ah, ai, aj, b0, w, ak, b1, x, J int32
	var b2, al, am, an, b3, b4, b5, b6, y, K, b7, ao, ap, aq, ar, b8 int32
	var b9, ca, z, L, cb, as, at, au, av, cc, aw, n, cd, A, N, ce int32
	var ax, ay, az, aA, cf, aB, o, cg, B, O, ch, aC, aD, aE, aF, ci int32
	var aG, p, cj, C, P, ck, aH, aI, aJ, aK, cl, cm, cn, co, D, Q int32
	var cp, aL, aM, aN, aO, cq, aP, q, cr, E, R, cs, aQ, aR, aS, aT int32
	var ct, aU, r, cu, F, S, cv, aV, aW, aX, aY, cw, cx, cy, cz, cA int32
	var d, aZ, cB, cC, a0, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, g, a1, c1 int64
	var c2, c3, c4, c5, a2, c6, c7, c8, c9, da, db, dc, dd, a3, a4, de int64
	var df, a5, dg, dh, di, dj, a6, a7, i, a8, a9, dk, dl, dm, dn, do int64
	var dp, ba, bb, j, bc, T, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA, dB, dC, bd, be, k, bf, U, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, V, dM, dN, dO, dP, dQ, dR, dS, dT, bg, dU, dV, dW, dX, dY int64
	var bh, dZ, d0, d1, d2, d3, bi, d4, d5, d6, d7, d8, d9, bj, bk, bl int64
	var ea, eb, ec, ed, ee, ef, eg, bm, eh, ei, ej, ek, el, bn, em, en int64
	var eo, ep, eq, er int64
	var bo, bp, es, h, bq, et, br, bs, eu, ev, ew, bt, ex, ey, ez, eA float64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ float64
	bu = m.G0
	b = bu - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bv-(b+1248)) < 131073 {
		goto c
	}
	Fn8678(m, b+1248)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aZ+-1) {
		goto F
	}
	bo = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 902440)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a0 == 0 {
		goto f
	}
	if a0 != 7 {
		goto G
	}
	es = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(es) == 0 {
		goto f
	}
G:
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	Fn10157(m, b+1216, b+792, 134064, 6185472)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cI
	Fn10157(m, b+1184, b+776, 704744, 6185544)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cM
	Fn10157(m, b+1152, b+760, 455032, 6185616)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	Fn10157(m, b+1120, b+744, 222304, 6185688)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	Fn10157(m, b+1088, b+728, 125304, 6185760)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cY
	Fn10157(m, b+1056, b+712, 704760, 6185832)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c0
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	bE = *(*int32)(unsafe.Add(a, _consts[41]))
	if bE != 0 {
		bq = float64(87944)
		goto H
	}
	bF = Fn9392(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bq = base.F64_convert_i32_u(bF)
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bq
	a1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	l = b + 976
	s = b + 696
	bH = m.G0
	f = bH - 48
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W == 6 {
		goto I
	}
	if W != 33 {
		goto J
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c3
	Fn8721(m, f+32, f+16)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = c5
	Fn8779(m, l, f)
	a = m.M
g:
	m.G0 = f + 48
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(a2+-1) {
		goto K
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if aZ == 0 {
		goto e
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	bx = Fn10003(m, b+808)
	a = m.M
	if bx == 0 {
		goto e
	}
	goto d
L:
	Fn10017(m, 42, 96824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	bI = *(*int32)(unsafe.Add(a, _consts[2]))
	et = *(*float64)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+base.I32_trunc_sat_f64_u(et))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[42]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(bK)>>4) & 1)
	goto g
J:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto g
h:
	Fn9120(m, b+1024, 4)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	Fn10157(m, b+1008, b+664, 376, 6185904)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dd
	Fn9306(m, b+3312, b+648, b+632)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = -2251799813685248
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	de = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	X = 0
	Fn9895(m, b+992, b+616, b+600, b+584, X, b+968)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if base.I32_wrap_i64(g) == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	bP = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 7 {
		goto M
	}
	e = bP
N:
	if e == 0 {
		t = X
		goto O
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	t = bQ
O:
	if t == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[43])))
	if int32(uint32(G)>>16) != t {
		goto j
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	bR = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	Y = c + bR
	Z = G & 65535
	aa = 3
	ab = Z << (uint(aa) % 32)
	eu = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(Y+ab+G&65528)+8)) = eu
	*(*uint8)(unsafe.Add(a, uint32(Y+Z+ab&524224))) = uint8(a5)
	if uint32(base.I32_wrap_i64(a5)) < uint32(aa) {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	a6 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a6
	a7 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a7
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
	Fn8869(m, b+1040, b+536, b+520, b+504)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	if e != 0 {
		goto P
	}
	u = 0
Q:
	if u == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[44])))
	if int32(uint32(H)>>16) != u {
		goto l
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	bV = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ac = c + bV
	ad = H & 65535
	ae = 3
	af = ad << (uint(ae) % 32)
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(ac+af+H&65528)+8)) = ev
	*(*uint8)(unsafe.Add(a, uint32(ac+ad+af&524224))) = uint8(a9)
	if uint32(base.I32_wrap_i64(a9)) < uint32(ae) {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dp
	ba = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ba
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	Fn9121(m, b+3312, b+456, b+440, b+424)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	if e != 0 {
		goto R
	}
	v = 0
S:
	if v == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[45])))
	if int32(uint32(I)>>16) != v {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ag = c + bZ
	ah = I & 65535
	ai = 3
	aj = ah << (uint(ai) % 32)
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(ag+aj+I&65528)+8)) = ew
	*(*uint8)(unsafe.Add(a, uint32(ag+ah+aj&524224))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(ai) {
		goto o
	}
	Fn10056(m, e)
	a = m.M
o:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dw
	w = 0
	ak = Fn10106(m, w, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ak))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	bt = base.F64_convert_i32_u(ak)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	if e == w {
		x = w
		goto T
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	x = b1
T:
	if x == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[46])))
	if int32(uint32(J)>>16) != x {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	al = c + b2
	am = J & 65535
	an = am << 3
	*(*float64)(unsafe.Add(a, uint32(al+an+J&65528)+8)) = bt
	b3 = 72
	*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))) = uint8(b3)
	Fn10056(m, e)
	a = m.M
U:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dC
	bd = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bd
	be = 6
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	Fn8869(m, b+3312, b+344, b+328, b+312)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	if e != 0 {
		goto V
	}
	y = 0
W:
	if y == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[47])))
	if int32(uint32(K)>>16) != y {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ao = c + b7
	ap = K & 65535
	aq = 3
	ar = ap << (uint(aq) % 32)
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(ao+ar+K&65528)+8)) = ex
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+ar&524224))) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < uint32(aq) {
		goto r
	}
	Fn10056(m, e)
	a = m.M
r:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dL
	Fn10157(m, b+3312, b+264, 268120, 6186336)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	if e != 0 {
		goto X
	}
	z = 0
Y:
	if z == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[48])))
	if int32(uint32(L)>>16) != z {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	as = c + cb
	at = L & 65535
	au = 3
	av = at << (uint(au) % 32)
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	*(*float64)(unsafe.Add(a, uint32(as+av+L&65528)+8)) = ey
	*(*uint8)(unsafe.Add(a, uint32(as+at+av&524224))) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < uint32(au) {
		goto t
	}
	Fn10056(m, e)
	a = m.M
t:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dS
	aw = 0
	ez = *(*float64)(unsafe.Add(a, uint32(l3)))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dT == 7 {
		goto Z
	}
	n = aw
aa:
	if n == 0 {
		A = aw
		goto ab
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	A = cd
ab:
	if A == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[49])))
	if int32(uint32(N)>>16) != A {
		goto u
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	ce = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	ax = c + ce
	ay = N & 65535
	az = 3
	aA = ay << (uint(az) % 32)
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(ax+aA+N&65528)+8)) = eA
	*(*uint8)(unsafe.Add(a, uint32(ax+ay+aA&524224))) = uint8(bg)
	if uint32(base.I32_wrap_i64(bg)) < uint32(az) {
		goto v
	}
	Fn10056(m, n)
	a = m.M
v:
	aB = 0
	eB = *(*float64)(unsafe.Add(a, uint32(l3)))
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dY == 7 {
		goto ac
	}
	o = aB
ad:
	if o == 0 {
		B = aB
		goto ae
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	B = cg
ae:
	if B == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[50])))
	if int32(uint32(O)>>16) != B {
		goto w
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	ch = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aC = c + ch
	aD = O & 65535
	aE = 3
	aF = aD << (uint(aE) % 32)
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(aC+aF+O&65528)+8)) = eC
	*(*uint8)(unsafe.Add(a, uint32(aC+aD+aF&524224))) = uint8(bh)
	if uint32(base.I32_wrap_i64(bh)) < uint32(aE) {
		goto x
	}
	Fn10056(m, o)
	a = m.M
x:
	aG = 0
	eD = *(*float64)(unsafe.Add(a, uint32(l3)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d3 == 7 {
		goto af
	}
	p = aG
ag:
	if p == 0 {
		C = aG
		goto ah
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	C = cj
ah:
	if C == 0 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[51])))
	if int32(uint32(P)>>16) != C {
		goto y
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	ck = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aH = c + ck
	aI = P & 65535
	aJ = 3
	aK = aI << (uint(aJ) % 32)
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(aH+aK+P&65528)+8)) = eE
	*(*uint8)(unsafe.Add(a, uint32(aH+aI+aK&524224))) = uint8(bi)
	if uint32(base.I32_wrap_i64(bi)) < uint32(aJ) {
		goto z
	}
	Fn10056(m, p)
	a = m.M
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d9
	Fn10157(m, b+3312, b+120, 149488, 6186696)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	Fn5840(m, b+1024, l1, b+104)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = h
	if e != 0 {
		goto ai
	}
	D = 0
aj:
	if D == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[52])))
	if int32(uint32(Q)>>16) != D {
		goto A
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	cp = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	aL = c + cp
	aM = Q & 65535
	aN = 3
	aO = aM << (uint(aN) % 32)
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(aL+aO+Q&65528)+8)) = eF
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aO&524224))) = uint8(bl)
	if uint32(base.I32_wrap_i64(bl)) < uint32(aN) {
		goto B
	}
	Fn10056(m, e)
	a = m.M
B:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ef
	aP = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l3)))
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eg == 7 {
		goto ak
	}
	q = aP
al:
	if q == 0 {
		E = aP
		goto am
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	E = cr
am:
	if E == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[53])))
	if int32(uint32(R)>>16) != E {
		goto C
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	cs = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aQ = c + cs
	aR = R & 65535
	aS = 3
	aT = aR << (uint(aS) % 32)
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(aQ+aT+R&65528)+8)) = eH
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aT&524224))) = uint8(bm)
	if uint32(base.I32_wrap_i64(bm)) < uint32(aS) {
		goto D
	}
	Fn10056(m, q)
	a = m.M
D:
	aU = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if el == 7 {
		goto an
	}
	r = aU
ao:
	if r == 0 {
		F = aU
		goto ap
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	F = cu
ap:
	if F == 0 {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[54])))
	if int32(uint32(S)>>16) != F {
		goto E
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	cv = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aV = c + cv
	aW = S & 65535
	aX = 3
	aY = aW << (uint(aX) % 32)
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(aV+aY+S&65528)+8)) = eJ
	*(*uint8)(unsafe.Add(a, uint32(aV+aW+aY&524224))) = uint8(bn)
	if uint32(base.I32_wrap_i64(bn)) < uint32(aX) {
		goto b
	}
	Fn10056(m, r)
	a = m.M
b:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = er
	m.G0 = b + 3328
	return
K:
	if a2 == 0 {
		goto i
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c7
	bL = Fn10003(m, b+680)
	a = m.M
	if bL == 0 {
		goto i
	}
	goto h
M:
	e = base.I32_trunc_sat_f64_u(h)
	goto N
j:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dj
	Fn9166(m, b+3312, b+568, 705696, b+552, 6185976, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto k
P:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	u = bU
	goto Q
l:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dn
	Fn9166(m, b+3312, b+488, 902168, b+472, 6186048, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto m
R:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	v = bY
	goto S
n:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = du
	Fn9166(m, b+3312, b+408, 471712, b+392, 6186120, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto o
p:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dA
	Fn9166(m, b+3312, b+376, 707520, b+360, 6186192, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto U
V:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	y = b6
	goto W
q:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	Fn9166(m, b+3312, b+296, 687072, b+280, 6186264, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto r
X:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	z = ca
	goto Y
s:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dQ
	Fn9166(m, b+3312, b+248, 268120, b+232, 6186408, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto t
Z:
	n = base.I32_trunc_sat_f64_u(ez)
	goto aa
u:
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	Fn9166(m, b+3312, b+216, 455032, b+200, 6186480, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto v
ac:
	o = base.I32_trunc_sat_f64_u(eB)
	goto ad
w:
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d2
	Fn9166(m, b+3312, b+184, 222304, b+168, 6186552, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto x
af:
	p = base.I32_trunc_sat_f64_u(eD)
	goto ag
y:
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d7
	Fn9166(m, b+3312, b+152, 125304, b+136, 6186624, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto z
ai:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	D = co
	goto aj
A:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	Fn9166(m, b+3312, b+88, 641680, b+72, 6186768, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto B
ak:
	q = base.I32_trunc_sat_f64_u(eG)
	goto al
C:
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	Fn9166(m, b+3312, b+56, 704744, b+40, 6186840, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto D
an:
	r = base.I32_trunc_sat_f64_u(eI)
	goto ao
E:
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ep
	Fn9166(m, b+3312, b+24, 704760, b+8, 6186912, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a5, b, a6, a7, J, d, l, a8, n, x, a9, K, L, N, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, O, o, bm, p, y, bn int32
	var P, Q, R, bo, bp, bq, S, q, br, r, z, bs, T, U, V, bt int32
	var W, A, bu, bv, bw, bx, by, B, s, k, bz, X, bA, bB, bC, bD int32
	var Y, g, bE, bF, bG, Z, bH, bI, bJ, bK, bL, bM, bN, aa, h, f int32
	var ab, C, bO, bP, bQ, bR, bS, bT, bU, ac, t, bV, u, D, bW, ad int32
	var ae, af, bX, bY, bZ, b0, b1, b2, ag, v, b3, w, E, b4, ah, ai int32
	var aj, b5, b6 int32
	var c, b7, b8, b9, ca, ak, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, F, cw, cx, cy, al int64
	var cz, cA, am, an, ao, ap, cB, cC, aq, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, G, H, cL, cM, cN, cO, ar, cP, cQ, cR, cS, cT, cU, I, cV int64
	var as, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, at, au, c6, c7, av int64
	var aw, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, i, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ax, ay int64
	var dA, az, dB, dC, dD, dE, dF, aA, aB, aC, dG, dH, aD, j, aE, aF int64
	var dI, aG, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aH, d8, d9, ea, eb int64
	var aI, aJ, ec, ed, ee, ef, aK, aL, aM, aN, eg, eh, aO, ei, ej, ek int64
	var el, em, en, aP, aQ, eo, ep, aR int64
	var eq, er, es, aS, aT, aU, aV, et, eu, aW, aX, ev, ew, aY, aZ, ex float64
	var a0, e, ey, ez, a1, a2, eA, eB, a3, a4, eC, eD float64
	_ = bz
	a5 = m.G0
	b = a5 - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a6-(b+1296)) < 131073 {
		goto m
	}
	Fn8678(m, b+1296)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
m:
	c = 0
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
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	eq = *(*float64)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 7 {
		goto D
	}
	l = J
E:
	if l == 0 {
		n = J
		goto F
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = a8
F:
	if n == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[55])))
	if int32(uint32(x)>>16) != n {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	K = d + a9
	L = x & 65535
	N = L << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b8
	er = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = er
G:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ak
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cb
	if base.I32_wrap_i64(ak) != 72 {
		goto H
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bb = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(es))+12))
	if bb == 0 {
		goto I
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cd
	Fn10157(m, b+1232, b+880, 212544, 4065648)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ch
	Fn9881(m, b+1248, b+864, b+848)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
J:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cn
K:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cw
	if 1 < uint64(F+-1) {
		goto L
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto g
	}
M:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	Fn10157(m, b+1072, b+800, 430584, 4065720)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	Fn10157(m, b+1072, b+784, 103912, 4065792)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	Fn9881(m, b+1056, b+768, b+752)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aq+-1) {
		goto N
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto o
	}
p:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	Fn10157(m, b+1072, b+112, 430584, 4066296)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn10157(m, b+1072, b+96, 106808, 4066368)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eh
	Fn9881(m, b+960, b+80, b+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aO+-1) {
		goto O
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		goto b
	}
P:
	ag = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l1)))
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ek == 7 {
		goto Q
	}
	v = ag
R:
	if v == 0 {
		w = ag
		goto S
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = b3
S:
	if w == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[56])))
	if int32(uint32(E)>>16) != w {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	ah = d + b4
	ai = E & 65535
	aj = ai << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = el
	eD = *(*float64)(unsafe.Add(a, uint32(ah+aj+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eD
r:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ep
	Fn9881(m, l0, b+16, b)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
c:
	m.G0 = b + 3344
	return
a:
	return
D:
	l = base.I32_trunc_sat_f64_u(eq)
	goto E
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ca
	Fn9162(m, b+1072, b+944, 455248, 4065576)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto G
H:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cp
	Fn10157(m, b+1216, b+928, 212544, 6229464)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ct
	Fn9881(m, b+1072, b+912, b+896)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cv
	goto K
I:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cj
	Fn8734(m, b+1072, b+832)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cl
	goto J
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto c
L:
	if F == 0 {
		goto g
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cy
	bh = Fn10003(m, b+816)
	a = m.M
	if bh != 0 {
		goto M
	}
	goto g
b:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto c
o:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	O = 0
	et = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cH == 7 {
		goto T
	}
	o = O
U:
	if o == 0 {
		p = O
		goto V
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bm
V:
	if p == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[57])))
	if int32(uint32(y)>>16) != p {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	P = d + bn
	Q = y & 65535
	R = Q << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cI
	eu = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eu
W:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cO
	Fn9870(m, b+1040, b+704, b+688, b+672)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ar+-1) {
		goto X
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto t
	}
u:
	ac = 0
	eA = *(*float64)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d8 == 7 {
		goto Y
	}
	t = ac
Z:
	if t == 0 {
		u = ac
		goto aa
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = bV
aa:
	if u == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[58])))
	if int32(uint32(D)>>16) != u {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	ad = d + bW
	ae = D & 65535
	af = ae << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d9
	eB = *(*float64)(unsafe.Add(a, uint32(ad+af+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = eB
ab:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aI
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ed
	Fn9881(m, l0, b+144, b+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto c
N:
	if aq == 0 {
		goto p
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cE
	bl = Fn10003(m, b+736)
	a = m.M
	if bl == 0 {
		goto p
	}
	goto o
T:
	o = base.I32_trunc_sat_f64_u(et)
	goto U
s:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cK
	Fn9162(m, b+1072, b+720, 455408, 4065864)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto W
t:
	S = 0
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cR == 7 {
		goto ac
	}
	q = S
ad:
	if q == 0 {
		r = S
		goto ae
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = br
ae:
	if r == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[59])))
	if int32(uint32(z)>>16) != r {
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	T = d + bs
	U = z & 65535
	V = U << 3
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cS
	ew = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ew
af:
	I = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = I
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cV
	as = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if I != 1 {
		goto ag
	}
	if as != 1 {
		goto d
	}
	if base.F64_eq(aZ, aY) != 0 {
		goto e
	}
d:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c5
	Fn10157(m, b+1184, b+560, 430584, 4066008)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = at
	au = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c7
	Fn9900(m, b+1152, b+544, b+528)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = av
	aw = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c9
	Fn9900(m, b+1168, b+512, b+496)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	B = base.I32_trunc_sat_f64_u(ex)
	s = d + B
	a0 = base.F64_convert_i32_u(B)
	k = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	bz = base.B2i32(k != 72)
	X = k & -129
	e = float64(0)
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = e
	if k != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	bA = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bA)
aj:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if de != 1 {
		goto x
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if df != 1 {
		goto x
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_lt(ey, ez) != 0 {
		goto y
	}
	goto b
X:
	if ar == 0 {
		goto u
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cQ
	bq = Fn10003(m, b+656)
	a = m.M
	if bq == 0 {
		goto u
	}
	goto t
ac:
	q = base.I32_trunc_sat_f64_u(ev)
	goto ad
w:
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cU
	Fn9162(m, b+1072, b+640, 268120, 4065936)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto af
e:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto c
ag:
	W = base.I32_wrap_i64(as)
	A = base.I32_wrap_i64(I)
	if A&-129 != 67 {
		goto ak
	}
	if W&-129 == 67 {
		goto al
	}
ak:
	if A != W {
		goto d
	}
	if A != 4 {
		goto am
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cZ
	bu = Fn10146(m, b+624, b+608)
	a = m.M
	if bu == 0 {
		goto e
	}
	goto d
am:
	if base.I32_trunc_sat_f64_u(aZ) == base.I32_trunc_sat_f64_u(aY) {
		goto e
	}
	goto d
al:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	bv = Fn10130(m, b+592, b+576)
	a = m.M
	if bv == 0 {
		goto d
	}
	goto e
ai:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = db
	Fn9872(m, b+1072, b+480)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dd
	goto aj
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	if k != 72 {
		goto an
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto z
	}
	g = base.I32_trunc_sat_f64_u(e)
ao:
	if 2147483646 < uint32(g) {
		goto A
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bE) <= uint32(g) {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bF) <= uint32(g) {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bG+g<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
i:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ay
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dA
	if base.I32_wrap_i64(ay) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a0
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dB
	Fn9424(m, b+1104, b+336, g)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
aq:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dD
j:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dF
	Fn10157(m, b+1072, b+320, 214592, 4066080)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aA
	Fn10157(m, b+1088, b+304, 434784, 4066152)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aC+-1) {
		goto ar
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) != 1 {
		goto k
	}
as:
	e = base.F64_add(e, float64(1))
	goto ah
x:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dj
	bC = Fn10149(m, b+464, b+448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto b
	}
	goto y
h:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ax
	goto i
an:
	if X != 67 {
		goto at
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dr
	Fn9060(m, b+1072, b+400, b+384)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dt
	goto j
z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto au
	}
	Y = 0
av:
	g = Y
	goto ao
au:
	Y = -1
	goto av
A:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	Fn9878(m, b+1120, b+368, b+352)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto j
ap:
	if i&4398046511104 != 0 {
		Z = b + 1072
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
at:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dx
	Fn9878(m, b+1072, b+432, b+416)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dz
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e
	if k != 72 {
		goto aw
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto B
	}
	h = base.I32_trunc_sat_f64_u(e)
ax:
	if 2147483646 < uint32(h) {
		goto C
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto C
	}
	f = b + 1072
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	C = ab + B
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bO) <= uint32(h) {
		goto ay
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(h) < uint32(bP) {
		goto az
	}
ay:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(f))) = aD
f:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aF
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dI
	if base.I32_wrap_i64(aF) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = a0
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dJ
	Fn9424(m, b+1072, b+176, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dL
aA:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dN
l:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d7
	goto c
ar:
	if aC == 0 {
		goto k
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dH
	bN = Fn10003(m, b+288)
	a = m.M
	if bN != 0 {
		goto as
	}
	goto k
aw:
	if X != 67 {
		goto aB
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dX
	Fn9060(m, b+1072, b+240, b+224)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dZ
	goto l
B:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aC
	}
	aa = 0
aD:
	h = aa
	goto ax
aC:
	aa = -1
	goto aD
C:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	Fn9878(m, b+1072, b+208, b+192)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dT
	goto l
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	j = *(*int64)(unsafe.Add(a, uint32(ab+bQ+h<<3)))
	if j == 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = aE
		*(*int64)(unsafe.Add(a, uint32(f))) = aE
		goto f
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = j
		goto f
	}
	if j&4398046511104 != 0 {
		Fn9998(m, f, j)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
aB:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d3
	Fn9878(m, b+1072, b+272, b+256)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d5
	goto l
Y:
	t = base.I32_trunc_sat_f64_u(eA)
	goto Z
v:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	Fn9162(m, b+1072, b+160, 455432, 4066224)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ab
O:
	if aO == 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	b2 = Fn10003(m, b+48)
	a = m.M
	if b2 == 0 {
		goto b
	}
	goto P
Q:
	v = base.I32_trunc_sat_f64_u(eC)
	goto R
q:
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = en
	Fn9162(m, b+1072, b+32, 455432, 4066440)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var al, a, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, n, d int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, t, a9, ba, bb, u, bc, bd int32
	var c, v, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, w, bq int64
	var br, bs, x, y, z, bt, bu, bv, bw, bx, by, A, bz, B, bA, bB int64
	var bC, bD, C, bE, bF, bG, bH, bI, D, o, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, e, f, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, E, F, ce, q, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, r, cs, g, h int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, G, cD, cE, s, cF, i int64
	var j, cG, cH, cI, cJ, cK, cL, H, cM, cN, I, J, cO, cP, K, L int64
	var N, cQ, cR, cS, O, P, cT, cU, Q, cV, cW, cX, cY, R, cZ, c0 int64
	var S, T, c1, c2, c3, c4, c5, U, V, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, W, X int64
	var Y, k, Z, dr, ds, dt, aa, ab, ac, l, ad, du, dv, dw int64
	var dx, dy, dz, dA, p, dB, dC, dD, dE, ae, af, dF, dG, dH, ag, ah float64
	var ai, dI, dJ, dK, dL, dM, dN, aj, ak, dO, dP, dQ float64
	al = m.G0
	a = al - 6128
	m.G0 = a
	if 33030144 <= uint32(a+2032) {
		goto d
	}
	am = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(am-(a+2032)) < 131073 {
		goto d
	}
	Fn8678(m, a+2032)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	v = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if v == c {
		goto e
	}
	if v != 7 {
		goto t
	}
	dx = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(dx) == 0 {
		goto e
	}
t:
	be = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bf
	Fn10157(m, a+2000, a+1264, 222232, 3759000)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bj
	Fn10157(m, a+1968, a+1248, 222240, 3759072)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bn
	Fn10157(m, a+1936, a+1232, 437736, 3759144)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bp
	w = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2024)))
	if w == 1 {
		x = w
		goto u
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = br
	Fn9067(m, a+2016, a+1216)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bs = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2024)))
	x = bs
u:
	if base.I32_wrap_i64(x) != 4 {
		goto v
	}
	y = 4683343939988619264
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = z
	Fn9085(m, a+1648, a+1200)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bw
	Fn9070(m, a+4080, 1, a+1184, a+1168)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = by
w:
	A = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = A
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = 0
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = B
	if A != B {
		goto x
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	if base.F64_lt(dz, float64(0)) == 0 {
		goto f
	}
y:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(l1)
	bb = *(*int32)(unsafe.Add(b, _consts[2]))
	u = bb + l1
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(u)+608)))
	dQ = *(*float64)(unsafe.Add(b, uint32(u)+600))
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = dQ
	ab = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ab
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ac
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = l
	ad = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aa
	du = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	Fn9118(m, a+1616, a+64, a+48, a+32, a+16)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a))) = dw
	Fn10015(m, a)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(l1)
	a8 = *(*int32)(unsafe.Add(b, _consts[2]))
	t = a8 + l1
	W = int64(*(*uint8)(unsafe.Add(b, uint32(t)+624)))
	dP = *(*float64)(unsafe.Add(b, uint32(t)+616))
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = dP
	X = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = Y
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = k
	Z = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	Fn9118(m, a+1552, a+144, a+128, a+112, a+96)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dt
	Fn10015(m, a+80)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = a + 6128
	return
h:
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = b7
	Fn9878(m, a+1904, a+896, a+880)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = b9
	if 33030144 <= uint32(a+4080) {
		goto i
	}
	aI = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aI-(a+4080)) < 131073 {
		goto i
	}
	Fn8678(m, a+4080)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
i:
	ca = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cd
	Fn10157(m, a+4080, a+864, 438336, 3759216)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = E
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ce
	q = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = q
	if 1 < uint64(q+-1) {
		goto z
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+1952))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto c
	}
j:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cr
	Fn7165(m, a+1888, l1, a+832, a+816, a+800, a+784, a+768)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = r
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cs
	if r == 1 {
		goto A
	}
	if base.I32_wrap_i64(r) == 1 {
		goto k
	}
B:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cC
	Fn9878(m, a+1824, a+656, a+640)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	G = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1832)))
	if G != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 1
	dH = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	aQ = *(*int32)(unsafe.Add(b, uint32(n+base.I32_trunc_sat_f64_u(dH))))
	ag = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = ag
	ai = ag
D:
	if base.F64_eq(ai, float64(1)) != 0 {
		goto l
	}
m:
	H = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if H == 0 {
		goto E
	}
	if H != 7 {
		goto n
	}
	dI = *(*float64)(unsafe.Add(b, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dI) != 0 {
		goto n
	}
E:
	Fn10017(m, 42, 96968)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = 1
	dy = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	*(*float64)(unsafe.Add(b, uint32(a)+2016)) = base.F64_add(dy, float64(-1))
	goto w
f:
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = 0
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = C
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if bE != C {
		goto F
	}
	dA = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.F64_lt(dA, float64(0)) == 0 {
		goto o
	}
	goto g
x:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bD
	au = Fn10149(m, a+1152, a+1136)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto y
	}
	goto f
o:
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 37
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = p
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	d = n + l1
	D = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	dB = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = dB
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = o
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bL
	Fn9870(m, a+1920, a+1088, a+1072, a+1056)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bN
	az = *(*int32)(unsafe.Add(b, uint32(a)+1928))
	if az != 72 {
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 1
	dC = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	aA = *(*int32)(unsafe.Add(b, uint32(n+base.I32_trunc_sat_f64_u(dC))))
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(aA)
H:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	if bS != 1 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if bT != 1 {
		goto p
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	dE = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.F64_ge(dD, dE) != 0 {
		goto q
	}
	goto h
F:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	aw = Fn10149(m, a+1120, a+1104)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto g
	}
	goto o
G:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bP
	Fn9872(m, a+4080, a+1040)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bR
	goto H
q:
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = f
	Fn7167(m, a+1936, a+992, a+976, a+960, a+944)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aF == 0 {
		goto I
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = b1
	Fn10004(m, l0, a+928, a+912)
	b = m.M
	goto b
p:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bX
	aC = Fn10149(m, a+1024, a+1008)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 1 < uint32(aC) {
		goto h
	}
	goto q
I:
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b3
	goto b
c:
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = p
	ch = int64(*(*uint8)(unsafe.Add(b, uint32(d)+176)))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ch
	dF = *(*float64)(unsafe.Add(b, uint32(d)+168))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = dF
	goto j
z:
	if q == 0 {
		goto c
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cg
	aL = Fn10003(m, a+848)
	b = m.M
	if aL != 0 {
		goto j
	}
	goto c
k:
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = g
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = h
	Fn7167(m, a+1968, a+752, a+736, a+720, a+704)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aO == 0 {
		goto J
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cw
	Fn10004(m, l0, a+688, a+672)
	b = m.M
	goto b
A:
	dG = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if base.F64_ne(dG, float64(-1)) != 0 {
		goto B
	}
	goto k
J:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cy
	goto b
l:
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = i
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	Fn7167(m, a+1968, a+240, a+224, a+208, a+192)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aT == 0 {
		goto K
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cJ
	Fn10004(m, l0, a+176, a+160)
	b = m.M
	goto b
L:
	if base.I32_wrap_i64(s) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ah) != 1 {
		goto m
	}
	goto l
C:
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cE
	Fn9872(m, a+4080, a+624)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = s
	cF = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = cF
	ah = *(*float64)(unsafe.Add(b, uint32(a)+2000))
	if s != 1 {
		goto L
	}
	ai = ah
	goto D
K:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cL
	goto b
n:
	cM = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cN
	Fn10157(m, a+4080, a+608, 261248, 3759288)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = I
	cO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cP
	Fn10157(m, a+4080, a+592, 437760, 3759360)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = p
	N = int64(*(*uint8)(unsafe.Add(b, uint32(d)+464)))
	dJ = *(*float64)(unsafe.Add(b, uint32(d)+456))
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = dJ
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = N
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = N
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cS
	Fn9878(m, a+4080, a+576, a+560)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = P
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = O
	Fn9878(m, a+1872, a+544, a+528)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	dK = *(*float64)(unsafe.Add(b, uint32(d)+472))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = dK
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(d)+480)))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = Q
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = Q
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cX
	Fn9878(m, a+1776, a+512, a+496)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if cY != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = 1
	dL = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	*(*float64)(unsafe.Add(b, uint32(a)+1760)) = base.F64_add(dL, float64(1))
N:
	dM = *(*float64)(unsafe.Add(b, uint32(d)+488))
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = dM
	T = int64(*(*uint8)(unsafe.Add(b, uint32(d)+496)))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = T
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = T
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c3
	Fn9878(m, a+1728, a+448, a+432)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if G != 72 {
		goto O
	}
	dN = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	a2 = *(*int32)(unsafe.Add(b, uint32(n+base.I32_trunc_sat_f64_u(dN))))
	ak = base.F64_convert_i32_u(a2)
P:
	if base.F64_eq(ak, float64(5)) != 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = 0
Q:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dk
	Fn7167(m, a+1696, a+336, a+320, a+304, a+288)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a7 == 0 {
		goto R
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = do
	Fn10004(m, l0, a+272, a+256)
	b = m.M
	goto b
M:
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = R
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c0
	S = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = R
	Fn9558(m, a+1760, a+480, a+464)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto N
r:
	dO = *(*float64)(unsafe.Add(b, uint32(d)+552))
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = dO
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = p
	V = int64(*(*uint8)(unsafe.Add(b, uint32(d)+560)))
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = V
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c8
	Fn9878(m, a+1664, a+400, a+384)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dc
	Fn9878(m, a+1712, a+368, a+352)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto Q
S:
	if base.I32_wrap_i64(U) != 1 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aj) != 5 {
		goto s
	}
	goto r
O:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c5
	Fn9872(m, a+4080, a+416)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	U = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	if U != 1 {
		goto S
	}
	ak = aj
	goto P
R:
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(l0))) = dq
	goto b
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ai, b, aj, ak, al, x, c, g, am, h, n, an, y, z, A, ao int32
	var ap, aq, ar, B, C, D, as, at, E, i, au, j, o, av, F, G int32
	var H, aw, I, ax, ay, az, aA, J, K, L, N, k, aB, l, p, aC int32
	var O, P, Q, aD, aE int32
	var d, aF, aG, aH, aI, aJ, aK, q, r, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, s, R, S, T, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, U, a9, ba, bb, bc, bd, be, bf, bg, bh, V int64
	var W, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, X, Y, bu int64
	var bv, bw, bx, by, bz, Z int64
	var bA, bB, bC, e, aa, t, ab, ac, u, ad, bD, bE, bF, bG, f, ae float64
	var v, af, ag, w, ah, bH, bI float64
	ai = m.G0
	b = ai - 2576
	m.G0 = b
	if 33030144 <= uint32(b+528) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+528)) < 131073 {
		goto b
	}
	Fn8678(m, b+528)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	al = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if al != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
h:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH == 7 {
		goto i
	}
	g = x
j:
	if g == 0 {
		h = x
		goto k
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = am
k:
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[60])))
	if int32(uint32(n)>>16) != h {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	y = c + an
	z = n & 65535
	A = z << 3
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	bB = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bB
l:
	q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	Fn9933(m, b+432, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	R = s & 4294967295
	if R != 4 {
		goto m
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = S
	T = 4665729213955833856
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	Fn9070(m, b+512, 6, b+272, b+256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+512))
	u = bC
n:
	ad = float64(0)
	if base.F64_gt(u, ad)|base.F64_lt(u, ad) != 1 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	Fn10157(m, b+496, b+240, 368, 3113808)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a0
	at = Fn10129(m, b+224, 124288, 3)
	a = m.M
	if at == 0 {
		goto d
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	E = 0
	bD = *(*float64)(unsafe.Add(a, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 7 {
		goto o
	}
	i = E
p:
	if i == 0 {
		j = E
		goto q
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = au
q:
	if j == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[61])))
	if int32(uint32(o)>>16) != j {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	F = c + av
	G = o & 65535
	H = G << 3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	bE = *(*float64)(unsafe.Add(a, uint32(F+H+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bE
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	I = c + l1
	bF = *(*float64)(unsafe.Add(a, uint32(I)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bF
	U = int64(*(*uint8)(unsafe.Add(a, uint32(I)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	Fn10157(m, b+448, b+192, 236056, 3113952)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn9876(m, b+432, b+176, b+160, b+144, b+128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	if R != 4 {
		goto s
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	W = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	Fn9070(m, b+432, 6, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bG = *(*float64)(unsafe.Add(a, uint32(b)+512))
	w = bG
t:
	ah = float64(0)
	if base.F64_gt(w, ah)|base.F64_lt(w, ah) != 0 {
		goto u
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bp
	N = 0
	bH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto v
	}
	k = N
w:
	if k == 0 {
		l = N
		goto x
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aB
x:
	if l == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[62])))
	if int32(uint32(p)>>16) != l {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aC
	P = p & 65535
	Q = P << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	bI = *(*float64)(unsafe.Add(a, uint32(O+Q+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bI
g:
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	Fn9876(m, b+432, b+48, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
u:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2576
	return
a:
	return
i:
	g = base.I32_trunc_sat_f64_u(bA)
	goto j
c:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aK
	Fn9162(m, b+432, b+384, 270152, 3113736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto l
m:
	if s == 1 {
		B = l4
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn9067(m, b+432, b+288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = b + 432
y:
	e = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
A:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	ac = base.F64_convert_i32_u(D & 8192)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ac
	u = ac
	goto n
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		C = 0
		goto B
	}
	aa = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aa)), e)
	if base.F64_lt(t, float64(0)) != 0 {
		goto C
	}
	ab = t
D:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
B:
	D = C
	goto A
C:
	ab = base.F64_add(t, aa)
	goto D
o:
	i = base.I32_trunc_sat_f64_u(bD)
	goto p
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	Fn9162(m, b+432, b+208, 245448, 3113880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto r
s:
	if s == 1 {
		J = l4
		goto E
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	Fn9067(m, b+432, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	J = b + 432
E:
	f = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
G:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	ag = base.F64_convert_i32_u(L & 64)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ag
	w = ag
	goto t
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		K = 0
		goto H
	}
	ae = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ae)), f)
	if base.F64_lt(v, float64(0)) != 0 {
		goto I
	}
	af = v
J:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
H:
	L = K
	goto G
I:
	af = base.F64_add(v, ae)
	goto J
v:
	k = base.I32_trunc_sat_f64_u(bH)
	goto w
f:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	Fn9162(m, b+432, b+64, 270184, 3114024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn9767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, b, bd, be, d, f, bf, bg, bh, bi, bj, bk, bl, U, w, bm int32
	var V, j, bn, bo, bp, W, bq, br, bs, X, k, Y, E, bt, bu, bv int32
	var Z, bw, bx, by, bz, aa, ab, F, bA, bB, bC, ac, bD, bE, bF, ad int32
	var ae, G, bG, bH, bI, af, bJ, bK, bL, bM, bN, ag, l, ah, H, bO int32
	var bP, bQ, ai, bR, bS, bT, bU, I, bV, aj, x, bW, bX, bY, ak, y int32
	var al, am, J, bZ, b0, u, an, ao, b1, b2, b3, ap, aq, ar, as, at int32
	var b4, au, av, b5, b6, aw, z, b7, b8, b9, ax, A, ay, az, K, ca int32
	var cb, v, aA, aB, cc, cd, ce, aC, aD, aE, aF, aG, cf, aH, aI, cg int32
	var i, ch, ci, aJ, aK, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, n, cB, cC, cD, cE, aL, aM, cF, aN int64
	var cG, cH, cI, cJ, cK, o, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, aO, aP, c3, aQ, c4, c5, c6, c7 int64
	var c8, p, aR, aS, c9, da, db, dc, aT, aU, dd, de, df, dg, aV, aW int64
	var dh, aX, di, dj, dk, dl, dm, q, dn, L, aY, do, aZ, a0, dp, dq int64
	var a1, a2, dr, ds, dt, B, du, dv, dw, dx, dy, a3, dz, dA, r, dB int64
	var N, a4, dC, dD, O, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var e, a5, eQ, P, c, eR, eS, eT, eU, a6, eV, C, eW, g, eX, eY float64
	var a7, eZ, Q, e0, e1, e2, s, e3, e4, a8, R, a9, S, D, h, e5 float64
	var e6, e7, t, e8, e9, ba, T, bb float64
	_, _, _ = bf, bg, bs
	bc = m.G0
	b = bc - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+1088)) < 131073 {
		goto q
	}
	Fn8678(m, b+1088)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
q:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = base.B2i32(f == 72)
	bg = base.B2i32(f&-129 != 67)
	e = float64(1)
L:
	if f == 72 {
		goto M
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ci
	Fn9872(m, b+3152, b+848)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = a5
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aK
	if aJ != aK {
		goto N
	}
	if base.F64_lt(e, a5) != 0 {
		goto r
	}
s:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	m.G0 = b + 3168
	return
a:
	return
c:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	P = base.F64_add(e, float64(-1))
	if base.F64_ge(P, float64(0)) == 0 {
		D = P
		goto f
	}
	c = P
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = c
	bs = base.B2i32(f != 72)
	if f != 72 {
		goto P
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	k = base.I32_trunc_sat_f64_u(c)
Q:
	if 2147483646 < uint32(k) {
		goto u
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto u
	}
	eR = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = base.I32_trunc_sat_f64_u(eR)
	E = d + Y
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bt) <= uint32(k) {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bu) <= uint32(k) {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+bv+k<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = o
h:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aP
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c3
	if base.I32_wrap_i64(aP) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(Y)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aQ
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c4
	Fn9424(m, b+3152, b+592, k)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c6
S:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c8
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if aa != 72 {
		goto T
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	ab = base.I32_trunc_sat_f64_u(eS)
	F = d + ab
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if bA == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bB == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+bC)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = p
k:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aW
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dh
	if base.I32_wrap_i64(aW) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ab)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	di = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = di
	Fn9424(m, b+1008, b+512, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
V:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dk
v:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dm
	ad = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if ad != 72 {
		goto W
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ae = base.I32_trunc_sat_f64_u(eT)
	G = d + ae
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if bG == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bH == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+bI)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto X
	}
	B = 1
	C = base.F64_reinterpret_i64(q)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = C
	du = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if du != 1 {
		goto x
	}
	if B != 1 {
		goto x
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.F64_gt(eW, C) != 0 {
		goto y
	}
	D = c
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	h = base.F64_add(D, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = h
	if f == 72 {
		goto Y
	}
	if f == 81 {
		goto Z
	}
	if f != 0 {
		goto aa
	}
	Fn10017(m, 42, 1103040)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(e)
ac:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bn) <= uint32(j) {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(bo) <= uint32(j) {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bp+j<<3)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = n
m:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aM
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cF
	if base.I32_wrap_i64(aM) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(U)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aN
	cG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cG
	Fn9424(m, b+1024, b+704, j)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
ae:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cI
	goto c
M:
	eQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(eQ)
	w = d + U
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(e, base.F64_convert_i32_u(bm)) != 0 {
		goto ab
	}
	goto s
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	if f&-129 != 67 {
		goto af
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cq
	Fn9060(m, b+3152, b+768, b+752)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cs
	goto c
N:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cm
	bi = Fn10149(m, b+832, b+816)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != -1 {
		goto s
	}
	goto r
af:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cw
	Fn9878(m, b+3152, b+800, b+784)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cy
	goto c
z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ag
	}
	V = 0
ah:
	j = V
	goto ac
ag:
	V = -1
	goto ah
l:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aL
	goto m
A:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	Fn9878(m, b+1040, b+736, b+720)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
ad:
	if n&4398046511104 != 0 {
		W = b + 3152
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
ai:
	D = S
	goto f
g:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aO
	goto h
P:
	if f&-129 != 67 {
		goto aj
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cU
	Fn9060(m, b+3152, b+656, b+640)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cW
	goto i
t:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ak
	}
	X = 0
al:
	k = X
	goto Q
ak:
	X = -1
	goto al
u:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cO
	Fn9878(m, b+3152, b+624, b+608)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cQ
	goto i
R:
	if o&4398046511104 != 0 {
		Z = b + 3152
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
aj:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c0
	Fn9878(m, b+3152, b+688, b+672)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c2
	goto i
j:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aV
	goto k
T:
	if aa&-129 != 67 {
		goto am
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aS
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	Fn9060(m, b+3152, b+544, b+528)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dc
	goto v
U:
	if p&4398046511104 != 0 {
		ac = b + 3152
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
am:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aU
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aU
	Fn9878(m, b+3152, b+576, b+560)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dg
	goto v
n:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	eV = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	B = dt
	C = eV
	goto w
W:
	if ad&-129 != 67 {
		goto an
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a0
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	Fn9060(m, b+3152, b+464, b+448)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto n
d:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ae)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = do
	Fn9424(m, b+3152, b+432, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto n
X:
	if q&4398046511104 == 0 {
		goto ao
	}
	af = b + 3152
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	eU = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	L = dn
	a6 = eU
ap:
	if base.I32_wrap_i64(L) != 0 {
		B = L
		C = a6
		goto w
	}
	goto d
ao:
	L = int64(uint64(q)>>43) & 255
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto ap
an:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	Fn9878(m, b+3152, b+496, b+480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto n
y:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a3
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dA
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = c
	g = base.F64_add(c, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = g
	if f != 72 {
		goto aq
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto B
	}
	l = base.I32_trunc_sat_f64_u(c)
ar:
	if 2147483646 < uint32(l) {
		goto C
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto C
	}
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = base.I32_trunc_sat_f64_u(eX)
	H = d + ah
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(bO) <= uint32(l) {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(bP) <= uint32(l) {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+bQ+l<<3)))
	if r == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(r) {
		goto as
	}
	O = 1
	Q = base.F64_reinterpret_i64(r)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Q
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if I == 72 {
		goto at
	}
	if I == 81 {
		goto au
	}
	if I != 0 {
		goto av
	}
	Fn10017(m, 42, 1103040)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dy
	bM = Fn10149(m, b+416, b+400)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 1 {
		D = c
		goto f
	}
	goto y
aq:
	if f&-129 != 67 {
		goto aw
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dN
	Fn9060(m, b+3152, b+352, b+336)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dP
	goto o
B:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ax
	}
	ag = 0
ay:
	l = ag
	goto ar
ax:
	ag = -1
	goto ay
C:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dH
	Fn9878(m, b+3152, b+320, b+304)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dJ
	goto o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(ah)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	dC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	Fn9424(m, b+3152, b+288, l)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	O = dD
	Q = eZ
	goto D
as:
	if r&4398046511104 == 0 {
		goto az
	}
	ai = b + 3152
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	N = dB
	a7 = eY
aA:
	if base.I32_wrap_i64(N) != 0 {
		O = N
		Q = a7
		goto D
	}
	goto e
az:
	N = int64(uint64(r)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aA
aw:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dT
	Fn9878(m, b+3152, b+384, b+368)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dV
	goto o
b:
	S = base.F64_add(c, float64(-1))
	if base.F64_ge(S, float64(0)) != 0 {
		c = S
		goto O
	}
	goto ai
av:
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	Fn9292(m, b+3152, b+176, b+160, b+144)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
au:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if d4 != 1 {
		goto aB
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	s = e1
aC:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto E
	}
	y = base.I32_trunc_sat_f64_u(g)
aD:
	if base.F64_ne(g, base.F64_convert_i32_u(y)) != 0 {
		goto b
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	al = d + base.I32_trunc_sat_f64_u(e3)
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != -1 {
		at = am
		goto aE
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ea
	J = b + 256
	bZ = 0
	b0 = m.G0
	u = b0 - 16
	m.G0 = u
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	e4 = *(*float64)(unsafe.Add(a, uint32(J)))
	ao = an + base.I32_trunc_sat_f64_u(e4)
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1-b2+an)))
	if b3&2147483647 == 2147483646 {
		as = bZ
		goto aF
	}
	eb = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(u))) = ec
	ap = Fn9061(m, u)
	a = m.M
	aq = 0
	if aq < ap {
		goto aG
	}
	ar = aq
aH:
	as = ar
aF:
	m.G0 = u + 16
	at = as
aE:
	if uint32(at) <= uint32(y) {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aJ:
	*(*uint8)(unsafe.Add(a, uint32(d+b4+y)+4)) = uint8(av)
	goto b
at:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto F
	}
	x = base.I32_trunc_sat_f64_u(g)
aK:
	if 2147483646 < uint32(x) {
		goto G
	}
	if base.F64_ne(g, base.F64_convert_i32_u(x)) != 0 {
		goto G
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dX
	Fn10112(m, base.I32_trunc_sat_f64_u(e0), x, b+192)
	a = m.M
	goto b
F:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aL
	}
	aj = 0
aM:
	x = aj
	goto aK
aL:
	aj = -1
	goto aM
G:
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d3
	Fn9292(m, b+3152, b+240, b+224, b+208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
aB:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bX != 1 {
		goto aN
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d6
aO:
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	s = e2
	goto aC
aN:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d8
	Fn9062(m, b+3152, b+272)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto aO
E:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aP
	}
	ak = 0
aQ:
	y = ak
	goto aD
aP:
	ak = -1
	goto aQ
aG:
	ar = ap
	goto aH
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		au = 0
		goto aR
	}
	a8 = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), a8)), s)
	if base.F64_lt(R, float64(0)) != 0 {
		goto aS
	}
	a9 = R
aT:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
aR:
	av = au
	goto aJ
aS:
	a9 = base.F64_add(R, a8)
	goto aT
p:
	e = base.F64_add(e, float64(1))
	goto L
aa:
	eI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	Fn9292(m, b+3152, b+32, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eP
	goto p
Z:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if ex != 1 {
		goto aU
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	t = e6
aV:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto H
	}
	A = base.I32_trunc_sat_f64_u(h)
aW:
	if base.F64_ne(h, base.F64_convert_i32_u(A)) != 0 {
		goto I
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = d + base.I32_trunc_sat_f64_u(e8)
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != -1 {
		aG = az
		goto aX
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eD
	K = b + 112
	ca = 0
	cb = m.G0
	v = cb - 16
	m.G0 = v
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	e9 = *(*float64)(unsafe.Add(a, uint32(K)))
	aB = aA + base.I32_trunc_sat_f64_u(e9)
	cc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cc-cd+aA)))
	if ce&2147483647 == 2147483646 {
		aF = ca
		goto aY
	}
	eE = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(v))) = eF
	aC = Fn9061(m, v)
	a = m.M
	aD = 0
	if aD < aC {
		goto aZ
	}
	aE = aD
a0:
	aF = aE
aY:
	m.G0 = v + 16
	aG = aF
aX:
	if uint32(aG) <= uint32(A) {
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
a2:
	*(*uint8)(unsafe.Add(a, uint32(d+cf+A)+4)) = uint8(aI)
I:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eH
	goto p
Y:
	e5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto J
	}
	z = base.I32_trunc_sat_f64_u(h)
a3:
	if 2147483646 < uint32(z) {
		goto K
	}
	if base.F64_ne(h, base.F64_convert_i32_u(z)) != 0 {
		goto K
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ek
	Fn10112(m, base.I32_trunc_sat_f64_u(e5), z, b+48)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = em
a4:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ew
	goto p
J:
	if base.F64_gt(h, float64(0)) != 0 {
		goto a5
	}
	aw = 0
a6:
	z = aw
	goto a3
a5:
	aw = -1
	goto a6
K:
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	Fn9292(m, b+3152, b+96, b+80, b+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eu
	goto a4
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if b8 != 1 {
		goto a7
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ez
a8:
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	t = e7
	goto aV
a7:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eB
	Fn9062(m, b+3152, b+128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto a8
H:
	if base.F64_gt(h, float64(0)) != 0 {
		goto a9
	}
	ax = 0
ba:
	A = ax
	goto aW
a9:
	ax = -1
	goto ba
aZ:
	aE = aC
	goto a0
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aH = 0
		goto bb
	}
	ba = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ba)), t)
	if base.F64_lt(T, float64(0)) != 0 {
		goto bc
	}
	bb = T
bd:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
bb:
	aI = aH
	goto a2
bc:
	bb = base.F64_add(T, ba)
	goto bd
}
