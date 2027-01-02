package p172

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p171"
	"unsafe"
)

func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bs, b, bt, bu, f, O, bv, bw, bx, by, bz, P, C, d, Q, bA int32
	var bB, R, bC, D, bD, bE, bF, S, bG, bH, bI, bJ, bK, p, n, bL int32
	var T, U, E, bM, bN, bO, V, bP, bQ, bR, bS, W, F, bT, bU, bV int32
	var X, bW, bX, Y, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var q, w, ca, e, Z, cb, cc, cd, ce, cf, cg, ch, ci int32
	var c, r, aa, ab, ac, x, cj, ck, ad, cl, cm, cn, co, G, ae, af int64
	var ag, cp, cq, cr, cs, h, ct, cu, cv, cw, i, ah, ai, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, aj, H, cI, ak, cJ, cK, al, y int64
	var I, am, cL, cM, an, ao, J, ap, z, j, aq, ar, cN, cO, as, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, at, au, cX, av, cY, cZ, c0, aw, ax int64
	var ay, k, az, aA, c1, c2, c3, c4, aB, aC, c5, aD, c6, c7, c8, c9 int64
	var da, db, dc, aE, aF, dd, de, g, df, dg, aG, dh, di, aH, aI, aJ int64
	var aK, aL, aM, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aN int64
	var dv, dw, dx, dy, aO, dz, dA, aP, aQ, aR, aS, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aT, aU, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, l, d1, d2, d3, d4, d5, aV, d6, d7 int64
	var d8, d9, aW, aX, ea, eb, aY, aZ, a0, ec, K, a1, a2, a3, a4, ed int64
	var L, a5, a6, a7, a8, ee, N, a9, ba, ef, eg int64
	var s, eh, bb, bc, ei, ej, bd, be, ek, el, A, em, bf, B, bg, bh float64
	var bi, bj, bk, bl, bm, bn, bo, bp, o, en, bq, br, t, u, v float64
	bs = m.G0
	b = bs - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bt-(b+1360)) < 131073 {
		goto s
	}
	Fn8678(m, b+1360)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
s:
	c = 0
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
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	O = f + l1
	s = *(*float64)(unsafe.Add(a, uint32(O)+1352))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(O)+1360)))
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aa
	ab = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	Fn9121(m, b+1328, b+888, b+872, b+856)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		o = s
		l = r
		goto b
	}
	if x != 7 {
		goto L
	}
	eh = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(eh) == 0 {
		o = s
		l = r
		goto b
	}
L:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ck
	Fn10157(m, b+1344, b+840, 262352, 3650928)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(ad+-1) {
		goto M
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto t
	}
	o = s
	l = r
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d1
	q = b + 928
	w = b + 120
	ca = m.G0
	e = ca - 48
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if Z == 6 {
		goto N
	}
	if Z != 33 {
		goto O
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d3
	Fn8721(m, e+32, e+16)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = d5
	Fn8779(m, q, e)
	a = m.M
u:
	m.G0 = e + 48
	aV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(aV+-1) {
		goto P
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+928))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto v
	}
w:
	Fn10017(m, 42, 243456)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = co
	Fn10157(m, b+1104, b+808, 262352, 3651000)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = G
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ae
	ag = G & 4294967295
	if ag == 72 {
		goto Q
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cq
	Fn9115(m, b+1296, b+792)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	Fn10116(m, b+776)
	a = m.M
Q:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	P = base.I32_trunc_sat_f64_u(ei)
	C = f + P
	d = 0
c:
	if ag != 72 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q <= d {
		goto d
	}
	if uint32(Q) <= uint32(d) {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bA) <= uint32(d) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+bB+d<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = H
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cI
	if base.I32_wrap_i64(H) != 0 {
		al = H
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(P)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ak
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cJ
	Fn9424(m, b+1280, b+680, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	al = cK
T:
	p = d + 1
	y = al
U:
	A = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	n = base.I32_wrap_i64(y)
	if n&-129 != 67 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = A
	B = float64(0)
	g = 0
x:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dg
	Fn8778(m, b+992, b+488)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aG+-1) {
		goto W
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto y
	}
z:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ds
	Fn8758(m, b+1104, b+376, b+360)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = du
X:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aN+-1) {
		goto Y
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		d = p
		goto c
	}
A:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dy
	Fn8778(m, b+960, b+328)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aO+-1) {
		goto Z
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bl = float64(0)
	if base.F64_gt(bk, bl)|base.F64_lt(bk, bl) == 1 {
		goto B
	}
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g
	if 1 < uint64(g+-1) {
		goto aa
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bp = float64(0)
	if base.F64_gt(bo, bp)|base.F64_lt(bo, bp) != 1 {
		goto g
	}
D:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dY
	Fn8759(m, b+1104, b+168, b+152, b+136)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d0
	d = p
	goto c
M:
	if ad == 0 {
		o = s
		l = r
		goto b
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cm
	bx = Fn10003(m, b+824)
	a = m.M
	if bx == 0 {
		o = s
		l = r
		goto b
	}
	goto t
e:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aj
	goto f
d:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if cA != 0 {
		goto ab
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.I32_trunc_sat_f64_u(ek) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	Fn9116(m, b+1104, b+728)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
ac:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	Fn655(m, b+1104, l1, b+712)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cG
	Fn658(m, b+1104, l1, b+696)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	el = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	o = el
	l = cH
	goto b
R:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	Fn9207(m, b+1104, b+760)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cw
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	D = f + base.I32_trunc_sat_f64_u(ej)
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bD) < 3 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bE) <= 2 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+bF)+16))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = i
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(ai+-1) {
		goto ae
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto j
	}
	goto d
S:
	if h&4398046511104 != 0 {
		R = b + 1104
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
h:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ah
	goto i
ad:
	if i&4398046511104 != 0 {
		S = b + 1072
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
j:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	p = d
	y = cz
	goto U
ae:
	if ai == 0 {
		goto j
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cy
	bG = Fn10003(m, b+744)
	a = m.M
	if bG != 0 {
		goto d
	}
	goto j
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = A
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = I
	if uint32(n+-80) < 12 {
		aq = I
		goto E
	}
	am = 0
	if n == 72 {
		z = am
		goto F
	}
	if n == 195 {
		z = am
		goto F
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cM
	Fn9115(m, b+1104, b+664)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	Fn10116(m, b+648)
	a = m.M
	em = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	T = base.I32_trunc_sat_f64_u(em)
	J = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	ap = J & 4294967295
	if ap != 0 {
		goto G
	}
	if T != 0 {
		goto G
	}
	z = J
F:
	if n != 72 {
		aq = z
		goto E
	}
	U = base.I32_trunc_sat_f64_u(A)
	E = f + U
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if bM == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bN == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+bO)))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = j
l:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = au
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cX
	if base.I32_wrap_i64(au) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(U)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	Fn9424(m, b+1200, b+632, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
ag:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c0
	aw = z
ah:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	if n != 72 {
		goto ai
	}
	W = base.I32_trunc_sat_f64_u(A)
	F = f + W
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bT) < 2 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bU) <= 1 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+bV)+8))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = k
n:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aC
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c5
	if base.I32_wrap_i64(aC) != 0 {
		goto ak
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(W)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aD
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c6
	Fn9424(m, b+1104, b+520, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c8
ak:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = da
al:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dc
	aE = aw
	Y = 0
am:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if aE != 0 {
		goto an
	}
	if Y == 0 {
		B = bf
		g = aF
		goto x
	}
an:
	Fn10117(m)
	a = m.M
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = de
	Fn9116(m, b+1104, b+504)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	B = bf
	g = aF
	goto x
k:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	goto l
G:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	Fn9207(m, b+1232, b+616)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	Fn9207(m, b+1104, b+600)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cW
	aE = J
	Y = base.B2i32(ap == 0) | base.B2i32(T != 0)
	goto am
E:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ar
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cO
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ar
	Fn9878(m, b+1216, b+584, b+568)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aw = aq
	goto ah
af:
	if j&4398046511104 != 0 {
		V = b + 1104
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
m:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	goto n
ai:
	az = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = az
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aA
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aA
	Fn9878(m, b+1104, b+552, b+536)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c4
	goto al
aj:
	if k&4398046511104 != 0 {
		X = b + 1104
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
y:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aI
	aJ = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	Fn9303(m, b+1104, b+456, b+440, -1535856657)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dm
	Fn9870(m, b+1104, b+424, b+408, b+392)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = do
	goto X
W:
	if aG == 0 {
		goto z
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = di
	bZ = Fn10003(m, b+472)
	a = m.M
	if bZ == 0 {
		goto z
	}
	goto y
Y:
	if aN == 0 {
		goto A
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dw
	b3 = Fn10003(m, b+344)
	a = m.M
	if b3 != 0 {
		d = p
		goto c
	}
	goto A
B:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aQ
	aR = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	Fn9303(m, b+1104, b+296, b+280, 1512546099)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dC
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = g
	if 1 < uint64(g+-1) {
		goto ao
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bn = float64(0)
	if base.F64_gt(bm, bn)|base.F64_lt(bm, bn) != 1 {
		goto o
	}
H:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	Fn9876(m, b+1104, b+248, b+232, b+216, b+200)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dQ
	d = p
	goto c
Z:
	if aO == 0 {
		goto C
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	b4 = Fn10003(m, b+312)
	a = m.M
	if b4 == 0 {
		goto C
	}
	goto B
o:
	Fn9120(m, b+1168, 2)
	a = m.M
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dG
	goto H
ao:
	if g == 0 {
		goto o
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	b6 = Fn10003(m, b+264)
	a = m.M
	if b6 != 0 {
		goto H
	}
	goto o
g:
	Fn9120(m, b+1104, 2)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	goto D
aa:
	if g == 0 {
		goto g
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dS
	b8 = Fn10003(m, b+184)
	a = m.M
	if b8 != 0 {
		goto D
	}
	goto g
N:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	en = *(*float64)(unsafe.Add(a, uint32(w)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(en))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cd)>>4) & 1)
	goto u
O:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto u
v:
	Fn9120(m, b+1312, 4)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d9
	Fn10157(m, b+1104, b+88, 376, 3652296)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aX
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn9306(m, b+1104, b+72, b+56)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = x + -1
	if 3 < uint64(aY) {
		goto p
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto ap
	}
	aZ = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(aZ) {
		goto aq
	}
	a0 = aZ
ar:
	K = a0
I:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a2 = a1 + -1
	if 3 < uint64(a2) {
		goto q
	}
	switch base.I32_wrap_i64(a2) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto as
	}
	a3 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(a3) {
		goto at
	}
	a4 = a3
au:
	L = a4
J:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = L
	v = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	a6 = a5 + -1
	if 3 < uint64(a6) {
		goto r
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto av
	}
	a7 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(a7) {
		goto aw
	}
	a8 = a7
ax:
	N = a8
K:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn9895(m, l0, b+40, b+24, b+8, 3, b+904)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.G0 = b + 3408
	return
P:
	if aV == 0 {
		goto w
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d7
	ce = Fn10003(m, b+104)
	a = m.M
	if ce == 0 {
		goto w
	}
	goto v
p:
	K = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto I
ap:
	if base.F64_ge(t, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto p
	}
ay:
	ec = Fn9997(m, t)
	a = m.M
	K = ec
	goto I
aq:
	a0 = 9221120237041090560
	goto ar
q:
	L = a1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto J
as:
	if base.F64_ge(u, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto q
	}
az:
	ed = Fn9997(m, u)
	a = m.M
	L = ed
	goto J
at:
	a4 = 9221120237041090560
	goto au
r:
	N = a5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto K
av:
	if base.F64_ge(v, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto r
	}
aA:
	ee = Fn9997(m, v)
	a = m.M
	N = ee
	goto K
aw:
	a8 = 9221120237041090560
	goto ax
}
func Fn1267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, b, a4, a5, e, d, u, v, a6, a7, w, x, a8, a9, ba, bb int32
	var bc, bd, be, y, bf, bg, bh, bi, bj, bk, o, z, A, B, bl, bm int32
	var p, bn, C, h, bo, bp, D, bq, br, E, i, bs, bt, F, bu, bv int32
	var bw, G, H, bx, by, bz, bA, bB, bC, bD, I, J, bE, bF, bG, bH int32
	var K, j, L, bI, bJ, bK, N, O, P, g, bL, bM, Q, bN, bO, q int32
	var bP, bQ, bR, bS, bT, k, l, R, bU, bV, bW, S, T, bX int32
	var c, U, V, bY, bZ, b0, W, b1, b2, X, Y, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, Z, ci, aa, ab, ac, cj int64
	var ad, ae, af, ck, ag, ah, r, ai, cl, cm, cn, aj, co, cp, ak, cq int64
	var cr, cs, ct, cu, al, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var am, an, cG, cH, cI, ao, ap, aq, cJ, cK, cL, ar, as, at, au, av int64
	var aw, cM, cN, cO, n, ax, cP, cQ, ay, az, aA, cR, cS, cT, cU, cV int64
	var cW, aB, aC, aD, aE, aF, cX, cY, cZ, aG, aH, c0, c1, c2, c3, aI int64
	var c4, c5, c6, c7, s, aJ, c8, aK, aL, c9, da, db, aM, dc, dd, de int64
	var df, dg, aN, aO, dh, aP, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, aQ, dv, dw, dx, dy, dz, dA, dB, dC, dD, aR, aS, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, aT, dM, dN, dO, dP, dQ, dR, dS int64
	var f, dT, aU, aV, dU, dV, dW, dX, dY, aW, dZ, d0, aX, aY, d1, d2 float64
	var d3, d4, d5, d6, d7, aZ, d8, d9, ea, eb, a0, ec, ed, t, ee, a1 float64
	var ef, eg, a2, eh, ei float64
	a3 = m.G0
	b = a3 - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1456)) < 131073 {
		goto e
	}
	Fn8678(m, b+1456)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	U = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = U
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = U
	v = e + u
	V = int64(*(*uint8)(unsafe.Add(a, uint32(v)+96)))
	dT = *(*float64)(unsafe.Add(a, uint32(v)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = V
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b0
	Fn9886(m, b+1120, b+992, b+976)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(W+-1) {
		goto k
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto c
	}
b:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dS
	m.G0 = b + 3504
	return
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = f
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(w)
	X = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = X
	x = e + w
	dU = *(*float64)(unsafe.Add(a, uint32(x)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dU
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(x)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b3
	Fn10157(m, b+1360, b+944, 127048, 5145000)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b5
	Fn10157(m, b+1344, b+928, 622128, 5145072)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b9
	Fn9900(m, b+1376, b+912, b+896)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
	Fn10157(m, b+1424, b+880, 139696, 5145144)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	bc = Fn10129(m, b+864, 142488, 5)
	a = m.M
	if bc != 0 {
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cf
	Fn10157(m, b+1408, b+848, 139696, 5145216)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	be = Fn10129(m, b+832, 123640, 5)
	a = m.M
	if be != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if y != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = f
f:
	r = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = r
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(z)
	A = *(*int32)(unsafe.Add(a, uint32(e+z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(A)
	B = e + A
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(B)+1120)))
	dZ = *(*float64)(unsafe.Add(a, uint32(B)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ai
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cl
	Fn10157(m, b+1296, b+656, 487464, 5145504)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = f
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 2
	d0 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	if base.I32_trunc_sat_f64_u(d0) != 0 {
		goto m
	}
	aX = float64(0)
n:
	if bm == 7 {
		goto o
	}
	aY = float64(1)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aY
	p = Fn10106(m, 0, 2)
	a = m.M
	d1 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = d1
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	co = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = co
	Fn10157(m, b+1216, b+640, 128032, 5145576)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	C = 3
	Fn9120(m, b+1200, C)
	a = m.M
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	h = e + base.I32_trunc_sat_f64_u(d3)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cp)
	bo = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bo)
	bp = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = d2
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if D != 0 {
		goto q
	}
	bq = Fn10115(m, 677352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(bq)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cs
	Fn9394(m, b+1104, b+624, 2433552, b+608)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
r:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cu
	Fn10112(m, p, 0, b+592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+p))) = 1
	E = 3
	Fn9120(m, b+1184, E)
	a = m.M
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	i = e + base.I32_trunc_sat_f64_u(d4)
	bs = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bs)
	bt = 18439
	*(*uint16)(unsafe.Add(a, uint32(i)+17)) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4694065209151586304
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if F != 0 {
		goto s
	}
	bu = Fn10115(m, 677392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bu)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = al
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cx
	Fn9394(m, b+1104, b+576, 2433624, b+560)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
t:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	Fn9876(m, b+1104, b+544, b+528, b+512, b+496)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = am
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(G)
	H = e + G
	an = int64(*(*uint8)(unsafe.Add(a, uint32(H)+112)))
	d5 = *(*float64)(unsafe.Add(a, uint32(H)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	Fn10157(m, b+1312, b+480, 127048, 5145648)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cI
	Fn10157(m, b+1104, b+464, 622128, 5145720)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = d6
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aq
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cJ
	Fn9900(m, b+1168, b+448, b+432)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cL
	Fn10157(m, b+1104, b+416, 622176, 5145792)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = as
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ar
	Fn9878(m, b+1440, b+400, b+384)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if av == 0 {
		goto u
	}
	if av != 7 {
		goto g
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(d7) != 0 {
		goto g
	}
u:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aw
h:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	Fn10157(m, b+1104, b+352, 622144, 5145936)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aB
	Fn10157(m, b+1104, b+336, 111736, 5146008)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aD
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = f
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	eb = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = eb
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aF
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	Fn10157(m, b+1104, b+320, 111736, 5146080)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aG
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c1
	K = 2
	Fn9120(m, b+1280, K)
	a = m.M
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	j = e + base.I32_trunc_sat_f64_u(a0)
	ec = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ec
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(c2)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ed
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(c3)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if L != 0 {
		goto w
	}
	bI = Fn10115(m, 677432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bI)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	Fn9394(m, b+1104, b+304, 2433696, b+288)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
x:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	s = c7
	t = a0
y:
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ee = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	Fn10157(m, b+1104, b+272, 111736, 5146224)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aK
	N = 0
	O = Fn10106(m, N, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+O))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = t
	a1 = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = a1
	P = 4
	Fn9120(m, b+1104, P)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = da
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	g = e + base.I32_trunc_sat_f64_u(ef)
	bL = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4686613337813811200
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = eg
	db = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	bM = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bM)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = a1
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = t
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(P)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if Q != 0 {
		goto z
	}
	bN = Fn10115(m, 677464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bN)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aM
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = de
	Fn9394(m, b+1104, b+256, 2433768, b+240)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
A:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dg
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if q == 0 {
		goto B
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if q != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(a2) != 0 {
		goto i
	}
B:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aN
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(S)
	T = e + S
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(T)+96)))
	ei = *(*float64)(unsafe.Add(a, uint32(T)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = dQ
	Fn9901(m, b+1104, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
k:
	if W == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b2
	a7 = Fn10003(m, b+960)
	a = m.M
	if a7 != 0 {
		goto b
	}
	goto c
D:
	ay = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(I)
	J = e + I
	az = int64(*(*uint8)(unsafe.Add(a, uint32(J)+96)))
	d9 = *(*float64)(unsafe.Add(a, uint32(J)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d9
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aA
	ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ea
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aA
	Fn9901(m, b+1104, b+704, b+688, b+672)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
j:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = f
	ax = base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cP
	Fn10157(m, b+1328, b+720, 677024, 5146152)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	s = cQ
	t = d8
	goto y
l:
	if y != 7 {
		goto E
	}
	dV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.I32_trunc_sat_f64_u(dV) == 0 {
		goto d
	}
E:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	dW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	Fn10157(m, b+1104, b+816, 139696, 5145288)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	bg = Fn10129(m, b+800, 601552, 7)
	a = m.M
	if bg != 0 {
		goto d
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	dX = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dX
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cj
	Fn10157(m, b+1104, b+784, 139696, 5145360)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	bi = Fn10129(m, b+768, 602024, 7)
	a = m.M
	if bi != 0 {
		goto d
	}
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	dY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ck
	Fn10157(m, b+1104, b+752, 139696, 5145432)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	bk = Fn10129(m, b+736, 128088, 8)
	a = m.M
	if bk == 0 {
		goto D
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if o == 0 {
		goto f
	}
	aW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if o != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto j
	}
	goto f
m:
	aX = float64(1)
	goto n
o:
	aY = aX
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(D)
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(F)
	goto t
g:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cN
	Fn10157(m, b+1328, b+368, 111736, 5145864)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cO
	n = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n
	if n == 0 {
		goto h
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if n != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto h
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = aZ
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(L)
	goto x
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(Q)
	goto A
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = f
	aO = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dh
	Fn10157(m, b+1104, b+224, 164720, 5146296)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aP
	di = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = di
	if base.I32_wrap_i64(aP) != 72 {
		goto G
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bQ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(eh))+12))
	if bQ == 0 {
		goto H
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dk
	Fn10157(m, b+1248, b+144, 111680, 5146368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	Fn9870(m, b+1104, b+128, b+112, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ds
I:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dB
J:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dL
	goto C
G:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dD
	Fn10157(m, b+1104, b+208, 111680, 6279216)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dH
	Fn9870(m, b+1104, b+192, b+176, b+160)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dJ
	goto J
H:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	k = Fn10049(m, bT, 72)
	a = m.M
	l = e + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	Fn10109(m, k, R, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(k)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dx
	Fn9301(m, b+1104, b+64, b+48)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dz
	goto I
}
func Fn1568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, ck, cl, cm, cn, co, cp, ai, aj, ak, al, cq, cr, u, cs int64
	var am, L, v, ct, an, N, w, cu, ao, k, x, cv, ap, l, O, aP int64
	var aQ, aR, cw, aq, aS, aT, aU, cx, ar, aV, cy, aW, aX, as, cz, cA int64
	var cB, cC, cD, cE, aY, aZ, a0, a1, cF, cG, cH, n, o, p, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, at, cU, cV, cW, cX, cY int64
	var a2, cZ, c0, P, a3, a4, a5, c1, au, a6, a7, a8, c2, av, a9, ba int64
	var bb, c3, aw, c4, c5, c6, c7, c8, c9, da, db, bc, bd, be, bf, dc int64
	var dd, de, Q, R, S, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, bg, bh, ax, dr, ds, dt, bi, du, dv, dw, dx, dy, T, dz, dA int64
	var dB, dC, dD, dE, bj, bk, bl, bm, dF, dG, dH, U, V, W, dI, dJ int64
	var dK, dL, bn, i, bo, bp, dM, dN, dO, dP, dQ, dR, dS, dT, dU, bq int64
	var dV, dW, dX, dY, dZ, d0, d1, br, bs, d2, d3, d4, d5, d6, y, z int64
	var A, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bt int64
	var eh, b, bu, bv, ay, ei, bw, ej, az, ek, X, el, em, B, en, bx int32
	var eo, C, ep, by, eq, D, er, bz, es, aA, et, bA, eu, bB, ev, ew int32
	var bC, aB, bD, ex, bE, bF, bG, ey, aC, ez, eA, aD, Y, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, bH, eL, eM, bI, aE, bJ, eN, bK, bL int32
	var bM, eO, aF, eP, eQ, aG, q, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, bN, e1, e2, e3, e4, e5, e6, bO, aH, bP, e7, bQ, bR, bS, e8 int32
	var aI, e9, fa, aJ, Z, fb, aa, aK, fc, fd, fe, bT, bU, bV, ff, aL int32
	var r, bW, fg, fh, bX, bY, E, fi, bZ, fj, fk, F, s, G, H, fl int32
	var b0, fm, b1, b2, fn, fo int32
	var aM, aN, aO, fp, j, fq, ab, fr, d, fs, e, b3, b4, b5, ft, f float64
	var g, h, b6, b7, b8, b9, ca, cb, cc, fu, ac, ad, ae, cd, ce, fv float64
	var cf, cg, ch, fw, af, ag, ah, fx, ci, cj, fy, fz, fA, I, J, K float64
	_ = em
	c = 0
	eh = m.G0
	b = eh - 944
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bu != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ay {
		goto K
	}
	al = -2251799813685248
L:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(al)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(al))
	B = ay
m:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cr
	if B < 2 {
		am = -2251799813685248
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	u = *(*int64)(unsafe.Add(a, uint32(l1+en)+176))
	if 18444492273895866367 < uint64(u) {
		goto M
	}
	C = B
	j = base.F64_reinterpret_i64(u)
	L = 1
o:
	if C < 3 {
		an = -2251799813685248
		goto p
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	v = *(*int64)(unsafe.Add(a, uint32(l1+ep)+184))
	if 18444492273895866367 < uint64(v) {
		goto N
	}
	D = C
	ab = base.F64_reinterpret_i64(v)
	N = 1
q:
	if D < 4 {
		ao = -2251799813685248
		goto r
	}
	er = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	w = *(*int64)(unsafe.Add(a, uint32(l1+er)+192))
	if 18444492273895866367 < uint64(w) {
		goto O
	}
	aA = D
	k = 1
	d = base.F64_reinterpret_i64(w)
s:
	if aA < 5 {
		ap = -2251799813685248
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	x = *(*int64)(unsafe.Add(a, uint32(l1+et)+200))
	if 18444492273895866367 < uint64(x) {
		goto P
	}
	e = base.F64_reinterpret_i64(x)
	l = 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4696359683760324608
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	aP = L + -1
	if 3 < uint64(aP) {
		goto f
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto Q
	}
	aQ = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aQ) {
		goto R
	}
	aR = aQ
S:
	aq = aR
v:
	eu = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aq
	aS = k + -1
	if 3 < uint64(aS) {
		goto g
	}
	switch base.I32_wrap_i64(aS) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto T
	}
	aT = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aT) {
		goto U
	}
	aU = aT
V:
	ar = aU
w:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	aV = l + -1
	if 3 < uint64(aV) {
		goto h
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto W
	}
	aW = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aW) {
		goto X
	}
	aX = aW
Y:
	as = aX
x:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	bB = 0
	Fn9927(m, b+912, 2, eu+4158, b+512, bB, b+496, b+480, 3, b+680)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aY
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ew != 1 {
		aD = bB
		Y = bv
		n = k
		f = ab
		o = N
		g = d
		h = e
		p = l
		goto Z
	}
	bC = bv
	aZ = k
	b3 = ab
	a0 = N
	b4 = d
	b5 = e
	a1 = l
aa:
	aB = l1 + 64
ab:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bD
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ex == bD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if cF == 38 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
ae:
	aC = aB
af:
	cG = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cH
	ez = *(*int32)(unsafe.Add(a, _consts[8]))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if eA == 1 {
		goto ab
	}
	aD = ez
	Y = bC
	n = aZ
	f = b3
	o = a0
	g = b4
	h = b5
	p = a1
Z:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cL
	eB = Fn9956(m, b+464, b+448, aD)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	eD = Fn9958(m, b+432)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(eF)+148)) = eD
	cO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	Fn9957(m, b+880, b+416)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eB != 0 {
		goto ag
	}
	F = Y
	y = n
	I = f
	z = o
	J = g
	K = h
	A = p
	s = b + 880
	G = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = G
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = d8
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = A
	*(*float64)(unsafe.Add(a, uint32(l1)+216)) = K
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = y
	*(*float64)(unsafe.Add(a, uint32(l1)+200)) = J
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = z
	*(*float64)(unsafe.Add(a, uint32(l1)+184)) = I
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ec
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = F
	ed = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = ee
	H = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if H == 0 {
		goto i
	}
	fl = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[11]))
	if b0 == fl {
		goto i
	}
	if uint32(H) < uint32(b0) {
		goto ah
	}
	fm = *(*int32)(unsafe.Add(a, _consts[12]))
	b1 = int32(uint32(H) >> 5)
	b2 = fm + b1&134217472 + b1&224
	ef = *(*int64)(unsafe.Add(a, uint32(b2)))
	eg = *(*int64)(unsafe.Add(a, uint32(b2)+16))
	if ef&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(H)>>4)))%64))&(eg^-1) == 0 {
		goto i
	}
ah:
	fn = *(*int32)(unsafe.Add(a, _consts[13]))
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(fn+int32(uint32(H)>>9)))) = uint8(fo)
i:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
b:
	m.G0 = b + 944
	return
c:
	bX = 2
	Fn9120(m, b+752, bX)
	a = m.M
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d1
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+912))
	E = bY + base.I32_trunc_sat_f64_u(fA)
	fi = 1794
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(fi)
	br = 0
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = br
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(bX)
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[14])))
	if bZ != 0 {
		goto ai
	}
	fj = Fn10115(m, 485968)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(fj)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	Fn9394(m, b+752, b+16, 2297400, b)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
