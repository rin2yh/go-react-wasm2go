package p53

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p52"
	"math"
	"unsafe"
)

func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, e, j, x, aQ int32
	var aR, aS, y, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, i, l, bt, d, z, bu, A, n, bv int32
	var bw, bx, by, bz, bA, bB, B, bC, bD, bE, C, bF, o, D, E, bG int32
	var bH, p, q, r, bI, bJ, bK, bL, bM, bN int32
	var c, bO, bP, F, bQ, bR, bS, bT, bU, bV, G, H, I, J, K, L int64
	var bW, bX, s, bY, bZ, b0, N, t, O, u, b1, b2, b3, b4, b5, P int64
	var Q, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, R int64
	var S, T, k, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, U, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, V, W, X, Y, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, Z, aa, ab, ac, dm, dn, do, dp int64
	var ad, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, ae, af, dI, dJ, dK, dL, dM, dN, ag, dO, ah, h, ai int64
	var aj, ak, al, dP, dQ, dR, dS, dT, dU, am, an, dV, dW, ao, ap, aq int64
	var ar, as, v, at, au, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, f, av, aw, d9, ea int64
	var ax, ay, eb, ec, ed, ee, ef, az, aA, aB, eg, aC, eh, ei, ej, ek float64
	var el, em, en, eo, ep, w, eq, er, es, et, eu, ev, aD, aE, g, ew float64
	_ = bb
	aF = m.G0
	b = aF - 5680
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+1568)) < 131073 {
		goto e
	}
	Fn1438(m, b+1568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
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
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bP
	Fn283(m, b+3632, b+1160)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(F+-1) {
		goto s
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto f
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f
	av = 4681262014721425408
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	Fn1520(m, b+1360, b+72, b+56, b+40, b+24)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	Fn3714(m, b+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bT
	Fn320(m, b+3632, l1, b+1128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aL == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = 0
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = s
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aP + l1
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bY
	ec = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ec
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bZ
	ed = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = ed
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b0
	ee = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ee
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = N
	ef = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = base.I32_trunc_sat_f64_u(ef)
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	O = t & 4294967295
	if O == N {
		goto u
	}
	x = base.B2i32(j != 0)
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u((base.B2i32(O != 0) | x) & 1)
w:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = u
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b1
	if 1 < uint64(u+-1) {
		goto x
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto i
	}
b:
	w = base.F64_convert_i32_u(l1)
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cx
	if t == 0 {
		goto j
	}
	if t != 7 {
		goto y
	}
	if j == 0 {
		goto j
	}
y:
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cz
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = w
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))))
	eq = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = k
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	cC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cS
	Fn1325(m, b+3632, l1, b+840, b+824, b+808, b+792, b+776, b+760, b+744, b+728, b+712, b+696, b+680, b+664)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cT
	U = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(l5))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = U
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = 0
	if 33030144 <= uint32(b+3632) {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a9-(b+3632)) < 131073 {
		goto k
	}
	Fn1438(m, b+3632)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
k:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	bb = Fn3702(m, b+648)
	a = m.M
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cX
	er = *(*float64)(unsafe.Add(a, uint32(e)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = er
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if bc == 0 {
		goto A
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c1
	Fn1570(m, b+3632, b+632, 85088, b+616, 1463408, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	Fn3828(m, b+1552, b+600, 91560, 1463480)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l6))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c9
	Fn299(m, b+1472, l1, b+584)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = db
	Fn287(m, b+3632, b+568)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = V
	Fn293(m, b+1456, l1, b+552)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if bi == 0 {
		goto B
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = X
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Y
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	Fn1570(m, b+3632, b+536, 99264, b+520, 1463552, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dl
	Fn294(m, b+3632, l1, b+504, b+488, b+472)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Z = 4686229058499903488
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aa
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ab
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ac
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dn
	Fn594(m, b+3632, l1, b+456, b+440, b+424)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dp
	Fn3828(m, b+3632, b+408, 91560, 1463624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ad
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dq
	if base.I32_wrap_i64(ad) == 0 {
		goto C
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = du
	Fn1570(m, b+3632, b+392, 147208, b+376, 1463696, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dA
	Fn284(m, b+3632, b+360, b+344)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dC
	Fn302(m, b+3632, l1, b+328)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = w
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dE
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1280)))
	es = *(*float64)(unsafe.Add(a, uint32(e)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	Fn3828(m, b+3632, b+312, 91560, 1463768)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = af
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	Fn2477(m, b+3632, b+296, b+280, b+264)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dN
	Fn317(m, b+3632, l1, b+248)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = w
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	et = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dO
	i = b + 1184
	l = b + 232
	bt = m.G0
	d = bt - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 6 {
		goto D
	}
	if z != 33 {
		goto E
	}
	bu = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	eu = *(*float64)(unsafe.Add(a, uint32(l)))
	n = A + base.I32_trunc_sat_f64_u(eu)
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if bv == bu {
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bw != 0 {
		goto G
	}
F:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
c:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	Fn1902(m, i, d)
	a = m.M
l:
	m.G0 = d + 48
	al = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(al+-1) {
		goto H
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto m
	}
n:
	Fn3716(m, 42, 86776)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if F == 0 {
		goto g
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bR
	aJ = Fn3702(m, b+1144)
	a = m.M
	if aJ == 0 {
		goto g
	}
	goto f
t:
	eb = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(eb) != 0 {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	Fn3828(m, b+1536, b+1112, 84560, 1462472)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = G
	Fn3828(m, b+1504, b+1096, 84576, 1462544)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	I = 4686252423121993728
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = K
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bX
	Fn2475(m, b+3632, b+1080, b+1064, b+1048)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	if j != 0 {
		goto I
	}
	az = float64(0)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = az
	if j == 0 {
		goto w
	}
	x = 1
	goto v
I:
	az = float64(1)
	goto J
i:
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b5
	Fn3828(m, b+1520, b+1016, 203312, 1462616)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if aS == 2 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
o:
	b6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b7
	Fn3828(m, b+1488, b+1000, 173472, 1462688)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if aU != 0 {
		goto L
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(eh) == 0 {
		goto M
	}
L:
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b9
	Fn3828(m, b+3632, b+984, 173472, 1462760)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ca
	ei = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = ei
M:
	cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cc
	Fn3828(m, b+3632, b+968, 146128, 1462832)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if aX != 0 {
		goto N
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(ej) == 0 {
		goto O
	}
N:
	cd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	Fn3828(m, b+3632, b+952, 146128, 1462904)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cf
	ek = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = ek
O:
	cg = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ch
	Fn3828(m, b+3632, b+936, 176832, 1462976)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if a0 != 0 {
		goto P
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto Q
	}
P:
	ci = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cj
	Fn3828(m, b+3632, b+920, 176832, 1463048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ck
	em = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = em
Q:
	cl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cm
	Fn3828(m, b+3632, b+904, 175872, 1463120)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if a3 != 0 {
		goto R
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(en) == 0 {
		goto S
	}
R:
	cn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = co
	Fn3828(m, b+3632, b+888, 175872, 1463192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cp
	eo = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eo
S:
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cr
	Fn3828(m, b+3632, b+872, 188312, 1463264)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+3640))
	if a6 != 0 {
		goto T
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(ep) == 0 {
		goto b
	}
T:
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	Fn3828(m, b+1376, b+856, 188312, 1463336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cv
	goto b
x:
	if u == 0 {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b3
	aQ = Fn3702(m, b+1032)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto i
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	y = base.I32_trunc_sat_f64_u(eg)
	if y == 1 {
		goto U
	}
	aC = float64(0)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = aC
	if y != 1 {
		goto o
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = P
	Q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = P
	goto o
U:
	aC = float64(1)
	goto V
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = 0
	goto z
C:
	Fn3716(m, 42, 85048)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3716(m, 42, 85048)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3716(m, 42, 85048)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = *(*float64)(unsafe.Add(a, uint32(l)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+base.I32_trunc_sat_f64_u(ev))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[14]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(bA)>>4) & 1)
	goto l
E:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto l
G:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int64)(unsafe.Add(a, uint32(A+bx)))
	if h == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
		goto c
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto c
	}
	if h&4398046511104 != 0 {
		Fn3697(m, d+32, h)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
m:
	B = b + 3632
	Fn1522(m, B, 2)
	a = m.M
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dU
	Fn3828(m, B, b+200, 376, 1463840)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = an
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = am
	Fn1797(m, b+3632, b+184, b+168)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ap = ao + -1
	if 3 < uint64(ap) {
		goto d
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto W
	}
	aq = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aq) {
		goto X
	}
	ar = aq
Y:
	v = ar
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v
	at = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	Fn2524(m, b+3632, b+152, b+136, b+120, 1, b+1176)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d0
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto Z
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	p = b + 104
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto q
	}
	if q&2147483519 == 67 {
		goto q
	}
	ew = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ew) != 0) != 0 {
		r = p
		goto aa
	}
q:
	r = b + 88
aa:
	d5 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
ab:
	m.G0 = b + 5680
	return
H:
	if al == 0 {
		goto n
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dQ
	bB = Fn3702(m, b+216)
	a = m.M
	if bB == 0 {
		goto n
	}
	goto m
d:
	v = ao<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
W:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
ac:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	E = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ad:
	v = base.I64_extend_i32_u(E) | -2212217395085312
	goto p
X:
	ar = 9221120237041090560
	goto Y
r:
	bE = 0
	C = Fn3696(m, bE, 4)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[1]))
	o = C + bF
	as = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(o))) = base.F64_lt(g, float64(0))
	if uint64(as) < 4294967296 {
		goto ae
	}
	D = 2
af:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	E = C
	goto ad
ae:
	D = 1
	goto af
Z:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	goto ab
}
func Fn377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, b, a1, a2, a3, u, v, p, c, q, a4, a5, a6, a7, a8, a9 int32
	var F, g, ba, bb, bc, G, bd, be, bf, bg, bh, bi, w, bj, x, bk int32
	var r, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var H, bA, I, J, K, bB, L, N, bC, bD, bE, bF, bG, O, bH, bI int32
	var bJ, P, bK, bL, bM, bN, Q, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, R, S, T, bY, bZ, b0 int32
	var d, b1, b2, b3, U, V, b4, b5, b6, y, b7, b8, b9, ca, cb, cc int64
	var cd, ce, cf, h, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, W, z, ct, X, cu, cv, Y, Z, aa, cw, cx, cy, j, cz, cA int64
	var ab, ac, ad, cB, cC, cD, cE, cF, cG, cH, ae, cI, cJ, cK, cL, af int64
	var cM, cN, cO, cP, cQ, cR, ag, ah, cS, cT, ai, cU, cV, cW, cX, cY int64
	var aj, ak, cZ, c0, c1, c2, al, am, c3, c4, c5, c6, an, c7, c8, c9 int64
	var da, ao, ap, aq, ar, db, dc, dd, de, df, dg, dh, di, as, at, A int64
	var au, av, aw, ax, dj, dk, ay, az, dl, dm, dn, do, e, aA, aB, dp int64
	var dq, dr, ds, dt, du, dv, dw, aC, dx, dy, dz, dA, dB, aD, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, aE, aF int64
	var dK, k, f, dL, B, dM, dN, dO, aG, s, dP, o, dQ, aH, dR, dS float64
	var dT, aI, aJ, t, dU, aK, l, aL, C, aM, dV, i, aN, D, aO, dW float64
	var aP, aQ, aR, aS, dX, aT, dY, aU, dZ, d0, d1, aV, n, aW, E, aX float64
	var aY, aZ float64
	_, _, _ = a4, a5, bl
	a0 = m.G0
	b = a0 - 5296
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+1184)) < 131073 {
		goto k
	}
	Fn1438(m, b+1184)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	d = 0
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
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b2
	Fn3828(m, b+1152, b+848, 147904, 1166264)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b3
	U = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	u = base.I32_trunc_sat_f64_u(dK)
	V = U & 4294967295
	if V != 7 {
		goto A
	}
	if u == 0 {
		goto l
	}
A:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	p = v + u
	c = v + l1
	k = base.F64_convert_i32_u(l1)
	q = base.I32_wrap_i64(V)
	a4 = base.B2i32(q != 72)
	a5 = base.B2i32(33030144 <= uint32(b+3232))
	f = float64(0)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = f
	if q != 72 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	y = 1
	B = base.F64_convert_i32_u(a6)
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = B
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if b7 != 1 {
		goto m
	}
	if y != 1 {
		goto m
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_lt(dM, B) != 0 {
		goto n
	}
l:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dw
	Fn3828(m, b+3232, b+784, 147848, 1241576)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aC
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dx
	if aC == 1 {
		R = b + 1152
		goto E
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dz
	Fn1534(m, b+3232, b+768)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	R = b + 3232
E:
	n = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
G:
	if T&13886 == 0 {
		goto o
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dB
	Fn3828(m, b+3232, b+752, 145080, 1241648)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aD
	*(*float64)(unsafe.Add(a, uint32(l3))) = aY
	if base.I32_wrap_i64(aD) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aY) == 0 {
		goto o
	}
f:
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dH
	Fn62(m, b+3232, l1, b+736, b+720, b+704)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dJ
	Fn3828(m, b+3232, b+688, 148128, 1241720)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aE
	*(*float64)(unsafe.Add(a, uint32(l3))) = aZ
	if base.I32_wrap_i64(aE) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(aZ) != 0 {
		goto f
	}
o:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 5296
	return
a:
	return
C:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b5
	Fn2476(m, b+3232, b+832)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	dL = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	y = b6
	B = dL
	goto D
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = f
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cf
	if q != 72 {
		goto H
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(f)
I:
	if 2147483646 < uint32(g) {
		goto q
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(ba) <= uint32(g) {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bb) <= uint32(g) {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(v+bc+g<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = h
h:
	z = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ct
	if base.I32_wrap_i64(z) != 0 {
		Y = z
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(u)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = X
	cu = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cu
	Fn2168(m, b+1072, b+576, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	Y = cv
K:
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Z = Y
	aG = dO
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aG
	if 33030144 <= uint32(b+3232) {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bh-(b+3232)) < 131073 {
		goto r
	}
	Fn1438(m, b+3232)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
r:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(bj)
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = -4615739258092021350
	x = l3
M:
	aa = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	cw = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cw
	if base.I32_wrap_i64(aa) != 7 {
		goto N
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(dP) == 0 {
		goto s
	}
N:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cy
	Fn3828(m, b+1088, b+560, 86328, 1166336)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	j = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if j != 1 {
		goto O
	}
	if base.F64_eq(o, float64(27)) != 0 {
		goto t
	}
	if base.F64_eq(o, float64(5)) != 0 {
		goto u
	}
	if base.F64_eq(o, float64(3)) != 0 {
		goto c
	}
	if base.F64_eq(o, float64(4)) != 0 {
		goto c
	}
i:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ds
	Fn3828(m, b+3232, b+448, 5712, 1166768)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = du
	x = b + 1088
	goto M
m:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cb
	a8 = Fn3822(m, b+816, b+800)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != -1 {
		goto l
	}
	goto n
g:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = W
	goto h
j:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	dN = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	Z = cs
	aG = dN
	goto L
H:
	if q&-129 != 67 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cn
	Fn1690(m, b+3232, b+640, b+624)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
p:
	if base.F64_gt(f, float64(0)) != 0 {
		goto Q
	}
	F = 0
R:
	g = F
	goto I
Q:
	F = -1
	goto R
q:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cj
	Fn2482(m, b+3232, b+608, b+592)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto j
J:
	if h&4398046511104 != 0 {
		G = b + 3232
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
P:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	Fn2482(m, b+3232, b+672, b+656)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto j
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = k
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
	if bv != 7 {
		goto S
	}
	dU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(dU) == 0 {
		goto T
	}
S:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	Fn376(m, b+3232, l1, b+432, b+416, b+400)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ag = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = k
	bx = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(bx)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = ah
	Fn3745(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = k
	by = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(by)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = ah
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cT
	Fn3828(m, b+3232, b+384, 122232, 1240136)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ai
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	aK = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = base.I64_extend_i32_u(H) & 255
	if ai == 1 {
		I = b + 1088
		goto U
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	Fn1534(m, b+3232, b+368)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	I = b + 3232
U:
	l = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
W:
	if H&255 == 1 {
		i = aK
		goto X
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cY
	Fn1534(m, b+5280, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	i = dV
X:
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
Z:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	if bC != 1 {
		goto aa
	}
	dW = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	if base.F64_eq(dW, base.F64_convert_i32_s(N&K)) != 0 {
		goto b
	}
aa:
	aP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aP
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ak
	if aj != ak {
		goto ab
	}
	if base.F64_ge(aP, float64(0)) != 0 {
		goto v
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.I64_extend_i32_u(w) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = 0
	P = w & 255
	if P != 1 {
		goto ac
	}
	if base.F64_ge(s, float64(0)) == 0 {
		goto d
	}
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(bK)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = s
d:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn3828(m, b+3232, b+144, 146928, 1241360)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = A
	au = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = au
	av = A & 4294967295
	if av != 7 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Q = base.I32_trunc_sat_f64_u(d1)
	if Q != 0 {
		goto ae
	}
	aV = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aV
	if Q != 0 {
		goto w
	}
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if bP == 0 {
		goto ah
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ay
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = az
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	Fn1570(m, b+3232, b+96, 5712, b+80, 1241504, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = do
	f = base.F64_add(f, float64(1))
	goto B
e:
	bu = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = t
	goto s
x:
	Fn3745(m, l1)
	a = m.M
	t = aJ
	goto e
u:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	Fn3828(m, b+3232, b+512, 146200, 1166552)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cL
	dT = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = dT
	af = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(af)
	aI = float64(0)
	if uint32(base.I32_wrap_i64(af)) < 3 {
		t = aI
		goto e
	}
	aJ = aI
	goto x
t:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cC
	Fn3828(m, b+3232, b+496, 86568, 1166408)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = dR
	if 33030144 <= uint32(b+3232) {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bp-(b+3232)) < 131073 {
		goto y
	}
	Fn1438(m, b+3232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
y:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cF
	br = Fn3808(m, b+480, 147920, 4)
	a = m.M
	if br == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = k
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	Fn3828(m, b+3232, b+464, 146200, 1166480)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = dS
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto ai
	}
	Fn3745(m, l1)
	a = m.M
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = k
	t = float64(0)
	goto e
c:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cA
	Fn3828(m, b+3232, b+544, 146200, 1166624)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	Fn3828(m, b+3232, b+528, 95008, 1166696)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = dQ
	aH = float64(1)
	if 3 <= uint32(base.I32_wrap_i64(ad)) {
		aJ = aH
		goto x
	}
	t = aH
	goto e
O:
	r = base.I32_trunc_sat_f64_u(o)
	bl = base.B2i32(base.I32_wrap_i64(j) != 1)
	if base.I32_wrap_i64(j) != 1 {
		goto aj
	}
	if r == 27 {
		goto t
	}
aj:
	if base.I32_wrap_i64(j) != 1 {
		goto ak
	}
	if r == 5 {
		goto u
	}
ak:
	if base.I32_wrap_i64(j) != 1 {
		goto al
	}
	if r == 3 {
		goto c
	}
al:
	if base.I32_wrap_i64(j) != 1 {
		goto i
	}
	if r != 4 {
		goto i
	}
	goto c
ah:
	Fn3716(m, 42, 85048)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3716(m, 42, 85048)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	aA = 4684322780215246848
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn1520(m, b+976, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = dq
	Fn3714(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		J = 0
		goto an
	}
	aL = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aL)), l)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ao
	}
	aM = C
ap:
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aM))
an:
	K = J
	goto W
ao:
	aM = base.F64_add(C, aL)
	goto ap
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		L = 0
		goto aq
	}
	aN = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aN)), i)
	if base.F64_lt(D, float64(0)) != 0 {
		goto ar
	}
	aO = D
as:
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aO))
aq:
	N = L
	goto Z
ar:
	aO = base.F64_add(D, aN)
	goto as
v:
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = aQ
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = am
	if al != am {
		goto at
	}
	if base.F64_ge(aQ, float64(0)) != 0 {
		goto z
	}
	goto b
ab:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	bD = Fn3822(m, b+336, b+320)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 < bD {
		goto b
	}
	goto v
z:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = an
	aR = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aR
	aS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = aS
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(O) & 255
	if an == 1 {
		aT = aR
		goto au
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	Fn1534(m, b+3232, b+272)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aT = dX
au:
	if O&255 == 1 {
		aU = aS
		goto av
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = da
	Fn1534(m, b+5280, b+256)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	aU = dY
av:
	if base.F64_gt(base.F64_sub(aT, aU), float64(0.05)) == 0 {
		goto b
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dZ
	d0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = k
	ao = 4684794195825655808
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ap
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ar
	db = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	Fn1046(m, b+3232, l1, b+240, b+224, b+208, b+192)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
at:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	bF = Fn3822(m, b+304, b+288)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if 0 < bF {
		goto b
	}
	goto z
ac:
	df = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	bL = Fn3822(m, b+176, b+160)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if 0 < bL {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = s
	if uint32(P) < 3 {
		goto d
	}
	Fn3745(m, l1)
	a = m.M
	goto d
w:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ax
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	Fn1570(m, b+3232, b+128, 5712, b+112, 1241432, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ag
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 4607182418800017408
	if av == 0 {
		goto am
	}
	goto w
ae:
	aV = float64(1)
	goto af
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		S = 0
		goto aw
	}
	aW = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aW)), n)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ax
	}
	aX = E
ay:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aX))
aw:
	T = S
	goto G
ax:
	aX = base.F64_add(E, aW)
	goto ay
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, X, o, i, Y, Z, aa, p, q, r, ab int32
	var ac, ad, ae, af, ag, ah, ai, s, t, u, aj, g, ak, al, v, w int32
	var x, am, h int32
	var c, an, ao, ap, aq, ar, as, y, z, at, au, av, aw, ax, A, ay int64
	var az, aA, aB, aC, B, aD, aE, C, aF, aG, aH, aI, aJ, D, E, aK int64
	var aL, aM, aN, aO, F, aP, aQ, aR, aS, aT, G, H, aU, aV, aW, aX int64
	var aY, I, aZ, a0, a1, a2, a3 int64
	var j, J, d, K, k, L, N, a4, a5, a6, e, O, l, P, f, Q float64
	var n, R float64
	S = m.G0
	b = S - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+512)) < 131073 {
		goto c
	}
	Fn1438(m, b+512)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aq
	Fn1570(m, b+2560, b+336, 46744, b+320, 1380032, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	o = X + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	j = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(i) & 255
	if 1 < uint32((i+-1)&255) {
		goto i
	}
	J = float64(0)
	if base.F64_gt(j, J)|base.F64_lt(j, J) != 1 {
		goto b
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aC
	Fn3828(m, b+2560, b+288, 146928, 1380176)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l4))) = N
	if base.I32_wrap_i64(B) != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto l
	}
k:
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aE
	Fn3828(m, b+2560, b+272, 46744, 1380248)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	C = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l4))) = a4
	if C != 1 {
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aF != 1 {
		goto d
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_lt(a5, a6) != 0 {
		goto e
	}
	g = l4
f:
	aS = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	h = b + 496
g:
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 2576
	return
a:
	return
h:
	Fn3716(m, 42, 85048)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	z = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = z
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn1788(m, b+480, b+64, b+48, -1554927784)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if av == 1 {
		p = b + 480
		goto m
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	Fn1534(m, b+2560, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = b + 2560
m:
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
o:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(r | 1048576)
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1570(m, b+496, b+16, 48512, b, 1380104, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = l3
	goto g
i:
	if i&255 == 0 {
		goto b
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	Y = Fn3702(m, b+304)
	a = m.M
	if Y != 0 {
		goto j
	}
	goto b
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		q = 0
		goto p
	}
	K = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), K)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto q
	}
	L = k
r:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
p:
	r = q
	goto o
q:
	L = base.F64_add(k, K)
	goto r
l:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	H = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	aU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn1788(m, b+464, b+144, b+128, -1554927784)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aW == 1 {
		v = b + 464
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	Fn1534(m, b+352, b+112)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = b + 352
s:
	f = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
u:
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_s(x | 134217730)
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1570(m, b+2560, b+96, 48512, b+80, 1380392, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = l3
	goto g
e:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	E = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	Fn1788(m, b+464, b+224, b+208, -1554927784)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aM == 1 {
		s = b + 464
		goto v
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aO
	Fn1534(m, b+2560, b+192)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = b + 2560
v:
	e = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
x:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(u | 2)
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	Fn1570(m, b+480, b+176, 48512, b+160, 1380320, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = l3
	goto f
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aJ
	af = Fn3822(m, b+256, b+240)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		g = l4
		goto f
	}
	goto e
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		t = 0
		goto y
	}
	O = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), O)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto z
	}
	P = l
A:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
y:
	u = t
	goto x
z:
	P = base.F64_add(l, O)
	goto A
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		w = 0
		goto B
	}
	Q = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), Q)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto C
	}
	R = n
D:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
B:
	x = w
	goto u
C:
	R = base.F64_add(n, Q)
	goto D
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bh, a, bi, bj, Q, o, R, bk, S, A, bl, bm, bn, bo, bp, s int32
	var bq, br, bs, bt, bu, bv, bw, T, bx, U, V, W, X, by, bz, bA int32
	var bB, Y, Z, aa, bC, bD, bE, bF, bG, ab, bH, ac, bI, bJ, bK, bL int32
	var bM, bN, ad, bO, ae, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, af, ag, B, x, b4, b5, b6, b7, w, b8, ah, y int32
	var ai, aj, b9, ca, ak, al, cb, cc, cd, ce, cf, C, cg, ch, ci, cj int32
	var ck int32
	var c, am, d, i, h, cl, cm, D, an, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, n, cB, ao, cC, cD, ap, aq, cE, cF int64
	var ar, as, cG, cH, at, au, cI, cJ, av, aw, cK, cL, ax, cM, cN, cO int64
	var cP, cQ, cR, E, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, ay, az, c6, z, aA, aB, aC, p, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, aD, q, dj, dk, dl, dm, aE, aF, dn, do int64
	var aG, F, dp, dq, dr, aH, aI, ds, dt, G, du, dv, dw, aJ, aK, dx int64
	var dy, aL, aM, dz, dA, aN, aO, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, aP, aQ, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, f, j, k, d1, d2, H, aR, I, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, aS, aT, aU, l, aV, aW, eh int64
	var ei int64
	var aX, aY, J, K, e, r, t, u, aZ, L, a0, ej, a1, a2, v, a3 float64
	var N, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, O, be, g, bf, ek float64
	var P, bg float64
	_, _ = bq, bF
	bh = m.G0
	a = bh - 3696
	m.G0 = a
	if 33030144 <= uint32(a+1648) {
		goto e
	}
	bi = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bi-(a+1648)) < 131073 {
		goto e
	}
	Fn1438(m, a+1648)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	Q = *(*int32)(unsafe.Add(b, _consts[1]))
	o = Q + l1
	aX = *(*float64)(unsafe.Add(b, uint32(o)+uint32(_consts[25])))
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[26]))))
	if R != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(aX) == 0 {
		aT = c
		bg = aY
		goto f
	}
r:
	bk = *(*int32)(unsafe.Add(b, _consts[27]))
	S = bk + 1006
	J = base.F64_convert_i32_u(l1)
	am = 0
	K = aX
	d = c
	e = aY
	A = R
	i = am
	h = am
g:
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = J
	cl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cm
	D = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = D
	an = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = D
	Fn3828(m, a+1616, a+1072, 146928, 1488824)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = co
	bm = *(*int32)(unsafe.Add(b, uint32(a)+1608))
	if bm != 9 {
		goto s
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cq
	Fn2007(m, a+1360, a+1040)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cs
t:
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cA
	Fn3828(m, a+1360, a+1024, 86328, 1488968)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = n
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cB
	r = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if n != 1 {
		goto u
	}
	if base.F64_eq(r, float64(0)) != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	if base.F64_eq(r, float64(11)) != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	if base.F64_eq(r, float64(15)) != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	if base.F64_eq(r, float64(1)) != 0 {
		goto h
	}
	if base.F64_eq(r, float64(3)) != 0 {
		goto i
	}
	if base.F64_eq(r, float64(5)) != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	if base.F64_ne(r, float64(26)) != 0 {
		goto c
	}
	f = d
	g = e
	j = i
	k = h
b:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d2
	Fn3828(m, a+1360, a+64, 148128, 1491920)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = H
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = H
	bf = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	I = H & 4294967295
	if I != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(bf) == 0 {
		goto w
	}
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = g
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d4
	Fn3828(m, a+1360, a+48, 5712, 1491992)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = d6
	cd = *(*int32)(unsafe.Add(b, uint32(a)+1624))
	if cd == 0 {
		goto x
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ea
	Fn1570(m, a+1360, a+32, 5712, a+16, 1492064, 1)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = J
	*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[26]))) = uint8(I)
	*(*float64)(unsafe.Add(b, uint32(o)+uint32(_consts[25]))) = bf
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto j
	}
	Fn3745(m, l1)
	b = m.M
j:
	aU = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aU
	*(*int64)(unsafe.Add(b, uint32(l0))) = aU
	m.G0 = a + 3696
	return
a:
	return
x:
	Fn3716(m, 42, 85048)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = e
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = l
	aV = 4686375018668490752
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aV
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = l
	Fn1520(m, a+1152, a+496, a+480, a+464, a+448)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ei
	Fn3714(m, a+432)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = e
	Fn3716(m, 42, 85048)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = e
	Fn3716(m, 42, 85048)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aT
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = bg
	goto j
k:
	aT = f
	bg = g
	goto f
s:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cu
	Fn3828(m, a+1360, a+1056, 48512, 1488896)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cw
	goto t
l:
	if al&1024 != 0 {
		goto y
	}
	f = d
	g = e
	j = i
	k = h
	goto b
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		ak = 0
		goto C
	}
	bd = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), bd)), t)
	if base.F64_lt(O, float64(0)) != 0 {
		goto D
	}
	be = O
E:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
C:
	al = ak
	goto l
F:
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = F
	dp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dp
	if 1 < uint64(F+-1) {
		goto G
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(l2)))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto m
	}
d:
	G = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = G
	du = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = du
	if 1 < uint64(G+-1) {
		goto H
	}
	bb = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto n
	}
	f = d
	g = e
	j = i
	k = h
	goto b
i:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if cZ == 1 {
		Y = a + 1552
		goto I
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c1
	Fn1534(m, a+1360, a+416)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Y = a + 1360
I:
	v = *(*float64)(unsafe.Add(b, uint32(Y)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
K:
	if aa&1024 == 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c3
	Fn3828(m, a+1536, a+400, 146200, 1490624)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c5
	Fn3828(m, a+1520, a+384, 95008, 1490696)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ay
	Fn3828(m, a+1504, a+368, 94944, 1490768)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c6
	z = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = z
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	bF = base.B2i32(z != 1)
	if z != 1 {
		goto o
	}
	if base.F64_ne(a5, float64(9)) != 0 {
		goto o
	}
	if i == 6 {
		aB = d
		a6 = e
		aC = h
		goto L
	}
	bG = 0
	ab = Fn3696(m, bG, 6)
	b = m.M
	bH = *(*int32)(unsafe.Add(b, _consts[1]))
	ac = ab + bH
	*(*int32)(unsafe.Add(b, uint32(ac)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(ac))) = S
	aA = 6
	aB = aA
	a6 = base.F64_convert_i32_u(ab)
	aC = aA
L:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = p
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = p
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = da
	Fn580(m, a+1360, a+352, l1, a+336, a+320, a+304)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	f = aB
	g = a6
	j = 6
	k = aC
	goto b
h:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if cP == 1 {
		U = a + 1552
		goto M
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cR
	Fn1534(m, a+1360, a+128)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	U = a + 1360
M:
	u = *(*float64)(unsafe.Add(b, uint32(U)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
O:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 2
	X = int32(uint32(W)>>10) & 1
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(X)
	if X == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 2
	by = *(*int32)(unsafe.Add(b, uint32(a)+1576))
	ej = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(base.B2i32(by != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ej) != 0))
P:
	E = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = E
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = cS
	if 1 < uint64(E+-1) {
		goto Q
	}
	a1 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto p
	}
	f = d
	g = e
	j = i
	k = h
	goto b
c:
	ao = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ao
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cD
	ap = 4628293042053316608
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	br = Fn3826(m, a+1008, a+992)
	b = m.M
	if br != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	aq = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aq
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cF
	ar = 4618441417868443648
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aq
	bs = Fn3826(m, a+976, a+960)
	b = m.M
	if bs != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	as = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = as
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cH
	at = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = as
	bt = Fn3826(m, a+944, a+928)
	b = m.M
	if bt != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = au
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cJ
	av = 4625478292286210048
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = au
	bu = Fn3826(m, a+912, a+896)
	b = m.M
	if bu != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	aw = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = aw
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cL
	ax = 4629137466983448576
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aw
	bv = Fn3826(m, a+880, a+864)
	b = m.M
	if bv != 0 {
		goto F
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if cM == 1 {
		T = a + 1552
		goto R
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cO
	Fn1534(m, a+1360, a+512)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	T = a + 1360
R:
	t = *(*float64)(unsafe.Add(b, uint32(T)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
	goto l
u:
	s = base.I32_trunc_sat_f64_u(r)
	bq = base.B2i32(base.I32_wrap_i64(n) != 1)
	if base.I32_wrap_i64(n) != 1 {
		goto S
	}
	if s == 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
S:
	if base.I32_wrap_i64(n) != 1 {
		goto T
	}
	if s == 11 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
T:
	if base.I32_wrap_i64(n) != 1 {
		goto U
	}
	if s == 15 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
U:
	if base.I32_wrap_i64(n) != 1 {
		goto V
	}
	if s == 1 {
		goto h
	}
V:
	if base.I32_wrap_i64(n) != 1 {
		goto W
	}
	if s == 3 {
		goto i
	}
W:
	if base.I32_wrap_i64(n) != 1 {
		goto X
	}
	if s == 5 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
X:
	if base.I32_wrap_i64(n) != 1 {
		goto c
	}
	if s == 26 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	goto c
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		V = 0
		goto Y
	}
	aZ = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), aZ)), u)
	if base.F64_lt(L, float64(0)) != 0 {
		goto Z
	}
	a0 = L
aa:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
Y:
	W = V
	goto O
Z:
	a0 = base.F64_add(L, aZ)
	goto aa
p:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cY
	Fn482(m, a+1360, l1, a+96, a+80)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	f = d
	g = e
	j = i
	k = h
	goto b
Q:
	if E == 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cU
	bz = Fn3702(m, a+112)
	b = m.M
	if bz == 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	goto p
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		Z = 0
		goto ab
	}
	a3 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), a3)), v)
	if base.F64_lt(N, float64(0)) != 0 {
		goto ac
	}
	a4 = N
ad:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
ab:
	aa = Z
	goto K
ac:
	a4 = base.F64_add(N, a3)
	goto ad
o:
	if z != 1 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	if base.F64_ne(a5, float64(1)) != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dc
	Fn3828(m, a+1472, a+288, 155192, 1491344)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = de
	bK = Fn3808(m, a+272, 207640, 4)
	b = m.M
	if bK != 0 {
		goto q
	}
	df = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dg
	bL = Fn3808(m, a+256, 160640, 4)
	b = m.M
	if bL != 0 {
		goto q
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = di
	bM = Fn3808(m, a+240, 207648, 4)
	b = m.M
	if bM == 0 {
		goto ae
	}
q:
	if h == 6 {
		aD = d
		a7 = e
		goto af
	}
	bN = 0
	ad = Fn3696(m, bN, 6)
	b = m.M
	bO = *(*int32)(unsafe.Add(b, _consts[1]))
	ae = ad + bO
	*(*int32)(unsafe.Add(b, uint32(ae)+4)) = l1
	*(*int32)(unsafe.Add(b, uint32(ae))) = S
	aD = 6
	a7 = base.F64_convert_i32_u(ad)
af:
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = q
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dm
	Fn580(m, a+1360, a+224, l1, a+208, a+192, a+176)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aE = 6
	f = aD
	g = a7
	j = aE
	k = aE
	goto b
ae:
	bQ = *(*int32)(unsafe.Add(b, uint32(a)+1592))
	if bQ == 0 {
		goto A
	}
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aF
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = do
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aF
	Fn1570(m, a+1456, a+160, 148600, a+144, 1491416, 1)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = d
	g = e
	j = i
	k = h
	goto b
m:
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aH
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aH
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dt
	bT = Fn3826(m, a+832, a+816)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = 2
	if bT != 0 {
		goto ag
	}
	ba = float64(1)
ah:
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = ba
	goto d
G:
	if F == 0 {
		goto d
	}
	dq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dr
	bS = Fn3702(m, a+848)
	b = m.M
	if bS == 0 {
		goto d
	}
	goto m
ag:
	ba = float64(0)
	goto ah
n:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aK
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aJ
	Fn3828(m, a+1360, a+784, 158616, 1491488)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aL
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = dA
	Fn3828(m, a+1360, a+768, 146200, 1491560)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aO
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aN
	Fn561(m, a+1600, l1, a+752, a+736)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dE
	Fn3828(m, a+1440, a+720, 158616, 1491632)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dG
	Fn3828(m, a+1424, a+704, 6328, 1491704)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dI
	Fn3828(m, a+1408, a+688, 171656, 1491776)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dM
	Fn563(m, a+1568, l1, a+672, a+656)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dO
	b2 = Fn3808(m, a+640, 171576, 4)
	b = m.M
	if b2 != 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(a)+1592))
	af = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(af<<1)+uint32(_consts[29]))))
	B = af * 12
	x = *(*int32)(unsafe.Add(b, uint32(B)+uint32(_consts[30])))
	b4 = *(*int32)(unsafe.Add(b, uint32(B)+uint32(_consts[31])))
	if uint32(b4) <= uint32(x) {
		goto ai
	}
	*(*int32)(unsafe.Add(b, uint32(B)+uint32(_consts[30]))) = x + ag
	b5 = *(*int32)(unsafe.Add(b, _consts[32]))
	b6 = 72
	*(*uint8)(unsafe.Add(b, uint32(b5+int32(uint32(x)>>4)))) = uint8(b6)
	w = x
