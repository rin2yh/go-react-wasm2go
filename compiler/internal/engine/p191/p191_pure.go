package p191

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p190"
	"math"
	"unsafe"
)

func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, b, aP, aQ, c, A, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, B, e, a2, f, p, a3, C, D, E, a4, a5, a6, a7, a8, F int32
	var g, a9, h, q, ba, G, H, I, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, J, i, bm, j, r, bn, K, L, N, bo, bp, bq, br int32
	var O, k, bs, l, s, bt, P, Q, R, bu, bv, bw, S, n, bx, o int32
	var t, by, T, U, V, bz, bA, bB, bC, bD, bE, bF int32
	var d, W, bG, bH, bI, X, Y, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, Z, bV, bW, bX, bY, bZ, b0, aa, ab, b1, b2, u, v int64
	var ac, ad, b3, b4, b5, b6, b7, b8, ae, af, ag, ah, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ai, aj, cp, cq int64
	var cr, cs, ct, cu, ak, al, am, an, ao, ap, cv, cw, aq, ar, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, as, at, cR, cS, au, cT, cU, av, aw, cV, cW, ax, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, ay, az, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, w, x, aA, aB, dh, di, aC, dj, dk, dl, dm, dn int64
	var do, dp, dq, y, z, aD, aE, dr, ds, dt, du, dv, dw, dx, dy, aF int64
	var dz, aG, aH, dA, dB, dC, dD, aI, aJ, aK, aL, dE, dF, dG, dH, aM float64
	var aN, dI, dJ float64
	aO = m.G0
	b = aO - 3344
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aP-(b+1296)) < 131073 {
		goto f
	}
	Fn8678(m, b+1296)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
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
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	A = c + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	dz = *(*float64)(unsafe.Add(a, uint32(A)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bG
	Fn10157(m, b+1248, b+912, 376, 3591456)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bI
	Fn8763(m, b+1072, b+896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = X
	Y = 4688562771929858048
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bM
	Fn9218(m, b+1232, b+880, b+864, b+848)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bS
	Fn9870(m, b+1040, b+832, b+816, b+800)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	Fn10157(m, b+1280, b+784, 145296, 3591528)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(Z+-1) {
		goto o
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto g
	}
b:
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dc
	O = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dd == 7 {
		goto p
	}
	k = O
q:
	if k == 0 {
		l = O
		goto r
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bs
r:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[2])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + bt
	Q = s & 65535
	R = Q << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = de
	dH = *(*float64)(unsafe.Add(a, uint32(P+R+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dH
s:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	aA = 4637722453773123584
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dh
	Fn9870(m, b+960, b+144, b+128, b+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aC+-1) {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto i
	}
c:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	m.G0 = b + 3344
	return
a:
	return
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	Fn10157(m, b+1264, b+752, 145296, 3591600)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b0
	Fn10157(m, b+1040, b+736, 97528, 3591672)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	aZ = Fn10129(m, b+720, 102592, 25)
	a = m.M
	if aZ == 0 {
		goto x
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b2
	Fn10157(m, b+1040, b+704, 145296, 3591744)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = u
	Fn10157(m, b+1040, b+688, 133880, 3591816)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = b4
	B = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 7 {
		goto y
	}
	e = B
z:
	if e == 0 {
		f = B
		goto A
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = a2
A:
	if f == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[3])))
	if int32(uint32(p)>>16) != f {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	C = c + a3
	D = p & 65535
	E = D << 3
	b6 = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b6
	dB = *(*float64)(unsafe.Add(a, uint32(C+E+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dB
B:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	Fn10157(m, b+1136, b+656, 128016, 3591960)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cc
	Fn10157(m, b+1104, b+640, 128040, 3592032)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cf
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cm
	Fn9933(m, b+1040, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = co
	Fn10157(m, b+1040, b+544, 127936, 3592104)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ai
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cq
	F = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto C
	}
	g = F
D:
	if g == 0 {
		h = F
		goto E
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = a9
E:
	if h == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(q)>>16) != h {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + ba
	H = q & 65535
	I = H << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cs
	dD = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dD
F:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ak
	am = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	Fn10157(m, b+1040, b+512, 128016, 3592248)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ao
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	Fn10157(m, b+1040, b+496, 128040, 3592320)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ar
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cz
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	Fn9933(m, b+1040, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf == 0 {
		goto w
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cI
	Fn9166(m, b+1040, b+400, 145296, b+384, 3592392, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cO
	Fn9166(m, b+1040, b+368, 145360, b+352, 3592464, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cQ
	goto b
o:
	if Z == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	aW = Fn10003(m, b+768)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto g
x:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = as
	at = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = at
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = as
	Fn9906(m, b+1024, b+336, b+320)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(au+-1) {
		goto G
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto d
	}
e:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c0
	J = 0
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c1 == 7 {
		goto H
	}
	i = J
I:
	if i == 0 {
		j = J
		goto J
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bm
J:
	if j == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(r)>>16) != j {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + bn
	L = r & 65535
	N = L << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	dF = *(*float64)(unsafe.Add(a, uint32(K+N+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dF
K:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	Fn9881(m, b+1168, b+224, b+208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if bq == 0 {
		goto v
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = da
	Fn9166(m, b+1152, b+192, 145360, b+176, 3592608, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
y:
	e = base.I32_trunc_sat_f64_u(dA)
	goto z
j:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b8
	Fn9162(m, b+1040, b+672, 262640, 3591888)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto B
C:
	g = base.I32_trunc_sat_f64_u(dC)
	goto D
k:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cu
	Fn9162(m, b+1040, b+528, 262640, 3592176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto F
d:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = av
	aw = 4632374429215621120
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aw
	cV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	Fn9906(m, b+992, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(ax+-1) {
		goto L
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto e
	}
	goto b
G:
	if au == 0 {
		goto d
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	bj = Fn10003(m, b+304)
	a = m.M
	if bj != 0 {
		goto e
	}
	goto d
L:
	if ax == 0 {
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	bl = Fn10003(m, b+256)
	a = m.M
	if bl == 0 {
		goto b
	}
	goto e
H:
	i = base.I32_trunc_sat_f64_u(dE)
	goto I
l:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c4
	Fn9162(m, b+1040, b+240, 308680, 3592536)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto K
p:
	k = base.I32_trunc_sat_f64_u(dG)
	goto q
h:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dg
	Fn9162(m, b+1040, b+160, 267904, 3592680)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto s
i:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dm
	S = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dn == 7 {
		goto M
	}
	n = S
N:
	if n == 0 {
		o = S
		goto O
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bx
O:
	if o == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != o {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + by
	U = t & 65535
	V = U << 3
	do = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = do
	dJ = *(*float64)(unsafe.Add(a, uint32(T+V+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dJ
n:
	y = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	aE = 4683275220511883264
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dr
	Fn9870(m, b+1040, b+64, b+48, b+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = du
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if bB == 0 {
		goto u
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	Fn9166(m, b+1120, b+16, 124256, b, 3592824, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
t:
	if aC == 0 {
		goto c
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dk
	bw = Fn10003(m, b+96)
	a = m.M
	if bw == 0 {
		goto c
	}
	goto i
M:
	n = base.I32_trunc_sat_f64_u(dI)
	goto N
m:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	Fn9162(m, b+1040, b+80, 307744, 3592752)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aJ, b, aK, aL, y, d, e, aM, f, q, aN, z, A, B, aO, C int32
	var g, aP, h, r, aQ, D, E, F, aR, G, aS, H, i, aT, j, s int32
	var aU, I, J, K, aV, aW, L, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, N, k, a8, l, t, a9, O, P, Q, ba, bb, R, n, S int32
	var o, bc, p, u, bd, T, U, V, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq int32
	var c, br, bs, bt, bu, W, X, bv, bw, bx, by, bz, bA, bB, v, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, w, bL, bM, bN, Y, bO, bP, Z int64
	var bQ, bR, aa, ab, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, b7, ac, ad, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, ae, af, cu, cv int64
	var cw, cx, cy, cz, cA, cB, ag, cC, cD, ah, ai, cE, cF, cG, cH, cI int64
	var cJ, x, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aj, ak, cT, cU, cV int64
	var cW, al, am, cX, cY, cZ, c0, c1, c2, c3, c4, an, c5, c6, ao, ap int64
	var aq, ar, c7, c8, c9, da, db, dc, dd, de, as, at, df, dg, dh, di int64
	var dj, dk, dl, dm, au, av, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, aw, ax, dB, dC int64
	var dD, dE, dF, dG, dH, dI, ay, az, dJ, aA, aB, aC, aD, dK, dL, aE float64
	var aF, aG, dM, dN, dO, aH, aI float64
	aJ = m.G0
	b = aJ - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+1232)) < 131073 {
		goto d
	}
	Fn8678(m, b+1232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	c = 0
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
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if br == 7 {
		goto s
	}
	e = y
t:
	if e == 0 {
		f = y
		goto u
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aM
u:
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[7])))
	if int32(uint32(q)>>16) != f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	z = d + aN
	A = q & 65535
	B = A << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	dE = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dE
v:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bw
	C = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l3)))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bx == 7 {
		goto w
	}
	g = C
x:
	if g == 0 {
		h = C
		goto y
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aP
y:
	if h == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[8])))
	if int32(uint32(r)>>16) != h {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	D = d + aQ
	E = r & 65535
	F = E << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	G = D + F + r&65528 + 8
	v = by
z:
	dG = *(*float64)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = v
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bG
	Fn9870(m, b+992, b+880, b+864, b+848)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	H = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l3)))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bH == 7 {
		goto A
	}
	i = H
B:
	if i == 0 {
		j = H
		goto C
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aT
C:
	if j == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[9])))
	if int32(uint32(s)>>16) != j {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	I = d + aU
	J = s & 65535
	K = J << 3
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bI
	dI = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dI
D:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = w
	bL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bL
	if 1 < uint64(w+-1) {
		goto E
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto h
	}
b:
	N = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cG == 7 {
		goto F
	}
	k = N
G:
	if k == 0 {
		l = N
		goto H
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = a8
H:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[10])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	O = d + a9
	P = t & 65535
	Q = P << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cH
	dL = *(*float64)(unsafe.Add(a, uint32(O+Q+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dL
I:
	x = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = x
	cK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cK
	if 1 < uint64(x+-1) {
		goto J
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto j
	}
k:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bq == 0 {
		goto K
	}
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 3280
	return
a:
	return
s:
	e = base.I32_trunc_sat_f64_u(dD)
	goto t
e:
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bu
	Fn9162(m, b+992, b+912, 455032, 4191504)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto v
w:
	g = base.I32_trunc_sat_f64_u(dF)
	goto x
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
	Fn9162(m, b+992, b+896, 455776, 4191576)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	G = b + 992
	v = bB
	goto z
A:
	i = base.I32_trunc_sat_f64_u(dH)
	goto B
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bK
	Fn9162(m, b+992, b+832, 214592, 4191648)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto D
h:
	L = d + l1
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	dJ = *(*float64)(unsafe.Add(a, uint32(L)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = dJ
	if Y != 6 {
		goto L
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	Fn8778(m, b+976, b+688)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(Z+-1) {
		goto M
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto l
	}
m:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ct
	Fn9878(m, b+992, b+544, b+528)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = af
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	Fn9870(m, b+992, b+512, b+496, b+480)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cz
N:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cB
O:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(ag+-1) {
		goto P
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto b
	}
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto R
	}
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ah
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	Fn10004(m, l0, b+448, b+432)
	a = m.M
	goto c
E:
	if w == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	aW = Fn10003(m, b+816)
	a = m.M
	if aW == 0 {
		goto b
	}
	goto h
L:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	Fn10157(m, b+1088, b+800, 96720, 6236664)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ca
	ce = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cf
	Fn9878(m, b+1024, b+784, b+768)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	Fn9876(m, b+1168, b+752, b+736, b+720, b+704)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto O
l:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aa
	Fn10157(m, b+1120, b+656, 96720, 4191720)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bU
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bZ
	Fn9878(m, b+1072, b+640, b+624)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	Fn9876(m, b+1152, b+608, b+592, b+576, b+560)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto N
M:
	if Z == 0 {
		goto m
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	aX = Fn10003(m, b+672)
	a = m.M
	if aX == 0 {
		goto m
	}
	goto l
P:
	if ag == 0 {
		goto b
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	a6 = Fn10003(m, b+464)
	a = m.M
	if a6 == 0 {
		goto b
	}
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
F:
	k = base.I32_trunc_sat_f64_u(dK)
	goto G
i:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	Fn9162(m, b+992, b+416, 214592, 4191792)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto I
j:
	R = d + l1
	aG = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = aG
	n = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = base.I64_extend_i32_u(n)
	if n == 0 {
		goto n
	}
	if n != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(aG) == 0 {
		goto n
	}
S:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cO
	S = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l3)))
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cP == 7 {
		goto T
	}
	o = S
U:
	if o == 0 {
		p = S
		goto V
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bc
V:
	if p == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[11])))
	if int32(uint32(u)>>16) != p {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	T = d + bd
	U = u & 65535
	V = U << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cQ
	dN = *(*float64)(unsafe.Add(a, uint32(T+V+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dN
W:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aj
	Fn10157(m, b+1136, b+368, 97528, 4191936)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cW
	Fn9878(m, b+1056, b+352, b+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if al == 0 {
		goto X
	}
	if al != 7 {
		goto p
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(dO) != 0 {
		goto p
	}
X:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = am
Y:
	if n != 6 {
		goto Z
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	Fn8778(m, b+944, b+208)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(an+-1) {
		goto aa
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto q
	}
r:
	au = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	Fn9870(m, b+992, b+96, b+80, b+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ds
ab:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = du
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bp == 0 {
		goto ad
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dy
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto c
J:
	if x == 0 {
		goto k
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cM
	bb = Fn10003(m, b+400)
	a = m.M
	if bb == 0 {
		goto k
	}
	goto j
n:
	Fn10017(m, 42, 97192)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	o = base.I32_trunc_sat_f64_u(dM)
	goto U
o:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	Fn9162(m, b+992, b+384, 214592, 4191864)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto W
p:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c0
	Fn9878(m, b+992, b+320, b+304)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c2
	goto Y
Z:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = as
	Fn10157(m, b+1008, b+288, 96720, 6236736)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dj
	Fn9876(m, b+1104, b+272, b+256, b+240, b+224)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ac
q:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	Fn10157(m, b+1040, b+176, 96720, 4192008)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ar
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dc
	Fn9876(m, b+992, b+160, b+144, b+128, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = de
	goto ab
aa:
	if an == 0 {
		goto r
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c6
	bi = Fn10003(m, b+192)
	a = m.M
	if bi == 0 {
		goto r
	}
	goto q
ad:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, be, bf, Z, c, g, bg, h, D, bh, aa, ab, ac, bi, bj int32
	var bk, ad, i, bl, j, E, bm, ae, af, ag, bn, ah, k, bo, l, F int32
	var bp, ai, aj, ak, bq, br, bs, bt, al, n, bu, o, G, bv, am, an int32
	var ao, bw, bx, ap, p, by, q, H, bz, aq, ar, as, bA, bB, at, r int32
	var bC, s, I, bD, au, av, aw, bE, bF, ax, t, bG, u, J, bH, ay int32
	var az, aA, bI, bJ, bK, aB, v, bL, w, K, bM, aC, aD, aE, bN, bO int32
	var bP, bQ, bR, aF, x, bS, y, L, bT, aG, aH, aI, bU, bV, bW, aJ int32
	var z, bX, A, N, bY, aK, aL, aM, bZ, b0, b1 int32
	var d, b2, b3, b4, b5, O, b6, b7, b8, b9, ca, B, cb, cc, cd, ce int64
	var cf, cg, aN, aO, ch, ci, cj, ck, aP, aQ, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, aR, aS, cx, cy, cz, cA, cB, cC, cD, cE int64
	var P, Q, aT, aU, cF, cG, cH, cI, cJ, cK, cL, cM, R, S, aV, aW int64
	var cN, cO, cP, cQ, aX, aY, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, aZ, a0, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, T, U, dj, dk, dl, dm, V, a1, dn, do, a2, dp int64
	var dq, dr, ds, dt, du, a3, a4, a5, a6, a7, a8, dv, W, a9, ba, bb int64
	var bc, dw, X, Y, dx, dy, dz, dA, dB, dC int64
	var dD, dE, dF, C, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR float64
	var dS, dT, dU, dV, dW, dX, e, f float64
	bd = m.G0
	b = bd - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(be-(b+896)) < 131073 {
		goto d
	}
	Fn8678(m, b+896)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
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
	Z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b2 == 7 {
		goto v
	}
	g = Z
w:
	if g == 0 {
		h = Z
		goto x
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = bg
x:
	if h == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(D)>>16) != h {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aa = c + bh
	ab = D & 65535
	ac = ab << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	dE = *(*float64)(unsafe.Add(a, uint32(aa+ac+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dE
y:
	O = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = O
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b6
	if O == 0 {
		goto f
	}
	if O != 7 {
		goto z
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(dF) == 0 {
		goto f
	}
z:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	Fn10157(m, b+864, b+624, 97528, 3108624)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ca
	C = *(*float64)(unsafe.Add(a, uint32(b)+864))
	B = *(*int64)(unsafe.Add(a, uint32(b)+872))
	Fn10157(m, b+832, b+608, 262944, 3108696)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cc
	if B != 1 {
		goto A
	}
	if base.F64_eq(C, float64(21)) != 0 {
		goto g
	}
h:
	al = 0
	dK = *(*float64)(unsafe.Add(a, uint32(l1)))
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct == 7 {
		goto B
	}
	n = al
C:
	if n == 0 {
		o = al
		goto D
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bu
D:
	if o == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[13])))
	if int32(uint32(G)>>16) != o {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	am = c + bv
	an = G & 65535
	ao = an << 3
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cu
	dL = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dL
E:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cy
	Fn9881(m, b+784, b+576, b+560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if B != 1 {
		goto F
	}
	if base.F64_eq(C, float64(140)) != 0 {
		goto j
	}
k:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = de
	aF = 0
	dU = *(*float64)(unsafe.Add(a, uint32(l1)))
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if df == 7 {
		goto G
	}
	x = aF
H:
	if x == 0 {
		y = aF
		goto I
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = bS
I:
	if y == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[14])))
	if int32(uint32(L)>>16) != y {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aG = c + bT
	aH = L & 65535
	aI = aH << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dg
	dV = *(*float64)(unsafe.Add(a, uint32(aG+aI+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dV
J:
	T = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dm
	Fn9870(m, b+752, b+528, b+512, b+496)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
K:
	V = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if base.I32_wrap_i64(V) == 0 {
		goto L
	}
	a1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	dn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a1
	Fn9166(m, b+880, b+192, 139872, b+176, 3109560, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dq
	aJ = 0
	dW = *(*float64)(unsafe.Add(a, uint32(l1)))
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dr == 7 {
		goto M
	}
	z = aJ
N:
	if z == 0 {
		A = aJ
		goto O
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = bX
O:
	if A == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[15])))
	if int32(uint32(N)>>16) != A {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aK = c + bY
	aL = N & 65535
	aM = aL << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ds
	dX = *(*float64)(unsafe.Add(a, uint32(aK+aM+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dX
P:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	e = *(*float64)(unsafe.Add(a, uint32(b)+784))
	a6 = V + -1
	if 3 < uint64(a6) {
		goto b
	}
	switch base.I32_wrap_i64(a6) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto Q
	}
	a7 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(a7) {
		goto R
	}
	a8 = a7
S:
	W = a8
n:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W
	f = *(*float64)(unsafe.Add(a, uint32(b)+848))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	ba = a9 + -1
	if 3 < uint64(ba) {
		goto c
	}
	switch base.I32_wrap_i64(ba) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto T
	}
	bb = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bb) {
		goto U
	}
	bc = bb
V:
	X = bc
o:
	Y = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	dx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	Fn9895(m, l0, b+144, b+128, b+112, 6, b+656)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
W:
	m.G0 = b + 2944
	return
a:
	return
v:
	g = base.I32_trunc_sat_f64_u(dD)
	goto w
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b5
	Fn9162(m, b+752, b+640, 245536, 3108552)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto y
L:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = 0
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto X
	}
	i = ad
Y:
	if i == 0 {
		j = ad
		goto Z
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bl
Z:
	if j == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(E)>>16) != j {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ae = c + bm
	af = E & 65535
	ag = af << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ce
	dH = *(*float64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dH
aa:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aN
	ah = 0
	dI = *(*float64)(unsafe.Add(a, uint32(l1)))
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ch == 7 {
		goto ab
	}
	k = ah
ac:
	if k == 0 {
		l = ah
		goto ad
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bo
ad:
	if l == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[17])))
	if int32(uint32(F)>>16) != l {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ai = c + bp
	aj = F & 65535
	ak = aj << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ci
	dJ = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dJ
ae:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	Fn9881(m, b+800, b+64, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto W
A:
	if base.I32_wrap_i64(B) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(C) != 21 {
		goto h
	}
	goto g
X:
	i = base.I32_trunc_sat_f64_u(dG)
	goto Y
p:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	Fn9162(m, b+752, b+96, 269856, 3108768)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aa
ab:
	k = base.I32_trunc_sat_f64_u(dI)
	goto ac
q:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	Fn9162(m, b+752, b+80, 244960, 3108840)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ae
B:
	n = base.I32_trunc_sat_f64_u(dK)
	goto C
i:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cw
	Fn9162(m, b+752, b+592, 244960, 3108912)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto E
j:
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	ap = 0
	dM = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto af
	}
	p = ap
ag:
	if p == 0 {
		q = ap
		goto ah
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = by
ah:
	if q == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[18])))
	if int32(uint32(H)>>16) != q {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aq = c + bz
	ar = H & 65535
	as = ar << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	dN = *(*float64)(unsafe.Add(a, uint32(aq+as+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dN
ai:
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	aT = 4688364997275811840
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aT
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Q
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aT
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cI
	Fn9876(m, b+752, b+464, b+448, b+432, b+416)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	at = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cJ == 7 {
		goto aj
	}
	r = at
ak:
	if r == 0 {
		s = at
		goto al
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bC
al:
	if s == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[19])))
	if int32(uint32(I)>>16) != s {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	au = c + bD
	av = I & 65535
	aw = av << 3
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	dP = *(*float64)(unsafe.Add(a, uint32(au+aw+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dP
am:
	R = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	Fn10157(m, b+752, b+384, 245384, 3109128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	ax = 0
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN == 7 {
		goto an
	}
	t = ax
ao:
	if t == 0 {
		u = ax
		goto ap
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bG
ap:
	if u == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[20])))
	if int32(uint32(J)>>16) != u {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ay = c + bH
	az = J & 65535
	aA = az << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cO
	dR = *(*float64)(unsafe.Add(a, uint32(ay+aA+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dR
aq:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	Fn10157(m, b+768, b+352, 3152, 3109272)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cY
	Fn9876(m, b+752, b+336, b+320, b+304, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c0
	aB = 0
	dS = *(*float64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 7 {
		goto ar
	}
	v = aB
as:
	if v == 0 {
		w = aB
		goto at
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bL
at:
	if w == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[21])))
	if int32(uint32(K)>>16) != w {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aC = c + bM
	aD = K & 65535
	aE = aD << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c2
	dT = *(*float64)(unsafe.Add(a, uint32(aC+aE+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dT
au:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aZ
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	Fn9881(m, b+752, b+256, b+240)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c8
	bP = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bP == 0 {
		goto av
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	Fn9166(m, b+816, b+224, 130592, b+208, 3109416, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto K
F:
	if base.I32_wrap_i64(B) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(C) != 140 {
		goto k
	}
	goto j
af:
	p = base.I32_trunc_sat_f64_u(dM)
	goto ag
r:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cE
	Fn9162(m, b+752, b+480, 265360, 3108984)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto ai
aj:
	r = base.I32_trunc_sat_f64_u(dO)
	goto ak
s:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cM
	Fn9162(m, b+752, b+400, 245368, 3109056)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto am
an:
	t = base.I32_trunc_sat_f64_u(dQ)
	goto ao
t:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cQ
	Fn9162(m, b+752, b+368, 245536, 3109200)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto aq
ar:
	v = base.I32_trunc_sat_f64_u(dS)
	goto as
u:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c4
	Fn9162(m, b+752, b+272, 244736, 3109344)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto au
av:
	Fn10017(m, 42, 96824)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	x = base.I32_trunc_sat_f64_u(dU)
	goto H
l:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = di
	Fn9162(m, b+752, b+544, 269936, 3109488)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto J
M:
	z = base.I32_trunc_sat_f64_u(dW)
	goto N
m:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	Fn9162(m, b+752, b+160, 269960, 3109632)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto P
b:
	W = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
Q:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
aw:
	dv = Fn9997(m, e)
	a = m.M
	W = dv
	goto n
R:
	a8 = 9221120237041090560
	goto S
c:
	X = a9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
T:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
ax:
	dw = Fn9997(m, f)
	a = m.M
	X = dw
	goto o
U:
	bc = 9221120237041090560
	goto V
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aA, b, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, q, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, r, j, a0, a1 int32
	var a2, a3, a4, a5, a6, e, g, s, t, a7, a8, u, a9, ba, v, bb int32
	var bc, k, l, bd, w, f, be, bf, x, bg, bh, bi, bj, y, d, bk int32
	var bl, z, bm, bn, bo, bp, bq, br, n, A, B, bs, bt, bu, bv, bw int32
	var c, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, C, D, E int64
	var F, bJ, bK, G, H, I, J, bL, bM, K, L, N, bN, O, P, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, h, Q, bW, bX, R, S, T, U, bY int64
	var bZ, b0, b1, V, W, X, Y, o, b2, Z, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, i, aa, cd, ce, cf, cg, ab, ac, ch, ci, cj, ck int64
	var cl, cm, ad, ae, cn, af, ag, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, ah, cA, cB, ai, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, aj, ak, al, am, cO, an, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, ao, ap, c2, c3, aq, ar, as, c4, at, c5 int64
	var c6, c7, au int64
	var c8, c9, av, aw, ax, da, p, db, dc, dd, de, df, dg, ay, az float64
	_ = aU
	aA = m.G0
	b = aA - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aB-(b+1280)) < 131073 {
		goto e
	}
	Fn8678(m, b+1280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = by
	Fn10157(m, b+1248, b+896, 97528, 5351208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bA
	aE = Fn10129(m, b+880, 102696, 19)
	a = m.M
	if aE == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bC
	Fn10157(m, b+1232, b+864, 133880, 5351280)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bE
	Fn10157(m, b+1216, b+848, 97528, 5351352)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bG
	aH = Fn10129(m, b+832, 97912, 20)
	a = m.M
	if aH == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bI
	Fn10157(m, b+1040, b+816, 133880, 5351424)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	Fn10157(m, b+1040, b+800, 131160, 5351496)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	aK = Fn10129(m, b+784, 127784, 1)
	a = m.M
	if aK == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	Fn10157(m, b+1040, b+768, 133880, 5351568)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = G
	Fn10157(m, b+1040, b+752, 127160, 5351640)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	Fn10157(m, b+1200, b+736, 97528, 5351712)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	aO = Fn10129(m, b+720, 102208, 10)
	a = m.M
	if aO == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(l1)
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	q = aP + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	c8 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = c8
	L = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = L
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
	Fn9940(m, b+1264, b+704, b+688)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if O == 0 {
		goto j
	}
	if O != 7 {
		goto f
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(c9) != 0 {
		goto f
	}
j:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = P
k:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	aT = Fn10129(m, b+640, 102208, 10)
	a = m.M
	if aT == 0 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	h = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aU = base.B2i32(h == 0)
	if h == 0 {
		goto l
	}
	if h != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(av) != 0 {
		goto g
	}
l:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Q
m:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b1
	Fn10157(m, b+1040, b+592, 133880, 5352072)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	Fn10157(m, b+1040, b+576, 127160, 5352144)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	Fn10157(m, b+1040, b+560, 368, 5352216)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = o
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b2
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if Z != 1 {
		goto n
	}
	if o != 1 {
		goto b
	}
	if base.F64_eq(aw, ax) != 0 {
		goto c
	}
b:
	ad = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ad
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = p
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	g = e + l1
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(s)
	t = e + s
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	db = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cn
	Fn10157(m, b+1040, b+400, 487464, 5352576)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = af
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	Fn10157(m, b+1152, b+384, 97528, 5352648)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cr
	u = 0
	a9 = Fn10129(m, b+368, 99680, 19)
	a = m.M
	if a9 == u {
		k = u
		goto h
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ct
	Fn10157(m, b+1136, b+352, 139696, 5352720)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	v = Fn10129(m, b+336, 124288, 3)
	a = m.M
	if v != 0 {
		k = v
		goto h
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cx
	Fn10157(m, b+1120, b+320, 139696, 5352792)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	bc = Fn10129(m, b+304, 123784, 5)
	a = m.M
	k = bc
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(k)
	l = Fn10106(m, 0, 2)
	a = m.M
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	dc = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	Fn10157(m, b+1040, b+288, 128032, 5352864)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	w = 3
	Fn9120(m, b+1104, w)
	a = m.M
	de = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	f = e + base.I32_trunc_sat_f64_u(de)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(cB)
	be = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(be)
	bf = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = dd
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if x != 0 {
		goto o
	}
	bg = Fn10115(m, 700856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bg)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	Fn9394(m, b+1040, b+272, 2461704, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
p:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cG
	Fn10112(m, l, 0, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+l))) = 1
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	Fn10157(m, b+1088, b+224, 97528, 5352936)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if cJ&4294967167 != 67 {
		goto q
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cL
r:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ak
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4694226631202439168
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = al
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = am
	Fn10143(m, b+1040, 3, b+960)
	a = m.M
	df = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	y = 4
	Fn9120(m, b+1056, y)
	a = m.M
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	d = e + base.I32_trunc_sat_f64_u(dg)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cO)
	bk = 18627
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bk)
	bl = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(bl)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694267175693713408
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = df
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = am
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	if z != 0 {
		goto s
	}
	bm = Fn10115(m, 700896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bm)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cR
	Fn9394(m, b+1040, b+192, 2461776, b+176)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
t:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	Fn9876(m, b+1040, b+160, b+144, b+128, b+112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	Fn10157(m, b+1040, b+96, 139696, 5353008)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	bq = Fn10129(m, b+80, 124288, 3)
	a = m.M
	if bq == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = p
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(br)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4683277419535138816
	Fn10056(m, l1)
	a = m.M
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = p
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ay = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = base.I64_extend_i32_u(n)
	if n == 0 {
		goto i
	}
	if n != 7 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		goto i
	}
v:
	A = 0
	B = Fn10106(m, A, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+B))) = A
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	Fn10157(m, b+1040, b+64, 143416, 5353080)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	az = base.F64_convert_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = az
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ar
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	Fn9212(m, b+1040, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = az
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = c7
	Fn9899(m, b+1040, b+16, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
w:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.G0 = b + 3328
	return
a:
	return
i:
	Fn10017(m, 42, 97192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bP
	Fn10157(m, b+1184, b+672, 111736, 5351784)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	Fn10157(m, b+1168, b+656, 97528, 5351856)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bT
	goto k
g:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	Fn10157(m, b+1040, b+624, 111736, 5351928)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	Fn10157(m, b+1040, b+608, 368, 5352000)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = T
	goto m
c:
	if h == 0 {
		goto d
	}
	if h != 7 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(av) == 0 {
		goto d
	}
y:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cc
	Fn10157(m, b+1040, b+480, 127168, 5352288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aa
	if i == 0 {
		goto d
	}
	if i != 7 {
		goto b
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(da) != 0 {
		goto b
	}
d:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cg
	Fn10157(m, b+1040, b+464, 133880, 5352360)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	Fn10157(m, b+1040, b+448, 131176, 5352432)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ci
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if a5 == 0 {
		goto x
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cm
	Fn9166(m, b+1040, b+432, 127168, b+416, 5352504, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto w
n:
	r = base.I32_wrap_i64(o)
	j = base.I32_wrap_i64(Z)
	if j&-129 != 67 {
		goto z
	}
	if r&-129 == 67 {
		goto A
	}
z:
	if j != r {
		goto b
	}
	if j != 4 {
		goto B
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b6
	a0 = Fn10146(m, b+544, b+528)
	a = m.M
	if a0 == 0 {
		goto c
	}
	goto b
B:
	if base.I32_trunc_sat_f64_u(aw) != base.I32_trunc_sat_f64_u(ax) {
		goto b
	}
	goto c
A:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ca
	a1 = Fn10130(m, b+512, b+496)
	a = m.M
	if a1 == 0 {
		goto b
	}
	goto c
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(x)
	goto p
q:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cN
	Fn9072(m, b+1040, b+208)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(z)
	goto t
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aJ, a, aK, aL, z, d, h, aM, i, t, aN, A, B, C, aO, D int32
	var aP, f, aQ, aR, E, j, aS, k, u, aT, F, G, H, aU, aV, I int32
	var l, aW, n, v, aX, J, K, L, aY, aZ, a0, a1, N, a2, a3, a4 int32
	var a5, w, O, a6, a7, a8, o, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, P, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx int32
	var c, by, bz, bA, bB, bC, p, bD, bE, Q, R, S, bF, T, bG, bH int64
	var bI, bJ, bK, bL, U, V, q, r, W, X, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, Y, bY, bZ, b0, b1, b2, Z, aa, b3, b4 int64
	var ab, b5, b6, b7, b8, b9, ca, cb, ac, ad, cc, cd, ce, cf, cg, ch int64
	var ae, e, ci, cj, ck, af, s, cl, cm, cn, co, cp, ag, ah, ai, aj int64
	var cq, cr, cs, ct, ak, cu, cv, al, cw, cx, cy, cz, am, cA, cB, an int64
	var ao, ap, aq, cC, cD, cE, cF, cG, cH, ar, as, cI, cJ, cK, cL, at int64
	var cM, cN, au, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, av, aw, x, c2, c3, ax, ay, az, aA, g, aB, c4, c5 int64
	var c6, aC, c7, aD, aE, aF, c8, c9, da, db, dc, dd, de, y, df, dg float64
	var aG, dh, aH, aI float64
	aJ = m.G0
	a = aJ - 3584
	m.G0 = a
	if 33030144 <= uint32(a+1536) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aK-(a+1536)) < 131073 {
		goto d
	}
	Fn8678(m, a+1536)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	z = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c6 = *(*float64)(unsafe.Add(b, uint32(l3)))
	by = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if by == 7 {
		goto q
	}
	h = z
r:
	if h == 0 {
		i = z
		goto s
	}
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(d+h)+6)))
	i = aM
s:
	if i == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(d+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(t)>>16) != i {
		goto e
	}
	aN = *(*int32)(unsafe.Add(b, uint32(d+h)+12))
	A = d + aN
	B = t & 65535
	C = B << 3
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(A+B+C&524224))))
	D = A + C + t&65528 + 8
	p = bz
t:
	aC = *(*float64)(unsafe.Add(b, uint32(D)))
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = p
	if p == 0 {
		goto f
	}
	if p != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		goto f
	}
u:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bE
	Fn10157(m, a+1488, a+880, 265600, 3916392)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = d + l1
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(f)+128)))
	R = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	c7 = *(*float64)(unsafe.Add(b, uint32(f)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = c7
	S = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = Q
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bF
	Fn9886(m, a+1280, a+864, a+848)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aD = base.F64_convert_i32_u(l1)
	T = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	if 1 < uint64(T+-1) {
		goto v
	}
	aE = *(*float64)(unsafe.Add(b, uint32(a)+1280))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto g
	}
h:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = e
	Fn8818(m, a+1344, a+496, a+480, a+464)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = aD
	ck = int64(*(*uint8)(unsafe.Add(b, uint32(f)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ck
	dg = *(*float64)(unsafe.Add(b, uint32(f)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = dg
	bd = 0
	be = *(*int32)(unsafe.Add(b, _consts[25]))
	bf = Fn10113(m, be+3192, bd)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1440)) = base.F64_convert_i32_u(bf)
	bg = *(*int32)(unsafe.Add(b, _consts[26]))
	if bg != 0 {
		aG = float64(87744)
		goto w
	}
	bh = Fn9340(m)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aG = base.F64_convert_i32_u(bh)
w:
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = aG
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = af
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = af
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cp
	Fn9128(m, a+1328, a+448, a+432, a+416, a+400)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+1336))
	if P == 81 {
		goto x
	}
	if P != 72 {
		goto y
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	bk = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(dh))+12))
	if bk == 0 {
		goto z
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ag
	Fn10157(m, a+1424, a+256, 97264, 3916752)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ai
	aj = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ai
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ct
	Fn9870(m, a+1456, a+240, a+224, a+208)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
A:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cx
i:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	if cQ&4294967167 != 67 {
		goto B
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cS
C:
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if cX&4294967167 != 67 {
		goto D
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cZ
j:
	av = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aw
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = 4691436208130097152
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = 4691437170202771456
	Fn10143(m, a+1296, 5, a+976)
	b = m.M
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ay
	az = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = az
	aA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aA
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = g
	aB = 7
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	Fn9118(m, a+960, a+64, a+48, a+32, a+16)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a))) = c5
	Fn10015(m, a)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	h = base.I32_trunc_sat_f64_u(c6)
	goto r
e:
	bA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bB
	Fn9162(m, a+1296, a+896, 444352, 3916320)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	D = a + 1296
	p = bC
	goto t
f:
	Fn10017(m, 42, 96968)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = 0
	c8 = *(*float64)(unsafe.Add(b, uint32(l3)))
	bI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if bI == 7 {
		goto E
	}
	j = E
F:
	if j == 0 {
		k = E
		goto G
	}
	aS = int32(*(*uint16)(unsafe.Add(b, uint32(d+j)+6)))
	k = aS
G:
	if k == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(d+k<<2&28)+uint32(_consts[27])))
	if int32(uint32(u)>>16) != k {
		goto k
	}
	aT = *(*int32)(unsafe.Add(b, uint32(d+j)+12))
	F = d + aT
	G = u & 65535
	H = G << 3
	bJ = int64(*(*uint8)(unsafe.Add(b, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bJ
	c9 = *(*float64)(unsafe.Add(b, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = c9
H:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = V
	q = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = q
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = q
	X = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = U
	bM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = X
	Fn9924(m, a+1296, a+800, a+784, a+768, a+752, a+736, a+720)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	I = 0
	da = *(*float64)(unsafe.Add(b, uint32(l3)))
	bQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if bQ == 7 {
		goto I
	}
	l = I
J:
	if l == 0 {
		n = I
		goto K
	}
	aW = int32(*(*uint16)(unsafe.Add(b, uint32(d+l)+6)))
	n = aW
K:
	if n == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(d+n<<2&28)+uint32(_consts[28])))
	if int32(uint32(v)>>16) != n {
		goto l
	}
	aX = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	J = d + aX
	K = v & 65535
	L = K << 3
	bR = int64(*(*uint8)(unsafe.Add(b, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bR
	db = *(*float64)(unsafe.Add(b, uint32(J+L+v&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = db
L:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bX
	aZ = Fn10129(m, a+688, 111728, 1)
	b = m.M
	if aZ == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = aD
	Y = int64(*(*uint8)(unsafe.Add(b, uint32(f)+144)))
	dc = *(*float64)(unsafe.Add(b, uint32(f)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bY
	Fn10157(m, a+1376, a+672, 441296, 3916608)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = b0
	Fn10157(m, a+1360, a+656, 441368, 3916680)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	o = a + 1360
m:
	ac = *(*int64)(unsafe.Add(b, uint32(o)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(o)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ad
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	cf = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ce
	Fn9870(m, a+1296, a+544, a+528, a+512)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ba == 0 {
		goto N
	}
	cg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ch
O:
	m.G0 = a + 3584
	return
v:
	if T == 0 {
		goto h
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bH
	aR = Fn10003(m, a+832)
	b = m.M
	if aR == 0 {
		goto h
	}
	goto g
E:
	j = base.I32_trunc_sat_f64_u(c8)
	goto F
k:
	bK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bL
	Fn9162(m, a+1296, a+816, 241168, 3916464)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto H
I:
	l = base.I32_trunc_sat_f64_u(da)
	goto J
l:
	bS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bT
	Fn9162(m, a+1296, a+704, 444080, 3916536)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto L
M:
	N = *(*int32)(unsafe.Add(b, uint32(a)+1512))
	if N != 72 {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = 1
	dd = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	a2 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(dd))))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = base.F64_convert_i32_u(a2)
	w = a + 1408
n:
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	de = *(*float64)(unsafe.Add(b, uint32(w)))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_add(de, float64(-1))
Q:
	if N != 195 {
		goto b
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	if b7 != 1 {
		goto b
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.F64_ge(y, float64(0)) == 0 {
		goto b
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	O = d + base.I32_trunc_sat_f64_u(df)
	a6 = *(*int32)(unsafe.Add(b, uint32(O)))
	if base.F64_lt(y, base.F64_convert_i32_s(a6)) == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(O+base.I32_trunc_sat_f64_u(y))+4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_convert_i32_u(a7)
	o = a + 1376
	goto m
P:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = b2
	Fn9872(m, a+1408, a+640)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	if base.I32_wrap_i64(Z) != 4 {
		goto R
	}
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aa
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b4
	ab = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aa
	Fn9070(m, a+1392, 1, a+608, a+592)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto Q
R:
	if Z == 1 {
		w = a + 1408
		goto n
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b6
	Fn9067(m, a+1296, a+624)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	w = a + 1296
	goto n
b:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cb
	Fn9869(m, a+1376, a+576, a+560)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = a + 1376
	goto m
N:
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(b, uint32(l0))) = ae
	goto O
o:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cP
	goto i
c:
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = at
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cN
	au = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = at
	Fn9179(m, a+1456, a+288, a+272)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto o
y:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cH
	Fn10157(m, a+1312, a+160, 97264, 6223632)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ar
	as = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ar
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cL
	Fn9870(m, a+1472, a+144, a+128, a+112)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
x:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cz
	Fn8778(m, a+1104, a+384)
	b = m.M
	am = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(am+-1) {
		goto S
	}
	aH = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto p
	}
	goto c
z:
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ak
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cv
	al = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ak
	Fn9192(m, a+1456, a+192, a+176)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto A
p:
	an = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = an
	Fn10157(m, a+1424, a+352, 97264, 3916824)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ap
	aq = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ap
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cF
	Fn9870(m, a+1456, a+336, a+320, a+304)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto o
S:
	if am == 0 {
		goto c
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cB
	bo = Fn10003(m, a+368)
	b = m.M
	if bo == 0 {
		goto c
	}
	goto p
B:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cU
	Fn9072(m, a+1296, a+96)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto C
D:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c1
	Fn9072(m, a+1296, a+80)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bz, b, bA, bB, af, c, i, bC, j, J, bD, ag, ah, ai, bE, aj int32
	var k, bF, l, K, bG, ak, al, am, bH, bI, bJ, bK, an, bL, bM, bN int32
	var ao, ap, n, bO, o, L, bP, aq, ar, as, bQ, bR, bS, at, p, bT int32
	var q, N, bU, au, av, aw, bV, bW, ax, r, bX, s, O, bY, ay, az int32
	var aA, bZ, b0, aB, aC, P, t, b1, b2, b3, b4, e, aD, b5, u, aE int32
	var aF, f, b6, aG, b7, b8, b9, ca, aH, v, cb, w, Q, cc, aI, aJ int32
	var aK, cd, ce, aL, x, cf, y, R, cg, aM, aN, aO, ch, aP, z, ci int32
	var A, S, cj, aQ, aR, aS, ck, cl, cm, aT, B, cn, C, T, co, aU int32
	var aV, aW, cp, cq, aX, D, cr, E, U, cs, aY, aZ, a0, ct, cu int32
	var d, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, a1, a2, cF, a3, cG int64
	var cH, a4, cI, cJ, cK, cL, cM, g, a5, cN, cO, cP, cQ, a6, a7, a8 int64
	var cR, cS, cT, cU, cV, cW, V, W, a9, F, ba, cX, cY, X, cZ, c0 int64
	var c1, c2, c3, c4, bb, bc, c5, c6, bd, c7, c8, c9, da, db, be, dc int64
	var dd, de, df, dg, bf, dh, di, dj, dk, dl, dm, dn, do, Y, Z, bg int64
	var G, bh, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, bi, bj int64
	var bk, bl, dB, dC, bm, dD, dE, dF, dG, bn, bo, dH, dI, dJ, dK, dL int64
	var dM, aa, ab, bp, H, bq, dN, dO, br int64
	var dP, dQ, dR, dS, dT, ac, dU, bs, h, I, ad, dV, dW, bt, bu, dX float64
	var dY, bv, ae, dZ, d0, d1, bw, bx, d2, d3, d4, d5, d6, d7, by, d8 float64
	var d9, ea, eb float64
	bz = m.G0
	b = bz - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bA-(b+896)) < 131073 {
		goto g
	}
	Fn8678(m, b+896)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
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
	af = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv == 7 {
		goto u
	}
	i = af
v:
	if i == 0 {
		j = af
		goto w
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = bC
w:
	if j == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[29])))
	if int32(uint32(J)>>16) != j {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	ag = c + bD
	ah = J & 65535
	ai = ah << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	dQ = *(*float64)(unsafe.Add(a, uint32(ag+ai+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dQ
x:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cA
	aj = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l1)))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cB == 7 {
		goto y
	}
	k = aj
z:
	if k == 0 {
		l = aj
		goto A
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = bF
A:
	if l == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[30])))
	if int32(uint32(K)>>16) != l {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	ak = c + bG
	al = K & 65535
	am = al << 3
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	dS = *(*float64)(unsafe.Add(a, uint32(ak+am+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dS
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	Fn10157(m, b+848, b+608, 125312, 3034608)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if cF != 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	dT = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(dT, float64(1))
D:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if bK != 195 {
		goto d
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cI != 1 {
		goto d
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_ge(ac, float64(0)) == 0 {
		goto d
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+880))
	an = c + base.I32_trunc_sat_f64_u(dU)
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(ac, base.F64_convert_i32_s(bL)) == 0 {
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(an+base.I32_trunc_sat_f64_u(ac))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	bs = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bs
	I = bs
E:
	if base.F64_ne(I, float64(61)) != 0 {
		bv = I
		goto F
	}
	a5 = 1
	ad = I
	ao = 1
G:
	ap = 0
	dV = *(*float64)(unsafe.Add(a, uint32(l1)))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cN == 7 {
		goto H
	}
	n = ap
I:
	if n == 0 {
		o = ap
		goto J
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bO
J:
	if o == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[31])))
	if int32(uint32(L)>>16) != o {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aq = c + bP
	ar = L & 65535
	as = ar << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cO
	dW = *(*float64)(unsafe.Add(a, uint32(aq+as+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dW
K:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a6
	Fn10157(m, b+864, b+512, 263400, 3034752)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(a8+-1) {
		goto L
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto e
	}
M:
	if ao == 0 {
		X = a5
		ae = ad
		goto f
	}
	bv = ad
F:
	if base.F64_eq(bv, float64(94)) != 0 {
		goto k
	}
b:
	aX = 0
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dJ == 7 {
		goto N
	}
	D = aX
O:
	if D == 0 {
		E = aX
		goto P
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = cr
P:
	if E == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[32])))
	if int32(uint32(U)>>16) != E {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aY = c + cs
	aZ = U & 65535
	a0 = aZ << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dK
	eb = *(*float64)(unsafe.Add(a, uint32(aY+a0+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = eb
m:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	bp = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bp
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	Fn9876(m, b+800, b+128, b+112, b+96, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
c:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	m.G0 = b + 2944
	return
a:
	return
u:
	i = base.I32_trunc_sat_f64_u(dP)
	goto v
h:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cy
	Fn9162(m, b+800, b+640, 45304, 3034464)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto x
y:
	k = base.I32_trunc_sat_f64_u(dR)
	goto z
i:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cE
	Fn9162(m, b+800, b+624, 245536, 3034536)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto B
C:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a3
	cG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cH
	a4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a3
	Fn9558(m, b+832, b+592, b+576)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto D
k:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c0
	ax = 0
	dZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 7 {
		goto Q
	}
	r = ax
R:
	if r == 0 {
		s = ax
		goto S
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bX
S:
	if s == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[33])))
	if int32(uint32(O)>>16) != s {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ay = c + bY
	az = O & 65535
	aA = az << 3
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c2
	d0 = *(*float64)(unsafe.Add(a, uint32(ay+aA+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d0
T:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bb
	b0 = 2
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[35]))))
	P = aB * 12
	t = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	if uint32(b1) <= uint32(t) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36]))) = t + aC
	b2 = *(*int32)(unsafe.Add(a, _consts[38]))
	b3 = 72
	*(*uint8)(unsafe.Add(a, uint32(b2+int32(uint32(t)>>4)))) = uint8(b3)
	e = t
V:
	aD = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = b5 + e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	aE = c + e
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = -536561674111000
	aF = 2
	Fn9120(m, b+800, aF)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c6
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	f = c + base.I32_trunc_sat_f64_u(d1)
	b6 = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b6)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4687735939185770496
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688306173403725824
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if aG != 0 {
		goto W
	}
	b7 = Fn10115(m, 265616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(b7)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	Fn9394(m, b+800, b+464, 2211720, b+448)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
X:
	da = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = db
	Fn10112(m, e, 1, b+432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(e)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	dc = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	Fn9870(m, b+720, b+416, b+400, b+384)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(bf+-1) {
		goto Y
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto b
	}
Z:
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dk
	aH = 0
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dl == 7 {
		goto aa
	}
	v = aH
ab:
	if v == 0 {
		w = aH
		goto ac
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = cb
ac:
	if w == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[40])))
	if int32(uint32(Q)>>16) != w {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + cc
	aJ = Q & 65535
	aK = aJ << 3
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dm
	d3 = *(*float64)(unsafe.Add(a, uint32(aI+aK+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d3
ad:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	bg = 4630404104378646528
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bg
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = G
	bh = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Z
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	Fn9876(m, b+800, b+336, b+320, b+304, b+288)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aL = 0
	d4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dr == 7 {
		goto ae
	}
	x = aL
af:
	if x == 0 {
		y = aL
		goto ag
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = cf
ag:
	if y == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[41])))
	if int32(uint32(R)>>16) != y {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + cg
	aN = R & 65535
	aO = aN << 3
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ds
	d5 = *(*float64)(unsafe.Add(a, uint32(aM+aO+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d5
ah:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dw
	aP = 0
	d6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dx == 7 {
		goto ai
	}
	z = aP
aj:
	if z == 0 {
		A = aP
		goto ak
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = ci
ak:
	if A == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[42])))
	if int32(uint32(S)>>16) != A {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aQ = c + cj
	aR = S & 65535
	aS = aR << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dy
	d7 = *(*float64)(unsafe.Add(a, uint32(aQ+aS+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d7
al:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn10157(m, b+800, b+240, 125312, 3035184)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bl
	dB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bk
	Fn9885(m, b+800, b+224, b+208)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+800))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bm != 1 {
		goto am
	}
	if base.F64_eq(by, float64(94)) != 0 {
		goto r
	}
	goto c
f:
	if base.I32_wrap_i64(X) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ae) != 94 {
		goto b
	}
	goto k
an:
	if base.I32_wrap_i64(g) != 1 {
		X = g
		ae = h
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) != 61 {
		X = g
		ae = h
		goto f
	}
	a5 = g
	ad = h
	ao = 0
	goto G
d:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cM
	Fn9869(m, b+816, b+560, b+544)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if g != 1 {
		goto an
	}
	I = h
	goto E
H:
	n = base.I32_trunc_sat_f64_u(dV)
	goto I
j:
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	Fn9162(m, b+800, b+528, 245536, 3034680)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto K
e:
	at = 0
	dX = *(*float64)(unsafe.Add(a, uint32(l1)))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cT == 7 {
		goto ao
	}
	p = at
ap:
	if p == 0 {
		q = at
		goto aq
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bT
aq:
	if q == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[43])))
	if int32(uint32(N)>>16) != q {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	au = c + bU
	av = N & 65535
	aw = av << 3
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cU
	dY = *(*float64)(unsafe.Add(a, uint32(au+aw+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = dY
ar:
	V = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = V
	a9 = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = F
	ba = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	Fn9876(m, b+800, b+48, b+32, b+16, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
L:
	if a8 == 0 {
		goto e
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cS
	bS = Fn10003(m, b+496)
	a = m.M
	if bS != 0 {
		goto M
	}
	goto e
ao:
	p = base.I32_trunc_sat_f64_u(dX)
	goto ap
s:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cW
	Fn9162(m, b+800, b+64, 265416, 3034824)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ar
Q:
	r = base.I32_trunc_sat_f64_u(dZ)
	goto R
n:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	Fn9162(m, b+800, b+480, 245184, 3034896)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto T
U:
	b4 = Fn10019(m, aC, 72)
	a = m.M
	e = b4
	goto V
W:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aG)
	goto X
Y:
	if bf == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	ca = Fn10003(m, b+368)
	a = m.M
	if ca == 0 {
		goto b
	}
	goto Z
aa:
	v = base.I32_trunc_sat_f64_u(d2)
	goto ab
o:
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	Fn9162(m, b+800, b+352, 265416, 3034968)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto ad
ae:
	x = base.I32_trunc_sat_f64_u(d4)
	goto af
p:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	Fn9162(m, b+800, b+272, 45304, 3035040)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto ah
ai:
	z = base.I32_trunc_sat_f64_u(d6)
	goto aj
q:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dA
	Fn9162(m, b+800, b+256, 245536, 3035112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto al
r:
	aT = 0
	d8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dD == 7 {
		goto as
	}
	B = aT
at:
	if B == 0 {
		C = aT
		goto au
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = cn
au:
	if C == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[44])))
	if int32(uint32(T)>>16) != C {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aU = c + co
	aV = T & 65535
	aW = aV << 3
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dE
	d9 = *(*float64)(unsafe.Add(a, uint32(aU+aW+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = d9
av:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bn
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dI
	Fn9881(m, b+800, b+176, b+160)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto c
am:
	if base.I32_wrap_i64(bm) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(by) != 94 {
		goto c
	}
	goto r
as:
	B = base.I32_trunc_sat_f64_u(d8)
	goto at
t:
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dG
	Fn9162(m, b+800, b+192, 227976, 3035256)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto av
N:
	D = base.I32_trunc_sat_f64_u(ea)
	goto O
l:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dM
	Fn9162(m, b+800, b+144, 265416, 3035328)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, b, aK, aL, c, j, aM, o, aN, aO, aP, aQ, E, F, aR, aS int32
	var aT, aU, v, aV, G, h, H, I, aW, aX, J, f, aY, aZ, K, a0 int32
	var a1, a2, a3, L, w, e, N, a4, a5, O, a6, x, a7, a8, a9, P int32
	var ba, bb, Q, R, bc, bd, be, bf, bg, S, y, bh, T, i, bi, bj int32
	var U, bk, bl, V, g, bm, bn, W, bo, bp, bq, br, p, X, q, bs int32
	var bt, bu, bv, bw int32
	var d, Y, Z, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, r int64
	var aa, ab, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ac, ad, ae, af, bS int64
	var bT, bU, ag, bV, bW, bX, bY, bZ, b0, ah, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, z, ai, cc, cd, ce, cf, cg, ch, aj, ak, k int64
	var ci, cj, A, l, al, am, ck, cl, cm, cn, co, an, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, ao, ap, aq, cy, cz, cA, cB, ar, cC, cD, cE int64
	var as, cF, cG, cH, cI, cJ, cK, cL, cM, at, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, cW, cX, au, B, cY, av, cZ, c0, aw, s, ax, ay, t int64
	var c1, c2, c3, c4, az, aA, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, aB int64
	var dh, di, C, dj, n, dk, aC, dl, dm, dn, do, dp, dq, aD, aE, D float64
	var dr, aF, aG, ds, dt, du, dv, aH, aI, dw, dx, dy, dz, dA, u, dB float64
	var dC, dD float64
	aJ = m.G0
	b = aJ - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1216) {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-(b+1216)) < 131073 {
		goto h
	}
	Fn8678(m, b+1216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + l1
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	o = c + aM
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(o)+256)))
	dh = *(*float64)(unsafe.Add(a, uint32(o)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))))
	di = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	Fn9876(m, b+1120, b+752, b+736, b+720, b+704)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bC
	Fn10157(m, b+1104, b+688, 183536, 6060696)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bE
	Fn10157(m, b+1088, b+672, 111736, 6060768)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	Fn9900(m, b+1200, b+656, b+640)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	r = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(E)
	aa = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aa
	F = c + E
	dj = *(*float64)(unsafe.Add(a, uint32(F)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = n
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bJ
	Fn10157(m, b+976, b+624, 487464, 6060840)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bK
	dk = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dk
	if base.B2i32(r == 0) == 0 {
		goto i
	}
	aC = float64(0)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = n
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	Fn1976(m, b+1104, aS, b+608)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bN&4294967167 != 67 {
		goto k
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bP
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = af
	Fn10143(m, b+1072, 3, b+928)
	a = m.M
	v = Fn10106(m, 0, 2)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	Fn10157(m, b+1056, b+576, 128032, 6060912)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	G = 3
	Fn9120(m, b+1040, G)
	a = m.M
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	h = c + base.I32_trunc_sat_f64_u(dm)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(bU)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dl
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4695874592974045184
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(G)
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if I != 0 {
		goto m
	}
	aW = Fn10115(m, 888064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aW)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bX
	Fn9394(m, b+976, b+560, 2602032, b+544)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
n:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	Fn10112(m, v, 0, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+v))) = 1
	J = 4
	Fn9120(m, b+1024, J)
	a = m.M
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	f = c + base.I32_trunc_sat_f64_u(dn)
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4695873974498754560
	do = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = do
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(b0)
	aZ = 1864
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(aZ)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if K != 0 {
		goto o
	}
	a0 = Fn10115(m, 888104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(a0)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b3
	Fn9394(m, b+976, b+512, 2602104, b+496)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
p:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cb
	Fn9876(m, b+976, b+480, b+464, b+448, b+432)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = r
	ai = r & 4294967295
	if ai == 72 {
		goto q
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	Fn9115(m, b+1184, b+416)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	Fn10116(m, b+400)
	a = m.M
q:
	L = base.I32_trunc_sat_f64_u(C)
	w = c + L
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	e = 0
	aj = cg
	aD = dp
	ak = ch
	aE = dq
r:
	if ai != 72 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N <= e {
		goto b
	}
	if uint32(N) <= uint32(e) {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(a4) <= uint32(e) {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+a5+e<<3)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = k
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = B
	cY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	if base.I32_wrap_i64(B) != 0 {
		aw = B
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(L)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = av
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	Fn9424(m, b+1152, b+128, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	aw = c0
u:
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	p = e + 1
	s = aw
	u = dA
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = n
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	q = c + X
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ax
	dB = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = u
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))))
	dC = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ay
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ax
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	Fn9876(m, b+976, b+112, b+96, b+80, b+64)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c6
	Fn9900(m, b+1008, b+48, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bu != 7 {
		goto v
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(dD) == 0 {
		goto w
	}
v:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn600(m, b+976, bv, b+16, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dc
x:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	aB = 37
	e = p
	aj = aB
	aD = base.F64_convert_i32_u(X)
	ak = aB
	aE = n
	goto r
a:
	return
i:
	aC = base.F64_convert_i32_u(base.B2i32(r != 7) | base.B2i32(base.I32_trunc_sat_f64_u(C) != 0))
	goto j
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	Fn9072(m, b+976, b+592)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(K)
	goto p
c:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = au
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aD
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cm != 0 {
		goto y
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(ds) == 0 {
		goto z
	}
y:
	Fn10117(m)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = co
	Fn9116(m, b+976, b+352)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
z:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	R = c + Q
	dt = *(*float64)(unsafe.Add(a, uint32(R)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = dt
	an = int64(*(*uint8)(unsafe.Add(a, uint32(R)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cp
	Fn10157(m, b+976, b+336, 487464, 6061632)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = n
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cq
	du = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = du
	dv = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(dv) != 0 {
		goto A
	}
	aH = float64(0)
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bd == 7 {
		goto C
	}
	aI = float64(1)
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aI
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	Fn1976(m, b+1104, be, b+320)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if ct&4294967167 != 67 {
		goto E
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cv
F:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4695878578703695872
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4681425292198150144
	S = b + 976
	Fn10143(m, S, 3, b+800)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cz
	y = Fn10106(m, 0, 2)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cB
	Fn10157(m, S, b+288, 128032, 6061704)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ar
	cC = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cC
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	T = 3
	Fn9120(m, b+976, T)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cE
	dx = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	i = c + base.I32_trunc_sat_f64_u(dx)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(ar)
	bi = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bi)
	bj = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dw
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if U != 0 {
		goto G
	}
	bk = Fn10115(m, 888432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bk)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = as
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	Fn9394(m, b+976, b+272, 2602392, b+256)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
H:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cJ
	Fn10112(m, y, 0, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+y))) = 1
	V = 4
	Fn9120(m, b+976, V)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cL
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	g = c + base.I32_trunc_sat_f64_u(dy)
	bm = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bm)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4695878028947881984
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = dz
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cM)
	bn = 1864
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(bn)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_convert_i32_u(y)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if W != 0 {
		goto I
	}
	bo = Fn10115(m, 888472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bo)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	Fn9394(m, b+976, b+224, 2602464, b+208)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
J:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	Fn9876(m, b+976, b+192, b+176, b+160, b+144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.G0 = b + 3264
	return
s:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cj
	Fn9207(m, b+976, b+384)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+984))
	D = *(*float64)(unsafe.Add(a, uint32(b)+976))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	x = c + base.I32_trunc_sat_f64_u(dr)
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(a7) < 3 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(a8) <= 2 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+a9)+16))
	if l == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(l) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = l
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if 1 < uint64(am+-1) {
		goto L
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+864))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		p = e
		s = A
		u = D
		goto e
	}
	goto b
t:
	if k&4398046511104 != 0 {
		O = b + 976
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
f:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = al
	goto g
K:
	if l&4398046511104 != 0 {
		P = b + 864
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
L:
	if am == 0 {
		p = e
		s = A
		u = D
		goto e
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cl
	ba = Fn10003(m, b+368)
	a = m.M
	if ba == 0 {
		p = e
		s = A
		u = D
		goto e
	}
	goto b
A:
	aH = float64(1)
	goto B
C:
	aI = aH
	goto D
E:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	Fn9072(m, b+976, b+304)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(U)
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(W)
	goto J
w:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = de
	goto x
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aA, a, aB, aC, aD, aE, aF, aG, t, aH, aI, u, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, v, aR, aS, aT, aU, q, d, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, w, x, y, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg int32
	var c, bh, bi, r, bj, bk, z, bl, bm, bn, bo, A, j, bp, bq, br int64
	var bs, bt, bu, bv, bw, B, bx, e, C, D, E, by, bz, bA, bB, bC int64
	var bD, F, G, bE, bF, bG, bH, H, k, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, I, bQ, f, J, K, L, bR, bS, bT, bU, i, N, O, bV, bW int64
	var bX, P, Q, bY, bZ, b0, b1, b2, b3, b4, b5, R, S, b6, b7, b8 int64
	var b9, T, U, ca, cb, V, cc, s, cd, ce, cf, W, l, X, Y, cg int64
	var ch, ci, n, cj, ck, cl, cm, cn, co, cp, cq, cr, Z, aa, ab, g int64
	var ac, ad, ae, cs, ct, cu, cv, cw, cx, af, ag, ah, cy, cz, ai, cA int64
	var aj, o, ak, al, cB, cC, cD, p, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, am, an, ao, h, ap, aq, ar, cN, cO, cP, cQ, cR, cS int64
	var cT, as, cU, cV, cW, at, au, cX, cY, cZ, av, c0, aw, ax, c1, c2 float64
	var c3, c4, c5, c6, ay, az, c7, c8, c9 float64
	aA = m.G0
	a = aA - 3968
	m.G0 = a
	if 33030144 <= uint32(a+1888) {
		goto e
	}
	aB = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aB-(a+1888)) < 131073 {
		goto e
	}
	Fn8678(m, a+1888)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	c = 0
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
	bh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bi
	Fn8719(m, a+3952, a+1072)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cT = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	if base.F64_eq(cT, float64(0)) != 0 {
		goto o
	}
	r = int64(*(*uint32)(unsafe.Add(b, uint32(l3)+8)))
	if r == 72 {
		goto p
	}
	bj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bk
	Fn9872(m, a+3952, a+1024)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	as = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	z = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	if z == 1 {
		goto q
	}
	if base.I32_wrap_i64(z) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto d
	}
f:
	bC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bD
	Fn9872(m, a+3952, a+1008)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	F = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = F
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = 4613937818241073152
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = G
	if F == G {
		au = at
		goto g
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bH
	aO = Fn10149(m, a+992, a+976)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 1 {
		goto h
	}
r:
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	d = q + l1
	cZ = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = cZ
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = i
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = N
	O = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = i
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bW
	Fn9876(m, a+1856, a+960, a+944, a+928, a+912)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = P
	Q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Q
	bY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = P
	Fn9878(m, a+1840, a+896, a+880)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b3
	Fn2282(m, a+3952, l1, a+864, a+848)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	av = base.F64_convert_i32_u(l1)
	if r != 72 {
		goto s
	}
	c0 = *(*float64)(unsafe.Add(b, uint32(l3)))
	aY = *(*int32)(unsafe.Add(b, uint32(q+base.I32_trunc_sat_f64_u(c0))))
	ax = base.F64_convert_i32_u(aY)
t:
	if base.F64_gt(ax, float64(1)) != 0 {
		goto i
	}
c:
	if r != 72 {
		goto j
	}
	c6 = *(*float64)(unsafe.Add(b, uint32(l3)))
	a9 = *(*int32)(unsafe.Add(b, uint32(q+base.I32_trunc_sat_f64_u(c6))))
	az = base.F64_convert_i32_u(a9)
u:
	if base.F64_eq(az, float64(3)) != 0 {
		goto k
	}
b:
	cR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cS
	m.G0 = a + 3968
	return
a:
	return
h:
	aQ = *(*int32)(unsafe.Add(b, _consts[0]))
	v = aQ + l1
	H = int64(*(*uint8)(unsafe.Add(b, uint32(v)+32)))
	cX = *(*float64)(unsafe.Add(b, uint32(v)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = cX
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bK
	Fn9870(m, a+1840, a+272, a+256, a+240)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if bL&4294967167 != 67 {
		goto v
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bN
w:
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = 4692483080638693376
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bQ
	cY = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = I
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = f
	Fn10143(m, a+1824, 3, a+1552)
	b = m.M
	J = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = f
	K = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f
	L = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = f
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bS
	Fn9118(m, a+1536, a+208, a+192, a+176, a+160)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bU
	Fn10015(m, a+144)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_gt(au, float64(3)) == 0 {
		goto r
	}
	goto h
d:
	aI = *(*int32)(unsafe.Add(b, _consts[0]))
	u = aI + l1
	A = int64(*(*uint8)(unsafe.Add(b, uint32(u)+32)))
	cV = *(*float64)(unsafe.Add(b, uint32(u)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = cV
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = br
	Fn9870(m, a+1840, a+128, a+112, a+96)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if bs&4294967167 != 67 {
		goto x
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bu
y:
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = 4692482530882879488
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bx
	cW = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = B
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = e
	Fn10143(m, a+1824, 3, a+1680)
	b = m.M
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = e
	D = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = e
	E = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	by = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bz
	Fn9118(m, a+1664, a+64, a+48, a+32, a+16)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a))) = bB
	Fn10015(m, a)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bo
	Fn2282(m, a+3952, l1, a+1056, a+1040)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
p:
	aF = 0
	aG = *(*int32)(unsafe.Add(b, _consts[0]))
	cU = *(*float64)(unsafe.Add(b, uint32(l3)))
	t = *(*int32)(unsafe.Add(b, uint32(aG+base.I32_trunc_sat_f64_u(cU))))
	if t == aF {
		goto d
	}
	au = base.F64_convert_i32_u(t)
	goto g
q:
	if base.F64_ne(as, float64(0)) != 0 {
		goto f
	}
	goto d
x:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bw
	Fn9072(m, a+3952, a+80)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto y
v:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bP
	Fn9072(m, a+3952, a+224)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto w
k:
	ag = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ag
	ah = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ah
	cy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ah
	Fn9878(m, a+3952, a+512, a+496)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3960)))
	if ai == 0 {
		goto z
	}
	if ai&4294967167 != 67 {
		goto l
	}
	goto b
A:
	if base.I32_wrap_i64(af) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ay) != 3 {
		goto b
	}
	goto k
j:
	cw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cx
	Fn9872(m, a+3952, a+528)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	af = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	if af != 1 {
		goto A
	}
	az = ay
	goto u
i:
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = T
	U = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = U
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = T
	Fn9878(m, a+1808, a+784, a+768)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = V
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cc
	if base.I32_wrap_i64(V) != 0 {
		goto B
	}
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto c
	}
B:
	c2 = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	w = base.I32_trunc_sat_f64_u(c2)
	s = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1816)))
	if s != 2 {
		goto C
	}
	if w == 0 {
		goto c
	}
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 2
	x = base.I32_wrap_i64(s)
	y = base.B2i32(uint32(x&-5) < 3) | base.B2i32(x&-129 == 67)
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(y)
	if y != 0 {
		goto m
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ce
	Fn8719(m, a+3952, a+752)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	if base.F64_ne(c3, float64(0)) != 0 {
		goto m
	}
	if s != 7 {
		goto c
	}
	if w != 0 {
		goto c
	}
m:
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = av
	cf = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cf
	c4 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = c4
	W = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	c5 = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = c5
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = l
	X = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = X
	Y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = W
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l
	ch = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ch
	Fn9876(m, a+1792, a+736, a+720, a+704, a+688)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = n
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cm
	Fn9870(m, a+1776, a+672, a+656, a+640)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if cn&4294967167 != 67 {
		goto D
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cp
E:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aa
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ab
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = 4692484592467181568
	Fn10143(m, a+1744, 3, a+1328)
	b = m.M
	ac = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g
	ad = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = g
	ae = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = g
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ct
	Fn9118(m, a+1312, a+608, a+592, a+576, a+560)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cv
	Fn10015(m, a+544)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = b9
	a0 = Fn10149(m, a+816, a+800)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 1 {
		goto j
	}
	goto i
s:
	b4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b5
	Fn9872(m, a+3952, a+832)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	R = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = R
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = 4607182418800017408
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = S
	if R != S {
		goto F
	}
	ax = aw
	goto t
D:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cr
	Fn9072(m, a+3952, a+624)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto E
l:
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = av
	cA = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = cA
	c8 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = c8
	aj = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	c9 = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1824)) = c9
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = o
	ak = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ak
	al = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aj
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = o
	cC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	cD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cC
	Fn9876(m, a+1792, a+480, a+464, a+448, a+432)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cH
	Fn9870(m, a+1776, a+416, a+400, a+384)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if cI&4294967167 != 67 {
		goto G
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = cK
n:
	am = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ao
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = 4692485417100902400
	Fn10143(m, a+1744, 3, a+1152)
	b = m.M
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = h
	aq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = h
	ar = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cO
	Fn9118(m, a+1136, a+352, a+336, a+320, a+304)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cQ
	Fn10015(m, a+288)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	if base.I32_trunc_sat_f64_u(c7) == 0 {
		goto b
	}
	goto l
G:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cM
	Fn9072(m, a+3952, a+368)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bd, b, be, bf, bg, bh, bi, X, c, j, bj, k, C, bk, Y, Z int32
	var aa, bl, bm, bn, bo, bp, bq, ab, br, bs, ac, bt, bu, bv, D, bw int32
	var bx, ad, l, by, n, E, bz, ae, af, ag, bA, bB, bC, ah, o, bD int32
	var p, F, bE, ai, aj, ak, bF, bG, al, q, bH, r, G, bI, am, an int32
	var ao, bJ, bK, ap, s, bL, t, H, bM, aq, ar, as, bN, bO, bP, at int32
	var u, bQ, v, I, bR, au, av, aw, bS, bT, ax, w, bU, x, J, bV int32
	var ay, az, aA, bW, bX, bY, bZ, b0 int32
	var d, aB, b1, b2, aC, e, b3, b4, aD, aE, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, aF, aG, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var aH, y, cp, cq, cr, aI, cs, ct, aJ, z, cu, cv, cw, aK, cx, cy int64
	var cz, cA, aL, g, aM, cB, cC, cD, cE, cF, cG, cH, cI, K, L, aN int64
	var aO, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, N, O, aP, aQ, cT int64
	var cU, cV, cW, cX, cY, cZ, c0, P, Q, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, R, S, aR, aS, db, dc, aT, dd, de, df, dg, dh, di int64
	var dj, dk, T, U, aU, aV, dl, dm, dn, do, dp, dq, dr, ds, V, W int64
	var dt, du, dv, dw, dx, dy, aW, aX, h, aY, aZ, a0, a1, dz, dA int64
	var dB, f, dC, dD, dE, a2, A, dF, a3, a4, B, dG, a5, a6, a7, i float64
	var a8, a9, dH, dI, ba, dJ, dK, dL, dM, dN, dO, bb, bc, dP, dQ, dR float64
	var dS float64
	_ = bw
	bd = m.G0
	b = bd - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(be-(b+1104)) < 131073 {
		goto f
	}
	Fn8678(m, b+1104)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aB == d {
		goto g
	}
	if aB != 7 {
		goto w
	}
	dB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dB) == 0 {
		goto g
	}
w:
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b2
	Fn10157(m, b+1088, b+784, 130528, 3811056)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aC == 0 {
		goto h
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	f = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if aC != 7 {
		goto x
	}
	dC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		goto h
	}
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b4
	Fn10157(m, b+3152, b+768, 128088, 3811128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aD
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b6
	Fn10157(m, b+1040, b+752, 111688, 3811200)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ca
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cb == 7 {
		goto y
	}
	j = X
z:
	if j == 0 {
		k = X
		goto A
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bj
A:
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[53])))
	if int32(uint32(C)>>16) != k {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Y = c + bk
	Z = C & 65535
	aa = Z << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cc
	dE = *(*float64)(unsafe.Add(a, uint32(Y+aa+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dE
B:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cg
	Fn10157(m, b+1008, b+720, 111656, 3811344)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	Fn9870(m, b+3152, b+704, b+688, b+672)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = e
	if 1 < uint64(e+-1) {
		goto C
	}
	a2 = float64(0)
	if base.F64_gt(f, a2)|base.F64_lt(f, a2) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	A = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = A
	ab = c + l1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+48)))
	dF = *(*float64)(unsafe.Add(a, uint32(ab)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dF
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cr
	Fn9870(m, b+992, b+640, b+624, b+608)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aI+-1) {
		goto D
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		B = A
		goto b
	}
E:
	aX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aX
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aY
	aZ = 4691375734990569472
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	a1 = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	Fn9125(m, b+960, b+576, b+560, b+544, b+528)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dA
	Fn10015(m, b+512)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = B
	ac = c + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+64)))
	dG = *(*float64)(unsafe.Add(a, uint32(ac)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = dG
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cw
	Fn9870(m, b+880, b+496, b+480, b+464)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(aK+-1) {
		goto F
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto l
	}
	g = e
	i = f
c:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aM+-1) {
		goto G
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto m
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g
	if 1 < uint64(g+-1) {
		goto H
	}
	ba = float64(0)
	if base.F64_gt(i, ba)|base.F64_lt(i, ba) == 1 {
		goto n
	}
o:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(aT+-1) {
		goto I
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto e
	}
p:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = do
	ax = 0
	dR = *(*float64)(unsafe.Add(a, uint32(l3)))
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dp == 7 {
		goto J
	}
	w = ax
K:
	if w == 0 {
		x = ax
		goto L
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bU
L:
	if x == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[54])))
	if int32(uint32(J)>>16) != x {
		goto q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	ay = c + bV
	az = J & 65535
	aA = az << 3
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dq
	dS = *(*float64)(unsafe.Add(a, uint32(ay+aA+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dS
M:
	V = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	Fn9870(m, b+3152, b+32, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
N:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bY == 0 {
		goto O
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
P:
	m.G0 = b + 3168
	return
h:
	Fn10017(m, 42, 96968)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96968)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	j = base.I32_trunc_sat_f64_u(dD)
	goto z
i:
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	Fn9162(m, b+3152, b+736, 443768, 3811272)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto B
j:
	B = base.F64_convert_i32_u(l1)
	goto b
C:
	if e == 0 {
		goto k
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	bo = Fn10003(m, b+656)
	a = m.M
	if bo == 0 {
		goto k
	}
	goto j
D:
	if aI == 0 {
		B = A
		goto b
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ct
	bs = Fn10003(m, b+592)
	a = m.M
	if bs != 0 {
		goto E
	}
	B = A
	goto b
l:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	Fn10157(m, b+1024, b+432, 3152, 3811416)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	bw = base.B2i32(D == 1)
	if D == 1 {
		goto Q
	}
	a7 = f
R:
	if D == 1 {
		goto S
	}
	aL = e
T:
	g = aL
	i = a7
	goto c
F:
	if aK == 0 {
		g = e
		i = f
		goto c
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	bu = Fn10003(m, b+448)
	a = m.M
	if bu == 0 {
		g = e
		i = f
		goto c
	}
	goto l
Q:
	a7 = float64(1)
	goto R
S:
	aL = 2
	goto T
m:
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cE
	ad = 0
	dH = *(*float64)(unsafe.Add(a, uint32(l3)))
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cF == 7 {
		goto U
	}
	l = ad
V:
	if l == 0 {
		n = ad
		goto W
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = by
W:
	if n == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[55])))
	if int32(uint32(E)>>16) != n {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ae = c + bz
	af = E & 65535
	ag = af << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cG
	dI = *(*float64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dI
X:
	K = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = K
	aN = 4687716422854377472
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = L
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn9870(m, b+3152, b+384, b+368, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto d
G:
	if aM == 0 {
		goto d
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	bx = Fn10003(m, b+416)
	a = m.M
	if bx == 0 {
		goto d
	}
	goto m
U:
	l = base.I32_trunc_sat_f64_u(dH)
	goto V
r:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cI
	Fn9162(m, b+3152, b+400, 241168, 3811488)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto X
n:
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cO
	ah = 0
	dJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cP == 7 {
		goto Y
	}
	o = ah
Z:
	if o == 0 {
		p = ah
		goto aa
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bD
aa:
	if p == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[56])))
	if int32(uint32(F)>>16) != p {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ai = c + bE
	aj = F & 65535
	ak = aj << 3
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cQ
	dK = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dK
ab:
	N = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	aP = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aP
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	Fn9870(m, b+3152, b+304, b+288, b+272)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cW
	al = 0
	dL = *(*float64)(unsafe.Add(a, uint32(l3)))
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cX == 7 {
		goto ac
	}
	q = al
ad:
	if q == 0 {
		r = al
		goto ae
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bH
ae:
	if r == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[57])))
	if int32(uint32(G)>>16) != r {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	am = c + bI
	an = G & 65535
	ao = an << 3
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cY
	dM = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dM
af:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c4
	Fn9870(m, b+3152, b+240, b+224, b+208)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c6
	ap = 0
	dN = *(*float64)(unsafe.Add(a, uint32(l3)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c7 == 7 {
		goto ag
	}
	s = ap
ah:
	if s == 0 {
		t = ap
		goto ai
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bL
ai:
	if t == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[58])))
	if int32(uint32(H)>>16) != t {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aq = c + bM
	ar = H & 65535
	as = ar << 3
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c8
	dO = *(*float64)(unsafe.Add(a, uint32(aq+as+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dO
aj:
	R = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = R
	aR = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	Fn9870(m, b+3152, b+176, b+160, b+144)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto N
H:
	if g == 0 {
		goto o
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	bC = Fn10003(m, b+336)
	a = m.M
	if bC == 0 {
		goto o
	}
	goto n
Y:
	o = base.I32_trunc_sat_f64_u(dJ)
	goto Z
s:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cS
	Fn9162(m, b+3152, b+320, 444056, 3811560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ab
ac:
	q = base.I32_trunc_sat_f64_u(dL)
	goto ad
t:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c0
	Fn9162(m, b+3152, b+256, 443768, 3811632)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto af
ag:
	s = base.I32_trunc_sat_f64_u(dN)
	goto ah
u:
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = da
	Fn9162(m, b+3152, b+192, 444056, 3811704)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto aj
e:
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dg
	at = 0
	dP = *(*float64)(unsafe.Add(a, uint32(l3)))
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dh == 7 {
		goto ak
	}
	u = at
al:
	if u == 0 {
		v = at
		goto am
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bQ
am:
	if v == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[59])))
	if int32(uint32(I)>>16) != v {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	au = c + bR
	av = I & 65535
	aw = av << 3
	di = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = di
	dQ = *(*float64)(unsafe.Add(a, uint32(au+aw+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dQ
an:
	T = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = T
	aU = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	Fn9870(m, b+3152, b+96, b+80, b+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto p
I:
	if aT == 0 {
		goto e
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = de
	bP = Fn10003(m, b+128)
	a = m.M
	if bP != 0 {
		goto p
	}
	goto e
ak:
	u = base.I32_trunc_sat_f64_u(dP)
	goto al
v:
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dk
	Fn9162(m, b+3152, b+112, 444056, 3811776)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto an
J:
	w = base.I32_trunc_sat_f64_u(dR)
	goto K
q:
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	Fn9162(m, b+3152, b+48, 443768, 3811848)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto M
O:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto P
}
func Fn4578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, aJ, aK, f, j, w, o, aL, aM, x, aN, aO, k, p, aP int32
	var e, y, aQ, aR, aS, aT, aU, aV, aW, aX, z, aY, A, aZ, B, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, C int32
	var bg, D, h, bh, E, bi, bj, bk, bl, F, G, d, H, I, bm, bn int32
	var bo, bp, J, i, K, bq, br, bs int32
	var c, bt, bu, bv, L, bw, bx, by, bz, bA, bB, bC, bD, bE, N, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, O, P, Q, R, bN, t, S, T, U int64
	var V, bO, u, W, X, bP, bQ, bR, bS, q, bT, Y, Z, aa, ab, bU int64
	var bV, bW, bX, bY, bZ, r, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ac, ca, cb, ad, ae, af, ag, cc, cd, ce, cf, cg, ch, ah, ai, aj int64
	var ci, cj, ck, cl, cm, cn, co, s, cp, cq, cr, cs, ct, cu, cv, cw int64
	var ak, cx, cy, cz, cA, cB, cC, cD, cE, al, g, am, cF, cG, cH, cI int64
	var cJ, an, ao, ap, cK, cL, aq, ar, cM, cN, cO, cP, cQ, as, cR, cS int64
	var cT, at, cU, cV, cW, cX, cY, cZ, au, c0, c1, av, aw, c2, c3, c4 int64
	var ax, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, ay, dl, dm, dn int64
	var v, do, l, dp, az, aA, n, dq, aB, aC, dr, aD, aE, aF, aG, ds float64
	var dt, aH, du, dv, dw, dx, dy, dz float64
	aI = m.G0
	b = aI - 3392
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aJ-(b+1344)) < 131073 {
		goto e
	}
	Fn8678(m, b+1344)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	v = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	j = f + l1
	do = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = do
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bv
	Fn9120(m, b+1264, 2)
	a = m.M
	l = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	w = base.I32_trunc_sat_f64_u(l)
	o = f + w
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4659149736375222272
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aM)
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if x != 0 {
		goto q
	}
	aN = Fn10115(m, 685008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aN)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
	Fn9394(m, b+1120, b+896, 2442624, b+880)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
r:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	k = b + 1104
	p = b + 864
	aP = m.G0
	e = aP - 48
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if y == 6 {
		goto s
	}
	if y != 33 {
		goto t
	}
	bB = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bC
	Fn8721(m, e+32, e+16)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bE
	Fn8779(m, k, e)
	a = m.M
f:
	m.G0 = e + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(N+-1) {
		goto u
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(x)
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*float64)(unsafe.Add(a, uint32(p)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(dp))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[63]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(aS)>>4) & 1)
	goto f
t:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto f
g:
	Fn9120(m, b+1248, 4)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	Fn10157(m, b+1232, b+832, 376, 5234352)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bM
	Fn9306(m, b+1120, b+816, b+800)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	O = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	P = O + -1
	if 3 < uint64(P) {
		goto b
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto v
	}
	Q = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(Q) {
		goto w
	}
	R = Q
x:
	t = R
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	T = S + -1
	if 3 < uint64(T) {
		goto c
	}
	switch base.I32_wrap_i64(T) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto y
	}
	U = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(U) {
		goto z
	}
	V = U
A:
	u = V
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	Fn9895(m, b+1328, b+784, b+768, b+752, 2, b+1088)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bS
	Fn10157(m, b+1312, b+736, 430584, 5234424)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = q
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bT
	if q == 0 {
		goto k
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	z = base.I32_trunc_sat_f64_u(dq)
	if q != 7 {
		goto B
	}
	if z == 0 {
		goto k
	}
B:
	aY = 0
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	aZ = Fn10113(m, A+8242, aY)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(aZ)
	B = base.I32_wrap_i64(q)
	if B == 81 {
		goto C
	}
	if B != 72 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+z)+12))
	if a0 == 0 {
		goto E
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	Fn10157(m, b+1216, b+576, 269488, 5234568)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bX
	Fn9870(m, b+1120, b+560, b+544, b+528)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bZ
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(ak+-1) {
		goto G
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto m
	}
n:
	bd = Fn10113(m, A+8244, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(bd)
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = al
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	Fn2997(m, b+1120, b+336, l1, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
H:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	Fn10157(m, b+1296, b+240, 613808, 5237952)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = v
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cL
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))))
	aG = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = base.I64_extend_i32_u(C) & 255
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	Fn3492(m, b+1120, l1, b+224)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cN
	D = 3
	Fn9120(m, b+1120, D)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cP
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	h = f + base.I32_trunc_sat_f64_u(ds)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aG
	bh = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693533182962696192
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(C)
	dt = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dt
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cQ)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	if E != 0 {
		goto I
	}
	bi = Fn10115(m, 686416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(bi)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cT
	Fn9394(m, b+1120, b+208, 2444640, b+192)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
J:
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	Fn9876(m, b+1168, b+176, b+160, b+144, b+128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aF
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	Fn10157(m, b+1120, b+112, 593160, 5238024)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = av
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[64]))))
	aH = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = base.I64_extend_i32_u(F) & 255
	G = 5
	Fn9120(m, b+1120, G)
	a = m.M
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c3
	du = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	d = f + base.I32_trunc_sat_f64_u(du)
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(c4)
	H = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4693863036451028992
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = dv
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = aH
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(G)
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	if I != 0 {
		goto K
	}
	bm = Fn10115(m, 686456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bm)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	Fn9394(m, b+1120, b+96, 2444712, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
L:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = db
	Fn10157(m, b+1200, b+64, 427440, 5238096)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = df
	Fn9881(m, b+1120, b+48, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dh
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	di = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	J = 3
	Fn9120(m, l0, J)
	a = m.M
	dx = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = f + base.I32_trunc_sat_f64_u(dx)
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = dy
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dj)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(di)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = dw
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = dz
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	if K != 0 {
		goto M
	}
	bq = Fn10115(m, 686528)
	a = m.M
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(bq)
	dl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn9394(m, b+1120, b+16, 2444784, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
N:
	m.G0 = b + 3392
	return
u:
	if N == 0 {
		goto h
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bG
	aT = Fn10003(m, b+848)
	a = m.M
	if aT == 0 {
		goto h
	}
	goto g
b:
	t = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto i
v:
	if base.F64_ge(n, float64(0)) == 0 {
		goto O
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto b
	}
O:
	bN = Fn9997(m, n)
	a = m.M
	t = bN
	goto i
w:
	R = 9221120237041090560
	goto x
c:
	u = S<<43 | base.I64_extend_i32_u(w) | -2251799813685248
	goto j
y:
	if base.F64_ge(l, float64(0)) == 0 {
		goto P
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto c
	}
P:
	bO = Fn9997(m, l)
	a = m.M
	u = bO
	goto j
z:
	V = 9221120237041090560
	goto A
o:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cw
	goto l
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	Fn9051(m, b+1120, b+624, b+608, b+592)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cu
	goto o
k:
	Fn10017(m, 42, 97192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ah
	Fn10157(m, b+1120, b+464, 269488, 6282024)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = dr
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cm
	Fn9870(m, b+1120, b+448, b+432, b+416)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = co
	goto l
C:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b9
	Fn8778(m, b+1056, b+720)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ac+-1) {
		goto Q
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto p
	}
	goto d
E:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	Fn9187(m, b+1120, b+512, b+496, b+480)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b5
	goto F
p:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	Fn10157(m, b+1216, b+688, 269488, 5234640)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cf
	Fn9870(m, b+1120, b+672, b+656, b+640)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ch
	goto o
Q:
	if ac == 0 {
		goto d
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	a4 = Fn10003(m, b+704)
	a = m.M
	if a4 == 0 {
		goto d
	}
	goto p
m:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cE
	Fn2996(m, b+1120, l1, b+384, b+368, b+352)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto H
G:
	if ak == 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cy
	bb = Fn10003(m, b+400)
	a = m.M
	if bb == 0 {
		goto n
	}
	goto m
I:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto J
K:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	goto L
M:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(K)
	goto N
}
func Fn4651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aG, b, aH, aI, c, e, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, z int32
	var f, aS, g, o, aT, A, B, C, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var D, h, a2, i, p, a3, E, F, G, a4, a5, a6, H, j, a7, k int32
	var q, a8, I, J, K, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var L, l, bk, n, r, bl, N, O, P, bm, bn, bo int32
	var d, Q, bp, bq, br, R, bs, bt, S, T, U, V, bu, bv, bw, bx int64
	var W, X, Y, Z, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, aa, ab, ac, bQ, ad, bR, bS, bT, ae, bU int64
	var bV, af, ag, ah, ai, bW, bX, bY, bZ, b0, b1, aj, ak, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, s, t, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, u, v, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, al, am, cI, cJ, cK int64
	var cL, cM, cN, an, cO, ao, cP, cQ, cR, ap, cS, cT, aq, ar, w, x int64
	var cU, cV, cW, cX, cY, cZ, c0, c1, as, at, au, av, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, aw, ax, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, ay, az, dm, dn, do, dp, dq, dr, ds, dt int64
	var y, du, aA, aB, dv, dw, dx, dy, dz, aC, aD, dA, dB, dC, dD, dE float64
	var aE, aF, dF, dG float64
	aG = m.G0
	b = aG - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aH-(b+1264)) < 131073 {
		goto c
	}
	Fn8678(m, b+1264)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	y = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = y
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	du = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bp
	Fn10157(m, b+1216, b+1024, 455016, 4087176)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if aK != 6 {
		goto n
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = br
	Fn8778(m, b+1088, b+944)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(R+-1) {
		goto o
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto d
	}
e:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bF
	Fn9881(m, b+1072, b+848, b+832)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bH
p:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bJ
q:
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bL
	Fn8719(m, b+1072, b+816)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_eq(dv, float64(0)) != 0 {
		goto r
	}
	z = 0
	dw = *(*float64)(unsafe.Add(a, uint32(l3)))
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bM == 7 {
		goto s
	}
	f = z
t:
	if f == 0 {
		g = z
		goto u
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aS
u:
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[69])))
	if int32(uint32(o)>>16) != g {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + aT
	B = o & 65535
	C = B << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bN
	dx = *(*float64)(unsafe.Add(a, uint32(A+C+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dx
v:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aa
	Fn8719(m, b+1072, b+688)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.F64_eq(dy, float64(0)) != 0 {
		goto w
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bQ
	Fn10157(m, b+1072, b+576, 455872, 4087392)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bR
	if base.I32_wrap_i64(ad) != 6 {
		goto x
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	Fn8778(m, b+1056, b+480)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(ae+-1) {
		goto y
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto g
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cL
	Fn9870(m, b+1168, b+368, b+352, b+336)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
z:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cN
A:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	dE = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	Fn10157(m, b+1072, b+320, 455808, 4087536)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cP
	if base.I32_wrap_i64(ao) != 6 {
		goto B
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	Fn8778(m, b+1040, b+224)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ap+-1) {
		goto C
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto i
	}
j:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	Fn9870(m, b+1072, b+112, b+96, b+80)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = df
D:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dh
E:
	L = 0
	dF = *(*float64)(unsafe.Add(a, uint32(l3)))
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if di == 7 {
		goto F
	}
	l = L
G:
	if l == 0 {
		n = L
		goto H
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bk
H:
	if n == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[70])))
	if int32(uint32(r)>>16) != n {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + bl
	O = r & 65535
	P = O << 3
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	dG = *(*float64)(unsafe.Add(a, uint32(N+P+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dG
I:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dn
	Fn9881(m, b+1072, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto J
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 3312
	return
a:
	return
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	Fn10157(m, b+1120, b+1008, 96720, 6232128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Z
	by = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bB
	Fn9870(m, b+1200, b+992, b+976, b+960)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto q
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	Fn10157(m, b+1152, b+912, 96720, 4087248)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bx
	Fn9870(m, b+1184, b+896, b+880, b+864)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
o:
	if R == 0 {
		goto e
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	aL = Fn10003(m, b+928)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto d
r:
	H = 0
	dC = *(*float64)(unsafe.Add(a, uint32(l3)))
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cs == 7 {
		goto K
	}
	j = H
L:
	if j == 0 {
		k = H
		goto M
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a7
M:
	if k == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[71])))
	if int32(uint32(q)>>16) != k {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + a8
	J = q & 65535
	K = J << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ct
	dD = *(*float64)(unsafe.Add(a, uint32(I+K+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dD
N:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	Fn9870(m, b+1072, b+784, b+768, b+752)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cB
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto O
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cF
	Fn10004(m, l0, b+736, b+720)
	a = m.M
	goto b
s:
	f = base.I32_trunc_sat_f64_u(dw)
	goto t
f:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bP
	Fn9162(m, b+1072, b+704, 430904, 4087320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto v
w:
	D = 0
	dA = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cc == 7 {
		goto P
	}
	h = D
Q:
	if h == 0 {
		i = D
		goto R
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a2
R:
	if i == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[72])))
	if int32(uint32(p)>>16) != i {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + a3
	F = p & 65535
	G = F << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	dB = *(*float64)(unsafe.Add(a, uint32(E+G+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = dB
S:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = t
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	Fn9870(m, b+1072, b+656, b+640, b+624)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cl
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto T
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto b
x:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	Fn10157(m, b+1104, b+560, 96720, 6232200)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	Fn9876(m, b+1072, b+544, b+528, b+512, b+496)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cb
	goto A
g:
	af = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	Fn10157(m, b+1136, b+448, 96720, 4087464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b1
	Fn9876(m, b+1168, b+432, b+416, b+400, b+384)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto z
y:
	if ae == 0 {
		goto h
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	aX = Fn10003(m, b+464)
	a = m.M
	if aX == 0 {
		goto h
	}
	goto g
P:
	h = base.I32_trunc_sat_f64_u(dA)
	goto Q
m:
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cf
	Fn9162(m, b+1072, b+672, 456384, 4087752)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto S
T:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto b
K:
	j = base.I32_trunc_sat_f64_u(dC)
	goto L
l:
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cv
	Fn9162(m, b+1072, b+800, 435256, 4087824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto N
O:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	goto b
B:
	as = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = as
	Fn10157(m, b+1072, b+304, 96720, 6232272)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = au
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c7
	Fn9876(m, b+1072, b+288, b+272, b+256, b+240)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c9
	goto E
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn10157(m, b+1072, b+192, 96720, 4087608)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cZ
	Fn9876(m, b+1072, b+176, b+160, b+144, b+128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c1
	goto D
C:
	if ap == 0 {
		goto j
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	be = Fn10003(m, b+208)
	a = m.M
	if be == 0 {
		goto j
	}
	goto i
F:
	l = base.I32_trunc_sat_f64_u(dF)
	goto G
k:
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	Fn9162(m, b+1072, b+64, 435272, 4087680)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto I
J:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto b
}
func Fn4920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, b, bk, bl, K, d, o, bm, p, v, bn, L, N, O, bo, bp int32
	var bq, br, bs, bt, bu, bv, P, Q, R, bw, bx, by, bz, bA, S, T int32
	var U, V, W, X, bB, bC, Y, Z, aa, ab, ac, ad, bD, bE, ae, af int32
	var ag, ah, ai, aj, bF, bG, ak, al, am, an, ao, ap, bH, bI, bJ, bK int32
	var bL, bM, aq, q, bN, r, w, bO, ar, as, at, bP, bQ, au, bR, s int32
	var bS, av, bT, bU, bV, bW, bX int32
	var c, bY, bZ, b0, b1, aw, ax, b2, b3, ay, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, t, x, az, aA, ck, cl int64
	var cm, cn, y, co, cp, cq, cr, cs, ct, cu, cv, cw, z, cx, cy, cz int64
	var A, aB, aC, aD, cA, cB, cC, cD, cE, cF, aE, aF, cG, cH, cI, cJ int64
	var cK, cL, aG, aH, cM, cN, cO, cP, cQ, cR, aI, aJ, cS, cT, cU, cV int64
	var cW, cX, B, cY, cZ, c0, c1, c2, c3, c4, aK, c5, c6, c7, c8, c9 int64
	var da, db, dc, aL, dd, de, df, dg, dh, di, C, D, aM, aN, aO, dj int64
	var dk, aP, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, aQ int64
	var dG, dH, dI, dJ, i, aR, E, aS, aT, F, aU, aV, aW, aX, aY, dK float64
	var j, aZ, G, a0, a1, e, dL, k, a2, H, a3, a4, f, dM, l, a5 float64
	var I, a6, a7, g, dN, n, a8, J, a9, ba, h, u, bb, bc, bd, be float64
	var bf, bg, bh, bi, dO, dP, dQ, dR, dS float64
	bj = m.G0
	b = bj - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bk-(b+1104)) < 131073 {
		goto g
	}
	Fn8678(m, b+1104)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto s
	}
	o = K
t:
	if o == 0 {
		p = K
		goto u
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = bm
u:
	if p == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[73])))
	if int32(uint32(v)>>16) != p {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	L = d + bn
	N = v & 65535
	O = N << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bZ
	dH = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dH
v:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	Fn9881(m, b+1088, b+752, b+736)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if ay == 0 {
		goto i
	}
	if ay != 7 {
		goto w
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(dI) == 0 {
		goto i
	}
w:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b5
	Fn10157(m, b+1040, b+720, 266736, 3073632)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b9
	Fn10157(m, b+1008, b+704, 266752, 3073704)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	Fn10157(m, b+976, b+688, 266776, 3073776)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cj
	Fn9886(m, b+960, b+672, b+656)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	x = t & 4294967295
	if x != 4 {
		goto x
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = az
	aA = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aA
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	Fn9070(m, b+1072, 6, b+624, b+608)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	F = dJ
y:
	aU = float64(0)
	if base.F64_gt(F, aU)|base.F64_lt(F, aU) != 1 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	co = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = co
	if 1 < uint64(y+-1) {
		goto z
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto j
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	if 1 < uint64(z+-1) {
		goto A
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto k
	}
l:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aK+-1) {
		goto B
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto d
	}
b:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aL+-1) {
		goto C
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bi = float64(0)
	if base.F64_gt(bh, bi)|base.F64_lt(bh, bi) == 1 {
		goto m
	}
e:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dB
	Fn9887(m, b+880, b+48, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dF
	Fn9905(m, b+880, b+16, b)
	a = m.M
	bX = m.ExcPending
	if bX == 0 {
		aQ = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
		*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
		m.G0 = b + 3152
		return
	}
a:
	return
s:
	o = base.I32_trunc_sat_f64_u(dG)
	goto t
h:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b1
	Fn9162(m, b+880, b+768, 266856, 3073560)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto v
i:
	Fn10017(m, 42, 96968)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if t == 1 {
		P = l4
		goto D
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cn
	Fn9067(m, b+880, b+640)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	P = b + 880
D:
	i = *(*float64)(unsafe.Add(a, uint32(P)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	aT = base.F64_convert_i32_u(R & 3)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aT
	F = aT
	goto y
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		Q = 0
		goto G
	}
	aR = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aR)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto H
	}
	aS = E
I:
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
G:
	R = Q
	goto F
H:
	aS = base.F64_add(E, aR)
	goto I
j:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cu
	Fn9900(m, b+880, b+576, b+560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cw
	goto c
z:
	if y == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cq
	bw = Fn10003(m, b+592)
	a = m.M
	if bw == 0 {
		goto c
	}
	goto j
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+952))
	aB = A & 4294967295
	if aB != 4 {
		goto J
	}
	aC = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aD
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	Fn9070(m, b+880, 6, b+512, b+496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cD
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	e = dK
K:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	X = base.I32_trunc_sat_f64_s(e)
L:
	if x != 4 {
		goto M
	}
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	aF = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cG
	Fn9070(m, b+880, 6, b+464, b+448)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cJ
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	f = dL
N:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto o
	}
	ad = base.I32_trunc_sat_f64_s(f)
O:
	if aB != 4 {
		goto P
	}
	aG = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aG
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aH
	cM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aH
	Fn9070(m, b+880, 6, b+416, b+400)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cP
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	g = dM
Q:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aj = base.I32_trunc_sat_f64_s(g)
R:
	if x != 4 {
		goto S
	}
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cS
	Fn9070(m, b+880, 6, b+368, b+352)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cV
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	h = dN
T:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto q
	}
	ap = base.I32_trunc_sat_f64_s(h)
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	if aj == ap {
		goto V
	}
	u = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = u
	bb = float64(0)
	if base.F64_gt(u, bb)|base.F64_lt(u, bb) != 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	if X != ad {
		goto Y
	}
	bc = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bc
X:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = B
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cY
	if 1 < uint64(B+-1) {
		goto aa
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) != 1 {
		goto f
	}
	goto b
A:
	if z == 0 {
		goto l
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cz
	by = Fn10003(m, b+544)
	a = m.M
	if by == 0 {
		goto l
	}
	goto k
J:
	if A == 1 {
		S = b + 944
		goto ab
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cF
	Fn9067(m, b+880, b+528)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	S = b + 880
ab:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto ac
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	a1 = base.F64_convert_i32_u(U & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = a1
	e = a1
	goto K
ac:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto ae
	}
	aZ = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aZ)), j)
	if base.F64_lt(G, float64(0)) != 0 {
		goto af
	}
	a0 = G
ag:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a0))
ae:
	U = T
	goto ad
af:
	a0 = base.F64_add(G, aZ)
	goto ag
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ah
	}
	V = 2147483647
ai:
	if base.F64_ne(e, e) != 0 {
		goto aj
	}
	W = V
ak:
	X = W
	goto L
ah:
	V = -2147483648
	goto ai
aj:
	W = 0
	goto ak
M:
	if t == 1 {
		Y = l4
		goto al
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cL
	Fn9067(m, b+880, b+480)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Y = b + 880
al:
	k = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	a4 = base.F64_convert_i32_u(aa & 4)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = a4
	f = a4
	goto N
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		Z = 0
		goto ao
	}
	a2 = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), a2)), k)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	a3 = H
aq:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
ao:
	aa = Z
	goto an
ap:
	a3 = base.F64_add(H, a2)
	goto aq
o:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ar
	}
	ab = 2147483647
as:
	if base.F64_ne(f, f) != 0 {
		goto at
	}
	ac = ab
au:
	ad = ac
	goto O
ar:
	ab = -2147483648
	goto as
at:
	ac = 0
	goto au
P:
	if A == 1 {
		ae = b + 944
		goto av
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	Fn9067(m, b+880, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ae = b + 880
av:
	l = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto aw
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	a7 = base.F64_convert_i32_u(ag & 3)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = a7
	g = a7
	goto Q
aw:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		af = 0
		goto ay
	}
	a5 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), a5)), l)
	if base.F64_lt(I, float64(0)) != 0 {
		goto az
	}
	a6 = I
aA:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
ay:
	ag = af
	goto ax
az:
	a6 = base.F64_add(I, a5)
	goto aA
p:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aB
	}
	ah = 2147483647
aC:
	if base.F64_ne(g, g) != 0 {
		goto aD
	}
	ai = ah
aE:
	aj = ai
	goto R
aB:
	ah = -2147483648
	goto aC
aD:
	ai = 0
	goto aE
S:
	if t == 1 {
		ak = l4
		goto aF
	}
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	Fn9067(m, b+880, b+384)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ak = b + 880
aF:
	n = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	ba = base.F64_convert_i32_u(am & 3)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ba
	h = ba
	goto T
aG:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		al = 0
		goto aI
	}
	a8 = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), a8)), n)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aJ
	}
	a9 = J
aK:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
aI:
	am = al
	goto aH
aJ:
	a9 = base.F64_add(J, a8)
	goto aK
q:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aL
	}
	an = 2147483647
aM:
	if base.F64_ne(h, h) != 0 {
		goto aN
	}
	ao = an
aO:
	ap = ao
	goto U
aL:
	an = -2147483648
	goto aM
aN:
	ao = 0
	goto aO
V:
	u = float64(1)
	goto W
Y:
	bc = float64(1)
	goto Z
f:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c4
	Fn9905(m, b+880, b+320, b+304)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
aa:
	if B == 0 {
		goto f
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c0
	bH = Fn10003(m, b+336)
	a = m.M
	if bH != 0 {
		goto b
	}
	goto f
d:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	Fn9901(m, b+880, b+272, b+256, b+240)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
B:
	if aK == 0 {
		goto d
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c6
	bK = Fn10003(m, b+288)
	a = m.M
	if bK != 0 {
		goto b
	}
	goto d
m:
	aq = 0
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df == 7 {
		goto aP
	}
	q = aq
aQ:
	if q == 0 {
		r = aq
		goto aR
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = bN
aR:
	if r == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[74])))
	if int32(uint32(w)>>16) != r {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ar = d + bO
	as = w & 65535
	at = as << 3
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dg
	dP = *(*float64)(unsafe.Add(a, uint32(ar+at+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = dP
aS:
	C = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	Fn10157(m, b+880, b+192, 245448, 3073920)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aM
	au = d + l1
	dQ = *(*float64)(unsafe.Add(a, uint32(au)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dQ
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(au)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aO
	dj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dj
	Fn10157(m, b+912, b+176, 236856, 3073992)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l3)))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Fn9120(m, b+896, 2)
	a = m.M
	dS = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = d + base.I32_trunc_sat_f64_u(dS)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = dR
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bS)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	if av != 0 {
		goto aT
	}
	bT = Fn10115(m, 266920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bT)
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	dl = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	Fn9394(m, b+880, b+160, 2213304, b+144)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
aU:
	do = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	Fn9933(m, b+880, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto e
C:
	if aL == 0 {
		goto e
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = de
	bM = Fn10003(m, b+224)
	a = m.M
	if bM == 0 {
		goto e
	}
	goto m
aP:
	q = base.I32_trunc_sat_f64_u(dO)
	goto aQ
r:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di
	Fn9162(m, b+880, b+208, 221424, 3073848)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto aS
aT:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(av)
	goto aU
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, ax, ay, l, c, az, aA, aB, aC, C, e, S, f, T, D int32
	var aD, aE, aF, U, aG, aH, aI, aJ, aK, V, n, aL, aM, E, W, g int32
	var aN, aO, aP, X, aQ, aR, Y, aS, Z, aT, F, aa, ab, h, aU, aV int32
	var aW, ac, aX, aY, ad, aZ, a0, a1, a2, a3, a4 int32
	var d, ae, a5, a6, a7, af, a8, a9, ba, bb, bc, bd, be, bf, bg, i int64
	var bh, G, ag, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, I, j, bD, J, ah, bE, bF int64
	var K, bG, bH, bI, bJ, ai, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, L, bW, o, k, bX, N, aj, bY, bZ, b0, b1, b2, t, b3 int64
	var b4, b5, b6, O, b7, b8, b9, ca, u, cb, v, w, cc, cd, ce, cf int64
	var cg, ch, ci, x, ak, cj, ck, cl, cm, cn, al int64
	var co, cp, cq, cr, p, cs, ct, am, cu, P, an, cv, ao, ap, q, cw float64
	var aq, cx, Q, cy, cz, ar, cA, as, at, r, s, cB, au, y, R, z float64
	var cC, A, B, av, cD float64
	_, _ = aL, aM
	aw = m.G0
	b = aw - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ax-(b+768)) < 131073 {
		goto k
	}
	Fn8678(m, b+768)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	co = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	Fn9878(m, b+736, b+544, b+528)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cp
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	Fn9878(m, b+624, b+512, b+496)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bb != 1 {
		goto l
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bc != 1 {
		goto l
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cr = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.F64_gt(cq, cr) != 0 {
		goto m
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 2848
	return
a:
	return
m:
	p = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_extend_i32_u(C) & 255
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 72 {
		goto z
	}
	if C&255 != 1 {
		goto g
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(p)
A:
	if 2147483646 < uint32(f) {
		goto o
	}
	if base.F64_ne(p, base.F64_convert_i32_u(f)) != 0 {
		goto o
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = base.I32_trunc_sat_f64_u(cs)
	D = l + T
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aD) <= uint32(f) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(aE) <= uint32(f) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(l+aF+f<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto B
	}
	H = 1
	P = base.F64_reinterpret_i64(i)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = P
h:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	Fn10157(m, b+2832, b+336, 151160, 4370352)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = an
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = base.I32_trunc_sat_f64_u(cv)
	n = l + V
	ao = base.F64_convert_i32_u(V)
	aL = base.B2i32(e != 72)
	aM = base.B2i32(e&-129 != 67)
	I = bC
	ap = an
C:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	q = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = q
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_extend_i32_u(E) & 255
	if e != 72 {
		goto D
	}
	if E&255 != 1 {
		goto i
	}
	if base.F64_gt(q, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_u(q)
E:
	if 2147483646 < uint32(g) {
		goto r
	}
	if base.F64_ne(q, base.F64_convert_i32_u(g)) != 0 {
		goto r
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aN) <= uint32(g) {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aO) <= uint32(g) {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l+aP+g<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto F
	}
	K = 1
	Q = base.F64_reinterpret_i64(j)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = Q
G:
	ar = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ar
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(Z) & 255
	bR = *(*int64)(unsafe.Add(a, uint32(b)+680))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+672))
	o = bR
	r = ar
	aa = Z
	s = cA
H:
	if aa&255 != 1 {
		O = o
		R = s
		goto j
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto t
	}
	h = base.I32_trunc_sat_f64_u(r)
I:
	if 2147483646 < uint32(h) {
		goto u
	}
	if base.F64_ne(r, base.F64_convert_i32_u(h)) != 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aU) <= uint32(h) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aV) <= uint32(h) {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k = *(*int64)(unsafe.Add(a, uint32(l+aW+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto J
	}
	v = o
	w = 1
	A = base.F64_reinterpret_i64(k)
	B = s
v:
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = v
	if v != 1 {
		goto w
	}
	if w != 1 {
		goto w
	}
	if base.F64_gt(B, A) == 0 {
		goto b
	}
x:
	if base.I32_wrap_i64(I) != 7 {
		goto K
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto b
	}
K:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	Fn10157(m, b+2832, b+64, 487968, 4370424)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	av = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	cD = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cD
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = x
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	Fn9876(m, b+2832, b+48, b+32, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = av
	I = ci
	ap = av
	goto C
l:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	aB = Fn10149(m, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 1 {
		goto b
	}
	goto m
g:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bx
	Fn9878(m, b+2832, b+416, b+400)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	goto h
z:
	if e&-129 != 67 {
		goto g
	}
	if C&255 != 1 {
		goto g
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	Fn9060(m, b+2832, b+448, b+432)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bt
	goto h
n:
	if base.F64_gt(p, float64(0)) != 0 {
		goto L
	}
	S = 0
M:
	f = S
	goto A
L:
	S = -1
	goto M
o:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	Fn9878(m, b+672, b+384, b+368)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(T)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ag
	bi = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	Fn9424(m, b+2832, b+352, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	H = bj
	P = cu
	goto p
B:
	if i&4398046511104 == 0 {
		goto N
	}
	U = b + 2832
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	G = bh
	am = ct
O:
	if base.I32_wrap_i64(G) != 0 {
		H = G
		P = am
		goto p
	}
	goto c
N:
	G = int64(uint64(i)>>43) & 255
	am = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto O
f:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	v = u
	w = cb
	A = cC
	B = z
	goto v
j:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	Fn9878(m, b+2832, b+176, b+160)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	u = O
	z = R
	goto f
y:
	if e&-129 != 67 {
		O = t
		R = y
		goto j
	}
	if ad&255 != 1 {
		O = t
		R = y
		goto j
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	Fn9060(m, b+2832, b+256, b+240)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	u = t
	z = y
	goto f
i:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	Fn9878(m, b+2832, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	as = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = as
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(F) & 255
	at = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if e != 72 {
		t = L
		ad = F
		y = at
		goto y
	}
	o = L
	r = as
	aa = F
	s = at
	goto H
r:
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn9878(m, b+2832, b+224, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	goto G
D:
	if e&-129 != 67 {
		goto i
	}
	if E&255 != 1 {
		goto i
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	Fn9060(m, b+2832, b+320, b+304)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	cy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cy
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(Y) & 255
	cz = *(*float64)(unsafe.Add(a, uint32(b)+672))
	t = ai
	ad = Y
	y = cz
	goto y
q:
	if base.F64_gt(q, float64(0)) != 0 {
		goto P
	}
	W = 0
Q:
	g = W
	goto E
P:
	W = -1
	goto Q
d:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ao
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	Fn9424(m, b+2832, b+192, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	K = bF
	Q = cx
	goto s
F:
	if j&4398046511104 == 0 {
		goto R
	}
	X = b + 2832
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	J = bD
	aq = cw
S:
	if base.I32_wrap_i64(J) != 0 {
		K = J
		Q = aq
		goto s
	}
	goto d
R:
	J = int64(uint64(j)>>43) & 255
	aq = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto S
t:
	if base.F64_gt(r, float64(0)) != 0 {
		goto T
	}
	ab = 0
U:
	h = ab
	goto I
T:
	ab = -1
	goto U
u:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	Fn9878(m, b+2832, b+144, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	u = o
	z = s
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ao
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	bY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	Fn9424(m, b+2832, b+112, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = o
	z = s
	goto f
J:
	if k&4398046511104 == 0 {
		goto V
	}
	ac = b + 2832
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	N = bX
	au = cB
W:
	if base.I32_wrap_i64(N) != 0 {
		v = o
		w = N
		A = au
		B = s
		goto v
	}
	goto e
V:
	N = int64(uint64(k)>>43) & 255
	au = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto W
w:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	a1 = Fn10149(m, b+96, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 1 {
		goto b
	}
	goto x
	goto x
}
func Fn8857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, bg, cG, cH, cI, cJ, cK, ah, cL, cM, cN, bh, cO, cP, cQ, cR int64
	var bi, cS, cT, bj, E, cU, cV, cW, cX, j, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, ai, bk, db, dc, dd, de, df, dg, dh int64
	var bl, bm, bn, di, aj, dj, dk, dl, dm, F, dn, do, dp, dq, bo, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, bp, dA, dB, dC, G, dD, dE, dF int64
	var dG, bq, dH, H, dI, dJ, dK, dL, br, dM, dN, dO, bs, bt, dP, dQ int64
	var dR, dS, k, bu, dT, dU, bv, dV, dW, dX, I, dY, dZ, d0, d1, bw int64
	var d2, J, d3, d4, d5, d6, bx, d7 int64
	var d8, b, ak, d9, ea, by, bz, K, bA, bB, bC, eb, l, u, ec, ed int32
	var ee, al, ef, bD, am, L, eg, eh, bE, ei, ej, ek, el, bF, bG, an int32
	var N, em, en, eo, bH, ep, n, v, eq, er, es, ao, et, bI, ap, O int32
	var eu, ev, bJ, ew, ex, ey, ez, P, bK, bL, aq, ar, bM, eA, bN, o int32
	var bO, eB, bP, eC, bQ, eD, c, bR, eE, eF, Q, R, as, at, au, bS int32
	var bT, eG, bU, eH, av, S, T, aw, ax, ay, bV, bW, eI, eJ, az, bX int32
	var eK, eL, U, V, aA, aB, aC, bY, bZ, eM, b0, eN, aD, W, aE, g int32
	var h, b1, eO, X, Y, w, b2, b3, x, aF, b4, b5, aG, b6, b7, b8 int32
	var e, b9, ca, aH, aI, aJ, eP, cb, aK, cc, eQ, eR, eS, eT, eU, cd int32
	var ce, cf, aL, aM, aN, Z, y, eV, eW, cg, p, aa, aO, aP, aQ, ch int32
	var ci, eX, eY, aR, eZ, aS, aT, cj, aU, e0, aV, aW, ck, cl, cm, cn int32
	var co, z, A, B, C, aX, e1, e2, e3, e4, cp, cq, cr, e5, cs, ct int32
	var aY, e6, cu, q, ab, aZ, a0, a1, cv, cw, e7, e8, a2, e9, cx, a3 int32
	var cy, a4, ac, a5, fa, f, cz, r, ad, a6, a7, a8, cA, cB, fb, fc int32
	var a9, fd int32
	var fe, ff, fg, ba, bb, bc, cC, bd, cD, be, cE, ae, s, D, fh, fi float64
	var af, t, d, fj, fk, fl, i, fm, fn, cF, fo, fp, fq, fr, ag, fs float64
	var ft, fu, fv float64
	_, _, _, _, _, _ = ed, ei, el, er, ew, ez
	bf = 0
	d8 = m.G0
	b = d8 - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = base.I32_wrap_i64(bg)
	if ak == 7 {
		goto N
	}
	if ak == 67 {
		E = bg
		goto h
	}
	if ak != 0 {
		goto o
	}
	Fn10017(m, 42, 45880)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 45944)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 976
	return
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bb
	goto e
p:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dm
	if base.F64_ne(s, float64(0)) != 0 {
		goto P
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = V + c
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(aB) <= uint32(U) {
		aD = V
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(aC) <= uint32(U) {
		aD = V
		goto q
	}
	if uint32(aB) < uint32(aC) {
		goto Q
	}
	bY = aC
R:
	bZ = (bY - U) << 3
	if bZ == 0 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	b0 = 0
	base.MemoryFill(m, V+eM+b0, b0, bZ)
S:
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = eN
q:
	*(*int32)(unsafe.Add(a, uint32(aD+c))) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
T:
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dk
	Fn9072(m, b+960, b+640)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto p
i:
	S = 1
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = T + c
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(ax) <= uint32(S) {
		az = T
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(ay) <= uint32(S) {
		az = T
		goto r
	}
	if uint32(ax) < uint32(ay) {
		goto U
	}
	bV = ay
V:
	bW = (bV - S) << 3
	if bW == 0 {
		goto W
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	base.MemoryFill(m, T+eI+8, int32(0), bW)
W:
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	az = eJ
r:
	*(*int32)(unsafe.Add(a, uint32(az+c))) = S
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	bl = E + -1
	if 3 < uint64(bl) {
		goto j
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto X
	}
	bm = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(bm) {
		goto Y
	}
	bn = bm
Z:
	aj = bn
s:
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*int32)(unsafe.Add(a, uint32(bX+c)+4))
	*(*int64)(unsafe.Add(a, uint32(bX+eK))) = aj
	*(*float64)(unsafe.Add(a, uint32(l0))) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto e
t:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if df&4294967167 != 67 {
		goto T
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dh
	goto p
u:
	cC = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(cC)&9223372036854775807 {
		ae = float64(0)
		goto aa
	}
	bd = base.F64_trunc(cC)
	cD = float64(4.294967296e+09)
	be = base.F64_copysign(base.F64_sub(bd, base.F64_mul(base.F64_trunc(base.F64_mul(bd, float64(2.3283064365386963e-10))), cD)), bd)
	if base.F64_lt(be, float64(0)) != 0 {
		goto ab
	}
	cE = be
ac:
	ae = cE
aa:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = ae
	if o != 0 {
		s = ae
		goto t
	}
	if base.F64_ne(ae, float64(0)) != 0 {
		goto i
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	as = R + c
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(at) <= uint32(Q) {
		av = R
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(au) <= uint32(Q) {
		av = R
		goto v
	}
	if uint32(at) < uint32(au) {
		goto ad
	}
	bS = au
ae:
	bT = (bS - Q) << 3
	if bT == 0 {
		goto af
	}
	eG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bU = 0
	base.MemoryFill(m, R+eG+bU, bU, bT)
af:
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	av = eH
v:
	*(*int32)(unsafe.Add(a, uint32(av+c))) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
w:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = de
	Fn9062(m, b+960, b+656)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto u
x:
	s = float64(4.294967295e+09)
	goto t
ag:
	Fn10017(m, 42, 45880)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o&-129 == 67 {
		goto d
	}
	if o < 6 {
		goto d
	}
	fg = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fg) != bO) == bO {
		goto d
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cV
	cW = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cX
	Fn8791(m, b+960, b+688, b+672)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if j == 1 {
		goto k
	}
	if base.I32_wrap_i64(j) != 6 {
		goto ah
	}
	bP = base.I32_trunc_sat_f64_u(ba)
	if bP != 94656 {
		bQ = bP
		goto y
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	Fn9284(m, l0, b+96, b+80, b+64)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto e
o:
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cG&4294967167 != 67 {
		goto ai
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cI
aj:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ah
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cL
	if base.I32_wrap_i64(ah) != 195 {
		E = ah
		goto h
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = by + base.I32_trunc_sat_f64_u(ff)
	K = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = K << 1
	bB = bA + 6
	if uint32(bB) < 8193 {
		goto ak
	}
	bC = 67
	eb = m.G0
	l = eb - 32
	m.G0 = l
	u = bB
z:
	ec = *(*int32)(unsafe.Add(a, _consts[78]))
	if ec != 0 {
		goto al
	}
	Fn10023(m)
	a = m.M
	goto z
N:
	fe = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fe) == 0 {
		goto ag
	}
	goto o
a:
	return
ai:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	Fn9072(m, b+960, b+704)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto aj
l:
	bK = by + P
	*(*int32)(unsafe.Add(a, uint32(bK))) = K
	if K == 0 {
		goto am
	}
	bL = 4
	aq = bK + bL
	ar = bz + bL
	bM = K
an:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(eA)
	bN = bM + -1
	if bN != 0 {
		aq = aq + 2
		ar = ar + 1
		bM = bN
		goto an
	}
am:
	bj = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bj
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(P)
	E = bj
	goto h
ak:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bA+13)>>3))+uint32(_consts[79]))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[35]))))
	an = bF * 12
	N = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	em = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	if uint32(em) <= uint32(N) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36]))) = N + bG
	en = *(*int32)(unsafe.Add(a, _consts[38]))
	eo = 67
	*(*uint8)(unsafe.Add(a, uint32(en+int32(uint32(N)>>4)))) = uint8(eo)
	P = N
	goto l
ap:
	P = bE
	goto l
aq:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = ej
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	cP = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cP) >> 20)
	ek = *(*int32)(unsafe.Add(a, _consts[82]))
	el = Fn9991(m, ek, 33555012, l)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = l + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36]))) = L + bD
	eh = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(L)>>4)))) = uint8(bC)
	bE = L
	goto A
al:
	ed = 0
	cM = *(*int64)(unsafe.Add(a, _consts[83]))
	cN = *(*int64)(unsafe.Add(a, _consts[84]))
	bh = cM + cN
	cO = Fn10050(m)
	a = m.M
	if bh < cO {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, bh)
	a = m.M
as:
	if !(uint32(u) < 8193) {
		ee = Fn10052(m, u, bC)
		a = m.M
		bE = ee
		goto A
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[79]))))
	ef = Fn10048(m, al)
	a = m.M
	if ef == 0 {
		goto aq
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[35]))))
	am = al * 12
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	eg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	if uint32(eg) <= uint32(L) {
		u = bD
		goto z
	}
	goto ar
ao:
	bH = 67
	ep = m.G0
	n = ep - 32
	m.G0 = n
	v = bG
B:
	eq = *(*int32)(unsafe.Add(a, _consts[78]))
	if eq != 0 {
		goto at
	}
	Fn10023(m)
	a = m.M
	goto B
au:
	P = bJ
	goto l
av:
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = ex
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	cT = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(cT) >> 20)
	ey = *(*int32)(unsafe.Add(a, _consts[82]))
	ez = Fn9991(m, ey, 33555012, n)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = n + 32
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[36]))) = O + bI
	ev = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(O)>>4)))) = uint8(bH)
	bJ = O
	goto C
at:
	er = 0
	cQ = *(*int64)(unsafe.Add(a, _consts[83]))
	cR = *(*int64)(unsafe.Add(a, _consts[84]))
	bi = cQ + cR
	cS = Fn10050(m)
	a = m.M
	if bi < cS {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn10051(m, bi)
	a = m.M
ax:
	if !(uint32(v) < 8193) {
		es = Fn10052(m, v, bH)
		a = m.M
		bJ = es
		goto C
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[79]))))
	et = Fn10048(m, ao)
	a = m.M
	if et == 0 {
		goto av
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[35]))))
	ap = ao * 12
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[36])))
	eu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[37])))
	if uint32(eu) <= uint32(O) {
		v = bI
		goto B
	}
	goto aw
d:
	c = Fn10106(m, 0, 4)
	a = m.M
	bb = base.F64_convert_i32_u(c)
	bc = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bk = ai & 4294967295
	if bk != 0 {
		goto ay
	}
	bR = base.I32_trunc_sat_f64_u(bc)
	if bR == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bc
	if bR == 0 {
		goto aA
	}
	goto w
k:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = j
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto e
y:
	if j != 7 {
		goto k
	}
	if bQ == 0 {
		goto d
	}
	goto k
ah:
	if j == 0 {
		goto d
	}
	bQ = base.I32_trunc_sat_f64_u(ba)
	goto y
az:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if o != 0 {
		goto x
	}
	goto i
aA:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if o == 0 {
		goto i
	}
	goto x
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bc
	if bk != 1 {
		goto w
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	goto u
ab:
	cE = base.F64_add(be, cD)
	goto ac
ad:
	bS = at
	goto ae
U:
	bV = ax
	goto V
j:
	aj = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto s
X:
	if base.F64_ge(D, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto j
	}
aB:
	di = Fn9997(m, D)
	a = m.M
	aj = di
	goto s
Y:
	bn = 9221120237041090560
	goto Z
P:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = W + base.I32_trunc_sat_f64_u(fh)
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	fi = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = W + base.I32_trunc_sat_f64_u(fi)
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b1 != -1 {
		e = b1
		goto D
	}
	af = float64(0)
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(W+(eO-X)+-4)))
	if Y < 0 {
		d = af
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= w {
		goto aC
	}
	x = 1
m:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < aF {
		goto aD
	}
	if Y < X {
		d = af
		goto f
	}
	t = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Y-X), base.F64_convert_i32_u(x)))
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto E
	}
	aG = base.I32_trunc_sat_f64_s(t)
aE:
	if aG < 0 {
		d = af
		goto f
	}
	b6 = aG
aF:
	d = base.F64_convert_i32_u(b6)
f:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto F
	}
	e = base.I32_trunc_sat_f64_s(d)
D:
	switch e {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	if e <= g {
		goto aI
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dO
	Fn10120(m, b+960, c, b+112)
	a = m.M
	fq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(fq)
b:
	cz = 0
	if cz < f {
		goto aJ
	}
	r = cz
aK:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = ad + c
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(a7) <= uint32(r) {
		a9 = ad
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if uint32(a8) <= uint32(r) {
		a9 = ad
		goto G
	}
	if uint32(a7) < uint32(a8) {
		goto aL
	}
	cA = a8
aM:
	cB = (cA - r) << 3
	if cB == 0 {
		goto aN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	base.MemoryFill(m, ad+fb+r<<3, int32(0), cB)
aN:
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = fc
G:
	*(*int32)(unsafe.Add(a, uint32(a9+c))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
Q:
	bY = aB
	goto R
aC:
	if !(85 <= uint32(w)) {
		x = 2
		goto m
	}
	if !(87 <= uint32(w)) {
		x = 4
		goto m
	}
	if w == 90 {
		goto aO
	}
	b2 = 8
aP:
	if w == 89 {
		goto aQ
	}
	b3 = b2
aR:
	x = b3
	goto m
aO:
	b2 = 4
	goto aP
aQ:
	b3 = 2
	goto aR
E:
	if base.F64_lt(t, float64(0)) != 0 {
		goto aS
	}
	b4 = 2147483647
aT:
	if base.F64_ne(t, t) != 0 {
		goto aU
	}
	b5 = b4
aV:
	aG = b5
	goto aE
aD:
	if aF*x+X <= Y {
		b6 = aF
		goto aF
	}
	d = af
	goto f
aS:
	b4 = -2147483648
	goto aT
aU:
	b5 = 0
	goto aV
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aW
	}
	b7 = 2147483647
aX:
	if base.F64_ne(d, d) != 0 {
		goto aY
	}
	b8 = b7
aZ:
	e = b8
	goto D
aW:
	b7 = -2147483648
	goto aX
aY:
	b8 = 0
	goto aZ
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cc == 67 {
		goto a0
	}
	if cc != 195 {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if eQ < 1 {
		goto a2
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	i = base.F64_convert_i32_u(eR)
a3:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto H
	}
	cf = base.I32_trunc_sat_f64_s(i)
a4:
	if 1 <= g {
		goto a5
	}
	cF = float64(0)
	aU = 0
a6:
	if base.F64_gt(s, base.F64_convert_i32_s(aU)) == 0 {
		f = aU
		goto b
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(g)
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = H
	dL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	Fn9566(m, b+960, b+400, b+384, b+368)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+968))
	fo = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	dM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dM
	Fn10120(m, b+960, c, b+352)
	a = m.M
	fp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(fp)
	goto b
aG:
	b9 = 0
	if g < 1 {
		f = b9
		goto b
	}
	if base.F64_gt(s, float64(0)) == 0 {
		f = b9
		goto b
	}
	ca = 0
	aH = ca
	aI = ca
a7:
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aH)
	aJ = aH + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aJ)
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	dq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	Fn9566(m, b+960, b+624, b+608, b+592)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+968))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	dr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dr
	Fn10120(m, b+960, c, b+576)
	a = m.M
	if g <= aJ {
		goto a8
	}
	cb = aI + 1
	if cb < aI {
		goto a9
	}
	aK = cb
ba:
	if base.F64_gt(s, base.F64_convert_i32_s(aK)) != 0 {
		aH = aJ
		aI = aK
		goto a7
	}
a8:
	fk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(fk)
	goto b
a9:
	aK = 2147483647
	goto ba
I:
	fl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	i = fl
	goto a3
a0:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dz
	Fn8877(m, b+960, b+560, b+544)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto I
a1:
	Fn10017(m, 42, 45944)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dv
	Fn8876(m, b+960, b+528, b+512)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto I
H:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bb
	}
	cd = 2147483647
bc:
	if base.F64_ne(i, i) != 0 {
		goto bd
	}
	ce = cd
be:
	cf = ce
	goto a4
bb:
	cd = -2147483648
	goto bc
bd:
	ce = 0
	goto be
a5:
	aL = 0
	aM = aL
	aN = aE + 4
	Z = aL
	y = aL
bf:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if cf != eV {
		aS = aM
		aT = y
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(y)
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	dA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dC
	eW = Fn10148(m, b+496, b+480)
	a = m.M
	if 1 < uint32(eW) {
		goto bg
	}
	cg = 0
	if cg < y {
		goto bh
	}
	p = cg
bi:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = aa + c
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(aP) <= uint32(p) {
		aR = aa
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(aQ) <= uint32(p) {
		aR = aa
		goto K
	}
	if uint32(aP) < uint32(aQ) {
		goto bj
	}
	ch = aQ
bk:
	ci = (ch - p) << 3
	if ci == 0 {
		goto bl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	base.MemoryFill(m, aa+eX+p<<3, int32(0), ci)
bl:
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = eY
K:
	*(*int32)(unsafe.Add(a, uint32(aR+c))) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
bm:
	cF = base.F64_convert_i32_s(aS)
	aU = aT
	goto a6
J:
	cj = Z + 1
	if cj < g {
		aM = aS
		aN = aN + 2
		Z = cj
		y = aT
		goto bf
	}
	goto bm
bg:
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(Z)
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = G
	dG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dD
	Fn9566(m, b+960, b+464, b+448, b+432)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+968))
	fm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bq
	dH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	Fn10120(m, b+960, c, b+416)
	a = m.M
	fn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	aS = Z + 1
	aT = base.I32_trunc_sat_f64_s(fn)
	goto J
bh:
	p = y
	goto bi
bj:
	ch = aP
	goto bk
aI:
	aV = 0
	aW = g - e
	if aW < aV {
		ac = aV
		a5 = aV
		goto n
	}
	ck = 1
	if ck < e {
		goto bn
	}
	cl = ck
bo:
	cm = 4
	cn = 0
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = cn
	A = cn
bp:
	B = A
bq:
	if 1 <= e {
		goto br
	}
	aY = A
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(z)
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	dV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dX
	e6 = Fn10148(m, b+272, b+256)
	a = m.M
	if 1 < uint32(e6) {
		goto bt
	}
	cu = 0
	if cu < z {
		goto bu
	}
	q = cu
bv:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = ab + c
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(a0) <= uint32(q) {
		a2 = ab
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(a1) <= uint32(q) {
		a2 = ab
		goto L
	}
	if uint32(a0) < uint32(a1) {
		goto bw
	}
	cv = a1
bx:
	cw = (cv - q) << 3
	if cw == 0 {
		goto by
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	base.MemoryFill(m, ab+e7+q<<3, int32(0), cw)
by:
	e8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = e8
L:
	*(*int32)(unsafe.Add(a, uint32(a2+c))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
n:
	if base.F64_gt(s, base.F64_convert_i32_s(ac)) == 0 {
		f = ac
		goto b
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(g)
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d3
	Fn9566(m, b+960, b+176, b+160, b+144)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bx
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d7
	Fn10120(m, b+960, c, b+128)
	a = m.M
	fv = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(fv)
	goto b
bn:
	cl = e
	goto bo
bz:
	ac = z
	a5 = A
	goto n
g:
	cy = B + 1
	if cy < B {
		goto bA
	}
	a4 = cy
bB:
	if a4 <= aW {
		B = a4
		goto bq
	}
	goto bz
br:
	if base.B2i32(co|128 == 195) == 0 {
		goto O
	}
	C = 0
	aX = aE + cm + B<<1
bC:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if co != 195 {
		goto bD
	}
	bs = 1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if e2 <= C {
		k = bs
		ag = math.Float64frombits(uint64(0x7ff8000000000000))
		goto M
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+cm+C))))
	k = bs
	ag = base.F64_convert_i32_u(e3)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ag
	cp = e1 & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(cp)
	bu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bu
	dT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dU
	cq = Fn10151(m, b+304, b+288)
	a = m.M
	if cq != 2 {
		cs = cq
		goto bE
	}
	if base.I32_wrap_i64(k) == 2 {
		goto g
	}
	if k&4294967167 != 67 {
		goto g
	}
	if cp != 0 {
		goto g
	}
	cr = base.I32_trunc_sat_f64_u(ag)
	if cr == 0 {
		goto bF
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(W+cr)))
	cs = base.B2i32(e5 == 0)
bE:
	if cs == 0 {
		goto g
	}
bF:
	ct = C + 1
	if cl != ct {
		C = ct
		aX = aX + 2
		goto bC
	}
	aY = B
	goto bs
bD:
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(C)
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	dR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dP
	Fn8877(m, b+960, b+336, b+320)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	fr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = dS
	ag = fr
	goto M
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bb
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(A)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(aY)
	dY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn9566(m, b+960, b+240, b+224, b+208)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	fs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d2
	Fn10120(m, b+960, c, b+192)
	a = m.M
	ft = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cx = base.I32_trunc_sat_f64_s(ft)
	a3 = aY + e
	if a3 <= aW {
		z = cx
		A = a3
		goto bp
	}
	ac = cx
	a5 = a3
	goto n
bu:
	q = z
	goto bv
bw:
	cv = a0
	goto bx
bA:
	a4 = 2147483647
	goto bB
aJ:
	r = f
	goto aK
aL:
	cA = a7
	goto aM
}
func Fn9653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aZ, b, a0, a1, P, Q, d, a2, a3, a4, a5, R, z, a6, a7, a8 int32
	var a9, ba, S, bb, bc, t, u, T, bd, be, U, f, V, A, bf, bg int32
	var bh, W, bi, bj, bk, bl, B, bm, bn, bo, bp, bq, j, X, g, Y int32
	var C, br, bs, bt, Z, bu, bv, bw, bx, v, by, bz, aa, w, bA, bB int32
	var ab, x, ac, ad, D, bC, bD, n, ae, af, bE, bF, bG, ag, ah, ai int32
	var aj, ak, bH, al, am, bI, bJ, bK, bL, bM, bN int32
	var c, an, bO, bP, bQ, bR, ao, ap, bS, bT, bU, bV, bW, bX, aq, bY int64
	var bZ, E, ar, b0, b1, as, b2, b3, at, b4, b5, b6, b7, b8, b9, ca int64
	var e, au, cb, cc, cd, av, aw, ce, cf, ax, h, cg, F, ay, ch, ci int64
	var G, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, cz, cA, az, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aA int64
	var aB, y, aC, aD, aE, i, cM, H, aF, cN, cO, I, cP, cQ, cR, cS int64
	var cT, cU, J, cV, cW, cX, cY, cZ, c0, K, c1, c2, c3, c4, c5, c6 int64
	var aG, aH, aI, aJ, c7, c8, c9, da, aK, aL, db, dc, dd, de, aM, aN int64
	var df, dg, dh, di, aO, aP, dj, dk, dl, dm, dn, do, dp, dq, aQ, k int64
	var aR, aS, aT, aU, dr, ds int64
	var dt, du, dv, o, dw, dx, p, dy, dz, aV, dA, L, dB, dC, dD, q float64
	var dE, dF, aW, dG, N, dH, dI, r, l, s, dJ, dK, aX, O, aY float64
	_ = a2
	aZ = m.G0
	b = aZ - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a0-(b+1360)) < 131073 {
		goto k
	}
	Fn8678(m, b+1360)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
k:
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
	P = 0
	Q = Fn10106(m, P, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Q)
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q+d))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	an = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = an
	bO = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bO
	a2 = 8
	bP = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	Fn9870(m, b+1344, b+912, b+896, b+880)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ao != 0 {
		goto y
	}
	dt = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dt) == 0 {
		goto l
	}
y:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ap
	if ao&4294967167 == 67 {
		goto m
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bV
	Fn9645(m, b+1184, b+864, b+848)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if a5 != 0 {
		goto m
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	if base.I32_trunc_sat_f64_u(du) == 0 {
		goto z
	}
m:
	R = 0
	z = Fn10106(m, R, 2)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
	Fn10109(m, z, R, b+800)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+z))) = 1
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(z)
	ar = aq
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dv))))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(a7)
	as = ar
B:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b3
	Fn9642(m, b+1296, b+784)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	S = base.I32_wrap_i64(as)
	o = float64(0)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = o
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = at
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if b4 != at {
		goto D
	}
	dw = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_lt(o, dw) != 0 {
		goto n
	}
l:
	m.G0 = b + 3424
	return
a:
	return
E:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b1
	Fn9872(m, b+1328, b+816)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	as = E
	goto B
z:
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bZ
	Fn9641(m, b+1312, b+832)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1320)))
	if E != 72 {
		goto E
	}
	ar = E
	goto A
o:
	aQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aQ
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k
	aR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aR
	aS = 4697714522603913216
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = k
	aU = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	Fn9125(m, b+1104, b+512, b+496, b+480, b+464)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ds
	Fn10015(m, b+448)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 1103048)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = o
	t = Fn10049(m, ba, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	T = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	Fn10109(m, t, T, b+736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cd
	Fn9185(m, b+1280, b+720, b+704, b+688, b+672)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aw
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = av
	Fn8774(m, b+3408, b+656, b+640)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if base.F64_eq(dx, float64(0)) != 0 {
		goto f
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if S != 72 {
		goto G
	}
	if ax != 1 {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(p, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(p)
H:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(p, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	V = base.I32_trunc_sat_f64_u(dy)
	A = d + V
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bf) <= uint32(f) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bg) <= uint32(f) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bh+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	G = 1
	L = base.F64_reinterpret_i64(h)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = L
h:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	B = base.I32_wrap_i64(az)
	if B&-129 == 67 {
		goto d
	}
	if uint32(B&-5) < 3 {
		goto J
	}
	if az&4294967295 != 7 {
		goto d
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(dB) != 0 {
		goto d
	}
	goto o
D:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b8
	bb = Fn10149(m, b+768, b+752)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != -1 {
		goto l
	}
	goto n
f:
	o = base.F64_add(o, float64(1))
	goto C
g:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	Fn9878(m, b+3408, b+592, b+576)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cA
	goto h
G:
	if S&-129 != 67 {
		goto g
	}
	if ax != 1 {
		goto g
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cs
	Fn9060(m, b+3408, b+624, b+608)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cu
	goto h
p:
	if base.F64_gt(p, float64(0)) != 0 {
		goto K
	}
	U = 0
L:
	f = U
	goto H
K:
	U = -1
	goto L
q:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cm
	Fn9878(m, b+3408, b+560, b+544)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = co
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(V)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ch
	Fn9424(m, b+3408, b+528, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	G = ci
	L = dA
	goto r
I:
	if h&4398046511104 == 0 {
		goto M
	}
	W = b + 3408
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	F = cg
	aV = dz
N:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		L = aV
		goto r
	}
	goto c
M:
	F = int64(uint64(h)>>43) & 255
	aV = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto N
d:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cE
	Fn9645(m, b+1264, b+432, b+416)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if bn != 0 {
		goto O
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		goto P
	}
O:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cG
	Fn10157(m, b+3408, b+400, 1140976, 6346104)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cH
	dD = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dD
Q:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aB
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aD
	Fn9870(m, b+1232, b+368, b+352, b+336)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if j != 72 {
		goto R
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if aE != 1 {
		K = aE
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(q)
S:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(q, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	Y = base.I32_trunc_sat_f64_u(dE)
	C = d + Y
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(br) <= uint32(g) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bs) <= uint32(g) {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bt+g<<3)))
	if i == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(i) {
		goto T
	}
	I = 1
	N = base.F64_reinterpret_i64(i)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = N
	v = 1
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if by != 2 {
		goto U
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(dH) == 1 {
		goto f
	}
U:
	if v == 0 {
		goto V
	}
	if j == 72 {
		goto W
	}
	if j == 81 {
		goto X
	}
	if j != 0 {
		goto Y
	}
	Fn10017(m, 42, 1103048)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if B != 6 {
		goto o
	}
	goto d
P:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cJ
	Fn9672(m, b+3408, b+384)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cL
	goto Q
i:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	Fn9878(m, b+3408, b+288, b+272)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c6
	v = base.B2i32(base.I32_wrap_i64(K) == 1)
	goto j
R:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if j&-129 != 67 {
		K = J
		goto i
	}
	if J != 1 {
		K = J
		goto i
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cY
	Fn9060(m, b+3408, b+320, b+304)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c0
	v = 1
	goto j
s:
	if base.F64_gt(q, float64(0)) != 0 {
		goto Z
	}
	X = 0
aa:
	g = X
	goto S
Z:
	X = -1
	goto aa
t:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cS
	Fn9878(m, b+3408, b+256, b+240)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cU
	v = 1
	goto j
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(Y)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aF
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cN
	Fn9424(m, b+3408, b+224, g)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	I = cO
	N = dG
	goto u
T:
	if i&4398046511104 == 0 {
		goto ab
	}
	Z = b + 3408
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	H = cM
	aW = dF
ac:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		N = aW
		goto u
	}
	goto e
ab:
	H = int64(uint64(i)>>43) & 255
	aW = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto ac
b:
	dn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn9643(m, b+3408, b+16, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto f
V:
	if j == 0 {
		goto F
	}
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aO
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aP
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	Fn9292(m, b+3408, b+208, b+192, b+176)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
Y:
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aM
	aN = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aN
	df = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn9292(m, b+3408, b+64, b+48, b+32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
X:
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aK
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aK
	Fn9062(m, b+960, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+960))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto v
	}
	x = base.I32_trunc_sat_f64_u(s)
ad:
	if base.F64_ne(s, base.F64_convert_i32_u(x)) != 0 {
		goto b
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	ac = d + base.I32_trunc_sat_f64_u(dJ)
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		ak = ad
		goto ae
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dc
	D = b + 144
	bC = 0
	bD = m.G0
	n = bD - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(D)))
	af = ae + base.I32_trunc_sat_f64_u(dK)
	bE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(bE-bF+ae)))
	if bG&2147483647 == 2147483646 {
		aj = bC
		goto af
	}
	dd = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(n))) = de
	ag = Fn9061(m, n)
	a = m.M
	ah = 0
	if ah < ag {
		goto ag
	}
	ai = ah
ah:
	aj = ai
af:
	m.G0 = n + 16
	ak = aj
ae:
	if uint32(ak) <= uint32(x) {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ai
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
aj:
	*(*uint8)(unsafe.Add(a, uint32(d+bH+x)+4)) = uint8(am)
	goto b
W:
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	r = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.F64_gt(r, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto w
	}
	w = base.I32_trunc_sat_f64_u(r)
ak:
	if 2147483646 < uint32(w) {
		goto x
	}
	if base.F64_ne(r, base.F64_convert_i32_u(w)) != 0 {
		goto x
	}
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aG
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn10112(m, base.I32_trunc_sat_f64_u(dI), w, b+80)
	a = m.M
	goto b
w:
	if base.F64_gt(r, float64(0)) != 0 {
		goto al
	}
	aa = 0
am:
	w = aa
	goto ak
al:
	aa = -1
	goto am
x:
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aI
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aJ
	Fn9292(m, b+3408, b+128, b+112, b+96)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
v:
	if base.F64_gt(s, float64(0)) != 0 {
		goto an
	}
	ab = 0
ao:
	x = ab
	goto ad
an:
	ab = -1
	goto ao
ag:
	ai = ag
	goto ah
ai:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		al = 0
		goto ap
	}
	aX = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aX)), l)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aq
	}
	aY = O
ar:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
ap:
	am = al
	goto aj
aq:
	aY = base.F64_add(O, aX)
	goto ar
}