aj:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto b
y:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	Fn9150(m, b+768, b+96, b+80, aJ)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aK = aa + base.I32_trunc_sat_f64_u(fx)
	fc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(fc) < 3 {
		goto ak
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if 2 < uint32(fd) {
		goto al
	}
ak:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
e:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(bp+-1) {
		goto am
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+560))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto z
	}
	F = Z
	y = U
	I = af
	z = V
	J = ag
	K = ah
	A = W
	s = b + 768
	G = 3
	goto d
A:
	aH = l1 + 64
an:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bP
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if e7 == bP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if dF == 38 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
aq:
	aI = aH
ar:
	dG = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dH
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if fa == 3 {
		goto an
	}
	aJ = e9
	Z = bO
	U = bk
	af = cf
	V = bl
	ag = cg
	ah = ch
	W = bm
	goto y
B:
	df = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = di
	eR = Fn9956(m, b+304, b+288, aG)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dk
	eT = Fn9958(m, b+272)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(eV)+148)) = eT
	dl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	Fn9957(m, b+752, b+256)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = do
	if eR != 0 {
		goto as
	}
	F = q
	y = Q
	I = ac
	z = R
	J = ad
	K = ae
	A = S
	s = b + 880
	G = 2
	goto d
C:
	aE = l1 + 64
at:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bJ
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if eN == bJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if dc == 38 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
aw:
	aF = aE
ax:
	dd = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = de
	eP = *(*int32)(unsafe.Add(a, _consts[8]))
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if eQ == 2 {
		goto at
	}
	aG = eP
	q = bI
	Q = bd
	ac = ca
	R = be
	ad = cb
	ae = cc
	S = bf
	goto B
J:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cp
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+184))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	aN = *(*float64)(unsafe.Add(a, uint32(l1)+200))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)+216))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	switch bu + -1 {
	case 0:
		bC = az
		aZ = aj
		b3 = aM
		a0 = ai
		b4 = aN
		b5 = aO
		a1 = ak
		goto aa
	case 1:
		bI = az
		bd = aj
		ca = aM
		be = ai
		cb = aN
		cc = aO
		bf = ak
		goto C
	case 2:
		bO = az
		bk = aj
		cf = aM
		bl = ai
		cg = aN
		ch = aO
		bm = ak
		goto A
	default:
	}
	ek = m.G0
	X = ek - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(X))) = 33554836
	el = *(*int32)(unsafe.Add(a, _consts[15]))
	em = Fn9991(m, el, 33554854, X)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	t = *(*int64)(unsafe.Add(a, uint32(l1+ei)+168))
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
		B = ay
		goto m
	}
	if t&4398046511104 == 0 {
		al = t
		goto L
	}
	bw = b + 752
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	B = ej
	goto m
n:
	C = B
	j = base.F64_convert_i32_u(base.I32_wrap_i64(am))
	L = int64(uint64(am)>>43) & 255
	goto o
M:
	if u&4398046511104 == 0 {
		am = u
		goto n
	}
	bx = b + 752
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	cs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	C = eo
	j = fp
	L = cs
	goto o
p:
	D = C
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(an))
	N = int64(uint64(an)>>43) & 255
	goto q
N:
	if v&4398046511104 == 0 {
		an = v
		goto p
	}
	by = b + 752
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(by))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+760))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+752))
	D = eq
	ab = fq
	N = ct
	goto q
r:
	aA = D
	k = int64(uint64(ao)>>43) & 255
	d = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto s
O:
	if w&4398046511104 == 0 {
		ao = w
		goto r
	}
	bz = b + 752
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aA = es
	k = cu
	d = fr
	goto s
t:
	e = base.F64_convert_i32_u(base.I32_wrap_i64(ap))
	l = int64(uint64(ap)>>43) & 255
	goto u
P:
	if x&4398046511104 == 0 {
		ap = x
		goto t
	}
	bA = b + 752
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	fs = *(*float64)(unsafe.Add(a, uint32(b)+752))
	e = fs
	l = cv
	goto u
f:
	aq = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto v
Q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
ay:
	cw = Fn9997(m, j)
	a = m.M
	aq = cw
	goto v
R:
	aR = 9221120237041090560
	goto S
g:
	ar = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto w
T:
	if base.F64_ge(d, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto g
	}
az:
	cx = Fn9997(m, d)
	a = m.M
	ar = cx
	goto w
U:
	aU = 9221120237041090560
	goto V
h:
	as = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto x
W:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto h
	}
aA:
	cy = Fn9997(m, e)
	a = m.M
	as = cy
	goto x
X:
	aX = 9221120237041090560
	goto Y
a:
	return
ac:
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = ey
	goto ae
ad:
	ft = *(*float64)(unsafe.Add(a, uint32(aB)))
	bE = base.I32_trunc_sat_f64_u(ft)
	if bE != 0 {
		goto aB
	}
	bF = 2
aC:
	*(*int32)(unsafe.Add(a, _consts[8])) = bF
	if bE != 0 {
		goto aD
	}
	bG = l1 + 48
aE:
	aC = bG
	goto af
aB:
	bF = 1
	goto aC
aD:
	bG = aB
	goto aE
ag:
	if aD == 2 {
		cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
		cR = *(*int64)(unsafe.Add(a, uint32(b)+880))
		*(*int64)(unsafe.Add(a, uint32(l0))) = cR
		goto b
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cT
	Fn10157(m, b+752, b+400, 468040, 4341696)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	cU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	if 1 < uint64(at+-1) {
		goto aF
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto D
	}
E:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(a2+-1) {
		goto aG
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto F
	}
	goto c
D:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
	goto b
aF:
	if at == 0 {
		goto E
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	eI = Fn10003(m, b+384)
	a = m.M
	if eI == 0 {
		goto E
	}
	goto D
F:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 4696359683760324608
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	a3 = o + -1
	if 3 < uint64(a3) {
		goto j
	}
	switch base.I32_wrap_i64(a3) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aH
	}
	a4 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(a4) {
		goto aI
	}
	a5 = a4
aJ:
	au = a5
G:
	eK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = au
	a6 = n + -1
	if 3 < uint64(a6) {
		goto k
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aK
	}
	a7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(a7) {
		goto aL
	}
	a8 = a7
aM:
	av = a8
H:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	a9 = p + -1
	if 3 < uint64(a9) {
		goto l
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aN
	}
	ba = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ba) {
		goto aO
	}
	bb = ba
aP:
	aw = bb
I:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aw
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c9
	bH = 0
	Fn9927(m, b+752, 2, eK+4158, b+352, bH, b+336, b+320, 3, b+608)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = db
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bc
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if eM != 2 {
		aG = bH
		q = Y
		Q = n
		ac = f
		R = o
		ad = g
		ae = h
		S = p
		goto B
	}
	bI = Y
	bd = n
	ca = f
	be = o
	cb = g
	cc = h
	bf = p
	goto C
aG:
	if a2 == 0 {
		goto c
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	eJ = Fn10003(m, b+368)
	a = m.M
	if eJ == 0 {
		goto c
	}
	goto F
j:
	au = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto G
aH:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aQ
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
aQ:
	c1 = Fn9997(m, f)
	a = m.M
	au = c1
	goto G
aI:
	a5 = 9221120237041090560
	goto aJ
k:
	av = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto H
aK:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
aR:
	c2 = Fn9997(m, g)
	a = m.M
	av = c2
	goto H
aL:
	a8 = 9221120237041090560
	goto aM
l:
	aw = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto I
aN:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto l
	}
aS:
	c3 = Fn9997(m, h)
	a = m.M
	aw = c3
	goto I
aO:
	bb = 9221120237041090560
	goto aP
au:
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = eO
	goto aw
av:
	fu = *(*float64)(unsafe.Add(a, uint32(aE)))
	bK = base.I32_trunc_sat_f64_u(fu)
	if bK != 0 {
		goto aT
	}
	bL = 2
aU:
	*(*int32)(unsafe.Add(a, _consts[8])) = bL
	if bK != 0 {
		goto aV
	}
	bM = l1 + 48