aj:
	b8 = 0
	ah = *(*int32)(unsafe.Add(b, _consts[1]))
	y = ah + w
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = b8
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = 4
	ai = w + 16
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = ai
	*(*int32)(unsafe.Add(b, uint32(y))) = 0
	base.MemoryFill(m, ah+ai, int32(0), int32(32))
	aj = 0
	*(*int32)(unsafe.Add(b, uint32(Q+w))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(w)
	if b3 == aj {
		goto z
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dS
	Fn1570(m, a+1376, a+624, 148144, a+608, 1491848, 1)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aP
	aQ = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aQ
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aP
	Fn565(m, a+1360, l1, a+592, a+576, a+560, a+544, a+528)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = d
	g = e
	j = i
	k = h
	goto b
H:
	if G == 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dw
	bU = Fn3702(m, a+800)
	b = m.M
	if bU == 0 {
		f = d
		g = e
		j = i
		k = h
		goto b
	}
	goto n
ai:
	b7 = Fn3718(m, ag, 72)
	b = m.M
	w = b7
	goto aj
D:
	be = base.F64_add(O, bd)
	goto E
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = J
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a))) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ee
	Fn3828(m, a+1360, a, 5712, 1492136)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eg
	ek = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	*(*float64)(unsafe.Add(b, uint32(o)+uint32(_consts[25]))) = ek
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[26]))) = uint8(aS)
	if uint32(base.I32_wrap_i64(aS)) < 3 {
		goto ak
	}
	Fn3745(m, l1)
	b = m.M
