package p167

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p166"
	"unsafe"
)

func Fn1415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, e, d, A, B, aS, aT, aU, aV, aW, aX, aY int32
	var C, i, aZ, D, a0, a1, a2, a3, E, j, a4, F, a5, a6, a7, n int32
	var o, G, H, a8, a9, ba, I, k, bb, J, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, K, L, bt, t, bu int32
	var bv, N, f, bw, bx, by, O, bz, bA, bB, P, Q, bC, u, bD, R int32
	var S, g, bE, bF, bG, T, bH, bI, bJ, p, q, U, bK, bL, V, W int32
	var bM, v, bN, bO, X, h, bP, bQ, bR, Y, bS, bT, bU int32
	var c, bV, bW, Z, aa, ab, ac, r, bX, ad, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, ae, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, af, ck, cl, cm, cn, co, ag, cp, cq, cr, cs, ct, cu, cv, cw int64
	var ah, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ai, cI, w, aj int64
	var ak, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, al, cS, cT, cU, cV, am int64
	var an, x, y, cW, cX, cY, cZ, c0, c1, ao, c2, z, c3, c4, c5, ap int64
	var s, c6, c7, c8, c9, da, db, dc, aq, dd, ar, as, at, de, df, dg int64
	var dh, di, au, dj, dk, dl, dm, dn, av, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, aw, dz, ax, dA, dB, dC, ay, dD, dE, dF, dG, az int64
	var dH, dI, dJ, dK, dL, aA, dM, dN, dO, dP, dQ, dR, dS, dT, aB, dU int64
	var dV, aC, dW, dX, dY, aD, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9 int64
	var l, ea, aE, aF, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em float64
	var aG, en, aH, aI, eo, aJ, aK, ep, eq, aL, er, es, et, eu, ev, ew float64
	var aM, ex, ey, ez, aN, eA, eB, eC, eD, eE, eF, eG, eH float64
	aO = m.G0
	b = aO - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aP-(b+1664)) < 131073 {
		goto d
	}
	Fn8678(m, b+1664)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	c = 0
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
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bW
	Fn10157(m, b+1632, b+1088, 3152, 5601480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = l
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(A)
	B = e + A
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[1]))))
	ea = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ea
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	Fn9870(m, b+1280, b+1072, b+1056, b+1040)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(ad+-1) {
		goto l
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto b
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = l
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	em = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ai
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cI
	Fn10157(m, b+1600, b+1008, 3152, 5601768)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	w = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if w == 0 {
		goto n
	}
	if w != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(aG) != 0 {
		goto e
	}
n:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aj
o:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cR
	Fn9900(m, b+1440, b+944, b+928)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(al+-1) {
		goto p
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = l
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c2
	Fn10157(m, b+1248, b+800, 755424, 5602056)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = z
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c3
	if 1 < uint64(z+-1) {
		goto q
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto h
	}
i:
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dc
	Fn10157(m, b+1248, b+704, 710344, 5602128)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aq
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dd
	if base.I32_wrap_i64(aq) != 72 {
		goto r
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	br = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eq))+12))
	if br == 0 {
		goto s
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	Fn10157(m, b+1568, b+544, 111680, 5602200)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	K = 0
	L = Fn10106(m, K, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+L))) = K
	aL = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 72
	er = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = er
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	de = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = de
	Fn10157(m, b+1504, b+528, 130808, 5602272)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = di
	t = Fn10106(m, 0, 2)
	a = m.M
	es = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = es
	au = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dj
	Fn10157(m, b+1408, b+512, 130808, 5602344)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	Fn10112(m, t, 0, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+t))) = 1
	et = *(*float64)(unsafe.Add(a, uint32(d)+24))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	N = 7
	Fn9120(m, b+1360, N)
	a = m.M
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	f = e + base.I32_trunc_sat_f64_u(eu)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aL
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 4694736461000343552
	bx = 49992
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(bx)
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ev
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(dm)
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ew
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	by = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(dn)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(bv)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(t)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(N)
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = et
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if O != 0 {
		goto t
	}
	bz = Fn10115(m, 755480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(bz)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = av
	do = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dq
	Fn9394(m, b+1248, b+480, 2500296, b+464)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
u:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dw
	Fn9870(m, b+1248, b+448, b+432, b+416)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dy
j:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d9
c:
	m.G0 = b + 3712
	return
a:
	return
b:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	Fn10157(m, b+1584, b+272, 710344, 5601552)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if aV != 72 {
		goto v
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aW = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eb))+12))
	if aW == 0 {
		goto w
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b3
	Fn10157(m, b+1248, b+160, 111680, 5601624)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b6
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ec
	ed = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	C = 4
	Fn9120(m, b+1456, C)
	a = m.M
	ee = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	i = e + base.I32_trunc_sat_f64_u(ee)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694676056580292608
	aZ = 50115
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(aZ)
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = ef
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(b7)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(aY)
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = ed
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if D != 0 {
		goto x
	}
	a0 = Fn10115(m, 755328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(a0)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	Fn9394(m, b+1248, b+144, 2500152, b+128)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
y:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	Fn9870(m, b+1552, b+112, b+96, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto c
l:
	if ad == 0 {
		goto b
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bZ
	aT = Fn10003(m, b+1024)
	a = m.M
	if aT != 0 {
		goto m
	}
	goto b
v:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ct
	Fn10157(m, b+1504, b+256, 111680, 6306216)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cv
	ej = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	I = 4
	Fn9120(m, b+1408, I)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	k = e + base.I32_trunc_sat_f64_u(ek)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694676056580292608
	bb = 50115
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(bb)
	el = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = el
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(ba)
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = ej
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if J != 0 {
		goto z
	}
	bc = Fn10115(m, 908480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(bc)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ah
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cz
	Fn9394(m, b+1248, b+240, 5601696, b+224)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
A:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cF
	Fn9870(m, b+1568, b+208, b+192, b+176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto k
w:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ci
	eg = *(*float64)(unsafe.Add(a, uint32(d)+24))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	E = 4
	Fn9120(m, b+1504, E)
	a = m.M
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	j = e + base.I32_trunc_sat_f64_u(eh)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694676056580292608
	a4 = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(a4)
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ei
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cj)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(a3)
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = eg
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if F != 0 {
		goto B
	}
	a5 = Fn10115(m, 755376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(a5)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	Fn9394(m, b+1248, b+64, 2500224, b+48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
C:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	n = Fn10049(m, a7, 72)
	a = m.M
	o = e + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	G = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	Fn10109(m, n, H, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(n)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	Fn9301(m, b+1552, b+G, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto k
x:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(D)
	goto y
B:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(F)
	goto C
z:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(J)
	goto A
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = l
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	en = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
	Fn10157(m, b+1536, b+992, 130808, 5601840)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	Fn9878(m, b+1584, b+976, b+960)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto o
f:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cV
	Fn10157(m, b+1248, b+896, 721928, 5601912)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	Fn10157(m, b+1248, b+880, 455464, 5601984)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = y
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = x
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c1
	Fn9876(m, l0, b+864, b+848, b+832, b+816)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
p:
	if al == 0 {
		goto g
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cT
	bj = Fn10003(m, b+912)
	a = m.M
	if bj == 0 {
		goto g
	}
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = l
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	ep = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ep
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = da
	Fn9876(m, l0, b+768, b+752, b+736, b+720)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto c
q:
	if z == 0 {
		goto i
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c5
	bo = Fn10003(m, b+784)
	a = m.M
	if bo == 0 {
		goto i
	}
	goto h
r:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dS
	Fn10157(m, b+1248, b+688, 111680, 6306288)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dT
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = eC
	V = 0
	W = Fn10106(m, V, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+W))) = V
	eD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eD
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aB
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	Fn10157(m, b+1248, b+672, 130808, 6306360)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	v = Fn10106(m, 0, 2)
	a = m.M
	eF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eF
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dW
	Fn10157(m, b+1312, b+656, 130808, 6306432)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dY
	Fn10112(m, v, 0, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+v))) = 1
	eG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	X = 7
	Fn9120(m, b+1296, X)
	a = m.M
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	h = e + base.I32_trunc_sat_f64_u(eH)
	bP = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(bP)
	bQ = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bQ)
	bR = 49992
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bR)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(dV)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(h)+22)) = uint8(bO)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4694736461000343552
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = eE
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = aG
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(h)+72)) = eG
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if Y != 0 {
		goto D
	}
	bS = Fn10115(m, 908528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bS)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aD
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	Fn9394(m, b+1248, b+624, 5602560, b+608)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
E:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d7
	Fn9870(m, b+1616, b+592, b+576, b+560)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto j
s:
	P = 0
	Q = Fn10106(m, P, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = l
	aM = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aM
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ex = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dz
	Fn10157(m, b+1248, b+400, 130808, 5602416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ax
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dC
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	u = Fn10106(m, 0, 2)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	ez = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ez
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ay
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dD
	Fn10157(m, b+1472, b+384, 130808, 5602488)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dF
	Fn10112(m, u, 0, b+368)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+u))) = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	aN = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = base.I64_extend_i32_u(R) & 255
	S = 7
	Fn9120(m, b+1392, S)
	a = m.M
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	g = e + base.I32_trunc_sat_f64_u(eA)
	bE = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(bE)
	bF = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bF)
	bG = 49992
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bG)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(ax)
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694736461000343552
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ey
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eB
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = base.F64_convert_i32_u(u)
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = aN
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if T != 0 {
		goto F
	}
	bH = Fn10115(m, 755552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bH)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = az
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dJ
	Fn9394(m, b+1248, b+352, 2500368, b+336)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
G:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	p = Fn10049(m, bJ, 72)
	a = m.M
	q = e + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	U = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dL
	Fn10109(m, p, U, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(p)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dO
	Fn9301(m, b+1248, b+304, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dQ
	goto j
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(O)
	goto u
F:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(T)
	goto G
D:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(Y)
	goto E
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bW, b, bX, bY, j, h, bZ, b0, W, g, k, b1, l, J, b2, X int32
	var Y, Z, aa, d, n, b3, o, K, b4, ab, ac, ad, b5, b6, b7, b8 int32
	var b9, ae, p, ca, q, L, cb, af, ag, ah, cc, cd, ce, cf, ai, r int32
	var cg, s, N, ch, aj, ak, al, ci, cj, am, c, t, ck, u, O, cl int32
	var an, ao, ap, cm, cn, co, cp, cq, aq, v, cr, w, P, cs, ar, as int32
	var at, ct, cu, au, e, x, cv, y, Q, cw, av, aw, ax, cx, cy, cz int32
	var ay, z, cA, A, R, cB, az, aA, aB, cC, cD, cE, cF, cG, cH, aC int32
	var B, cI, C, S, cJ, aD, aE, aF, cK, cL, cM, cN, cO, aG, D, cP int32
	var E, T, cQ, aH, aI, aJ, cR, cS, cT, cU, cV, cW, cX, aK, F, cY int32
	var G, U, cZ, aL, aM, aN, c0, c1, c2, c3, c4, c5, aO, H, c6, I int32
	var V, c7, aP, aQ, aR, c8, c9, da int32
	var f, aS, db, dc, dd, de, df, dg, aT, aU, dh, di, dj, dk, aV, dl int64
	var dm, aW, aX, dn, do, aY, dp, dq, dr, ds, dt, du, aZ, a0, dv, dw int64
	var a1, dx, dy, dz, dA, dB, dC, a2, a3, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, a4, a5, dN, dO, dP, dQ, a6, dR, dS, a7, a8, dT, dU int64
	var a9, dV, dW, dX, dY, dZ, d0, ba, bb, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, bc, bd, d9, ea, eb, ec, be, ed, ee, ef, eg, eh, ei, bf, bg int64
	var ej, ek, bh, el, em, bi, bj, en, eo, ep, eq, er, es, et, eu, bk int64
	var bl, ev, ew, ex, ey, ez, eA, bm, bn, eB, eC, eD, eE, bo, eF, eG int64
	var eH, eI, eJ, eK, bp, bq, eL, eM, br, eN, eO, eP, eQ, bs, bt, eR int64
	var eS, eT, eU, eV, eW, eX, eY, bu, bv, eZ, e0, bw, e1, e2, bx, by int64
	var e3, e4, e5, e6, e7, e8, e9, fa, bz, bA, fb, fc, fd, fe, bB int64
	var i, ff, fg, fh, fi, bC, bD, bE, bF, fj, fk, bG, bH, fl, fm, fn float64
	var fo, bI, bJ, bK, bL, fp, fq, fr, fs, bM, bN, ft, fu, bO, bP, fv float64
	var fw, bQ, bR, fx, fy, bS, bT, fz, fA, bU, bV, fB, fC float64
	_, _ = bZ, b0
	bW = m.G0
	b = bW - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1312) {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bX-(b+1312)) < 131073 {
		goto g
	}
	Fn8678(m, b+1312)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aS != 1 {
		goto A
	}
	if base.F64_eq(i, float64(125)) != 0 {
		goto h
	}
	if base.F64_eq(i, float64(128)) != 0 {
		goto i
	}
	if base.F64_eq(i, float64(129)) != 0 {
		goto j
	}
	if base.F64_eq(i, float64(131)) != 0 {
		goto k
	}
b:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
c:
	m.G0 = b + 3376
	return
a:
	return
d:
	aK = 0
	fz = *(*float64)(unsafe.Add(a, uint32(l2)))
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eV == 7 {
		goto B
	}
	F = aK
C:
	if F == 0 {
		G = aK
		goto D
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = cY
D:
	if G == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[11])))
	if int32(uint32(U)>>16) != G {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	aL = c + cZ
	aM = U & 65535
	aN = aM << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eW
	fA = *(*float64)(unsafe.Add(a, uint32(aL+aN+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fA
E:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bu
	Fn10157(m, b+1264, b+400, 97528, 3551136)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e0
	Fn1479(m, b+3360, b+384)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(bw+-1) {
		goto F
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto b
	}
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c4 == 0 {
		goto H
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bx
	by = 4684027286465282048
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = by
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bx
	Fn9166(m, b+1248, b+352, 139696, b+336, 3551208, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e6
	aO = 0
	fB = *(*float64)(unsafe.Add(a, uint32(l2)))
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e7 == 7 {
		goto I
	}
	H = aO
J:
	if H == 0 {
		I = aO
		goto K
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = c6
K:
	if I == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[12])))
	if int32(uint32(V)>>16) != I {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	aP = c + c7
	aQ = V & 65535
	aR = aQ << 3
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = e8
	fC = *(*float64)(unsafe.Add(a, uint32(aP+aR+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fC
n:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fe
	Fn9870(m, l0, b+304, b+288, b+272)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
L:
	Fn10017(m, 42, 96824)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bm
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eE
	Fn9870(m, b+1072, b+1040, b+1024, b+1008)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bo+-1) {
		goto M
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) != 1 {
		goto b
	}
N:
	aG = 0
	fx = *(*float64)(unsafe.Add(a, uint32(l2)))
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eH == 7 {
		goto O
	}
	D = aG
P:
	if D == 0 {
		E = aG
		goto Q
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(g+D)+6)))
	E = cP
Q:
	if E == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(g+E<<2&28)+uint32(_consts[13])))
	if int32(uint32(T)>>16) != E {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g+D)+12))
	aH = g + cQ
	aI = T & 65535
	aJ = aI << 3
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eI
	fy = *(*float64)(unsafe.Add(a, uint32(aH+aJ+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fy
R:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	Fn10157(m, b+1264, b+960, 97528, 3551856)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eM
	Fn1479(m, b+3360, b+944)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(br+-1) {
		goto S
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto b
	}
T:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eQ
	Fn10155(m, b+3360, b+912, 307832, 3551928, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eU
	Fn9870(m, l0, b+896, b+880, b+864)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto c
q:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eA
	Fn9162(m, b+3360, b+1056, 308456, 3551712)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto o
j:
	au = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	fr = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto U
	}
	x = au
V:
	if x == 0 {
		y = au
		goto W
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(e+x)+6)))
	y = cv
W:
	if y == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+y<<2&28)+uint32(_consts[14])))
	if int32(uint32(Q)>>16) != y {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e+x)+12))
	av = e + cw
	aw = Q & 65535
	ax = aw << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = d6
	fs = *(*float64)(unsafe.Add(a, uint32(av+ax+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fs
X:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ec
	Fn9870(m, b+1104, b+832, b+816, b+800)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(be+-1) {
		goto Y
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto b
	}
Z:
	ay = 0
	ft = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ef == 7 {
		goto aa
	}
	z = ay
ab:
	if z == 0 {
		A = ay
		goto ac
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(e+z)+6)))
	A = cA
ac:
	if A == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+A<<2&28)+uint32(_consts[15])))
	if int32(uint32(R)>>16) != A {
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e+z)+12))
	az = e + cB
	aA = R & 65535
	aB = aA << 3
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eg
	fu = *(*float64)(unsafe.Add(a, uint32(az+aB+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fu
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bf
	Fn10157(m, b+1264, b+752, 97528, 3551496)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ek
	Fn1479(m, b+3360, b+736)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(bh+-1) {
		goto ae
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto b
	}
af:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG == 0 {
		goto L
	}
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bi
	bj = 4684929710633779200
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bj
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bi
	Fn9166(m, b+1280, b+704, 139696, b+688, 3551568, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eq
	aC = 0
	fv = *(*float64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if er == 7 {
		goto ag
	}
	B = aC
ah:
	if B == 0 {
		C = aC
		goto ai
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(e+B)+6)))
	C = cI
ai:
	if C == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+C<<2&28)+uint32(_consts[16])))
	if int32(uint32(S)>>16) != C {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e+B)+12))
	aD = e + cJ
	aE = S & 65535
	aF = aE << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = es
	fw = *(*float64)(unsafe.Add(a, uint32(aD+aF+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fw
aj:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	Fn9870(m, l0, b+656, b+640, b+624)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto c
i:
	am = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = *(*float64)(unsafe.Add(a, uint32(l2)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dJ == 7 {
		goto ak
	}
	t = am
al:
	if t == 0 {
		u = am
		goto am
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ck
am:
	if u == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[17])))
	if int32(uint32(O)>>16) != u {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	an = c + cl
	ao = O & 65535
	ap = ao << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dK
	fo = *(*float64)(unsafe.Add(a, uint32(an+ap+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fo
an:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a4
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dQ
	Fn9870(m, b+1168, b+592, b+576, b+560)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(a6+-1) {
		goto ao
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto b
	}
ap:
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	a8 = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a8
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	Fn9906(m, b+1152, b+528, b+512)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(a9+-1) {
		goto aq
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto v
	}
	goto d
h:
	aa = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto ar
	}
	n = aa
as:
	if n == 0 {
		o = aa
		goto at
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = b3
at:
	if o == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[18])))
	if int32(uint32(K)>>16) != o {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	ab = d + b4
	ac = K & 65535
	ad = ac << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = de
	fi = *(*float64)(unsafe.Add(a, uint32(ab+ad+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fi
au:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dk
	Fn9870(m, b+1216, b+240, b+224, b+208)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aV+-1) {
		goto av
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto b
	}
aw:
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aW
	aX = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aX
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn9906(m, b+1200, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aY+-1) {
		goto ax
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto e
	}
f:
	ai = 0
	fl = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dz == 7 {
		goto ay
	}
	r = ai
az:
	if r == 0 {
		s = ai
		goto aA
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d+r)+6)))
	s = cg
aA:
	if s == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+s<<2&28)+uint32(_consts[19])))
	if int32(uint32(N)>>16) != s {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+r)+12))
	aj = d + ch
	ak = N & 65535
	al = ak << 3
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dA
	fm = *(*float64)(unsafe.Add(a, uint32(aj+al+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fm
aB:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
k:
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = *(*float64)(unsafe.Add(a, uint32(l2)))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if db == 7 {
		goto aC
	}
	k = W
aD:
	if k == 0 {
		l = W
		goto aE
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(g+k)+6)))
	l = b1
aE:
	if l == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(g+l<<2&28)+uint32(_consts[20])))
	if int32(uint32(J)>>16) != l {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+k)+12))
	X = g + b2
	Y = J & 65535
	Z = Y << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dc
	fg = *(*float64)(unsafe.Add(a, uint32(X+Z+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fg
	goto o
A:
	j = base.I32_trunc_sat_f64_u(i)
	h = base.I32_wrap_i64(aS)
	bZ = base.B2i32(h != 1)
	if h != 1 {
		goto aF
	}
	if j == 125 {
		goto h
	}
aF:
	if h != 1 {
		goto aG
	}
	if j == 128 {
		goto i
	}
aG:
	b0 = base.B2i32(h != 1)
	if h != 1 {
		goto aH
	}
	if j == 129 {
		goto j
	}
aH:
	if h != 1 {
		goto b
	}
	if j != 131 {
		goto b
	}
	goto k
aC:
	k = base.I32_trunc_sat_f64_u(ff)
	goto aD
ar:
	n = base.I32_trunc_sat_f64_u(fh)
	goto as
w:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	Fn9162(m, b+3360, b+256, 308456, 3550632)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto au
av:
	if aV == 0 {
		goto b
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dm
	b7 = Fn10003(m, b+192)
	a = m.M
	if b7 == 0 {
		goto b
	}
	goto aw
e:
	ae = 0
	fj = *(*float64)(unsafe.Add(a, uint32(l2)))
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dr == 7 {
		goto aI
	}
	p = ae
aJ:
	if p == 0 {
		q = ae
		goto aK
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d+p)+6)))
	q = ca
aK:
	if q == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+q<<2&28)+uint32(_consts[21])))
	if int32(uint32(L)>>16) != q {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+p)+12))
	af = d + cb
	ag = L & 65535
	ah = ag << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ds
	fk = *(*float64)(unsafe.Add(a, uint32(af+ah+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fk
aL:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aZ
	Fn10157(m, b+1264, b+112, 97528, 3550776)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	Fn1479(m, b+3360, b+96)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(a1+-1) {
		goto aM
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto b
	}
	goto f
ax:
	if aY == 0 {
		goto e
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dq
	b9 = Fn10003(m, b+144)
	a = m.M
	if b9 != 0 {
		goto f
	}
	goto e
aI:
	p = base.I32_trunc_sat_f64_u(fj)
	goto aJ
y:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	Fn9162(m, b+3360, b+128, 245536, 3550704)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto aL
aM:
	if a1 == 0 {
		goto b
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	cf = Fn10003(m, b+80)
	a = m.M
	if cf == 0 {
		goto b
	}
	goto f
ay:
	r = base.I32_trunc_sat_f64_u(fl)
	goto az
x:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dC
	Fn9162(m, b+3360, b+64, 308488, 3550848)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto aB
ak:
	t = base.I32_trunc_sat_f64_u(fn)
	goto al
u:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dM
	Fn9162(m, b+3360, b+608, 308456, 3550920)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto an
ao:
	if a6 == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dS
	co = Fn10003(m, b+544)
	a = m.M
	if co == 0 {
		goto b
	}
	goto ap
v:
	aq = 0
	fp = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto aN
	}
	v = aq
aO:
	if v == 0 {
		w = aq
		goto aP
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cr
aP:
	if w == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[22])))
	if int32(uint32(P)>>16) != w {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ar = c + cs
	as = P & 65535
	at = as << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = dY
	fq = *(*float64)(unsafe.Add(a, uint32(ar+at+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = fq
aQ:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d4
	Fn9870(m, l0, b+464, b+448, b+432)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
aq:
	if a9 == 0 {
		goto d
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dW
	cq = Fn10003(m, b+496)
	a = m.M
	if cq == 0 {
		goto d
	}
	goto v
aN:
	v = base.I32_trunc_sat_f64_u(fp)
	goto aO
z:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	Fn9162(m, b+3360, b+480, 308056, 3550992)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aQ
U:
	x = base.I32_trunc_sat_f64_u(fr)
	goto V
r:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d8
	Fn9162(m, b+3360, b+848, 308456, 3551352)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto X
Y:
	if be == 0 {
		goto b
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ee
	cz = Fn10003(m, b+784)
	a = m.M
	if cz == 0 {
		goto b
	}
	goto Z
aa:
	z = base.I32_trunc_sat_f64_u(ft)
	goto ab
s:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ei
	Fn9162(m, b+3360, b+768, 245536, 3551424)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto ad
ae:
	if bh == 0 {
		goto b
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = em
	cF = Fn10003(m, b+720)
	a = m.M
	if cF == 0 {
		goto b
	}
	goto af
ag:
	B = base.I32_trunc_sat_f64_u(fv)
	goto ah
t:
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eu
	Fn9162(m, b+3360, b+672, 308016, 3551640)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aj
M:
	if bo == 0 {
		goto b
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eG
	cO = Fn10003(m, b+992)
	a = m.M
	if cO == 0 {
		goto b
	}
	goto N
O:
	D = base.I32_trunc_sat_f64_u(fx)
	goto P
p:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eK
	Fn9162(m, b+3360, b+976, 245536, 3551784)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto R
S:
	if br == 0 {
		goto b
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eO
	cU = Fn10003(m, b+928)
	a = m.M
	if cU == 0 {
		goto b
	}
	goto T
B:
	F = base.I32_trunc_sat_f64_u(fz)
	goto C
l:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eY
	Fn9162(m, b+3360, b+416, 245536, 3551064)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto E
F:
	if bw == 0 {
		goto b
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e2
	c3 = Fn10003(m, b+368)
	a = m.M
	if c3 == 0 {
		goto b
	}
	goto G
H:
	Fn10017(m, 42, 96824)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	H = base.I32_trunc_sat_f64_u(fB)
	goto J
m:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fa
	Fn9162(m, b+3360, b+320, 308016, 3551280)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bT, b, bU, bV, bW, bX, bY, bZ, b0, ae, c, k, b1, l, O, b2 int32
	var af, ag, ah, b3, b4, ai, n, b5, o, P, b6, aj, ak, al, b7, b8 int32
	var am, p, b9, q, Q, ca, an, ao, ap, cb, cc, aq, r, cd, s, R int32
	var ce, ar, as, at, cf, cg, t, au, ch, e, ci, u, S, cj, av, aw int32
	var ax, ay, ck, cl, az, v, cm, w, T, cn, aA, aB, aC, co, cp, x int32
	var aD, cq, f, cr, y, U, cs, aE, aF, aG, aH, ct, aI, z, cu, A int32
	var V, cv, aJ, aK, aL, cw, cx, aM, B, cy, C, W, cz, aN, aO, aP int32
	var cA, cB, aQ, g, cC, D, X, cD, aR, aS, aT, aU, cE, aV, h, cF int32
	var E, Y, cG, aW, aX, aY, aZ, cH, a0, i, cI, F, Z, cJ, a1, a2 int32
	var a3, a4, cK, a5, j, cL, G, aa, cM, a6, a7, a8, a9, cN, cO, cP int32
	var cQ, cR, ba, H, cS, I, ab, cT, bb, bc, bd, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, be, J, c3, K, ac, c4, bf, bg, bh, c5, c6, bi int32
	var L, c7, N, ad, c8, bj, bk, bl, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj int32
	var d, bm, dk, dl, bn, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, bo, dC, bp, dD, dE, dF, dG, dH, dI, bq, br int64
	var dJ, dK, dL, dM, dN, bs, dO, bt, bu, dP, dQ, dR, dS, dT, dU, bv int64
	var bw, dV, dW, dX, dY, dZ, d0, d1, d2, bx, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, by, ef, eg, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es, et, eu, ev, bz, ew, ex, ey, ez, eA, bA, eB int64
	var eC, eD, eE, eF, eG, eH, bB, eI, eJ, eK, eL, eM, bC, eN, eO, eP int64
	var eQ, bD, bE, eR, eS, eT, eU, bF, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var bG, bH, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bI, ff int64
	var fg, fh, fi, bJ, bK, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, bL, bM, fw, fx, fy, fz int64
	var bN, bO, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN float64
	var fO, fP, fQ, fR, fS, fT, bP, bQ, fU, fV, bR, bS, fW, fX, fY float64
	bT = m.G0
	b = bT - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bU-(b+1008)) < 131073 {
		goto e
	}
	Fn8678(m, b+1008)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bm+-1) {
		goto G
	}
	bN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 431384)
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
f:
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bn == 0 {
		goto h
	}
	if bn != 7 {
		goto H
	}
	fA = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(fA) == 0 {
		goto h
	}
H:
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dn
	Fn10157(m, b+976, b+800, 183536, 3695856)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dr
	Fn10157(m, b+944, b+784, 268120, 3695928)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dv
	Fn10157(m, b+912, b+768, 430584, 3696000)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dz
	Fn10157(m, b+880, b+752, 139696, 3696072)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bo
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dC
	if base.I32_wrap_i64(bo) == 0 {
		goto I
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bp
	ae = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fB = *(*float64)(unsafe.Add(a, uint32(l3)))
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dD == 7 {
		goto J
	}
	k = ae
K:
	if k == 0 {
		l = ae
		goto L
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = b1
L:
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[23])))
	if int32(uint32(O)>>16) != l {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	af = c + b2
	ag = O & 65535
	ah = ag << 3
	*(*int64)(unsafe.Add(a, uint32(af+ah+O&65528)+8)) = 0
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))) = uint8(b3)
M:
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dI
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bq
	if base.I32_wrap_i64(bq) == 0 {
		goto N
	}
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = br
	ai = 0
	fC = *(*float64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dJ == 7 {
		goto O
	}
	n = ai
P:
	if n == 0 {
		o = ai
		goto Q
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b5
Q:
	if o == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(P)>>16) != o {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aj = c + b6
	ak = P & 65535
	al = ak << 3
	*(*int64)(unsafe.Add(a, uint32(aj+al+P&65528)+8)) = 0
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))) = uint8(b7)
R:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bs
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dO
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bt
	if base.I32_wrap_i64(bt) == 0 {
		goto S
	}
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bu
	am = 0
	fD = *(*float64)(unsafe.Add(a, uint32(l3)))
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dP == 7 {
		goto T
	}
	p = am
U:
	if p == 0 {
		q = am
		goto V
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = b9
V:
	if q == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[25])))
	if int32(uint32(Q)>>16) != q {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	an = c + ca
	ao = Q & 65535
	ap = ao << 3
	*(*int64)(unsafe.Add(a, uint32(an+ap+Q&65528)+8)) = 0
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))) = uint8(cb)
W:
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dU
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	if base.I32_wrap_i64(bv) == 0 {
		goto X
	}
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bw
	aq = 0
	fE = *(*float64)(unsafe.Add(a, uint32(l3)))
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dV == 7 {
		goto Y
	}
	r = aq
Z:
	if r == 0 {
		s = aq
		goto aa
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cd
aa:
	if s == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[26])))
	if int32(uint32(R)>>16) != s {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ar = c + ce
	as = R & 65535
	at = as << 3
	*(*int64)(unsafe.Add(a, uint32(ar+at+R&65528)+8)) = 0
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))) = uint8(cf)
ab:
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d1
	t = 0
	au = Fn10106(m, t, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+au))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(au)
	ch = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if ch == t {
		goto ac
	}
	fF = *(*float64)(unsafe.Add(a, uint32(l3)))
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d2 == 7 {
		goto ad
	}
	e = 0
ae:
	if e == 0 {
		u = t
		goto af
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	u = ci
af:
	if u == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[27])))
	if int32(uint32(S)>>16) != u {
		goto m
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	cj = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	av = c + cj
	aw = S & 65535
	ax = 3
	ay = aw << (uint(ax) % 32)
	fG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(av+ay+S&65528)+8)) = fG
	*(*uint8)(unsafe.Add(a, uint32(av+aw+ay&524224))) = uint8(bx)
	if uint32(base.I32_wrap_i64(bx)) < uint32(ax) {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4607182418800017408
	az = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l3)))
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if d7 == 7 {
		goto ah
	}
	v = az
ai:
	if v == 0 {
		w = az
		goto aj
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cm
aj:
	if w == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[28])))
	if int32(uint32(T)>>16) != w {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aA = c + cn
	aB = T & 65535
	aC = aB << 3
	*(*int64)(unsafe.Add(a, uint32(aA+aC+T&65528)+8)) = 4607182418800017408
	co = 2
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))) = uint8(co)
ak:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ed
	x = 0
	aD = Fn10106(m, x, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aD))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aD)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if cq == x {
		goto al
	}
	fI = *(*float64)(unsafe.Add(a, uint32(l3)))
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ee == 7 {
		goto am
	}
	f = 0
an:
	if f == 0 {
		y = x
		goto ao
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	y = cr
ao:
	if y == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[29])))
	if int32(uint32(U)>>16) != y {
		goto p
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	cs = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aE = c + cs
	aF = U & 65535
	aG = 3
	aH = aF << (uint(aG) % 32)
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(aE+aH+U&65528)+8)) = fJ
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+aH&524224))) = uint8(by)
	if uint32(base.I32_wrap_i64(by)) < uint32(aG) {
		goto q
	}
	Fn10056(m, f)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	aI = 0
	fK = *(*float64)(unsafe.Add(a, uint32(l3)))
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ej == 7 {
		goto ap
	}
	z = aI
aq:
	if z == 0 {
		A = aI
		goto ar
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cu
ar:
	if A == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[30])))
	if int32(uint32(V)>>16) != A {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aJ = c + cv
	aK = V & 65535
	aL = aK << 3
	*(*int64)(unsafe.Add(a, uint32(aJ+aL+V&65528)+8)) = 0
	cw = 2
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))) = uint8(cw)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	aM = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eo == 7 {
		goto at
	}
	B = aM
au:
	if B == 0 {
		C = aM
		goto av
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cy
av:
	if C == 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[31])))
	if int32(uint32(W)>>16) != C {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aN = c + cz
	aO = W & 65535
	aP = aO << 3
	*(*int64)(unsafe.Add(a, uint32(aN+aP+W&65528)+8)) = 0
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))) = uint8(cA)
aw:
	et = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eu
	aQ = 0
	fM = *(*float64)(unsafe.Add(a, uint32(l3)))
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ev == 7 {
		goto ax
	}
	g = aQ
ay:
	if g == 0 {
		D = aQ
		goto az
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	D = cC
az:
	if D == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[32])))
	if int32(uint32(X)>>16) != D {
		goto t
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	cD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aR = c + cD
	aS = X & 65535
	aT = 3
	aU = aS << (uint(aT) % 32)
	fN = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(aR+aU+X&65528)+8)) = fN
	*(*uint8)(unsafe.Add(a, uint32(aR+aS+aU&524224))) = uint8(bz)
	if uint32(base.I32_wrap_i64(bz)) < uint32(aT) {
		goto u
	}
	Fn10056(m, g)
	a = m.M
u:
	aV = 0
	fO = *(*float64)(unsafe.Add(a, uint32(l3)))
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eA == 7 {
		goto aA
	}
	h = aV
aB:
	if h == 0 {
		E = aV
		goto aC
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	E = cF
aC:
	if E == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[33])))
	if int32(uint32(Y)>>16) != E {
		goto v
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	cG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aW = c + cG
	aX = Y & 65535
	aY = 3
	aZ = aX << (uint(aY) % 32)
	fP = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(aW+aZ+Y&65528)+8)) = fP
	*(*uint8)(unsafe.Add(a, uint32(aW+aX+aZ&524224))) = uint8(bA)
	if uint32(base.I32_wrap_i64(bA)) < uint32(aY) {
		goto w
	}
	Fn10056(m, h)
	a = m.M
w:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eG
	a0 = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eH == 7 {
		goto aD
	}
	i = a0
aE:
	if i == 0 {
		F = a0
		goto aF
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	F = cI
aF:
	if F == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[34])))
	if int32(uint32(Z)>>16) != F {
		goto x
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	a1 = c + cJ
	a2 = Z & 65535
	a3 = 3
	a4 = a2 << (uint(a3) % 32)
	fR = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(a1+a4+Z&65528)+8)) = fR
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a4&524224))) = uint8(bB)
	if uint32(base.I32_wrap_i64(bB)) < uint32(a3) {
		goto y
	}
	Fn10056(m, i)
	a = m.M
y:
	a5 = 0
	fS = *(*float64)(unsafe.Add(a, uint32(l3)))
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eM == 7 {
		goto aG
	}
	j = a5
aH:
	if j == 0 {
		G = a5
		goto aI
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	G = cL
aI:
	if G == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[35])))
	if int32(uint32(aa)>>16) != G {
		goto z
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	cM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	a6 = c + cM
	a7 = aa & 65535
	a8 = 3
	a9 = a7 << (uint(a8) % 32)
	fT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(a6+a9+aa&65528)+8)) = fT
	*(*uint8)(unsafe.Add(a, uint32(a6+a7+a9&524224))) = uint8(bC)
	if uint32(base.I32_wrap_i64(bC)) < uint32(a8) {
		goto A
	}
	Fn10056(m, j)
	a = m.M
A:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bD
	cO = Fn10129(m, b+320, 123776, 3)
	a = m.M
	if cO != 0 {
		goto aJ
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eS
	cP = Fn10129(m, b+304, 431232, 7)
	a = m.M
	if cP == 0 {
		goto b
	}
aJ:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eU
	Fn3178(m, b+3088, b+288)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bF+-1) {
		goto aK
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bQ = float64(0)
	if base.F64_gt(bP, bQ)|base.F64_lt(bP, bQ) == 1 {
		goto B
	}
b:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e8
	cW = Fn10129(m, b+192, 139328, 6)
	a = m.M
	if cW == 0 {
		goto c
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fa
	Fn10157(m, b+864, b+176, 104592, 3697872)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fe
	Fn9881(m, b+832, b+160, b+144)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(bI+-1) {
		goto aL
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto d
	}
c:
	bi = 0
	fX = *(*float64)(unsafe.Add(a, uint32(l3)))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fs == 7 {
		goto aM
	}
	L = bi
aN:
	if L == 0 {
		N = bi
		goto aO
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = c7
aO:
	if N == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[36])))
	if int32(uint32(ad)>>16) != N {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bj = c + c8
	bk = ad & 65535
	bl = bk << 3
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ft
	fY = *(*float64)(unsafe.Add(a, uint32(bj+bl+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = fY
D:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fx
	Fn9881(m, b+3088, b+16, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
	m.G0 = b + 3104
	return
G:
	if bm == 0 {
		goto g
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dl
	bW = Fn10003(m, b+816)
	a = m.M
	if bW == 0 {
		goto g
	}
	goto f
al:
	Fn10017(m, 42, 96824)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn10017(m, 42, 96824)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10017(m, 42, 96824)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn10017(m, 42, 96824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96968)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	k = base.I32_trunc_sat_f64_u(fB)
	goto K
i:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dH
	Fn9166(m, b+3088, b+736, 183536, b+720, 3696144, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto M
O:
	n = base.I32_trunc_sat_f64_u(fC)
	goto P
j:
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dN
	Fn9166(m, b+3088, b+704, 268120, b+688, 3696216, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto R
T:
	p = base.I32_trunc_sat_f64_u(fD)
	goto U
k:
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dT
	Fn9166(m, b+3088, b+672, 430584, b+656, 3696288, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto W
Y:
	r = base.I32_trunc_sat_f64_u(fE)
	goto Z
l:
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dZ
	Fn9166(m, b+3088, b+640, 139696, b+624, 3696360, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ab
ad:
	e = base.I32_trunc_sat_f64_u(fF)
	goto ae
m:
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d6
	Fn9166(m, b+3088, b+608, 431136, b+592, 3696432, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto n
ah:
	v = base.I32_trunc_sat_f64_u(fH)
	goto ai
o:
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eb
	Fn9166(m, b+3088, b+576, 431160, b+560, 3696504, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ak
am:
	f = base.I32_trunc_sat_f64_u(fI)
	goto an
p:
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ei
	Fn9166(m, b+3088, b+544, 431176, b+528, 3696576, 1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto q
ap:
	z = base.I32_trunc_sat_f64_u(fK)
	goto aq
r:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = en
	Fn9166(m, b+3088, b+512, 431200, b+496, 3696648, 1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto as
at:
	B = base.I32_trunc_sat_f64_u(fL)
	goto au
s:
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = es
	Fn9166(m, b+3088, b+480, 431216, b+464, 3696720, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto aw
ax:
	g = base.I32_trunc_sat_f64_u(fM)
	goto ay
t:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ez
	Fn9166(m, b+3088, b+448, 183536, b+432, 3696792, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto u
aA:
	h = base.I32_trunc_sat_f64_u(fO)
	goto aB
v:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eE
	Fn9166(m, b+3088, b+416, 268120, b+400, 3696864, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto w
aD:
	i = base.I32_trunc_sat_f64_u(fQ)
	goto aE
x:
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eL
	Fn9166(m, b+3088, b+384, 430584, b+368, 3696936, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto y
aG:
	j = base.I32_trunc_sat_f64_u(fS)
	goto aH
z:
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	Fn9166(m, b+3088, b+352, 139696, b+336, 3697008, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto A
B:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eY
	ba = 0
	fU = *(*float64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 7 {
		goto aP
	}
	H = ba
aQ:
	if H == 0 {
		I = ba
		goto aR
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = cS
aR:
	if I == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[37])))
	if int32(uint32(ab)>>16) != I {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bb = c + cT
	bc = ab & 65535
	bd = bc << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e0
	fV = *(*float64)(unsafe.Add(a, uint32(bb+bd+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = fV
aS:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e3
	Fn9870(m, b+3088, b+240, b+224, b+208)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
aK:
	if bF == 0 {
		goto b
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eW
	cR = Fn10003(m, b+272)
	a = m.M
	if cR == 0 {
		goto b
	}
	goto B
aP:
	H = base.I32_trunc_sat_f64_u(fU)
	goto aQ
E:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e2
	Fn9162(m, b+3088, b+256, 431248, 3697800)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aS
d:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fi
	Fn10157(m, b+3088, b+112, 317016, 3697944)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	Fn10157(m, b+848, b+96, 148520, 3698016)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fk
	c2 = Fn10129(m, b+80, 46288, 6)
	a = m.M
	if c2 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 0
	be = 0
	fW = *(*float64)(unsafe.Add(a, uint32(l3)))
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fl == 7 {
		goto aT
	}
	J = be
aU:
	if J == 0 {
		K = be
		goto aV
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = c3
aV:
	if K == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[38])))
	if int32(uint32(ac)>>16) != K {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bf = c + c4
	bg = ac & 65535
	bh = bg << 3
	*(*int64)(unsafe.Add(a, uint32(bf+bh+ac&65528)+8)) = 0
	c5 = 2
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))) = uint8(c5)
aW:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fr
	goto c
aL:
	if bI == 0 {
		goto d
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	cZ = Fn10003(m, b+128)
	a = m.M
	if cZ != 0 {
		goto c
	}
	goto d
aT:
	J = base.I32_trunc_sat_f64_u(fW)
	goto aU
F:
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fp
	Fn9166(m, b+3088, b+64, 431160, b+48, 3698088, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aW
aM:
	L = base.I32_trunc_sat_f64_u(fX)
	goto aN
C:
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fv
	Fn9162(m, b+3088, b+32, 431264, 3698160)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, a1, a2, e, d, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, w, f, bu, g, j, bv, x, y, z, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, A, h, bF, i, k, bG, B, C, D, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var c, E, bW, bX, F, bY, bZ, G, H, I, J, b0, b1, b2, b3, K int64
	var L, N, O, b4, b5, b6, b7, b8, b9, ca, cb, cc, P, cd, Q, ce int64
	var cf, cg, R, ch, ci, S, T, U, V, cj, ck, cl, cm, W, X, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, Y, cz, cA, Z, cB int64
	var cC, aa, ab, l, n, cD, cE, cF, cG, ac, ad, ae, af, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, ag, cS, cT, ah, cU, cV, ai, cW int64
	var cX, aj, ak, al, am, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, an, dg, dh, di, dj, o, dk, dl, dm int64
	var ao, dn, do, ap, dp, dq, aq, dr, ds, ar, as, p, q, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, at, au, dR, dS, av, dT, dU, aw, dV, dW, ax int64
	var ay, r, s, dX, dY, dZ, d0, d1, d2, az, aA, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, aB, ee, ef, aC, eg, eh, aD, aE, t, u int64
	var ei, ej, ek, el, em, en, aF, aG, eo, ep, eq, er, es, et, eu, ev int64
	var ew, ex, aH int64
	var ey, v, aI, aJ, ez, eA, aK, aL, eB, aM, aN, eC, aO, aP, eD, aQ float64
	var aR, eE, eF, eG, aS, aT, eH, aU, aV, eI, eJ, eK, aW, aX, eL, eM float64
	var aY, aZ float64
	a0 = m.G0
	b = a0 - 3792
	m.G0 = b
	if 33030144 <= uint32(b+1744) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(a1-(b+1744)) < 131073 {
		goto e
	}
	Fn8678(m, b+1744)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	ey = *(*float64)(unsafe.Add(a, uint32(d)+8))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = ey
	v = base.F64_convert_i32_u(l1)
	if E != 6 {
		goto A
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bX
	Fn8778(m, b+1584, b+1392)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(F+-1) {
		goto B
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto f
	}
g:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cb
	Fn9881(m, b+1568, b+1296, b+1280)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
C:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cc
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = ez
D:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	eA = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = P
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cd
	Fn10157(m, b+1568, b+1264, 455016, 4058088)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Q
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ce
	if base.I32_wrap_i64(Q) != 6 {
		goto E
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cg
	Fn8778(m, b+1552, b+1184)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(R+-1) {
		goto F
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto h
	}
i:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cw
	Fn9881(m, b+1568, b+1088, b+1072)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cy
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = v
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	eB = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Y
	if Y != 6 {
		goto G
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cA
	Fn8778(m, b+1536, b+992)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(Z+-1) {
		goto H
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto k
	}
l:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cQ
	Fn9881(m, b+1568, b+896, b+880)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
I:
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = eC
J:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(ag+-1) {
		goto K
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto m
	}
n:
	w = 0
	eE = *(*float64)(unsafe.Add(a, uint32(l3)))
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dg == 7 {
		goto L
	}
	f = w
M:
	if f == 0 {
		g = w
		goto N
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = bu
N:
	if g == 0 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[39])))
	if int32(uint32(j)>>16) != g {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	x = e + bv
	y = j & 65535
	z = y << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dh
	eF = *(*float64)(unsafe.Add(a, uint32(x+z+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = eF
O:
	o = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = o
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dk
	if o == 0 {
		goto b
	}
	if o != 7 {
		goto P
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	if base.I32_trunc_sat_f64_u(eG) == 0 {
		goto b
	}
P:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dm
	Fn10157(m, b+1712, b+640, 429352, 4058448)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(ao+-1) {
		goto Q
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto b
	}
c:
	A = 0
	eI = *(*float64)(unsafe.Add(a, uint32(l3)))
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dN == 7 {
		goto R
	}
	h = A
S:
	if h == 0 {
		i = A
		goto T
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = bF
T:
	if i == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[40])))
	if int32(uint32(k)>>16) != i {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	B = e + bG
	C = k & 65535
	D = C << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dO
	eJ = *(*float64)(unsafe.Add(a, uint32(B+D+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = eJ
U:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dS
	Fn9881(m, b+1568, b+400, b+384)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	av = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = av
	eK = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eK
	if av != 6 {
		goto V
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dU
	Fn8778(m, b+1488, b+304)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(aw+-1) {
		goto W
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto q
	}
r:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ec
	Fn9881(m, b+1568, b+208, b+192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
X:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = eL
Y:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aB
	eM = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = eM
	if aB != 6 {
		goto Z
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ef
	Fn8778(m, b+1472, b+112)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if 1 < uint64(aC+-1) {
		goto aa
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto s
	}
t:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	Fn9881(m, b+1568, b+16, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
u:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto ab
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ex
d:
	m.G0 = b + 3792
	return
a:
	return
A:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = K
	Fn10157(m, b+1632, b+1456, 96720, 6228744)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = O
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b7
	Fn9870(m, b+1696, b+1440, b+1424, b+1408)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto D
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = G
	Fn10157(m, b+1664, b+1360, 96720, 4058016)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = I
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b3
	Fn9870(m, b+1568, b+1344, b+1328, b+1312)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto C
B:
	if F == 0 {
		goto g
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bZ
	a3 = Fn10003(m, b+1376)
	a = m.M
	if a3 == 0 {
		goto g
	}
	goto f
E:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = W
	Fn10157(m, b+1616, b+1248, 96720, 6228816)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cs
	Fn9870(m, b+1568, b+1232, b+1216, b+1200)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = S
	Fn10157(m, b+1648, b+1152, 96720, 4058160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cm
	Fn9870(m, b+1680, b+1136, b+1120, b+1104)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto j
F:
	if R == 0 {
		goto i
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ci
	ba = Fn10003(m, b+1168)
	a = m.M
	if ba == 0 {
		goto i
	}
	goto h
G:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ac
	Fn10157(m, b+1568, b+1056, 96720, 6228888)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ae
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cK
	Fn9870(m, b+1568, b+1040, b+1024, b+1008)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cM
	goto J
k:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aa
	Fn10157(m, b+1568, b+960, 96720, 4058232)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = l
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = l
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cG
	Fn9870(m, b+1568, b+944, b+928, b+912)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto I
H:
	if Z == 0 {
		goto l
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cC
	bg = Fn10003(m, b+976)
	a = m.M
	if bg == 0 {
		goto l
	}
	goto k
m:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ah
	eD = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = eD
	if ah != 6 {
		goto ac
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cV
	Fn8778(m, b+1520, b+784)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(ai+-1) {
		goto ad
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto v
	}
w:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dd
	Fn9881(m, b+1568, b+688, b+672)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
x:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bt == 0 {
		goto ae
	}
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = df
	goto d
K:
	if ag == 0 {
		goto n
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cT
	bm = Fn10003(m, b+864)
	a = m.M
	if bm == 0 {
		goto n
	}
	goto m
ac:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	Fn10157(m, b+1600, b+848, 96720, 6228960)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c9
	Fn9870(m, b+1568, b+832, b+816, b+800)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto x
v:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	Fn10157(m, b+1568, b+752, 96720, 4058304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c1
	Fn9870(m, b+1568, b+736, b+720, b+704)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto x
ad:
	if ai == 0 {
		goto w
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cX
	bn = Fn10003(m, b+768)
	a = m.M
	if bn == 0 {
		goto w
	}
	goto v
ae:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto d
L:
	f = base.I32_trunc_sat_f64_u(eE)
	goto M
o:
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dj
	Fn9162(m, b+1568, b+656, 455032, 4058376)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto O
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = v
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ap
	eH = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = eH
	if ap != 6 {
		goto af
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	Fn8778(m, b+1504, b+544)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(aq+-1) {
		goto ag
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto y
	}
z:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dK
	Fn9881(m, b+1568, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dM
	goto c
Q:
	if ao == 0 {
		goto b
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = do
	by = Fn10003(m, b+624)
	a = m.M
	if by != 0 {
		goto c
	}
	goto b
af:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dA
	Fn10157(m, b+1600, b+608, 96720, 6229032)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dG
	Fn9870(m, b+1568, b+592, b+576, b+560)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
y:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ar
	Fn10157(m, b+1568, b+512, 96720, 4058520)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dw
	Fn9870(m, b+1568, b+496, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dy
	goto c
ag:
	if aq == 0 {
		goto z
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ds
	bz = Fn10003(m, b+528)
	a = m.M
	if bz == 0 {
		goto z
	}
	goto y
R:
	h = base.I32_trunc_sat_f64_u(eI)
	goto S
p:
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dQ
	Fn9162(m, b+1568, b+416, 455040, 4058592)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto U
V:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	Fn10157(m, b+1568, b+368, 96720, 6229104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	Fn9870(m, b+1568, b+352, b+336, b+320)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d8
	goto Y
q:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ax
	Fn10157(m, b+1568, b+272, 96720, 4058664)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = r
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d0
	Fn9870(m, b+1568, b+256, b+240, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto X
W:
	if aw == 0 {
		goto r
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dW
	bJ = Fn10003(m, b+288)
	a = m.M
	if bJ == 0 {
		goto r
	}
	goto q
Z:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	Fn10157(m, b+1568, b+176, 96720, 6229176)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aF
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = er
	Fn9870(m, b+1568, b+160, b+144, b+128)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto u
s:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	Fn10157(m, b+1568, b+80, 96720, 4058736)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = t
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	Fn9870(m, b+1568, b+64, b+48, b+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto u
aa:
	if aC == 0 {
		goto t
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eh
	bP = Fn10003(m, b+96)
	a = m.M
	if bP == 0 {
		goto t
	}
	goto s
ab:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	goto d
}
func Fn3636(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, bK, bL, bM, bN, bO, bP, bQ, bR, O, au, bS, bT, bU, bV int64
	var bW, P, bX, bY, bZ, b0, b1, b2, b3, i, b4, Q, av, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, R, cj, ck, j, cl int64
	var S, aw, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var T, cA, cB, cC, cD, cE, cF, ax, U, ay, az, cG, cH, cI, cJ, V int64
	var aA, cK, cL, cM, cN, cO, cP, cQ, aB, aC, cR, cS, W, aD, cT, cU int64
	var cV, cW, cX, F, k, cY, cZ, l, c0, c1, aE, aF, c2, c3, c4, aG int64
	var X, c5, aH, c6, c7, aI, G, n, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, aJ, aK, dq, aL, dr, ds int64
	var dt, du, dv, aM, dw, dx, dy, dz, dA, dB, dC, dD, aN, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, aO, o, aP, aQ, dN, dO, aR, dP, dQ, dR int64
	var aS, v, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, aT int64
	var d2, b, Y, aU, d3, d4, aV, Z, aa, w, d5, H, d6, d7, aW, d8 int32
	var d9, aX, I, ab, ea, eb, ec, ed, ee, ef, eg, eh, aY, aZ, f, a0 int32
	var a1, ac, ei, ej, ek, a2, el, em, en, eo, J, ad, ep, eq, er, a3 int32
	var a4, g, a5, a6, ae, es, et, eu, a7, ev, ew, ex, ey, K, af, ez int32
	var a8, eA, a9, eB, eC, eD, eE, eF, eG, ag, eH, eI, ba, eJ, eK, eL int32
	var L, bb, x, p, h, ah, d, eM, ai, eN, bc, eO, eP, bd, eQ, aj int32
	var eR, eS, eT, be, eU, bf, eV, eW, eX, bg, q, bh, bi, r, bj, ak int32
	var eY, eZ, e0, bk, e1, e2, e3, e4, e5, e6, e7, e8, bl, bm, e9, bn int32
	var bo, bp, fa, al, fb, fc, am, an, fd, ao, fe, ff, fg, bq, fh, br int32
	var bs, fi, y, z, A, B, C, fj, bt, fk, bu, bv, fl, fm int32
	var bw, ap, bx, e, fn, fo, aq, fp, s, fq, fr, by, fs, ar, ft, fu float64
	var bz, fv, as, bA, fw, fx, bB, at, N, fy, bC, bD, t, fz, bE, bF float64
	var fA, fB, bG, fC, bH, bI, bJ, fD, D, E float64
	_ = d7
	c = 0
	d2 = m.G0
	b = d2 - 1056
	m.G0 = b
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
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if Y != 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= d3 {
		goto P
	}
	U = -2251799813685248
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
w:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ay
	Fn10157(m, b+1008, b+432, 97528, 3989832)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cH
	eE = Fn10129(m, b+416, 101768, 15)
	a = m.M
	if eE == 0 {
		goto R
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cJ
	Fn10157(m, b+992, b+400, 151544, 3989904)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = V
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	cK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cL
	Fn9878(m, b+1040, b+384, b+368)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cN
	ag = 0
	bA = float64(0)
	y = 1
	z = ag
	A = ag
	B = ag
	D = bA
	v = V
	E = bA
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = y
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = dZ
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = B
	*(*float64)(unsafe.Add(a, uint32(l1)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = v
	*(*float64)(unsafe.Add(a, uint32(l1)+232)) = E
	C = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if C == 0 {
		goto i
	}
	fj = 0
	bt = *(*int32)(unsafe.Add(a, _consts[41]))
	if bt == fj {
		goto i
	}
	if uint32(C) < uint32(bt) {
		goto S
	}
	fk = *(*int32)(unsafe.Add(a, _consts[42]))
	bu = int32(uint32(C) >> 5)
	bv = fk + bu&134217472 + bu&224
	d0 = *(*int64)(unsafe.Add(a, uint32(bv)))
	d1 = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	if d0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(C)>>4)))%64))&(d1^-1) == 0 {
		goto i
	}
S:
	fl = *(*int32)(unsafe.Add(a, _consts[43]))
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(fl+int32(uint32(C)>>9)))) = uint8(fm)
i:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
j:
	m.G0 = b + 1056
	return
x:
	p = l1 + 64
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = h + x
	d = bb
c:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	ai = eM
T:
	if ai == 5 {
		goto U
	}
	if ai == 4 {
		bl = d
		goto y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if eN != 72 {
		goto V
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bc <= d {
		goto k
	}
	if uint32(bc) <= uint32(d) {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(eO) <= uint32(d) {
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	k = *(*int64)(unsafe.Add(a, uint32(h+eP+d<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
m:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c5
	if base.I32_wrap_i64(X) != 0 {
		aI = X
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(x)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aH
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	Fn9424(m, b+960, b+224, d)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	aI = c7
X:
	bg = b + 960
	G = aI
	q = d + 1
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	t = *(*float64)(unsafe.Add(a, uint32(bg)))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = t
	bh = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bh != 72 {
		goto Z
	}
	if G != 1 {
		goto n
	}
	if base.F64_gt(t, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto z
	}
	r = base.I32_trunc_sat_f64_u(t)
aa:
	if 2147483646 < uint32(r) {
		goto A
	}
	if base.F64_ne(t, base.F64_convert_i32_u(r)) != 0 {
		goto A
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bj = base.I32_trunc_sat_f64_u(fz)
	ak = h + bj
	eY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(eY) <= uint32(r) {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(eZ) <= uint32(r) {
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	n = *(*int64)(unsafe.Add(a, uint32(h+e0+r<<3)))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = n
p:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dq
	if base.I32_wrap_i64(aK) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bj)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	dr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	Fn9424(m, b+1040, b+112, r)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dt
ac:
	du = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dv
q:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aM+-1) {
		goto ad
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		d = q
		goto c
	}
ae:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dz
	Fn8719(m, b+1040, b+80)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_eq(fA, float64(0)) != 0 {
		goto af
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	Fn9115(m, b+1040, b+64)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dD
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aN
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if e8 != 4 {
		am = 0
		an = q
		goto B
	}
	bl = q
y:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bm
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if e9 == bm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if dE == 38 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
ai:
	al = p
aj:
	dF = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dG
	fb = *(*int32)(unsafe.Add(a, _consts[44]))
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fc != 4 {
		am = fb
		an = bl
		goto B
	}
	goto y
O:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bR
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	bw = *(*float64)(unsafe.Add(a, uint32(l1)+248))
	O = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	switch Y + -1 {
	case 0:
		goto ak
	case 1, 2:
		aX = Y
		bx = bw
		goto C
	case 3, 4:
		L = Z
		bb = aa
		x = w
		at = bw
		F = O
		N = ap
		goto x
	default:
	}
	d5 = m.G0
	H = d5 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(H))) = 33554836
	d6 = *(*int32)(unsafe.Add(a, _consts[45]))
	d7 = Fn9991(m, d6, 33554854, H)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	u = *(*int64)(unsafe.Add(a, uint32(l1+d4)+168))
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = u
		goto w
	}
	if u&4398046511104 == 0 {
		U = u
		goto Q
	}
	aV = b + 1040
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	goto w
D:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto j
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cF
	Fn10015(m, b+640)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	a9 = l1 + 64
	cC = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cD
	Fn10015(m, b+784)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cB
	Fn10015(m, b+800)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	I = l1 + 168
	ab = aX
	e = bx
ao:
	if ab == 3 {
		goto ap
	}
	if ab == 2 {
		goto aq
	}
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = e
	bS = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	Fn10157(m, b+976, b+624, 151544, 3989976)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if eb != 72 {
		goto ar
	}
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	fn = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+base.I32_trunc_sat_f64_u(fn))))
	P = au
	aq = base.F64_convert_i32_u(ed)
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aq
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if bX != 1 {
		goto E
	}
	if P != 1 {
		goto E
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_lt(fp, aq) != 0 {
		goto F
	}
	goto D
ak:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aW
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if d8 != 0 {
		goto an
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = d9
	aX = aW
	bx = float64(1)
	goto C
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ez != 0 {
		goto al
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = a8
	ab = a8
	e = base.F64_add(e, float64(1))
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ep != 0 {
		goto am
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = eq
	cj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	Fn10157(m, b+960, b+768, 151544, 3990120)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a3 != 72 {
		goto at
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto G
	}
	g = base.I32_trunc_sat_f64_u(e)
au:
	if 2147483646 < uint32(g) {
		goto H
	}
	if base.F64_ne(e, base.F64_convert_i32_u(g)) != 0 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ft = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a6 = base.I32_trunc_sat_f64_u(ft)
	ae = a5 + a6
	es = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(es) <= uint32(g) {
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(et) <= uint32(g) {
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	j = *(*int64)(unsafe.Add(a, uint32(a5+eu+g<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto av
	}
	T = 1
	af = g
	as = base.F64_reinterpret_i64(j)
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = T
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = as
	y = 3
	z = Z
	A = aa
	B = af
	D = e
	v = O
	E = ap
	goto b
a:
	return
ar:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	Fn9872(m, b+1040, b+608)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	P = bW
	aq = fo
	goto as
F:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b3
	Fn10157(m, b+960, b+560, 127112, 3990048)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	s = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	aY = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aY != 72 {
		goto aw
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto J
	}
	f = base.I32_trunc_sat_f64_u(s)
ax:
	if 2147483646 < uint32(f) {
		goto K
	}
	if base.F64_ne(s, base.F64_convert_i32_u(f)) != 0 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a1 = base.I32_trunc_sat_f64_u(fq)
	ac = a0 + a1
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(ei) <= uint32(f) {
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ej) <= uint32(f) {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	i = *(*int64)(unsafe.Add(a, uint32(a0+ek+f<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto ay
	}
	R = 1
	ad = f
	ar = base.F64_reinterpret_i64(i)
L:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = ar
	y = 2
	z = Z
	A = aa
	B = ad
	D = e
	v = O
	E = ap
	goto b
E:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	ef = Fn10149(m, b+592, b+576)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != -1 {
		goto D
	}
	goto F
f:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	R = ci
	ad = J
	ar = fs
	goto L
aw:
	if aY&-129 != 67 {
		goto az
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	Fn9060(m, b+1040, b+512, b+496)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	J = w
	goto f
J:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aA
	}
	aZ = 0
aB:
	f = aZ
	goto ax
aA:
	aZ = -1
	goto aB
K:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b9
	Fn9878(m, b+1040, b+480, b+464)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	J = f
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(a1)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b5
	Fn9424(m, b+1040, b+448, f)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	J = f
	goto f
ay:
	if i&4398046511104 == 0 {
		goto aC
	}
	a2 = b + 1040
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	Q = b4
	by = fr
aD:
	if base.I32_wrap_i64(Q) != 0 {
		R = Q
		ad = f
		ar = by
		goto L
	}
	goto e
aC:
	Q = int64(uint64(i)>>43) & 255
	by = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto aD
az:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	Fn9878(m, b+1040, b+544, b+528)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	J = w
	goto f
g:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	T = cz
	af = K
	as = fv
	goto I
at:
	if a3&-129 != 67 {
		goto aE
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cu
	Fn9060(m, b+1040, b+720, b+704)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	K = w
	goto g
G:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aF
	}
	a4 = 0
aG:
	g = a4
	goto au
aF:
	a4 = -1
	goto aG
H:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cq
	Fn9878(m, b+1040, b+688, b+672)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	K = g
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(a6)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aw
	cm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	Fn9424(m, b+1040, b+656, g)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	K = g
	goto g
av:
	if j&4398046511104 == 0 {
		goto aH
	}
	a7 = b + 1040
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	S = cl
	bz = fu
aI:
	if base.I32_wrap_i64(S) != 0 {
		T = S
		af = g
		as = bz
		goto I
	}
	goto d
aH:
	S = int64(uint64(j)>>43) & 255
	bz = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto aI
aE:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cy
	Fn9878(m, b+1040, b+752, b+736)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	K = w
	goto g
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aU)
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = eI + aU
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cO
	fw = *(*float64)(unsafe.Add(a, uint32(ba)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fw
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cQ
	Fn10157(m, b+1040, b+352, 97528, 3990192)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aC
	cR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	Fn9878(m, b+928, b+336, b+320)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	aD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aD
	cT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cT
	if base.I32_wrap_i64(aD) == 72 {
		goto aJ
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cV
	Fn9115(m, b+992, b+304)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cX
	Fn10116(m, b+288)
	a = m.M
aJ:
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	bB = float64(0)
	L = 0
	bb = eH
	x = base.I32_trunc_sat_f64_u(fx)
	at = bB
	F = W
	N = bB
	goto x
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = aO
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = bG
	y = 4
	z = L
	A = an
	B = x
	D = at
	v = F
	E = N
	goto b
aK:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dP != 0 {
		goto aL
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(fD) == 0 {
		goto aM
	}
aL:
	Fn10117(m)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dR
	Fn9116(m, b+1040, b)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
aM:
	if bs != 2 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*float64)(unsafe.Add(a, uint32(l0))) = bJ
	goto j
M:
	goto aK
B:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dM
	Fn9150(m, b+1040, b+48, b+32, am)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ao = h + base.I32_trunc_sat_f64_u(fC)
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(fe) < 3 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(ff) <= 2 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	o = *(*int64)(unsafe.Add(a, uint32(h+fg)+16))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = o
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(aQ+-1) {
		goto aP
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+816))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto N
	}
	goto r
af:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(p))) = dI
	y = 5
	z = L
	A = q
	B = x
	D = at
	v = F
	E = N
	goto b
l:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aG
	goto m
u:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	bg = b + 944
	G = c4
	q = d
	goto Y
k:
	bJ = N
	aR = F
	bs = L
	goto M
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(aF+-1) {
		goto aQ
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto k
	}
	goto u
v:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	goto h
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	c0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c1
	Fn10015(m, b+272)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if eU != 0 {
		goto aR
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = bf
	ai = bf
	goto T
V:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cZ
	Fn9207(m, b+944, b+256)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aj = h + base.I32_trunc_sat_f64_u(fy)
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(eR) < 3 {
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(eS) <= 2 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	l = *(*int64)(unsafe.Add(a, uint32(h+eT)+16))
	if l == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(l) {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = l
	goto h
W:
	if k&4398046511104 != 0 {
		bd = b + 1040
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
aS:
	if l&4398046511104 != 0 {
		be = b + 848
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
aQ:
	if aF == 0 {
		goto u
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c3
	eW = Fn10003(m, b+240)
	a = m.M
	if eW == 0 {
		goto u
	}
	goto k
o:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aJ
	goto p
n:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	Fn9878(m, b+1040, b+176, b+160)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dp
	goto q
Z:
	if bh&-129 != 67 {
		goto n
	}
	if G != 1 {
		goto n
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh
	Fn9060(m, b+1040, b+208, b+192)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dj
	goto q
z:
	if base.F64_gt(t, float64(0)) != 0 {
		goto aT
	}
	bi = 0
aU:
	r = bi
	goto aa
aT:
	bi = -1
	goto aU
A:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = db
	Fn9878(m, b+1040, b+144, b+128)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dd
	goto q
ab:
	if n&4398046511104 != 0 {
		bk = b + 1040
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
ad:
	if aM == 0 {
		d = q
		goto c
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	e5 = Fn10003(m, b+96)
	a = m.M
	if e5 == 0 {
		d = q
		goto c
	}
	goto ae
ag:
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = fa
	goto ai
ah:
	fB = *(*float64)(unsafe.Add(a, uint32(p)))
	bn = base.I32_trunc_sat_f64_u(fB)
	if bn != 0 {
		goto aV
	}
	bo = 2
aW:
	*(*int32)(unsafe.Add(a, _consts[44])) = bo
	if bn != 0 {
		goto aX
	}
	bp = l1 + 48
aY:
	al = bp
	goto aj
aV:
	bo = 1
	goto aW
aX:
	bp = p
	goto aY
s:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	goto t
aO:
	if o&4398046511104 != 0 {
		bq = b + 816
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
N:
	br = 2
	if am != br {
		d = an
		goto c
	}
	bJ = bG
	aR = aO
	bs = br
	goto M
aP:
	if aQ == 0 {
		goto r
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dO
	fh = Fn10003(m, b+16)
	a = m.M
	if fh == 0 {
		goto r
	}
	goto N
aN:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aS
	goto j
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bI, b, bJ, bK, bL, G, i, d, bM, H, bN, bO, bP, bQ, bR, bS int32
	var bT, ah, ai, bU, aj, w, I, ak, al, am, x, an, ao, ap, aq, J int32
	var y, z, ar, as, K, at, au, A, bV, av, L, bW, bX, s, aw, ax int32
	var bY, bZ, b0, N, b1, b2, b3, b4, O, b5, P, b6, b7, Q, b8, b9 int32
	var ca, cb, cc, cd, ce, R, ay, g, cf, cg, az, ch, ci, cj, ck, cl int32
	var cm, cn, co, S, aA, e, cp, cq, aB, cr, cs, ct, B, C, aC, cu int32
	var cv, cw, cx, cy, cz, T, aD, f, cA, cB, aE, cC, cD, cE int32
	var c, cF, cG, aF, cH, D, cI, cJ, cK, cL, aG, cM, cN, cO, U, aH int64
	var cP, aI, cQ, cR, cS, cT, cU, cV, cW, cX, t, V, q, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, W, X, Y, Z, aU, aV, aa, ab int64
	var E, ac, aW, ad, aX, cY, cZ, aY, aZ, a0, a1, c0, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, a2, a3, a4, db, F, dc, dd, de, df, dg int64
	var dh, a5, di, dj, a6, dk, a7, a8, dl, dm, dn, do, a9, dp, dq, dr int64
	var ds, dt, du, dv, ba, r, bb, bc, bd, be, dw, dx, bf, dy, dz, dA int64
	var dB, dC, bg, dD, bh, dE, dF, bi, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, bj, dP, bk, dQ, dR, dS, dT, dU, bl, dV, dW, ae, dX, dY, dZ int64
	var d0, bm, d1, d2, d3, d4, d5, bn, d6, d7, d8, bo, d9, bp, ea, eb int64
	var ec, ed, ee, bq, ef, br, eg, eh, ei, bs, ej, ek, el, em, en, eo int64
	var ep, eq, er, bt int64
	var bu, j, u, es, k, bv, et, eu, h, l, bw, bx, v, by, bz, bA float64
	var ev, ew, bB, af, bC, ex, n, ey, ez, eA, eB, eC, bD, bE, eD, o float64
	var eE, eF, eG, eH, ag, bF, eI, eJ, eK, p, eL, eM, eN, eO, eP, bG float64
	var bH, eQ, eR float64
	bI = m.G0
	b = bI - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1440) {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bJ-(b+1440)) < 131073 {
		goto k
	}
	Fn8678(m, b+1440)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
k:
	c = 0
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
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cG
	Fn10157(m, b+1424, b+944, 3152, 5528328)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bu = float64(216)
	G = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	switch G {
	case 0:
		goto z
	case 1:
		j = bu
		goto d
	case 2:
		goto A
	case 3:
		goto l
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	default:
	}
	if G == 67 {
		goto E
	}
	if G != 195 {
		goto l
	}
E:
	j = float64(2856)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = u
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	es = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aF
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cH
	Fn10157(m, b+1376, b+928, 3152, 5528400)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch H {
	case 0:
		goto F
	case 1:
		k = bu
		goto e
	case 2:
		goto G
	case 3:
		goto m
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	default:
	}
	if H == 67 {
		goto K
	}
	if H != 195 {
		goto m
	}
K:
	k = float64(2856)
e:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = D
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	bN = Fn10130(m, b+912, b+896)
	a = m.M
	if bN == 0 {
		goto L
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cL
	Fn10157(m, b+3488, b+880, 3152, 5528472)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aG
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cM
	if base.I32_wrap_i64(aG) != 4 {
		goto M
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cO
	Fn10157(m, b+3488, b+768, 3152, 5528544)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = u
	U = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	bv = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bv
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	et = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aH
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	Fn10157(m, b+1360, b+752, 3152, 5528616)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if base.I32_wrap_i64(U) == 4 {
		goto N
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if aI&4294967295 != 4 {
		goto O
	}
N:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cT
	Fn9070(m, b+1344, 4, b+704, b+688)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
P:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cZ
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aY
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	Fn9064(m, b+1072, b+672)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if a1 != 1 {
		goto Q
	}
	s = base.B2i32(a0 == 1) & base.F64_eq(bz, bA)
h:
	af = base.F64_convert_i32_s(s)
R:
	bC = float64(0)
	if base.F64_gt(af, bC)|base.F64_lt(af, bC) != 0 {
		goto j
	}
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dj
	Fn10157(m, b+3488, b+592, 710344, 5528832)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a6
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dk
	if base.I32_wrap_i64(a6) != 72 {
		goto S
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	b2 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(ex))+12))
	if b2 == 0 {
		goto T
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	Fn10157(m, b+1392, b+400, 111680, 5528904)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	Fn10157(m, b+3488, b+384, 3152, 5528976)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a9
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dp
	O = base.I32_wrap_i64(a9)
	switch O {
	case 0:
		goto U
	case 1:
		p = float64(216)
		goto f
	case 2:
		goto V
	case 3:
		goto n
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	default:
	}
	if O == 67 {
		goto Z
	}
	if O != 195 {
		goto n
	}
Z:
	p = float64(2856)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = u
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d9
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ea
	Fn10157(m, b+3488, b+368, 3152, 5529048)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ed
	Fn10157(m, b+3488, b+352, 3152, 5529120)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	eO = *(*float64)(unsafe.Add(a, uint32(d)+24))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ef
	Fn10157(m, b+1248, b+336, 721672, 5529192)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(br+-1) {
		goto aa
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bH = float64(0)
	T = base.F64_gt(bG, bH) | base.F64_lt(bG, bH) ^ 1
o:
	aD = 6
	Fn9120(m, b+1232, aD)
	a = m.M
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	f = i + base.I32_trunc_sat_f64_u(eQ)
	eR = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = eR
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(cx)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ei)
	cA = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cA)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(eb)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ee)
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(cB)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694674613471281152
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = eM
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = eN
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = eO
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = base.F64_convert_i32_u(T)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if aE != 0 {
		goto ab
	}
	cC = Fn10115(m, 748288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(cC)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = el
	Fn9394(m, b+3488, b+304, 2492304, b+288)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
ac:
	em = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = er
	Fn9870(m, b+3488, b+272, b+256, b+240)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
j:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	m.G0 = b + 3504
	return
a:
	return
A:
	j = float64(96584)
	goto d
l:
	j = float64(111656)
	goto d
B:
	j = float64(96632)
	goto d
C:
	j = float64(96616)
	goto d
D:
	j = float64(96600)
	goto d
z:
	j = float64(536)
	goto d
G:
	k = float64(96584)
	goto e
m:
	k = float64(111656)
	goto e
H:
	k = float64(96632)
	goto e
I:
	k = float64(96616)
	goto e
J:
	k = float64(96600)
	goto e
F:
	k = float64(536)
	goto e
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = u
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dP
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	Fn10157(m, b+1328, b+208, 3152, 5529336)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dU
	Fn10157(m, b+1296, b+192, 3152, 5529408)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = eF
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	eG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	Fn10157(m, b+3488, b+176, 721672, 5529480)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = ag
	if 1 < uint64(ae+-1) {
		goto ad
	}
	bF = float64(0)
	S = base.F64_gt(ag, bF) | base.F64_lt(ag, bF) ^ 1
p:
	aA = 6
	Fn9120(m, b+1264, aA)
	a = m.M
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	e = i + base.I32_trunc_sat_f64_u(eI)
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eJ
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694674613471281152
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dZ)
	cp = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cp)
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = eK
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(d0)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(dW)
	cq = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(cq)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = eH
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = eG
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = base.F64_convert_i32_u(S)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	if aB != 0 {
		goto ae
	}
	cr = Fn10115(m, 748352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(cr)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bm
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d3
	Fn9394(m, b+3488, b+144, 2492376, b+128)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
af:
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	B = Fn10049(m, ct, 72)
	a = m.M
	C = i + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d5
	Fn10109(m, B, aC, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(B)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d8
	Fn9301(m, b+3488, b+96, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto j
c:
	ey = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ey
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dy
	Fn10157(m, b+3488, b+544, 3152, 6295128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	ez = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dB
	Fn10157(m, b+3488, b+528, 3152, 6295200)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	eB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eB
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bg
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	eC = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dD
	Fn10157(m, b+1184, b+512, 721672, 6295272)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(bh+-1) {
		goto ag
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bE = float64(0)
	R = base.F64_gt(bD, bE) | base.F64_lt(bD, bE) ^ 1
q:
	ay = 6
	Fn9120(m, b+1168, ay)
	a = m.M
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	g = i + base.I32_trunc_sat_f64_u(eD)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(cc)
	cf = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(cf)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dC)
	cg = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694674613471281152
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ez
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = eA
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = eC
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = base.F64_convert_i32_u(R)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	if az != 0 {
		goto ah
	}
	ch = Fn10115(m, 906408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ch)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	Fn9394(m, b+3488, b+480, 5529552, b+464)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
ai:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dO
	Fn9870(m, b+3488, b+448, b+432, b+416)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto j
aj:
	n = float64(96584)
	goto c
ak:
	o = float64(96584)
	goto b
V:
	p = float64(96584)
	goto f
L:
	ba = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ba
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = r
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bb
	bc = 4694674132434944000
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	be = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	Fn9118(m, b+1152, b+64, b+48, b+32, b+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	Fn10015(m, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(aw)
	ax = i + aw
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[49]))))
	ev = *(*float64)(unsafe.Add(a, uint32(ax)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = da
	Fn10157(m, b+3488, b+864, 3152, 5528688)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a3
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ew = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	db = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = db
	Fn10157(m, b+1312, b+848, 3152, 5528760)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dh
	Fn9876(m, b+1040, b+832, b+816, b+800, b+784)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if a5 != 1 {
		goto al
	}
	N = base.F64_eq(bB, float64(0))
r:
	af = base.F64_convert_i32_u(N)
	goto R
O:
	if U == 1 {
		h = bv
		goto am
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cV
	Fn9067(m, b+3488, b+736)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	h = eu
am:
	if aI == 1 {
		ah = b + 1360
		goto an
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cX
	Fn9067(m, b+3488, b+720)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ah = b + 3488
an:
	l = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_le(l, float64(2.147483647e+09)) == 0 {
		goto g
	}
	if base.F64_gt(h, float64(0)) == 0 {
		goto g
	}
	if base.F64_le(h, float64(2.147483647e+09)) == 0 {
		goto g
	}
	if base.F64_ge(l, float64(1)) == 0 {
		goto g
	}
	if base.F64_ne(h, base.F64_trunc(h)) != 0 {
		goto g
	}
	ai = base.I32_trunc_sat_f64_s(l)
	if base.F64_ne(l, base.F64_convert_i32_s(ai)) != 0 {
		goto g
	}
	bU = base.I32_rem_s(base.I32_trunc_sat_f64_s(h), ai)
	by = base.F64_convert_i32_s(bU)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = by
	goto P
g:
	t = base.I64_reinterpret_f64(l)
	V = t << 1
	if V == 0 {
		goto s
	}
	if base.F64_ne(l, l) != 0 {
		goto s
	}
	q = base.I64_reinterpret_f64(h)
	aj = 2047
	w = base.I32_wrap_i64(int64(uint64(q)>>52)) & aj
	if w != aj {
		goto ap
	}
s:
	bw = base.F64_mul(h, l)
	v = base.F64_div(bw, bw)
i:
	by = v
	goto ao
ap:
	aJ = q << 1
	if uint64(V) < uint64(aJ) {
		goto aq
	}
	if aJ == V {
		goto ar
	}
	bx = h
as:
	v = bx
	goto i
aq:
	I = base.I32_wrap_i64(int64(uint64(t)>>52)) & 2047
	if w != 0 {
		goto at
	}
	ak = 0
	aK = q << 12
	if aK < 0 {
		x = ak
		goto au
	}
	aL = aK
	al = ak
av:
	am = al + -1
	aM = aL << 1
	if -1 < aM {
		aL = aM
		al = am
		goto av
	}
	x = am
au:
	aN = q << (uint(base.I64_extend_i32_u(1-x)) % 64)
	if I != 0 {
		aP = aN
		an = x
		goto t
	}
	aQ = aN
	ao = x
aw:
	aR = t << 12
	if 0 <= aR {
		goto ax
	}
	J = 0
ay:
	W = t << (uint(base.I64_extend_i32_u(1-J)) % 64)
	X = aQ
	y = ao
	z = J
az:
	if y <= z {
		aa = X
		K = y
		goto u
	}
	Y = X
	ar = y
aA:
	Z = Y - W
	if Z <= -1 {
		aU = Y
		goto v
	}
	if Z != 0 {
		aU = Z
		goto v
	}
	v = base.F64_mul(h, float64(0))
	goto i
ar:
	bx = base.F64_mul(h, float64(0))
	goto as
t:
	W = t&4503599627370495 | 4503599627370496
	X = aP
	y = an
	z = I
	goto az
at:
	aO = q&4503599627370495 | 4503599627370496
	if I == 0 {
		aQ = aO
		ao = w
		goto aw
	}
	aP = aO
	an = w
	goto t
ax:
	aS = aR
	ap = 0
aB:
	aq = ap + -1
	aT = aS << 1
	if -1 < aT {
		aS = aT
		ap = aq
		goto aB
	}
	J = aq
	goto ay
u:
	ab = aa - W
	if ab <= -1 {
		E = aa
		goto w
	}
	if ab != 0 {
		E = ab
		goto w
	}
	v = base.F64_mul(h, float64(0))
	goto i
aC:
	aa = aV
	K = z
	goto u
v:
	aV = aU << 1
	as = ar + -1
	if z < as {
		Y = aV
		ar = as
		goto aA
	}
	goto aC
w:
	if 4503599627370495 < uint64(E) {
		ad = E
		A = K
		goto aD
	}
	ac = E
	at = K
aE:
	au = at + -1
	aW = ac << 1
	if uint64(ac) < 2251799813685248 {
		ac = aW
		at = au
		goto aE
	}
	ad = aW
	A = au
aD:
	if A <= 0 {
		goto aF
	}
	aX = ad + -4503599627370496 | base.I64_extend_i32_u(A)<<52
aG:
	v = base.F64_reinterpret_i64(aX | q&int64(-9223372036854775807-1))
	goto i
aF:
	aX = int64(uint64(ad) >> (uint(base.I64_extend_i32_u(1-A)) % 64))
	goto aG
Q:
	av = base.I32_wrap_i64(a0)
	L = base.I32_wrap_i64(a1)
	if L&-129 != 67 {
		goto aH
	}
	if av&-129 == 67 {
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = c1
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = c2
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = c3
		bW = Fn10130(m, b+624, b+608)
		a = m.M
		s = bW
		goto h
	}
aH:
	if L != av {
		s = 0
		goto h
	}
	if L == 4 {
		c4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
		*(*int64)(unsafe.Add(a, uint32(b)+664)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
		*(*int64)(unsafe.Add(a, uint32(b)+656)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = c7
		bX = Fn10146(m, b+656, b+640)
		a = m.M
		s = base.B2i32(bX == 0)
		goto h
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(bz) == base.I32_trunc_sat_f64_u(bA))
	goto h
al:
	if base.I32_wrap_i64(a5) != 1 {
		N = 0
		goto r
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(bB) == 0)
	goto r
S:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dt
	Fn10157(m, b+1232, b+576, 111680, 6294984)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dv
	Fn10157(m, b+3488, b+560, 3152, 6295056)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	switch Q {
	case 0:
		goto aI
	case 1:
		n = float64(216)
		goto c
	case 2:
		goto aj
	case 3:
		goto x
	case 4:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	default:
	}
	if Q == 67 {
		goto aM
	}
	if Q != 195 {
		goto x
	}
aM:
	n = float64(2856)
	goto c
T:
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dr
	Fn10157(m, b+1408, b+224, 3152, 5529264)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	switch P {
	case 0:
		goto aN
	case 1:
		o = float64(216)
		goto b
	case 2:
		goto ak
	case 3:
		goto y
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	default:
	}
	if P == 67 {
		goto aR
	}
	if P != 195 {
		goto y
	}
aR:
	o = float64(2856)
	goto b
n:
	p = float64(111656)
	goto f
W:
	p = float64(96632)
	goto f
X:
	p = float64(96616)
	goto f
Y:
	p = float64(96600)
	goto f
U:
	p = float64(536)
	goto f
y:
	o = float64(111656)
	goto b
aO:
	o = float64(96632)
	goto b
aP:
	o = float64(96616)
	goto b
aQ:
	o = float64(96600)
	goto b
aN:
	o = float64(536)
	goto b
x:
	n = float64(111656)
	goto c
aJ:
	n = float64(96632)
	goto c
aK:
	n = float64(96616)
	goto c
aL:
	n = float64(96600)
	goto c
aI:
	n = float64(536)
	goto c
ag:
	if base.B2i32(bh == 0) != 0 {
		R = 1
		goto q
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dF
	ce = Fn10003(m, b+496)
	a = m.M
	R = base.B2i32(ce == 0)
	goto q
ah:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(az)
	goto ai
ad:
	if base.B2i32(ae == 0) != 0 {
		S = 1
		goto p
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	co = Fn10003(m, b+160)
	a = m.M
	S = base.B2i32(co == 0)
	goto p
ae:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aB)
	goto af
aa:
	if base.B2i32(br == 0) != 0 {
		T = 1
		goto o
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eh
	cz = Fn10003(m, b+320)
	a = m.M
	T = base.B2i32(cz == 0)
	goto o
ab:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aE)
	goto ac
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var f, bb, bc, bd, be, g, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, h, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL int32
	var c, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, j, b1, b2, k, b3, b4, b5, l, n, b6, b7, b8, b9, ca, cb int64
	var o, cc, cd, ce, cf, cg, p, q, ch, ci, r, cj, ck, s, t, cl int64
	var cm, u, cn, co, v, cp, cq, w, x, cr, cs, ct, y, z, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var A, B, cM, cN, cO, cP, cQ, cR, C, cS, cT, e, D, E, F, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, G, H, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, I, J, dk, dl, dm int64
	var dn, K, L, do, dp, dq, dr, N, O, P, Q, R, S, ds, dt, du int64
	var dv, dw, dx, T, U, V, W, dy, dz, X, dA, dB, Y, dC, dD, Z int64
	var aa, dE, dF, dG, ab, ac, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, ad, ae, dT, dU, dV, dW, dX, dY, dZ, d0, af, ag, d1, d2 int64
	var d3, d4, d5, d6, ah, d7, d8, ai, aj, d9, ea, eb, ec, ak, al, ed int64
	var ee, am, an, ef, eg, ao, ap, aq, ar, eh, ei, ej, ek, el, em, en int64
	var eo, ep, eq, er, es int64
	var as, et, at, au, eu, av, aw, ev, ax, ay, ew, az, aA, ex, aB, aC float64
	var ey, ez, eA, aD, aE, eB, aF, aG float64
	aH = m.G0
	b = aH - 4032
	m.G0 = b
	if 33030144 <= uint32(b+1984) {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aI-(b+1984)) < 131073 {
		goto i
	}
	Fn8678(m, b+1984)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
i:
	c = 0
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
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bN
	Fn10157(m, b+1968, b+1488, 97528, 4482456)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bP
	aL = Fn10129(m, b+1472, 368, 4)
	a = m.M
	if aL == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	as = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = as
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	d = aM + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	et = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bQ
	Fn10157(m, b+1920, b+1456, 123464, 4482528)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bU
	Fn10157(m, b+1888, b+1440, 3152, 4482600)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b0
	Fn9870(m, b+1792, b+1424, b+1408, b+1392)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(j+-1) {
		goto q
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto e
	}
c:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto r
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = s
	t = 4683294461965369344
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = s
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cm
	Fn10004(m, l0, b+1184, b+1168)
	a = m.M
b:
	m.G0 = b + 4032
	return
a:
	return
d:
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ec
	Fn10157(m, b+1744, b+160, 97528, 4483536)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	bE = Fn10129(m, b+144, 281760, 7)
	a = m.M
	if bE == 0 {
		goto k
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ee
	Fn10157(m, b+1744, b+128, 3152, 4483608)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	bG = Fn10129(m, b+112, 246912, 1)
	a = m.M
	if bG != 0 {
		goto s
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eg
	Fn10157(m, b+1744, b+96, 3152, 4483680)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	bI = Fn10129(m, b+80, 111728, 1)
	a = m.M
	if bI == 0 {
		goto k
	}
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 0 {
		goto t
	}
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aq
	ar = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	eh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ei
	Fn10004(m, l0, b+64, b+48)
	a = m.M
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(l1)
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	h = br + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(h)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = X
	eA = *(*float64)(unsafe.Add(a, uint32(h)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = eA
	if X != 9 {
		goto v
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dB
	Fn8778(m, b+1536, b+368)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(Y+-1) {
		goto w
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto l
	}
m:
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d0
	Fn10157(m, b+1744, b+256, 3152, 4483464)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ag
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	Fn8800(m, b+1744, b+240, b+224)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d4
x:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d6
y:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(ah+-1) {
		goto z
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto d
	}
A:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bC == 0 {
		goto B
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	aj = 4689171489054785536
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ea
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto b
C:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		goto D
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = V
	W = 4689165991496646656
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dz
	Fn10004(m, l0, b+512, b+496)
	a = m.M
	goto b
j:
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dx
	Fn10157(m, b+1744, b+480, 97528, 4483248)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	bp = Fn10129(m, b+464, 315504, 10)
	a = m.M
	if bp != 0 {
		goto u
	}
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = as
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = u
	ew = *(*float64)(unsafe.Add(a, uint32(d)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = ew
	if u != 9 {
		goto E
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = co
	Fn8778(m, b+1696, b+1072)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(v+-1) {
		goto F
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto n
	}
o:
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cL
	Fn10157(m, b+1744, b+960, 3152, 4483032)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = B
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A
	Fn8800(m, b+1744, b+944, b+928)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cP
G:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cR
H:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if 1 < uint64(C+-1) {
		goto I
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto p
	}
g:
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dn
	Fn10157(m, b+1952, b+656, 3152, 4483104)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dp
	Fn9878(m, b+1936, b+640, b+624)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dr
	Fn10157(m, b+1744, b+608, 3152, 4483176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = P
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	Fn9878(m, b+1744, b+592, b+576)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	Fn9919(m, b+1568, b+560)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dv
	bn = Fn10154(m, b+544, b+528)
	a = m.M
	if bn == 0 {
		goto C
	}
	goto j
e:
	eu = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eu
	k = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = k
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b3
	Fn10157(m, b+1856, b+1360, 123592, 4482672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b5
	Fn10157(m, b+1840, b+1344, 3152, 4482744)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cb
	Fn9876(m, b+1776, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(o+-1) {
		goto J
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto h
	}
	goto c
q:
	if j == 0 {
		goto e
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b2
	aQ = Fn10003(m, b+1376)
	a = m.M
	if aQ != 0 {
		goto c
	}
	goto e
h:
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ce
	ev = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = ev
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cg
	Fn10157(m, b+1744, b+1248, 3152, 4482816)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = q
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	Fn9886(m, b+1728, b+1232, b+1216)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(r+-1) {
		goto K
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto c
	}
	goto f
J:
	if o == 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cd
	aU = Fn10003(m, b+1264)
	a = m.M
	if aU != 0 {
		goto c
	}
	goto h
K:
	if r == 0 {
		goto f
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ck
	aX = Fn10003(m, b+1200)
	a = m.M
	if aX == 0 {
		goto f
	}
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683294461965369344
	goto b
E:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cz
	Fn10157(m, b+1824, b+1152, 97168, 6254736)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cB
	Fn10157(m, b+1808, b+1136, 3152, 6254808)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cH
	Fn9870(m, b+1744, b+1120, b+1104, b+1088)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cJ
	goto H
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = w
	Fn10157(m, b+1744, b+1040, 97168, 4482888)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cr
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = ex
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ct
	Fn10157(m, b+1744, b+1024, 3152, 4482960)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = z
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = y
	Fn9870(m, b+1904, b+1008, b+992, b+976)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto G
F:
	if v == 0 {
		goto o
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cq
	aZ = Fn10003(m, b+1056)
	a = m.M
	if aZ == 0 {
		goto o
	}
	goto n
p:
	e = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	D = e & 4294967295
	if D != 4 {
		goto L
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = F
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cU
	Fn9070(m, b+1744, 1, b+880, b+864)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cX
M:
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c3
	Fn9878(m, b+1664, b+848, b+832)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c5
	bc = Fn10129(m, b+816, 127440, 1)
	a = m.M
	if bc != 0 {
		goto N
	}
	if D != 4 {
		goto O
	}
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = G
	H = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = H
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c6
	Fn9070(m, b+1744, 1, b+784, b+768)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c9
P:
	dc = *(*int64)(unsafe.Add(a, uint32(l6)))
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	de = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dc
	df = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dh
	Fn9874(m, b+1632, b+752, b+736, b+720)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dj
	bg = Fn10129(m, b+704, 315936, 2)
	a = m.M
	if bg == 0 {
		goto g
	}
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto Q
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = I
	J = 4685599862970908672
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dl
	Fn10004(m, l0, b+688, b+672)
	a = m.M
	goto b
I:
	if C == 0 {
		goto g
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cT
	a8 = Fn10003(m, b+912)
	a = m.M
	if a8 == 0 {
		goto g
	}
	goto p
L:
	if e == 1 {
		f = l5
		goto R
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cZ
	Fn9067(m, b+1744, b+896)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = b + 1744
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	ey = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_add(ey, float64(-1))
	goto M
O:
	if e == 1 {
		g = l5
		goto S
	}
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = db
	Fn9067(m, b+1744, b+800)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = b + 1744
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	ez = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_add(ez, float64(-2))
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
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dO
	Fn10157(m, b+1744, b+448, 97168, 6254880)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	Fn10157(m, b+1744, b+432, 3152, 6254952)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ae
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ad
	Fn9870(m, b+1744, b+416, b+400, b+384)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dY
	goto y
l:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	Fn10157(m, b+1744, b+336, 97168, 4483320)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dE
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = eB
	dF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dG
	Fn10157(m, b+1744, b+320, 3152, 4483392)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ac
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	Fn9870(m, b+1744, b+304, b+288, b+272)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dM
	goto x
w:
	if Y == 0 {
		goto m
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dD
	bs = Fn10003(m, b+352)
	a = m.M
	if bs == 0 {
		goto m
	}
	goto l
z:
	if ah == 0 {
		goto d
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	bB = Fn10003(m, b+208)
	a = m.M
	if bB == 0 {
		goto d
	}
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689171489054785536
	goto b
k:
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	Fn10157(m, b+1744, b+32, 97528, 4483752)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = em
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL == 0 {
		goto T
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eq
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4689163929912344576
	goto b
T:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(l0))) = es
	goto b
}
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bR, b, bS, bT, e, aB, G, aC, bU, h, aD, bV, bW, aE, bX, V int32
	var aF, aG, aH, H, z, aI, bY, aJ, aK, i, aL, W, bZ, b0, b1, aM int32
	var b2, b3, aN, X, Y, Z, b4, I, J, K, f, b5, aa, aO, aP, b6 int32
	var b7, aQ, aR, j, aS, ab, b8, b9, ca, aT, cb, cc, cd, ce, ac, cf int32
	var aU, aV, aW, k, aX, ad, cg, ch, ci, aY, cj, ck, cl, cm, cn, aZ int32
	var a0, l, a1, ae, co, cp, cq, a2, cr, cs, ct, cu, af, cv, a3, a4 int32
	var a5, n, a6, ag, cw, cx, cy, a7, cz, cA, cB, cC, A, L, a8, cD int32
	var cE, ah, cF, a9, N, cG, cH, cI, ba, O, bb, bc, ai, cJ, cK, B int32
	var bd, be, cL, cM, cN, bf, bg, bh, bi, bj, cO, bk, bl, cP, cQ, bm int32
	var cR int32
	var d, g, cS, aj, bn, cT, cU, C, bo, P, cV, cW, cX, cY, cZ, c0 int64
	var o, c1, c2, c3, c4, bp, bq, c5, br, c6, c7, c8, ak, c9, da, db int64
	var dc, dd, de, bs, df, dg, dh, di, dj, dk, bt, bu, dl, p, dm, al int64
	var bv, dn, do, Q, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, v, dG, dH, am, q, dI, an, bw, dJ, dK, ao int64
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, r, d9, ap, bx, ea, eb, R, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var w, et, eu, aq, s, ev, ar, by, ew, ex, as, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int64
	var eT, bz, eU, eV, eW, eX, eY, bA, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, bB, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, at, fp, fq, fr, fs, ft, fu, bC, bD, bE int64
	var fv, bF, fw, D, bG, S, t, fx, au, c, bH, bI, fy, fz, fA, bJ float64
	var fB, T, fC, x, bK, av, fD, fE, bL, fF, aw, fG, fH, bM, fI, U float64
	var fJ, y, bN, ax, fK, fL, bO, fM, ay, fN, E, fO, fP, fQ, u, F float64
	var fR, fS, bP, az, bQ, fT, fU, aA float64
	bR = m.G0
	b = bR - 3296
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bS-(b+1232)) < 131073 {
		goto q
	}
	Fn8678(m, b+1232)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
q:
	d = 0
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = Fn10115(m, 429832)
	a = m.M
	G = e + aB
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if aC < 1 {
		goto U
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	h = 0
	aD = aC
V:
	if uint32(aD) <= uint32(h) {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(bV) <= uint32(h) {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+bW+h<<3)))
	if g == 0 {
		goto g
	}
	if uint64(g) < 18444492273895866368 {
		goto W
	}
	if g&4398046511104 == 0 {
		goto X
	}
	aE = b + 3280
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fv = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	aj = cS
	bF = fv
Y:
	if base.I32_wrap_i64(aj) != 0 {
		C = aj
		D = bF
		goto Z
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aB)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cT
	Fn9424(m, b+3280, b+944, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fw = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	C = cU
	D = fw
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = D
	V = h + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF != 72 {
		H = V
		z = aF
		P = C
		S = D
		goto r
	}
	if C == 1 {
		aJ = V
		t = D
		goto s
	}
	X = V
	Y = 72
	ak = C
	au = D
	Z = 1
t:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dc
	Fn9878(m, b+3280, b+896, b+880)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = de
	I = X
	J = Y
	c = au
	K = Z
	f = base.B2i32(ak == 1)
u:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(bs+-1) {
		goto aa
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) == 1 {
		goto v
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if I < bm {
		h = I
		aD = bm
		goto V
	}
U:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE
	m.G0 = b + 3296
	return
a:
	return
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.F64_gt(t, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto w
	}
	i = base.I32_trunc_sat_f64_u(t)
ac:
	if 2147483646 < uint32(i) {
		goto x
	}
	if base.F64_ne(t, base.F64_convert_i32_u(i)) != 0 {
		goto x
	}
	fx = *(*float64)(unsafe.Add(a, uint32(l2)))
	aL = base.I32_trunc_sat_f64_u(fx)
	W = e + aL
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bZ) <= uint32(i) {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(b0) <= uint32(i) {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+b1+i<<3)))
	if o == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(o) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = o
i:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bq
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c5
	if base.I32_wrap_i64(bq) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aL)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = br
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c6
	Fn9424(m, b+1184, b+832, i)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
ae:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c8
af:
	aN = 1
	I = aJ
	J = 72
	c = t
	K = aN
	f = aN
	goto u
r:
	aI = 0
	if z&-129 != 67 {
		X = H
		Y = z
		ak = P
		au = S
		Z = aI
		goto t
	}
	if P != 1 {
		X = H
		Y = z
		ak = P
		au = S
		Z = aI
		goto t
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cY
	Fn9060(m, b+3280, b+928, b+912)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c0
	I = H
	J = z
	c = S
	K = 0
	f = 1
	goto u
W:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bo
	aG = h + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g
	bG = base.F64_reinterpret_i64(g)
	if aH == 72 {
		aJ = aG
		t = bG
		goto s
	}
	H = aG
	z = aH
	P = bo
	S = bG
	goto r
X:
	aj = int64(uint64(g)>>43) & 255
	bF = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto Y
w:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ag
	}
	aK = 0
ah:
	i = aK
	goto ac
ag:
	aK = -1
	goto ah
h:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bp
	goto i
x:
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c4
	Fn9878(m, b+1200, b+864, b+848)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto af
ad:
	if o&4398046511104 != 0 {
		aM = b + 3280
		*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto i
v:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dk
	aa = 0
	aO = Fn10106(m, aa, 2)
	a = m.M
	aP = e + aO
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aO)
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if b6 == aa {
		goto ai
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bt
	Fn10157(m, b+3280, b+800, 178256, 3685416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dl
	fy = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fy
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ != 72 {
		goto aj
	}
	if f == 0 {
		goto y
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(c)
ak:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	fz = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = base.I32_trunc_sat_f64_u(fz)
	ab = e + aS
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(b8) <= uint32(j) {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(b9) <= uint32(j) {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+ca+j<<3)))
	if p == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(p) {
		goto al
	}
	Q = 1
	T = base.F64_reinterpret_i64(p)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = T
	v = Q
	ac = 1
	x = T
am:
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = v
	if 1 < uint64(v+-1) {
		goto an
	}
	bK = float64(0)
	if base.F64_gt(x, bK)|base.F64_lt(x, bK) != 1 {
		goto j
	}
	am = v
	av = x
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = av
	if K == 0 {
		goto ao
	}
	if ac == 0 {
		goto D
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto E
	}
	k = base.I32_trunc_sat_f64_u(c)
ap:
	if 2147483646 < uint32(k) {
		goto F
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto F
	}
	fD = *(*float64)(unsafe.Add(a, uint32(l2)))
	aX = base.I32_trunc_sat_f64_u(fD)
	ad = e + aX
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(cg) <= uint32(k) {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(ch) <= uint32(k) {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+ci+k<<3)))
	if q == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(q) {
		goto aq
	}
	ao = 1
	aw = base.F64_reinterpret_i64(q)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aw
k:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	Fn9876(m, b+1152, b+544, b+528, b+512, b+496)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
ar:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1208)))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if cE != 1 {
		goto as
	}
	ah = base.I32_wrap_i64(bA)
	if ah == 72 {
		goto at
	}
	if ah == 81 {
		goto au
	}
	if ah != 0 {
		goto av
	}
	Fn10017(m, 42, 96824)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if bs == 0 {
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dg
	b5 = Fn10003(m, b+816)
	a = m.M
	if b5 == 0 {
		goto b
	}
	goto v
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 72 {
		goto aw
	}
	if f == 0 {
		goto H
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto I
	}
	l = base.I32_trunc_sat_f64_u(c)
ax:
	if 2147483646 < uint32(l) {
		goto J
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto J
	}
	fG = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = base.I32_trunc_sat_f64_u(fG)
	ae = e + a1
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(co) <= uint32(l) {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(cp) <= uint32(l) {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+cq+l<<3)))
	if r == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(r) {
		goto ay
	}
	R = 1
	U = base.F64_reinterpret_i64(r)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = U
	w = R
	af = 1
	y = U
az:
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = w
	if 1 < uint64(w+-1) {
		goto aA
	}
	bN = float64(0)
	if base.F64_gt(y, bN)|base.F64_lt(y, bN) != 1 {
		goto l
	}
	aq = w
	ax = y
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ax
	if K == 0 {
		goto aB
	}
	if af == 0 {
		goto M
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto N
	}
	n = base.I32_trunc_sat_f64_u(c)
aC:
	if 2147483646 < uint32(n) {
		goto O
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto O
	}
	fK = *(*float64)(unsafe.Add(a, uint32(l2)))
	a6 = base.I32_trunc_sat_f64_u(fK)
	ag = e + a6
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(cw) <= uint32(n) {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(cx) <= uint32(n) {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+cy+n<<3)))
	if s == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(s) {
		goto aD
	}
	as = 1
	ay = base.F64_reinterpret_i64(s)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ay
m:
	A = Fn10049(m, bU, 72)
	a = m.M
	L = e + A
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = A + 16
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eR
	Fn10109(m, A, a8, b+240)
	a = m.M
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eT
	Fn10109(m, A, 1, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(A)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eW
	Fn9289(m, b+3280, b+208, b+192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eY
	goto ar
n:
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	v = dF
	ac = f
	x = fC
	goto am
y:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dC
	Fn9878(m, b+3280, b+752, b+736)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dE
	goto n
aj:
	if base.B2i32(aQ&-129 == 67)&f != 1 {
		goto y
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dw
	Fn9060(m, b+3280, b+784, b+768)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dy
	goto n
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aE
	}
	aR = 0
aF:
	j = aR
	goto ak
aE:
	aR = -1
	goto aF
A:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ds
	Fn9878(m, b+1104, b+720, b+704)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto n
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aS)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dn
	Fn9424(m, b+3280, b+688, j)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fB = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	Q = do
	T = fB
	goto B
al:
	if p&4398046511104 == 0 {
		goto aG
	}
	aT = b + 3280
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	al = dm
	bJ = fA
aH:
	if base.I32_wrap_i64(al) != 0 {
		Q = al
		T = bJ
		goto B
	}
	goto c
aG:
	al = int64(uint64(p)>>43) & 255
	bJ = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aH
j:
	aU = 0
	aV = Fn10106(m, aU, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = aU
	am = 72
	av = base.F64_convert_i32_u(aV)
	goto C
an:
	if v == 0 {
		goto j
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dH
	cf = Fn10003(m, b+672)
	a = m.M
	if cf != 0 {
		am = v
		av = x
		goto C
	}
	goto j
D:
	dV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dY
	Fn9878(m, b+3280, b+624, b+608)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d0
	goto k
ao:
	if base.B2i32(J&-129 == 67)&ac != 1 {
		goto D
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dS
	Fn9060(m, b+3280, b+656, b+640)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dU
	goto k
E:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aI
	}
	aW = 0
aJ:
	k = aW
	goto ap
aI:
	aW = -1
	goto aJ
F:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dO
	Fn9878(m, b+1072, b+592, b+576)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aX)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dJ
	Fn9424(m, b+3280, b+560, k)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ao = dK
	aw = fF
	goto G
aq:
	if q&4398046511104 == 0 {
		goto aK
	}
	aY = b + 3280
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fE = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	an = dI
	bL = fE
aL:
	if base.I32_wrap_i64(an) != 0 {
		ao = an
		aw = bL
		goto G
	}
	goto d
aK:
	an = int64(uint64(q)>>43) & 255
	bL = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto aL
o:
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	es = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	w = es
	af = f
	y = fJ
	goto az
H:
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	Fn9878(m, b+3280, b+448, b+432)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = er
	goto o
aw:
	if base.B2i32(aZ&-129 == 67)&f != 1 {
		goto H
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	Fn9060(m, b+3280, b+480, b+464)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = el
	goto o
I:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aM
	}
	a0 = 0
aN:
	l = a0
	goto ax
aM:
	a0 = -1
	goto aN
J:
	ec = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ef
	Fn9878(m, b+1136, b+416, b+400)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(a1)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ea
	Fn9424(m, b+3280, b+384, l)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	R = eb
	U = fI
	goto K
ay:
	if r&4398046511104 == 0 {
		goto aO
	}
	a2 = b + 3280
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ap = d9
	bM = fH
aP:
	if base.I32_wrap_i64(ap) != 0 {
		R = ap
		U = bM
		goto K
	}
	goto e
aO:
	ap = int64(uint64(r)>>43) & 255
	bM = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto aP
l:
	a3 = 0
	a4 = Fn10106(m, a3, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+a4))) = a3
	aq = 72
	ax = base.F64_convert_i32_u(a4)
	goto L
aA:
	if w == 0 {
		goto l
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eu
	cv = Fn10003(m, b+368)
	a = m.M
	if cv != 0 {
		aq = w
		ax = y
		goto L
	}
	goto l
M:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eN
	Fn9878(m, b+3280, b+320, b+304)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eP
	goto m
aB:
	if base.B2i32(J&-129 == 67)&af != 1 {
		goto M
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eH
	Fn9060(m, b+3280, b+352, b+336)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eJ
	goto m
N:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aQ
	}
	a5 = 0
aR:
	n = a5
	goto aC
aQ:
	a5 = -1
	goto aR
O:
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eB
	Fn9878(m, b+3280, b+288, b+272)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eD
	goto m
f:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(a6)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	ew = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	Fn9424(m, b+3280, b+256, n)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	as = ex
	ay = fM
	goto P
aD:
	if s&4398046511104 == 0 {
		goto aS
	}
	a7 = b + 3280
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fL = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	ar = ev
	bO = fL
aT:
	if base.I32_wrap_i64(ar) != 0 {
		as = ar
		ay = bO
		goto P
	}
	goto f
aS:
	ar = int64(uint64(s)>>43) & 255
	bO = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aT
as:
	if bA == 0 {
		goto ab
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fu
	Fn9292(m, b+3280, b+176, b+160, b+144)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bC
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aA
	goto b
av:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fn
	Fn9292(m, b+3280, b+32, b+16, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	at = fo
	aA = fU
	goto p
au:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if bB != 1 {
		goto aU
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	u = fP
aV:
	F = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	O = base.I32_trunc_sat_f64_u(F)
aW:
	if base.F64_ne(F, base.F64_convert_i32_u(O)) != 0 {
		goto R
	}
	fR = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bb = e + base.I32_trunc_sat_f64_u(fR)
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != -1 {
		bj = bc
		goto aX
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ff
	ai = b + 112
	cJ = 0
	cK = m.G0
	B = cK - 16
	m.G0 = B
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	fS = *(*float64)(unsafe.Add(a, uint32(ai)))
	be = bd + base.I32_trunc_sat_f64_u(fS)
	cL = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(cL-cM+bd)))
	if cN&2147483647 == 2147483646 {
		bi = cJ
		goto aY
	}
	fg = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(B))) = fh
	bf = Fn9061(m, B)
	a = m.M
	bg = 0
	if bg < bf {
		goto aZ
	}
	bh = bg
a0:
	bi = bh
aY:
	m.G0 = B + 16
	bj = bi
aX:
	if uint32(bj) <= uint32(O) {
		goto R
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	bl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
a2:
	*(*uint8)(unsafe.Add(a, uint32(e+cO+O)+4)) = uint8(bl)
R:
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	at = bB
	aA = fT
	goto p
at:
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	E = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto S
	}
	N = base.I32_trunc_sat_f64_u(E)
a3:
	if 2147483646 < uint32(N) {
		goto T
	}
	if base.F64_ne(E, base.F64_convert_i32_u(N)) != 0 {
		goto T
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e0
	Fn10112(m, base.I32_trunc_sat_f64_u(fN), N, b+48)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e2
a4:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	at = e9
	aA = fO
	goto p
S:
	if base.F64_gt(E, float64(0)) != 0 {
		goto a5
	}
	a9 = 0
a6:
	N = a9
	goto a3
a5:
	a9 = -1
	goto a6
T:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e8
	Fn9292(m, b+1120, b+96, b+80, b+64)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto a4
aU:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if cH != 1 {
		goto a7
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fb
a8:
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	u = fQ
	goto aV
a7:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fd
	Fn9062(m, b+3280, b+128)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto a8
Q:
	if base.F64_gt(F, float64(0)) != 0 {
		goto a9
	}
	ba = 0
ba:
	O = ba
	goto aW
a9:
	ba = -1
	goto ba
aZ:
	bh = bf
	goto a0
a1:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		bk = 0
		goto bb
	}
	bP = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), bP)), u)
	if base.F64_lt(az, float64(0)) != 0 {
		goto bc
	}
	bQ = az
bd:
	bk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bQ))
bb:
	bl = bk
	goto a2
bc:
	bQ = base.F64_add(az, bP)
	goto bd
}
func Fn7090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cb, b, cc, cd, aj, c, l, ce, n, L, cf, ak, al, am, cg, an int32
	var ch, ao, o, ci, p, N, cj, ap, aq, ar, ck, cl, as, q, cm, r int32
	var O, cn, at, au, av, co, cp, aw, s, cq, t, P, cr, ax, ay, az int32
	var cs, aA, ct, cu, cv, f, cw, cx, cy, cz, cA, cB, aB, aC, cC, aD int32
	var aE, aF, cD, cE, aG, aH, aI, cF, aJ, aK, aL, aM, j, cG, u, Q int32
	var cH, aN, aO, aP, aQ, cI, aR, v, cJ, w, R, cK, aS, aT, aU, cL int32
	var aV, cM, cN, cO, cP, cQ, aW, k, cR, x, S, cS, aX, aY, aZ, a0 int32
	var cT, a1, y, cU, z, T, cV, a2, a3, a4, cW, cX, a5, A, cY, B int32
	var U, cZ, a6, a7, a8, c0, a9, c1, ba, C, c2, D, V, c3, bb, bc int32
	var bd, c4, c5, be, E, c6, F, W, c7, bf, bg, bh, c8, bi, c9, da int32
	var bj, G, db, H, X, dc, bk, bl, bm, dd, bn, de, bo, I, df, J int32
	var Y, dg, bp, bq, br, dh, bs, di, dj, dk, dl, dm int32
	var d, dn, do, dp, dq, dr, ds, dt, Z, bt, bu, du, dv, dw, dx, dy int64
	var dz, dA, bv, bw, dB, dC, dD, dE, dF, dG, bx, by, dH, dI, dJ, dK int64
	var dL, dM, dN, dO, dP, aa, bz, bA, dQ, dR, dS, bB, bC, dT, dU, bD int64
	var dV, dW, dX, bE, dY, bF, dZ, d0, bG, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, bH, ab, bI, ea, eb, ec, ed, ee, ef, eg, eh, ei, K, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, bJ, et, eu, ev, ew, ex, ey int64
	var ez, eA, bK, eB, eC, eD, bL, bM, eE, bN, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, bO, bP, eP, eQ, eR, eS, eT, eU, eV, eW, eX, ac int64
	var bQ, bR, eY, eZ, e0, e1, e2, e3, e4, bS, bT, e5, e6, e7, e8, e9 int64
	var fa, fb, bU, fc, fd, bV, bW, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var ad, bX, bY, fn, fo, fp, fq, fr, fs, ft, fu, bZ, fv, fw, b0, b1 int64
	var fx, fy, fz, fA, fB, fC, b2 int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, e, b3, ae, b4 float64
	var g, b5, af, b6, fP, h, b7, ag, b8, i, b9, ah, ca, ai, fQ, fR float64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 float64
	cb = m.G0
	b = cb - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1248) {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cc-(b+1248)) < 131073 {
		goto b
	}
	Fn8678(m, b+1248)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
b:
	d = 0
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
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = do
	aj = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fD = *(*float64)(unsafe.Add(a, uint32(l3)))
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dp == 7 {
		goto r
	}
	l = aj
s:
	if l == 0 {
		n = aj
		goto t
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = ce
t:
	if n == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[51])))
	if int32(uint32(L)>>16) != n {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ak = c + cf
	al = L & 65535
	am = al << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	an = ak + am + L&65528 + 8
	Z = dq
u:
	fE = *(*float64)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Z
	bt = 4683238386872352768
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Z
	du = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dv
	Fn9870(m, b+3312, b+976, b+960, b+944)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ao = 0
	fF = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dx == 7 {
		goto v
	}
	o = ao
w:
	if o == 0 {
		p = ao
		goto x
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = ci
x:
	if p == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[52])))
	if int32(uint32(N)>>16) != p {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ap = c + cj
	aq = N & 65535
	ar = aq << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dy
	fG = *(*float64)(unsafe.Add(a, uint32(ap+ar+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = fG
y:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bv
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dC
	Fn9881(m, b+3312, b+912, b+896)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	as = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l3)))
	dD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dD == 7 {
		goto z
	}
	q = as
A:
	if q == 0 {
		r = as
		goto B
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cm
B:
	if r == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[53])))
	if int32(uint32(O)>>16) != r {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	at = c + cn
	au = O & 65535
	av = au << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = dE
	fI = *(*float64)(unsafe.Add(a, uint32(at+av+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = fI
C:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dI
	Fn9881(m, b+3312, b+864, b+848)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dK
	aw = 0
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dL == 7 {
		goto D
	}
	s = aw
E:
	if s == 0 {
		t = aw
		goto F
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cq
F:
	if t == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[54])))
	if int32(uint32(P)>>16) != t {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ax = c + cr
	ay = P & 65535
	az = ay << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	aA = ax + az + P&65528 + 8
	aa = dM
G:
	fK = *(*float64)(unsafe.Add(a, uint32(aA)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aa
	bz = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aa
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dR
	Fn9870(m, b+3312, b+816, b+800, b+784)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu == 0 {
		goto H
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bB
	bC = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bC
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bB
	Fn9303(m, b+1216, b+768, b+752, 1230706525)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(l1)
	f = c + l1
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	fL = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bD
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dV
	Fn10157(m, b+1168, b+736, 442360, 6217944)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dX
	Fn10157(m, b+1152, b+720, 442504, 6218016)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	fM = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fM
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bE
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dY
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	Fn10157(m, b+1120, b+704, 442360, 6218088)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d0
	Fn10157(m, b+1104, b+688, 442392, 6218160)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if base.I32_wrap_i64(bF) == 4 {
		goto I
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bG&4294967295 != 4 {
		goto J
	}
I:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d4
	Fn9070(m, b+1088, 7, b+640, b+624)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ab = d5
K:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if base.I32_wrap_i64(bI) == 4 {
		goto L
	}
	if ab&4294967295 != 4 {
		goto M
	}
L:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ed
	Fn9070(m, b+3312, 7, b+576, b+560)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	fP = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	K = ee
	ai = fP
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ai
	aM = 0
	fQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ej == 7 {
		goto O
	}
	j = aM
P:
	if j == 0 {
		u = aM
		goto Q
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	u = cG
Q:
	if u == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[55])))
	if int32(uint32(Q)>>16) != u {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aN = c + cH
	aO = Q & 65535
	aP = 3
	aQ = aO << (uint(aP) % 32)
	*(*float64)(unsafe.Add(a, uint32(aN+aQ+Q&65528)+8)) = ai
	*(*uint8)(unsafe.Add(a, uint32(aN+aO+aQ&524224))) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < uint32(aP) {
		goto h
	}
	Fn10056(m, j)
	a = m.M
h:
	aR = 0
	fR = *(*float64)(unsafe.Add(a, uint32(l3)))
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eo == 7 {
		goto R
	}
	v = aR
S:
	if v == 0 {
		w = aR
		goto T
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cJ
T:
	if w == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[56])))
	if int32(uint32(R)>>16) != w {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aS = c + cK
	aT = R & 65535
	aU = aT << 3
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	aV = aS + aU + R&65528 + 8
	bJ = ep
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bJ
	fS = *(*float64)(unsafe.Add(a, uint32(aV)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fS
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eu
	Fn10157(m, b+1200, b+496, 127160, 3819912)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ex
	Fn9870(m, b+3312, b+480, b+464, b+448)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	fT = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fT
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eD
	Fn10157(m, b+3312, b+432, 442360, 3819984)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bL
	Fn10157(m, b+1184, b+416, 444608, 3820056)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if cQ == 0 {
		goto V
	}
	aW = 0
	fU = *(*float64)(unsafe.Add(a, uint32(l3)))
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eE == 7 {
		goto W
	}
	k = aW
X:
	if k == 0 {
		x = aW
		goto Y
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	x = cR
Y:
	if x == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[57])))
	if int32(uint32(S)>>16) != x {
		goto j
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	cS = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aX = c + cS
	aY = S & 65535
	aZ = 3
	a0 = aY << (uint(aZ) % 32)
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(aX+a0+S&65528)+8)) = fV
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+a0&524224))) = uint8(bN)
	if uint32(base.I32_wrap_i64(bN)) < uint32(aZ) {
		goto k
	}
	Fn10056(m, k)
	a = m.M
k:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eK
	a1 = 0
	fW = *(*float64)(unsafe.Add(a, uint32(l3)))
	eL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eL == 7 {
		goto Z
	}
	y = a1
aa:
	if y == 0 {
		z = a1
		goto ab
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cU
ab:
	if z == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[58])))
	if int32(uint32(T)>>16) != z {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	a2 = c + cV
	a3 = T & 65535
	a4 = a3 << 3
	eM = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eM
	fX = *(*float64)(unsafe.Add(a, uint32(a2+a4+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = fX
ac:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	Fn9881(m, b+3312, b+352, b+336)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eS
	a5 = 0
	fY = *(*float64)(unsafe.Add(a, uint32(l3)))
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eT == 7 {
		goto ad
	}
	A = a5
ae:
	if A == 0 {
		B = a5
		goto af
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cY
af:
	if B == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[59])))
	if int32(uint32(U)>>16) != B {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a6 = c + cZ
	a7 = U & 65535
	a8 = a7 << 3
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	a9 = a6 + a8 + U&65528 + 8
	ac = eU
ag:
	fZ = *(*float64)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ac
	bQ = 4683250481500258304
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ac
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eZ
	Fn9870(m, b+3312, b+304, b+288, b+272)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ba = 0
	f0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e1 == 7 {
		goto ah
	}
	C = ba
ai:
	if C == 0 {
		D = ba
		goto aj
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = c2
aj:
	if D == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[60])))
	if int32(uint32(V)>>16) != D {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bb = c + c3
	bc = V & 65535
	bd = bc << 3
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = e2
	f1 = *(*float64)(unsafe.Add(a, uint32(bb+bd+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = f1
ak:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e6
	Fn9881(m, b+3312, b+240, b+224)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	be = 0
	f2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e7 == 7 {
		goto al
	}
	E = be
am:
	if E == 0 {
		F = be
		goto an
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = c6
an:
	if F == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[61])))
	if int32(uint32(W)>>16) != F {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bf = c + c7
	bg = W & 65535
	bh = bg << 3
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	bi = bf + bh + W&65528 + 8
	bU = e8
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bU
	f3 = *(*float64)(unsafe.Add(a, uint32(bi)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = f3
	fc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	Fn10157(m, b+3312, b+192, 131176, 3820488)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bW
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fg
	Fn9870(m, b+3312, b+176, b+160, b+144)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bj = 0
	f4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fi == 7 {
		goto ap
	}
	G = bj
aq:
	if G == 0 {
		H = bj
		goto ar
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = db
ar:
	if H == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[62])))
	if int32(uint32(X)>>16) != H {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bk = c + dc
	bl = X & 65535
	bm = bl << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	bn = bk + bm + X&65528 + 8
	ad = fj
as:
	f5 = *(*float64)(unsafe.Add(a, uint32(bn)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ad
	bX = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bX
	bY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fo
	Fn9870(m, b+3312, b+112, b+96, b+80)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bo = 0
	f6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fq == 7 {
		goto at
	}
	I = bo
au:
	if I == 0 {
		J = bo
		goto av
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = df
av:
	if J == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[63])))
	if int32(uint32(Y)>>16) != J {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bp = c + dg
	bq = Y & 65535
	br = bq << 3
	fr = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	bs = bp + br + Y&65528 + 8
	bZ = fr
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bZ
	f7 = *(*float64)(unsafe.Add(a, uint32(bs)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = f7
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fw
	Fn10157(m, b+3312, b+48, 127048, 3820704)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = b1
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fz
	Fn9870(m, b+3312, b+32, b+16, b)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dk == 0 {
		goto ax
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fC
ay:
	m.G0 = b + 3328
	return
a:
	return
r:
	l = base.I32_trunc_sat_f64_u(fD)
	goto s
c:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ds
	Fn9162(m, b+3312, b+992, 444072, 3819480)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	an = b + 3312
	Z = dt
	goto u
v:
	o = base.I32_trunc_sat_f64_u(fF)
	goto w
d:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dA
	Fn9162(m, b+3312, b+928, 444040, 3819552)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto y
z:
	q = base.I32_trunc_sat_f64_u(fH)
	goto A
e:
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dG
	Fn9162(m, b+3312, b+880, 444576, 3819624)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto C
D:
	s = base.I32_trunc_sat_f64_u(fJ)
	goto E
f:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dO
	Fn9162(m, b+3312, b+832, 444056, 3819696)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	aA = b + 3312
	aa = dP
	goto G
V:
	Fn10017(m, 42, 96824)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if bF == 1 {
		e = fN
		goto az
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d7
	Fn9067(m, b+3312, b+672)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fO = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	e = fO
az:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto aA
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aB:
	if bG == 1 {
		aD = b + 1104
		goto aC
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d9
	Fn9067(m, b+3296, b+656)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aD = b + 3296
aC:
	g = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
aE:
	bH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bH
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(aF | aC)
	ab = bH
	goto K
aA:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		aB = 0
		goto aF
	}
	b3 = float64(4.294967296e+09)
	ae = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), b3)), e)
	if base.F64_lt(ae, float64(0)) != 0 {
		goto aG
	}
	b4 = ae
aH:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
aF:
	aC = aB
	goto aB
aG:
	b4 = base.F64_add(ae, b3)
	goto aH
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		aE = 0
		goto aI
	}
	b5 = float64(4.294967296e+09)
	af = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), b5)), g)
	if base.F64_lt(af, float64(0)) != 0 {
		goto aJ
	}
	b6 = af
aK:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
aI:
	aF = aE
	goto aE
aJ:
	b6 = base.F64_add(af, b5)
	goto aK
M:
	if bI == 1 {
		aG = b + 1216
		goto aL
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eg
	Fn9067(m, b+3312, b+608)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aG = b + 3312
aL:
	h = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
aN:
	if ab == 1 {
		aJ = b + 1088
		goto aO
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ei
	Fn9067(m, b+3296, b+592)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aJ = b + 3296
aO:
	i = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aP
	}
	aL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aQ:
	K = 1
	ai = base.F64_convert_i32_s(aL | aI)
	goto N
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aH = 0
		goto aR
	}
	b7 = float64(4.294967296e+09)
	ag = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), b7)), h)
	if base.F64_lt(ag, float64(0)) != 0 {
		goto aS
	}
	b8 = ag
aT:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b8))
aR:
	aI = aH
	goto aN
aS:
	b8 = base.F64_add(ag, b7)
	goto aT
aP:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aK = 0
		goto aU
	}
	b9 = float64(4.294967296e+09)
	ah = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), b9)), i)
	if base.F64_lt(ah, float64(0)) != 0 {
		goto aV
	}
	ca = ah
aW:
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ca))
aU:
	aL = aK
	goto aQ
aV:
	ca = base.F64_add(ah, b9)
	goto aW
O:
	j = base.I32_trunc_sat_f64_u(fQ)
	goto P
g:
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = en
	Fn9166(m, b+3312, b+544, 444232, b+528, 3819768, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto h
R:
	v = base.I32_trunc_sat_f64_u(fR)
	goto S
i:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = er
	Fn9162(m, b+3312, b+512, 443768, 3819840)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	aV = b + 3312
	bJ = es
	goto U
W:
	k = base.I32_trunc_sat_f64_u(fU)
	goto X
j:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eI
	Fn9166(m, b+3312, b+400, 444232, b+384, 3820128, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto k
Z:
	y = base.I32_trunc_sat_f64_u(fW)
	goto aa
l:
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eO
	Fn9162(m, b+3312, b+368, 444040, 3820200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto ac
ad:
	A = base.I32_trunc_sat_f64_u(fY)
	goto ae
m:
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eW
	Fn9162(m, b+3312, b+320, 444072, 3820272)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	a9 = b + 3312
	ac = eX
	goto ag
ah:
	C = base.I32_trunc_sat_f64_u(f0)
	goto ai
n:
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	Fn9162(m, b+3312, b+256, 444040, 3820344)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto ak
al:
	E = base.I32_trunc_sat_f64_u(f2)
	goto am
o:
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fa
	Fn9162(m, b+3312, b+208, 443768, 3820416)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	bi = b + 3312
	bU = fb
	goto ao
ap:
	G = base.I32_trunc_sat_f64_u(f4)
	goto aq
p:
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fl
	Fn9162(m, b+3312, b+128, 444056, 3820560)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	bn = b + 3312
	ad = fm
	goto as
at:
	I = base.I32_trunc_sat_f64_u(f6)
	goto au
q:
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ft
	Fn9162(m, b+3312, b+64, 444624, 3820632)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	bs = b + 3312
	bZ = fu
	goto aw
ax:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	goto ay
}
func Fn7435(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var bc, a, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, j, d, bt, bu, bv, bw, bx, by, bz, bA, k, e, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, l, f, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, n, g, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var c, ce, cf, cg, ch, ci, cj, o, ck, cl, p, q, cm, cn, co, cp int64
	var cq, cr, cs, ct, r, cu, cv, cw, cx, cy, cz, h, i, s, t, cA int64
	var cB, u, cC, cD, v, cE, cF, w, cG, cH, cI, cJ, cK, cL, x, y int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, z, A, cW, cX, B, cY int64
	var cZ, C, D, c0, c1, E, F, c2, c3, c4, c5, G, H, c6, c7, c8 int64
	var c9, da, db, dc, dd, I, de, df, J, dg, dh, K, di, dj, L, dk int64
	var dl, N, O, dm, dn, P, do, dp, Q, R, dq, dr, S, T, U, V int64
	var ds, dt, W, X, du, dv, dw, dx, dy, dz, dA, dB, Y, dC, dD, Z int64
	var aa, dE, dF, ab, ac, dG, dH, ad, ae, af, ag, dI, dJ, ah, dK, dL int64
	var ai, dM, dN, aj, dO, dP, ak, al, dQ, dR, am, dS, dT, an, ao, dU int64
	var dV, ap, aq, ar, as, dW, dX, at, au, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, av, d6, d7, aw, ax, d8, d9, ay, ea, eb, az, aA, ec, ed, aB int64
	var ee, ef, aC, aD, eg, eh, aE, ei, ej, ek, el, aF, aG, em, en, aH int64
	var eo, ep, eq, er int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX float64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, es, a8, a9, ba, bb float64
	bc = m.G0
	a = bc - 4080
	m.G0 = a
	if 33030144 <= uint32(a+2032) {
		goto p
	}
	bd = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(bd-(a+2032)) < 131073 {
		goto p
	}
	Fn8678(m, a+2032)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
p:
	c = 0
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
	ce = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cf
	Fn10157(m, a+2016, a+1424, 103928, 5393184)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cj
	Fn9881(m, a+1840, a+1408, a+1392)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if 1 < uint64(o+-1) {
		goto z
	}
	aI = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 0
	cy = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cz
	Fn10157(m, a+1792, a+1264, 428544, 5393328)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = h
	Fn10157(m, a+1792, a+1248, 111360, 5393400)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = s
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cB
	Fn9881(m, a+1776, a+1232, a+1216)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if 1 < uint64(u+-1) {
		goto A
	}
	aM = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto s
	}
e:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cV
	Fn10157(m, a+1792, a+1024, 97880, 5393616)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = z
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cX
	Fn9881(m, a+1728, a+1008, a+992)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	if 1 < uint64(B+-1) {
		goto B
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(a)+1728))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto t
	}
d:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dl
	Fn10157(m, a+1792, a+752, 106824, 5393832)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = N
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dn
	Fn9881(m, a+1648, a+736, a+720)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if 1 < uint64(P+-1) {
		goto C
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto u
	}
c:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dP
	Fn10157(m, a+1792, a+384, 97936, 5394120)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ak
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dR
	Fn9881(m, a+1536, a+368, a+352)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if 1 < uint64(am+-1) {
		goto D
	}
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto v
	}
b:
	b7 = *(*int32)(unsafe.Add(b, uint32(a)+1976))
	if b7 != 7 {
		goto E
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(es) == 0 {
		goto f
	}
E:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ef
	Fn10157(m, a+1792, a+112, 104176, 5394336)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aC
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eh
	Fn9881(m, a+1456, a+96, a+80)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	if 1 < uint64(aE+-1) {
		goto F
	}
	a8 = *(*float64)(unsafe.Add(b, uint32(a)+1456))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) != 1 {
		goto l
	}
g:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(l0))) = er
m:
	m.G0 = a + 4080
	return
a:
	return
q:
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = p
	q = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = q
	cm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = p
	Fn9900(m, a+2000, a+1360, a+1344)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cp
	Fn10157(m, a+1984, a+1328, 104176, 5393256)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ct
	Fn9881(m, a+1808, a+1312, a+1296)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	if 1 < uint64(r+-1) {
		goto G
	}
	aK = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto m
z:
	if o == 0 {
		goto r
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cl
	bh = Fn10003(m, a+1376)
	b = m.M
	if bh == 0 {
		goto r
	}
	goto q
w:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cx
	goto m
G:
	if r == 0 {
		goto x
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cv
	bl = Fn10003(m, a+1280)
	b = m.M
	if bl == 0 {
		goto x
	}
	goto w
h:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aA
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ed
	aB = 4682414852663148544
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aA
	Fn9900(m, a+1968, a+1056, a+1040)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
s:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = v
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cF
	w = 4683475331628138496
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = v
	Fn9900(m, a+1984, a+1184, a+1168)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cH
	Fn10157(m, a+1936, a+1152, 214592, 5393472)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cL
	Fn10157(m, a+1904, a+1136, 214592, 5393544)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aO = *(*float64)(unsafe.Add(b, uint32(a)+1936))
	x = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	y = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	if y != 1 {
		goto H
	}
	if x != 1 {
		goto e
	}
	if base.F64_eq(aO, aP) != 0 {
		goto h
	}
	goto e
A:
	if u == 0 {
		goto e
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cD
	bp = Fn10003(m, a+1200)
	b = m.M
	if bp == 0 {
		goto e
	}
	goto s
H:
	j = base.I32_wrap_i64(x)
	d = base.I32_wrap_i64(y)
	if d&-129 != 67 {
		goto I
	}
	if j&-129 == 67 {
		goto J
	}
I:
	if d != j {
		goto e
	}
	if d != 4 {
		goto K
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cP
	bt = Fn10146(m, a+1120, a+1104)
	b = m.M
	if bt == 0 {
		goto h
	}
	goto e
K:
	if base.I32_trunc_sat_f64_u(aO) == base.I32_trunc_sat_f64_u(aP) {
		goto h
	}
	goto e
J:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cT
	bu = Fn10130(m, a+1088, a+1072)
	b = m.M
	if bu == 0 {
		goto e
	}
	goto h
t:
	C = 4683747185878106112
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = D
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = D
	Fn9900(m, a+1792, a+960, a+944)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = E
	Fn10157(m, a+1920, a+928, 214592, 5393688)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c5
	Fn10157(m, a+1888, a+912, 214592, 5393760)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	G = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	aT = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	H = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if H != 1 {
		goto L
	}
	if G != 1 {
		goto d
	}
	if base.F64_eq(aS, aT) != 0 {
		goto i
	}
	goto d
B:
	if B == 0 {
		goto d
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cZ
	bx = Fn10003(m, a+976)
	b = m.M
	if bx == 0 {
		goto d
	}
	goto t
i:
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = I
	de = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = df
	J = 4683746636122292224
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = I
	Fn9900(m, a+1696, a+832, a+816)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dh
	bE = Fn10129(m, a+800, 127784, 1)
	b = m.M
	if bE == 0 {
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = K
	di = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dj
	L = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	Fn9900(m, a+1968, a+784, a+768)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
L:
	k = base.I32_wrap_i64(G)
	e = base.I32_wrap_i64(H)
	if e&-129 != 67 {
		goto M
	}
	if k&-129 == 67 {
		goto N
	}
M:
	if e != k {
		goto d
	}
	if e != 4 {
		goto O
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c9
	bB = Fn10146(m, a+896, a+880)
	b = m.M
	if bB == 0 {
		goto i
	}
	goto d
O:
	if base.I32_trunc_sat_f64_u(aS) != base.I32_trunc_sat_f64_u(aT) {
		goto d
	}
	goto i
N:
	da = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dd
	bC = Fn10130(m, a+864, a+848)
	b = m.M
	if bC == 0 {
		goto d
	}
	goto i
u:
	Q = 4659149736375222272
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = R
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = R
	Fn9900(m, a+1792, a+688, a+672)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = S
	Fn10157(m, a+1792, a+656, 214592, 5393904)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = U
	ds = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dt
	Fn10157(m, a+1872, a+640, 214592, 5393976)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	W = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	aX = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	X = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if X != 1 {
		goto P
	}
	if W != 1 {
		goto c
	}
	if base.F64_eq(aW, aX) != 0 {
		goto j
	}
	goto c
C:
	if P == 0 {
		goto c
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dp
	bI = Fn10003(m, a+704)
	b = m.M
	if bI == 0 {
		goto c
	}
	goto u
j:
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = Y
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = dD
	Z = 4683706229069971456
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = Y
	Fn9900(m, a+1616, a+560, a+544)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(aa+-1) {
		goto Q
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto n
	}
	goto c
P:
	l = base.I32_wrap_i64(W)
	f = base.I32_wrap_i64(X)
	if f&-129 != 67 {
		goto R
	}
	if l&-129 == 67 {
		goto S
	}
R:
	if f != l {
		goto c
	}
	if f != 4 {
		goto T
	}
	du = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dx
	bM = Fn10146(m, a+624, a+608)
	b = m.M
	if bM == 0 {
		goto j
	}
	goto c
T:
	if base.I32_trunc_sat_f64_u(aW) != base.I32_trunc_sat_f64_u(aX) {
		goto c
	}
	goto j
S:
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dB
	bN = Fn10130(m, a+592, a+576)
	b = m.M
	if bN == 0 {
		goto c
	}
	goto j
n:
	ab = 4683710627116482560
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ac
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dH
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ac
	Fn9900(m, a+1792, a+512, a+496)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ad
	Fn10157(m, a+1792, a+480, 105456, 5394048)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = af
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dJ
	Fn9881(m, a+1568, a+464, a+448)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	if 1 < uint64(ah+-1) {
		goto U
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1568))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto y
	}
	goto c
Q:
	if aa == 0 {
		goto n
	}
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dF
	bP = Fn10003(m, a+528)
	b = m.M
	if bP != 0 {
		goto c
	}
	goto n
y:
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ai
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dN
	aj = 4683710627116482560
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ai
	Fn9900(m, a+1968, a+416, a+400)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
U:
	if ah == 0 {
		goto c
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dL
	bT = Fn10003(m, a+432)
	b = m.M
	if bT == 0 {
		goto c
	}
	goto y
v:
	an = 4683747185878106112
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ao
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dV
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ao
	Fn9900(m, a+1792, a+320, a+304)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ap
	Fn10157(m, a+1792, a+288, 214592, 5394192)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ar
	dW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = dX
	Fn10157(m, a+1856, a+272, 214592, 5394264)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(b, uint32(a)+1888))
	at = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	au = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	if au != 1 {
		goto V
	}
	if at != 1 {
		goto b
	}
	if base.F64_eq(a4, a5) != 0 {
		goto k
	}
	goto b
D:
	if am == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dT
	bX = Fn10003(m, a+336)
	b = m.M
	if bX == 0 {
		goto b
	}
	goto v
k:
	av = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = av
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d7
	aw = 4683706229069971456
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = av
	Fn9900(m, a+1504, a+192, a+176)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	if 1 < uint64(ax+-1) {
		goto W
	}
	a6 = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	a7 = float64(0)
	if base.F64_gt(a6, a7)|base.F64_lt(a6, a7) != 1 {
		goto o
	}
	goto b
V:
	n = base.I32_wrap_i64(at)
	g = base.I32_wrap_i64(au)
	if g&-129 != 67 {
		goto X
	}
	if n&-129 == 67 {
		goto Y
	}
X:
	if g != n {
		goto b
	}
	if g != 4 {
		goto Z
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d1
	b1 = Fn10146(m, a+256, a+240)
	b = m.M
	if b1 == 0 {
		goto k
	}
	goto b
Y:
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d5
	b2 = Fn10130(m, a+224, a+208)
	b = m.M
	if b2 == 0 {
		goto b
	}
	goto k
Z:
	if base.I32_trunc_sat_f64_u(a4) == base.I32_trunc_sat_f64_u(a5) {
		goto k
	}
	goto b
o:
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ay
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eb
	az = 4683474781872324608
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ay
	Fn9900(m, a+1968, a+144, a+128)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
W:
	if ax == 0 {
		goto o
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d9
	b4 = Fn10003(m, a+160)
	b = m.M
	if b4 != 0 {
		goto b
	}
	goto o
f:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto m
l:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = el
	Fn10157(m, a+1792, a+48, 105616, 5394408)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aF
	em = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = en
	Fn9881(m, a+1440, a+32, a+16)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	if 1 < uint64(aH+-1) {
		goto aa
	}
	ba = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) == 1 {
		goto g
	}
	goto f
F:
	if aE == 0 {
		goto l
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ej
	ca = Fn10003(m, a+64)
	b = m.M
	if ca != 0 {
		goto g
	}
	goto l
aa:
	if aH == 0 {
		goto f
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a))) = ep
	cd = Fn10003(m, a)
	b = m.M
	if cd == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, bc, bd, be, e, w, o, bf, bg, bh, bi, bj, bk, bl, bm int32
	var P, bn, bo, bp, Q, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, R, S, g, T, x, bD, bE, bF, U, bG, bH, bI, bJ, bK int32
	var V, y, W, f, X, bL, bM, Y, bN, z, bO, bP, bQ, Z, bR, bS int32
	var q, aa, ab, ac, h, ad, A, bT, bU, bV, ae, bW, bX, bY, bZ, af int32
	var B, C, b0, b1, i, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var c, ag, ah, ca, cb, ai, cc, cd, ce, cf, cg, ch, D, ci, aj, ak int64
	var cj, ck, cl, cm, cn, co, cp, cq, r, cr, s, cs, ct, cu, cv, al int64
	var am, cw, cx, cy, cz, t, cA, cB, cC, cD, cE, cF, an, cG, cH, cI int64
	var cJ, cK, cL, E, F, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, u, c0, c1, c2, c3, ao, ap, aq, c4, ar, G, as, at int64
	var c5, c6, c7, c8, j, c9, H, au, da, db, I, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, av, aw int64
	var ax, dv, dw, ay, az, aA, k, dx, dy, l, aB, aC, dz, dA, dB, aD int64
	var J, dC, aE, dD, dE, aF, K, n, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, aG, aH, dX, aI, dY, dZ int64
	var d0, d1, d2, aJ, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, aK, eg, eh, aL, ei, ej, ek, el, v, em, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var aM, p, aN, aO, aP, aQ, eI, eJ int64
	var eK, eL, aR, aS, eM, aT, aU, aV, eN, aW, aX, eO, aY, d, L, aZ float64
	var N, a0, eP, eQ, a1, eR, O, eS, a2, eT, a3, a4, a5, a6, eU, a7 float64
	var a8, a9, ba float64
	bb = m.G0
	b = bb - 3648
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(bc-(b+1568)) < 131073 {
		goto s
	}
	Fn8678(m, b+1568)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
s:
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
	be = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn10114(m, be, 2)
	a = m.M
	o = e + w
	eK = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = eK
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto H
	}
	Fn10056(m, w)
	a = m.M
H:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ah != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	eL = *(*float64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eL))))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bf)
J:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(ai+-1) {
		goto K
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) != 1 {
		goto g
	}
L:
	if ah != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	eM = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eM))))
	aT = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aT
	aV = aT
N:
	if base.F64_eq(aV, float64(1)) != 0 {
		goto t
	}
u:
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 9218868437227405312
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = r
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cr
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = s
	if s == r {
		goto O
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	P = base.I32_trunc_sat_f64_u(eN)
	if s != 7 {
		goto v
	}
	if P != 0 {
		goto v
	}
O:
	Fn10017(m, 42, 97192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
I:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cb
	Fn9872(m, b+1552, b+1120)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto J
h:
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aM
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = p
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aN
	aO = 4691530216374272000
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = p
	aQ = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	Fn9118(m, b+1200, b+128, b+112, b+96, b+80)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	Fn10015(m, b+64)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 3648
	return
g:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto b
K:
	if ai == 0 {
		goto g
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cd
	bh = Fn10003(m, b+1104)
	a = m.M
	if bh != 0 {
		goto L
	}
	goto g
t:
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aj
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ak
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn9878(m, b+1536, b+48, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl == 0 {
		goto P
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
Q:
	if base.I32_wrap_i64(D) != 1 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(aU) != 1 {
		goto u
	}
	goto t
M:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ch
	Fn9872(m, b+3632, b+1088)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = D
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ci
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if D != 1 {
		goto Q
	}
	aV = aU
	goto N
P:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto b
v:
	bo = *(*int32)(unsafe.Add(a, _consts[64]))
	bp = Fn10113(m, bo+3437, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bp)
	Q = base.I32_wrap_i64(s)
	if Q == 81 {
		goto R
	}
	if Q != 72 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+P)+12))
	if bq == 0 {
		goto T
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cv
	Fn10157(m, b+1456, b+928, 97256, 4033824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cw
	Fn9870(m, b+3632, b+912, b+896, b+880)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
d:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ao
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c4
	Fn9878(m, b+1424, b+752, b+736)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aY = float64(0)
	L = aY
	G = 0
	N = aY
	d = L
	ar = G
	aZ = N
U:
	a0 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	as = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = a0
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = at
	if as != at {
		goto V
	}
	if base.F64_lt(d, a0) != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aZ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(aK+-1) {
		goto W
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto y
	}
	goto h
i:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = u
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = u
	Fn9106(m, b+3632, b+976, b+960, b+944)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
S:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cT
	Fn10157(m, b+1376, b+816, 97256, 6227448)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cW
	Fn9870(m, b+3632, b+800, b+784, b+768)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
R:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cF
	Fn8778(m, b+1328, b+1072)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(an+-1) {
		goto X
	}
	aW = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto z
	}
	goto i
T:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = t
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = t
	Fn8733(m, b+3632, b+864, b+848, b+832)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto d
z:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cL
	Fn10157(m, b+3632, b+1040, 97256, 4033896)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = E
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cP
	Fn9870(m, b+3632, b+1024, b+1008, b+992)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
X:
	if an == 0 {
		goto i
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cH
	bu = Fn10003(m, b+1056)
	a = m.M
	if bu == 0 {
		goto i
	}
	goto z
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	R = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if R != 72 {
		goto Y
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto A
	}
	g = base.I32_trunc_sat_f64_u(d)
Z:
	if 2147483646 < uint32(g) {
		goto B
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto B
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	T = base.I32_trunc_sat_f64_u(eP)
	x = e + T
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(bD) <= uint32(g) {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bE) <= uint32(g) {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+bF+g<<3)))
	if j == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(j) {
		goto aa
	}
	I = 1
	O = base.F64_reinterpret_i64(j)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = O
j:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = du
	av = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aw
	ax = av & 4294967295
	if ax == 72 {
		goto ab
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dw
	Fn9115(m, b+3632, b+576)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ay
	Fn10116(m, b+560)
	a = m.M
ab:
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	V = base.I32_trunc_sat_f64_u(eS)
	y = e + V
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	W = base.I32_wrap_i64(aA)
	f = 0
f:
	if ax != 72 {
		goto ac
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if X <= f {
		goto k
	}
	if uint32(X) <= uint32(f) {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bL) <= uint32(f) {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+bM+f<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = k
m:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = J
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dC
	if base.I32_wrap_i64(J) != 0 {
		aF = J
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(V)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dD
	Fn9424(m, b+1472, b+512, f)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	aF = dE
ae:
	q = f + 1
	aa = b + 1472
	K = aF
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	a5 = *(*float64)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = K
	ab = base.I32_wrap_i64(K)
	if ab != 72 {
		goto ag
	}
	if base.F64_gt(d, float64(-1))&base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		h = base.I32_trunc_sat_f64_u(d)
		goto ah
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto ai
	}
	ac = 0
aj:
	h = ac
ah:
	if 2147483646 < uint32(h) {
		goto D
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto D
	}
	ad = base.I32_trunc_sat_f64_u(a5)
	A = e + ad
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bT) <= uint32(h) {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bU) <= uint32(h) {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+bV+h<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = n
o:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aH
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dX
	if base.I32_wrap_i64(aH) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(ad)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	Fn9424(m, b+3632, b+400, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d0
al:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d2
p:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if aJ != 1 {
		goto am
	}
	af = 1
	if aA != 1 {
		i = af
		goto c
	}
	if base.F64_eq(a6, a2) != 0 {
		f = q
		goto f
	}
	i = af
c:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if eb != 0 {
		goto an
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(eU) == 0 {
		goto ao
	}
an:
	Fn10117(m)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ed
	Fn9116(m, b+3632, b+320)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ao:
	if i != 0 {
		goto x
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ef
	L = base.F64_add(d, float64(1))
	G = 1
	N = d
	d = L
	ar = G
	aZ = N
	goto U
V:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	bB = Fn10149(m, b+720, b+704)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != -1 {
		goto x
	}
	goto w
Y:
	if R&-129 != 67 {
		goto ap
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dj
	Fn9060(m, b+3632, b+656, b+640)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dl
	goto j
A:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aq
	}
	S = 0
ar:
	g = S
	goto Z
aq:
	S = -1
	goto ar
B:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = df
	Fn9878(m, b+1536, b+624, b+608)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto j
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(T)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	da = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = da
	Fn9424(m, b+3632, b+592, g)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	I = db
	O = eR
	goto C
aa:
	if j&4398046511104 == 0 {
		goto as
	}
	U = b + 3632
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	H = c9
	a1 = eQ
at:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		O = a1
		goto C
	}
	goto e
as:
	H = int64(uint64(j)>>43) & 255
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto at
ap:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dp
	Fn9878(m, b+3632, b+688, b+672)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dr
	goto j
k:
	i = 0
	goto c
au:
	i = 1
	goto c
l:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aD
	goto m
ac:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dy
	Fn9207(m, b+1440, b+544)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	z = e + base.I32_trunc_sat_f64_u(eT)
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bO) < 3 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(bP) <= 2 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+bQ)+16))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
r:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(aC+-1) {
		goto aw
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto k
	}
E:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	q = f
	aa = b + 1440
	K = dB
	goto af
ad:
	if k&4398046511104 != 0 {
		Y = b + 3632
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
q:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aB
	goto r
av:
	if l&4398046511104 != 0 {
		Z = b + 1248
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
aw:
	if aC == 0 {
		goto E
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dA
	bR = Fn10003(m, b+528)
	a = m.M
	if bR != 0 {
		goto k
	}
	goto E
n:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = aG
	goto o
ag:
	if ab&-129 != 67 {
		goto ax
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dO
	Fn9060(m, b+3632, b+464, b+448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dQ
	goto p
ai:
	ac = -1
	goto aj
D:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dI
	Fn9878(m, b+3632, b+432, b+416)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dK
	goto p
ak:
	if n&4398046511104 != 0 {
		ae = b + 3632
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
ax:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dU
	Fn9878(m, b+3632, b+496, b+480)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dW
	goto p
am:
	B = base.I32_wrap_i64(aJ)
	if B&-129 != 67 {
		goto ay
	}
	if W&-129 == 67 {
		goto az
	}
ay:
	C = 1
	if B != W {
		i = C
		goto c
	}
	if B != 4 {
		goto aA
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d6
	b0 = Fn10146(m, b+384, b+368)
	a = m.M
	if b0 == 0 {
		f = q
		goto f
	}
	i = C
	goto c
az:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ea
	b1 = Fn10130(m, b+352, b+336)
	a = m.M
	if b1 != 0 {
		f = q
		goto f
	}
	goto au
aA:
	if base.I32_trunc_sat_f64_u(a6) == base.I32_trunc_sat_f64_u(a2) {
		f = q
		goto f
	}
	i = C
	goto c
y:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aL+-1) {
		goto aB
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto F
	}
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 0 {
		goto aC
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	Fn10004(m, l0, b+160, b+144)
	a = m.M
	goto b
W:
	if aK == 0 {
		goto h
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eh
	b3 = Fn10003(m, b+304)
	a = m.M
	if b3 == 0 {
		goto h
	}
	goto y
F:
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = el
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = v
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = et
	Fn9933(m, b+3632, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ev
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b6 == 0 {
		goto aD
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ez
	Fn10004(m, l0, b+192, b+176)
	a = m.M
	goto b
aB:
	if aL == 0 {
		goto G
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ej
	b4 = Fn10003(m, b+288)
	a = m.M
	if b4 == 0 {
		goto G
	}
	goto F
aD:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eB
	goto b
aC:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eH
	goto b
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, q, r, i, s, t, j, u, v, w, k, x, y, z, A int64
	var B, C, D, E, F, l, G, H int64
	var I, b, J, K, L, N, O, P, Q, R int32
	var d, e, c, n, o, p, f float64
	g = 0
	I = m.G0
	b = I - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J != 0 {
		goto e
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l3))) = h
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	Fn8723(m, b+160, b+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	Fn9188(m, b+208, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 6 {
		goto f
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	e = float64(0)
g:
	c = base.F64_sub(base.F64_add(d, float64(-1)), e)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9193(m, b+192, b+112, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9933(m, b+208, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(l+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+208))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
	f = c
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 224
	return
a:
	return
f:
	Fn10017(m, 42, 51776)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = float64(-1)
	goto d
b:
	p = base.F64_add(e, float64(1))
	if base.F64_lt(p, d) != 0 {
		e = p
		goto g
	}
	goto c
h:
	if l == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Q = Fn10003(m, b)
	a = m.M
	if Q != 0 {
		f = c
		goto d
	}
	goto b
	goto b
}