aW:
	aF = bM
	goto ax
aT:
	bL = 1
	goto aU
aV:
	bM = aE
	goto aW
as:
	if aG == 2 {
		dp = *(*int64)(unsafe.Add(a, uint32(b)+888))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
		dq = *(*int64)(unsafe.Add(a, uint32(b)+880))
		*(*int64)(unsafe.Add(a, uint32(l0))) = dq
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	Fn10157(m, b+752, b+240, 468040, 4341768)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ax
	dr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dr
	if 1 < uint64(ax+-1) {
		goto aX
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+912))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		goto c
	}
aY:
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = e0 + q
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+80)))
	fv = *(*float64)(unsafe.Add(a, uint32(bN)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bi
	du = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = du
	Fn10157(m, b+848, b+208, 484304, 4341840)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dw
	Fn10157(m, b+832, b+192, 3152, 4341912)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dy
	Fn10157(m, b+816, b+176, 485920, 4341984)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	dz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	Fn9870(m, b+592, b+160, b+144, b+128)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	Fn9115(m, b+800, b+112)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bj
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if e6 != 3 {
		aJ = eZ
		Z = q
		U = Q
		af = ac
		V = R
		ag = ad
		ah = ae
		W = S
		goto y
	}
	bO = q
	bk = Q
	cf = ac
	bl = R
	cg = ad
	ch = ae
	bm = S
	goto A
aX:
	if ax == 0 {
		goto c
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dt
	eY = Fn10003(m, b+224)
	a = m.M
	if eY == 0 {
		goto c
	}
	goto aY
ao:
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = e8
	goto aq
ap:
	fw = *(*float64)(unsafe.Add(a, uint32(aH)))
	bQ = base.I32_trunc_sat_f64_u(fw)
	if bQ != 0 {
		goto aZ
	}
	bR = 2
a0:
	*(*int32)(unsafe.Add(a, _consts[8])) = bR
	if bQ != 0 {
		goto a1
	}
	bS = l1 + 48
a2:
	aI = bS
	goto ar
aZ:
	bR = 1
	goto a0
a1:
	bS = aH
	goto a2
al:
	fe = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aa+fe)+16))
	if i == 0 {
		bo = 0
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = bo
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
		goto e
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
		goto e
	}
	if i&4398046511104 != 0 {
		bT = b + 560
		*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
z:
	if aJ != 2 {
		goto a3
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
am:
	bU = 3
	bV = b + 768
	if bp == 0 {
		F = Z
		y = U
		I = af
		z = V
		J = ag
		K = ah
		A = W
		s = bV
		G = bU
		goto d
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	ff = Fn10003(m, b+64)
	a = m.M
	if ff == 0 {
		F = Z
		y = U
		I = af
		z = V
		J = ag
		K = ah
		A = W
		s = bV
		G = bU
		goto d
	}
	goto z
a3:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dR
	aL = 2
	Fn9120(m, b+752, aL)
	a = m.M
	dS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dT
	fy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	r = aa + base.I32_trunc_sat_f64_u(fy)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(aL)
	dU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4607182418800017408
	fz = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = fz
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aL)
	bW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	if bW != 0 {
		goto a4
	}
	fg = Fn10115(m, 485936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(fg)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	dV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dX
	Fn9394(m, b+752, b+48, 2297328, b+32)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
a5:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dZ
	goto b
a4:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bW)
	goto a5
ai:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(bZ)
	goto aj
}
func Fn2266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bv, b, bw, bx, Z, c, f, by, g, G, bz, aa, ab, ac, bA, bB int32
	var bC, ad, h, bD, i, H, bE, ae, af, ag, bF, bG, ah, j, bH, k int32
	var I, bI, ai, aj, ak, bJ, l, al, bK, bL, n, bM, o, J, bN, am int32
	var an, ao, bO, bP, bQ, p, ap, bR, bS, q, bT, r, K, bU, aq, ar int32
	var as, bV, bW, at, s, bX, t, L, bY, au, av, aw, bZ, b0, b1, ax int32
	var u, b2, v, N, b3, ay, az, aA, b4, b5, b6, aB, w, b7, x, O int32
	var b8, aC, aD, aE, b9, ca, cb, aF, aG, y, cc, z, P, cd, aH, aI int32
	var aJ, ce, cf, cg, ch, ci, cj, A, B, aK, ck, cl, cm, cn, aL, co int32
	var cp, cq, aM, C, cr, D, Q, cs, aN, aO, aP, ct, aQ, cu, cv, cw int32
	var cx, cy, cz int32
	var d, cA, cB, cC, cD, R, S, aR, aS, aT, aU, cE, cF, cG, cH, cI int64
	var cJ, aV, aW, cK, cL, cM, cN, cO, cP, aX, aY, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, T, U, V, W, aZ, a0, cY, cZ, c0, c1, c2, c3, c4 int64
	var c5, a1, a2, c6, c7, c8, c9, da, db, X, Y, a3, a4, e, a5, a6 int64
	var a7, dc, dd, de, df, dg, dh, a8, a9, ba, bb, di, dj, dk, dl, dm int64
	var dn, bc, bd, be, bf, do, dp, dq, dr, ds, dt, bg, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, E, dD, dE, dF, dG, dH, dI, dJ, bh, bi, bj int64
	var bk, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bl int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, F int64
	var ed, ee, ef, eg, eh, bm, ei, ej, ek, el, em, en, eo, ep, bn, bo int64
	var bp, eq, bq, br, er, es, et, eu, ev, ew, bs int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM float64
	var eN, eO, eP, eQ, bt, bu, eR, eS, eT float64
	bv = m.G0
	b = bv - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bw-(b+1280)) < 131073 {
		goto c
	}
	Fn8678(m, b+1280)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
c:
	d = 0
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
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ex = *(*float64)(unsafe.Add(a, uint32(l2)))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cA == 7 {
		goto q
	}
	f = Z