ak:
	P = *(*float64)(unsafe.Add(b, uint32(o)+uint32(_consts[25])))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[26]))))
	if C != 7 {
		K = P
		d = f
		e = g
		A = C
		i = j
		h = k
		goto g
	}
	if base.I32_trunc_sat_f64_u(P) != 0 {
		K = P
		d = f
		e = g
		A = C
		i = j
		h = k
		goto g
	}
	goto k
	goto k
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, aW, aX, d, aY, c, aZ, a0, a1, g, a2, a3, a4, a5, a6 int32
	var a7, h, a8, a9, ba, bb, i, bc, bd, be, bf, j, bg, bh, bi, bj int32
	var bk, bl, bm, bn, k, bo, bp, bq, br, bs, bt, bu, l, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, n, bK, bL, bM int32
	var o, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4 int32
	var e, q, r, b5, b6, s, t, b7, b8, u, v, b9, ca, w, x, cb int64
	var cc, y, z, cd, ce, A, B, cf, cg, C, D, ch, ci, E, F, cj int64
	var ck, G, H, cl, cm, I, J, cn, co, K, L, cp, cq, N, O, cr int64
	var cs, P, Q, ct, cu, R, S, cv, cw, T, U, cx, cy, V, W, cz int64
	var cA, X, Y, cB, cC, Z, aa, cD, cE, ab, ac, cF, cG, ad, ae, cH int64
	var cI, af, ag, cJ, cK, ah, ai, cL, cM, aj, ak, cN, cO, al, am, cP int64
	var cQ, an, ao, cR, cS, ap, aq, cT, cU, ar, as, cV, cW, at, au, cX int64
	var cY, av, aw, cZ, c0, ax, ay, c1, c2, az, aA, c3, c4, c5, c6, c7 int64
	var c8, aB, aC, c9, da, aD, aE, db, dc, aF, aG, dd, de, aH, aI, df int64
	var dg, aJ, aK, dh, di, dj, dk, f, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, aL, aM, du, dv, dw, dx, dy, dz, aN, aO, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, aP, aQ, dK, dL, dM, dN, dO, dP, aR, aS, dQ int64
	var dR, dS, dT, dU, dV int64
	var dW, aT, aU float64
	aV = m.G0
	b = aV - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+2112)) < 131073 {
		goto f
	}
	Fn1438(m, b+2112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d|128 != 195 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = aY + base.I32_trunc_sat_f64_u(dW)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aZ + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	case 9:
		goto p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 4160
	return
c:
	return
b:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dT
	Fn3828(m, b+2096, b, 102040, 1548584)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
	goto d
q:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aR
	aS = 4684965169883774976
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aS
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aR
	b3 = Fn3809(m, b+96, b+80)
	a = m.M
	if b3 != 0 {
		goto b
	}
	goto a
r:
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aP
	aQ = 4686577328808001536
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aQ
	dK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aP
	b1 = Fn3809(m, b+1392, b+1376)
	a = m.M
	if b1 == 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dN
	Fn3828(m, b+2096, b+1360, 102016, 1549088)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto d
s:
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dH
	Fn3828(m, b+2096, b+1408, 101976, 1549016)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dJ
	goto d
t:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aN
	aO = 4681655090128355328
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aO
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	bY = Fn3809(m, b+560, b+544)
	a = m.M
	if bY == 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dD
	Fn3828(m, b+2096, b+528, 101992, 1548944)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	goto d
u:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aL
	aM = 4684959397447729152
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aM
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aL
	bW = Fn3809(m, b+1168, b+1152)
	a = m.M
	if bW == 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dx
	Fn3828(m, b+2096, b+1136, 102064, 1548800)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto d
v:
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aJ
	aK = 4682976153349128192
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aK
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aJ
	bS = Fn3809(m, b+1344, b+1328)
	a = m.M
	if bS == 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dk
	Fn3828(m, b+2096, b+1312, 101960, 1548656)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dl
	if 1 < uint64(f+-1) {
		goto w
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		goto e
	}
g:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto d
x:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aH
	aI = 4686569082470793216
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aI
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aH
	bR = Fn3809(m, b+192, b+176)
	a = m.M
	if bR == 0 {
		goto a
	}
	goto b
h:
	if d != 195 {
		goto y
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = bP
z:
	switch p&65535 + -97 {
	case 0:
		goto s
	default:
		goto a
	case 15:
		goto b
	}
k:
	if d != 195 {
		goto A
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = bL
B:
	switch o&65535 + -102 {
	case 0:
		goto v
	default:
		goto a
	case 7:
		goto C
	case 8:
		goto r
	}
o:
	if d != 195 {
		goto D
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	n = bI
E:
	if n != 102 {
		goto a
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aB
	aC = 4686576229296373760
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aC
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aB
	bK = Fn3809(m, b+1200, b+1184)
	a = m.M
	if bK != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto F
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = bt
G:
	switch l&65535 + -100 {
	case 0:
		goto H
	default:
		goto a
	case 4:
		goto I
	case 8:
		goto u
	case 11:
		goto J
	case 17:
		goto K
	}
j:
	if d != 195 {
		goto L
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = bm
M:
	switch k&65535 + -100 {
	case 0:
		goto N
	default:
		goto a
	case 10:
		goto O
	case 12:
		goto P
	case 20:
		goto Q
	}
m:
	if d != 195 {
		goto R
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = be
S:
	switch j&65535 + -98 {
	case 0:
		goto t
	case 1:
		goto T
	case 2:
		goto U
	default:
		goto a
	case 4:
		goto V
	case 6:
		goto W
	}
p:
	if d != 195 {
		goto X
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = ba
Y:
	switch i&65535 + -98 {
	case 0:
		goto Z
	default:
		goto a
	case 4:
		goto aa
	}
l:
	if d != 195 {
		goto ab
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	h = a6
ac:
	switch h&65535 + -97 {
	case 0:
		goto ad
	default:
		goto a
	case 19:
		goto ae
	}
n:
	if d != 195 {
		goto af
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	g = a0
ag:
	switch g&65535 + -97 {
	case 0:
		goto ah
	default:
		goto a
	case 3:
		goto q
	case 11:
		goto x
	case 18:
		goto ai
	}
af:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = a1
	goto ag
ai:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = u
	v = 4686568532714979328
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = v
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	a4 = Fn3809(m, b+160, b+144)
	a = m.M
	if a4 != 0 {
		goto b
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = w
	x = 4683044323070050304
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = x
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	a5 = Fn3809(m, b+128, b+112)
	a = m.M
	if a5 != 0 {
		goto b
	}
	goto a
ah:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = q
	r = 4686567433203351552
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = r
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	a2 = Fn3809(m, b+64, b+48)
	a = m.M
	if a2 != 0 {
		goto b
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = s
	t = 4686567982959165440
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = t
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	a3 = Fn3809(m, b+32, b+16)
	a = m.M
	if a3 != 0 {
		goto b
	}
	goto a
ab:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = a7
	goto ac
ae:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = A
	B = 4684348343860592640
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = B
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	a9 = Fn3809(m, b+256, b+240)
	a = m.M
	if a9 != 0 {
		goto b
	}
	goto a
ad:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = y
	z = 4686569632226607104
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = z
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	a8 = Fn3809(m, b+224, b+208)
	a = m.M
	if a8 != 0 {
		goto b
	}
	goto a
X:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = bb
	goto Y
aa:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = E
	F = 4686570731738234880
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = F
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	bd = Fn3809(m, b+320, b+304)
	a = m.M
	if bd != 0 {
		goto b
	}
	goto a
Z:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = C
	D = 4686570181982420992
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = D
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	bc = Fn3809(m, b+288, b+272)
	a = m.M
	if bc != 0 {
		goto b
	}
	goto a
R:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = bf
	goto S
W:
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = P
	Q = 4686572930761490432
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Q
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = P
	bk = Fn3809(m, b+512, b+496)
	a = m.M
	if bk != 0 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = R
	S = 4686573480517304320
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = S
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	bl = Fn3809(m, b+480, b+464)
	a = m.M
	if bl != 0 {
		goto b
	}
	goto a
V:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = K
	L = 4686571831249862656
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = L
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	bi = Fn3809(m, b+448, b+432)
	a = m.M
	if bi != 0 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = N
	O = 4686572381005676544
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = O
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = N
	bj = Fn3809(m, b+416, b+400)
	a = m.M
	if bj != 0 {
		goto b
	}
	goto a
U:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = I
	J = 4684962970860519424
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = J
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = I
	bh = Fn3809(m, b+384, b+368)
	a = m.M
	if bh != 0 {
		goto b
	}
	goto a
T:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = G
	H = 4686571281494048768
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = H
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = G
	bg = Fn3809(m, b+352, b+336)
	a = m.M
	if bg != 0 {
		goto b
	}
	goto a
L:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = bn
	goto M
Q:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ab
	ac = 4686574580028932096
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ac
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	bs = Fn3809(m, b+720, b+704)
	a = m.M
	if bs != 0 {
		goto b
	}
	goto a
P:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Z
	aa = 4686574305151025152
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aa
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	br = Fn3809(m, b+688, b+672)
	a = m.M
	if br != 0 {
		goto b
	}
	goto a
O:
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = X
	Y = 4686574030273118208
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Y
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	bq = Fn3809(m, b+656, b+640)
	a = m.M
	if bq != 0 {
		goto b
	}
	goto a
N:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = T
	U = 4682965707988664320
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = U
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	bo = Fn3809(m, b+624, b+608)
	a = m.M
	if bo != 0 {
		goto b
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = V
	W = 4683991002581565440
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = W
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	bp = Fn3809(m, b+592, b+576)
	a = m.M
	if bp != 0 {
		goto b
	}
	goto a
F:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = bu
	goto G
H:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = av
	aw = 4686574854906839040
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aw
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = av
	bE = Fn3809(m, b+832, b+816)
	a = m.M
	if bE != 0 {
		goto b
	}
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ax
	ay = 4686575679540559872
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ay
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	bF = Fn3809(m, b+800, b+784)
	a = m.M
	if bF != 0 {
		goto aj
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = az
	aA = 4686575954418466816
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aA
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	bG = Fn3809(m, b+768, b+752)
	a = m.M
	if bG == 0 {
		goto a
	}
aj:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c6
	Fn3828(m, b+2096, b+736, 102096, 1548872)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto d
I:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ah
	ai = 4684959947203543040
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ai
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ah
	bx = Fn3809(m, b+1120, b+1104)
	a = m.M
	if bx != 0 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aj
	ak = 4684356590197800960
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ak
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aj
	by = Fn3809(m, b+1088, b+1072)
	a = m.M
	if by != 0 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = al
	am = 4684356865075707904
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = am
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = al
	bz = Fn3809(m, b+1056, b+1040)
	a = m.M
	if bz != 0 {
		goto b
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = an
	ao = 4684357139953614848
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ao
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = an
	bA = Fn3809(m, b+1024, b+1008)
	a = m.M
	if bA != 0 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ap
	aq = 4684357414831521792
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aq
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
	bB = Fn3809(m, b+992, b+976)
	a = m.M
	if bB != 0 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ar
	as = 4684357689709428736
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = as
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ar
	bC = Fn3809(m, b+960, b+944)
	a = m.M
	if bC != 0 {
		goto b
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = at
	au = 4684357964587335680
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = au
	cX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	bD = Fn3809(m, b+928, b+912)
	a = m.M
	if bD != 0 {
		goto b
	}
	goto a
K:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = af
	ag = 4686575404662652928
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ag
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = af
	bw = Fn3809(m, b+896, b+880)
	a = m.M
	if bw != 0 {
		goto b
	}
	goto a
J:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ad
	ae = 4686575129784745984
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ae
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	bv = Fn3809(m, b+864, b+848)
	a = m.M
	if bv != 0 {
		goto b
	}
	goto a
D:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = bJ
	goto E
A:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = bM
	goto B
C:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aD
	aE = 4686576779052187648
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aE
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	bN = Fn3809(m, b+1264, b+1248)
	a = m.M
	if bN != 0 {
		goto b
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aF
	aG = 4686577053930094592
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aG
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aF
	bO = Fn3809(m, b+1232, b+1216)
	a = m.M
	if bO != 0 {
		goto b
	}
	goto a
y:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = bQ
	goto z
e:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dp
	Fn3828(m, b+2064, b+1280, 102040, 1548728)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dr
	goto g
w:
	if f == 0 {
		goto e
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dn
	bU = Fn3702(m, b+1296)
	a = m.M
	if bU != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, v, w, aZ, a0, a1, g, d, a2, a3, a4, x int32
	var a5, a6, a7, y, a8, a9, ba, z, bb, bc, bd, A, be, bf, bg, B int32
	var bh, bi, bj, bk, C, bl, bm, bn, bo, D, bp, bq, br, E, bs, bt int32
	var bu, F, bv, bw, bx, i, by, bz, bA, bB, bC, bD, bE, bF, j, bG int32
	var k, bH, h, bI, G, l, bJ, bK, n, bL, bM, o, bN, bO, p, bP int32
	var bQ, bR, bS int32
	var e, bT, bU, H, bV, I, bW, bX, bY, J, bZ, b0, K, b1, b2, b3 int64
	var b4, b5, L, N, b6, b7, O, P, b8, b9, Q, R, ca, cb, S, T int64
	var cc, cd, U, V, ce, cf, W, X, cg, ch, Y, Z, ci, cj, aa, ab int64
	var ck, cl, ac, ad, cm, cn, ae, af, co, cp, ag, ah, cq, cr, cs, ct int64
	var q, cu, cv, cw, ai, cx, cy, cz, aj, ak, cA, cB, cC, cD, r, cE int64
	var cF, cG, cH, cI, s, cJ, cK, cL, cM, cN, al, cO, cP, am, cQ, cR int64
	var an, cS, cT, cU, cV, cW, cX, ao, ap, cY, cZ, c0, c1, c2, c3, aq int64
	var ar, c4, c5, as, at, c6, c7, c8, c9, da, db, au, dc, dd, av, de int64
	var df, aw, dg, dh, ax, di, dj, dk, dl, dm, dn, ay, do, dp, az, dq int64
	var dr, aA, ds, dt, aB, f, du, dv, dw, dx, dy, dz int64
	var dA, dB, aC, aD, dC, dD, aE, aF, t, aG, u, aH, aI, aJ, aK, aL float64
	var aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, dE, dF, dG, dH float64
	aV = m.G0
	b = aV - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1584)) < 131073 {
		goto n
	}
	Fn1438(m, b+1584)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bU
	Fn3828(m, b+1552, b+1008, 146200, 1195280)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = H
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bV
	if base.I32_wrap_i64(H) != 7 {
		goto o
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(dA) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 3632
	return
b:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1232)))
	dB = *(*float64)(unsafe.Add(a, uint32(w)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bY
	Fn2482(m, b+1504, b+992, b+976)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(J+-1) {
		goto y
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto g
	}
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b1
	if base.I32_wrap_i64(K) != 7 {
		goto q
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(dC) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	goto p
y:
	if J == 0 {
		goto g
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b0
	a0 = Fn3702(m, b+960)
	a = m.M
	if a0 != 0 {
		goto p
	}
	goto g
q:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	Fn2482(m, b+1568, b+944, b+928)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g|128 != 195 {
		c = float64(0)
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = v + base.I32_trunc_sat_f64_u(dD)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a2 + -7 {
	case 0:
		goto z
	default:
		c = float64(0)
	case 2:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 9:
		goto F
	case 11:
		goto G
	case 13:
		goto H
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	aQ = float64(0)
	if base.F64_gt(c, aQ)|base.F64_lt(c, aQ) != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
c:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ct
	Fn3828(m, b+1216, b+560, 119760, 1195352)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = q
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cu
	if 1 < uint64(q+-1) {
		goto J
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aF = float64(0)
	i = base.F64_gt(aE, aF) | base.F64_lt(aE, aF) ^ 1
r:
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	t = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = t
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cx
	aG = float64(0)
	if base.F64_gt(t, aG)|base.F64_lt(t, aG) != 0 {
		goto K
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cz
	Fn3828(m, b+1216, b+528, 86568, 1195424)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l2))) = ak
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cB
	bz = Fn3808(m, b+512, 100680, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	u = base.F64_convert_i32_s(bz)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = u
	aH = float64(0)
	if base.F64_gt(u, aH)|base.F64_lt(u, aH) != 0 {
		goto L
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cD
	bA = Fn3808(m, b+496, 46760, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_s(bA)
L:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = r
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cE
	if 1 < uint64(r+-1) {
		goto M
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto h
	}
s:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = s
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cJ
	if 1 < uint64(s+-1) {
		goto N
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto i
	}
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(al+-1) {
		goto O
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aN = float64(0)
	j = base.F64_gt(aM, aN) | base.F64_lt(aM, aN) ^ 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(j)
K:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(am+-1) {
		goto P
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aP = float64(0)
	k = base.F64_gt(aO, aP) | base.F64_lt(aO, aP) ^ 1
v:
	c = base.F64_convert_i32_u(k)
	goto a
C:
	if g != 195 {
		goto Q
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = bt
R:
	if F != 111 {
		c = float64(0)
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	ah = 4684584189104750592
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	bv = Fn3809(m, b+912, b+896)
	a = m.M
	if bv == 0 {
		c = float64(0)
		goto a
	}
	goto c
F:
	if g != 195 {
		goto S
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = bq
T:
	if E != 111 {
		c = float64(0)
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	af = 4684583364471029760
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	bs = Fn3809(m, b+880, b+864)
	a = m.M
	if bs != 0 {
		goto c
	}
	c = float64(0)
	goto a
A:
	if g != 195 {
		goto U
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bn
V:
	if D != 111 {
		c = float64(0)
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ac
	ad = 4684582814715215872
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ad
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	bp = Fn3809(m, b+848, b+832)
	a = m.M
	if bp != 0 {
		goto c
	}
	c = float64(0)
	goto a
G:
	if g != 195 {
		goto W
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bj
X:
	if C != 111 {
		c = float64(0)
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	Z = 4684581165447774208
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	bl = Fn3809(m, b+816, b+800)
	a = m.M
	if bl != 0 {
		goto c
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	ab = 4684581990081495040
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ab
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	bm = Fn3809(m, b+784, b+768)
	a = m.M
	if bm != 0 {
		goto c
	}
	c = float64(0)
	goto a
B:
	if g != 195 {
		goto Y
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bf
Z:
	if B != 111 {
		c = float64(0)
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	V = 4684580065936146432
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = V
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	bh = Fn3809(m, b+752, b+736)
	a = m.M
	if bh != 0 {
		goto c
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	X = 4684580615691960320
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = X
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	bi = Fn3809(m, b+720, b+704)
	a = m.M
	if bi != 0 {
		goto c
	}
	c = float64(0)
	goto a
H:
	if g != 195 {
		goto aa
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bc
ab:
	if A != 111 {
		c = float64(0)
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	T = 4684579241302425600
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = T
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	be = Fn3809(m, b+688, b+672)
	a = m.M
	if be != 0 {
		goto c
	}
	c = float64(0)
	goto a
D:
	if g != 195 {
		goto ac
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = a9
ad:
	if z != 111 {
		c = float64(0)
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Q
	R = 4684578416668704768
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = R
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	bb = Fn3809(m, b+656, b+640)
	a = m.M
	if bb != 0 {
		goto c
	}
	c = float64(0)
	goto a
E:
	if g != 195 {
		goto ae
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = a6
af:
	if y != 111 {
		c = float64(0)
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	P = 4684577592034983936
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = P
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	a8 = Fn3809(m, b+624, b+608)
	a = m.M
	if a8 != 0 {
		goto c
	}
	c = float64(0)
	goto a
z:
	if g != 195 {
		goto ag
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	x = a3
ah:
	if x != 111 {
		c = float64(0)
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = L
	N = 4684344770447802368
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = N
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	a5 = Fn3809(m, b+592, b+576)
	a = m.M
	if a5 != 0 {
		goto c
	}
	c = float64(0)
	goto a
ag:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	x = a4
	goto ah
ae:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = a7
	goto af
ac:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = ba
	goto ad
aa:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bd
	goto ab
Y:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bg
	goto Z
W:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bk
	goto X
U:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bo
	goto V
S:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = br
	goto T
Q:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = bu
	goto R
J:
	if base.B2i32(q == 0) != 0 {
		i = 1
		goto r
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	bx = Fn3702(m, b+544)
	a = m.M
	i = base.B2i32(bx == 0)
	goto r
h:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	bC = Fn3808(m, b+464, 148976, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_s(bC)
	goto s
M:
	if r == 0 {
		goto h
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	bB = Fn3702(m, b+480)
	a = m.M
	if bB != 0 {
		goto s
	}
	goto h
i:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	bE = Fn3808(m, b+432, 149792, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_s(bE)
	goto t
N:
	if s == 0 {
		goto i
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	bD = Fn3702(m, b+448)
	a = m.M
	if bD != 0 {
		goto t
	}
	goto i
O:
	if base.B2i32(al == 0) != 0 {
		j = 1
		goto u
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	bF = Fn3702(m, b+416)
	a = m.M
	j = base.B2i32(bF == 0)
	goto u
P:
	if base.B2i32(am == 0) != 0 {
		k = 1
		goto v
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cR
	bG = Fn3702(m, b+400)
	a = m.M
	k = base.B2i32(bG == 0)
	goto v
I:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(an+-1) {
		goto ai
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto w
	}
e:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto f
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if h == 33 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	bI = base.B2i32(h != 6)
	if h != 6 {
		goto ak
	}
	aT = float64(0)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aT
	if bI == 0 {
		goto e
	}
am:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 6 {
		goto j
	}
	dE = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dE) == 0) != 0 {
		goto j
	}
	if l|128 == 195 {
		goto j
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	ap = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	Fn1776(m, b+1216, b+336, b+320)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c1
an:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aq
	ar = 4684584738860564480
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	Fn1721(m, b+1520, b+304, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if n < 6 {
		goto k
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dF) == 0) != 0 {
		goto k
	}
	if n|128 == 195 {
		goto k
	}
	as = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn1776(m, b+1216, b+272, b+256)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c9
ao:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	av = 4684585288616378368
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn1721(m, b+1488, b+240, b+224)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	switch h {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 33:
		goto av
	case 67:
		goto x
	default:
	}
	if h == 195 {
		goto x
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4673071752606121984
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if o < 6 {
		goto l
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dG) == 0) != 0 {
		goto l
	}
	if o|128 == 195 {
		goto l
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aw
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh
	ax = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn1776(m, b+1456, b+192, b+176)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
aw:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dn
	Fn1721(m, b+1440, b+160, b+144)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if p < 6 {
		goto m
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dH) == 0) != 0 {
		goto m
	}
	if p|128 == 195 {
		goto m
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ay
	do = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	az = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn1776(m, b+1424, b+128, b+112)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
ax:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dt
	aB = 4684587487639633920
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1721(m, b+1408, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	du = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	Fn1520(m, b+1072, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	Fn3714(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if an == 0 {
		goto e
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cT
	bH = Fn3702(m, b+384)
	a = m.M
	if bH == 0 {
		goto e
	}
	goto w
aj:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	Fn1907(m, b+1200, b+368)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	G = Fn3808(m, b+352, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	if G != 0 {
		goto ay
	}
	aU = float64(1)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aU
	if G != 0 {
		goto e
	}
	goto am
ak:
	aT = float64(1)
	goto al
ay:
	aU = float64(0)
	goto az
j:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c3
	goto an
k:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = db
	goto ao
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4658498825491578880
	goto d
av:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	Fn1907(m, b+1472, b+208)
	a = m.M
	goto d
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4680518744861048832
	goto d
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4673067354559610880
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4647925921678884864
	goto d
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4680517645349421056
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4641803840935428096
	goto d
l:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dj
	goto aw
m:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dr
	goto ax
}
func Fn957(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bb, a, bc, bd, i, c, W, C, be, bf, D, X, j, Y, E, bg int32
	var bh, bi, Z, bj, bk, bl, bm, F, bn, aa, s, bo, bp, G, ab, k int32
	var ac, H, bq, br, bs, ad, bt, bu, bv, bw, I, bx, ae, t, by, bz int32
	var J, af, l, ag, K, bA, bB, bC, ah, bD, bE, bF, bG, L, bH, ai int32
	var u, bI, bJ, N, aj, n, ak, O, bK, bL, bM, al, bN, bO, bP, bQ int32
	var P, bR, am, v, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5 int32
	var e, b6, b7, b8, b9, o, ca, Q, an, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, R, ao, ap, aq, ar, cp, cq, cr, cs int64
	var as, at, ct, cu, cv, cw, p, cx, S, au, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, w, av, aw, ax, ay, cM, cN, cO int64
	var cP, az, aA, cQ, cR, cS, cT, q, cU, T, aB, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, x, aC, aD, aE, aF, c9, da int64
	var db, dc, aG, aH, dd, de, df, dg, r, dh, U, aI, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, y, aJ, aK, aL, aM, dw int64
	var dx, dy, dz, aN, aO, dA, dB, dC, dD, aP, aQ, dE, dF, aR, aS, aT int64
	var aU, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, aV int64
	var aW, d, aX, d2, aY, d3, V, aZ, a0, f, d4, a1, d5, z, a2, a3 float64
	var g, d6, a4, d7, A, a5, a6, h, d8, a7, d9, B, a8, a9, ba float64
	bb = m.G0
	a = bb - 3584
	m.G0 = a
	if 33030144 <= uint32(a+1504) {
		goto n
	}
	bc = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bc-(a+1504)) < 131073 {
		goto n
	}
	Fn1438(m, a+1504)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
n:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	c = i + l1
	aW = *(*float64)(unsafe.Add(b, uint32(c)+3144))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3152)))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(c)+3160)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+3144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 37
	C = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+3168)) = uint8(C)
	*(*uint8)(unsafe.Add(b, uint32(c)+3152)) = uint8(C)
	d = float64(0)
o:
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = base.I64_extend_i32_u(W) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3568)) = aW
	if W&255 != C {
		goto N
	}
	if base.F64_lt(d, aW) != 0 {
		goto p
	}
O:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aV
	*(*int64)(unsafe.Add(b, uint32(l0))) = aV
	m.G0 = a + 3584
	return
a:
	return
P:
	Fn3716(m, 42, 85048)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn3716(m, 42, 85048)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn3716(m, 42, 85048)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn3716(m, 42, 85048)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	aX = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(D)
	if D != 72 {
		goto T
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	j = base.I32_trunc_sat_f64_u(d)
U:
	if 2147483646 < uint32(j) {
		goto r
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_u(aX)
	E = i + Y
	bg = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(bg) <= uint32(j) {
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(bh) <= uint32(j) {
		goto b
	}
	bi = *(*int32)(unsafe.Add(b, uint32(E)+4))
	o = *(*int64)(unsafe.Add(b, uint32(i+bi+j<<3)))
	if o == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(o) {
		goto V
	}
	V = base.F64_reinterpret_i64(o)
	R = 1
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = R
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = V
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	aZ = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	if F == 72 {
		goto W
	}
	if F != 0 {
		goto X
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = b9
	be = Fn3822(m, a+1120, a+1104)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != -1 {
		goto O
	}
	goto p
c:
	co = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d3 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	V = d3
	R = co
	goto s
T:
	if D&127 != 67 {
		goto Y
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cj
	Fn1690(m, a+3568, a+1056, a+1040)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Z
	}
	X = 0
aa:
	j = X
	goto U
Z:
	X = -1
	goto aa
r:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cf
	Fn2482(m, a+3568, a+1024, a+1008)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(Y)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = an
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cb
	Fn2168(m, a+3568, a+992, j)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
V:
	if o&4398046511104 == 0 {
		goto ab
	}
	Z = a + 3568
	*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ca = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	aY = d2
	Q = ca
ac:
	if base.I32_wrap_i64(Q) != 0 {
		V = aY
		R = Q
		goto s
	}
	goto b
ab:
	aY = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	Q = int64(uint64(o)>>43) & 255
	goto ac
Y:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cn
	Fn2482(m, a+3568, a+1088, a+1072)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
j:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	a0 = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	f = base.F64_add(d, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(G)
	if G != 72 {
		goto ad
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto t
	}
	k = base.I32_trunc_sat_f64_u(f)
ae:
	if 2147483646 < uint32(k) {
		goto u
	}
	if base.F64_ne(f, base.F64_convert_i32_u(k)) != 0 {
		goto u
	}
	ac = base.I32_trunc_sat_f64_u(a0)
	H = i + ac
	bq = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(bq) <= uint32(k) {
		goto d
	}
	br = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(br) <= uint32(k) {
		goto d
	}
	bs = *(*int32)(unsafe.Add(b, uint32(H)+4))
	p = *(*int64)(unsafe.Add(b, uint32(i+bs+k<<3)))
	if p == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto af
	}
	z = base.F64_reinterpret_i64(p)
	w = 1
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = z
	I = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	a2 = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(I)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = f
	if I == 72 {
		goto ag
	}
	if I != 0 {
		goto ah
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = as
	at = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = at
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = at
	Fn1775(m, a+3568, a+912, a+896, a+880)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto j
W:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	s = base.I32_trunc_sat_f64_u(d)
ai:
	if 2147483646 < uint32(s) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(s)) != 0 {
		goto x
	}
	ao = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ao
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ao
	Fn3793(m, base.I32_trunc_sat_f64_u(aZ), s, a+928)
	b = m.M
	goto j
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aj
	}
	aa = 0
ak:
	s = aa
	goto ai
aj:
	aa = -1
	goto ak
x:
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aq
	ar = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ar
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ar
	Fn1775(m, a+3568, a+976, a+960, a+944)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto j
e:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d5 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	z = d5
	w = cL
	goto v
ad:
	if G&127 != 67 {
		goto al
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cG
	Fn1690(m, a+3568, a+832, a+816)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
t:
	if base.F64_gt(f, float64(0)) != 0 {
		goto am
	}
	ab = 0
an:
	k = ab
	goto ae
am:
	ab = -1
	goto an
u:
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cC
	Fn2482(m, a+3568, a+800, a+784)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
d:
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(ac)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = au
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cy
	Fn2168(m, a+3568, a+768, k)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
af:
	if p&4398046511104 == 0 {
		goto ao
	}
	ad = a + 3568
	*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	cx = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	a1 = d4
	S = cx
ap:
	if base.I32_wrap_i64(S) != 0 {
		z = a1
		w = S
		goto v
	}
	goto d
ao:
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	S = int64(uint64(p)>>43) & 255
	goto ap
al:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cK
	Fn2482(m, a+3568, a+864, a+848)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
k:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	a3 = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	g = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(J)
	if J != 72 {
		goto aq
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto y
	}
	l = base.I32_trunc_sat_f64_u(g)
ar:
	if 2147483646 < uint32(l) {
		goto z
	}
	if base.F64_ne(g, base.F64_convert_i32_u(l)) != 0 {
		goto z
	}
	ag = base.I32_trunc_sat_f64_u(a3)
	K = i + ag
	bA = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(bA) <= uint32(l) {
		goto f
	}
	bB = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(bB) <= uint32(l) {
		goto f
	}
	bC = *(*int32)(unsafe.Add(b, uint32(K)+4))
	q = *(*int64)(unsafe.Add(b, uint32(i+bC+l<<3)))
	if q == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(q) {
		goto as
	}
	A = base.F64_reinterpret_i64(q)
	x = 1
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = x
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = A
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	a5 = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(L)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = g
	if L == 72 {
		goto at
	}
	if L != 0 {
		goto au
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = az
	aA = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aA
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aA
	Fn1775(m, a+3568, a+688, a+672, a+656)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto k
ag:
	if base.F64_gt(f, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto B
	}
	t = base.I32_trunc_sat_f64_u(f)
av:
	if 2147483646 < uint32(t) {
		goto C
	}
	if base.F64_ne(f, base.F64_convert_i32_u(t)) != 0 {
		goto C
	}
	av = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = av
	aw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = av
	Fn3793(m, base.I32_trunc_sat_f64_u(a2), t, a+704)
	b = m.M
	goto k
B:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aw
	}
	ae = 0
ax:
	t = ae
	goto av
aw:
	ae = -1
	goto ax
C:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ax
	ay = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ay
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ay
	Fn1775(m, a+3568, a+752, a+736, a+720)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
g:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d7 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	A = d7
	x = c8
	goto A
aq:
	if J&127 != 67 {
		goto ay
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c3
	Fn1690(m, a+3568, a+608, a+592)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto g
y:
	if base.F64_gt(g, float64(0)) != 0 {
		goto az
	}
	af = 0
aA:
	l = af
	goto ar
az:
	af = -1
	goto aA
z:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cZ
	Fn2482(m, a+3568, a+576, a+560)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto g
f:
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(ag)
	aB = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aB
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cV
	Fn2168(m, a+3568, a+544, l)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto g
as:
	if q&4398046511104 == 0 {
		goto aB
	}
	ah = a + 3568
	*(*int64)(unsafe.Add(b, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d6 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	a4 = d6
	T = cU
aC:
	if base.I32_wrap_i64(T) != 0 {
		A = a4
		x = T
		goto A
	}
	goto f
aB:
	a4 = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	T = int64(uint64(q)>>43) & 255
	goto aC
ay:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c7
	Fn2482(m, a+3568, a+640, a+624)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto g
l:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	a6 = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	h = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(N)
	if N != 72 {
		goto aD
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto D
	}
	n = base.I32_trunc_sat_f64_u(h)
aE:
	if 2147483646 < uint32(n) {
		goto E
	}
	if base.F64_ne(h, base.F64_convert_i32_u(n)) != 0 {
		goto E
	}
	ak = base.I32_trunc_sat_f64_u(a6)
	O = i + ak
	bK = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(bK) <= uint32(n) {
		goto h
	}
	bL = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(bL) <= uint32(n) {
		goto h
	}
	bM = *(*int32)(unsafe.Add(b, uint32(O)+4))
	r = *(*int64)(unsafe.Add(b, uint32(i+bM+n<<3)))
	if r == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(r) {
		goto aF
	}
	y = 1
	B = base.F64_reinterpret_i64(r)
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = B
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3184)))
	a8 = *(*float64)(unsafe.Add(b, uint32(c)+3176))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = h
	if P == 72 {
		goto aG
	}
	if P != 0 {
		goto aH
	}
	Fn3716(m, 42, 85048)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aG
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aH
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aH
	Fn1775(m, a+3568, a+464, a+448, a+432)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto l
at:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto G
	}
	u = base.I32_trunc_sat_f64_u(g)
aI:
	if 2147483646 < uint32(u) {
		goto H
	}
	if base.F64_ne(g, base.F64_convert_i32_u(u)) != 0 {
		goto H
	}
	aC = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aC
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aC
	Fn3793(m, base.I32_trunc_sat_f64_u(a5), u, a+480)
	b = m.M
	goto l
G:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aJ
	}
	ai = 0
aK:
	u = ai
	goto aI
aJ:
	ai = -1
	goto aK
H:
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aE
	aF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aF
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	Fn1775(m, a+3568, a+528, a+512, a+496)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto l
i:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d9 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	y = dv
	B = d9
	goto F
aD:
	if N&127 != 67 {
		goto aL
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = dq
	Fn1690(m, a+3568, a+384, a+368)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto i
D:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aM
	}
	aj = 0
aN:
	n = aj
	goto aE
aM:
	aj = -1
	goto aN
E:
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dm
	Fn2482(m, a+3568, a+352, a+336)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto i
h:
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = base.F64_convert_i32_u(ak)
	aI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aI
	di = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = di
	Fn2168(m, a+3568, a+320, n)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto i
aF:
	if r&4398046511104 == 0 {
		goto aO
	}
	al = a + 3568
	*(*int64)(unsafe.Add(b, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	dh = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	d8 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	U = dh
	a7 = d8
aP:
	if base.I32_wrap_i64(U) != 0 {
		y = U
		B = a7
		goto F
	}
	goto h
aO:
	U = int64(uint64(r)>>43) & 255
	a7 = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aP
aL:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = du
	Fn2482(m, a+3568, a+416, a+400)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto i
m:
	aP = w & 4294967295
	if aP != 7 {
		goto aQ
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto I
	}
aQ:
	aQ = x & 4294967295
	if aQ != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto I
	}
aR:
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dF
	Fn3828(m, a+3568, a+192, 88760, 1220120)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aR
	a9 = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = a9
	aS = aR & 4294967295
	if aS != 7 {
		goto J
	}
	if base.I32_trunc_sat_f64_u(a9) != 0 {
		goto J
	}
	if aQ == 0 {
		goto S
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aT
	Fn1570(m, a+1488, a+96, 5336, a+80, 1220192, 1)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
K:
	if aP == 0 {
		goto P
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dV
	Fn1570(m, a+3568, a+64, 88760, a+48, 1220480, 1)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
I:
	ba = base.F64_add(h, float64(1))
	if y != 1 {
		goto aS
	}
	if base.F64_eq(B, float64(0)) != 0 {
		d = ba
		goto o
	}
aS:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a))) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d1
	Fn958(m, a+3568, l1, a+32, a+16, a)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = ba
	goto o
aH:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aN
	aO = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aO
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aO
	Fn1775(m, a+3568, a+240, a+224, a+208)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto m
aG:
	if base.F64_gt(h, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto L
	}
	v = base.I32_trunc_sat_f64_u(h)
aT:
	if 2147483646 < uint32(v) {
		goto M
	}
	if base.F64_ne(h, base.F64_convert_i32_u(v)) != 0 {
		goto M
	}
	aJ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aJ
	Fn3793(m, base.I32_trunc_sat_f64_u(a8), v, a+256)
	b = m.M
	goto m
L:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aU
	}
	am = 0
aV:
	v = am
	goto aT
aU:
	am = -1
	goto aV
M:
	aL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aL
	aM = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aM
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	Fn1775(m, a+3568, a+304, a+288, a+272)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto m
J:
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dJ
	Fn3828(m, a+1456, a+176, 5336, 1220264)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(b, uint32(a)+1496))
	if bX == 0 {
		goto R
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = dN
	Fn1570(m, a+3568, a+160, 5336, a+144, 1220336, 1)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aS == 0 {
		goto Q
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dR
	Fn1570(m, a+3568, a+128, 5336, a+112, 1220408, 1)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto K
	goto K
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bR, b, bS, bT, bU, bV, bW, U, V, W, bX, X, Y, Z, bY, bZ int32
	var b0, b1, b2, aa, ab, ac, b3, ad, ae, af, b4, b5, t, u, b6, b7 int32
	var b8, ag, ah, ai, b9, ca, aj, ak, al, cb, cc, am, cd, ce, an, ao int32
	var ap, cf, aq, ar, as, cg, ch, at, ci, cj, au, ck, av, aw, ax, cl int32
	var ay, az, cm, cn, co, cp, cq, cr, cs, aA, ct, cu, aB, aC, aD, C int32
	var v, cv, cw, cx, cy, f, cz, aE, w, aF, cA, cB, cC, cD, aG, aH int32
	var aI, D, x, cE, cF, cG, s, y, aJ, cH, cI, cJ, cK, aK, aL, aM int32
	var cL, cM, cN, cO, cP int32
	var c, aN, aO, cQ, cR, cS, cT, cU, g, cV, cW, aP, cX, cY, cZ, c0 int64
	var c1, aQ, aR, c2, c3, aS, c4, c5, c6, c7, c8, aT, c9, da, db, dc int64
	var dd, de, df, dg, E, aU, aV, dh, di, aW, dj, dk, dl, dm, dn, aX int64
	var do, dp, dq, dr, ds, F, dt, du, aY, aZ, a0, dv, dw, dx, dy, dz int64
	var dA, dB, a1, dC, dD, dE, dF, dG, dH, dI, dJ, dK, a2, a3, dL, dM int64
	var dN, dO, dP, dQ, dR, a4, a5, dS, dT, dU, dV, a6, a7, dW, dX, dY int64
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, a8, a9, ba, z, d8, d9, ea int64
	var bb, eb, ec, ed, ee, ef, bc, eg, eh, ei, ej, ek, el, em, bd, en int64
	var eo, ep, eq, er, be, bf, es, et, eu, ev, ew, ex, ey, ez, bg, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY int64
	var h, bh, G, bi, i, bj, H, bk, bl, j, bm, I, bn, k, bo, J float64
	var bp, bq, br, d, l, bs, K, bt, n, bu, L, bv, eZ, bw, o, bx float64
	var N, by, p, bz, O, bA, e0, e1, bB, A, bC, bD, q, bE, P, bF float64
	var e2, e, bG, Q, bH, bI, R, bJ, S, bK, bL, e3, bM, e4, B, bN float64
	var e5, e6, e7, bO, r, bP, T, bQ float64
	_ = b9
	bR = m.G0
	b = bR - 3440
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bS-(b+1392)) < 131073 {
		goto b
	}
	Fn1438(m, b+1392)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bU == 0 {
		goto i
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	aO = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aO
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aN
	Fn1788(m, l0, b+960, b+944, -1595575382)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cS == 1 {
		U = l0
		goto j
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cU
	Fn1534(m, b+1120, b+928)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	U = b + 1120
j:
	h = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
l:
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g == 1 {
		X = l4
		goto m
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	Fn1534(m, b+1104, b+912)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	X = b + 1104
m:
	i = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
o:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(Z | W)
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	Fn1570(m, b+1152, b+896, 147208, b+880, 1160792, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c1
	Fn3828(m, b+1152, b+864, 146928, 1160864)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aQ
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bl
	switch base.I32_wrap_i64(aQ) {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
r:
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c3
	aS = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	Fn1788(m, b+1328, b+848, b+832, -1595575382)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if c4 == 1 {
		aa = b + 1328
		goto s
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c6
	Fn1534(m, b+1120, b+816)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = b + 1120
s:
	j = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
u:
	if g == 1 {
		ad = l4
		goto v
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c8
	Fn1534(m, b+1104, b+800)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ad = b + 1104
v:
	k = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_s(af | ac)
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aT
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
	db = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = db
	Fn1570(m, b+1152, b+784, 147208, b+768, 1160936, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	Fn3828(m, b+1152, b+752, 5712, 1161008)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bq
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + l1
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	br = bq
	E = dg
	d = float64(0)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = E
	switch base.I32_wrap_i64(E) {
	case 0:
		goto A
	default:
	case 7:
		goto B
	}
C:
	aU = 4684298590959435776
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aV
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	Fn1788(m, b+1152, b+304, b+288, 652843861)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aW
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dj
	if aW == 1 {
		ag = b + 1328
		goto D
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dl
	Fn1534(m, b+1120, b+272)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ag = b + 1120
D:
	l = *(*float64)(unsafe.Add(a, uint32(ag)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
F:
	b9 = base.B2i32(g == 1)
	if g == 1 {
		aj = l4
		goto G
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dn
	Fn1534(m, b+1104, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aj = b + 1104
G:
	n = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_s(al | ai)
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aX
	do = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dq
	Fn1570(m, b+1152, b+240, 147224, b+224, 1161080, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ds
	Fn3828(m, b+1152, b+208, 146928, 1161152)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = F
	du = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = du
	aY = F & 4294967295
	if aY != 7 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	am = base.I32_trunc_sat_f64_u(eZ)
	if am != 0 {
		goto K
	}
	bw = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bw
	if am != 0 {
		goto c
	}
M:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	Fn3828(m, b+1152, b+96, 86328, 1161296)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	at = base.B2i32(dI == 1) & base.F64_eq(e1, float64(22))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(at)
	if at != 1 {
		bK = d
		goto N
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn3828(m, b+1152, b+80, 146200, 1161368)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	*(*float64)(unsafe.Add(a, uint32(l2))) = bB
	a3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a3
	A = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(a2) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bB) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = A
	bC = float64(0)
	if base.F64_gt(A, bC)|base.F64_lt(A, bC) != 0 {
		R = A
		a5 = a3
		goto O
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	Fn3828(m, b+1280, b+64, 147240, 1161440)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3200)))
	bD = *(*float64)(unsafe.Add(a, uint32(u)+3192))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = base.I64_extend_i32_u(au) & 255
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if dN == 1 {
		av = b + 1280
		goto P
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	Fn1534(m, b+1152, b+48)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	av = b + 1152
P:
	q = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
R:
	if au&255 == 1 {
		e = bD
		goto S
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dR
	Fn1534(m, b+1120, b+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	e = e2
S:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto T
	}
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
U:
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a4
	bI = base.F64_convert_i32_s(az & ax)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bI
	R = bI
	a5 = a4
O:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dT
	if 1 < uint64(a5+-1) {
		goto V
	}
	bJ = float64(0)
	if base.F64_gt(R, bJ)|base.F64_lt(R, bJ) != 1 {
		goto d
	}
	S = d
e:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dX
	bK = S
N:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d1
	Fn3828(m, b+1152, b, 5712, 1161512)
	a = m.M
	cn = m.ExcPending
	if cn == 0 {
		bL = *(*float64)(unsafe.Add(a, uint32(b)+1152))
		*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bL
		d2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
		br = bL
		E = d2
		d = bK
		goto z
	}
a:
	return
W:
	Fn3716(m, 42, 85048)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn3716(m, 42, 85048)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3716(m, 42, 85048)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		V = 0
		goto Y
	}
	bh = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bh)), h)
	if base.F64_lt(G, float64(0)) != 0 {
		goto Z
	}
	bi = G
aa:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
Y:
	W = V
	goto l
Z:
	bi = base.F64_add(G, bh)
	goto aa
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		Y = 0
		goto ab
	}
	bj = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bj)), i)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ac
	}
	bk = H
ad:
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
ab:
	Z = Y
	goto o
ac:
	bk = base.F64_add(H, bj)
	goto ad
q:
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto y
	}
	goto r
p:
	Fn3716(m, 42, 85048)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		ab = 0
		goto ae
	}
	bm = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bm)), j)
	if base.F64_lt(I, float64(0)) != 0 {
		goto af
	}
	bn = I
ag:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
ae:
	ac = ab
	goto u
af:
	bn = base.F64_add(I, bm)
	goto ag
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ae = 0
		goto ah
	}
	bo = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bo)), k)
	if base.F64_lt(J, float64(0)) != 0 {
		goto ai
	}
	bp = J
aj:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
ah:
	af = ae
	goto x
ai:
	bp = base.F64_add(J, bo)
	goto aj
ak:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d4
	Fn3828(m, b+1152, b+736, 86328, 1161584)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if d5 != 1 {
		goto f
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(e3, float64(3)) != 0 {
		goto f
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d7
	Fn3828(m, b+1152, b+720, 146200, 1161656)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a8
	bM = float64(0)
	if base.F64_gt(d, bM)|base.F64_lt(d, bM) != 1 {
		B = d
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	B = base.F64_convert_i32_u(base.B2i32(cq != 7) | base.B2i32(base.I32_trunc_sat_f64_u(e4) != 0))
al:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = B
	bN = float64(0)
	if base.F64_gt(B, bN)|base.F64_lt(B, bN) != 1 {
		goto am
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(u)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e5
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1088)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ea
	Fn2475(m, b+1152, b+704, b+688, b+672)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bb
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eb
	if bb == 1 {
		aA = b + 1280
		goto an
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ed
	Fn1534(m, b+1152, b+656)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aA = b + 1152
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	e6 = *(*float64)(unsafe.Add(a, uint32(aA)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_sub(float64(31), e6)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ef
	Fn3828(m, b+1152, b+640, 147256, 1161728)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bc
	*(*float64)(unsafe.Add(a, uint32(l2))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bc
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eg
	Fn2482(m, b+1376, b+624, b+608)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if aB == 72 {
		goto ao
	}
	if aB != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bO) != 0 {
		goto g
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ek
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[29]))))
	C = aC * 12
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	if uint32(cv) <= uint32(v) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30]))) = v + aD
	cw = *(*int32)(unsafe.Add(a, _consts[32]))
	cx = 72
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(v)>>4)))) = uint8(cx)
	f = v
aq:
	cz = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aE + f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	aF = f + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	base.MemoryFill(m, aE+aF, int32(0), int32(32))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	Fn3790(m, f, 0, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+f))) = 1
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(f)
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = en
	Fn2477(m, b+1264, b+464, b+448, b+432)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
ar:
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eQ
	if g == 1 {
		aK = l4
		goto as
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eS
	Fn1534(m, b+1152, b+352)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aK = b + 1152
as:
	r = *(*float64)(unsafe.Add(a, uint32(aK)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto at
	}
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_s(aM | 536870912)
	cL = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if cL == 0 {
		goto W
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eW
	Fn1570(m, b+1216, b+336, 146008, b+320, 1161872, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
am:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eY
av:
	m.G0 = b + 3440
	return
B:
	if base.I32_trunc_sat_f64_u(br) == 0 {
		goto ak
	}
	goto C
A:
	Fn3716(m, 42, 85048)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		ah = 0
		goto aw
	}
	bs = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bs)), l)
	if base.F64_lt(K, float64(0)) != 0 {
		goto ax
	}
	bt = K
ay:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
aw:
	ai = ah
	goto F
ax:
	bt = base.F64_add(K, bs)
	goto ay
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ak = 0
		goto az
	}
	bu = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bu)), n)
	if base.F64_lt(L, float64(0)) != 0 {
		goto aA
	}
	bv = L
aB:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bv))
az:
	al = ak
	goto I
aA:
	bv = base.F64_add(L, bu)
	goto aB
c:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aZ
	a0 = 4684298590959435776
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a0
	dv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	Fn1788(m, b+1312, b+192, b+176, 652843861)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if dx == 1 {
		an = b + 1312
		goto aC
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	Fn1534(m, b+1120, b+160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	an = b + 1120
aC:
	o = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aE:
	if g == 1 {
		aq = l4
		goto aF
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	Fn1534(m, b+1104, b+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aq = b + 1104
aF:
	p = *(*float64)(unsafe.Add(a, uint32(aq)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	as = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aH:
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(as | ap)
	dC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn1570(m, b+1152, b+128, 147224, b+112, 1161224, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dF
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = e0
	goto M
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 4607182418800017408
	if aY == 0 {
		goto X
	}
	goto c
K:
	bw = float64(1)
	goto L
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ao = 0
		goto aI
	}
	bx = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bx)), o)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aJ
	}
	by = N
aK:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(by))
aI:
	ap = ao
	goto aE
aJ:
	by = base.F64_add(N, bx)
	goto aK
aG:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ar = 0
		goto aL
	}
	bz = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bz)), p)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aM
	}
	bA = O
aN:
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bA))
aL:
	as = ar
	goto aH
aM:
	bA = base.F64_add(O, bz)
	goto aN
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		aw = 0
		goto aO
	}
	bE = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bE)), q)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aP
	}
	bF = P
aQ:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
aO:
	ax = aw
	goto R
aP:
	bF = base.F64_add(P, bE)
	goto aQ
T:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ay = 0
		goto aR
	}
	bG = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), bG)), e)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aS
	}
	bH = Q
aT:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bH))
aR:
	az = ay
	goto U
aS:
	bH = base.F64_add(Q, bG)
	goto aT
d:
	a6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a6
	a7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a6
	S = float64(1)
	goto e
V:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	cm = Fn3702(m, b+16)
	a = m.M
	if cm != 0 {
		S = d
		goto e
	}
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto av
h:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eO
	goto ar
g:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eG
	Fn3828(m, b+1184, b+416, 88560, 1673936)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eM
	Fn2475(m, b+1248, b+400, b+384, b+368)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto h
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bO))+12))
	if cB == 0 {
		goto aU
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = be
	Fn3828(m, b+1200, b+592, 88560, 1161800)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ex
	Fn2475(m, b+1232, b+576, b+560, b+544)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
aV:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eE
	goto h
ap:
	cy = Fn3718(m, aD, 72)
	a = m.M
	f = cy
	goto aq
aU:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	aH = 72
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[29]))))
	D = aG * 12
	x = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	if uint32(cE) <= uint32(x) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30]))) = x + aI
	cF = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(x)>>4)))) = uint8(aH)
	s = x