r:
	if f == 0 {
		g = Z
		goto s
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = by
s:
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(G)>>16) != g {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aa = c + bz
	ab = G & 65535
	ac = ab << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cB
	ey = *(*float64)(unsafe.Add(a, uint32(aa+ac+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ey
t:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	Fn10157(m, b+1232, b+944, 214544, 3439464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aR = 4649544402794971136
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aT
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	Fn9870(m, b+1088, b+928, b+912, b+896)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ad = 0
	ez = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto u
	}
	h = ad
v:
	if h == 0 {
		i = ad
		goto w
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bD
w:
	if i == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[18])))
	if int32(uint32(H)>>16) != i {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ae = c + bE
	af = H & 65535
	ag = af << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cH
	eA = *(*float64)(unsafe.Add(a, uint32(ae+ag+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eA
x:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aV
	Fn10157(m, b+1248, b+864, 263216, 3439608)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cL
	ah = 0
	eB = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto y
	}
	j = ah
z:
	if j == 0 {
		k = ah
		goto A
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bH
A:
	if k == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(I)>>16) != k {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ai = c + bI
	aj = I & 65535
	ak = aj << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cN
	eC = *(*float64)(unsafe.Add(a, uint32(ai+ak+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eC
B:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aX
	l = 0
	al = Fn10106(m, l, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+al))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(al)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if bK == l {
		goto C
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cT
	Fn9166(m, b+1216, b+832, 263216, b+816, 3439752, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	eD = *(*float64)(unsafe.Add(a, uint32(l2)))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cU == 7 {
		goto D
	}
	n = 0
E:
	if n == 0 {
		o = l
		goto F
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bM
F:
	if o == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(J)>>16) != o {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	am = c + bN
	an = J & 65535
	ao = an << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cV
	eE = *(*float64)(unsafe.Add(a, uint32(am+ao+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eE
G:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	Fn10157(m, b+1088, b+784, 214544, 3439896)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = W
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cZ
	Fn9870(m, b+1088, b+768, b+752, b+736)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c1
	p = 0
	ap = Fn10106(m, p, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ap))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ap)
	bR = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bR == p {
		goto H
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c5
	Fn9166(m, b+1088, b+720, 127048, b+704, 3439968, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a1
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c7
	eF = *(*float64)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 7 {
		goto I
	}
	q = 0
J:
	if q == 0 {
		r = p
		goto K
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bT
K:
	if r == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[21])))
	if int32(uint32(K)>>16) != r {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aq = c + bU
	ar = K & 65535
	as = ar << 3
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c9
	eG = *(*float64)(unsafe.Add(a, uint32(aq+as+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eG
L:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = X
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	a5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a5
	a6 = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a6
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a6
	Fn9924(m, b+1088, b+672, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	at = 0
	eH = *(*float64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if de == 7 {
		goto M
	}
	s = at
N:
	if s == 0 {
		t = at
		goto O
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bX
O:
	if t == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[22])))
	if int32(uint32(L)>>16) != t {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	au = c + bY
	av = L & 65535
	aw = av << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = df
	eI = *(*float64)(unsafe.Add(a, uint32(au+aw+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eI
P:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	Fn10157(m, b+1088, b+560, 214584, 3440184)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	di = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	Fn9881(m, b+1088, b+544, b+528)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ax = 0
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dk == 7 {
		goto Q
	}
	u = ax
R:
	if u == 0 {
		v = ax
		goto S
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = b2
S:
	if v == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[23])))
	if int32(uint32(N)>>16) != v {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ay = c + b3
	az = N & 65535
	aA = az << 3
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dl
	eK = *(*float64)(unsafe.Add(a, uint32(ay+aA+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eK
T:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	Fn10157(m, b+1088, b+496, 214584, 3440328)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	do = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dp
	Fn9881(m, b+1088, b+480, b+464)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aB = 0
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dq == 7 {
		goto U
	}
	w = aB
V:
	if w == 0 {
		x = aB
		goto W
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = b7
W:
	if x == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[24])))
	if int32(uint32(O)>>16) != x {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aC = c + b8
	aD = O & 65535
	aE = aD << 3
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dr
	eM = *(*float64)(unsafe.Add(a, uint32(aC+aE+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eM
X:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bg
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = du
	if base.I32_wrap_i64(bg) == 0 {
		goto Y
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dy
	Fn9166(m, b+1088, b+432, 263216, b+416, 3440472, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dC
	Fn10157(m, b+1264, b+400, 127048, 3440544)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = E
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dD
	if E == 0 {
		goto l
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aF = base.I32_trunc_sat_f64_u(eN)
	if E != 7 {
		goto Z
	}
	if aF == 0 {
		goto l
	}
Z:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dF
	aG = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dG == 7 {
		goto aa
	}
	y = aG
ab:
	if y == 0 {
		z = aG
		goto ac
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cc
ac:
	if z == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[25])))
	if int32(uint32(P)>>16) != z {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aH = c + cd
	aI = P & 65535
	aJ = aI << 3
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dH
	eP = *(*float64)(unsafe.Add(a, uint32(aH+aJ+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eP
ad:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bj
	bk = 4681502258012094464
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bk
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dM
	Fn9876(m, b+1168, b+368, b+352, b+336, b+320)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if base.I32_wrap_i64(E) != 72 {
		goto ae
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+aF)+12))
	if cg == 0 {
		goto af
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dP
	Fn10157(m, b+1120, b+240, 111680, 3440688)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dV
	Fn9870(m, b+1136, b+224, b+208, b+192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
ag:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d2
ah:
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	Fn10157(m, b+1088, b+128, 136208, 3440760)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ed
	if F == 0 {
		goto b
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aL = base.I32_trunc_sat_f64_u(eQ)
	if F != 7 {
		goto ai
	}
	if aL == 0 {
		goto b
	}
ai:
	if base.I32_wrap_i64(F) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	co = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(co)
ak:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(bm+-1) {
		goto al
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto n
	}
b:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	m.G0 = b + 3328
	return
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(ex)
	goto r
d:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cD
	Fn9162(m, b+1088, b+960, 268120, 3439392)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto t
u:
	h = base.I32_trunc_sat_f64_u(ez)
	goto v
e:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	Fn9162(m, b+1088, b+880, 245536, 3439536)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto x
y:
	j = base.I32_trunc_sat_f64_u(eB)
	goto z
f:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cP
	Fn9162(m, b+1088, b+848, 245536, 3439680)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto B
l:
	Fn10017(m, 42, 97192)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn10017(m, 42, 96824)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96824)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 96824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	n = base.I32_trunc_sat_f64_u(eD)
	goto E
g:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cX
	Fn9162(m, b+1088, b+800, 268136, 3439824)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto G
I:
	q = base.I32_trunc_sat_f64_u(eF)
	goto J
h:
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = db
	Fn9162(m, b+1088, b+688, 294824, 3440040)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto L
M:
	s = base.I32_trunc_sat_f64_u(eH)
	goto N
i:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dh
	Fn9162(m, b+1088, b+576, 268136, 3440112)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto P
Q:
	u = base.I32_trunc_sat_f64_u(eJ)
	goto R
j:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dn
	Fn9162(m, b+1088, b+512, 268120, 3440256)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto T
U:
	w = base.I32_trunc_sat_f64_u(eL)
	goto V
k:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dt
	Fn9162(m, b+1088, b+448, 245536, 3440400)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto X
aa:
	y = base.I32_trunc_sat_f64_u(eO)
	goto ab
m:
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	Fn9162(m, b+1088, b+384, 245008, 3440616)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto ad
ae:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d4
	Fn10157(m, b+1104, b+304, 111680, 6205776)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ea
	Fn9870(m, b+1152, b+288, b+272, b+256)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ah
af:
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	A = Fn10049(m, cj, 72)
	a = m.M
	B = c + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	Fn10109(m, A, aK, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(A)
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	Fn9301(m, b+1136, b+160, b+144)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto ag
aj:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	Fn9872(m, b+1088, b+112)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eh
	goto ak
n:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = el
	aM = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l2)))
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if em == 7 {
		goto am
	}
	C = aM
an:
	if C == 0 {
		D = aM
		goto ao
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cr
ao:
	if D == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[26])))
	if int32(uint32(Q)>>16) != D {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aN = c + cs
	aO = Q & 65535
	aP = aO << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = en
	eS = *(*float64)(unsafe.Add(a, uint32(aN+aP+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = eS
p:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bn
	aQ = c + l1
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(aQ)+144)))
	eT = *(*float64)(unsafe.Add(a, uint32(aQ)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eq
	Fn10157(m, b+1088, b+64, 234584, 3440904)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = br
	er = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = et
	ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ew
	Fn9876(m, b+1088, b+48, b+32, b+16, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto b
al:
	if bm == 0 {
		goto b
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ej
	cq = Fn10003(m, b+96)
	a = m.M
	if cq == 0 {
		goto b
	}
	goto n
am:
	C = base.I32_trunc_sat_f64_u(eR)
	goto an
o:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ep
	Fn9162(m, b+1088, b+80, 245448, 3440832)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn2365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bl, b, bm, bn, ac, c, e, bo, f, B, bp, ad, ae, af, bq, br int32
	var ag, g, bs, h, C, bt, ah, ai, aj, bu, bv, ak, i, bw, j, D int32
	var bx, al, am, an, by, bz, bA, ao, k, bB, l, E, bC, ap, aq, ar int32
	var bD, bE, bF, bG, bH, as, n, bI, o, F, bJ, at, au, av, bK, bL int32
	var bM, bN, aw, p, bO, q, G, bP, ax, ay, az, bQ, bR, aA, r, bS int32
	var s, H, bT, aB, aC, aD, bU, bV, bW, aE, t, bX, u, I, bY, aF int32
	var aG, aH, bZ, b0, b1, b2, aI, v, b3, w, J, b4, aJ, aK, aL, b5 int32
	var b6, b7, b8, aM, x, b9, y, K, ca, aN, aO, aP, cb, cc, aQ, z int32
	var cd, A, L, ce, aR, aS, aT, cf, cg, ch, ci, cj int32
	var d, ck, cl, cm, cn, N, co, cp, cq, cr, cs, ct, cu, cv, cw, aU int64
	var aV, cx, cy, cz, cA, cB, cC, aW, aX, cD, cE, aY, cF, cG, cH, cI int64
	var cJ, cK, cL, cM, O, P, aZ, a0, cN, cO, a1, cP, cQ, a2, a3, cR int64
	var cS, a4, cT, cU, cV, cW, cX, cY, cZ, c0, Q, R, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, S, T, a5, a6, df, dg int64
	var dh, di, dj, dk, dl, dm, U, V, a7, a8, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, W, X, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, a9, ba, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, Y, Z, bb, bc, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var aa, ab, bd, be, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, bf, bg, ek, el, bh, bi, bj, bk, em float64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez float64
	bl = m.G0
	b = bl - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bm-(b+1104)) < 131073 {
		goto d
	}
	Fn8678(m, b+1104)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	ac = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ck == 7 {
		goto u
	}
	e = ac
v:
	if e == 0 {
		f = ac
		goto w
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = bo
w:
	if f == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(B)>>16) != f {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	ad = c + bp
	ae = B & 65535
	af = ae << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cl
	ee = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ee
x:
	N = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = co
	if N == 0 {
		goto f
	}
	if N != 7 {
		goto y
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(ef) == 0 {
		goto f
	}
y:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cq
	Fn10157(m, b+1056, b+800, 262944, 3519456)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cs
	ag = 0
	eg = *(*float64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct == 7 {
		goto z
	}
	g = ag
A:
	if g == 0 {
		h = ag
		goto B
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bs
B:
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(C)>>16) != h {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ah = c + bt
	ai = C & 65535
	aj = ai << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cu
	eh = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = eh
C:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aU
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	Fn9881(m, l0, b+768, b+752)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
h:
	ak = 0
	ei = *(*float64)(unsafe.Add(a, uint32(l1)))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cz == 7 {
		goto D
	}
	i = ak
E:
	if i == 0 {
		j = ak
		goto F
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bw
F:
	if j == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+3519600+j<<2&28)))
	if int32(uint32(D)>>16) != j {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	al = c + bx
	am = D & 65535
	an = am << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cA
	ej = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ej
G:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cE
	Fn9881(m, b+960, b+720, b+704)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aY+-1) {
		goto H
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto c
	}
b:
	m.G0 = b + 3152
	return
a:
	return
u:
	e = base.I32_trunc_sat_f64_u(ed)
	goto v
e:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cn
	Fn9162(m, b+976, b+816, 245536, 3519384)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto x
f:
	Fn10017(m, 42, 96968)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	g = base.I32_trunc_sat_f64_u(eg)
	goto A
g:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cw
	Fn9162(m, b+976, b+784, 306736, 3519528)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto C
I:
	Fn10017(m, 42, 96824)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	i = base.I32_trunc_sat_f64_u(ei)
	goto E
i:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	Fn9162(m, b+976, b+736, 267976, 3519600)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto G
c:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cI
	ao = 0
	ek = *(*float64)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cJ == 7 {
		goto K
	}
	k = ao
L:
	if k == 0 {
		l = ao
		goto M
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bB
M:
	if l == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3519672+l<<2&28)))
	if int32(uint32(E)>>16) != l {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ap = c + bC
	aq = E & 65535
	ar = aq << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	el = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = el
N:
	O = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = O
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aZ
	a0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	Fn9870(m, b+944, b+656, b+640, b+624)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(a1+-1) {
		goto O
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) != 1 {
		goto b
	}
P:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a2
	a3 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a3
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	Fn9906(m, b+912, b+592, b+576)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(a4+-1) {
		goto Q
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto k
	}
l:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = du
	aE = 0
	es = *(*float64)(unsafe.Add(a, uint32(l1)))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dv == 7 {
		goto R
	}
	t = aE
S:
	if t == 0 {
		u = aE
		goto T
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bX
T:
	if u == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3520032+u<<2&28)))
	if int32(uint32(I)>>16) != u {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aF = c + bY
	aG = I & 65535
	aH = aG << 3
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dw
	et = *(*float64)(unsafe.Add(a, uint32(aF+aH+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = et
U:
	W = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	dz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dC
	Fn9870(m, b+992, b+288, b+272, b+256)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if b1 == 0 {
		goto J
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dG
	Fn9166(m, b+976, b+240, 163968, b+224, 3520104, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dI
	aI = 0
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dJ == 7 {
		goto V
	}
	v = aI
W:
	if v == 0 {
		w = aI
		goto X
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = b3
X:
	if w == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+3520176+w<<2&28)))
	if int32(uint32(J)>>16) != w {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aJ = c + b4
	aK = J & 65535
	aL = aK << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dK
	ev = *(*float64)(unsafe.Add(a, uint32(aJ+aL+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ev
Y:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dO
	Fn9881(m, b+1024, b+192, b+176)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if b7 == 0 {
		goto I
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dS
	Fn9166(m, b+976, b+160, 163984, b+144, 3520248, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dU
	aM = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l1)))
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dV == 7 {
		goto Z
	}
	x = aM
aa:
	if x == 0 {
		y = aM
		goto ab
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = b9
ab:
	if y == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+3520320+y<<2&28)))
	if int32(uint32(K)>>16) != y {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aN = c + ca
	aO = K & 65535
	aP = aO << 3
	dW = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dW
	ex = *(*float64)(unsafe.Add(a, uint32(aN+aP+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ex
ac:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Y
	bb = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bb
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bb
	Fn9870(m, b+976, b+112, b+96, b+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d2
	aQ = 0
	ey = *(*float64)(unsafe.Add(a, uint32(l1)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d3 == 7 {
		goto ad
	}
	z = aQ
ae:
	if z == 0 {
		A = aQ
		goto af
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = cd
af:
	if A == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3520392+A<<2&28)))
	if int32(uint32(L)>>16) != A {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aR = c + ce
	aS = L & 65535
	aT = aS << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d4
	ez = *(*float64)(unsafe.Add(a, uint32(aR+aT+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ez
q:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	be = 4682225186907357184
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	Fn9876(m, b+976, b+48, b+32, b+16, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	goto h
H:
	if aY == 0 {
		goto c
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	bA = Fn10003(m, b+688)
	a = m.M
	if bA != 0 {
		goto b
	}
	goto c
K:
	k = base.I32_trunc_sat_f64_u(ek)
	goto L
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cM
	Fn9162(m, b+976, b+672, 264544, 3519672)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto N
O:
	if a1 == 0 {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cQ
	bF = Fn10003(m, b+608)
	a = m.M
	if bF == 0 {
		goto b
	}
	goto P
k:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cW
	as = 0
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cX == 7 {
		goto ag
	}
	n = as
ah:
	if n == 0 {
		o = as
		goto ai
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bI
ai:
	if o == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+3519744+o<<2&28)))
	if int32(uint32(F)>>16) != o {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	at = c + bJ
	au = F & 65535
	av = au << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cY
	en = *(*float64)(unsafe.Add(a, uint32(at+av+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = en
aj:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Q
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c4
	Fn9870(m, b+1008, b+528, b+512, b+496)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if bM == 0 {
		goto ak
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	Fn9166(m, b+976, b+480, 156064, b+464, 3519816, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = da
	aw = 0
	eo = *(*float64)(unsafe.Add(a, uint32(l1)))
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if db == 7 {
		goto al
	}
	p = aw
am:
	if p == 0 {
		q = aw
		goto an
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bO
an:
	if q == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3519888+q<<2&28)))
	if int32(uint32(G)>>16) != q {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ax = c + bP
	ay = G & 65535
	az = ay << 3
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dc
	ep = *(*float64)(unsafe.Add(a, uint32(ax+az+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ep
ao:
	S = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = S
	a5 = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	Fn9870(m, b+976, b+432, b+416, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = di
	aA = 0
	eq = *(*float64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dj == 7 {
		goto ap
	}
	r = aA
aq:
	if r == 0 {
		s = aA
		goto ar
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bS
ar:
	if s == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3519960+s<<2&28)))
	if int32(uint32(H)>>16) != s {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aB = c + bT
	aC = H & 65535
	aD = aC << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dk
	er = *(*float64)(unsafe.Add(a, uint32(aB+aD+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = er
as:
	U = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a7
	a8 = 4682136676221321216
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	Fn9876(m, b+976, b+368, b+352, b+336, b+320)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto h
Q:
	if a4 == 0 {
		goto l
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	bH = Fn10003(m, b+560)
	a = m.M
	if bH == 0 {
		goto l
	}
	goto k
ag:
	n = base.I32_trunc_sat_f64_u(em)
	goto ah
r:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c0
	Fn9162(m, b+976, b+544, 269176, 3519744)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto aj
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	p = base.I32_trunc_sat_f64_u(eo)
	goto am
s:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	Fn9162(m, b+976, b+448, 268080, 3519888)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ao
ap:
	r = base.I32_trunc_sat_f64_u(eq)
	goto aq
t:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dm
	Fn9162(m, b+976, b+384, 245008, 3519960)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto as
R:
	t = base.I32_trunc_sat_f64_u(es)
	goto S
m:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dy
	Fn9162(m, b+976, b+304, 269176, 3520032)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto U
V:
	v = base.I32_trunc_sat_f64_u(eu)
	goto W
n:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dM
	Fn9162(m, b+976, b+208, 306640, 3520176)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto Y
Z:
	x = base.I32_trunc_sat_f64_u(ew)
	goto aa
o:
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dY
	Fn9162(m, b+976, b+128, 268080, 3520320)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ac
ad:
	z = base.I32_trunc_sat_f64_u(ey)
	goto ae
p:
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
	Fn9162(m, b+976, b+64, 245008, 3520392)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn2898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bc, b, bd, be, J, d, f, bf, g, x, bg, K, L, N, bh, bi int32
	var bj, bk, bl, bm, O, h, bn, i, y, bo, P, Q, R, bp, bq, br int32
	var S, bs, T, j, bt, k, z, bu, U, V, W, bv, X, bw, Y, l int32
	var bx, n, A, by, Z, aa, ab, bz, bA, bB, bC, bD, bE, bF, bG, ac int32
	var o, bH, p, B, bI, ad, ae, af, bJ, bK, bL, bM, bN, ag, e, ah int32
	var bO, bP, bQ, bR, bS, bT, bU, ai, q, bV, r, C, bW, aj, ak, al int32
	var bX, bY, am, s, bZ, t, D, b0, an, ao, ap, b1, aq, u, b2, v int32
	var E, b3, ar, as, at, b4, b5, b6, b7, b8, b9 int32
	var c, ca, cb, cc, cd, F, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, au, cu, cv, av, cw, cx, cy, cz, cA, cB int64
	var aw, ax, ay, az, cC, cD, aA, aB, cE, cF, cG, cH, aC, aD, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, aE, aF, aG, cQ, cR, cS, cT, cU, cV, cW int64
	var aH, aI, aJ, aK, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, aL, aM int64
	var c7, c8, aN, c9, da, G, db, dc, dd, de, df, dg, dh, di, dj, dk int64
	var dl, dm, aO, aP, dn, do, dp, dq, dr, ds, aQ, w, aR, aS, aT, aU int64
	var aV, dt, du, dv, dw, aW, aX, dx, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, aY, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, d0, d1, H, I, aZ, a0, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, a1, a2, ec, ed, ee, ef, eg, eh, a3, a4, a5 int64
	var a6, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, a7, a8, ez, eA, eB, eC, eD, a9, ba float64
	var bb, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ float64
	bc = m.G0
	b = bc - 3504
	m.G0 = b
	if 33030144 <= uint32(b+1456) {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+1456)) < 131073 {
		goto e
	}
	Fn8678(m, b+1456)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	es = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto q
	}
	f = J
r:
	if f == 0 {
		g = J
		goto s
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = bf
s:
	if g == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != g {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	K = d + bg
	L = x & 65535
	N = L << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cb
	et = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = et
t:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = F
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ce
	if F == 0 {
		goto g
	}
	if F != 7 {
		goto u
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(eu) == 0 {
		goto g
	}
u:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cg
	Fn10157(m, b+1424, b+960, 128016, 3337368)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ci
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	Fn10157(m, b+1392, b+944, 262944, 3337440)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cn
	Fn10157(m, b+1360, b+928, 128040, 3337512)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	Fn10157(m, b+1328, b+912, 3152, 3337584)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ct
	if cj != 1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_add(ev, float64(1))
w:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cx
	O = 0
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cy == 7 {
		goto x
	}
	h = O
y:
	if h == 0 {
		i = O
		goto z
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = bn
z:
	if i == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != i {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	P = d + bo
	Q = y & 65535
	R = Q << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cz
	ex = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ex
A:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = az
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	Fn5576(m, b+1152, l1, b+848, b+832)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aB
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	Fn9870(m, b+1296, b+816, b+800, b+784)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	S = base.I32_trunc_sat_f64_u(ey)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1352)))
	if aC != 7 {
		goto b
	}
	if S != 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aD+-1) {
		goto B
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto c
	}
b:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	aM = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aM
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	Fn9906(m, b+1200, b+592, b+576)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aN+-1) {
		goto C
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto d
	}
D:
	bb = float64(-1)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = bb
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = G
	db = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if dc != G {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_add(eE, eF)
G:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = di
	ac = 0
	eG = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto H
	}
	o = ac
I:
	if o == 0 {
		p = ac
		goto J
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bH
J:
	if p == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[31])))
	if int32(uint32(B)>>16) != p {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	ad = d + bI
	ae = B & 65535
	af = ae << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dk
	eH = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eH
K:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aO
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dq
	Fn9874(m, b+1152, b+496, b+480, b+464)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ds
	aQ = 4688760134267043840
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aQ
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = w
	aR = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = w
	Fn9329(m, b+1152, b+448, b+432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aT
	aU = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	Fn9898(m, b+1152, b+416, b+400, b+384)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dw
	if aC != 7 {
		goto j
	}
	if S != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = 0
L:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dE
	ag = 2
	Fn9120(m, b+1248, ag)
	a = m.M
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	e = d + base.I32_trunc_sat_f64_u(eI)
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eJ
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dF)
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = eK
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(dG)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if ah != 0 {
		goto M
	}
	bO = Fn10115(m, 292016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bO)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dJ
	Fn9394(m, b+1152, b+320, 2219712, b+304)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if bQ == 0 {
		goto O
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	Fn9166(m, b+1152, b+288, 3152, b+272, 3338088, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dP
	bS = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if bS == 0 {
		goto P
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dT
	Fn9166(m, b+1440, b+256, 151160, b+240, 3338160, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dV
	Fn9907(m, b+1152, b+224)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dX
	ai = 0
	eL = *(*float64)(unsafe.Add(a, uint32(l2)))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dY == 7 {
		goto Q
	}
	q = ai
R:
	if q == 0 {
		r = ai
		goto S
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bV
S:
	if r == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[33])))
	if int32(uint32(C)>>16) != r {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	aj = d + bW
	ak = C & 65535
	al = ak << 3
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dZ
	eM = *(*float64)(unsafe.Add(a, uint32(aj+al+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eM
T:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = I
	aZ = 4682104790384115712
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	Fn9876(m, l0, b+192, b+176, b+160, b+144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d7
	am = 0
	eN = *(*float64)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d8 == 7 {
		goto U
	}
	s = am
V:
	if s == 0 {
		t = am
		goto W
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = bZ
W:
	if t == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[34])))
	if int32(uint32(D)>>16) != t {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	an = d + b0
	ao = D & 65535
	ap = ao << 3
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d9
	eO = *(*float64)(unsafe.Add(a, uint32(an+ap+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eO
X:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a1
	ec = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ed
	aq = 0
	eP = *(*float64)(unsafe.Add(a, uint32(l2)))
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ee == 7 {
		goto Y
	}
	u = aq
Z:
	if u == 0 {
		v = aq
		goto aa
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = b2
aa:
	if v == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[35])))
	if int32(uint32(E)>>16) != v {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	ar = d + b3
	as = E & 65535
	at = as << 3
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ef
	eQ = *(*float64)(unsafe.Add(a, uint32(ar+at+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eQ
n:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	Fn10157(m, b+1152, b+96, 245768, 3338448)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a5
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ej
	Fn5576(m, b+1264, l1, b+80, b+64)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ep
	Fn9876(m, b+1152, b+48, b+32, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		m.G0 = b + 3504
		return
	}
a:
	return
q:
	f = base.I32_trunc_sat_f64_u(es)
	goto r
f:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cd
	Fn9162(m, b+1152, b+976, 245536, 3337296)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto t
g:
	Fn10017(m, 42, 96968)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cv
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = au
	Fn9558(m, b+1312, b+896, b+880)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto w
x:
	h = base.I32_trunc_sat_f64_u(ew)
	goto y
h:
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cB
	Fn9162(m, b+1152, b+864, 269176, 3337656)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto A
c:
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cL
	T = 0
	ez = *(*float64)(unsafe.Add(a, uint32(l2)))
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cM == 7 {
		goto ab
	}
	j = T
ac:
	if j == 0 {
		k = T
		goto ad
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = bt
ad:
	if k == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[36])))
	if int32(uint32(z)>>16) != k {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	U = d + bu
	V = z & 65535
	W = V << 3
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cN
	eA = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eA
ae:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	X = d + l1
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(X)+144)))
	eB = *(*float64)(unsafe.Add(a, uint32(X)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aG
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	Fn10157(m, b+1280, b+736, 235616, 3337800)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cS
	Y = 0
	eC = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto af
	}
	l = Y
ag:
	if l == 0 {
		n = Y
		goto ah
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = bx
ah:
	if n == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[37])))
	if int32(uint32(A)>>16) != n {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	Z = d + by
	aa = A & 65535
	ab = aa << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cU
	eD = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = eD
ai:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	Fn10157(m, b+1232, b+704, 263248, 3337944)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aJ
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aJ
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cY
	Fn5576(m, b+1216, l1, b+688, b+672)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c1
	Fn9876(m, b+1152, b+656, b+640, b+624, b+608)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
B:
	if aD == 0 {
		goto c
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cJ
	bs = Fn10003(m, b+768)
	a = m.M
	if bs != 0 {
		goto b
	}
	goto c
ab:
	j = base.I32_trunc_sat_f64_u(ez)
	goto ac
o:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cP
	Fn9162(m, b+1152, b+752, 245448, 3337728)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto ae
af:
	l = base.I32_trunc_sat_f64_u(eC)
	goto ag
p:
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cW
	Fn9162(m, b+1152, b+720, 245536, 3337872)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ai
d:
	bb = float64(-2)
	goto E
C:
	if aN == 0 {
		goto d
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = da
	bE = Fn10003(m, b+560)
	a = m.M
	if bE != 0 {
		goto D
	}
	goto d
F:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dg
	Fn9558(m, b+1168, b+544, b+528)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto G
H:
	o = base.I32_trunc_sat_f64_u(eG)
	goto I
i:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dm
	Fn9162(m, b+1152, b+512, 45304, 3338016)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto K
j:
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aX
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dA
	Fn9874(m, b+1152, b+368, b+352, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dC
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ah)
	goto N
P:
	Fn10017(m, 42, 96824)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 96824)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	q = base.I32_trunc_sat_f64_u(eL)
	goto R
k:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d1
	Fn9162(m, b+1152, b+208, 245008, 3338232)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto T
U:
	s = base.I32_trunc_sat_f64_u(eN)
	goto V
l:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eb
	Fn9162(m, b+1152, b+128, 245744, 3338304)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto X
Y:
	u = base.I32_trunc_sat_f64_u(eP)
	goto Z
m:
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	Fn9162(m, b+1152, b+112, 245536, 3338376)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a0, b, a1, a2, r, a3, ac, a4, a5, a6, a7, a8, s, a9, ad, ba int32
	var bb, bc, bd, be, bf, bg, t, bh, ae, bi, u, bj, af, bk, bl, bm int32
	var bn, bo, bp, bq, e, ag, o, v, br, d, ah, bs, bt, bu, bv, bw int32
	var bx, by, w, bz, ai, x, bA, aj, bB, bC, y, bD, ak, bE, bF, z int32
	var bG, al, bH, bI, bJ, A, bK, am, bL, bM, bN, bO, bP, bQ, an, B int32
	var bR, C, V, bS, ao, ap, aq, bT, D, bU, ar, bV, bW, bX, bY, E int32
	var bZ, as, b0, b1, b2, b3, b4, b5, b6, F, G, at, b7, b8, b9, ca int32
	var cb, cc, cd int32
	var c, H, ce, cf, cg, ch, ci, cj, ck, p, au, cl, cm, cn, co, cp int64
	var cq, cr, cs, av, aw, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, I, cF, cG, cH, q, ax, cI, cJ, cK, cL, cM, cN, cO, cP, ay int64
	var az, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aA int64
	var c4, c5, c6, c7, c8, aB, c9, da, db, dc, dd, de, df, dg, dh, di int64
	var aC, aD, dj, dk, i, W, j, aE, dl, dm, dn, do, aF, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, aG, dz, dA, dB, dC, aH, k, aI, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, X, aJ, Y, J, aK, dX, dY, dZ, d0, d1, d2, d3, aL int64
	var K, L, N, d4, aM, d5, d6, d7, d8, aN, aO, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, aP, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, Z, aQ, eM, eN, eO, eP, eQ, eR int64
	var aR, aS, aT, eS, O, eT, eU, eV, aU, aV, aW, P, eW, eX, eY, eZ float64
	var e0, aX, aY, f, g, l, e1, e2, e3, e4, e5, e6, aa, h, Q, ab float64
	var R, S, T, e7, U, n, aZ, e8 float64
	a0 = m.G0
	b = a0 - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+1152)) < 131073 {
		goto k
	}
	Fn8678(m, b+1152)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	c = 0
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
	aR = *(*float64)(unsafe.Add(a, uint32(l5)))
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if H&-129 != 67 {
		goto G
	}
	r = -32
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	if a3 != base.I32_trunc_sat_f64_u(aR) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39]))) = 0
I:
	ac = r + 4
	if ac != 0 {
		r = ac
		goto H
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = H
	if 1 < uint64(H+-1) {
		goto J
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto b
	}
l:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ck
	p = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = p
	O = *(*float64)(unsafe.Add(a, uint32(l5)))
	if p&-129 != 67 {
		goto K
	}
	s = -32
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if a9 != base.I32_trunc_sat_f64_u(O) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39]))) = 0
M:
	ad = s + 4
	if ad != 0 {
		s = ad
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
N:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = co
	ba = Fn10149(m, b+920, b+904)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != -1 {
		goto m
	}
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	eT = *(*float64)(unsafe.Add(a, uint32(l3)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+base.I32_trunc_sat_f64_u(eT))))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(be)
Q:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if aw&4294967167 != 67 {
		goto R
	}
	if av&4294967167 != 67 {
		goto c
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	Fn10122(m, b+1104, b+840, b+824)
	a = m.M
n:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l5))) = cE
m:
	aU = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if I&-129 != 67 {
		goto S
	}
	t = -32
T:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	if bh != base.I32_trunc_sat_f64_u(aU) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))) = 0
U:
	ae = t + 4
	if ae != 0 {
		t = ae
		goto T
	}
S:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = I
	if 1 < uint64(I+-1) {
		goto V
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) != 1 {
		goto d
	}
o:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l4))) = cH
	q = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = q
	P = *(*float64)(unsafe.Add(a, uint32(l4)))
	if q&-129 != 67 {
		goto W
	}
	u = -32
X:
	bj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	if bj != base.I32_trunc_sat_f64_u(P) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))) = 0
Y:
	af = u + 4
	if af != 0 {
		u = af
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
Z:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cL
	bk = Fn10149(m, b+792, b+776)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto p
	}
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(eW))))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(bo)
ac:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if az&4294967167 != 67 {
		goto ad
	}
	if ay&4294967167 != 67 {
		goto e
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cT
	Fn10122(m, b+3216, b+712, b+696)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cV
q:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l4))) = c3
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(l1)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = e + l1
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	eZ = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aA
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c4
	o = b + 992
	v = b + 680
	br = m.G0
	d = br - 48
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ah == 6 {
		goto ae
	}
	if ah != 33 {
		goto af
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c6
	Fn8721(m, d+32, d+16)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = c8
	Fn8779(m, o, d)
	a = m.M
r:
	m.G0 = d + 48
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aB+-1) {
		goto ag
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto s
	}
t:
	Fn10017(m, 42, 243456)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	eS = *(*float64)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+base.I32_trunc_sat_f64_u(eS))))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(a7)
ai:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cj
	goto l
J:
	if H == 0 {
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cf
	a4 = Fn10003(m, b+952)
	a = m.M
	if a4 != 0 {
		goto l
	}
	goto b
ah:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ch
	Fn9872(m, b+1120, b+936)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto ai
K:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = p
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = au
	if p != au {
		goto N
	}
	if base.F64_lt(O, float64(0)) == 0 {
		goto m
	}
	goto O
P:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	Fn9872(m, b+3216, b+888)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cs
	goto Q
c:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cA
	Fn9559(m, b+3216, b+872, b+856)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	goto n
R:
	if aw != 1 {
		goto c
	}
	if av != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(eU, eV)
	goto n
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 0
	goto o
V:
	if I == 0 {
		goto d
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cG
	bi = Fn10003(m, b+808)
	a = m.M
	if bi != 0 {
		goto o
	}
	goto d
W:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = q
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ax
	if q != ax {
		goto Z
	}
	if base.F64_lt(P, float64(0)) == 0 {
		goto p
	}
	goto aa
ab:
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cN
	Fn9872(m, b+3216, b+760)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cP
	goto ac
e:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cZ
	Fn9559(m, b+3216, b+744, b+728)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c1
	goto q
ad:
	if az != 1 {
		goto e
	}
	if ay != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_add(eX, eY)
	goto q
ae:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	e0 = *(*float64)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+base.I32_trunc_sat_f64_u(e0))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(bu)>>4) & 1)
	goto r
af:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto r
s:
	Fn9120(m, b+3216, 2)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = de
	Fn10157(m, b+1072, b+648, 376, 4361640)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = di
	Fn9306(m, b+3216, b+632, b+616)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = -2251799813685248
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aD
	Fn9895(m, b+1088, b+600, b+584, b+568, 0, b+984)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	i = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	W = i & -129
	if W != 67 {
		goto aj
	}
	w = -32
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	if bz != base.I32_trunc_sat_f64_u(f) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39]))) = 0
al:
	ai = w + 4
	if ai != 0 {
		w = ai
		goto ak
	}
aj:
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aE = j & -129
	if aE != 67 {
		goto am
	}
	x = -32
an:
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	if bA != base.I32_trunc_sat_f64_u(g) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39]))) = 0
ao:
	aj = x + 4
	if aj != 0 {
		x = aj
		goto an
	}
am:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = i
	if i != 1 {
		goto u
	}
	if j != 1 {
		goto u
	}
	if base.F64_lt(f, g) == 0 {
		goto v
	}
f:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bH == 0 {
		goto ap
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dw
	Fn10004(m, l0, b+24, b+8)
	a = m.M
g:
	m.G0 = b + 3232
	return
ag:
	if aB == 0 {
		goto t
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = da
	bv = Fn10003(m, b+664)
	a = m.M
	if bv == 0 {
		goto t
	}
	goto s
h:
	if W != 67 {
		goto aq
	}
	A = -32
ar:
	bK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	if bK != base.I32_trunc_sat_f64_u(f) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39]))) = 0
as:
	am = A + 4
	if am != 0 {
		A = am
		goto ar
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = f
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aI != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	e1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(e1))))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(bL)
au:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if dH != 1 {
		goto w
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if dI != 1 {
		goto w
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(e2, e3) != 0 {
		goto x
	}
y:
	an = 0
	e5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dT == 7 {
		goto av
	}
	B = an
aw:
	if B == 0 {
		C = an
		goto ax
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(e+B)+6)))
	C = bR
ax:
	if C == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+C<<2&28)+uint32(_consts[40])))
	if int32(uint32(V)>>16) != C {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e+B)+12))
	ao = e + bS
	ap = V & 65535
	aq = ap << 3
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = dU
	e6 = *(*float64)(unsafe.Add(a, uint32(ao+aq+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = e6
ay:
	X = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = X
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = X
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	Y = X & 4294967295
	if Y != 7 {
		goto az
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		S = float64(0)
		L = Y
		T = aa
		goto i
	}
az:
	h = float64(0)
	J = Y
	Q = aa
A:
	if k&-129 != 67 {
		goto aA
	}
	D = -32
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	if bU != base.I32_trunc_sat_f64_u(l) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39]))) = 0
aC:
	ar = D + 4
	if ar != 0 {
		D = ar
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = l
aD:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	bV = Fn10149(m, b+376, b+360)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != -1 {
		S = h
		L = J
		T = Q
		goto i
	}
aE:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d2
	Fn10157(m, b+1136, b+344, 5336, 4361784)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d3
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aL
	ab = base.F64_add(h, float64(1))
	R = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	K = aL & 4294967295
	if K != 7 {
		h = ab
		J = K
		Q = R
		goto A
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		h = ab
		J = K
		Q = R
		goto A
	}
	S = ab
	L = K
	T = R
i:
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	U = *(*float64)(unsafe.Add(a, uint32(l5)))
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1096)))
	if base.I32_wrap_i64(L) != 7 {
		goto aF
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto j
	}
aF:
	n = S
B:
	if N&-129 != 67 {
		goto aG
	}
	E = -32
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	if bZ != base.I32_trunc_sat_f64_u(U) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39]))) = 0
aI:
	as = E + 4
	if as != 0 {
		E = as
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = U
aJ:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d8
	b0 = Fn10149(m, b+328, b+312)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != -1 {
		goto j
	}
aK:
	if d4 != 72 {
		goto aL
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(e7))+12))
	if b2 == 0 {
		goto aM
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	Fn10157(m, b+3216, b+216, 111680, 4361928)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ec
	Fn10157(m, b+1040, b+200, 3152, 4362000)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ei
	Fn9870(m, b+3216, b+184, b+168, b+152)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ek
aN:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ex
aO:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eL
	Fn10157(m, b+3216, b+72, 5336, 4361856)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	aZ = base.F64_add(n, float64(1))
	if base.I32_wrap_i64(Z) != 7 {
		n = aZ
		goto B
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(e8) != 0 {
		n = aZ
		goto B
	}
j:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc == 0 {
		goto aP
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eP
	Fn10004(m, l0, b+56, b+40)
	a = m.M
	goto g
C:
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	k = aH
	l = float64(0)
	goto h
D:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	bI = Fn10149(m, b+488, b+472)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != -1 {
		k = j
		l = g
		goto h
	}
	goto C
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = j
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aG
	if j != aG {
		goto D
	}
	if base.F64_lt(g, float64(0)) == 0 {
		k = 1
		l = g
		goto h
	}
	goto C
E:
	if aE != 67 {
		goto aQ
	}
	z = -32
aR:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	if bG != base.I32_trunc_sat_f64_u(g) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39]))) = 0
aS:
	al = z + 4
	if al != 0 {
		z = al
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	goto D
F:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ds
	bE = Fn10149(m, b+520, b+504)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == -1 {
		goto f
	}
	goto E
v:
	if base.F64_lt(f, float64(0)) == 0 {
		goto E
	}
	goto f
u:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = do
	bB = Fn10149(m, b+552, b+536)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == -1 {
		goto f
	}
	if W != 67 {
		goto aT
	}
	y = -32
aU:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	if bD != base.I32_trunc_sat_f64_u(f) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))) = 0
aV:
	ak = y + 4
	if ak != 0 {
		y = ak
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	goto F
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = i
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aF
	if i != aF {
		goto F
	}
	goto v
ap:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	goto g
at:
	dD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	Fn9872(m, b+3216, b+456)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dG
	goto au
x:
	if aI != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 1
	e4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bP = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(e4))))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bP)
aX:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l5))) = dS
	goto y
w:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dM
	bN = Fn10149(m, b+440, b+424)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 1 {
		goto y
	}
	goto x
aW:
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dO
	Fn9872(m, b+3216, b+408)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dQ
	goto aX
av:
	B = base.I32_trunc_sat_f64_u(e5)
	goto aw
z:
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dW
	Fn9162(m, b+3216, b+392, 487888, 4361712)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ay
aA:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = l
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = k
	if k != aK {
		goto aD
	}
	if base.F64_lt(h, l) == 0 {
		S = h
		L = J
		T = Q
		goto i
	}
	goto aE
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = U
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = N
	if N != aM {
		goto aJ
	}
	if base.F64_lt(n, U) == 0 {
		goto j
	}
	goto aK
aL:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ez
	Fn10157(m, b+1024, b+296, 111680, 6245880)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eB
	Fn10157(m, b+1008, b+280, 3152, 6245952)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	Fn9870(m, b+3216, b+264, b+248, b+232)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eJ
	goto aO
aM:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = em
	Fn10157(m, b+3216, b+136, 3152, 4362072)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eo
	F = Fn10049(m, bY, 72)
	a = m.M
	G = e + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eq
	Fn10109(m, F, at, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = base.F64_convert_i32_u(F)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	er = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	Fn9301(m, b+3216, b+104, b+88)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ev
	goto aN
aP:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto g
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bB, b, bC, bD, bE, bF, bG, W, f, h, bH, i, H, bI, X, Y int32
	var Z, bJ, aa, bK, ab, j, bL, k, I, bM, ac, ad, ae, bN, bO, bP int32
	var l, bQ, bR, af, bS, bT, bU, bV, bW, ag, e, n, bX, o, J, bY int32
	var ah, ai, aj, bZ, b0, ak, p, b1, q, K, b2, al, am, an, b3, ao int32
	var r, b4, s, L, b5, ap, aq, ar, b6, b7, b8, b9, ca, as, d, t int32
	var cb, u, N, cc, at, au, av, cd, ce, cf, aw, v, cg, w, O, ch int32
	var ax, ay, az, ci, aA, cj, aB, x, ck, y, P, cl, aC, aD, aE, cm int32
	var cn, co, aF, z, cp, A, Q, cq, aG, aH, aI, cr, cs, ct, aJ, B int32
	var cu, C, R, cv, aK, aL, aM, cw, cx, aN, g, D, cy, E, S, cz int32
	var aO, aP, aQ, cA, aR, F, cB, G, T, cC, aS, aT, aU, cD, cE int32
	var c, aV, aW, cF, cG, aX, cH, cI, aY, cJ, cK, cL, cM, cN, cO, cP int64
	var cQ, aZ, cR, cS, cT, cU, cV, a0, a1, cW, cX, cY, cZ, a2, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, a3, a4, dd, de, a5 int64
	var df, dg, dh, di, dj, dk, a6, a7, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, U, V, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	var dH, dI, a8, a9, dJ, dK, ba, dL, dM, dN, dO, dP, dQ, dR, dS, bb int64
	var bc, bd, be, dT, dU, bf, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var bg, d5, d6, d7, d8, d9, bh, bi, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, bj, bk, em, en, eo, ep, eq, er, es, et, bl, bm int64
	var bn, bo, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var bp, bq, eI, eJ, eK, eL, eM, eN, eO, eP int64
	var br, bs, bt, bu, eQ, eR, eS, eT, eU, eV, bv, bw, eW, eX, eY, eZ float64
	var e0, e1, bx, by, e2, e3, bz, bA, e4, e5, e6, e7, e8, e9, fa, fb float64
	var fc, fd, fe, ff, fg float64
	bB = m.G0
	b = bB - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bC-(b+1344)) < 131073 {
		goto e
	}
	Fn8678(m, b+1344)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aV
	aW = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aW
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	Fn9906(m, b+1152, b+992, b+976)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aX+-1) {
		goto A
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto f
	}
g:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	a4 = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	dd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	Fn9906(m, b+1088, b+720, b+704)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(a5+-1) {
		goto B
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto h
	}
i:
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a8
	a9 = 4625478292286210048
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a9
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	Fn9906(m, b+1056, b+496, b+480)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ba+-1) {
		goto C
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto j
	}
k:
	aN = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ey == 7 {
		goto D
	}
	D = aN
E:
	if D == 0 {
		E = aN
		goto F
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(g+D)+6)))
	E = cy
F:
	if E == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+E<<2&28)+uint32(_consts[41])))
	if int32(uint32(S)>>16) != E {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g+D)+12))
	aO = g + cz
	aP = S & 65535
	aQ = aP << 3
	ez = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ez
	fe = *(*float64)(unsafe.Add(a, uint32(aO+aQ+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fe
G:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eD
	aR = 0
	ff = *(*float64)(unsafe.Add(a, uint32(l2)))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eE == 7 {
		goto H
	}
	F = aR
I:
	if F == 0 {
		G = aR
		goto J
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(g+F)+6)))
	G = cB
J:
	if G == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(g+G<<2&28)+uint32(_consts[42])))
	if int32(uint32(T)>>16) != G {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+F)+12))
	aS = g + cC
	aT = T & 65535
	aU = aT << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eF
	fg = *(*float64)(unsafe.Add(a, uint32(aS+aU+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fg
n:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
b:
	m.G0 = b + 3392
	return
a:
	return
f:
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aY+-1) {
		goto K
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l4)))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto c
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	if aX == 0 {
		goto g
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
	bF = Fn10003(m, b+960)
	a = m.M
	if bF == 0 {
		goto g
	}
	goto f
c:
	W = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	eQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL == 7 {
		goto L
	}
	h = W
M:
	if h == 0 {
		i = W
		goto N
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	i = bH
N:
	if i == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(f+i<<2&28)+uint32(_consts[43])))
	if int32(uint32(H)>>16) != i {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	X = f + bI
	Y = H & 65535
	Z = Y << 3
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cM
	eR = *(*float64)(unsafe.Add(a, uint32(X+Z+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eR
O:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cQ
	aa = f + l1
	eS = *(*float64)(unsafe.Add(a, uint32(aa)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = eS
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aZ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cR
	Fn10157(m, b+1280, b+912, 237816, 3357312)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ab = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cS == 7 {
		goto P
	}
	j = ab
Q:
	if j == 0 {
		k = ab
		goto R
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(f+j)+6)))
	k = bL
R:
	if k == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[44])))
	if int32(uint32(I)>>16) != k {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	ac = f + bM
	ad = I & 65535
	ae = ad << 3
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cT
	eU = *(*float64)(unsafe.Add(a, uint32(ac+ae+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eU
S:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a0
	Fn10157(m, b+1232, b+880, 263688, 3357456)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	Fn9881(m, b+1216, b+864, b+848)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn9120(m, b+1200, 2)
	a = m.M
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	l = f + base.I32_trunc_sat_f64_u(eV)
	bQ = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bQ)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4676504427908038656
	bR = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bR)
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	if af != 0 {
		goto T
	}
	bS = Fn10115(m, 292328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bS)
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c2
	Fn9394(m, b+1120, b+832, 2219928, b+816)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
U:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c5
	db = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dc
	Fn9933(m, b+1120, b+800, b+784, b+768, b+752, b+736)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto o
K:
	if aY == 0 {
		goto c
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cK
	bG = Fn10003(m, b+944)
	a = m.M
	if bG != 0 {
		goto o
	}
	goto c
L:
	h = base.I32_trunc_sat_f64_u(eQ)
	goto M
p:
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cO
	Fn9162(m, b+1120, b+928, 245448, 3357240)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto O
P:
	j = base.I32_trunc_sat_f64_u(eT)
	goto Q
q:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cV
	Fn9162(m, b+1120, b+896, 245536, 3357384)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(af)
	goto U
h:
	ag = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dh == 7 {
		goto V
	}
	n = ag
W:
	if n == 0 {
		o = ag
		goto X
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(e+n)+6)))
	o = bX
X:
	if o == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+o<<2&28)+uint32(_consts[46])))
	if int32(uint32(J)>>16) != o {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e+n)+12))
	ah = e + bY
	ai = J & 65535
	aj = ai << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = di
	eX = *(*float64)(unsafe.Add(a, uint32(ah+aj+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eX
Y:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a6
	Fn10157(m, b+1312, b+656, 262944, 3357600)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dm
	ak = 0
	eY = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto Z
	}
	p = ak
aa:
	if p == 0 {
		q = ak
		goto ab
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(e+p)+6)))
	q = b1