aX:
	y = t + s
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = s + 16
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ez
	Fn3790(m, s, aJ, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(s)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eC
	Fn1785(m, b+1232, b+512, b+496)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto aV
aW:
	cG = Fn3718(m, aI, aH)
	a = m.M
	s = cG
	goto aX
at:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		aL = 0
		goto aY
	}
	bP = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bP)), r)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aZ
	}
	bQ = T
a0:
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
aY:
	aM = aL
	goto au
aZ:
	bQ = base.F64_add(T, bP)
	goto a0
}
func Fn1605(m *base.Module, l0 int32, l1 int32) {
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
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[29]))))
	aC = bt * 12
	T = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[30])))
	ez = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[31])))
	if uint32(ez) <= uint32(T) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[30]))) = T + bu
	eA = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn3716(m, 42, 6888)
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
	Fn1606(m, c+608, c+400, 0)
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
	eG = Fn1807(m, c+384)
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
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	by = 7
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[29]))))
	aE = bx * 12
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[31])))
	if uint32(eJ) <= uint32(W) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30]))) = W + bz
	eK = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn1795(m, c+608, c+368, 1)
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
	eR = Fn1543(m, c+352, c+336, aP, 14)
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
	Fn1780(m, c+592, c+320)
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
	Fn1795(m, b+608, b+288, 1)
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
	Fn1795(m, b+608, b+272, 5)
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
	fA = Fn1543(m, b+64, b+48, k, 14)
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
	Fn3801(m, b+608, G, b+32)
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
	Fn1780(m, d+592, d+16)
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
	eC = Fn3718(m, bu, 72)
	a = m.M
	U = eC
	goto G
I:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dG
	Fn1795(m, c+608, c+416, 5)
	a = m.M
	eF = m.ExcPending
	if eF == 0 {
		goto J
	}
a:
	return
K:
	eL = Fn3718(m, bz, by)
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
	Fn1891(m, c+608, aQ)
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
	Fn1778(m, c+608, c+304)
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
	Fn1770(m, b+608, b+256, b+240)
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
	Fn1770(m, b+544, b+224, b+208)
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
		fa = Fn3809(m, b+192, b+176)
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
	fr = *(*int32)(unsafe.Add(a, _consts[35]))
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
	fg = Fn3809(m, b+96, b+80)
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
	fp = Fn3809(m, b+128, b+112)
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
	dc = *(*int32)(unsafe.Add(a, _consts[35]))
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
	fz = Fn3809(m, b+160, b+144)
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
	dh = Fn2061(m, de, as, k)
	a = m.M
	if dh == 0 {
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn1891(m, d+608, bi)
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
	Fn1778(m, d+608, d)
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
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1578(m, b+1072, b+880)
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
	if base.I32_trunc_sat_f64_u(eT) != 73800 {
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
	Fn1938(m, b+1152, b+864)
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
	aB = 4676641866861510656
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	Fn1813(m, b+1136, b+848, b+832)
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
	if base.I32_trunc_sat_f64_u(eV) != 79640 {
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
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[29]))))
	ah = a1 * 12
	A = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	if uint32(d3) <= uint32(A) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30]))) = A + a2
	d4 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn2119(m, b+1104, b+176, b+160, b+144)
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
	Fn3801(m, b+1152, e, b+128)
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
	Fn1525(m, b+1152, b+624)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto t
f:
	Fn3716(m, 42, 50944)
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
	Fn1517(m, b+1152, b+896)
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
	aF = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aE
	Fn1813(m, b+1040, b+816, b+800)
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
	Fn1697(m, b+1152, b+768, 117)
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
	Fn1697(m, b+1152, b+720, 121)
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
	Fn1622(m, b+992, b+672, b+656, b+640)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[29]))))
	ai = a5 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30])))
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	if uint32(eh) <= uint32(D) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[30]))) = D + a6
	ei = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn1525(m, b+1152, b+64)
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
	d6 = Fn3718(m, a2, 72)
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
	Fn1633(m, b+1152, b+48, b+32, b+16, b)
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
	Fn1517(m, b+1152, b+784)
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
	Fn1697(m, b+1152, b+736, 118)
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
	ed = Fn3702(m, b+752)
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
	aJ = 4679761181349511168
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	Fn1720(m, b+1040, b+704, b+688)
	a = m.M
	goto ac