ab:
	if q == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[47])))
	if int32(uint32(K)>>16) != q {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	al = e + b2
	am = K & 65535
	an = am << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = do
	eZ = *(*float64)(unsafe.Add(a, uint32(al+an+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = eZ
ac:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ds
	ao = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto ad
	}
	r = ao
ae:
	if r == 0 {
		s = ao
		goto af
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = b4
af:
	if s == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[48])))
	if int32(uint32(L)>>16) != s {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	ap = e + b5
	aq = L & 65535
	ar = aq << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = du
	e1 = *(*float64)(unsafe.Add(a, uint32(ap+ar+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e1
ag:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dA
	Fn9870(m, b+1264, b+608, b+592, b+576)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dD
	Fn9876(m, l0, b+560, b+544, b+528, b+512)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
B:
	if a5 == 0 {
		goto i
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dg
	bW = Fn10003(m, b+688)
	a = m.M
	if bW == 0 {
		goto i
	}
	goto h
V:
	n = base.I32_trunc_sat_f64_u(eW)
	goto W
r:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dk
	Fn9162(m, b+1120, b+672, 245536, 3357528)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto Y
Z:
	p = base.I32_trunc_sat_f64_u(eY)
	goto aa
s:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dq
	Fn9162(m, b+1120, b+640, 279984, 3357672)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto ac
ad:
	r = base.I32_trunc_sat_f64_u(e0)
	goto ae
t:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dw
	Fn9162(m, b+1120, b+624, 269552, 3357744)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto ag
j:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dO
	as = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dP == 7 {
		goto ah
	}
	t = as
ai:
	if t == 0 {
		u = as
		goto aj
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = cb
aj:
	if u == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[49])))
	if int32(uint32(N)>>16) != u {
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	at = d + cc
	au = N & 65535
	av = au << 3
	dQ = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dQ
	e3 = *(*float64)(unsafe.Add(a, uint32(at+av+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e3
ak:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bc
	bd = 4688766181580996608
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bd
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bb
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	Fn9870(m, b+1120, b+432, b+416, b+400)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bf+-1) {
		goto al
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l6)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto d
	}
v:
	aF = 0
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ei == 7 {
		goto am
	}
	z = aF
an:
	if z == 0 {
		A = aF
		goto ao
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	A = cp
ao:
	if A == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+A<<2&28)+uint32(_consts[50])))
	if int32(uint32(Q)>>16) != A {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	aG = d + cq
	aH = Q & 65535
	aI = aH << 3
	ej = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ej
	fa = *(*float64)(unsafe.Add(a, uint32(aG+aI+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fa
ap:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = en
	Fn9881(m, b+1168, b+224, b+208)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ep
	Fn9907(m, b+1120, b+192)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aJ = 0
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eq == 7 {
		goto aq
	}
	B = aJ
ar:
	if B == 0 {
		C = aJ
		goto as
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(d+B)+6)))
	C = cu
as:
	if C == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+C<<2&28)+uint32(_consts[51])))
	if int32(uint32(R)>>16) != C {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	aK = d + cv
	aL = R & 65535
	aM = aL << 3
	er = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = er
	fc = *(*float64)(unsafe.Add(a, uint32(aK+aM+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = fc
at:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bn
	bo = 4681446732674891776
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eu
	Fn9876(m, l0, b+160, b+144, b+128, b+112)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
C:
	if ba == 0 {
		goto k
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	ca = Fn10003(m, b+464)
	a = m.M
	if ca == 0 {
		goto k
	}
	goto j
ah:
	t = base.I32_trunc_sat_f64_u(e2)
	goto ai
u:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dS
	Fn9162(m, b+1120, b+448, 265360, 3357816)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ak
d:
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dY
	aw = 0
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dZ == 7 {
		goto au
	}
	v = aw
av:
	if v == 0 {
		w = aw
		goto aw
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = cg
aw:
	if w == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[52])))
	if int32(uint32(O)>>16) != w {
		goto y
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	ax = d + ch
	ay = O & 65535
	az = ay << 3
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d0
	e5 = *(*float64)(unsafe.Add(a, uint32(ax+az+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e5
ax:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d4
	aA = d + l1
	e6 = *(*float64)(unsafe.Add(a, uint32(aA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = e6
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d5
	Fn10157(m, b+1280, b+352, 237440, 3357960)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aB = 0
	e7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 7 {
		goto ay
	}
	x = aB
az:
	if x == 0 {
		y = aB
		goto aA
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d+x)+6)))
	y = ck
aA:
	if y == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+y<<2&28)+uint32(_consts[53])))
	if int32(uint32(P)>>16) != y {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	aC = d + cl
	aD = P & 65535
	aE = aD << 3
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d7
	e8 = *(*float64)(unsafe.Add(a, uint32(aC+aE+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = e8
aB:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	Fn10157(m, b+1232, b+320, 262944, 3358104)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ec
	Fn9876(m, b+1120, b+304, b+288, b+272, b+256)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto v
al:
	if bf == 0 {
		goto d
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dW
	cf = Fn10003(m, b+384)
	a = m.M
	if cf != 0 {
		goto v
	}
	goto d
au:
	v = base.I32_trunc_sat_f64_u(e4)
	goto av
y:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d2
	Fn9162(m, b+1120, b+368, 245448, 3357888)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto ax
ay:
	x = base.I32_trunc_sat_f64_u(e7)
	goto az
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d9
	Fn9162(m, b+1120, b+336, 245536, 3358032)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto aB
am:
	z = base.I32_trunc_sat_f64_u(e9)
	goto an
w:
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = el
	Fn9162(m, b+1120, b+240, 244960, 3358176)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto ap
aq:
	B = base.I32_trunc_sat_f64_u(fb)
	goto ar
x:
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = et
	Fn9162(m, b+1120, b+176, 245008, 3358248)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto at
D:
	D = base.I32_trunc_sat_f64_u(fd)
	goto E
l:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eB
	Fn9162(m, b+1120, b+96, 291856, 3358320)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto G
H:
	F = base.I32_trunc_sat_f64_u(ff)
	goto I
m:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eH
	Fn9162(m, b+1120, b+80, 279984, 3358392)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, bc, bd, be, bf, A, J, K, bg, bh, bi, bj, bk, bl, B int64
	var L, N, bm, bn, O, P, Q, f, R, S, bo, T, bp, bq, br, bs int64
	var bt, U, g, V, W, bu, bv, X, Y, Z, aa, bw, bx, by, bz, bA int64
	var bB, bC, bD, ab, ac, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, ad, ae, af, ag, ah, ai, aj, j, ak, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, al, am, an, k, ao, ap, aq, b3, b4 int64
	var b5, b6, b7, b8, ar, as, b9, ca, cb, cc, cd, ce, h, cf, cg, ch int64
	var ci, i, cj, ck, cl, cm, at, au, cn, co, cp, cq, cr, av, aw, cs int64
	var ax, ct, C, D, ay, az, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, aA, aB, aC, l, aD, aE, aF, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aG int64
	var cX, b, E, cY, cZ, aH, aI, aJ, c0, v, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, aK, p, d, aL, c9, aM, F, aN, da, db, aO, dc, dd, aP int32
	var G, de, df, dg, aQ, aR, dh, q, r, di, dj, dk, aS, dl, dm, dn int32
	var do, dp, aT, dq, dr, ds, dt, aU, du, dv, aV, dw, dx, dy, dz, dA int32
	var dB, dC, s, aW, w, H, aX, I, e, dD, aY, aZ, dE, dF, a0, dG int32
	var dH, dI, dJ, a1, a2, dK, dL, a3, dM, dN, a4, dO, dP, dQ, n, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, t, x, y, z, u, d2 int32
	var a5, d3, a6, a7, d4, d5 int32
	var d6, d7, a8, a9, d8, d9, ea, ba, bb float64
	_ = c2
	c = 0
	cX = m.G0
	b = cX - 1376
	m.G0 = b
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
	E = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if E != 0 {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= cY {
		goto t
	}
	A = -2251799813685248
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
n:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	Fn10157(m, b+1280, b+864, 139696, 4707168)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bh
	c4 = Fn10129(m, b+848, 97744, 12)
	a = m.M
	if c4 != 0 {
		goto v
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bj
	c5 = Fn10129(m, b+464, 104040, 13)
	a = m.M
	if c5 == 0 {
		goto w
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	Fn10157(m, b+1360, b+448, 130624, 4707672)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = B
	L = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = L
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = L
	if base.I32_wrap_i64(B) == 72 {
		goto x
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	Fn9115(m, b+1360, b+432)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = O
	Fn10116(m, b+416)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aK = c8
	p = base.I32_trunc_sat_f64_u(d6)
	d = 0
y:
	aL = aK
z:
	switch aL + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if c9 != 72 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aM + p
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if aN <= d {
		goto f
	}
	if uint32(aN) <= uint32(d) {
		goto D
	}
	da = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(d) < uint32(da) {
		goto E
	}
D:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Q
c:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bo
	if base.I32_wrap_i64(S) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(p)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	bp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	Fn9424(m, b+1360, b+320, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = br
F:
	q = b + 1184
	r = d + 1
g:
	X = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Fn10157(m, b+1360, b+304, 139696, 4707744)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	dj = Fn10129(m, b+288, 106168, 14)
	a = m.M
	if dj == 0 {
		goto G
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	Fn10157(m, b+1360, b+272, 594416, 4707816)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bz
	t = b + 1168
	x = p
	y = r
	z = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = z
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = cS
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = y
	cT = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = cU
	u = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if u == 0 {
		goto b
	}
	d2 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a5 == d2 {
		goto b
	}
	if uint32(u) < uint32(a5) {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[12]))
	a6 = int32(uint32(u) >> 5)
	a7 = d3 + a6&134217472 + a6&224
	cV = *(*int64)(unsafe.Add(a, uint32(a7)))
	cW = *(*int64)(unsafe.Add(a, uint32(a7)+16))
	if cV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(u)>>4)))%64))&(cW^-1) == 0 {
		goto b
	}
H:
	d4 = *(*int32)(unsafe.Add(a, _consts[13]))
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(u)>>9)))) = uint8(d5)
b:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 1376
	return
o:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	H = w + s
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aX = base.I32_trunc_sat_f64_u(ea)
	I = w + aX
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1256)))
	e = aW
I:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	aY = dD
J:
	switch aY + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if ce != 72 {
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ <= e {
		goto i
	}
	if uint32(aZ) <= uint32(e) {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(dE) <= uint32(e) {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(w+dF+e<<3)))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aw
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cs
	if base.I32_wrap_i64(aw) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(s)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ct
	Fn9424(m, b+1184, b+704, e)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
O:
	n = e + 1
l:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	Fn10157(m, b+1360, b+688, 139696, 4707312)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	dS = Fn10129(m, b+672, 102208, 10)
	a = m.M
	if dS == 0 {
		goto P
	}
	t = b + 1200
	x = s
	y = n
	z = 1
	goto h
v:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b8
	Fn10157(m, b+1264, b+832, 611128, 4707240)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b9
	if base.I32_wrap_i64(as) == 72 {
		goto Q
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cb
	Fn9115(m, b+1232, b+816)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	Fn10116(m, b+800)
	a = m.M
Q:
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	s = base.I32_trunc_sat_f64_u(d9)
	aW = 0
	goto o
w:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	Fn10157(m, b+1248, b+96, 139696, 4708104)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if bY&4294967167 != 67 {
		goto R
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b0
S:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = 4693599222379839488
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4681425292198150144
	Fn10143(m, b+1216, 3, b+880)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = k
	ao = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	Fn9118(m, b+1360, b+64, b+48, b+32, b+16)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	Fn10015(m, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bf
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	switch E + -1 {
	case 0, 1:
		s = aI
		aW = aJ
		goto o
	case 2, 3:
		aK = E
		p = aI
		d = aJ
		goto y
	default:
	}
	c0 = m.G0
	v = c0 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(v))) = 33554836
	c1 = *(*int32)(unsafe.Add(a, _consts[15]))
	c2 = Fn9991(m, c1, 33554854, v)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	o = *(*int64)(unsafe.Add(a, uint32(l1+cZ)+168))
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1360)) = o
		goto n
	}
	if o&4398046511104 == 0 {
		A = o
		goto u
	}
	aH = b + 1360
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	goto n
a:
	return
f:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if bT != 0 {
		goto T
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(d8) == 0 {
		goto b
	}
T:
	Fn10117(m)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	Fn9116(m, b+1360, b+336)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
p:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = aV
	aL = aV
	goto z
U:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	Fn10157(m, b+1136, b+208, 139696, 4708032)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if bM&4294967167 != 67 {
		goto V
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bO
W:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4693643821320241152
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4681425292198150144
	aU = b + 1360
	Fn10143(m, aU, 3, b+928)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ah
	ai = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aj
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	Fn9118(m, aU, b+176, b+160, b+144, b+128)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	Fn10015(m, b+112)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aT
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dq == aT {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	Fn10015(m, b+384)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	Fn10157(m, b+1360, b+256, 139696, 4707888)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	do = Fn10129(m, b+240, 596568, 6)
	a = m.M
	if do == 0 {
		goto U
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn10157(m, b+1360, b+224, 594416, 4707960)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bH
	t = b + 1152
	x = p
	y = r
	z = 4
	goto h
A:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aS
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dl == aS {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	Fn10015(m, b+400)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	Fn9207(m, b+1104, b+368)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	G = aP + base.I32_trunc_sat_f64_u(d7)
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(de) < 3 {
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if 2 < uint32(df) {
		goto Y
	}
X:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = U
d:
	W = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(W+-1) {
		goto Z
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto f
	}
	q = b + 1104
	r = d
	goto g
E:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	f = *(*int64)(unsafe.Add(a, uint32(aM+db+d<<3)))
	if f == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1368)) = R
		*(*int64)(unsafe.Add(a, uint32(b)+1360)) = R
		goto c
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f
		goto c
	}
	if f&4398046511104 != 0 {
		aO = b + 1360
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto c
Y:
	dg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aP+dg)+16))
	if g == 0 {
		V = 0
		*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
		*(*int64)(unsafe.Add(a, uint32(b)+976)) = V
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		aQ = b + 976
		*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
Z:
	aR = b + 1104
	if W == 0 {
		q = aR
		r = d
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	dh = Fn10003(m, b+352)
	a = m.M
	if dh != 0 {
		goto f
	}
	q = aR
	r = d
	goto g
V:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	Fn9072(m, b+1360, b+192)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto W
R:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	Fn9072(m, b+1360, b+80)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto S
aa:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cF
	Fn10157(m, b+1120, b+576, 139696, 4707600)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if cG&4294967167 != 67 {
		goto ab
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cI
q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4693643821320241152
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4681425292198150144
	Fn10143(m, b+1088, 3, b+1008)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l
	aD = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aD
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aE
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	Fn9118(m, b+1360, b+544, b+528, b+512, b+496)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cO
	Fn10015(m, b+480)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	goto k
i:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if cp != 0 {
		goto ac
	}
	if aX == 0 {
		goto b
	}
ac:
	Fn10117(m)
	a = m.M
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cr
	Fn9116(m, b+1360, b+720)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
e:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(au+-1) {
		goto ad
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bb = float64(0)
	if base.F64_gt(ba, bb)|base.F64_lt(ba, bb) != 1 {
		n = e
		goto l
	}
	goto i
m:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = at
	goto e
r:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = a4
	aY = a4
	goto J
L:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = a3
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dM == a3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cm
	Fn10015(m, b+768)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = a2
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dK == a2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	Fn10015(m, b+784)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cg
	Fn9207(m, b+1360, b+752)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ci
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(dH) < 3 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(dI) <= 2 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int64)(unsafe.Add(a, uint32(w+dJ)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i
	goto e
N:
	if h&4398046511104 != 0 {
		a0 = b + 1360
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
ae:
	if i&4398046511104 != 0 {
		a1 = b + 1056
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
ad:
	if au == 0 {
		n = e
		goto l
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = co
	dO = Fn10003(m, b+736)
	a = m.M
	if dO == 0 {
		n = e
		goto l
	}
	goto i
P:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cv
	Fn10157(m, b+1168, b+656, 139696, 4707384)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cx
	dU = Fn10129(m, b+640, 596568, 6)
	a = m.M
	if dU == 0 {
		goto af
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cz
	Fn10157(m, b+1152, b+624, 594416, 4707456)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	t = b + 1152
	x = s
	y = n
	z = 2
	goto h
af:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cB
	Fn10157(m, b+1152, b+608, 139696, 4707528)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cD
	dX = Fn10129(m, b+592, 597280, 4)
	a = m.M
	if dX != 0 {
		e = n
		goto I
	}
	goto aa
ab:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cK
	Fn9072(m, b+1360, b+560)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn5628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bn, b, bo, bp, bq, br, bs, O, k, i, P, bt, bu, j, s, y int32
	var bv, e, Q, bw, bx, by, bz, bA, bB, R, bC, bD, bE, bF, S, D int32
	var d, T, bG, bH, U, bI, E, bJ, bK, bL, V, bM, bN, t, z, bO int32
	var f, W, bP, bQ, bR, bS, X, bT, bU, bV, bW, bX, u, A, bY, g int32
	var Y, bZ, b0, b1, b2, Z, b3, b4, b5, b6, b7, v, B, b8, h, aa int32
	var b9, ca, cb, cc, ab, cd, ce, cf, cg, ch, ci, cj, ck, o, cl, cm int32
	var cn, F, co, cp, cq, cr, cs, ct int32
	var c, ac, ad, ae, af, p, ag, ah, ai, q, aj, ak, cu, cv, cw, al int64
	var cx, cy, cz, cA, cB, am, cC, cD, cE, cF, cG, cH, cI, an, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, ao, ap, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, G, aq, ar, as, c3, c4, at, au, l, c5, c6, c7 int64
	var c8, n, av, aw, c9, da, db, dc, dd, de, df, ax, dg, dh, di, dj int64
	var dk, ay, dl, dm, dn, do, dp, dq, az, aA, dr, ds, aB, aC, dt, du int64
	var aD, aE, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, aF, dO, dP, dQ, dR, dS, dT, aG, aH, dU, dV int64
	var aI, aJ, aK, aL, dW, H, aM, aN, aO, aP, dX, I, aQ, aR, dY, dZ int64
	var d0, d1, aS, aT, r, aU, d2, d3, d4, d5, d6, d7, d8, d9, aV, ea int64
	var eb, ec, ed, ee, aW, ef, eg, eh, ei, ej, ek, aX, aY, el, em, aZ int64
	var a0, en, eo, a1, a2, ep, eq, er, es, a3, a4, a5, et, a6, eu, ev int64
	var ew, J, K, a7, a8, ex, ey, L, N, a9, ba, ez, eA, bb, bc, eB int64
	var eC int64
	var eD, eE, eF, eG, C, eH, eI, bd, be, eJ, eK, bf, bg, eL, eM, eN float64
	var bh, bi, eO, eP, bj, bk, w, x, eQ, eR, bl, bm, eS float64
	bn = m.G0
	b = bn - 3776
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+1728)) < 131073 {
		goto l
	}
	Fn8678(m, b+1728)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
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
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ac
	ad = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ad
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	Fn8869(m, b+1696, b+1176, b+1160, b+1144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = af
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = p
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = p
	ah = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	Fn8869(m, b+1680, b+1128, b+1112, b+1096)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ai
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = q
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = q
	ak = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	Fn9121(m, b+1664, b+1080, b+1064, b+1048)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	O = 3
	Fn9120(m, b+1648, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	eD = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	i = k + base.I32_trunc_sat_f64_u(eD)
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = eE
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(cu)
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = eF
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cv)
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = eG
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cw)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	if P != 0 {
		goto z
	}
	bt = Fn10115(m, 693928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(bt)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = al
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cz
	Fn9394(m, b+1376, b+1032, 2455944, b+1016)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cB
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = C
	j = k + l1
	am = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))))
	eH = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eH
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = am
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	s = b + 1360
	y = b + 1000
	bv = m.G0
	e = bv - 48
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if Q == 6 {
		goto B
	}
	if Q != 33 {
		goto C
	}
	cF = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cG
	Fn8721(m, e+32, e+16)
	a = m.M
	cH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cI
	Fn8779(m, s, e)
	a = m.M
m:
	m.G0 = e + 48
	an = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(an+-1) {
		goto D
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(P)
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	eI = *(*float64)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(eI))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(int32(uint32(by)>>4) & 1)
	goto m
C:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto m
n:
	Fn9120(m, b+1376, 4)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cO
	Fn10157(m, b+1632, b+968, 376, 5271000)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cS
	Fn9306(m, b+1376, b+952, b+936)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = -2251799813685248
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ap
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ap
	R = 0
	Fn9895(m, b+1616, b+920, b+904, b+888, R, b+1352)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c0
	Fn5620(m, b+1376, b+872, b+856, b+840)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c2
	Fn10157(m, b+1376, b+824, 135176, 5271072)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = G
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aq
	as = G & 4294967295
	if as == 72 {
		goto E
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c4
	Fn9115(m, b+1376, b+808)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = at
	Fn10116(m, b+792)
	a = m.M
E:
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	S = base.I32_trunc_sat_f64_u(eJ)
	D = k + S
	d = R
b:
	if as != 72 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T <= d {
		goto c
	}
	if uint32(T) <= uint32(d) {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bG) <= uint32(d) {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = *(*int64)(unsafe.Add(a, uint32(k+bH+d<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l
e:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a5
	et = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = et
	if base.I32_wrap_i64(a5) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1336)) = base.F64_convert_i32_u(S)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a6
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	Fn9424(m, b+1376, b+136, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ew
H:
	o = d + 1
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	Fn10157(m, b+1376, b+120, 139696, 5271144)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a7
	cm = Fn10129(m, b+104, 102208, 10)
	a = m.M
	if cm != 0 {
		F = b + 1632
		goto I
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	Fn10157(m, b+1568, b+88, 594416, 5271216)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	F = b + 1568
I:
	L = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = L
	N = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn10157(m, b+1376, b+72, 183536, 5271288)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn10157(m, b+1584, b+56, 368, 5271360)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if cq != 7 {
		d = o
		goto b
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(eS) != 0 {
		d = o
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eA
	Fn10157(m, b+1376, b+40, 183536, 5271864)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eC
	Fn5690(m, b+1376, l1, b+24, b+8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d = o
	goto b
D:
	if an == 0 {
		goto o
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cK
	bz = Fn10003(m, b+984)
	a = m.M
	if bz == 0 {
		goto o
	}
	goto n
d:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a4
	goto e
c:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if db != 0 {
		goto J
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(eL) == 0 {
		goto K
	}
J:
	Fn10117(m)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dd
	Fn9116(m, b+1376, b+744)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = C
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = df
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))))
	eM = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ax
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dg
	t = b + 1304
	z = b + 728
	bO = m.G0
	f = bO - 48
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if W == 6 {
		goto L
	}
	if W != 33 {
		goto M
	}
	dh = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = di
	Fn8721(m, f+32, f+16)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = dk
	Fn8779(m, t, f)
	a = m.M
p:
	m.G0 = f + 48
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	if 1 < uint64(ay+-1) {
		goto N
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+1304))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto q
	}
r:
	Fn10017(m, 42, 243456)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c6
	Fn9207(m, b+1376, b+776)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c8
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	E = k + base.I32_trunc_sat_f64_u(eK)
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bJ) < 3 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bK) <= 2 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = *(*int64)(unsafe.Add(a, uint32(k+bL)+16))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = n
h:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	if 1 < uint64(aw+-1) {
		goto P
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1320))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		o = d
		goto f
	}
	goto c
G:
	if l&4398046511104 != 0 {
		U = b + 1376
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
g:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = av
	goto h
O:
	if n&4398046511104 != 0 {
		V = b + 1320
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1320)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
P:
	if aw == 0 {
		o = d
		goto f
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = da
	bM = Fn10003(m, b+760)
	a = m.M
	if bM == 0 {
		o = d
		goto f
	}
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	eN = *(*float64)(unsafe.Add(a, uint32(z)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+base.I32_trunc_sat_f64_u(eN))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(int32(uint32(bR)>>4) & 1)
	goto p
M:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto p
q:
	X = b + 1376
	Fn9120(m, X, 4)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dq
	Fn10157(m, X, b+696, 376, 5271936)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aA
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	Fn9306(m, b+1376, b+680, b+664)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = -2251799813685248
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aC
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aC
	Fn9895(m, b+1376, b+648, b+632, b+616, 0, b+1296)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aE
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dy
	Fn5620(m, b+1376, b+600, b+584, b+568)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = C
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dA
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[59]))))
	eO = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eO
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dB
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dF
	Fn10157(m, b+1376, b+552, 135176, 5272008)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dJ
	u = b + 1280
	A = b + 536
	bY = m.G0
	g = bY - 48
	m.G0 = g
	Y = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Y == 6 {
		goto Q
	}
	if Y != 33 {
		goto R
	}
	dK = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dL
	Fn8721(m, g+32, g+16)
	a = m.M
	dM = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = dN
	Fn8779(m, u, g)
	a = m.M
s:
	m.G0 = g + 48
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aF+-1) {
		goto S
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) == 1 {
		goto t
	}
u:
	Fn10017(m, 42, 243456)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if ay == 0 {
		goto r
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dm
	bS = Fn10003(m, b+712)
	a = m.M
	if bS == 0 {
		goto r
	}
	goto q
Q:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*float64)(unsafe.Add(a, uint32(A)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+base.I32_trunc_sat_f64_u(eP))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(b1)>>4) & 1)
	goto s
R:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto s
t:
	Z = b + 1376
	Fn9120(m, Z, 4)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dT
	Fn10157(m, Z, b+504, 376, 5272080)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aH
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	Fn9306(m, b+1376, b+488, b+472)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	aJ = aI + -1
	if 3 < uint64(aJ) {
		goto i
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto T
	}
	aK = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(aK) {
		goto U
	}
	aL = aK
V:
	H = aL
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = H
	x = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto j
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto W
	}
	aO = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(aO) {
		goto X
	}
	aP = aO
Y:
	I = aP
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aR
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	Fn9895(m, b+1376, b+456, b+440, b+424, 2, b+1264)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d1
	aS = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aS
	aT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aT
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = r
	aU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	Fn9121(m, b+1552, b+408, b+392, b+376)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d7
	Fn5620(m, b+1376, b+360, b+344, b+328)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = C
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d9
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))))
	eQ = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aV
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ea
	v = b + 1200
	B = b + 312
	b8 = m.G0
	h = b8 - 48
	m.G0 = h
	aa = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aa == 6 {
		goto Z
	}
	if aa != 33 {
		goto aa
	}
	eb = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ec
	Fn8721(m, h+32, h+16)
	a = m.M
	ed = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = ee
	Fn8779(m, v, h)
	a = m.M
x:
	m.G0 = h + 48
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(aW+-1) {
		goto ab
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) == 1 {
		goto k
	}
y:
	Fn10017(m, 42, 243456)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if aF == 0 {
		goto u
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dP
	b2 = Fn10003(m, b+520)
	a = m.M
	if b2 == 0 {
		goto u
	}
	goto t
i:
	H = aI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto v
T:
	if base.F64_ge(w, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto i
	}
ac:
	dW = Fn9997(m, w)
	a = m.M
	H = dW
	goto v
U:
	aL = 9221120237041090560
	goto V
j:
	I = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto w
W:
	if base.F64_ge(x, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto j
	}
ad:
	dX = Fn9997(m, x)
	a = m.M
	I = dX
	goto w
X:
	aP = 9221120237041090560
	goto Y
Z:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	eR = *(*float64)(unsafe.Add(a, uint32(B)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+base.I32_trunc_sat_f64_u(eR))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[2]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(cb)>>4) & 1)
	goto x
aa:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto x
k:
	ab = b + 1376
	Fn9120(m, ab, 4)
	a = m.M
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ek
	Fn10157(m, ab, b+280, 376, 5272152)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aY
	el = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	Fn9306(m, b+1376, b+264, b+248)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = -2251799813685248
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	en = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	Fn9895(m, b+1376, b+232, b+216, b+200, 0, b+1192)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = a2
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a1
	er = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	Fn5620(m, b+1376, b+184, b+168, b+152)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 3776
	return
ab:
	if aW == 0 {
		goto y
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eg
	cc = Fn10003(m, b+296)
	a = m.M
	if cc == 0 {
		goto y
	}
	goto k
	goto k
}
func Fn7372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bb, b, bc, bd, c, v, w, be, bf, J, f, bg, g, x, bh, K int32
	var L, N, bi, bj, bk, O, h, bl, i, y, bm, P, Q, R, bn, bo int32
	var bp, S, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, T, j, bB int32
	var k, z, bC, U, V, W, bD, bE, X, l, bF, n, A, bG, Y, Z int32
	var aa, bH, ab, ac, o, bI, p, B, bJ, ad, ae, af, bK, bL, bM, ag int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var ah, q, b3, r, C, b4, ai, aj, ak, b5, b6, al, s, b7, t, D int32
	var b8, am, an, ao, b9, ca, cb, cc, cd int32
	var d, ap, ce, cf, aq, cg, ch, ci, cj, ck, cl, ar, as, cm, cn, at int64
	var co, cp, cq, cr, cs, ct, E, cu, cv, cw, au, cx, cy, av, cz, cA int64
	var aw, ax, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ay, c3 int64
	var c4, az, c5, c6, c7, c8, c9, da, F, db, dc, dd, de, df, dg, dh int64
	var u, di, dj, dk, dl, dm, aA, aB, dn, do, aC, aD, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var aE, dJ, dK, dL, dM, aF, aG, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aH, aI, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var ea, eb, ec, ed, ee, aJ, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, aK, aL, ex, ey, ez, eA, eB, eC int64
	var aM, aN, aO, aP, eD, eE, aQ, aR, eF, eG, eH, eI, aS, eJ, eK int64
	var eL, G, aT, eM, eN, H, aU, eO, eP, aV, aW, eQ, aX, aY, aZ, a0 float64
	var a1, a2, eR, eS, a3, a4, eT, eU, eV, eW, eX, a5, a6, a7, a8, eY float64
	var eZ, e0, e1, e2, e3, I, a9, ba, e float64
	bb = m.G0
	b = bb - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bc-(b+1296)) < 131073 {
		goto i
	}
	Fn8678(m, b+1296)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