ad:
	ek = Fn3718(m, a6, 72)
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
	Fn1577(m, b+976, b+560, b+544)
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
	Fn1577(m, b+912, b+112, b+96)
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
	Fn3801(m, b+1152, e, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
y:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aL
	aM = 4644055640749113344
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
	Fn1775(m, b+1136, b+608, b+592, b+576)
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
	ex = Fn1669(m, s)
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
	ez = Fn3705(m, U)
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
	aO = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	Fn1770(m, b+1136, b+528, b+512)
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
	Fn1525(m, b+1152, b+496)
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
	Fn2119(m, b+1104, b+432, b+416, b+400)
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
	Fn3801(m, b+1152, e, b+384)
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
	eI = Fn1669(m, t)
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
	eK = Fn3705(m, Y)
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
	Fn2176(m, b+1104, b+480, b+464, b+448)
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
	Fn1771(m, b+1152, b+368)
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
	Fn2175(m, b+960, b+352, O)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	Fn3801(m, b+1152, e, b+336)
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
	Fn2176(m, b+1104, b+224, b+208, b+192)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, bq, ey, ez, eA, eB, eC, eD, eE, br, e, bs, eF, eG, eH, eI int64
	var bt, bu, eJ, eK, bv, eL, eM, eN, eO, eP, eQ, bw, bx, eR, eS, eT int64
	var eU, eV, eW, eX, ax, U, eY, eZ, e0, e1, by, bz, bA, bB, bC, e2 int64
	var e3, e4, e5, bD, bE, e6, e7, bF, e8, e9, bG, fa, fb, fc, fd, A int64
	var bH, fe, ff, fg, fh, fi, fj, fk, bI, bJ, fl, fm, fn, fo, B, bK int64
	var fp, fq, fr, bL, fs, ft, fu, fv, fw, bM, fx, fy, ay, fz, fA, fB int64
	var fC, bN, fD, fE, fF, fG, fH, fI, bO, az, fJ, fK, bP, bQ, aA, bR int64
	var aB, bS, bT, V, bU, bV, bW, fL, aC, fM, fN, fO, fP, bX, aD, fQ int64
	var fR, bY, bZ, aE, b0, aF, b1, b2, W, b3, b4, b5, fS, b6, C, b7 int64
	var fT, fU, fV, fW, fX, fY, fZ int64
	var f0, b, aG, f1, b8, f2, aH, b9, f3, c, i, n, j, f4, aI, D int32
	var ca, cb, cc, cd, X, ce, f5, f6, cf, cg, E, aJ, f7, ch, f8, ci int32
	var cj, f9, ck, Y, ga, aK, aL, Z, cl, cm, gb, aa, aM, ab, gc, cn int32
	var F, co, cp, gd, cq, cr, ge, cs, aN, gf, gg, ct, aO, cu, cv, G int32
	var cw, gh, gi, aP, aQ, aR, gj, cx, gk, s, gl, cy, cz, gm, gn, gp int32
	var ac, aS, gq, gr, cA, cB, cC, cD, cE, ad, gs, aT, aU, gt, cF, cG int32
	var gu, ae, cH, gv, cI, cJ, gw, cK, aV, gx, cL, gy, gz, gA, cM, gB int32
	var gC, gD, cN, gE, gF, gG, gH, gI, o, cO, cP, H, d, af, gJ, aW int32
	var I, cQ, ag, cR, gK, gL, cS, cT, J, aX, gM, cU, gN, cV, cW, gO int32
	var cX, ah, gP, aY, aZ, ai, cY, cZ, gQ, aj, a0, ak, gR, c0, K, c1 int32
	var c2, gS, c3, c4, gT, c5, a1, gU, gV, c6, a2, c7, c8, L, c9, gW int32
	var gX, a3, a4, a5, gY, da, gZ, t, g0, db, dc, a6, dd, g1, g2, g3 int32
	var al, a7, g4, g5, de, df, dg, dh, di, am, g6, a8, a9, g7, dj, dk int32
	var g8, an, dl, g9, dm, dn, ha, p, q, do, ba, bb, hb, hc, hd, he int32
	var hf, hg, dp, dq, dr, hh, hi, f, hj, ds, hk, dt, du, hl, hm, bc int32
	var k, ao, hn, ho, hp, dv, dw, dx, hq, dy, dz, dA, hr, dB, hs, dC int32
	var dD, dE, dF, ht, dG, dH, dI, dJ, dK, dL, N, bd, dM, dN, dO, ap int32
	var dP, be, bf, hu, hv, hw, hx, hy, hz, dQ, dR, dS, hA, hB, g, hC int32
	var dT, hD, dU, dV, dW, hE, hF, hG, dX, hH, dY, hI, hJ, hK, dZ, hL int32
	var hM, hN, d0, hO, hP, u, O, hQ, hR, hS, bg, hT, aq, bh, v, hU int32
	var hV, hW, hX, hY, ar, hZ, h0, h1, h2, h3, h4, d1, d2, d3, d4, d5 int32
	var as, bi, d6, d7, d8, bj, h5, P, l, at, h6, d9, h7, ea, h8, eb int32
	var ec, h9, ia, w, Q, ib, ic, id, bk, ie, au, bl, x, ig, ih, ii int32
	var ij, ik, av, il, im, in, io, ip, iq, ed, ee, ef, eg, eh, R, ir int32
	var ei, ej, ek, el, bm, is, it, iu, iv, iw, ix, em, en, eo, iy, ep int32
	var eq, iz int32
	var bn, er, es, h, iA, S, y, iB, iC, et, bo, aw, bp, iD, T, z float64
	var eu, iE, iF, ev, iG, iH, ew, iI, ex, iJ float64
	_, _, _, _, _, _, _ = hM, hR, hZ, h2, ic, il, io
	r = 0
	f0 = m.G0
	b = f0 - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = base.I32_wrap_i64(bq)
	if aG != 6 {
		goto F
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ez
	Fn1778(m, b+688, b+560)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	er = *(*float64)(unsafe.Add(a, uint32(b)+688))
	br = eA
	es = er
	aH = base.I32_trunc_sat_f64_u(er)
	b9 = 65536
G:
	f3 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i = c + aH
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	j = b9 | n
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aH == f3 {
		goto d
	}
	if n != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = es
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = f4 * 20
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ca = aI + D
	if base.I32_wrap_i64(e) != 5 {
		goto I
	}
	if aI < 1 {
		goto d
	}
	cb = base.I32_trunc_sat_f64_u(h)
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto J
	}
	cd = cc
K:
	X = D
L:
	ce = c + X
	f5 = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	if f5 != cd {
		goto M
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ce+18))))
	if f6&255 == 5 {
		s = X
		goto e
	}
M:
	cf = X + 20
	if cf < ca {
		X = cf
		goto L
	}
d:
	if n != 0 {
		goto f
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eQ
	Fn1788(m, l0, b+16, b, l3)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto b
	}
a:
	m.G0 = b + 704
	return
F:
	b8 = base.I32_trunc_sat_f64_u(bn)
	if b8 == 0 {
		goto N
	}
	if aG == 7 {
		br = bq
		es = bn
		aH = b8
		b9 = 0
		goto G
	}
N:
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eE
	Fn1788(m, l0, b+592, b+576, l3)
	a = m.M
	f2 = m.ExcPending
	if f2 == 0 {
		goto a
	}
b:
	return
g:
	l = P + -1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if n == 0 {
		ei = at
		goto l
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[35]))
	if at != 0 {
		goto O
	}
	d9 = i + 12
P:
	h7 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if at != 0 {
		goto Q
	}
	ea = 20
R:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h7+l*ea+16))))
	if h8&1 != 0 {
		eb = -2
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c+l4+n<<2&28))) = l | n<<16
	eb = -3
S:
	ec = *(*int32)(unsafe.Add(a, _consts[36]))
	if ec != 0 {
		ed = ec
		goto m
	}
	h9 = 0
	ia = m.G0
	w = ia - 32
	m.G0 = w
	Q = 81920
n:
	ib = *(*int32)(unsafe.Add(a, _consts[37]))
	if ib != 0 {
		goto T
	}
	Fn3720(m)
	a = m.M
	goto n
f:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	if aG != 6 {
		goto U
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eR
	cL = base.I32_wrap_i64(bx)
	if cL == 7 {
		goto o
	}
	if cL != 33 {
		goto V
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eT
	Fn1780(m, b+672, b+384)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+680))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+672))
	et = iB
	ax = eU
W:
	if base.I32_wrap_i64(ax) != 0 {
		aw = et
		U = ax
		goto X
	}
Y:
	gC = Fn1832(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto b
	}
	bo = base.F64_convert_i32_u(gC)
p:
	aw = bo
	U = 7
X:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aw
	if base.I32_wrap_i64(U) != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(aw) != 0 {
		goto Z
	}
q:
	eY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1
	Fn1788(m, l0, b+48, b+32, l3)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto b
	}
	goto a
r:
	if base.F64_lt(y, float64(0)) != 0 {
		goto aa
	}
	cK = 2147483647
ab:
	if base.F64_ne(y, y) != 0 {
		goto ac
	}
	aV = cK
ad:
	if aV != 0 {
		P = aV
		goto g
	}
	goto d
H:
	if base.I32_wrap_i64(e) != 5 {
		goto ae
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if cz == 0 {
		goto f
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[35]))
	gp = *(*int32)(unsafe.Add(a, uint32(c+gn+n*24)+8))
	ac = gp + c + 17
	aS = gm
af:
	gq = *(*int32)(unsafe.Add(a, uint32(ac+-5)))
	if gq != base.I32_trunc_sat_f64_u(h) {
		goto ag
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if gr&255 == 5 {
		goto ah
	}
ag:
	cA = aS + 1
	if cz != cA {
		ac = ac + 12
		aS = cA
		goto af
	}
	goto d
e:
	if s == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = base.F64_add(base.F64_div(base.F64_convert_i32_s(s-gl), float64(20)), float64(1))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto r
	}
	cy = base.I32_trunc_sat_f64_s(y)
	if cy != 0 {
		P = cy
		goto g
	}
	goto d
I:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cg&8 != 0 {
		goto ai
	}
	if aI < 1 {
		goto d
	}
	E = D
aj:
	aJ = c + E
	f7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if f7 != l3 {
		goto ak
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if ch == base.I32_trunc_sat_f64_u(h) {
		s = E
		goto e
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ch)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bs
	eF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eG
	f8 = Fn3809(m, b+464, b+448)
	a = m.M
	if f8 != 0 {
		s = E
		goto e
	}
ak:
	ci = E + 20
	if ci < ca {
		E = ci
		goto aj
	}
	goto d
J:
	cd = cb
	goto K
ai:
	if cg&32 == 0 {
		goto al
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eI
	cj = b + 688
	f9 = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	iA = *(*float64)(unsafe.Add(a, uint32(b+512)))
	Y = ck + base.I32_trunc_sat_f64_u(iA)
	ga = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aK = ck + ga
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+19)))
	Z = aL & 31
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	cm = int32(1) << (uint(aL) % 32)
	if cm < 16 {
		aa = f9
		goto s
	}
	if 15 < uint32(Z) {
		goto am
	}
	S = base.F64_convert_i32_u(int32(5) << (uint(Z) % 32))
an:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aa = base.I32_trunc_sat_f64_s(S)
s:
	aM = int32(int64(aK) + int64(int32(20)<<(uint(aL)%32)))
	if aa == 0 {
		goto ao
	}
	base.MemoryFill(m, aM, int32(0), aa)
ao:
	if cl < 1 {
		goto ap
	}
	ab = 0
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(aK+ab*20)))
	cn = gc
ar:
	F = cn & int32(int64(int32(2)<<(uint(Z)%32))+int64(int32(-1)))
	if cm < 32769 {
		goto as
	}
	co = 2
	cp = aM + int32(uint32(F)>>(uint(co)%32))*20 + F<<(uint(co)%32)&12
	gd = *(*int32)(unsafe.Add(a, uint32(cp)))
	if gd != 0 {
		goto u
	}
	cq = ab + 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	aN = cq
at:
	if aN != cl {
		ab = aN
		goto aq
	}
ap:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(cj))) = bt
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = bt
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	gg = gf & 223
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(gg)
al:
	ct = c + D
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+19)))
	cu = int32(int64(ct) + int64(int32(20)<<(uint(aO)%32)))
	cv = l3
au:
	G = cv & int32(int64(int32(2)<<(uint(aO)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aO)%32) < 32769 {
		goto av
	}
	cw = 2
	gh = *(*int32)(unsafe.Add(a, uint32(cu+int32(uint32(G)>>(uint(cw)%32))*20+G<<(uint(cw)%32)&12)))
	aP = gh
aw:
	if aP == 0 {
		goto d
	}
	aQ = D + -20 + aP*20
	aR = c + aQ
	gj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if gj != l3 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cx == base.I32_trunc_sat_f64_u(h) {
		s = aQ
		goto e
	}
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cx)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eK
	gk = Fn3809(m, b+496, b+480)
	a = m.M
	if gk != 0 {
		s = aQ
		goto e
	}
ax:
	cv = G + 1
	goto au
t:
	gb = Fn3705(m, S)
	a = m.M
	aa = gb
	goto s
am:
	S = base.F64_convert_i32_s(int32(10) << (uint(Z) % 32))
	goto an
ay:
	cs = ab + 1
	*(*uint16)(unsafe.Add(a, uint32(cr))) = uint16(cs)
	aN = cs
	goto at
u:
	cn = F + 1
	goto ar
as:
	cr = aM + F>>3*20 + F<<1&14
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if ge == 0 {
		goto ay
	}
	goto u
av:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cu+G>>3*20+G<<1&14))))
	aP = gi
	goto aw
ah:
	P = aS + 1
	goto g
ae:
	if n == 1 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, _consts[35]))
	cC = n * 24
	cD = cB + cC
	cE = c + cD
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+6)))
	if 11 < uint32(ad) {
		goto az
	}
	if ad == 0 {
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	aT = c + gs + 8
	aU = 0
aA:
	gt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if gt == l3 {
		goto aB
	}
	cF = aU + 1
	if ad != cF {
		aT = aT + 12
		aU = cF
		goto aA
	}
	goto d
v:
	gv = *(*int32)(unsafe.Add(a, uint32(c+cH+cC)+8))
	cI = c + gv + ae*12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cJ == base.I32_trunc_sat_f64_u(h) {
		P = ae
		goto g
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(cI+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cJ)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	eL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eM
	gw = Fn3809(m, b+544, b+528)
	a = m.M
	if gw != 0 {
		P = ae
		goto g
	}
	goto d
aB:
	ae = aU + 1
	cH = cB
	goto v
az:
	cG = Fn2061(m, cD, ad, l3)
	a = m.M
	if cG == 0 {
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, _consts[35]))
	ae = cG
	cH = gu
	goto v
aa:
	cK = -2147483648
	goto ab
ac:
	aV = 0
	goto ad
Z:
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = by
	o = base.I32_trunc_sat_f64_u(h)
	cO = 2147483647
	if uint32(o) < uint32(cO) {
		goto aC
	}
	cP = cO
aD:
	bA = e & 4294967295
	bp = aw
	bB = U
aE:
	H = base.I32_trunc_sat_f64_u(bp)
	if H == 0 {
		goto c
	}
	d = c + H
	af = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if af != 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bp
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = gJ * 20
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cQ = aW + I
	if bA != 5 {
		goto aG
	}
	if aW < 1 {
		goto c
	}
	ag = I
aH:
	cR = c + ag
	gK = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if gK != cP {
		goto aI
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cR+18))))
	if gL&255 == 5 {
		t = ag
		goto h
	}
aI:
	cS = ag + 20
	if cS < cQ {
		ag = cS
		goto aH
	}
c:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bL
	fs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fs
	dW = base.I32_wrap_i64(bL)
	if dW == 7 {
		goto w
	}
	if dW != 33 {
		goto aJ
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fu
	Fn1780(m, b+672, b+144)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto b
	}
x:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fy
	ay = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	dY = base.I32_wrap_i64(ay)
	if dY != 0 {
		goto aK
	}
	hI = Fn1841(m)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(hI)
	bN = 7
aL:
	ew = *(*float64)(unsafe.Add(a, uint32(b)+640))
	dZ = base.I32_trunc_sat_f64_u(ew)
	if dZ == 0 {
		goto aM
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if dZ != base.I32_trunc_sat_f64_u(iI) {
		goto aN
	}
aM:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fG
	Fn1894(m, b+688, b+80, b+64)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto b
	}
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[38]))
	d0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d0 != 0 {
		d1 = d0
		goto y
	}
	hO = 0
	hP = m.G0
	u = hP - 32
	m.G0 = u
	O = 81920
z:
	hQ = *(*int32)(unsafe.Add(a, _consts[37]))
	if hQ != 0 {
		goto aO
	}
	Fn3720(m)
	a = m.M
	goto z
U:
	cN = c + base.I32_trunc_sat_f64_u(bn)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+5)))
	switch gE {
	case 0:
		goto aP
	default:
		goto q
	case 7:
		goto aQ
	}
o:
	iC = *(*float64)(unsafe.Add(a, uint32(b)+688))
	cM = c + base.I32_trunc_sat_f64_u(iC)
	eX = int64(*(*uint8)(unsafe.Add(a, uint32(cM)+5)))
	gB = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	et = base.F64_convert_i32_s(gB)
	ax = eX
	goto W
V:
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eW
	Fn1778(m, b+688, b+368)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if gA != 7 {
		goto Y
	}
	goto o
aQ:
	gH = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bo = base.F64_convert_i32_s(gH)
	goto p
aP:
	gF = Fn1841(m)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	bo = base.F64_convert_i32_u(gF)
	goto p
aC:
	cP = o
	goto aD
i:
	if p < 65536 {
		goto aR
	}
	q = p + -1
	do = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if do != 0 {
		goto aS
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = q * 20
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(c+ba+bb+16))))
	if hb&1 == 0 {
		goto aT
	}
	dp = ba
	dq = bb + 8
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dr = *(*int32)(unsafe.Add(a, uint32(c+dq+dp)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dr)
	if dr != 0 {
		goto aV
	}
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0))) = bG
	goto a
aF:
	if bA != 5 {
		goto aW
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if dd == 0 {
		goto c
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[35]))
	g3 = *(*int32)(unsafe.Add(a, uint32(c+g2+af*24)+8))
	al = c + 17 + g3
	a7 = g1
aX:
	g4 = *(*int32)(unsafe.Add(a, uint32(al+-5)))
	if g4 != o {
		goto aY
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if g5&255 == 5 {
		goto aZ
	}
aY:
	de = a7 + 1
	if dd != de {
		al = al + 12
		a7 = de
		goto aX
	}
	goto c
h:
	if t == 0 {
		goto c
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = base.F64_add(base.F64_div(base.F64_convert_i32_s(t-g0), float64(20)), float64(1))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto A
	}
	db = base.I32_trunc_sat_f64_s(z)
	if db == 0 {
		goto c
	}
	p = db
	goto i
aG:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cT&8 != 0 {
		goto a0
	}
	if aW < 1 {
		goto c
	}
	J = I
a1:
	aX = c + J
	gM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if gM != l3 {
		goto a2
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if cU == o {
		t = J
		goto h
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(aX+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cU)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e3
	gN = Fn3809(m, b+272, b+256)
	a = m.M
	if gN != 0 {
		t = J
		goto h
	}
a2:
	cV = J + 20
	if cV < cQ {
		J = cV
		goto a1
	}
	goto c
a0:
	if cT&32 == 0 {
		goto a3
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e5
	cW = b + 688
	gO = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	iD = *(*float64)(unsafe.Add(a, uint32(b+320)))
	ah = cX + base.I32_trunc_sat_f64_u(iD)
	gP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aY = cX + gP
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+19)))
	ai = aZ & 31
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	cZ = int32(1) << (uint(aZ) % 32)
	if cZ < 16 {
		aj = gO
		goto B
	}
	if 15 < uint32(ai) {
		goto a4
	}
	T = base.F64_convert_i32_u(int32(5) << (uint(ai) % 32))
a5:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto C
	}
	aj = base.I32_trunc_sat_f64_s(T)
B:
	a0 = int32(int64(aY) + int64(int32(20)<<(uint(aZ)%32)))
	if aj == 0 {
		goto a6
	}
	base.MemoryFill(m, a0, int32(0), aj)
a6:
	if cY < 1 {
		goto a7
	}
	ak = 0
a8:
	gR = *(*int32)(unsafe.Add(a, uint32(aY+ak*20)))
	c0 = gR