i:
	d = 0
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn10114(m, l1, 1)
	a = m.M
	w = c + v
	eL = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(w)+8)) = eL
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto D
	}
	Fn10056(m, v)
	a = m.M
D:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cf
	Fn10157(m, b+1280, b+1056, 451688, 4022016)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(aq+-1) {
		goto E
	}
	G = float64(0)
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(aT, G)|base.F64_lt(aT, G) == 1 {
		e = G
		goto c
	}
j:
	J = 0
	eM = *(*float64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ci == 7 {
		goto F
	}
	f = J
G:
	if f == 0 {
		g = J
		goto H
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bg
H:
	if g == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[63])))
	if int32(uint32(x)>>16) != g {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + bh
	L = x & 65535
	N = L << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cj
	eN = *(*float64)(unsafe.Add(a, uint32(K+N+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = eN
I:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ar
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cn
	Fn9886(m, b+1120, b+1008, b+992)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(at+-1) {
		goto J
	}
	H = float64(0)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(aU, H)|base.F64_lt(aU, H) != 1 {
		goto f
	}
	e = H
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 3344
	return
a:
	return
l:
	e = float64(0)
	goto c
E:
	if aq == 0 {
		goto j
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ch
	bf = Fn10003(m, b+1040)
	a = m.M
	if bf != 0 {
		goto l
	}
	goto j
F:
	f = base.I32_trunc_sat_f64_u(eM)
	goto G
k:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cl
	Fn9162(m, b+1136, b+1024, 450776, 4022088)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto I
f:
	O = 0
	eO = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cq == 7 {
		goto K
	}
	h = O
L:
	if h == 0 {
		i = O
		goto M
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bl
M:
	if i == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[64])))
	if int32(uint32(y)>>16) != i {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + bm
	Q = y & 65535
	R = Q << 3
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	eP = *(*float64)(unsafe.Add(a, uint32(P+R+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = eP
N:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = E
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cu
	if 1 < uint64(E+-1) {
		goto O
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto n
	}
d:
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(az+-1) {
		goto P
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto o
	}
b:
	ah = 0
	e0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if et == 7 {
		goto Q
	}
	q = ah
R:
	if q == 0 {
		r = ah
		goto S
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = b3
S:
	if r == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[65])))
	if int32(uint32(C)>>16) != r {
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + b4
	aj = C & 65535
	ak = aj << 3
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eu
	e1 = *(*float64)(unsafe.Add(a, uint32(ai+ak+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e1
T:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ey
	Fn9887(m, b+1136, b+128, b+112)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	al = 0
	e2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ez == 7 {
		goto U
	}
	s = al
V:
	if s == 0 {
		t = al
		goto W
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = b7
W:
	if t == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[66])))
	if int32(uint32(D)>>16) != t {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	am = c + b8
	an = D & 65535
	ao = an << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eA
	e3 = *(*float64)(unsafe.Add(a, uint32(am+ao+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = e3
X:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	Fn10157(m, b+1136, b+80, 451704, 4023240)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aO
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	Fn10157(m, b+1136, b+64, 3152, 4023312)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aR
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	Fn9870(m, b+1072, b+48, b+32, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aS+-1) {
		goto Y
	}
	I = float64(0)
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_gt(a9, I)|base.F64_lt(a9, I) == 1 {
		goto g
	}
	e = I
	goto c
J:
	if at == 0 {
		goto f
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cp
	bk = Fn10003(m, b+976)
	a = m.M
	if bk != 0 {
		goto l
	}
	goto f
K:
	h = base.I32_trunc_sat_f64_u(eO)
	goto L
m:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	Fn9162(m, b+1136, b+960, 444976, 4022160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto N
e:
	e = float64(2)
	goto c
n:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	S = c + bp
	au = int64(*(*uint8)(unsafe.Add(a, uint32(S)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = au
	eQ = *(*float64)(unsafe.Add(a, uint32(S)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = eQ
	if au != 9 {
		goto Z
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cy
	Fn8778(m, b+1104, b+848)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(av+-1) {
		goto aa
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto r
	}
s:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	Fn10157(m, b+1216, b+736, 3152, 4022376)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cY
	Fn8800(m, b+1136, b+720, b+704)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c0
ab:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c2
ac:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(ay+-1) {
		goto ad
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		goto d
	}
	goto e
O:
	if E == 0 {
		goto d
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cw
	bo = Fn10003(m, b+944)
	a = m.M
	if bo == 0 {
		goto d
	}
	goto n
Z:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	Fn10157(m, b+1168, b+928, 97168, 6227088)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cM
	Fn10157(m, b+1152, b+912, 3152, 6227160)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cS
	Fn9870(m, b+1248, b+896, b+880, b+864)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto ac
r:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	Fn10157(m, b+1200, b+816, 97168, 4022232)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cC
	Fn10157(m, b+1184, b+800, 3152, 4022304)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cI
	Fn9870(m, b+1232, b+784, b+768, b+752)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto ab
aa:
	if av == 0 {
		goto s
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cA
	bq = Fn10003(m, b+832)
	a = m.M
	if bq == 0 {
		goto s
	}
	goto r
ad:
	if ay == 0 {
		goto d
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c4
	bz = Fn10003(m, b+688)
	a = m.M
	if bz != 0 {
		goto e
	}
	goto d
o:
	T = 0
	eR = *(*float64)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c7 == 7 {
		goto ae
	}
	j = T
af:
	if j == 0 {
		k = T
		goto ag
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bB
ag:
	if k == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[67])))
	if int32(uint32(z)>>16) != k {
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	U = c + bC
	V = z & 65535
	W = V << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c8
	eS = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = eS
ah:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = F
	db = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = db
	if 1 < uint64(F+-1) {
		goto ai
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto u
	}
	goto b
P:
	if az == 0 {
		goto b
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c6
	bA = Fn10003(m, b+672)
	a = m.M
	if bA == 0 {
		goto b
	}
	goto o
ae:
	j = base.I32_trunc_sat_f64_u(eR)
	goto af
t:
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = da
	Fn9162(m, b+1136, b+656, 443848, 4022448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ah
u:
	X = 0
	eT = *(*float64)(unsafe.Add(a, uint32(l2)))
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if de == 7 {
		goto aj
	}
	l = X
ak:
	if l == 0 {
		n = X
		goto al
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bF
al:
	if n == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[68])))
	if int32(uint32(A)>>16) != n {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Y = c + bG
	Z = A & 65535
	aa = Z << 3
	df = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = df
	eU = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = eU
am:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = u
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = di
	if u == 0 {
		goto w
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ab = base.I32_trunc_sat_f64_u(eV)
	if u != 7 {
		goto an
	}
	if ab == 0 {
		goto w
	}
an:
	ac = 0
	eW = *(*float64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dj == 7 {
		goto ao
	}
	o = ac
ap:
	if o == 0 {
		p = ac
		goto aq
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bI
aq:
	if p == 0 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[69])))
	if int32(uint32(B)>>16) != p {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ad = c + bJ
	ae = B & 65535
	af = ae << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dk
	eX = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = eX
ar:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	bM = Fn10113(m, bL+3418, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(bM)
	ag = base.I32_wrap_i64(u)
	if ag == 81 {
		goto as
	}
	if ag != 72 {
		goto at
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	if bN == 0 {
		goto au
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = do
	Fn10157(m, b+1136, b+432, 296120, 4022808)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = du
	Fn9876(m, b+1136, b+416, b+400, b+384, b+368)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dw
av:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dG
y:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aJ+-1) {
		goto aw
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto z
	}
	goto b
ai:
	if F == 0 {
		goto b
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dd
	bE = Fn10003(m, b+640)
	a = m.M
	if bE == 0 {
		goto b
	}
	goto u
aj:
	l = base.I32_trunc_sat_f64_u(eT)
	goto ak
v:
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dh
	Fn9162(m, b+1136, b+624, 443848, 4022520)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto am
A:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ee
	goto y
h:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ea
	Fn9626(m, b+1136, b+480, b+464, b+448)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ec
	goto A
w:
	Fn10017(m, 42, 97192)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	o = base.I32_trunc_sat_f64_u(eW)
	goto ap
x:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dm
	Fn9162(m, b+1136, b+608, 450648, 4022592)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ar
at:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dW
	Fn10157(m, b+1136, b+304, 296120, 6227232)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d2
	Fn9876(m, b+1136, b+288, b+272, b+256, b+240)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d4
	goto y
as:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dI
	Fn8778(m, b+1088, b+592)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(aE+-1) {
		goto ax
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto B
	}
	goto h
au:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dC
	Fn8725(m, b+1136, b+352, b+336, b+320)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dE
	goto av
B:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dM
	Fn10157(m, b+1136, b+560, 296120, 4022880)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aF
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dS
	Fn9876(m, b+1136, b+544, b+528, b+512, b+496)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dU
	goto A
ax:
	if aE == 0 {
		goto h
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dK
	bR = Fn10003(m, b+576)
	a = m.M
	if bR == 0 {
		goto h
	}
	goto B
z:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ei
	Fn10157(m, b+1136, b+208, 128016, 4022952)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	Fn10157(m, b+1264, b+192, 128016, 4023024)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if en != 1 {
		goto C
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if eo != 1 {
		goto C
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.F64_gt(eY, eZ) != 0 {
		goto e
	}
	goto b
aw:
	if aJ == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eg
	bY = Fn10003(m, b+224)
	a = m.M
	if bY == 0 {
		goto b
	}
	goto z
C:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = es
	b1 = Fn10149(m, b+176, b+160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 1 {
		goto e
	}
	goto b
Q:
	q = base.I32_trunc_sat_f64_u(e0)
	goto R
p:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ew
	Fn9162(m, b+1136, b+144, 450776, 4023096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto T
U:
	s = base.I32_trunc_sat_f64_u(e2)
	goto V
q:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eC
	Fn9162(m, b+1136, b+96, 444352, 4023168)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto X
g:
	e = float64(1)
	goto c
Y:
	ba = float64(0)
	if aS == 0 {
		e = ba
		goto c
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = eK
	cd = Fn10003(m, b)
	a = m.M
	if cd == 0 {
		e = ba
		goto c
	}
	goto g
	goto g
}
func Fn8574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bk, b, bl, bm, bn, bo, bp, bq, br, bs, bt, t, bu, bv, bw, bx int32
	var e, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN int32
	var c, aa, bO, bP, bQ, bR, bS, ab, ac, ad, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, ae, b9, u, af, ca, cb int64
	var cc, v, cd, ce, cf, cg, ch, ci, ag, cj, w, ck, cl, ah, cm, cn int64
	var co, ai, cp, aj, x, cq, cr, cs, ak, ct, cu, al, cv, i, cw, cx int64
	var cy, cz, cA, cB, cC, F, y, am, an, ao, cD, G, ap, aq, ar, cE int64
	var H, as, at, au, cF, I, av, aw, ax, cG, J, z, ay, az, aA, cH int64
	var K, A, aB, aC, aD, cI, L, B, aE, aF, aG, cJ, N, cK, cL, cM int64
	var cN, cO, cP, aH, aI, cQ, cR, cS, cT, cU, cV, C, cW, cX, cY, cZ int64
	var aJ, c0, c1, c2, c3, c4, c5, c6, c7, c8, O, D, aK, aL, aM, c9 int64
	var P, aN, aO, aP, da, Q, aQ, aR, aS, db, R, aT, aU, aV, dc, S int64
	var aW, aX, aY, dd, T, aZ, a0, a1, de, U, df, dg, dh, di, dj, dk int64
	var E, a2, a3, a4, a5, a6, dl, V, a7, a8, a9, dm, W, ba, bb, bc int64
	var dn, X, bd, be, bf, do, Y, bg, bh, bi, bj, dp, Z, dq, dr, ds int64
	var dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, l, n, dF, d, dG, dH, j float64
	var f, g, h, o, dI, dJ, p, dK, dL, dM, k, q, r, s float64
	bk = m.G0
	b = bk - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bl-(b+1360)) < 131073 {
		goto t
	}
	Fn8678(m, b+1360)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aa == 1 {
		ab = aa
		goto Q
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bP
	Fn9067(m, b+1072, b+704)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bR
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	ab = bS
Q:
	if base.I32_wrap_i64(ab) != 4 {
		goto R
	}
	ac = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	Fn9085(m, b+1056, b+688)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bW
	Fn9070(m, b+1072, 0, b+672, b+656)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bY
S:
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b2
	Fn10157(m, b+1328, b+640, 585704, 4528104)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if b3 != 1 {
		goto u
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if b4 != 1 {
		goto u
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.F64_gt(dx, dy) != 0 {
		goto v
	}
T:
	bx = *(*int32)(unsafe.Add(a, _consts[1]))
	e = bx + l1
	dB = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dB
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cj
	Fn10157(m, b+1296, b+592, 587208, 4528248)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dC
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = w
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cl
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ah
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = co
	Fn9870(m, b+1248, b+576, b+560, b+544)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = dD
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cp
	Fn10157(m, b+1216, b+528, 587280, 4528320)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = dE
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aj
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cs
	Fn9870(m, b+1072, b+512, b+496, b+480)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	l = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cu
	Fn10157(m, b+1072, b+464, 589752, 4528392)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	n = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dF = *(*float64)(unsafe.Add(a, uint32(l4)))
	d = *(*float64)(unsafe.Add(a, uint32(l3)))
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cw
	Fn10157(m, b+1184, b+448, 444304, 4528464)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if cv != 1 {
		goto w
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cx != 1 {
		goto w
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	j = base.F64_add(dF, dG)
	F = 1
U:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	am = ak + -1
	if 3 < uint64(am) {
		goto b
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto V
	}
	an = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(an) {
		goto W
	}
	ao = an
X:
	G = ao
x:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	ap = al + -1
	if 3 < uint64(ap) {
		goto c
	}
	switch base.I32_wrap_i64(ap) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto Y
	}
	aq = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aq) {
		goto Z
	}
	ar = aq
aa:
	H = ar
y:
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = H
	as = i + -1
	if 3 < uint64(as) {
		goto d
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ab
	}
	at = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(at) {
		goto ac
	}
	au = at
ad:
	I = au
z:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	av = F + -1
	if 3 < uint64(av) {
		goto e
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ae
	}
	aw = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(aw) {
		goto af
	}
	ax = aw
ag:
	J = ax
A:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	f = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ay = z + -1
	if 3 < uint64(ay) {
		goto f
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ah
	}
	az = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(az) {
		goto ai
	}
	aA = az
aj:
	K = aA
B:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	g = *(*float64)(unsafe.Add(a, uint32(l6)))
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aB = A + -1
	if 3 < uint64(aB) {
		goto g
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ak
	}
	aC = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aC) {
		goto al
	}
	aD = aC
am:
	L = aD
C:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = L
	h = *(*float64)(unsafe.Add(a, uint32(l7)))
	B = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	aE = B + -1
	if 3 < uint64(aE) {
		goto h
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto an
	}
	aF = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aF) {
		goto ao
	}
	aG = aF
ap:
	N = aG
D:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cP
	Fn9895(m, b+1072, b+400, b+384, b+368, 7, b+888)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dI = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dI
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	Fn10157(m, b+1152, b+352, 587256, 4528536)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cR
	dJ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = dJ
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cT
	Fn10157(m, b+1120, b+336, 589752, 4528608)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cV
	Fn10157(m, b+1104, b+320, 164720, 4528680)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = C
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cZ
	Fn9870(m, b+1072, b+304, b+288, b+272)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	p = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	dK = *(*float64)(unsafe.Add(a, uint32(l4)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c2
	Fn10157(m, b+1088, b+256, 444304, 4528752)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if c0 != 1 {
		goto E
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if c3 != 1 {
		goto E
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	k = base.F64_add(dK, dL)
	O = 1
aq:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto i
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ar
	}
	aL = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aL) {
		goto as
	}
	aM = aL
at:
	P = aM
F:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = P
	aN = i + -1
	if 3 < uint64(aN) {
		goto j
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto au
	}
	aO = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aO) {
		goto av
	}
	aP = aO
aw:
	Q = aP
G:
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Q
	aQ = O + -1
	if 3 < uint64(aQ) {
		goto k
	}
	switch base.I32_wrap_i64(aQ) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ax
	}
	aR = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(aR) {
		goto ay
	}
	aS = aR
az:
	R = aS
H:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	aT = z + -1
	if 3 < uint64(aT) {
		goto l
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aA
	}
	aU = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aU) {
		goto aB
	}
	aV = aU
aC:
	S = aV
I:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = S
	aW = A + -1
	if 3 < uint64(aW) {
		goto m
	}
	switch base.I32_wrap_i64(aW) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aD
	}
	aX = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aX) {
		goto aE
	}
	aY = aX
aF:
	T = aY
J:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	aZ = B + -1
	if 3 < uint64(aZ) {
		goto n
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aG
	}
	a0 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(a0) {
		goto aH
	}
	a1 = a0
aI:
	U = a1
K:
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = U
	df = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	Fn9895(m, b+1072, b+208, b+192, b+176, 6, b+792)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = E
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	q = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	r = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	a4 = a3 + -1
	if 3 < uint64(a4) {
		goto o
	}
	switch base.I32_wrap_i64(a4) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto aJ
	}
	a5 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(a5) {
		goto aK
	}
	a6 = a5
aL:
	V = a6
L:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = V
	a7 = aH + -1
	if 3 < uint64(a7) {
		goto p
	}
	switch base.I32_wrap_i64(a7) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto aM
	}
	a8 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(a8) {
		goto aN
	}
	a9 = a8
aO:
	W = a9
M:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	ba = a2 + -1
	if 3 < uint64(ba) {
		goto q
	}
	switch base.I32_wrap_i64(ba) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aP
	}
	bb = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bb) {
		goto aQ
	}
	bc = bb
aR:
	X = bc
N:
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = X
	bd = i + -1
	if 3 < uint64(bd) {
		goto r
	}
	switch base.I32_wrap_i64(bd) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aS
	}
	be = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(be) {
		goto aT
	}
	bf = be
aU:
	Y = bf
O:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Y
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto s
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto aV
	}
	bi = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bi) {
		goto aW
	}
	bj = bi
aX:
	Z = bj
P:
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	Fn9895(m, l0, b+160, b+144, b+128, 5, b+720)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
aY:
	m.G0 = b + 3408
	return
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 1
	dw = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_add(dw, float64(1))
	goto S
v:
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bt + l1
	dz = *(*float64)(unsafe.Add(a, uint32(t)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dz
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(t)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	Fn10157(m, b+1296, b+112, 587184, 4528176)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dA = *(*float64)(unsafe.Add(a, uint32(t)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dA
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	af = int64(*(*uint8)(unsafe.Add(a, uint32(t)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	Fn9870(m, b+1248, b+96, b+80, b+64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto aY
u:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b8
	br = Fn10149(m, b+624, b+608)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 1 {
		goto T
	}
	goto v
w:
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cB
	Fn9558(m, b+1072, b+432, b+416)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	j = dH
	F = cC
	goto U
b:
	G = ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto x
V:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto b
	}
aZ:
	cD = Fn9997(m, l)
	a = m.M
	G = cD
	goto x
W:
	ao = 9221120237041090560
	goto X
c:
	H = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto y
Y:
	if base.F64_ge(n, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto c
	}
a0:
	cE = Fn9997(m, n)
	a = m.M
	H = cE
	goto y
Z:
	ar = 9221120237041090560
	goto aa
d:
	I = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto z
ab:
	if base.F64_ge(d, float64(0)) == 0 {
		goto a1
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
a1:
	cF = Fn9997(m, d)
	a = m.M
	I = cF
	goto z
ac:
	au = 9221120237041090560
	goto ad
e:
	J = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto A
ae:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
a2:
	cG = Fn9997(m, j)
	a = m.M
	J = cG
	goto A
af:
	ax = 9221120237041090560
	goto ag
f:
	K = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto B
ah:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto f
	}
a3:
	cH = Fn9997(m, f)
	a = m.M
	K = cH
	goto B
ai:
	aA = 9221120237041090560
	goto aj
g:
	L = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto C
ak:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto g
	}
a4:
	cI = Fn9997(m, g)
	a = m.M
	L = cI
	goto C
al:
	aD = 9221120237041090560
	goto am
h:
	N = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto D
an:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
a5:
	cJ = Fn9997(m, h)
	a = m.M
	N = cJ
	goto D
ao:
	aG = 9221120237041090560
	goto ap
E:
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c7
	Fn9558(m, b+1072, b+240, b+224)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	k = dM
	O = c8
	goto aq
i:
	P = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto F
ar:
	if base.F64_ge(p, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto i
	}
a6:
	c9 = Fn9997(m, p)
	a = m.M
	P = c9
	goto F
as:
	aM = 9221120237041090560
	goto at
j:
	Q = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto G
au:
	if base.F64_ge(d, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto j
	}
a7:
	da = Fn9997(m, d)
	a = m.M
	Q = da
	goto G
av:
	aP = 9221120237041090560
	goto aw
k:
	R = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto H
ax:
	if base.F64_ge(k, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto k
	}
a8:
	db = Fn9997(m, k)
	a = m.M
	R = db
	goto H
ay:
	aS = 9221120237041090560
	goto az
l:
	S = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto I
aA:
	if base.F64_ge(f, float64(0)) == 0 {
		goto a9
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
a9:
	dc = Fn9997(m, f)
	a = m.M
	S = dc
	goto I
aB:
	aV = 9221120237041090560
	goto aC
m:
	T = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto J
aD:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
ba:
	dd = Fn9997(m, g)
	a = m.M
	T = dd
	goto J
aE:
	aY = 9221120237041090560
	goto aF
n:
	U = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto K
aG:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto n
	}
bb:
	de = Fn9997(m, h)
	a = m.M
	U = de
	goto K
aH:
	a1 = 9221120237041090560
	goto aI
o:
	V = a3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto L
aJ:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto o
	}
bc:
	dl = Fn9997(m, r)
	a = m.M
	V = dl
	goto L
aK:
	a6 = 9221120237041090560
	goto aL
p:
	W = aH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto M
aM:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto p
	}
bd:
	dm = Fn9997(m, o)
	a = m.M
	W = dm
	goto M
aN:
	a9 = 9221120237041090560
	goto aO
q:
	X = a2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto N
aP:
	if base.F64_ge(q, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto q
	}
be:
	dn = Fn9997(m, q)
	a = m.M
	X = dn
	goto N
aQ:
	bc = 9221120237041090560
	goto aR
r:
	Y = i<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto O
aS:
	if base.F64_ge(d, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto r
	}
bf:
	do = Fn9997(m, d)
	a = m.M
	Y = do
	goto O
aT:
	bf = 9221120237041090560
	goto aU
s:
	Z = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto P
aV:
	if base.F64_ge(s, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto s
	}
bg:
	dp = Fn9997(m, s)
	a = m.M
	Z = dp
	goto P
aW:
	bj = 9221120237041090560
	goto aX
}