a9:
	K = c0 & int32(int64(int32(2)<<(uint(ai)%32))+int64(int32(-1)))
	if cZ < 32769 {
		goto ba
	}
	c1 = 2
	c2 = a0 + int32(uint32(K)>>(uint(c1)%32))*20 + K<<(uint(c1)%32)&12
	gS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if gS != 0 {
		goto D
	}
	c3 = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	a1 = c3
bb:
	if a1 != cY {
		ak = a1
		goto a8
	}
a7:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(cW))) = bD
	*(*int64)(unsafe.Add(a, uint32(cW)+8)) = bD
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	gV = gU & 223
	*(*uint8)(unsafe.Add(a, uint32(ah)+4)) = uint8(gV)
a3:
	c6 = c + I
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+19)))
	c7 = int32(int64(c6) + int64(int32(20)<<(uint(a2)%32)))
	c8 = l3
bc:
	L = c8 & int32(int64(int32(2)<<(uint(a2)%32))+int64(int32(-1)))
	if int32(1)<<(uint(a2)%32) < 32769 {
		goto bd
	}
	c9 = 2
	gW = *(*int32)(unsafe.Add(a, uint32(c7+int32(uint32(L)>>(uint(c9)%32))*20+L<<(uint(c9)%32)&12)))
	a3 = gW
be:
	if a3 == 0 {
		goto c
	}
	a4 = I + -20 + a3*20
	a5 = c + a4
	gY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gY != l3 {
		goto bf
	}
	da = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if da == o {
		t = a4
		goto h
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(a5)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(da)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bE
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e7
	gZ = Fn3809(m, b+304, b+288)
	a = m.M
	if gZ != 0 {
		t = a4
		goto h
	}
bf:
	c8 = L + 1
	goto bc
C:
	gQ = Fn3705(m, T)
	a = m.M
	aj = gQ
	goto B
a4:
	T = base.F64_convert_i32_s(int32(10) << (uint(ai) % 32))
	goto a5
bg:
	c5 = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(c5)
	a1 = c5
	goto bb
D:
	c0 = K + 1
	goto a9
ba:
	c4 = a0 + K>>3*20 + K<<1&14
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	if gT == 0 {
		goto bg
	}
	goto D
bd:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(c7+L>>3*20+L<<1&14))))
	a3 = gX
	goto be
A:
	if base.F64_lt(z, float64(0)) != 0 {
		goto bh
	}
	dc = 2147483647
bi:
	if base.F64_ne(z, z) != 0 {
		goto bj
	}
	a6 = dc
bk:
	if a6 == 0 {
		goto c
	}
	p = a6
	goto i
bh:
	dc = -2147483648
	goto bi
bj:
	a6 = 0
	goto bk
aZ:
	p = a7 + 1
	goto i
aW:
	if af == 1 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, _consts[35]))
	dg = af * 24
	dh = df + dg
	di = c + dh
	am = int32(*(*uint16)(unsafe.Add(a, uint32(di)+6)))
	if 11 < uint32(am) {
		goto bl
	}
	if am == 0 {
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(di)+8))
	a8 = c + g6 + 8
	a9 = 0
bm:
	g7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if g7 == l3 {
		goto bn
	}
	dj = a9 + 1
	if am != dj {
		a8 = a8 + 12
		a9 = dj
		goto bm
	}
	goto c
E:
	g9 = *(*int32)(unsafe.Add(a, uint32(c+dl+dg)+8))
	dm = c + g9 + an*12
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn == o {
		p = an
		goto i
	}
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(dm+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dn)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e9
	ha = Fn3809(m, b+352, b+336)
	a = m.M
	if ha == 0 {
		goto c
	}
	p = an
	goto i
bn:
	an = a9 + 1
	dl = df
	goto E
bl:
	dk = Fn2061(m, dh, am, l3)
	a = m.M
	if dk == 0 {
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, _consts[35]))
	an = dk
	dl = g8
	goto E
aR:
	iF = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if H == base.I32_trunc_sat_f64_u(iF) {
		bc = -1
		goto bo
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fk
	Fn1894(m, b+688, b+240, b+224)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, _consts[38]))
	bc = hm
bo:
	k = p + -1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if ao != 0 {
		goto bp
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dv = c + hn + k*20
	dw = 0
bq:
	dx = b + 688
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dv+16))))
	if hq&1 != 0 {
		goto br
	}
	dy = dw
bs:
	if ao != 0 {
		goto bt
	}
	dz = 0
bu:
	dA = dz | k
	hr = 0
	dB = *(*int32)(unsafe.Add(a, _consts[36]))
	if dB == hr {
		goto bv
	}
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = dB
	dH = hs
bw:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(dx))) = bI
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = bI
	dI = 15
	dJ = l3 ^ j<<(uint(dI)%32)
	dK = (int32(uint32(dJ)>>(uint(dI)%32)) ^ dJ) * -2048144777
	dL = (int32(uint32(dK)>>13) ^ dK) * -1028477379
	N = dH + dG + (int32(uint32(dL)>>16)^dL)&4095*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	bd = l4 + 32
	dM = *(*int32)(unsafe.Add(a, uint32(c+bd)))
	if dM != 0 {
		goto bx
	}
	dN = bd
by:
	if dM != j {
		goto bz
	}
	dO = bd
bA:
	ap = c + dO
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ap))) = j
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if dP != 0 {
		goto bB
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = k * 20
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(c+be+bf+16))))
	if hu&1 == 0 {
		goto bC
	}
	dQ = be
	dR = bf + 8
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 6
	dS = *(*int32)(unsafe.Add(a, uint32(c+dR+dQ)))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(dS)
	if dS != 0 {
		goto bE
	}
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto a
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = c + hk
	du = q << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(dt+q+du&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	iE = *(*float64)(unsafe.Add(a, uint32(dt+du+q&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iE
	goto a
aT:
	hi = m.G0
	f = hi - 48
	m.G0 = f
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = hj + (ba + bb)
	eu = *(*float64)(unsafe.Add(a, uint32(ds)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(ds)+17)))
	if A != 58 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = eu
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	bH = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bH
	*(*int64)(unsafe.Add(a, uint32(f))) = bH
	Fn3806(m, f+32, f)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
bH:
	m.G0 = f + 48
	goto a
aS:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[35]))
	he = *(*int32)(unsafe.Add(a, uint32(c+hd+do*24)+8))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(c+he+q*12+16))))
	if hf&1 == hc {
		goto bF
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = hg
	dq = q<<3 + q&-8 + 8
	goto aU
aV:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fd
	Fn2486(m, l0, b+176, b+160)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	goto a
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(l0))) = eu
	goto bH
bp:
	ho = *(*int32)(unsafe.Add(a, _consts[35]))
	hp = *(*int32)(unsafe.Add(a, uint32(c+ho+ao*24)+8))
	dv = c + hp + k*12
	dw = ao << 16
	goto bq
br:
	dy = 0
	goto bs
bt:
	dz = dy
	goto bu
bv:
	dC = 0
	dD = 81920
	dE = Fn3718(m, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = dE
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dE+dF, dC, dD)
	ht = *(*int32)(unsafe.Add(a, _consts[36]))
	dG = ht
	dH = dF
	goto bw
bx:
	dN = l4 + 48
	goto by
bz:
	dO = dN
	goto bA
bI:
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = c + hD
	dV = k << 3
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(dU+k+dV&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	iG = *(*float64)(unsafe.Add(a, uint32(dU+dV+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iG
	goto a
bC:
	hB = m.G0
	g = hB - 48
	m.G0 = g
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = hC + (be + bf)
	ev = *(*float64)(unsafe.Add(a, uint32(dT)+8))
	B = int64(*(*uint8)(unsafe.Add(a, uint32(dT)+17)))
	if B != 58 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = ev
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	bK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bK
	*(*int64)(unsafe.Add(a, uint32(g))) = bK
	Fn3806(m, g+32, g)
	a = m.M
	fp = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fq
bK:
	m.G0 = g + 48
	goto a
bB:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[35]))
	hx = *(*int32)(unsafe.Add(a, uint32(c+hw+dP*24)+8))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(c+hx+k*12+16))))
	if hy&1 == hv {
		goto bI
	}
	hz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dQ = hz
	dR = k<<3 + k&-8 + 8
	goto bD
bE:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fo
	Fn2486(m, l0, b+208, b+192)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto b
	}
	goto a
bJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = ev
	goto bK
w:
	iH = *(*float64)(unsafe.Add(a, uint32(b)+688))
	dX = c + base.I32_trunc_sat_f64_u(iH)
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(dX)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fx
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_s(hH)
	goto x
aJ:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fw
	Fn1778(m, b+688, b+128)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if hG == 7 {
		goto w
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bM
	goto x
aK:
	if dY == 7 {
		bN = ay
		goto aL
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fC
	Fn1788(m, l0, b+112, b+96, l3)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto b
	}
	goto a
aN:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fN
	bp = ew
	bB = bN
	goto aE
y:
	d2 = 15
	d3 = j<<(uint(d2)%32) ^ l3
	d4 = (int32(uint32(d3)>>(uint(d2)%32)) ^ d3) * -2048144777
	d5 = (int32(uint32(d4)>>13) ^ d4) * -1028477379
	as = c + d1 + (int32(uint32(d5)>>16)^d5)&4095*20
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = hN
	*(*int64)(unsafe.Add(a, uint32(as)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	bi = l4 + 32
	d6 = *(*int32)(unsafe.Add(a, uint32(c+bi)))
	if d6 != 0 {
		goto bL
	}
	d7 = bi
bM:
	if d6 != j {
		goto bN
	}
	d8 = bi
bO:
	bj = c + d8
	h5 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = h5
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(bj)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bj))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto a
bP:
	*(*int32)(unsafe.Add(a, _consts[36])) = ar
	h3 = 0
	base.MemoryFill(m, c+ar, h3, int32(81920))
	h4 = *(*int32)(unsafe.Add(a, _consts[36]))
	d1 = h4
	goto y
bQ:
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = h0
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	fL = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(fL) >> 20)
	h1 = *(*int32)(unsafe.Add(a, _consts[41]))
	h2 = Fn3690(m, h1, 33562026, u)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = u + 32
	goto bP
bR:
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30]))) = v + aq
	hV = *(*int32)(unsafe.Add(a, _consts[32]))
	hW = -2
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(v)>>4)))) = uint8(hW)
	if aq == 0 {
		ar = v
		goto j
	}
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hY+v, hX, aq)
	ar = v
	goto j
aO:
	hR = 0
	fH = *(*int64)(unsafe.Add(a, _consts[42]))
	fI = *(*int64)(unsafe.Add(a, _consts[43]))
	bO = fH + fI
	az = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	fJ = *(*int64)(unsafe.Add(a, _consts[45]))
	if fJ < 51 {
		aB = az
		goto bS
	}
	fK = *(*int64)(unsafe.Add(a, _consts[46]))
	bP = fK << 1
	bQ = 134217728
	if bP < bQ {
		goto bT
	}
	aA = bQ
bU:
	if az < aA {
		goto bV
	}
	bR = az
bW:
	aB = bR
bS:
	bS = 134217728
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[39])))
	if uint64(bT) < uint64(bS) {
		goto bX
	}
	V = 0
bY:
	bU = 1048576
	if uint64(bU) < uint64(V) {
		goto bZ
	}
	bV = bU
b0:
	if uint64(V) < uint64(aB) {
		goto b1
	}
	bW = aB
b2:
	if bO < bW {
		goto b3
	}
	*(*int64)(unsafe.Add(a, _consts[42])) = 0
	Fn3739(m, bO)
	a = m.M
b3:
	if uint32(O) < 8193 {
		goto b4
	}
	hS = Fn3740(m, O, hO)
	a = m.M
	ar = hS
	goto j
bT:
	aA = bP
	goto bU
bV:
	bR = aA
	goto bW
bX:
	V = int64(uint64(bS-bT) >> 2)
	goto bY
bZ:
	bV = V
	goto b0
b1:
	bW = bV
	goto b2
b4:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[47]))))
	hT = Fn3738(m, bg)
	a = m.M
	if hT == 0 {
		goto bQ
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[29]))))
	bh = bg * 12
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	hU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	if uint32(hU) <= uint32(v) {
		O = aq
		goto z
	}
	goto bR
bL:
	d7 = l4 + 48
	goto bM
bN:
	d8 = d7
	goto bO
l:
	ej = ei & 65535
	if ej != 0 {
		goto b5
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+12))
	el = l * 20
	bm = c + ek + el
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bm+16))))
	if is&1 == 0 {
		goto b6
	}
	em = ek
	en = el + 8
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 6
	eo = *(*int32)(unsafe.Add(a, uint32(c+en+em)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(eo)
	if eo != 0 {
		goto b8
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto a
O:
	d9 = c + h6 + at*24 + 8
	goto P
Q:
	ea = 12
	goto R
m:
	ee = 15
	ef = j<<(uint(ee)%32) ^ l3
	eg = (int32(uint32(ef)>>(uint(ee)%32)) ^ ef) * -2048144777
	eh = (int32(uint32(eg)>>13) ^ eg) * -1028477379
	R = c + ed + (int32(uint32(eh)>>16)^eh)&4095*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = base.I32_trunc_sat_f64_u(h)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = eb
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	ei = ir
	goto l
b9:
	*(*int32)(unsafe.Add(a, _consts[36])) = av
	ip = 0
	base.MemoryFill(m, c+av, ip, int32(81920))
	iq = *(*int32)(unsafe.Add(a, _consts[36]))
	ed = iq
	goto m
ca:
	il = 0
	im = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = im
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	fS = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fS) >> 20)
	in = *(*int32)(unsafe.Add(a, _consts[41]))
	io = Fn3690(m, in, 33562026, w)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = w + 32
	goto b9
cb:
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30]))) = x + au
	ih = *(*int32)(unsafe.Add(a, _consts[32]))
	ii = -2
	*(*uint8)(unsafe.Add(a, uint32(ih+int32(uint32(x)>>4)))) = uint8(ii)
	if au == 0 {
		av = x
		goto k
	}
	ij = 0
	ik = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ik+x, ij, au)
	av = x
	goto k
T:
	ic = 0
	fO = *(*int64)(unsafe.Add(a, _consts[42]))
	fP = *(*int64)(unsafe.Add(a, _consts[43]))
	bX = fO + fP
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	fQ = *(*int64)(unsafe.Add(a, _consts[45]))
	if fQ < 51 {
		aF = aD
		goto cc
	}
	fR = *(*int64)(unsafe.Add(a, _consts[46]))
	bY = fR << 1
	bZ = 134217728
	if bY < bZ {
		goto cd
	}
	aE = bZ
ce:
	if aD < aE {
		goto cf
	}
	b0 = aD
cg:
	aF = b0
cc:
	b1 = 134217728
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[39])))
	if uint64(b2) < uint64(b1) {
		goto ch
	}
	W = 0
ci:
	b3 = 1048576
	if uint64(b3) < uint64(W) {
		goto cj
	}
	b4 = b3
ck:
	if uint64(W) < uint64(aF) {
		goto cl
	}
	b5 = aF
cm:
	if bX < b5 {
		goto cn
	}
	*(*int64)(unsafe.Add(a, _consts[42])) = 0
	Fn3739(m, bX)
	a = m.M
cn:
	if uint32(Q) < 8193 {
		goto co
	}
	id = Fn3740(m, Q, h9)
	a = m.M
	av = id
	goto k
cd:
	aE = bY
	goto ce
cf:
	b0 = aE
	goto cg
ch:
	W = int64(uint64(b1-b2) >> 2)
	goto ci
cj:
	b4 = W
	goto ck
cl:
	b5 = b4
	goto cm
co:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[47]))))
	ie = Fn3738(m, bk)
	a = m.M
	if ie == 0 {
		goto ca
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<1)+uint32(_consts[29]))))
	bl = bk * 12
	x = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30])))
	ig = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[31])))
	if uint32(ig) <= uint32(x) {
		Q = au
		goto n
	}
	goto cb
b8:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fZ
	Fn2486(m, l0, b+432, b+416)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto b
	}
	goto a
cp:
	iy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = c + iy
	eq = l << 3
	fV = int64(*(*uint8)(unsafe.Add(a, uint32(ep+l+eq&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	iJ = *(*float64)(unsafe.Add(a, uint32(ep+eq+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = iJ
	goto a
b6:
	ex = *(*float64)(unsafe.Add(a, uint32(bm)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(bm)+17)))
	if C != 58 {
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b7
	Fn3806(m, b+688, b+400)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fU
	goto a
b5:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[35]))
	iv = *(*int32)(unsafe.Add(a, uint32(c+iu+ej*24)+8))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c+iv+l*12+16))))
	if iw&1 == it {
		goto cp
	}
	ix = *(*int32)(unsafe.Add(a, uint32(i)+12))
	em = ix
	en = l<<3 + l&-8 + 8
	goto b7
cq:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = ex
	goto a
}
func Fn2374(m *base.Module) {
	b := m.M
	var d, r, aZ, a0, a1, s, f, t, u, a2, a3, v, a4, a5, w, a6 int64
	var a7, x, y, a8, a9, ba, bb, bc, bd, o, z, be, bf, bg, bh, bi int64
	var A, B, i, C, bj, bk, D, bl, bm, bn, E, c, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, bo, bp, U, bq, br, V int64
	var bs, bt, W, bu, bv, X, bw, bx, Y, by, bz, Z, bA, bB, aa, bC int64
	var bD, ab, bE, bF, ac, bG, bH, ad, bI, bJ, ae, bK, bL, af, bM, bN int64
	var ag, bO, bP, ah, bQ, bR, ai, bS, bT, aj, bU, bV, ak, bW, bX, al int64
	var am, bY, bZ, b0, b1, an, e, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, p, b2 int64
	var b3, g, aL, b4, b5 int64
	var b6, a, aM, aN, q, l, b7, b8, b9, ca, n, cb, aO, cc, aP, cd int32
	var aQ, aR, aS, ce, aT, cf, cg, ch, aU, aV, ci, j, cj, ck, cl, cm int32
	var cn, aW, aX, co, aY, cp, k, cq, h, cr, cs, ct, cu, cv, cw int32
	var cx float64
	_, _, _, _, _, _, _ = ch, cl, cm, cs, ct, cv, cw
	d = 0
	b6 = m.G0
	a = b6 - 2560
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = d
	aM = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	aN = int32(*(*uint16)(unsafe.Add(b, uint32(aM<<1)+uint32(_consts[29]))))
	q = aM * 12
	l = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[30])))
	b7 = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[31])))
	if uint32(b7) <= uint32(l) {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[30]))) = l + aN
	b8 = *(*int32)(unsafe.Add(b, _consts[32]))
	b9 = 37
	*(*uint8)(unsafe.Add(b, uint32(b8+int32(uint32(l)>>4)))) = uint8(b9)
	n = l
c:
	cb = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(cb+n))) = 0
	aO = 0
	cc = *(*int32)(unsafe.Add(b, _consts[1]))
	aP = cc + n + aO
	*(*int64)(unsafe.Add(b, uint32(aP)+8)) = 0
	*(*uint8)(unsafe.Add(b, uint32(aP)+16)) = uint8(aO)
	cd = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(cd+n)+4)) = 1
	aQ = 0
	aR = *(*int32)(unsafe.Add(b, _consts[49]))
	aS = Fn3696(m, aQ, 6)
	b = m.M
	ce = *(*int32)(unsafe.Add(b, _consts[1]))
	aT = aS + ce
	*(*int32)(unsafe.Add(b, uint32(aT)+4)) = aQ
	*(*int32)(unsafe.Add(b, uint32(aT))) = aR + 112
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(aS)
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aZ
	Fn2339(m, a+2528, a+1376)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, _consts[50])) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, _consts[51])) = a1
	s = 4691488022615556096
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = s
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f
	t = 4691491321150439424
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = f
	Fn1720(m, a+2544, a+1360, a+1344)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = f
	u = 4691494619685322752
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = f
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a3
	Fn1720(m, a+2528, a+1328, a+1312)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = f
	v = 4691499017731833856
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a5
	Fn1720(m, a+2512, a+1296, a+1280)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = f
	w = 4691501629071949824
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = f
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a7
	Fn1720(m, a+2496, a+1264, a+1248)
	b = m.M
	x = 4689991999607013376
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = f
	y = 4689992961679687680
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = a9
	Fn2338(m, a+2096, a+1232, a+1216, a+1200)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[52])) = ba
	ch = 0
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[53])) = bb
	aU = a + 2096
	aV = 4
	Fn1522(m, aU, aV)
	b = m.M
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bd
	ci = *(*int32)(unsafe.Add(b, _consts[1]))
	cx = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	j = ci + base.I32_trunc_sat_f64_u(cx)
	o = 4691505202484740096
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = o
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = o
	*(*int64)(unsafe.Add(b, uint32(j)+48)) = 4691505339923693568
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = 1128481603
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aV)
	cj = Fn3796(m, 451832)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(cj)
	z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = z
	be = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bg
	Fn2031(m, aU, a+1184, 1718576, a+1168)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = 0
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, _consts[54])) = bh
	cm = 8
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, _consts[55])) = bi
	A = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = A
	B = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = B
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = i
	C = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = i
	Fn2475(m, a+2096, a+1152, a+1136, a+1120)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[58])) = bj
	aW = 0
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[59])) = bk
	aX = Fn3696(m, aW, 6)
	b = m.M
	co = *(*int32)(unsafe.Add(b, _consts[1]))
	aY = aX + co
	*(*int32)(unsafe.Add(b, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(b, uint32(aY))) = aR + 113
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(aX)
	D = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = D
	bl = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bl
	Fn2341(m, a+2096, a+1104)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[60])) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[61])) = bn
	E = 4691507401507995648
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = E
	c = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	F = 4691508775897530368
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	k = a + 2096
	Fn1720(m, k, a+1088, a+1072)
	b = m.M
	G = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = H
	I = 4691511936993460224
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = G
	Fn1720(m, k, a+1056, a+1040)
	b = m.M
	J = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = K
	L = 4691513586260901888
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = J
	Fn1720(m, k, a+1024, a+1008)
	b = m.M
	N = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = O
	P = 4691516609917878272
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = N
	Fn1720(m, k, a+992, a+976)
	b = m.M
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = R
	S = 4691519633574854656
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Q
	Fn1720(m, a+2480, a+960, a+944)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	T = 4691522657231831040
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bp
	Fn1720(m, a+2464, a+928, a+912)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	U = 4691525406010900480
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = br
	Fn1720(m, a+2448, a+896, a+880)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	V = 4691527742473109504
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bt
	Fn1720(m, a+2432, a+864, a+848)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	W = 4691530628691132416
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bv
	Fn1720(m, a+2416, a+832, a+816)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	X = 4691532140519620608
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bx
	Fn1720(m, a+2400, a+800, a+784)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	Y = 4691533652348108800
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	by = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bz
	Fn1720(m, a+2384, a+768, a+752)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	Z = 4691535301615550464
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bB
	Fn1720(m, a+2368, a+736, a+720)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	aa = 4691536813444038656
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bD
	Fn1720(m, a+2352, a+704, a+688)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	ab = 4691538462711480320
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bF
	Fn1720(m, a+2336, a+672, a+656)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	ac = 4691540386856828928
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = c
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bH
	Fn1720(m, a+2320, a+640, a+624)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	ad = 4691542173563224064
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = c
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bJ
	Fn1720(m, a+2304, a+608, a+592)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	ae = 4691545334659153920
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bL
	Fn1720(m, a+2288, a+576, a+560)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	af = 4691548495755083776
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bN
	Fn1720(m, a+2272, a+544, a+528)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	ag = 4691551519412060160
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bP
	Fn1720(m, a+2256, a+512, a+496)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	ah = 4691553580996362240
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bR
	Fn1720(m, a+2240, a+480, a+464)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	ai = 4691555367702757376
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bT
	Fn1720(m, a+2224, a+448, a+432)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	aj = 4691556467214385152
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bV
	Fn1720(m, a+2208, a+416, a+400)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	ak = 4691561140138803200
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bX
	Fn1720(m, a+2192, a+384, a+368)
	b = m.M
	al = 4689991862168059904
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	am = 4689992961679687680
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bZ
	Fn2338(m, k, a+352, a+336, a+320)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[62])) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[63])) = b1
	an = 4691563064284151808
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = an
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = e
	ao = 4691564988429500416
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	h = a + 2096
	Fn1720(m, h, a+304, a+288)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aq
	ar = 4691567874647523328
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ap
	Fn1720(m, h, a+272, a+256)
	b = m.M
	as = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = at
	au = 4691570623426592768
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	Fn1720(m, h, a+240, a+224)
	b = m.M
	av = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aw
	ax = 4691573509644615680
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = av
	Fn1720(m, h, a+208, a+192)
	b = m.M
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = az
	aA = 4691575846106824704
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ay
	Fn1720(m, h, a+176, a+160)
	b = m.M
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aC
	aD = 4691578869763801088
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aB
	Fn1720(m, h, a+144, a+128)
	b = m.M
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aF
	aG = 4691581755981824000
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aE
	Fn1720(m, h, a+112, a+96)
	b = m.M
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aI
	aJ = 4689991862168059904
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e
	aK = 4689992961679687680
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aH
	Fn2338(m, h, a+80, a+64, a+48)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = 8
	p = 195
	*(*int64)(unsafe.Add(b, _consts[64])) = p
	ct = 0
	*(*int64)(unsafe.Add(b, _consts[65])) = 4691585054516707328
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[66])) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[67])) = b3
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = g
	aL = 4691585466833567744
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	Fn2338(m, a+2096, a+32, a+16, a)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 8
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, _consts[68])) = b4
	cw = 0
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, _consts[69])) = b5
	*(*int64)(unsafe.Add(b, _consts[70])) = 1
	*(*int64)(unsafe.Add(b, _consts[71])) = 0
	m.G0 = a + 2560
	return
b:
	ca = Fn3718(m, aN, 37)
	b = m.M
	n = ca
	goto c
a:
	return
}
func Fn2377(m *base.Module) {
	a := m.M
	var u, A, B, y, a9, ba, bb, f, bc, bd, C, D, E, F, be, bf int64
	var bg, bh, l, bi, bj, bk, bl, bm, bn, bo, G, c, H, I, J, K int64
	var L, bp, bq, N, br, bs, O, bt, bu, P, Q, bv, bw, bx, by, R int64
	var bz, bA, bB, S, bC, bD, bE, k, bF, bG, bH, bI, bJ, bK, bL, T int64
	var U, V, bM, bN, bO, bP, bQ, bR, bS, W, X, bT, bU, bV, bW, bX int64
	var bY, bZ, Y, Z, b0, b1, b2, b3, b4, b5, aa, ab, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ac, ce, cf, cg, ch, ci, cj, ck, ad, ae, cl, cm int64
	var cn, co, cp, cq, cr, af, ag, cs, ct, cu, cv, cw, cx, cy, ah, ai int64
	var cz, cA, cB, cC, cD, cE, aj, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, ak, cP, cQ, cR, cS, cT, al int64
	var cU, b, am, an, z, v, cV, cW, cX, cY, w, cZ, ao, c0, ap, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, aq, d, g, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, ar, as, h, dm, dn, do, at, dp, au int32
	var av, aw, dq, ax, dr, ay, az, ds, aA, dt, du, dv, dw, dx, dy, dz int32
	var dA, aB, e, dB, dC, dD, dE, aC, aD, n, dF, dG, aE, aF, o, dH int32
	var dI, dJ, dK, aG, aH, p, dL, dM, dN, dO, aI, aJ, q, dP, dQ, dR int32
	var dS, aK, i, dT, dU, aL, aM, r, dV, dW, aN, aO, s, dX, dY, aP int32
	var aQ, t, dZ, d0, d1, d2, aR, aS, x, d3, d4, d5, aT, aU, j, d6 int32
	var d7, d8, d9, ea, eb int32
	var aV, ec, aW, aX, aY, aZ, a0, ed, a1, a2, a3, a4, a5, a6, ee, ef float64
	var eg, a7, eh, ei, ej, ek, el, em, en, a8, eo, ep, eq, er, es float64
	_, _, _, _, _, _ = c2, c3, dd, de, d8, d9
	u = 0
	cU = m.G0
	b = cU - 1280
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	am = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[29]))))
	z = am * 12
	v = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30])))
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	if uint32(cV) <= uint32(v) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))) = v + an
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	cX = 37
	*(*uint8)(unsafe.Add(a, uint32(cW+int32(uint32(v)>>4)))) = uint8(cX)
	w = v
c:
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cZ+w))) = 0
	ao = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = c0 + w + ao
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(ao)
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c1+w)+4)) = 1
	c2 = 8
	A = 195
	*(*int64)(unsafe.Add(a, _consts[72])) = A
	c3 = 0
	*(*int64)(unsafe.Add(a, _consts[73])) = 4691673702641696768
	*(*int64)(unsafe.Add(a, _consts[74])) = A
	*(*int64)(unsafe.Add(a, _consts[75])) = 4691696654946926592
	B = 0
	*(*int64)(unsafe.Add(a, _consts[76])) = B
	*(*int64)(unsafe.Add(a, _consts[77])) = B
	c4 = Fn3796(m, 464352)
	a = m.M
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = y
	aV = base.F64_convert_i32_u(c4)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aV
	c5 = Fn3796(m, 464472)
	a = m.M
	c6 = Fn3796(m, 464592)
	a = m.M
	c7 = Fn3796(m, 464704)
	a = m.M
	c8 = Fn3796(m, 464832)
	a = m.M
	c9 = Fn3796(m, 464944)
	a = m.M
	aq = 6
	Fn1522(m, b+1184, aq)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	g = d + base.I32_trunc_sat_f64_u(ec)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(c5)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aV
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(c6)
	da = 18504
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(da)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(c7)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(c8)
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = base.F64_convert_i32_u(c9)
	*(*int32)(unsafe.Add(a, uint32(g)+18)) = 1212696648
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	db = Fn3796(m, 464984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(db)
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	Fn2031(m, b+1248, b+720, 1718576, b+704)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = 8
	f = 195
	*(*int64)(unsafe.Add(a, _consts[78])) = f
	de = 0
	*(*int64)(unsafe.Add(a, _consts[79])) = 4691733076269596672
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, _consts[80])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, _consts[81])) = bd
	C = 4691734588098084864
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	D = 4691737749194014720
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	Fn1720(m, b+1264, b+688, b+672)
	a = m.M
	E = 4690022785932591104
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	F = 4689992961679687680
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	be = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	Fn2338(m, b+1248, b+656, b+640, b+624)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, _consts[82])) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, _consts[83])) = bh
	dg = Fn3796(m, 465512)
	a = m.M
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	aW = base.F64_convert_i32_u(dg)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = aW
	dh = Fn3796(m, 465560)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	aX = base.F64_convert_i32_u(dh)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aX
	di = Fn3796(m, 465608)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	aY = base.F64_convert_i32_u(di)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aY
	dj = Fn3796(m, 465656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = l
	aZ = base.F64_convert_i32_u(dj)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aZ
	dk = Fn3796(m, 465704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	a0 = base.F64_convert_i32_u(dk)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = a0
	dl = Fn3796(m, 465760)
	a = m.M
	ar = b + 1056
	as = 6
	Fn1522(m, ar, as)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bj
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	h = d + base.I32_trunc_sat_f64_u(ed)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aX
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aW
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = aY
	dm = 18504
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(dm)
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = aZ
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = a0
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = base.F64_convert_i32_u(dl)
	*(*int32)(unsafe.Add(a, uint32(h)+18)) = 1212696648
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(as)
	dn = Fn3796(m, 465824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(dn)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	Fn2031(m, ar, b+608, 1718576, b+592)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, _consts[84])) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, _consts[85])) = bo
	G = 4691747507359711232
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = G
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	H = 4691750943333548032
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	at = b + 1056
	Fn1720(m, at, b+576, b+560)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = J
	K = 4691755203941105664
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	Fn1720(m, b+1248, b+544, b+528)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	L = 4691758777353895936
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	Fn1720(m, b+1232, b+512, b+496)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	N = 4691762488205639680
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	br = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bs
	Fn1720(m, b+1216, b+480, b+464)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	O = 4691766336496336896
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	Fn1720(m, b+1200, b+448, b+432)
	a = m.M
	P = 4689991999607013376
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	Q = 4689992961679687680
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	Fn2338(m, at, b+416, b+400, b+384)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, _consts[86])) = bx
	au = 0
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, _consts[87])) = by
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	aw = Fn3696(m, au, 6)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = aw + dq
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(ax))) = av + 135
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aw)
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	Fn2341(m, b+1056, b+368)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, _consts[88])) = bA
	ay = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, _consts[89])) = bB
	az = Fn3696(m, ay, 6)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = az + ds
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA))) = av + 136
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(az)
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = S
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	Fn2341(m, b+1056, b+352)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, _consts[90])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, _consts[91])) = bE
	du = Fn3796(m, 467256)
	a = m.M
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	a1 = base.F64_convert_i32_u(du)
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = a1
	dv = Fn3796(m, 467296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = k
	a2 = base.F64_convert_i32_u(dv)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = a2
	dw = Fn3796(m, 467336)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	a3 = base.F64_convert_i32_u(dw)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = a3
	dx = Fn3796(m, 467376)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	a4 = base.F64_convert_i32_u(dx)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = a4
	dy = Fn3796(m, 467416)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k
	a5 = base.F64_convert_i32_u(dy)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = a5
	dz = Fn3796(m, 467456)
	a = m.M
	dA = Fn3796(m, 467512)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = k
	a6 = base.F64_convert_i32_u(dA)
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = a6
	aB = 7
	Fn1522(m, b+1168, aB)
	a = m.M
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	e = d + base.I32_trunc_sat_f64_u(ee)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a2
	dB = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dB)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = a1
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = a3
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = a4
	dC = 18504
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(dC)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = a5
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = base.F64_convert_i32_u(dz)
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = a6
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = 1212696648
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aB)
	dD = Fn3796(m, 467608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(dD)
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	Fn2031(m, b+1056, b+336, 1718576, b+320)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, _consts[92])) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, _consts[93])) = bJ
	aC = b + 1056
	aD = 4
	Fn1522(m, aC, aD)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bL
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	n = d + base.I32_trunc_sat_f64_u(ef)
	T = 4691630409371353088
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = T
	U = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -1010580541
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aD)
	dF = Fn3796(m, 467680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(dF)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	Fn2031(m, aC, b+304, 1718576, b+288)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bQ
	aE = b + 1056
	aF = 3
	Fn1522(m, aE, aF)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bS
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	o = d + base.I32_trunc_sat_f64_u(eg)
	W = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = W
	dH = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4691630409371353088
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = W
	dI = 50115
	*(*uint16)(unsafe.Add(a, uint32(o)+17)) = uint16(dI)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aF)
	dJ = Fn3796(m, 467728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(dJ)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	Fn2031(m, aE, b+272, 1718576, b+256)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bX
	aG = b + 1056
	aH = 3
	Fn1522(m, aG, aH)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bZ
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	p = d + base.I32_trunc_sat_f64_u(a7)
	Y = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = Y
	dL = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4691630134493446144
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = Y
	dM = 50115
	*(*uint16)(unsafe.Add(a, uint32(p)+17)) = uint16(dM)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aH)
	dN = Fn3796(m, 467768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(dN)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	Fn2031(m, aG, b+240, 1718576, b+224)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	aI = b + 1056
	aJ = 3
	Fn1522(m, aI, aJ)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b5
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	q = d + base.I32_trunc_sat_f64_u(eh)
	aa = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = aa
	dP = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = 4691630684249260032
	dQ = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+17)) = uint16(dQ)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aJ)
	dR = Fn3796(m, 467808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(dR)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	Fn2031(m, aI, b+208, 1718576, b+192)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ca
	aK = 4
	Fn1522(m, b+1152, aK)
	a = m.M
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	i = d + base.I32_trunc_sat_f64_u(ei)
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ej
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cb)
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = ek
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = a7
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(b3)
	el = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = el
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aK)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(cd)
	dT = Fn3796(m, 467872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(dT)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	Fn2031(m, b+1056, b+176, 1718576, b+160)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[94])) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[95])) = ci
	aL = b + 1056
	aM = 4
	Fn1522(m, aL, aM)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ck
	em = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	r = d + base.I32_trunc_sat_f64_u(em)
	ad = 4691630684249260032
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 4691630409371353088
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -1010580541
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aM)
	dV = Fn3796(m, 467920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(dV)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	Fn2031(m, aL, b+144, 1718576, b+128)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cp
	aN = b + 1056
	aO = 4
	Fn1522(m, aN, aO)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cr
	en = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	s = d + base.I32_trunc_sat_f64_u(en)
	af = 4691630684249260032
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 4691630134493446144
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1010580541
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aO)
	dX = Fn3796(m, 467968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(dX)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cu
	Fn2031(m, aN, b+112, 1718576, b+96)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cw
	aP = b + 1056
	aQ = 3
	Fn1522(m, aP, aQ)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cy
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	t = d + base.I32_trunc_sat_f64_u(a8)
	ah = 4691630684249260032
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = ah
	dZ = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(dZ)
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4690660090359840768
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = ah
	d0 = 50115
	*(*uint16)(unsafe.Add(a, uint32(t)+17)) = uint16(d0)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aQ)
	d1 = Fn3796(m, 468016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(d1)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	Fn2031(m, aP, b+80, 1718576, b+64)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	aR = b + 1056
	aS = 2
	Fn1522(m, aR, aS)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cE
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	x = d + base.I32_trunc_sat_f64_u(eo)
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = 4691630684249260032
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4690660090359840768
	d3 = 50115
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aS)
	d4 = Fn3796(m, 468056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(d4)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	Fn2031(m, aR, b+48, 1718576, b+32)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cJ
	aT = b + 1056
	aU = 4
	Fn1522(m, aT, aU)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cL
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	j = d + base.I32_trunc_sat_f64_u(ep)
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = eq
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(cM)
	er = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = er
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = a8
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cC)
	es = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = es
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(cO)
	d6 = Fn3796(m, 468088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(d6)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	Fn2031(m, aT, b+16, 1718576, b)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = 0
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, _consts[96])) = cS
	d9 = 8
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, _consts[97])) = cT
	ea = Fn3796(m, 468136)
	a = m.M
	al = 72
	*(*int64)(unsafe.Add(a, _consts[98])) = al
	*(*float64)(unsafe.Add(a, _consts[99])) = base.F64_convert_i32_u(ea)
	eb = Fn3796(m, 468192)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[100])) = al
	*(*float64)(unsafe.Add(a, _consts[101])) = base.F64_convert_i32_u(eb)
	m.G0 = b + 1280
	return
b:
	cY = Fn3718(m, an, 37)
	a = m.M
	w = cY
	goto c
a:
	return
}
