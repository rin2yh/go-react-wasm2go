package p218

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p217"
	"unsafe"
)

func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ac, a, ad, ae, e, d, af, u, A, v, ag, ah, w, B, x, C int32
	var ai, aj, ak, al, y, D, z, E, am, an, ao, ap, f, g, F, aq int32
	var ar, as, at, au, av, aw, ax, ay, h, i, G, az, aA int32
	var c, H, aB, I, J, aC, aD, aE, aF, aG, K, aH, aI, j, L, aJ int64
	var aK, aL, k, aM, aN, aO, aP, aQ, aR, aS, aT, l, N, O, P, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, Q, a4, a5, a6, a7, n, R int64
	var a8, a9, ba, o, bb, bc, bd, be, bf, bg, bh, bi, p, S, T, U int64
	var bj, bk, bl, bm, bn, V, bo, bp, bq, W, q, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, X, Y, r, Z, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, aa, s, bN, bO, bP, bQ, bR, ab, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, t, b4, b5, b6, b7, b8, b9, ca, cb, cc float64
	ac = m.G0
	a = ac - 3488
	m.G0 = a
	if 33030144 <= uint32(a+1440) {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(ad-(a+1440)) < 131073 {
		goto b
	}
	Fn8678(m, a+1440)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	d = e + l1
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+80)))
	b3 = *(*float64)(unsafe.Add(b, uint32(d)+72))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = H
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aB
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = I
	J = 4692012077345144832
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	Fn9870(m, a+1424, a+864, a+848, a+832)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = 0
	A = Fn10106(m, u, 2)
	b = m.M
	v = e + A
	*(*int32)(unsafe.Add(b, uint32(v))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(A)
	t = base.F64_convert_i32_u(l1)
	ag = *(*int32)(unsafe.Add(b, uint32(v)+12))
	if ag == u {
		goto c
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aD
	Fn10157(m, a+1376, a+816, 111680, 4331256)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aF
	aG = int64(*(*uint8)(unsafe.Add(b, uint32(d)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aG
	b4 = *(*float64)(unsafe.Add(b, uint32(d)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = b4
	w = 0
	B = 2
	x = Fn10106(m, w, B)
	b = m.M
	K = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = K
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = t
	aH = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = K
	b5 = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1264)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aH
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = b5
	aI = int64(*(*uint8)(unsafe.Add(b, uint32(d)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aI
	b6 = *(*float64)(unsafe.Add(b, uint32(d)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = b6
	C = Fn10106(m, w, B)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+C))) = w
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = j
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = base.F64_convert_i32_u(C)
	L = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = L
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = j
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	Fn9870(m, a+1216, a+800, a+784, a+768)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aR
	Fn9876(m, a+1104, a+752, a+736, a+720, a+704)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aT
	Fn10112(m, x, 0, a+688)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+x))) = 1
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = l
	N = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+1200)) = base.F64_convert_i32_u(x)
	O = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = P
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = O
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aW
	Fn9876(m, a+1184, a+672, a+656, a+640, a+624)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn9870(m, a+1408, a+608, a+592, a+576)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	W = int64(*(*uint8)(unsafe.Add(b, uint32(d)+128)))
	ca = *(*float64)(unsafe.Add(b, uint32(d)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+1408)) = ca
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	br = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bt
	Fn9870(m, a+1168, a+320, a+304, a+288)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bz
	Fn2607(m, a+928, l1, a+272, a+256, a+240)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(v)+12))
	if at == 0 {
		goto e
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bB
	Fn10157(m, a+928, a+224, 111680, 4331328)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = X
	cb = *(*float64)(unsafe.Add(b, uint32(d)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = cb
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = r
	Z = int64(*(*uint8)(unsafe.Add(b, uint32(d)+144)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = r
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bE
	Fn9870(m, a+1312, a+208, a+192, a+176)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bK
	Fn9870(m, a+928, a+160, a+144, a+128)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bM
f:
	aA = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aA == 0 {
		goto g
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b0
	Fn10004(m, l0, a+16, a)
	b = m.M
h:
	m.G0 = a + 3488
	return
a:
	return
c:
	a3 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+240)))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a3
	b7 = *(*float64)(unsafe.Add(b, uint32(d)+232))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = b7
	y = 0
	D = 2
	z = Fn10106(m, y, D)
	b = m.M
	Q = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = t
	a4 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = Q
	b8 = *(*float64)(unsafe.Add(b, uint32(d)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = t
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = a4
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = b8
	a7 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+304)))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a7
	b9 = *(*float64)(unsafe.Add(b, uint32(d)+296))
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = b9
	E = Fn10106(m, y, D)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+E))) = y
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = base.F64_convert_i32_u(E)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = R
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = n
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ba
	Fn9870(m, a+1264, a+560, a+544, a+528)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bg
	Fn9876(m, a+1024, a+512, a+496, a+480, a+464)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bi
	Fn10112(m, z, 0, a+448)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+z))) = 1
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = p
	S = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = S
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = base.F64_convert_i32_u(z)
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = U
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = T
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bl
	Fn9876(m, a+1232, a+432, a+416, a+400, a+384)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	f = Fn10049(m, ap, 72)
	b = m.M
	g = e + f
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = f + 16
	F = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = F
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bn
	Fn10109(m, f, F, a+368)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+960)) = base.F64_convert_i32_u(f)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = V
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bq
	Fn9301(m, a+1408, a+352, a+336)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
e:
	aa = int64(*(*uint8)(unsafe.Add(b, uint32(d)+144)))
	cc = *(*float64)(unsafe.Add(b, uint32(d)+136))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = cc
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bP
	Fn9870(m, a+1360, a+112, a+96, a+80)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	h = Fn10049(m, ay, 72)
	b = m.M
	i = e + h
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = h + 16
	G = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = G
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bR
	Fn10109(m, h, G, a+64)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(i))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(h)
	ab = 72
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ab
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bU
	Fn9301(m, a+928, a+48, a+32)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bW
	goto f
g:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b2
	goto h
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H, b, I, J, k, l, d, e, n, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE int32
	var c, o, p, q, aF, aG, aH, aI, r, aJ, aK, s, t, aL, aM, aN int64
	var aO, aP, aQ, f, u, aR, aS, aT, aU, aV, aW, aX, aY, v, w, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, x, a9, ba, bb, bc, bd, g int64
	var be, h, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var y, z, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, A, bT, bU, bV int64
	var bW, bX, i, bY, j, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq int64
	var cr, cs, ct, cu, B, C, D, E, F, cv, cw, G, cx, cy float64
	H = m.G0
	b = H - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(I-(b+1008)) < 131073 {
		goto d
	}
	Fn8678(m, b+1008)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	c = 0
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
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 3
	d = Fn10114(m, l1, l)
	a = m.M
	e = k + d
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = cr
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	n = base.I32_wrap_i64(o)
	if uint32(n) < uint32(l) {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cs
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ct
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aG
	Fn10157(m, b+992, b+784, 710344, 5637552)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if L != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+992))
	N = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(cu))))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(N)
o:
	r = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(r+-1) {
		goto p
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+976))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto e
	}
f:
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aQ
	Fn10157(m, b+864, b+704, 743256, 5637696)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	if 1 < uint64(f+-1) {
		goto q
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+992))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) != 1 {
		goto c
	}
g:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aU
	U = Fn10129(m, b+672, 683128, 7)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aW
	if U == 0 {
		goto r
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	Fn10157(m, b+864, b+656, 523112, 5637768)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = v
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	Fn10157(m, b+928, b+640, 3152, 5637840)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a8
	Fn9876(m, b+944, b+624, b+608, b+592, b+576)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if Y != 33 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z != 0 {
		F = float64(87832)
		goto t
	}
	aa = Fn9365(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = base.F64_convert_i32_u(aa)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = F
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bb
	Fn9164(m, b+864, b+544, b+528)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
u:
	cv = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_eq(cv, float64(0)) != 0 {
		goto v
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = be
	if g == 0 {
		goto h
	}
	if g != 7 {
		goto w
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(cw) == 0 {
		goto h
	}
w:
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = Fn10113(m, af+6388, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ag)
	if base.I32_wrap_i64(g) != 32 {
		goto x
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	Fn8768(m, b+960, b+368, b+352, b+336)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
y:
	br = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
b:
	m.G0 = b + 3056
	return
a:
	return
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
	Fn9872(m, b+976, b+768)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto o
i:
	Fn10017(m, 42, 97192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if n == 0 {
		goto z
	}
	s = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = t
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	Fn9166(m, b+960, b+736, 268408, b+720, 5637624, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	goto b
p:
	if r == 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aK
	P = Fn10003(m, b+752)
	a = m.M
	if P == 0 {
		goto f
	}
	goto e
z:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4694115236930650112
	goto g
q:
	if f == 0 {
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aS
	T = Fn10003(m, b+688)
	a = m.M
	if T != 0 {
		goto g
	}
	goto c
r:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bI
	Fn10157(m, b+864, b+320, 722096, 5638416)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bK
	Fn10157(m, b+928, b+304, 3152, 5638488)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bS
	Fn9876(m, b+912, b+288, b+272, b+256, b+240)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ap != 33 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	if aq != 0 {
		G = float64(87832)
		goto B
	}
	ar = Fn9365(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = base.F64_convert_i32_u(ar)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = G
	A = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	bV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	Fn9164(m, b+864, b+208, b+192)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
C:
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_eq(cx, float64(0)) != 0 {
		goto D
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bY
	if i == 0 {
		goto i
	}
	if i != 7 {
		goto E
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(cy) == 0 {
		goto i
	}
E:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn10113(m, aw+6389, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(ax)
	if base.I32_wrap_i64(i) != 32 {
		goto F
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b2
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn8768(m, b+960, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto b
s:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn9034(m, b+864, b+560, 32, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto u
v:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	Fn10157(m, b+960, b+512, 177440, 5638344)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	bC = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	Fn2625(m, l0, b+496, b+480, b+464, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
x:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	Fn10157(m, b+896, b+432, 54560, 6310392)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bq
	Fn9870(m, b+960, b+416, b+400, b+384)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto y
A:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn9034(m, b+864, b+224, 32, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto C
D:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	Fn10157(m, b+960, b+176, 123896, 5638632)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	cm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	Fn2625(m, l0, b+160, b+144, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
F:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	Fn10157(m, b+896, b+96, 54560, 6310464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn9870(m, b+960, b+80, b+64, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, c, z, A, K, n, a0, o, B, a1, L, N int32
	var O, a2, a3, P, p, a4, q, C, a5, Q, R, S, a6, a7, a8, a9 int32
	var T, h, ba, r, D, bb, U, V, W, X, bc, bd, be, Y, i, bf int32
	var s, E, bg, Z, aa, ab, ac, bh, bi, bj, ad, j, bk, t, F, bl int32
	var ae, af, ag, ah, bm, ai, k, bn, u, G, bo, aj, ak, al, am, bp int32
	var an, l, bq, v, H, br, ao, ap, aq, ar, bs, as, at, bt, bu, bv int32
	var bw, w, bx, x, I, by, au, av, aw, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH int32
	var d, ax, bI, bJ, J, ay, bK, az, bL, bM, bN, bO, bP, aA, bQ, aB int64
	var aC, bR, bS, bT, bU, bV, aD, aE, e, aF, bW, bX, bY, aG, bZ, b0 int64
	var b1, b2, b3, b4, aH, aI, f, aJ, b5, b6, b7, aK, b8, b9, ca, cb int64
	var cc, cd, aL, aM, g, aN, ce, cf, cg, aO, ch, ci, cj, ck, cl, aP int64
	var cm, cn, co, cp, cq, aQ, cr, cs, ct, cu, cv, cw, aR, y, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, aS, aT, cG, cH int64
	var aU, aV, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV float64
	var cW, cX float64
	aW = m.G0
	b = aW - 2768
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aX-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(ax+-1) {
		goto s
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 450416)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn10114(m, l1, 1)
	a = m.M
	A = c + z
	cI = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = cI
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(J)
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto t
	}
	Fn10056(m, z)
	a = m.M
t:
	ay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ay
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	if base.I32_wrap_i64(ay) == 0 {
		goto u
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = az
	K = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bL == 7 {
		goto v
	}
	n = K
w:
	if n == 0 {
		o = K
		goto x
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a0
x:
	if o == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[6])))
	if int32(uint32(B)>>16) != o {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + a1
	N = B & 65535
	O = N << 3
	*(*int64)(unsafe.Add(a, uint32(L+O+B&65528)+8)) = 0
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))) = uint8(a2)
y:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	if base.I32_wrap_i64(aB) == 0 {
		goto z
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aC
	P = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l3)))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bR == 7 {
		goto A
	}
	p = P
B:
	if p == 0 {
		q = P
		goto C
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a4
C:
	if q == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[7])))
	if int32(uint32(C)>>16) != q {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Q = c + a5
	R = C & 65535
	S = R << 3
	*(*int64)(unsafe.Add(a, uint32(Q+S+C&65528)+8)) = 0
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))) = uint8(a6)
D:
	aD = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	aE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	aF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	Fn9121(m, b+656, b+384, b+368, b+352)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a9 == 0 {
		goto E
	}
	T = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l3)))
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bY == 7 {
		goto F
	}
	h = T
G:
	if h == 0 {
		r = T
		goto H
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	r = ba
H:
	if r == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[8])))
	if int32(uint32(D)>>16) != r {
		goto g
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bb = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	U = c + bb
	V = D & 65535
	W = 3
	X = V << (uint(W) % 32)
	cM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(U+X+D&65528)+8)) = cM
	*(*uint8)(unsafe.Add(a, uint32(U+V+X&524224))) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < uint32(W) {
		goto h
	}
	Fn10056(m, h)
	a = m.M
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b4
	aH = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aH
	aI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	aJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	Fn9121(m, b+2752, b+304, b+288, b+272)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	be = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if be == 0 {
		goto I
	}
	Y = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b7 == 7 {
		goto J
	}
	i = Y
K:
	if i == 0 {
		s = Y
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	s = bf
L:
	if s == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[9])))
	if int32(uint32(E)>>16) != s {
		goto i
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bg = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Z = c + bg
	aa = E & 65535
	ab = 3
	ac = aa << (uint(ab) % 32)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(Z+ac+E&65528)+8)) = cO
	*(*uint8)(unsafe.Add(a, uint32(Z+aa+ac&524224))) = uint8(aK)
	if uint32(base.I32_wrap_i64(aK)) < uint32(ab) {
		goto j
	}
	Fn10056(m, i)
	a = m.M
j:
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cd
	aL = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aL
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aM
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	aN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	Fn9121(m, b+2752, b+224, b+208, b+192)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	bj = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bj == 0 {
		goto M
	}
	ad = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l3)))
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cg == 7 {
		goto N
	}
	j = ad
O:
	if j == 0 {
		t = ad
		goto P
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	t = bk
P:
	if t == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[10])))
	if int32(uint32(F)>>16) != t {
		goto k
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bl = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	ae = c + bl
	af = F & 65535
	ag = 3
	ah = af << (uint(ag) % 32)
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(ae+ah+F&65528)+8)) = cQ
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ah&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(ag) {
		goto l
	}
	Fn10056(m, j)
	a = m.M
l:
	if J&4294967295 == 0 {
		goto Q
	}
	ai = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cl == 7 {
		goto R
	}
	k = ai
S:
	if k == 0 {
		u = ai
		goto T
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	u = bn
T:
	if u == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[11])))
	if int32(uint32(G)>>16) != u {
		goto m
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + bo
	ak = G & 65535
	al = 3
	am = ak << (uint(al) % 32)
	cS = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aj+am+G&65528)+8)) = cS
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(aP)
	if uint32(base.I32_wrap_i64(aP)) < uint32(al) {
		goto n
	}
	Fn10056(m, k)
	a = m.M
n:
	an = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l3)))
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cq == 7 {
		goto U
	}
	l = an
V:
	if l == 0 {
		v = an
		goto W
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	v = bq
W:
	if v == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[12])))
	if int32(uint32(H)>>16) != v {
		goto o
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ao = c + br
	ap = H & 65535
	aq = 3
	ar = ap << (uint(aq) % 32)
	cU = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(ao+ar+H&65528)+8)) = cU
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+ar&524224))) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < uint32(aq) {
		goto p
	}
	Fn10056(m, l)
	a = m.M
p:
	cv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cv
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(as)
	at = c + as
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	cV = *(*float64)(unsafe.Add(a, uint32(at)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cw
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	bv = Fn10113(m, bu+3350, z)
	a = m.M
	aR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bv)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	cx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	cB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	Fn9876(m, b+2752, b+80, b+64, b+48, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l3)))
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cC == 7 {
		goto X
	}
	w = 0
Y:
	if w == 0 {
		x = bt
		goto Z
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = bx
Z:
	if x == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[13])))
	if int32(uint32(I)>>16) != x {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	au = c + by
	av = I & 65535
	aw = av << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cD
	cX = *(*float64)(unsafe.Add(a, uint32(au+aw+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = cX
r:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aT
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn9908(m, b+2752, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cH
	m.G0 = b + 2768
	return
s:
	if ax == 0 {
		goto d
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	aZ = Fn10003(m, b+464)
	a = m.M
	if aZ == 0 {
		goto d
	}
	goto c
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 96824)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	n = base.I32_trunc_sat_f64_u(cJ)
	goto w
e:
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	Fn9166(m, b+2752, b+448, 448304, b+432, 3986376, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto y
A:
	p = base.I32_trunc_sat_f64_u(cK)
	goto B
f:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	Fn9166(m, b+2752, b+416, 251168, b+400, 3986448, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto D
F:
	h = base.I32_trunc_sat_f64_u(cL)
	goto G
g:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	Fn9166(m, b+2752, b+336, 450064, b+320, 3986520, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto h
J:
	i = base.I32_trunc_sat_f64_u(cN)
	goto K
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	Fn9166(m, b+2752, b+256, 450088, b+240, 3986592, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto j
N:
	j = base.I32_trunc_sat_f64_u(cP)
	goto O
k:
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	Fn9166(m, b+2752, b+176, 450120, b+160, 3986664, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto l
R:
	k = base.I32_trunc_sat_f64_u(cR)
	goto S
m:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	Fn9166(m, b+2752, b+144, 448304, b+128, 3986736, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto n
U:
	l = base.I32_trunc_sat_f64_u(cT)
	goto V
o:
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	Fn9166(m, b+2752, b+112, 251168, b+96, 3986808, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto p
X:
	w = base.I32_trunc_sat_f64_u(cW)
	goto Y
q:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	Fn9162(m, b+2752, b+16, 450120, 3987024)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var U, b, V, W, u, X, Y, c, f, v, Z, aa, ab, g, w, ac int32
	var ad, h, x, ae, af, i, y, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, j, z, av, aw, ax, ay int32
	var A, az, aA, n, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, d, aL int64
	var B, aM, aN, aO, aP, aQ, aR, aS, aT, C, aU, aV, aW, aX, aY, aZ int64
	var a0, a1, D, a2, a3, a4, a5, a6, a7, a8, a9, E, ba, bb, bc, F int64
	var bd, be, bf, G, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, k, H, bu, bv, I, bw, bx, by, J, bz, bA, bB, K, bC int64
	var bD, bE, L, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, N, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, O, b4, b5 int64
	var b6, b7, b8, b9 int64
	var ca, o, p, e, q, P, r, Q, s, R, cb, cc, cd, S, ce, l float64
	var cf, cg, ch, ci, cj, t, T float64
	U = m.G0
	b = U - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+928)) < 131073 {
		goto m
	}
	Fn8678(m, b+928)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
m:
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	u = base.I32_wrap_i64(A)
	if uint32(u&-5) < 3 {
		goto b
	}
	if u&-129 == 67 {
		goto b
	}
	if A&4294967295 != 7 {
		goto o
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto b
	}
o:
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	Fn10157(m, b+2976, b+752, 585904, 4523856)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n
	o = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = o
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Y + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+184))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = p
	if n != 1 {
		goto p
	}
	if f != 1 {
		goto d
	}
	if base.F64_ne(o, p) != 0 {
		goto d
	}
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	Fn10157(m, b+2976, b+672, 97528, 4523928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	e = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = q
	P = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if B != 1 {
		goto q
	}
	if g != 1 {
		goto e
	}
	if base.F64_ne(P, q) != 0 {
		goto e
	}
a:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al == 0 {
		goto r
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bm
	Fn10004(m, l0, b+368, b+352)
	a = m.M
c:
	m.G0 = b + 2992
	return
h:
	return
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto s
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto t
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto c
d:
	t = *(*float64)(unsafe.Add(a, uint32(c)+200))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = t
	T = *(*float64)(unsafe.Add(a, uint32(b)+912))
	N = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if N != 1 {
		goto u
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(T, t) != 0 {
		goto i
	}
	goto b
p:
	v = base.I32_wrap_i64(n)
	if v&-129 != 67 {
		goto v
	}
	if f&127 == 67 {
		goto w
	}
v:
	if v != f {
		goto d
	}
	if f != 4 {
		goto x
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	Z = Fn10146(m, b+736, b+720)
	a = m.M
	if Z != 0 {
		goto d
	}
	goto k
x:
	if base.I32_trunc_sat_f64_u(o) != base.I32_trunc_sat_f64_u(p) {
		goto d
	}
	goto k
w:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	aa = Fn10130(m, b+704, b+688)
	a = m.M
	if aa != 0 {
		goto k
	}
	goto d
y:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	if 1 < uint64(d+-1) {
		goto z
	}
	S = float64(0)
	if base.F64_gt(e, S)|base.F64_lt(e, S) == 1 {
		goto n
	}
	k = d
	l = e
l:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l4))) = l
	cf = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cf
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	ao = Fn10154(m, b+304, b+288)
	a = m.M
	if ao != 0 {
		goto j
	}
	cg = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cg
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	ap = Fn10154(m, b+272, b+256)
	a = m.M
	if ap != 0 {
		goto j
	}
	ch = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ch
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	aq = Fn10154(m, b+240, b+224)
	a = m.M
	if aq != 0 {
		goto j
	}
	ci = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ci
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = K
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	ar = Fn10154(m, b+208, b+192)
	a = m.M
	if ar != 0 {
		goto j
	}
	cj = *(*float64)(unsafe.Add(a, uint32(c)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cj
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	as = Fn10154(m, b+176, b+160)
	a = m.M
	if as == 0 {
		goto A
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 0 {
		goto B
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	Fn10004(m, l0, b+144, b+128)
	a = m.M
	goto c
e:
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = r
	Q = *(*float64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if C != 1 {
		goto C
	}
	if h != 1 {
		goto f
	}
	if base.F64_ne(Q, r) != 0 {
		goto f
	}
	goto a
q:
	w = base.I32_wrap_i64(B)
	if w&-129 != 67 {
		goto D
	}
	if g&127 == 67 {
		goto E
	}
D:
	if w != g {
		goto e
	}
	if g != 4 {
		goto F
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	ac = Fn10146(m, b+656, b+640)
	a = m.M
	if ac != 0 {
		goto e
	}
	goto a
E:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	ad = Fn10130(m, b+624, b+608)
	a = m.M
	if ad != 0 {
		goto a
	}
	goto e
F:
	if base.I32_trunc_sat_f64_u(P) != base.I32_trunc_sat_f64_u(q) {
		goto e
	}
	goto a
f:
	s = *(*float64)(unsafe.Add(a, uint32(c)+40))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = s
	R = *(*float64)(unsafe.Add(a, uint32(l4)))
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if D != 1 {
		goto G
	}
	if i != 1 {
		goto g
	}
	if base.F64_ne(R, s) != 0 {
		goto g
	}
	goto a
C:
	x = base.I32_wrap_i64(C)
	if x&-129 != 67 {
		goto H
	}
	if h&127 == 67 {
		goto I
	}
H:
	if x != h {
		goto f
	}
	if h != 4 {
		goto J
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	ae = Fn10146(m, b+592, b+576)
	a = m.M
	if ae != 0 {
		goto f
	}
	goto a
I:
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	af = Fn10130(m, b+560, b+544)
	a = m.M
	if af != 0 {
		goto a
	}
	goto f
J:
	if base.I32_trunc_sat_f64_u(Q) != base.I32_trunc_sat_f64_u(r) {
		goto f
	}
	goto a
g:
	cb = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cb
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	ba = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = E
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	ai = Fn10154(m, b+464, b+448)
	a = m.M
	if ai != 0 {
		goto a
	}
	cc = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cc
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	bd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	aj = Fn10154(m, b+432, b+416)
	a = m.M
	if aj != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = G
	bi = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bi
	ak = Fn10154(m, b+400, b+384)
	a = m.M
	if ak == 0 {
		goto y
	}
	goto a
G:
	y = base.I32_wrap_i64(D)
	if y&-129 != 67 {
		goto K
	}
	if i&127 == 67 {
		goto L
	}
K:
	if y != i {
		goto g
	}
	if i != 4 {
		goto M
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	ag = Fn10146(m, b+528, b+512)
	a = m.M
	if ag != 0 {
		goto g
	}
	goto a
L:
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ah = Fn10130(m, b+496, b+480)
	a = m.M
	if ah != 0 {
		goto a
	}
	goto g
M:
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(s) {
		goto g
	}
	goto a
r:
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto c
n:
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	Fn10157(m, b+2976, b+320, 585904, 4524000)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	k = bt
	l = ce
	goto l
z:
	if d == 0 {
		k = 0
		l = e
		goto l
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	am = Fn10003(m, b+336)
	a = m.M
	if am == 0 {
		k = d
		l = e
		goto l
	}
	goto n
A:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto N
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto c
B:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto c
N:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto c
u:
	z = base.I32_wrap_i64(N)
	if z&-129 != 67 {
		goto O
	}
	if j&127 == 67 {
		goto P
	}
O:
	if z != j {
		goto b
	}
	if j != 4 {
		goto Q
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	av = Fn10146(m, b+80, b+64)
	a = m.M
	if av == 0 {
		goto i
	}
	goto b
Q:
	if base.I32_trunc_sat_f64_u(T) == base.I32_trunc_sat_f64_u(t) {
		goto i
	}
	goto b
P:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	aw = Fn10130(m, b+48, b+32)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto i
t:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto c
s:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto c
}
func Fn4037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, b, aD, aE, aF, F, c, aG, e, aH, f, t, aI, G, H, I int32
	var aJ, aK, J, g, aL, h, u, aM, K, L, N, aN, aO, O, i, aP int32
	var j, v, aQ, P, Q, R, aR, aS, aT, aU, aV, aW, aX, aY, aZ, S int32
	var k, a0, l, w, a1, T, U, V, a2, a3, W, n, a4, o, x, a5 int32
	var X, Y, Z, a6, a7, aa, p, a8, q, y, a9, ab, ac, ad, ba, bb int32
	var ae, r, bc, s, z, bd, af, ag, ah, be, bf, bg, bh int32
	var d, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, A, B, ai, aj, bs int64
	var bt, bu, bv, bw, bx, ak, al, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, C, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, am, an, b1, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, ao, cb, cc, cd, ce, cf, cg, ap, aq, ch, ci, cj, ck, cl, cm int64
	var cn, co, D, E, ar, as, cp, cq, cr, cs, ct, cu, at, au, cv, cw int64
	var cx, cy, cz, cA, av, aw, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var ax int64
	var cL, cM, cN, cO, cP, cQ, ay, az, aA, aB, cR, cS, cT, cU, cV, cW float64
	var cX, cY float64
	aC = m.G0
	b = aC - 2800
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aD-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	Fn10157(m, b+720, b+592, 146680, 3892416)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Fn10129(m, b+576, 97528, 4)
	a = m.M
	if aG == F {
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
	cL = *(*float64)(unsafe.Add(a, uint32(l3)))
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bo == 7 {
		goto n
	}
	e = 0
o:
	if e == 0 {
		f = F
		goto p
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aH
p:
	if f == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[14])))
	if int32(uint32(t)>>16) != f {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	G = c + aI
	H = t & 65535
	I = H << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bp
	cM = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cM
q:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = A
	ai = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	Fn9870(m, b+2784, b+544, b+528, b+512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bu == 7 {
		goto r
	}
	g = J
s:
	if g == 0 {
		h = J
		goto t
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aL
t:
	if h == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[15])))
	if int32(uint32(u)>>16) != h {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	K = c + aM
	L = u & 65535
	N = L << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bv
	cO = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cO
u:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	Fn9881(m, b+2784, b+480, b+464)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
m:
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bB
	O = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bC == 7 {
		goto v
	}
	i = O
w:
	if i == 0 {
		j = O
		goto x
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aP
x:
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(v)>>16) != j {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	P = c + aQ
	Q = v & 65535
	R = Q << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bD
	cQ = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cQ
y:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	Fn10157(m, b+672, b+432, 147544, 3892704)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	Fn9870(m, b+2784, b+416, b+400, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	Fn10157(m, b+2784, b+368, 136600, 3892776)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	if 1 < uint64(C+-1) {
		goto z
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+720))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto g
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh == 0 {
		goto A
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
B:
	m.G0 = b + 2800
	return
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(cL)
	goto o
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	Fn9162(m, b+2784, b+560, 444072, 3892488)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(cN)
	goto s
e:
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	Fn9162(m, b+2784, b+496, 444040, 3892560)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(cP)
	goto w
f:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	Fn9162(m, b+2784, b+448, 443768, 3892632)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto y
g:
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	Fn10157(m, b+2784, b+336, 147544, 3893568)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = am
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	Fn10157(m, b+640, b+320, 136600, 3893640)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	Fn4035(m, b+2784, b, b+304, b+288, b+272, b+256)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(ao+-1) {
		goto C
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto h
	}
	goto b
z:
	if C == 0 {
		goto b
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	aV = Fn10003(m, b+352)
	a = m.M
	if aV == 0 {
		goto b
	}
	goto g
h:
	S = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l3)))
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cd == 7 {
		goto D
	}
	k = S
E:
	if k == 0 {
		l = S
		goto F
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a0
F:
	if l == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[17])))
	if int32(uint32(w)>>16) != l {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	T = c + a1
	U = w & 65535
	V = U << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ce
	cS = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cS
G:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ap
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ci
	Fn9881(m, b+2784, b+208, b+192)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	W = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l3)))
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cl == 7 {
		goto H
	}
	n = W
I:
	if n == 0 {
		o = W
		goto J
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a4
J:
	if o == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[18])))
	if int32(uint32(x)>>16) != o {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	X = c + a5
	Y = x & 65535
	Z = Y << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cm
	cU = *(*float64)(unsafe.Add(a, uint32(X+Z+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cU
K:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	ar = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9870(m, b+2784, b+160, b+144, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l3)))
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cr == 7 {
		goto L
	}
	p = aa
M:
	if p == 0 {
		q = aa
		goto N
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a8
N:
	if q == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[19])))
	if int32(uint32(y)>>16) != q {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ab = c + a9
	ac = y & 65535
	ad = ac << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cs
	cW = *(*float64)(unsafe.Add(a, uint32(ab+ad+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cW
O:
	at = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	Fn9881(m, b+2784, b+96, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l3)))
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cx == 7 {
		goto P
	}
	r = ae
Q:
	if r == 0 {
		s = ae
		goto R
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bc
R:
	if s == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[20])))
	if int32(uint32(z)>>16) != s {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	af = c + bd
	ag = z & 65535
	ah = ag << 3
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cy
	cY = *(*float64)(unsafe.Add(a, uint32(af+ah+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = cY
S:
	av = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	cB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cC
	Fn10157(m, b+656, b+48, 136600, 3894000)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	cH = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	Fn9870(m, b+2784, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
C:
	if ao == 0 {
		goto b
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cc
	aZ = Fn10003(m, b+240)
	a = m.M
	if aZ == 0 {
		goto b
	}
	goto h
D:
	k = base.I32_trunc_sat_f64_u(cR)
	goto E
i:
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	Fn9162(m, b+2784, b+224, 444040, 3893712)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto G
H:
	n = base.I32_trunc_sat_f64_u(cT)
	goto I
j:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = co
	Fn9162(m, b+2784, b+176, 444072, 3893784)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto K
L:
	p = base.I32_trunc_sat_f64_u(cV)
	goto M
k:
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	Fn9162(m, b+2784, b+112, 444040, 3893856)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto O
P:
	r = base.I32_trunc_sat_f64_u(cX)
	goto Q
l:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	Fn9162(m, b+2784, b+64, 443768, 3893928)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto S
A:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto B
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, aq, c, e, f, z, g, ar, h, s, as, A, B int32
	var C, at, au, D, i, av, j, t, aw, E, F, G, ax, H, I, k int32
	var ay, l, u, az, J, K, L, aA, aB, aC, N, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, O, n, aQ, o, v, aR, P, Q int32
	var R, aS, aT, S, p, aU, q, w, aV, T, U, V, aW, aX, aY, aZ int32
	var a0 int32
	var d, W, X, a1, a2, a3, a4, x, a5, a6, a7, a8, a9, ba, bb, r int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, Y, bD, bE, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, y, Z, b7, b8, b9, ca int64
	var cb, cc, cd, ce, aa, ab, cf, cg, ch, ci, cj, ck, ac, ad, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, ae, af, ag, ah, cv, cw, cx, cy int64
	var cz, cA, cB, cC, ai, aj, cD, cE, cF, cG, cH, ak, al, cI, cJ, cK float64
	var cL, cM, cN, cO, am float64
	an = m.G0
	b = an - 2880
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+816)) < 131073 {
		goto d
	}
	Fn8678(m, b+816)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	aq = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, aq, 2)
	a = m.M
	f = c + e
	cz = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cz
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(W)
	if uint32(base.I32_wrap_i64(W)) < 3 {
		goto p
	}
	Fn10056(m, e)
	a = m.M
p:
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cA
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(X)
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	z = 0
	cB = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a1 == 7 {
		goto r
	}
	g = z
s:
	if g == 0 {
		h = z
		goto t
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ar
t:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[21])))
	if int32(uint32(s)>>16) != h {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	A = c + as
	B = s & 65535
	C = B << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a2
	cC = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cC
u:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = x
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	if 1 < uint64(x+-1) {
		goto v
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto b
	}
w:
	D = 0
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto x
	}
	i = D
y:
	if i == 0 {
		j = D
		goto z
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = av
z:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[22])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	E = c + aw
	F = t & 65535
	G = F << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a9
	cE = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cE
A:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bc
	if r == 0 {
		goto g
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+800))
	H = base.I32_trunc_sat_f64_u(cF)
	if r != 7 {
		goto B
	}
	if H == 0 {
		goto g
	}
B:
	I = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bd == 7 {
		goto C
	}
	k = I
D:
	if k == 0 {
		l = I
		goto E
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ay
E:
	if l == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[23])))
	if int32(uint32(u)>>16) != l {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	J = c + az
	K = u & 65535
	L = K << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = be
	cH = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cH
F:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bi
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = Fn10113(m, aB+3416, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aC)
	N = base.I32_wrap_i64(r)
	if N == 81 {
		goto G
	}
	if N != 72 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	if aD == 0 {
		goto I
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	Fn10157(m, b+720, b+416, 450168, 4021656)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bs
	Fn9876(m, b+736, b+400, b+384, b+368, b+352)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
J:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bA
i:
	cI = *(*float64)(unsafe.Add(a, uint32(b)+752))
	y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 0
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Z
	if y != Z {
		goto K
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_le(cJ, float64(0)) != 0 {
		goto j
	}
L:
	O = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 7 {
		goto M
	}
	n = O
N:
	if n == 0 {
		o = O
		goto O
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aQ
O:
	if o == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[24])))
	if int32(uint32(v)>>16) != o {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	P = c + aR
	Q = v & 65535
	R = Q << 3
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cc
	cL = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cL
P:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	Fn10157(m, b+784, b+160, 445432, 4021872)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	S = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf == 7 {
		goto Q
	}
	p = S
R:
	if p == 0 {
		q = S
		goto S
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aU
S:
	if q == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[25])))
	if int32(uint32(w)>>16) != q {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	T = c + aV
	U = w & 65535
	V = U << 3
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cg
	cN = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cN
T:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	if base.I32_wrap_i64(y) != 4 {
		goto U
	}
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	cl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn9070(m, b+2864, 1, b+112, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
V:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	Fn9878(m, b+2864, b+80, b+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	ag = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
m:
	m.G0 = b + 2880
	return
a:
	return
r:
	g = base.I32_trunc_sat_f64_u(cB)
	goto s
e:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	Fn9162(m, b+2864, b+640, 443848, 4021296)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto m
v:
	if x == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a7
	au = Fn10003(m, b+624)
	a = m.M
	if au != 0 {
		goto w
	}
	goto b
x:
	i = base.I32_trunc_sat_f64_u(cD)
	goto y
f:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bb
	Fn9162(m, b+2864, b+608, 443848, 4021368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
	goto i
c:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	Fn9053(m, b+736, b+464, b+448, b+432)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto n
g:
	Fn10017(m, 42, 97192)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = base.I32_trunc_sat_f64_u(cG)
	goto D
h:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bg
	Fn9162(m, b+2864, b+592, 450648, 4021440)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto F
H:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bQ
	Fn10157(m, b+704, b+288, 450168, 6227016)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bY
	Fn9876(m, b+752, b+272, b+256, b+240, b+224)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto i
G:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	Fn8778(m, b+688, b+576)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(Y+-1) {
		goto W
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+688))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto o
	}
	goto c
I:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	Fn8727(m, b+736, b+336, b+320, b+304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto J
o:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bG
	Fn10157(m, b+720, b+544, 450168, 4021728)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bO
	Fn9876(m, b+736, b+528, b+512, b+496, b+480)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto n
W:
	if Y == 0 {
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	aH = Fn10003(m, b+560)
	a = m.M
	if aH == 0 {
		goto c
	}
	goto o
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto m
K:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ca
	aO = Fn10149(m, b+208, b+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if 0 < aO {
		goto L
	}
	goto j
M:
	n = base.I32_trunc_sat_f64_u(cK)
	goto N
k:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	Fn9162(m, b+2864, b+176, 443848, 4021800)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto P
Q:
	p = base.I32_trunc_sat_f64_u(cM)
	goto R
l:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	Fn9162(m, b+2864, b+144, 448304, 4021944)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto T
U:
	if y == 1 {
		am = cI
		goto X
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	Fn9067(m, b+2864, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	am = cO
X:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(am, float64(-1))
	goto V
}
func Fn4381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, aJ, aK, H, c, e, aL, f, v, aM, I, J, K, aN, aO int32
	var L, g, aP, h, w, aQ, N, O, P, aR, aS, aT, aU, Q, i, aV int32
	var j, x, aW, R, S, T, aX, aY, U, k, aZ, l, y, a0, V, W int32
	var X, a1, a2, a3, Y, n, a4, o, z, a5, Z, aa, ab, a6, a7, a8 int32
	var a9, ac, p, ba, q, A, bb, ad, ae, af, bc, bd, ag, r, be, s int32
	var B, bf, ah, ai, aj, bg, bh, ak, t, bi, u, C, bj, al, am, an int32
	var bk, bl, bm, bn int32
	var d, bo, bp, bq, br, bs, bt, D, E, ao, ap, bu, bv, bw, bx, by int64
	var bz, aq, ar, bA, bB, bC, bD, as, bE, bF, bG, bH, bI, bJ, at, au int64
	var av, aw, bK, bL, bM, bN, bO, bP, bQ, bR, ax, ay, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, az, aA, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, F, G, aB, aC, ck, cl int64
	var cm, cn, co, cp, aD, aE, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aF int64
	var cK, cL, cM, cN, aG, aH, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX float64
	var cY, cZ float64
	aI = m.G0
	b = aI - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aJ-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq == 7 {
		goto m
	}
	e = H
n:
	if e == 0 {
		f = H
		goto o
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aL
o:
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[26])))
	if int32(uint32(v)>>16) != f {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	I = c + aM
	J = v & 65535
	K = J << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	cL = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cL
p:
	D = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = D
	ao = 4683232889314213888
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = E
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ao
	Fn9870(m, b+624, b+544, b+528, b+512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bw == 7 {
		goto q
	}
	g = L
r:
	if g == 0 {
		h = L
		goto s
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aP
s:
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[27])))
	if int32(uint32(w)>>16) != h {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + aQ
	O = w & 65535
	P = O << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	cN = *(*float64)(unsafe.Add(a, uint32(N+P+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cN
t:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aq
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	Fn9881(m, b+624, b+480, b+464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	Fn10157(m, b+720, b+448, 132904, 3817248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(as+-1) {
		goto u
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) == 1 {
		goto f
	}
b:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ct
	ak = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cu == 7 {
		goto v
	}
	t = ak
w:
	if t == 0 {
		u = ak
		goto x
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bi
x:
	if u == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[28])))
	if int32(uint32(C)>>16) != u {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	al = c + bj
	am = C & 65535
	an = am << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cv
	cZ = *(*float64)(unsafe.Add(a, uint32(al+an+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cZ
y:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	Fn10157(m, b+672, b+48, 127048, 3817968)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	Fn9870(m, b+624, b+32, b+16, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bn == 0 {
		goto z
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
A:
	m.G0 = b + 2784
	return
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(cK)
	goto n
d:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	Fn9162(m, b+624, b+560, 444072, 3817104)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto p
q:
	g = base.I32_trunc_sat_f64_u(cM)
	goto r
e:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	Fn9162(m, b+624, b+496, 444040, 3817176)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto t
f:
	Q = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto B
	}
	i = Q
C:
	if i == 0 {
		j = Q
		goto D
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aV
D:
	if j == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != j {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	R = c + aW
	S = x & 65535
	T = S << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bH
	cP = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cP
E:
	at = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	av = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bK
	Fn9870(m, b+624, b+400, b+384, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bN
	U = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto F
	}
	k = U
G:
	if k == 0 {
		l = U
		goto H
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aZ
H:
	if l == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != l {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + a0
	W = y & 65535
	X = W << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bP
	cR = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cR
I:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ax
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	Fn10157(m, b+656, b+336, 132904, 3817464)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	Fn9870(m, b+624, b+320, b+304, b+288)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 7 {
		goto J
	}
	n = Y
K:
	if n == 0 {
		o = Y
		goto L
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a4
L:
	if o == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[31])))
	if int32(uint32(z)>>16) != o {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + a5
	aa = z & 65535
	ab = aa << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b1
	cT = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cT
M:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	Fn10157(m, b+624, b+256, 132904, 3817608)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	Fn10157(m, b+640, b+240, 127912, 3817680)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	Fn9870(m, b+624, b+224, b+208, b+192)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cf
	ac = 0
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cg == 7 {
		goto N
	}
	p = ac
O:
	if p == 0 {
		q = ac
		goto P
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = ba
P:
	if q == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(A)>>16) != q {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ad = c + bb
	ae = A & 65535
	af = ae << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ch
	cV = *(*float64)(unsafe.Add(a, uint32(ad+af+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cV
Q:
	F = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	aB = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aB
	Fn9870(m, b+624, b+160, b+144, b+128)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = 0
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto R
	}
	r = ag
S:
	if r == 0 {
		s = ag
		goto T
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = be
T:
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[33])))
	if int32(uint32(B)>>16) != s {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ah = c + bf
	ai = B & 65535
	aj = ai << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cn
	cX = *(*float64)(unsafe.Add(a, uint32(ah+aj+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cX
U:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	Fn9881(m, b+624, b+96, b+80)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
u:
	if as == 0 {
		goto b
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	aU = Fn10003(m, b+432)
	a = m.M
	if aU == 0 {
		goto b
	}
	goto f
B:
	i = base.I32_trunc_sat_f64_u(cO)
	goto C
h:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	Fn9162(m, b+624, b+416, 444056, 3817320)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto E
F:
	k = base.I32_trunc_sat_f64_u(cQ)
	goto G
i:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bR
	Fn9162(m, b+624, b+352, 443768, 3817392)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto I
J:
	n = base.I32_trunc_sat_f64_u(cS)
	goto K
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	Fn9162(m, b+624, b+272, 443768, 3817536)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto M
N:
	p = base.I32_trunc_sat_f64_u(cU)
	goto O
k:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	Fn9162(m, b+624, b+176, 444056, 3817752)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto Q
R:
	r = base.I32_trunc_sat_f64_u(cW)
	goto S
l:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	Fn9162(m, b+624, b+112, 444040, 3817824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto U
v:
	t = base.I32_trunc_sat_f64_u(cY)
	goto w
g:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	Fn9162(m, b+624, b+64, 443768, 3817896)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto y
z:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto A
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var az, b, aA, aB, I, J, aC, aD, t, d, aE, K, aF, L, aG, aH int32
	var e, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var f, N, O, u, aS, aT, aU, aV, P, v, aW, aX, o, Q, aY, aZ int64
	var a0, a1, a2, R, a3, S, T, a4, w, a5, p, U, V, W, a6, x int64
	var h, X, Y, Z, a7, y, aa, ab, ac, a8, z, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, A, bi, q, ad, ae, af, bj, B, ag, ah, ai, bk int64
	var C, aj, ak, al, bl, D, bm, bn, bo, bp, bq, br, bs, bt, bu, am int64
	var an, r, ao, ap, bv, bw, bx, by, bz, bA, bB, bC, bD, E, bE, s int64
	var aq, ar, as, bF, F, at, au, av, bG, G, aw, ax, ay, bH, H, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, i, bV, bW, bX, g, bY, bZ, j, c, b0, k, l, b1, b2, n float64
	az = m.G0
	b = az - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aA-(b+752)) < 131073 {
		goto k
	}
	Fn8678(m, b+752)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(N) != 0 {
		u = N
		goto u
	}
	O = 72
	I = 0
	J = Fn10106(m, I, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(J)
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+aC))) = I
	u = O
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aD != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l6))) = 4684026736709468160
v:
	aS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aV
	bU = *(*float64)(unsafe.Add(a, uint32(l7)))
	P = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	Fn9120(m, b+688, 5)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = t + base.I32_trunc_sat_f64_u(bV)
	bW = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bW
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	aE = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681488514116747264
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(v)
	aW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aW)
	bX = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bX
	aX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aX)
	K = base.I32_wrap_i64(P)
	if K != 0 {
		goto w
	}
	o = 7
x:
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(o)
	aF = 5
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aF)
	if K != 0 {
		goto y
	}
	g = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	L = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	if L != 0 {
		goto A
	}
	aG = Fn10115(m, 188064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aG)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Q
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a0
	Fn9394(m, b+640, b+376, 2174568, b+360)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
B:
	e = t + l1
	bY = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bY
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	R = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	Fn10157(m, b+704, b+344, 98256, 2802984)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a4
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	Fn10157(m, b+640, b+328, 127048, 2803056)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+704))
	U = w + -1
	if 3 < uint64(U) {
		goto b
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto C
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto D
	}
	W = V
E:
	x = W
l:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	c = *(*float64)(unsafe.Add(a, uint32(b)+736))
	h = *(*int64)(unsafe.Add(a, uint32(b)+744))
	X = h + -1
	if 3 < uint64(X) {
		goto c
	}
	switch base.I32_wrap_i64(X) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto F
	}
	Y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Y) {
		goto G
	}
	Z = Y
H:
	y = Z
m:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	aa = v + -1
	if 3 < uint64(aa) {
		goto d
	}
	switch base.I32_wrap_i64(aa) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto I
	}
	ab = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ab) {
		goto J
	}
	ac = ab
K:
	z = ac
n:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	Fn9895(m, b+640, b+312, b+296, b+280, 5, b+568)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	b0 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	Fn10157(m, b+640, b+264, 132024, 2803128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = A
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bi
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ad = A + -1
	if 3 < uint64(ad) {
		goto e
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto L
	}
	ae = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ae) {
		goto M
	}
	af = ae
N:
	B = af
o:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = B
	ag = h + -1
	if 3 < uint64(ag) {
		goto f
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
p:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674222664
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = C
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	aj = u + -1
	if 3 < uint64(aj) {
		goto g
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
q:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	Fn9895(m, b+640, b+248, b+232, b+216, 5, b+496)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	b1 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b1
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn10157(m, b+640, b+200, 139232, 2803200)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = r
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ao
	ap = 4684023987930398720
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	Fn9924(m, b+640, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bB
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = b2
	bC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn10157(m, b+640, b+88, 139248, 2803272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bE
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	n = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aq = E + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	ar = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ar) {
		goto V
	}
	as = ar
W:
	F = as
r:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	at = h + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto X
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto Y
	}
	av = au
Z:
	G = av
s:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = -536561674215440
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	aw = o + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aa
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ab
	}
	ay = ax
ac:
	H = ay
t:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = H
	bI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	Fn9895(m, b+640, b+72, b+56, b+40, 5, b+392)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 0 {
		goto ad
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ae:
	m.G0 = b + 2800
	return
a:
	return
w:
	o = P
	goto x
y:
	g = bU
	goto z
A:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	goto B
b:
	x = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
C:
	if base.F64_ge(j, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
af:
	a6 = Fn9997(m, j)
	a = m.M
	x = a6
	goto l
D:
	W = 9221120237041090560
	goto E
c:
	y = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
F:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ag:
	a7 = Fn9997(m, c)
	a = m.M
	y = a7
	goto m
G:
	Z = 9221120237041090560
	goto H
d:
	z = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
I:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ah:
	a8 = Fn9997(m, i)
	a = m.M
	z = a8
	goto n
J:
	ac = 9221120237041090560
	goto K
e:
	B = A<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
L:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ai:
	bj = Fn9997(m, k)
	a = m.M
	B = bj
	goto o
M:
	af = 9221120237041090560
	goto N
f:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
O:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aj:
	bk = Fn9997(m, c)
	a = m.M
	C = bk
	goto p
P:
	ai = 9221120237041090560
	goto Q
g:
	D = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
R:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
ak:
	bl = Fn9997(m, l)
	a = m.M
	D = bl
	goto q
S:
	al = 9221120237041090560
	goto T
h:
	F = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
al:
	bF = Fn9997(m, n)
	a = m.M
	F = bF
	goto r
V:
	as = 9221120237041090560
	goto W
i:
	G = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
X:
	if base.F64_ge(c, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
am:
	bG = Fn9997(m, c)
	a = m.M
	G = bG
	goto s
Y:
	av = 9221120237041090560
	goto Z
j:
	H = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto t
aa:
	if base.F64_ge(g, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
an:
	bH = Fn9997(m, g)
	a = m.M
	H = bH
	goto t
ab:
	ay = 9221120237041090560
	goto ac
ad:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
	goto ae
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, i, j, k, l, ag, ah, ai, aj, ak, al int32
	var am, an, e, f, n, ao, o, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU int32
	var c, p, aV, aW, q, aX, aY, aZ, a0, a1, a2, r, s, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, t, bz, bA int64
	var bB, bC, bD, u, v, w, x, y, bE, bF, bG, bH, bI, bJ, bK, z int64
	var g, bL, bM, bN, bO, bP, bQ, bR, bS, bT, A, bU, bV, B, C, D int64
	var bW, bX, bY, bZ, b0, b1, b2, E, F, b3, b4, G, b5, b6, b7, b8 int64
	var b9, ca, cb, H, h, cc, cd, ce, cf, cg, ch, ci, I, J, K, L int64
	var cj, ck, cl, cm, N, d, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, O int64
	var P, Q, R, S, cy, T, U, V, W, X, Y, Z, aa float64
	ab = m.G0
	b = ab - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ac-(b+1152)) < 131073 {
		goto d
	}
	Fn8678(m, b+1152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(p+-1) {
		goto j
	}
	P = *(*float64)(unsafe.Add(a, uint32(l4)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto e
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aU == 0 {
		goto k
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
l:
	m.G0 = b + 3200
	return
a:
	return
e:
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(q+-1) {
		goto m
	}
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto f
	}
	goto b
j:
	if p == 0 {
		goto b
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aW
	ae = Fn10003(m, b+768)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto e
f:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a2
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn10106(m, i, 2)
	a = m.M
	l = j + k
	*(*int32)(unsafe.Add(a, uint32(l))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(k)
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ag == i {
		goto n
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	Fn10157(m, b+1056, b+736, 178256, 2904936)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a8
	Fn9878(m, b+1024, b+720, b+704)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bc
	Fn9878(m, b+1008, b+688, b+672)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	Fn9876(m, b+1088, b+656, b+640, b+624, b+608)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if o == 81 {
		goto p
	}
	if o != 72 {
		goto q
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ap = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(cy))+12))
	if ap == 0 {
		goto r
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	Fn10157(m, b+928, b+320, 129848, 2905008)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = w
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	if ar != 0 {
		T = float64(87768)
		goto s
	}
	as = Fn9350(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	T = base.F64_convert_i32_u(as)
s:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = T
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = y
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	bI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	Fn9870(m, b+928, b+304, b+288, b+272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bK
t:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bR
g:
	I = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = J
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = K
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	Fn8869(m, b+928, b+144, b+128, b+112)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cm
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	if aP != 0 {
		aa = float64(87744)
		goto u
	}
	aQ = Fn9340(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = base.F64_convert_i32_u(aQ)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aa
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	cp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	Fn9128(m, b+1040, b+96, b+80, b+64, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	Fn9873(m, b+928, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
m:
	if q == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	af = Fn10003(m, b+752)
	a = m.M
	if af == 0 {
		goto b
	}
	goto f
n:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	Fn9878(m, b+1072, b+592, b+576)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bs
	Fn9878(m, b+928, b+560, b+544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bu
	an = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = Fn10049(m, an, 72)
	a = m.M
	f = j + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	Fn10109(m, e, n, b+528)
	a = m.M
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	Fn10109(m, e, 1, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(e)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = t
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	Fn9289(m, b+928, b+496, b+480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bD
	goto o
h:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ci
	goto g
c:
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
	if aK != 0 {
		Z = float64(87768)
		goto v
	}
	aL = Fn9350(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = base.F64_convert_i32_u(aL)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = Z
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = H
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	ce = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ce
	Fn9052(m, b+928, b+368, b+352, b+336)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cg
	goto h
q:
	E = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	Fn10157(m, b+992, b+208, 129848, 6192888)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b4
	aG = *(*int32)(unsafe.Add(a, _consts[35]))
	if aG != 0 {
		Y = float64(87768)
		goto w
	}
	aH = Fn9350(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Y = base.F64_convert_i32_u(aH)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = Y
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = G
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	Fn9870(m, b+928, b+192, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cb
	goto g
p:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	Fn8778(m, b+880, b+464)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(A+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+880))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto i
	}
	goto c
r:
	av = *(*int32)(unsafe.Add(a, _consts[35]))
	if av != 0 {
		U = float64(87768)
		goto y
	}
	aw = Fn9350(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	U = base.F64_convert_i32_u(aw)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = U
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	Fn8724(m, b+928, b+256, b+240, b+224)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bP
	goto t
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	Fn10157(m, b+976, b+432, 129848, 6192816)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[35]))
	if aB != 0 {
		X = float64(87768)
		goto z
	}
	aC = Fn9350(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = base.F64_convert_i32_u(aC)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = X
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = D
	bW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = D
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	Fn9870(m, b+928, b+416, b+400, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b2
	goto h
x:
	if A == 0 {
		goto c
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	az = Fn10003(m, b+448)
	a = m.M
	if az == 0 {
		goto c
	}
	goto i
k:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto l
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, aj, u, ak, al, am, h, d, an, ao, ap, aq, v int32
	var ar, as, at, au, av, aw, ax, ay, o, w, e, az, x, y, aA, aB int32
	var aC, aD, aE, aF, aG, p, z, f, aH, A, B, aI, aJ, aK, i, j int32
	var C, D, aL, aM, aN, aO, aP, aQ, q, E, g, aR, F, G, aS, aT int32
	var aU int32
	var c, aV, aW, H, aX, r, aY, aZ, a0, a1, I, a2, a3, a4, a5, a6 int64
	var a7, a8, J, k, a9, ba, bb, l, bc, bd, K, be, L, N, bf, O int64
	var bg, bh, P, bi, Q, bj, bk, R, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, S, bu, bv, bw, bx, T, by, s, bz, bA, bB, U, bC, bD, bE int64
	var bF, bG, V, bH, bI, bJ, bK, bL, W, bM, bN, X, bO, Y, bP, bQ int64
	var Z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, aa int64
	var b0, b1, b2, b3, b4, n, b5, b6, b7, b8, b9, ca, cb, ab, ac, cc float64
	var cd, ce, cf, cg, t, ad, ch, ci, cj, ck, cl, cm, cn, ae, af, co float64
	ag = m.G0
	b = ag - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+864)) < 131073 {
		goto c
	}
	Fn8678(m, b+864)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	Fn10157(m, b+832, b+544, 3152, 5541576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	r = H & 4294967295
	if r != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ak = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(b0))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ak)
	h = u
j:
	d = h + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	Fn10157(m, b+800, b+512, 724936, 5541648)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if a3 != 1 {
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if a4 != 1 {
		goto d
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_le(b2, b3) == 0 {
		goto e
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2928
	return
a:
	return
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	Fn9872(m, b+2912, b+528)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	h = am
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	v = h + aq
	J = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))))
	b4 = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	Fn9870(m, b+2912, b+464, b+448, b+432)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	n = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn10157(m, b+2912, b+416, 710344, 5541720)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	if base.I32_wrap_i64(K) != 72 {
		goto k
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	at = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(b5))+12))
	if at == 0 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	Fn10157(m, b+2912, b+256, 111680, 5541792)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b6
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	Fn10157(m, b+2912, b+240, 724936, 5541864)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ca = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	cb = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Fn10157(m, b+720, b+224, 721672, 5541936)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(Q+-1) {
		goto m
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ac = float64(0)
	o = base.F64_gt(ab, ac) | base.F64_lt(ab, ac) ^ 1
f:
	w = 7
	Fn9120(m, b+704, w)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+704))
	e = h + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(l)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bh)
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = b8
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cb
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = b9
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if y != 0 {
		goto n
	}
	aA = Fn10115(m, 749720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aA)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	Fn9394(m, b+2912, b+192, 2493888, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
o:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	Fn9870(m, b+816, b+160, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	ao = Fn10149(m, b+496, b+480)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 1 {
		goto b
	}
	goto e
k:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	Fn10157(m, b+704, b+400, 111680, 6296856)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cj
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	Fn10157(m, b+2912, b+384, 724936, 6296928)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cl
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	cm = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	cn = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Fn10157(m, b+656, b+368, 721672, 6297000)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(Y+-1) {
		goto p
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+656))
	af = float64(0)
	q = base.F64_gt(ae, af) | base.F64_lt(ae, af) ^ 1
g:
	E = 7
	Fn9120(m, b+640, E)
	a = m.M
	co = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = h + base.I32_trunc_sat_f64_u(co)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(l)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bN)
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cn
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = cm
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(q)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	if G != 0 {
		goto q
	}
	aS = Fn10115(m, 906936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aS)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	Fn9394(m, b+2912, b+336, 5542152, b+320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
r:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bZ
	Fn9870(m, b+2912, b+304, b+288, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	cd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cd
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	Fn10157(m, b+2912, b+112, 724936, 5542008)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cf
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	cg = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn10157(m, b+2912, b+96, 721672, 5542080)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = t
	if 1 < uint64(s+-1) {
		goto s
	}
	ad = float64(0)
	p = base.F64_gt(t, ad) | base.F64_lt(t, ad) ^ 1
h:
	z = 7
	Fn9120(m, b+736, z)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = h + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	aH = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bv)
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(A)
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694671040058490880
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4607182418800017408
	ci = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ci
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = cg
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if B != 0 {
		goto t
	}
	aI = Fn10115(m, 749792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aI)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	Fn9394(m, b+2912, b+64, 2493960, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	i = Fn10049(m, aK, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	Fn10109(m, i, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(i)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn9301(m, b+816, b+C, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
m:
	if base.B2i32(Q == 0) != 0 {
		o = 1
		goto f
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	ay = Fn10003(m, b+208)
	a = m.M
	o = base.B2i32(ay == 0)
	goto f
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(y)
	goto o
s:
	if base.B2i32(s == 0) != 0 {
		p = 1
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	aG = Fn10003(m, b+80)
	a = m.M
	p = base.B2i32(aG == 0)
	goto h
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto u
p:
	if base.B2i32(Y == 0) != 0 {
		q = 1
		goto g
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	aQ = Fn10003(m, b+352)
	a = m.M
	q = base.B2i32(aQ == 0)
	goto g
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(G)
	goto r
}
func Fn5151(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, aj, u, ak, al, am, h, d, an, ao, ap, aq, v int32
	var ar, as, at, au, av, aw, ax, ay, o, w, e, az, x, y, aA, aB int32
	var aC, aD, aE, aF, aG, p, z, f, aH, A, B, aI, aJ, aK, i, j int32
	var C, D, aL, aM, aN, aO, aP, aQ, q, E, g, aR, F, G, aS, aT int32
	var aU int32
	var c, aV, aW, H, aX, r, aY, aZ, a0, a1, I, a2, a3, a4, a5, a6 int64
	var a7, a8, J, k, a9, ba, bb, l, bc, bd, K, be, L, N, bf, O int64
	var bg, bh, P, bi, Q, bj, bk, R, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, S, bu, bv, bw, bx, T, by, s, bz, bA, bB, U, bC, bD, bE int64
	var bF, bG, V, bH, bI, bJ, bK, bL, W, bM, bN, X, bO, Y, bP, bQ int64
	var Z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, aa int64
	var b0, b1, b2, b3, b4, n, b5, b6, b7, b8, b9, ca, cb, ab, ac, cc float64
	var cd, ce, cf, cg, t, ad, ch, ci, cj, ck, cl, cm, cn, ae, af, co float64
	ag = m.G0
	b = ag - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+864)) < 131073 {
		goto c
	}
	Fn8678(m, b+864)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	Fn10157(m, b+832, b+544, 3152, 5543592)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = H
	aX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	r = H & 4294967295
	if r != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ak = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(b0))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ak)
	h = u
j:
	d = h + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	Fn10157(m, b+800, b+512, 725136, 5543664)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if a3 != 1 {
		goto d
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if a4 != 1 {
		goto d
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_ge(b2, b3) == 0 {
		goto e
	}
b:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.G0 = b + 2928
	return
a:
	return
i:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	Fn9872(m, b+2912, b+528)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	h = am
	goto j
e:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	v = h + aq
	J = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))))
	b4 = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = J
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	Fn9870(m, b+2912, b+464, b+448, b+432)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	n = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bd
	Fn10157(m, b+2912, b+416, 710344, 5543736)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	be = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	if base.I32_wrap_i64(K) != 72 {
		goto k
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	at = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(b5))+12))
	if at == 0 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	Fn10157(m, b+2912, b+256, 111680, 5543808)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = b6
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	Fn10157(m, b+2912, b+240, 725136, 5543880)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	b9 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ca = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	bi = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	cb = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Fn10157(m, b+720, b+224, 721672, 5543952)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(Q+-1) {
		goto m
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ac = float64(0)
	o = base.F64_gt(ab, ac) | base.F64_lt(ab, ac) ^ 1
f:
	w = 7
	Fn9120(m, b+704, w)
	a = m.M
	cc = *(*float64)(unsafe.Add(a, uint32(b)+704))
	e = h + base.I32_trunc_sat_f64_u(cc)
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(l)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bh)
	x = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = b8
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cb
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = b9
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = base.F64_convert_i32_u(o)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	if y != 0 {
		goto n
	}
	aA = Fn10115(m, 749864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(aA)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	Fn9394(m, b+2912, b+192, 2494032, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
o:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bt
	Fn9870(m, b+816, b+160, b+144, b+128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
d:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	ao = Fn10149(m, b+496, b+480)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if uint32(ao) < 2 {
		goto b
	}
	goto e
k:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	Fn10157(m, b+704, b+400, 111680, 6297144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cj
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	Fn10157(m, b+2912, b+384, 725136, 6297216)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cl
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	cm = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bO
	cn = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Fn10157(m, b+656, b+368, 721672, 6297288)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(Y+-1) {
		goto p
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+656))
	af = float64(0)
	q = base.F64_gt(ae, af) | base.F64_lt(ae, af) ^ 1
g:
	E = 7
	Fn9120(m, b+640, E)
	a = m.M
	co = *(*float64)(unsafe.Add(a, uint32(b)+640))
	g = h + base.I32_trunc_sat_f64_u(co)
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(l)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(bN)
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(g)+22)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cn
	*(*float64)(unsafe.Add(a, uint32(g)+64)) = cm
	*(*float64)(unsafe.Add(a, uint32(g)+72)) = base.F64_convert_i32_u(q)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	if G != 0 {
		goto q
	}
	aS = Fn10115(m, 907008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(aS)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	Fn9394(m, b+2912, b+336, 5544168, b+320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
r:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bZ
	Fn9870(m, b+2912, b+304, b+288, b+272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	cd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cd
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	Fn10157(m, b+2912, b+112, 725136, 5544024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cf = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cf
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	cg = *(*float64)(unsafe.Add(a, uint32(d)+24))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	by = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	Fn10157(m, b+2912, b+96, 721672, 5544096)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = t
	if 1 < uint64(s+-1) {
		goto s
	}
	ad = float64(0)
	p = base.F64_gt(t, ad) | base.F64_lt(t, ad) ^ 1
h:
	z = 7
	Fn9120(m, b+736, z)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+736))
	f = h + base.I32_trunc_sat_f64_u(ch)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	aH = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(bv)
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(A)
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694672758045409280
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4607182418800017408
	ci = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = ci
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = cg
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = base.F64_convert_i32_u(p)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if B != 0 {
		goto t
	}
	aI = Fn10115(m, 749936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aI)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	bC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	Fn9394(m, b+2912, b+64, 2494104, b+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
u:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	i = Fn10049(m, aK, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	C = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + C
	D = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	bF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	Fn10109(m, i, D, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(i)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn9301(m, b+816, b+C, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
m:
	if base.B2i32(Q == 0) != 0 {
		o = 1
		goto f
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	ay = Fn10003(m, b+208)
	a = m.M
	o = base.B2i32(ay == 0)
	goto f
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(y)
	goto o
s:
	if base.B2i32(s == 0) != 0 {
		p = 1
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bA
	aG = Fn10003(m, b+80)
	a = m.M
	p = base.B2i32(aG == 0)
	goto h
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto u
p:
	if base.B2i32(Y == 0) != 0 {
		q = 1
		goto g
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bQ
	aQ = Fn10003(m, b+352)
	a = m.M
	q = base.B2i32(aQ == 0)
	goto g
q:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(G)
	goto r
}
func Fn5499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, h, c, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, o, p, ax, ay, az, aA, q, e, aB, aC, aD, r, aE, aF, aG int32
	var s, t, aH, aI, aJ, aK, u, f, aL, aM, aN, v, aO, aP, aQ, i int32
	var j, w, x, aR, aS, y, z, aT, aU, aV, aW, A, g, aX, aY, aZ int32
	var B, a0, a1, a2 int32
	var d, a3, a4, C, a5, a6, a7, a8, a9, D, ba, bb, bc, E, bd, be int64
	var F, bf, bg, bh, G, bi, bj, bk, bl, bm, bn, bo, H, I, bp, bq int64
	var J, K, br, bs, bt, bu, L, N, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, O, P, bE, bF, Q, R, bG, bH, bI, bJ, bK, S, bL, bM, bN int64
	var bO, bP, T, bQ, bR, bS, U, V, bT, W, X, bU, bV, Y, Z, bW int64
	var bX, bY, bZ, b0, aa, b1, b2, b3, b4, b5, b6, b7, b8, b9, ab, ac int64
	var ca, cb, ad, ae, af, cc, ag, ah, cd, ce, k, cf, cg, ai, ch, ci float64
	var l, cj, ck, cl, cm, cn, co, n, cp, cq, cr, cs, ct float64
	aj = m.G0
	b = aj - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ak-(b+1136)) < 131073 {
		goto b
	}
	Fn8678(m, b+1136)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a4
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a5
	Fn10157(m, b+1088, b+656, 123632, 5507736)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a7
	an = Fn10129(m, b+640, 733016, 9)
	a = m.M
	if an != 0 {
		goto i
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	Fn9919(m, b+1120, b+624)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	cb = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cb
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
	Fn9886(m, b+960, b+608, b+592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(E+-1) {
		goto j
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto c
	}
d:
	af = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	cc = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cc
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	Fn9886(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(G+-1) {
		goto k
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto e
	}
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	Fn10157(m, b+1056, b+512, 710344, 5507808)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	if au != 72 {
		goto l
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	av = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(cd))+12))
	if av == 0 {
		goto m
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	Fn10157(m, b+928, b+320, 111680, 5507880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bo
	ce = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = ce
	o = 0
	p = Fn10106(m, o, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+p))) = o
	k = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = k
	cf = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cf
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	bq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Fn9212(m, b+928, b+304, b+288)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = k
	cg = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cg
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	Fn9212(m, b+928, b+272, b+256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn10157(m, b+928, b+240, 3152, 5507952)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ai
	L = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = L
	ch = *(*float64)(unsafe.Add(a, uint32(c)+56))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	q = 6
	Fn9120(m, b+992, q)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+992))
	e = h + base.I32_trunc_sat_f64_u(ci)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aA)
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aB)
	aC = 18627
	*(*uint16)(unsafe.Add(a, uint32(e)+17)) = uint16(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(L)
	aD = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694514016054149120
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = ai
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = ch
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	if r != 0 {
		goto n
	}
	aE = Fn10115(m, 733136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aE)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	Fn9394(m, b+928, b+224, 2488056, b+208)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
o:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bD
	Fn9870(m, b+928, b+192, b+176, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
g:
	Fn9120(m, b+928, 2)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
h:
	m.G0 = b + 3184
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto h
j:
	if E == 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	aq = Fn10003(m, b+576)
	a = m.M
	if aq == 0 {
		goto d
	}
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
k:
	if G == 0 {
		goto f
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	as = Fn10003(m, b+528)
	a = m.M
	if as == 0 {
		goto f
	}
	goto e
l:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	Fn10157(m, b+928, b+496, 111680, 6292464)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bT
	co = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = co
	y = 0
	z = Fn10106(m, y, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+z))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	n = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = n
	cp = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cp
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	Fn9212(m, b+928, b+480, b+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = n
	cq = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cq
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Z
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	Fn9212(m, b+928, b+448, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	Fn10157(m, b+928, b+416, 3152, 6292536)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+928))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cs = *(*float64)(unsafe.Add(a, uint32(c)+56))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	A = 6
	Fn9120(m, b+976, A)
	a = m.M
	ct = *(*float64)(unsafe.Add(a, uint32(b)+976))
	g = h + base.I32_trunc_sat_f64_u(ct)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aW)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aX)
	aY = 18627
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aY)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(b0)
	aZ = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694514016054149120
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = cr
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = cs
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	if B != 0 {
		goto p
	}
	a0 = Fn10115(m, 906200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(a0)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	Fn9394(m, b+928, b+400, 5508096, b+384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
q:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	Fn9870(m, b+928, b+368, b+352, b+336)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto g
m:
	s = 0
	t = Fn10106(m, s, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+t))) = s
	l = base.F64_convert_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = l
	cj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cj
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	bE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn9212(m, b+928, b+144, b+128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = l
	ck = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ck
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Q
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = R
	bG = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn9212(m, b+928, b+112, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+928, b+80, 3152, 5508024)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+928))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	cm = *(*float64)(unsafe.Add(a, uint32(c)+56))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	u = 6
	Fn9120(m, b+1024, u)
	a = m.M
	cn = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	f = h + base.I32_trunc_sat_f64_u(cn)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aK)
	aL = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aL)
	aM = 18627
	*(*uint16)(unsafe.Add(a, uint32(f)+17)) = uint16(aM)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bK)
	aN = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694514016054149120
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694544596221296640
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = l
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cl
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = cm
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if v != 0 {
		goto r
	}
	aO = Fn10115(m, 733200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aO)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	Fn9394(m, b+928, b+64, 2488128, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	i = Fn10049(m, aQ, 72)
	a = m.M
	j = h + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	w = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + w
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	Fn10109(m, i, x, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(i)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	Fn9301(m, b+928, b+w, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(r)
	goto o
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(v)
	goto s
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	goto q
}
func Fn6114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, aI, aJ, aK, aL, u, K, L, N, O, P, aM, aN, aO, aP int64
	var f, aQ, v, Q, aR, aS, w, aT, aU, x, R, g, S, T, aV, aW int64
	var l, aX, U, V, aY, aZ, y, W, X, Y, a0, a1, Z, h, a2, z int64
	var aa, a3, a4, A, ab, a5, a6, ac, ad, a7, a8, ae, a9, af, ba, bb int64
	var bc, bd, be, bf, bg, ag, bh, bi, ah, bj, bk, ai, bl, bm, aj, bn int64
	var bo, bp, bq, br, bs, ak, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, al int64
	var bH, b, B, bI, bJ, am, bK, bL, bM, p, bN, bO, bP, bQ, bR, bS int32
	var an, q, d, ao, bT, C, D, ap, bU, bV, aq, bW, bX, n, E, bY int32
	var bZ, b0, ar, b1, e, r, b2, b3, b4, as, at, F, b5, b6, b7, au int32
	var b8, b9, ca, av, i, cb, aw, cc, cd, ax, ce, cf, cg, ay, ch, ci int32
	var cj, ck, s, j, az, cl, cm, G, o, cn, aA, co, aB, aC, cp, cq int32
	var cr int32
	var cs, ct, aD, cu, H, I, cv, aE, aF, t, aG, cw, cx, aH, cy, J float64
	var cz, cA, cB, cC, cD, cE float64
	_ = bO
	c = 0
	bH = m.G0
	b = bH - 880
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if B != 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= bI {
		goto q
	}
	u = -2251799813685248
r:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = L
	N = 4687723844557864960
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = O
	Fn9888(m, b+848, b+496, b+480)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bQ == 72 {
		goto s
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	Fn9115(m, b+832, b+464)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	Fn10116(m, b+448)
	a = m.M
s:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	cs = *(*float64)(unsafe.Add(a, uint32(b)+848))
	an = bS
	q = base.I32_trunc_sat_f64_u(cs)
	d = 0
t:
	ao = an
u:
	switch ao + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if bT != 72 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + q
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if ap <= d {
		goto f
	}
	if uint32(ap) <= uint32(d) {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bU) <= uint32(d) {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = *(*int64)(unsafe.Add(a, uint32(C+bV+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	w = 1
	H = base.F64_reinterpret_i64(f)
i:
	e = C
	l = w
	r = d + 1
	t = H
g:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	aX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	Fn9918(m, b+800, b+336)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	V = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	Fn9879(m, b+784, b+320, b+304)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+784))
	y = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if y == 1 {
		goto z
	}
	if base.I32_wrap_i64(y) == 1 {
		goto j
	}
A:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	bh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	bj = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	Fn9874(m, b+768, b+128, b+112, b+96)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if y != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_add(aG, float64(1))
C:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	Fn9877(m, b+720, b+48, b+32)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+720))
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	s = 2
	Fn9120(m, b+736, s)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+736))
	j = e + base.I32_trunc_sat_f64_u(cC)
	cD = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = cD
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(br)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = cB
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(s)
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if az != 0 {
		goto D
	}
	cl = Fn10115(m, 710040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(cl)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Fn9394(m, b+720, b+16, 2469336, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	G = s
k:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bx
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = G
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bB
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = r
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if o == 0 {
		goto b
	}
	cn = 0
	aA = *(*int32)(unsafe.Add(a, _consts[49]))
	if aA == cn {
		goto b
	}
	if uint32(o) < uint32(aA) {
		goto E
	}
	co = *(*int32)(unsafe.Add(a, _consts[50]))
	aB = int32(uint32(o) >> 5)
	aC = co + aB&134217472 + aB&224
	bC = *(*int64)(unsafe.Add(a, uint32(aC)))
	bD = *(*int64)(unsafe.Add(a, uint32(aC)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(bD^-1) == 0 {
		goto b
	}
E:
	cp = *(*int32)(unsafe.Add(a, _consts[51]))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(o)>>9)))) = uint8(cq)
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 880
	return
p:
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	if 3 <= uint32(B) {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	an = B
	q = bK
	d = bL
	goto t
q:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	k = *(*int64)(unsafe.Add(a, uint32(l1+bJ)+168))
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
		goto h
	}
	if k&4398046511104 == 0 {
		u = k
		goto r
	}
	am = b + 720
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	goto h
F:
	bM = m.G0
	p = bM - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(p))) = 33554836
	bN = *(*int32)(unsafe.Add(a, _consts[52]))
	bO = Fn9991(m, bN, 33554854, p)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if bE != 0 {
		goto G
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.I32_trunc_sat_f64_u(cE) == 0 {
		goto b
	}
G:
	Fn10117(m)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	Fn9116(m, b+720, b+368)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	Fn10015(m, b+416)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = 1
	goto k
I:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aw)
	goto l
m:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ay
	ao = ay
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cg != 0 {
		goto H
	}
	goto m
v:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ax
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ce == ax {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	Fn10015(m, b+432)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	Fn9207(m, b+720, b+400)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+728))
	I = *(*float64)(unsafe.Add(a, uint32(b)+720))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+832))
	E = n + base.I32_trunc_sat_f64_u(cv)
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(bY) < 3 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 2 < uint32(bZ) {
		goto K
	}
J:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
d:
	T = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(T+-1) {
		goto L
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		e = n
		l = x
		r = d
		t = I
		goto g
	}
	goto f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(q)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	aR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aR
	Fn9424(m, b+720, b+352, d)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+728))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+720))
	w = aS
	H = cu
	goto i
y:
	if f&4398046511104 == 0 {
		goto M
	}
	aq = b + 720
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+720))
	v = aQ
	aD = ct
N:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		H = aD
		goto i
	}
	goto c
M:
	v = int64(uint64(f)>>43) & 255
	aD = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto N
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+b0)+16))
	if g == 0 {
		S = 0
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = S
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
		goto d
	}
	if g&4398046511104 != 0 {
		ar = b + 672
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
L:
	if T == 0 {
		e = n
		l = x
		r = d
		t = I
		goto g
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	b1 = Fn10003(m, b+384)
	a = m.M
	if b1 != 0 {
		goto f
	}
	e = n
	l = x
	r = d
	t = I
	goto g
j:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	Z = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Fn9910(m, b+768, b+288, b+272, b+256)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if as != 72 {
		goto O
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+768))
	at = base.I32_trunc_sat_f64_u(cw)
	F = e + at
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b5 == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b6 == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+b7)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto P
	}
	A = 1
	J = base.F64_reinterpret_i64(h)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = J
o:
	cz = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	av = 2
	Fn9120(m, b+736, av)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(b)+736))
	i = e + base.I32_trunc_sat_f64_u(cA)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(a9)
	cb = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = cz
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if aw != 0 {
		goto I
	}
	cc = Fn10115(m, 710008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(cc)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	ba = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	Fn9394(m, b+720, b+160, 2469264, b+144)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto l
z:
	if base.F64_ne(aG, float64(-1)) != 0 {
		goto A
	}
	goto j
O:
	if as&-129 != 67 {
		goto Q
	}
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	Fn9060(m, b+752, b+208, b+192)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto o
e:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(at)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a3
	Fn9424(m, b+720, b+176, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	cy = *(*float64)(unsafe.Add(a, uint32(b)+720))
	A = a4
	J = cy
	goto n
P:
	if h&4398046511104 == 0 {
		goto R
	}
	au = b + 720
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(au))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+720))
	z = a2
	aH = cx
S:
	if base.I32_wrap_i64(z) != 0 {
		A = z
		J = aH
		goto n
	}
	goto e
R:
	z = int64(uint64(h)>>43) & 255
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto S
Q:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ad
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	Fn9878(m, b+752, b+240, b+224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto o
B:
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn9558(m, b+752, b+80, b+64)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(az)
	G = s
	goto k
}
func Fn7493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, ao, ap, e, o, f, g, aq, p, ar, as, at, au, c, q int32
	var r, av, aw, ax, ay, az, aA, d, aB, h, aC, aD, s, aE, aF, t int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var i, u, a7, a8, a9, v, w, ba, bb, bc, bd, x, be, j, bf, bg int64
	var bh, bi, y, k, bj, z, bk, bl, A, B, bm, bn, l, bo, bp, bq int64
	var n, br, bs, bt, C, bu, bv, D, bw, bx, E, by, bz, bA, F, G int64
	var bB, H, I, J, K, bC, bD, L, N, O, bE, bF, bG, P, Q, R int64
	var bH, bI, bJ, S, T, U, bK, bL, bM, V, W, X, bN, bO, bP, Y int64
	var Z, aa, bQ, bR, bS, ab, ac, ad, bT, bU, bV, ae, af, ag, bW, bX int64
	var bY, ah, ai, aj, bZ, b0, b1, b2, b3, b4, b5, ak int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, al, am float64
	an = m.G0
	b = an - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+1168)) < 131073 {
		goto b
	}
	Fn8678(m, b+1168)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i
	e = Fn10114(m, l1, 6)
	a = m.M
	o = 2
	Fn9120(m, b+1136, o)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	g = f + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	if p != 0 {
		goto e
	}
	ar = Fn10115(m, 455152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ar)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a9
	Fn9394(m, b+1152, b+720, 2269896, b+704)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = v
	w = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = w
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bd
	Fn9304(m, b+1152, b+688, b+672, b+656)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = x
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = be
	if base.I32_wrap_i64(x) == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	Fn9166(m, b+1056, b+640, 6328, b+624, 4058880, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	c = f + e
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(q)
	r = f + q
	y = int64(*(*uint8)(unsafe.Add(a, uint32(r)+576)))
	b7 = *(*float64)(unsafe.Add(a, uint32(r)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b7
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	Fn9881(m, b+1120, b+608, b+592)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if z == 0 {
		goto c
	}
	if z != 7 {
		goto h
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto c
	}
h:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	Fn10157(m, b+1152, b+576, 216696, 4058952)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	A = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = b9
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if B == 0 {
		goto d
	}
	if B != 7 {
		goto j
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto d
	}
j:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	Fn10157(m, b+1056, b+560, 216848, 4059024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = l
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bo
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = cb
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto k
	}
	Fn10056(m, e)
	a = m.M
k:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	Fn10157(m, b+1056, b+544, 184928, 4059096)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = n
	br = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = br
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = cc
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bt
	Fn10157(m, b+1056, b+528, 195976, 4059168)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cd
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bv
	Fn10157(m, b+1056, b+512, 196040, 4059240)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	D = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ce
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = Fn10113(m, d+3506, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 6
	al = base.F64_convert_i32_u(aB)
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = al
	Fn9120(m, b+1056, 2)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bx
	am = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	h = f + base.I32_trunc_sat_f64_u(am)
	aC = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = al
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aD)
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	if s != 0 {
		goto o
	}
	aE = Fn10115(m, 455224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(aE)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	by = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	Fn9394(m, b+1056, b+496, 2269968, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = am
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto q
	}
	Fn10056(m, e)
	a = m.M
q:
	t = d + 3507
	aG = Fn10113(m, t, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(aG)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = G
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	Fn10157(m, b+1056, b+464, 376, 4062840)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = I
	J = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	Fn9136(m, b+1056, b+448, b+432, b+416, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn10113(m, d+3508, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aJ)
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = L
	N = 4691565263307407360
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = N
	O = 6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bG
	Fn9430(m, b+1056, b+400, b+384, b+368)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn10113(m, d+3509, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(aL)
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	Q = 4691565675624267776
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bJ
	Fn9430(m, b+1056, b+352, b+336, b+320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn10113(m, d+3510, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aN)
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	T = 4691566087941128192
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bM
	Fn9430(m, b+1056, b+304, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn10113(m, d+3511, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aP)
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	W = 4691566500257988608
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	Fn9430(m, b+1056, b+256, b+240, b+224)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn10113(m, d+3512, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aR)
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Y
	Z = 4691567874647523328
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	Fn9430(m, b+1056, b+208, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn10113(m, d+3513, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aT)
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	ac = 4691566912574849024
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	Fn9430(m, b+1056, b+160, b+144, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn10113(m, d+3514, 0)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(aV)
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ae
	af = 4691567462330662912
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = af
	ag = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	Fn9430(m, b+1056, b+112, b+96, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn10113(m, d+3515, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aX)
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ah
	ai = 4691568424403337216
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ai
	aj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b1
	Fn9430(m, b+1056, b+64, b+48, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if aZ == 6 {
		goto r
	}
	a0 = Fn10113(m, t, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(a0)
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto s
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	Fn9166(m, b+1056, b+16, 6328, b, 4069176, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
		*(*int64)(unsafe.Add(a, uint32(l0))) = ak
		m.G0 = b + 3216
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(p)
	goto f
s:
	Fn10017(m, 42, 96824)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96968)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto p
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, b, aL, aM, J, c, f, aN, g, w, aO, K, L, N, aP, O int32
	var h, aQ, i, x, aR, P, Q, R, aS, aT, aU, aV, aW, aX, S, j int32
	var aY, k, y, aZ, T, U, V, a0, a1, a2, W, l, a3, n, z, a4 int32
	var X, Y, Z, a5, a6, a7, aa, ab, ac, ad, o, a8, p, A, a9, ae int32
	var af, ag, ba, ah, q, bb, r, B, bc, ai, aj, ak, bd, al, s, be int32
	var t, C, bf, am, an, ao, bg, bh, bi, bj, ap, u, bk, v, D, bl int32
	var aq, ar, as, bm, bn, bo, bp, bq int32
	var d, br, bs, bt, bu, bv, bw, bx, by, at, au, bz, bA, bB, bC, av int64
	var aw, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, E int64
	var b7, ax, b8, b9, ay, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, az, aA, co, cp, cq, cr, aB, aC, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, F, G, aD, aE, cG, cH, cI int64
	var cJ int64
	var cK, cL, cM, cN, aF, cO, cP, cQ, cR, cS, e, aG, H, aH, aI, I float64
	var aJ, cT, cU, cV, cW, cX, cY, cZ, c0 float64
	aK = m.G0
	b = aK - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aL-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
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
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bu
	J = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv == 7 {
		goto l
	}
	f = J
m:
	if f == 0 {
		g = J
		goto n
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aN
n:
	if g == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[57])))
	if int32(uint32(w)>>16) != g {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	K = c + aO
	L = w & 65535
	N = L << 3
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bw
	cL = *(*float64)(unsafe.Add(a, uint32(K+N+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cL
o:
	at = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	O = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bz == 7 {
		goto p
	}
	h = O
q:
	if h == 0 {
		i = O
		goto r
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aQ
r:
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(x)>>16) != i {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + aR
	Q = x & 65535
	R = Q << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bA
	cN = *(*float64)(unsafe.Add(a, uint32(P+R+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cN
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	Fn10157(m, b+592, b+448, 139232, 3374160)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
	aU = Fn10129(m, b+432, 139328, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4639165013028765696
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	if aU != 0 {
		goto t
	}
	aF = float64(139312)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aF
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4639165013028765696
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	bL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	Fn9933(m, b+560, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aW == 0 {
		goto v
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	Fn9166(m, b+544, b+336, 134064, b+320, 3374232, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bS
	S = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto w
	}
	j = S
x:
	if j == 0 {
		k = S
		goto y
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aY
y:
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[59])))
	if int32(uint32(y)>>16) != k {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + aZ
	U = y & 65535
	V = U << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bU
	cP = *(*float64)(unsafe.Add(a, uint32(T+V+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cP
z:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a1 == 0 {
		goto A
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	Fn9166(m, b+640, b+288, 134080, b+272, 3374376, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto B
	}
	l = W
C:
	if l == 0 {
		n = W
		goto D
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a3
D:
	if n == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[60])))
	if int32(uint32(z)>>16) != n {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + a4
	Y = z & 65535
	Z = Y << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	cR = *(*float64)(unsafe.Add(a, uint32(X+Z+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cR
E:
	E = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	if base.I32_wrap_i64(E) != 4 {
		goto F
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ay = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ax
	Fn9070(m, b+656, 6, b+224, b+208)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+656))
	I = cS
G:
	aJ = float64(0)
	if base.F64_gt(I, aJ)|base.F64_lt(I, aJ) != 1 {
		goto H
	}
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cd
	ad = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto I
	}
	o = ad
J:
	if o == 0 {
		p = ad
		goto K
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a8
K:
	if p == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[61])))
	if int32(uint32(A)>>16) != p {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ae = c + a9
	af = A & 65535
	ag = af << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cf
	cU = *(*float64)(unsafe.Add(a, uint32(ae+ag+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cU
L:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cj
	ah = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ck == 7 {
		goto M
	}
	q = ah
N:
	if q == 0 {
		r = ah
		goto O
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bb
O:
	if r == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[62])))
	if int32(uint32(B)>>16) != r {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ai = c + bc
	aj = B & 65535
	ak = aj << 3
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	cW = *(*float64)(unsafe.Add(a, uint32(ai+ak+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cW
P:
	az = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	al = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if co == 7 {
		goto Q
	}
	s = al
R:
	if s == 0 {
		t = al
		goto S
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = be
S:
	if t == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[63])))
	if int32(uint32(C)>>16) != t {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	am = c + bf
	an = C & 65535
	ao = an << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
	cY = *(*float64)(unsafe.Add(a, uint32(am+ao+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cY
T:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aC
	cs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn5595(m, b+544, l1, b+144, b+128, b+112)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cx
	bi = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bi == 0 {
		goto U
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	Fn9166(m, b+544, b+96, 134096, b+80, 3376824, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
H:
	ap = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cC == 7 {
		goto V
	}
	u = ap
W:
	if u == 0 {
		v = ap
		goto X
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bk
X:
	if v == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[64])))
	if int32(uint32(D)>>16) != v {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aq = c + bl
	ar = D & 65535
	as = ar << 3
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	c0 = *(*float64)(unsafe.Add(a, uint32(aq+as+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = c0
k:
	F = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = G
	aD = 4681798026639966208
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(cK)
	goto m
c:
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	Fn9162(m, b+544, b+480, 292672, 3374016)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(cM)
	goto q
d:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	Fn9162(m, b+544, b+464, 149184, 3374088)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto s
t:
	aF = float64(139328)
	goto u
U:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = base.I32_trunc_sat_f64_u(cO)
	goto x
e:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	Fn9162(m, b+544, b+304, 134080, 3374304)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto z
B:
	l = base.I32_trunc_sat_f64_u(cQ)
	goto C
f:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	Fn9162(m, b+544, b+256, 244056, 3374448)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto E
F:
	if E == 1 {
		aa = b + 672
		goto Y
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cb
	Fn9067(m, b+544, b+240)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = b + 544
Y:
	e = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	aI = base.F64_convert_i32_u(ac & 256)
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aI
	I = aI
	goto G
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ab = 0
		goto ab
	}
	aG = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aG)), e)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ac
	}
	aH = H
ad:
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aH))
ab:
	ac = ab
	goto aa
ac:
	aH = base.F64_add(H, aG)
	goto ad
I:
	o = base.I32_trunc_sat_f64_u(cT)
	goto J
g:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	Fn9162(m, b+544, b+192, 134096, 3376608)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto L
M:
	q = base.I32_trunc_sat_f64_u(cV)
	goto N
h:
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	Fn9162(m, b+544, b+176, 45304, 3376680)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto P
Q:
	s = base.I32_trunc_sat_f64_u(cX)
	goto R
i:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	Fn9162(m, b+544, b+160, 262312, 3376752)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto T
V:
	u = base.I32_trunc_sat_f64_u(cZ)
	goto W
j:
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	Fn9162(m, b+544, b+64, 245008, 3376896)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn8556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var R, a, S, T, U, V, W, X, Y, o, Z, aa, k, ab, ac, ad int32
	var ae, d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az int32
	var c, aA, aB, aC, aD, p, aE, aF, q, r, s, aG, aH, aI, aJ, aK int64
	var t, aL, aM, u, aN, aO, v, aP, aQ, w, aR, aS, aT, aU, aV, aW int64
	var x, aX, g, y, z, aY, aZ, A, a0, a1, a2, a3, a4, a5, B, a6 int64
	var h, a7, a8, a9, ba, C, bb, bc, bd, be, e, bf, bg, D, bh, E int64
	var bi, i, bj, bk, bl, bm, j, bn, bo, bp, bq, f, br, bs, bt, bu int64
	var l, bv, bw, bx, by, bz, bA, bB, bC, F, bD, bE, bF, bG, bH, n int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, G, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY int64
	var bZ, b0, b1, H, I, J, b2, K, L, b3, b4, N, O, b5, P, Q float64
	var b6 float64
	R = m.G0
	a = R - 3328
	m.G0 = a
	if 33030144 <= uint32(a+1280) {
		goto f
	}
	S = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(S-(a+1280)) < 131073 {
		goto f
	}
	Fn8678(m, a+1280)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	U = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if U != 0 {
		goto n
	}
	aA = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aB
	Fn10157(m, a+1264, a+720, 130592, 2923800)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(l6)+8)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(l6))) = aD
n:
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = p
	aE = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aF
	Fn10157(m, a+1024, a+704, 139696, 2923872)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = q
	X = Fn10129(m, a+688, 139872, 6)
	b = m.M
	if X == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(b, _consts[0]))
	o = Y + l2
	bZ = *(*float64)(unsafe.Add(b, uint32(o)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = bZ
	s = int64(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = s
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aG
	Fn10157(m, a+1216, a+672, 211576, 2923944)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aK
	Fn9881(m, a+1200, a+656, a+640)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+1208))
	if k < 6 {
		goto b
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+1200))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b0) == 0) != 0 {
		goto b
	}
	if k|128 == 195 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = t
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aM
	u = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = t
	Fn9293(m, a+1184, a+624, a+608)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
p:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = v
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aQ
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = v
	Fn9233(m, a+1168, a+592, a+576)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if ad == 0 {
		goto q
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aU
	Fn10004(m, l0, a+560, a+544)
	b = m.M
c:
	m.G0 = a + 3328
	return
a:
	return
o:
	ae = *(*int32)(unsafe.Add(b, _consts[0]))
	d = ae + l2
	b1 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1232)) = b1
	x = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aX
	Fn10157(m, a+1216, a+528, 104176, 2924016)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	y = *(*int64)(unsafe.Add(b, uint32(a)+1216))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1224))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = z
	aY = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aZ
	Fn9870(m, a+976, a+512, a+496, a+480)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(A+-1) {
		goto r
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+976))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = 37
	J = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(b, uint32(a)+1184)) = J
	B = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	b2 = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+1168)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = B
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a6
	Fn10157(m, a+1152, a+432, 107440, 2924160)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ba
	Fn9870(m, a+944, a+416, a+400, a+384)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if 1 < uint64(C+-1) {
		goto s
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+944))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto i
	}
j:
	*(*float64)(unsafe.Add(b, uint32(a)+1136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = 37
	b3 = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = b3
	D = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = D
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bh
	Fn10157(m, a+1104, a+288, 6328, 2924304)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(b, uint32(d)+56))
	*(*float64)(unsafe.Add(b, uint32(a)+1088)) = b4
	E = int64(*(*uint8)(unsafe.Add(b, uint32(d)+64)))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = E
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bi
	Fn10157(m, a+1072, a+272, 6328, 2924376)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bm
	Fn9870(m, a+1056, a+256, a+240, a+224)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bq
	Fn9870(m, a+1040, a+208, a+192, a+176)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	br = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bs
	Fn8818(m, a+1248, a+160, a+144, a+128)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	bt = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bu
	Fn10157(m, a+1024, a+112, 130528, 2924448)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = l
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bv
	if 1 < uint64(l+-1) {
		goto t
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto l
	}
d:
	bG = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bH
	Fn10157(m, a+1024, a+64, 124360, 2924520)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = n
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bI
	if 1 < uint64(n+-1) {
		goto u
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto m
	}
e:
	az = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if az == 0 {
		goto v
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bW
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto c
b:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1208))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aO
	goto p
q:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aW
	goto c
g:
	a2 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = a3
	Fn10157(m, a+1184, a+448, 368, 2924088)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = a5
	goto k
r:
	if A == 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a1
	ah = Fn10003(m, a+464)
	b = m.M
	if ah == 0 {
		goto h
	}
	goto g
i:
	bd = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = be
	Fn10157(m, a+1136, a+352, 3152, 2924232)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bg
	Fn8818(m, a+1248, a+336, a+320, a+304)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto k
s:
	if C == 0 {
		goto j
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bc
	al = Fn10003(m, a+368)
	b = m.M
	if al == 0 {
		goto j
	}
	goto i
l:
	by = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if by&4294967167 != 67 {
		goto w
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bA
x:
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = 4672774884466622464
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bD
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = 4672772685443366912
	Fn10143(m, a+1024, 3, a+784)
	b = m.M
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bF
	goto d
t:
	if l == 0 {
		goto d
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bx
	au = Fn10003(m, a+96)
	b = m.M
	if au == 0 {
		goto d
	}
	goto l
w:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bC
	Fn9072(m, a+1024, a+80)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto x
m:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	if bL&4294967167 != 67 {
		goto y
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bN
z:
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 0
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bQ
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4686510258598707200
	Fn10143(m, a+1024, 3, a+736)
	b = m.M
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bS
	goto e
u:
	if n == 0 {
		goto e
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bK
	ax = Fn10003(m, a+48)
	b = m.M
	if ax == 0 {
		goto e
	}
	goto m
y:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bP
	Fn9072(m, a+1024, a+32)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto z
v:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bY
	goto c
}
func Fn8832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, cY, cZ, a2, a3, c0, a4, a5, k, a6, c1, c2, c3, a7, c4, c5 int64
	var l, a8, c6, c7, c8, c9, da, a9, db, dc, t, dd, de, df, dg, dh int64
	var di, dj, dk, u, ba, W, dl, dm, dn, do, bb, dp, dq, dr, ds, bc int64
	var dt, du, bd, dv, dw, dx, dy, be, al, n, bf, dz, dA, dB, dC, o int64
	var dD, am, p, bg, dE, dF, dG, dH, q, dI, an int64
	var dJ, b, bh, G, dK, dL, dM, ao, bi, bj, bk, ap, dN, dO, aq, ar int32
	var bl, as, X, Y, dP, bm, bn, bo, bp, at, Z, bq, au, br, bs, av int32
	var aw, bt, ax, bu, bv, bw, bx, H, by, dQ, dR, dS, dT, bz, dU, dV int32
	var I, dW, bA, ay, dX, bB, J, dY, bC, bD, dZ, bE, d, d0, d1, bF int32
	var bG, r, bH, az, s, aa, bI, d2, d3, bJ, d4, bK, bL, bM, aA, d5 int32
	var d6, d7, bN, d8, d9, bO, v, ea, eb, ec, bP, ed, ee, bQ, bR, bS int32
	var bT, bU, ef, eg, eh, bV, bW, bX, ab, ei, ej, ac, g, ad, ek, bY int32
	var el, em, en, bZ, b0, aB, aC, b1, ae, b2, eo, b3, aD, b4, ep, b5 int32
	var b6, aE, b7, b8, b9, eq, er, ca, cb, cc, w, h, cd, es, et, c int32
	var ce, cf, af, eu, ev, ew, cg, ch, ci, aF, cj, ck, cl, ex, cm, K int32
	var cn, co, ey, cp, aG, aH, cq, ez, cr, cs, ct, L, N, cu, cv, eA int32
	var x, O, eB, eC, eD, aI, eE, ag, aJ, y, eF, eG, eH, eI, eJ, aK int32
	var eK, eL, eM, eN, cw, ah, aL, z, eO, eP, eQ, eR, eS, A, P, eT int32
	var eU, eV, aM, eW, ai, aN, B, eX, eY, eZ, e0, e1, aO, e2, e3, e4 int32
	var e5, Q, cx, aP, cy, aQ, f, e6, e7, e8, aj, cz, e9, cA, i, cB int32
	var cC, cD, cE, aR, aS, cF, j, ak, cG, fa, fb, cH, fc, aT, fd, fe int32
	var ff, cI, fg, cJ, cK, fh, fi int32
	var fj, fk, R, cL, cM, fl, fm, fn, aU, C, S, aV, fo, e, fp, cN float64
	var cO, cP, cQ, fq, fr, fs, ft, T, fu, fv, cR, cS, cT, fw, fx, U float64
	var fy, fz, fA, cU, aW, fB, aX, fC, fD, fE, cV, D, cW, aY, aZ, fF float64
	var E, a0, fG, F, cX, a1 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = dR, dU, dZ, ei, ej, es, eC, eK, eN, eU, e2, e5, fh
	V = 0
	dJ = m.G0
	b = dJ - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cZ
	bh = b + 384
	G = Fn9265(m, b+224, l1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = 0
	dM = m.G0
	ao = dM - 16
	m.G0 = ao
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = bi + G*24
	fj = *(*float64)(unsafe.Add(a, _consts[65]))
	bk = base.I32_trunc_sat_f64_u(fj)
	ap = bj + bk
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dN != 6 {
		aq = dL
		ar = 65535
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = 1
	ar = dO
I:
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bl == -1 {
		ax = aq
		bu = ar
		bv = bk
		goto J
	}
	as = bl
	X = aq
	Y = ar
K:
	Fn9245(m, ao, as)
	a = m.M
	dP = 0
	fk = *(*float64)(unsafe.Add(a, _consts[65]))
	bm = base.I32_trunc_sat_f64_u(fk)
	bn = bi + as*24 + bm
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bp = int32(uint32(bo) >> 16)
	if bp == dP {
		av = X
		aw = Y
		goto L
	}
	at = bo & 65535
	if at < Y {
		goto M
	}
	Z = Y
N:
	bq = Z + X
	au = at + bp
	if au < bq {
		goto O
	}
	br = au
P:
	if X != 0 {
		goto Q
	}
	bs = au
R:
	av = bs - Z
	aw = Z
L:
	bt = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if bt != -1 {
		as = bt
		X = av
		Y = aw
		goto K
	}
	ax = av
	bu = aw
	bv = bm
J:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = a2
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = a2
	if ax != 0 {
		goto S
	}
	bw = 0
T:
	bx = 16
	*(*int32)(unsafe.Add(a, uint32(bj+bv)+20)) = bw | ax<<(uint(bx)%32)
	m.G0 = ao + bx
	H = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = H
	*(*int32)(unsafe.Add(a, _consts[67])) = H
	by = 16
	dQ = Fn10106(m, H, by)
	a = m.M
	dR = 8
	a3 = 72
	*(*int64)(unsafe.Add(a, _consts[68])) = a3
	*(*float64)(unsafe.Add(a, _consts[69])) = base.F64_convert_i32_u(dQ)
	dS = Fn10106(m, H, by)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[70])) = a3
	*(*float64)(unsafe.Add(a, _consts[71])) = base.F64_convert_i32_u(dS)
	Fn9258(m, b+384, G, H)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bz = b + 384
	dU = 0
	dV = m.G0
	I = dV - 16
	m.G0 = I
	dW = *(*int32)(unsafe.Add(a, _consts[66]))
	bA = dW + 1
	ay = *(*int32)(unsafe.Add(a, _consts[72]))
	if bA <= ay {
		goto U
	}
	if ay != 0 {
		goto V
	}
	R = float64(4096)
W:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto q
	}
	bB = base.I32_trunc_sat_f64_s(R)
X:
	J = bB
Y:
	if J < bA {
		J = J << 1
		goto Y
	}
	Fn8829(m, I, J)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(I)))
	cM = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(cM, float64(0)) != 0 {
		goto r
	}
	dY = 0
	bC = *(*int32)(unsafe.Add(a, _consts[66]))
	if bC == dY {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, bD+base.I32_trunc_sat_f64_u(cL), bD+base.I32_trunc_sat_f64_u(cM), bC)
r:
	*(*int64)(unsafe.Add(a, _consts[74])) = c0
	dZ = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = cL
	*(*int32)(unsafe.Add(a, _consts[72])) = J
U:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(bz))) = a4
	m.G0 = I + 16
	bE = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	fl = *(*float64)(unsafe.Add(a, _consts[73]))
	d0 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fl)+d0))) = uint8(bE)
	d1 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = d1 + 1
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a5
	fm = *(*float64)(unsafe.Add(a, _consts[69]))
	bF = base.I32_trunc_sat_f64_u(fm)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(bF)
	fn = *(*float64)(unsafe.Add(a, _consts[71]))
	bG = base.I32_trunc_sat_f64_u(fn)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(bG)
	r = d + bG
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if bH == bE {
		goto Z
	}
	az = d + bF
	s = 0
	aa = d
	bI = bH
	aU = float64(0)
aa:
	if base.F64_ne(aU, base.F64_convert_i32_u(s)) != 0 {
		goto ab
	}
	if uint32(bI) <= uint32(s) {
		goto j
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(d2) <= uint32(s) {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(aa+d3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
k:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c5
ad:
	C = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	bM = base.I32_trunc_sat_f64_s(C)
ae:
	aA = s + 1
	if s == 2147483646 {
		goto af
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(d5) <= uint32(aA) {
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(d6) <= uint32(aA) {
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = *(*int64)(unsafe.Add(a, uint32(aa+d7+8)))
	if l == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(l) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
m:
	db = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dc
ah:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if d9 != 1 {
		goto ai
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto t
	}
	v = base.I32_trunc_sat_f64_u(S)
aj:
	if 2147483646 < uint32(v) {
		goto u
	}
	if base.F64_ne(S, base.F64_convert_i32_u(v)) != 0 {
		goto u
	}
	aV = float64(0)
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(ea) <= uint32(v) {
		e = aV
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(eb) <= uint32(v) {
		e = aV
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(az)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+ec+v<<3)))
	if t == 0 {
		e = aV
		goto c
	}
	if 18444492273895866367 < uint64(t) {
		goto ak
	}
	e = base.F64_reinterpret_i64(t)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto v
	}
	bS = base.I32_trunc_sat_f64_s(e)
al:
	fp = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fp)+bM))) = bS
	bT = s + 2
	cN = base.F64_convert_i32_u(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(cN, base.F64_convert_i32_u(bU)) != 0 {
		s = bT
		aa = aa + 16
		bI = bU
		aU = cN
		goto aa
	}
Z:
	ef = 0
	cO = *(*float64)(unsafe.Add(a, _consts[75]))
	if base.F64_ne(cO, float64(0)) != 0 {
		cQ = cO
		goto am
	}
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	eh = 0
	bV = Fn10049(m, eg, eh)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	bW = 2147483647
	if uint32(bV) < uint32(bW) {
		goto an
	}
	bX = bW
ao:
	cP = base.F64_convert_i32_u(bX)
	*(*float64)(unsafe.Add(a, _consts[75])) = cP
	cQ = cP
am:
	ab = d + base.I32_trunc_sat_f64_u(cQ)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(ab))) = u
	ei = 8
	ba = 2
	*(*int64)(unsafe.Add(a, _consts[77])) = ba
	ej = 0
	*(*int64)(unsafe.Add(a, _consts[78])) = u
	*(*int64)(unsafe.Add(a, _consts[79])) = ba
	*(*int64)(unsafe.Add(a, _consts[80])) = u
	Fn9261(m, b+384, G)
	a = m.M
	fq = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	fr = *(*float64)(unsafe.Add(a, _consts[65]))
	g = ac + G*24 + base.I32_trunc_sat_f64_u(fr)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ad + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		w = 1
		goto d
	default:
	}
	if ad&251 == 0 {
		goto w
	}
	if ad&253 == 5 {
		goto w
	}
	switch ad + -6 {
	case 0, 3:
		goto ar
	default:
		w = 0
	case 2:
		goto as
	case 4:
		goto at
	}
d:
	h = w
b:
	cd = b + 384
	es = 0
	et = m.G0
	c = et - 64
	m.G0 = c
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	fv = *(*float64)(unsafe.Add(a, _consts[65]))
	cf = G
au:
	cR = float64(0)
	af = ce + base.I32_trunc_sat_f64_u(fv) + cf*24
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch eu + -4 {
	case 0:
		goto av
	default:
		U = cR
	case 2, 5:
		goto aw
	case 4:
		goto ax
	}
g:
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(cd))) = U
	m.G0 = c + 64
	fy = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(fy, float64(0)) != 0 {
		L = 1
		N = ef
		goto h
	}
	cl = 0
	if base.F64_eq(fq, float64(0)) != 0 {
		goto ay
	}
	L = cl
	N = 0
h:
	cu = *(*int32)(unsafe.Add(a, _consts[66]))
	cv = cu + 40
	if uint32(cv) < 8193 {
		goto az
	}
	eA = m.G0
	x = eA - 32
	m.G0 = x
	O = cv
x:
	eB = *(*int32)(unsafe.Add(a, _consts[49]))
	if eB != 0 {
		goto aA
	}
	Fn10023(m)
	a = m.M
	goto x
a:
	return 0
M:
	Z = at
	goto N
O:
	br = bq
	goto P
Q:
	bs = br
	goto R
S:
	bw = bu
	goto T
q:
	dX = Fn10005(m, R)
	a = m.M
	bB = dX
	goto X
V:
	R = base.F64_convert_i32_s(ay)
	goto W
j:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
	goto k
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aU
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c3
	Fn9290(m, b+320, b+208, b+192)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto ad
ac:
	if k&4398046511104 != 0 {
		bJ = b + 384
		*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
s:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aB
	}
	bK = 2147483647
aC:
	if base.F64_ne(C, C) != 0 {
		goto aD
	}
	bL = bK
aE:
	bM = bL
	goto ae
aB:
	bK = -2147483648
	goto aC
aD:
	bL = 0
	goto aE
l:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a9
	goto m
af:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(aA)
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a8
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	Fn9290(m, b+384, b+176, b+160)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = da
	goto ah
ag:
	if l&4398046511104 != 0 {
		bN = b + 384
		*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
n:
	fo = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = fo
	goto c
ai:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	Fn9290(m, b+384, b+144, b+128)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto n
t:
	if base.F64_gt(S, float64(0)) != 0 {
		goto aF
	}
	bO = 0
aG:
	v = bO
	goto aj
aF:
	bO = -1
	goto aG
u:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	Fn9290(m, b+384, b+112, b+96)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto n
ak:
	if t&4398046511104 != 0 {
		bP = b + 384
		*(*int64)(unsafe.Add(a, uint32(bP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto n
	}
	e = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto c
v:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aH
	}
	bQ = 2147483647
aI:
	if base.F64_ne(e, e) != 0 {
		goto aJ
	}
	bR = bQ
aK:
	bS = bR
	goto al
aH:
	bQ = -2147483648
	goto aI
aJ:
	bR = 0
	goto aK
an:
	bX = bV
	goto ao
w:
	h = 0
	goto b
aq:
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if el != 0 {
		goto aL
	}
	h = 65535
	goto b
ap:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 65535 < ek {
		goto aM
	}
	bY = 1
aN:
	h = bY
	goto b
aM:
	bY = 2
	goto aN
aL:
	fs = *(*float64)(unsafe.Add(a, _consts[81]))
	em = *(*int32)(unsafe.Add(a, uint32(g)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ac+base.I32_trunc_sat_f64_u(fs)+em<<3)))
	if 65535 < en {
		goto aO
	}
	bZ = 1
aP:
	h = bZ
	goto b
aO:
	bZ = 2
	goto aP
at:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b9 == b8 {
		w = b8
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	er = Fn9260(m, eq)
	a = m.M
	ca = er * b9
	cb = 65535
	if ca < cb {
		goto aQ
	}
	cc = cb
aR:
	w = cc
	goto d
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b3 == -1 {
		w = 0
		goto d
	}
	aD = b3
	b4 = 0
aS:
	ep = Fn9260(m, aD)
	a = m.M
	b5 = ep + b4
	b6 = 65535
	if b5 < b6 {
		goto aT
	}
	aE = b6
aU:
	fu = *(*float64)(unsafe.Add(a, _consts[65]))
	b7 = *(*int32)(unsafe.Add(a, uint32(ac+aD*24+base.I32_trunc_sat_f64_u(fu))+16))
	if b7 != -1 {
		aD = b7
		b4 = aE
		goto aS
	}
	w = aE
	goto d
as:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b0 == -1 {
		goto y
	}
	aB = b0
	aC = 65535
aV:
	b1 = Fn9260(m, aB)
	a = m.M
	if b1 < aC {
		goto aW
	}
	ae = aC
aX:
	ft = *(*float64)(unsafe.Add(a, _consts[65]))
	b2 = *(*int32)(unsafe.Add(a, uint32(ac+aB*24+base.I32_trunc_sat_f64_u(ft))+16))
	if b2 != -1 {
		aB = b2
		aC = ae
		goto aV
	}
	if ae == 65535 {
		goto y
	}
	T = base.F64_convert_i32_s(ae)
aY:
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto z
	}
	h = base.I32_trunc_sat_f64_s(T)
	goto b
y:
	T = float64(0)
	goto aY
aW:
	ae = b1
	goto aX
z:
	eo = Fn10005(m, T)
	a = m.M
	h = eo
	goto b
aT:
	aE = b5
	goto aU
aQ:
	cc = ca
	goto aR
A:
	U = float64(1)
	goto g
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ck != -1 {
		cf = ck
		goto au
	}
	U = cR
	goto g
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ci == -1 {
		goto A
	}
	aF = ci
aZ:
	Fn9244(m, c+48, aF)
	a = m.M
	cT = float64(0)
	fw = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(fw, cT) != 0 {
		U = cT
		goto g
	}
	fx = *(*float64)(unsafe.Add(a, _consts[65]))
	cj = *(*int32)(unsafe.Add(a, uint32(ce+aF*24+base.I32_trunc_sat_f64_u(fx))+16))
	if cj == -1 {
		goto A
	}
	aF = cj
	goto aZ
av:
	ev = *(*int32)(unsafe.Add(a, _consts[82]))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(ew)
	if ev&4 != 0 {
		goto a0
	}
	cS = float64(0)
a1:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = cS
	W = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = W
	dl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = dm
	cg = Fn10151(m, c+16, c)
	a = m.M
	if cg == 2 {
		goto a2
	}
	ch = cg
a3:
	U = base.F64_convert_i32_s(ch)
	goto g
a0:
	cS = float64(16)
	goto a1
a2:
	ch = 0
	goto a3
ay:
	ex = 0
	fz = *(*float64)(unsafe.Add(a, _consts[80]))
	if base.F64_ne(fz, float64(0)) != 0 {
		L = cl
		N = ex
		goto h
	}
	cm = 0
	fA = *(*float64)(unsafe.Add(a, _consts[75]))
	K = cm
	cn = -1
	co = cm
a4:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fA)+int32(uint32(K)>>3)))))
	cp = int32(uint32(ey)>>(uint(K&7)%32)) & 1
	if cp != 0 {
		goto a5
	}
	aG = cn
a6:
	aH = co + cp
	cq = K + 1
	if cq != 256 {
		K = cq
		cn = aG
		co = aH
		goto a4
	}
	ez = 0
	cU = *(*float64)(unsafe.Add(a, _consts[78]))
	if aH != 1 {
		goto B
	}
	if base.F64_ne(cU, float64(0)) != 0 {
		goto B
	}
	L = 2
	N = aG
	goto h
a5:
	aG = K
	goto a6
B:
	cr = 3
	if base.F64_ne(cU, float64(0)) != 0 {
		goto a7
	}
	cs = 0
a8:
	if aH != 0 {
		goto a9
	}
	ct = cs
ba:
	L = ct
	N = ez
	goto h
a7:
	cs = cr
	goto a8
a9:
	ct = cr
	goto ba
i:
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	cx = 65535
	if h < cx {
		goto bb
	}
	aP = cx
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_s(aP)
	cy = 2147483647
	if uint32(Q) < uint32(cy) {
		goto bd
	}
	aQ = cy
be:
	f = d + aQ
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	aW = float64(0)
	fB = *(*float64)(unsafe.Add(a, _consts[78]))
	if base.F64_ne(fB, aW) != 0 {
		goto bf
	}
	aX = aW
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aX
	e6 = base.I32_trunc_sat_f64_s(aX)
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(e6)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aP)
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(e8)
	fC = *(*float64)(unsafe.Add(a, _consts[75]))
	aj = d + base.I32_trunc_sat_f64_u(fC)
	dv = *(*int64)(unsafe.Add(a, uint32(aj)))
	dw = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	dy = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dy
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dx
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dw
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dv
	cz = *(*int32)(unsafe.Add(a, _consts[66]))
	if cz == e7 {
		goto bh
	}
	fD = *(*float64)(unsafe.Add(a, _consts[73]))
	base.MemoryCopy(m, f+40, d+base.I32_trunc_sat_f64_u(fD), cz)
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 72
	e9 = 0
	fE = *(*float64)(unsafe.Add(a, _consts[83]))
	cA = base.I32_trunc_sat_f64_u(fE)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(cA)
	i = d + cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if cB == e9 {
		an = bd
		a1 = aW
		goto C
	}
	cV = base.F64_div(base.F64_convert_i32_u(cB), float64(3))
	D = base.F64_add(cV, cV)
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto D
	}
	cE = base.I32_trunc_sat_f64_s(D)
bi:
	aR = 0
	aS = Fn10106(m, aR, cE)
	a = m.M
	cW = base.F64_convert_i32_u(aS)
	be = 72
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if cF == aR {
		an = be
		a1 = cW
		goto C
	}
	j = aR
	ak = d
	cG = cF
	aY = float64(0)
bj:
	if j == 2147483647 {
		goto E
	}
	if base.F64_ne(aY, base.F64_convert_i32_u(j)) != 0 {
		goto E
	}
	aZ = float64(0)
	al = 0
	if uint32(cG) <= uint32(j) {
		E = aZ
		o = al
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(fa) <= uint32(j) {
		E = aZ
		o = al
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ak+fb)))
	if n == 0 {
		E = aZ
		o = al
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto bk
	}
	E = base.F64_reinterpret_i64(n)
	o = 1
e:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	dD = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dD
	Fn10120(m, b+384, aS, b+48)
	a = m.M
	aT = j + 1
	if j == 2147483646 {
		goto bl
	}
	a0 = float64(0)
	am = 0
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(fd) <= uint32(aT) {
		F = a0
		q = am
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(fe) <= uint32(aT) {
		F = a0
		q = am
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int64)(unsafe.Add(a, uint32(ak+ff+8)))
	if p == 0 {
		F = a0
		q = am
		goto f
	}
	if 18444492273895866367 < uint64(p) {
		goto bm
	}
	F = base.F64_reinterpret_i64(p)
	q = 1
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	dI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = dI
	Fn10120(m, b+384, aS, b)
	a = m.M
	cJ = j + 3
	cX = base.F64_convert_i32_u(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(cX, base.F64_convert_i32_u(cK)) != 0 {
		j = cJ
		ak = ak + 24
		cG = cK
		aY = cX
		goto bj
	}
	an = be
	a1 = cW
C:
	*(*int64)(unsafe.Add(a, _consts[84])) = an
	fh = 0
	*(*float64)(unsafe.Add(a, _consts[85])) = a1
	fi = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[87])) = fi
	m.G0 = b + 400
	return aQ
az:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu+47)>>3))+uint32(_consts[88]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[89]))))
	aL = cw * 12
	z = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	eO = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[91])))
	if uint32(eO) <= uint32(z) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90]))) = z + ah
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[92]))
	eR = 254
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(z)>>4)))) = uint8(eR)
	if ah == eP {
		Q = z
		goto i
	}
	base.MemoryFill(m, d+z, int32(0), ah)
	Q = z
	goto i
bo:
	Q = aK
	goto i
bp:
	eK = 0
	eL = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = eL
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	dq = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(dq) >> 20)
	eM = *(*int32)(unsafe.Add(a, _consts[52]))
	eN = Fn9991(m, eM, 33555012, x)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = x + 32
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90]))) = y + ag
	eG = *(*int32)(unsafe.Add(a, _consts[92]))
	eH = -2
	*(*uint8)(unsafe.Add(a, uint32(eG+int32(uint32(y)>>4)))) = uint8(eH)
	if ag == 0 {
		aK = y
		goto o
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eJ+y, eI, ag)
	aK = y
	goto o
aA:
	eC = 0
	dn = *(*int64)(unsafe.Add(a, _consts[95]))
	do = *(*int64)(unsafe.Add(a, _consts[96]))
	bb = dn + do
	dp = Fn10050(m)
	a = m.M
	if bb < dp {
		goto br
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	Fn10051(m, bb)
	a = m.M
br:
	if !(uint32(O) < 8193) {
		eD = Fn10052(m, O, 0)
		a = m.M
		aK = eD
		goto o
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[88]))))
	eE = Fn10048(m, aI)
	a = m.M
	if eE == 0 {
		goto bp
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[89]))))
	aJ = aI * 12
	y = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[90])))
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[91])))
	if uint32(eF) <= uint32(y) {
		O = ag
		goto x
	}
	goto bq
bn:
	eS = m.G0
	A = eS - 32
	m.G0 = A
	P = ah
F:
	eT = *(*int32)(unsafe.Add(a, _consts[49]))
	if eT != 0 {
		goto bs
	}
	Fn10023(m)
	a = m.M
	goto F
bt:
	Q = aO
	goto i
bu:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = e3
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	du = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(du) >> 20)
	e4 = *(*int32)(unsafe.Add(a, _consts[52]))
	e5 = Fn9991(m, e4, 33555012, A)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = A + 32
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[90]))) = B + ai
	eY = *(*int32)(unsafe.Add(a, _consts[92]))
	eZ = -2
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(B)>>4)))) = uint8(eZ)
	if ai == 0 {
		aO = B
		goto p
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, e1+B, e0, ai)
	aO = B
	goto p
bs:
	eU = 0
	dr = *(*int64)(unsafe.Add(a, _consts[95]))
	ds = *(*int64)(unsafe.Add(a, _consts[96]))
	bc = dr + ds
	dt = Fn10050(m)
	a = m.M
	if bc < dt {
		goto bw
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	Fn10051(m, bc)
	a = m.M
bw:
	if !(uint32(P) < 8193) {
		eV = Fn10052(m, P, 0)
		a = m.M
		aO = eV
		goto p
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[88]))))
	eW = Fn10048(m, aM)
	a = m.M
	if eW == 0 {
		goto bu
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[89]))))
	aN = aM * 12
	B = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[90])))
	eX = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[91])))
	if uint32(eX) <= uint32(B) {
		P = ai
		goto F
	}
	goto bv
bb:
	aP = h
	goto bc
bd:
	aQ = Q
	goto be
bf:
	aX = float64(1)
	goto bg
D:
	if base.F64_lt(D, float64(0)) != 0 {
		goto bx
	}
	cC = 2147483647
by:
	if base.F64_ne(D, D) != 0 {
		goto bz
	}
	cD = cC
bA:
	cE = cD
	goto bi
bx:
	cC = -2147483648
	goto by
bz:
	cD = 0
	goto bA
G:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+384))
	E = fF
	o = dC
	goto e
E:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aY
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	dz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	dB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	Fn9290(m, b+384, b+80, b+64)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto G
bk:
	if n&4398046511104 != 0 {
		cH = b + 384
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto G
	}
	E = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	o = int64(uint64(n)>>43) & 255
	goto e
H:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	fG = *(*float64)(unsafe.Add(a, uint32(b)+384))
	F = fG
	q = dH
	goto f
bl:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(aT)
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	dE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	dG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	Fn9290(m, b+384, b+32, b+16)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto H
bm:
	if p&4398046511104 != 0 {
		cI = b + 384
		*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto H
	}
	F = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	q = int64(uint64(p)>>43) & 255
	goto f
}
func Fn8919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, a8, a9, ba, bb, bc, bd, be, bf, J, h, K, bg, bh, L, i int64
	var N, O, P, bi, bj, bk, bl, Q, j, R, bm, bn, y, S, z, bo int64
	var bp, bq, br, bs, T, k, U, V, bt, W, bu, bv, X, Y, bw, bx int64
	var Z, by, bz, aa, ab, bA, bB, A, ac, bC, bD, bE, bF, bG, ad, ae int64
	var af, ag, ah, l, ai, aj, ak, bH, bI, bJ, bK, B, al, bL, bM, bN int64
	var bO, bP, am, an, ao, ap, C, aq, bQ, bR, bS, bT, bU, ar, as, at int64
	var au, bV, bW, bX, bY, bZ, b0, av, n, aw, ax, ay, D, az, b1, b2 int64
	var b3, b4, b5, aA, aB, aC, aD, b6, b7, b8, b9, ca, cb, aE int64
	var cc, b, cd, ce, F, q, w, cf, cg, aF, ch, x, ci, cj, aG, ck int32
	var o, r, cl, cm, cn, aH, aI, aJ, E, co, cp, cq, cr, aK, cs, G int32
	var aL, aM, aN, aO, aP, aQ, ct, cu, s, d, cv, cw, H, cx, cy, cz int32
	var aR, cA, aS, aT, aU, aV, aW, cB, cC, t, e, cD, cE, aX, aY, aZ int32
	var a0, a1, cF, cG, u, f, cH, cI, cJ, I, cK, cL, cM, a2, a3, a4 int32
	var a5, a6, a7, cN, cO, v, g, cP, cQ, cR, cS int32
	var cT, cU, cV, p, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 float64
	var c8, c9, da, db, dc, dd, de float64
	c = 0
	cc = m.G0
	b = cc - 1008
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd != 6 {
		goto j
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bd
	Fn9870(m, b+976, b+640, b+624, b+608)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bf
	if l7 != 3 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = F + base.I32_trunc_sat_f64_u(cT)
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(w) < 2 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 < uint32(cf) {
		goto m
	}
l:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	x = w
b:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bh
	if uint32(x) < 3 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 2 < uint32(ci) {
		goto o
	}
n:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = L
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = P
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn8920(m, b+912, b+32, b+16, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
h:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	m.G0 = b + 1008
	return
j:
	Fn10017(m, 42, 58792)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = o + base.I32_trunc_sat_f64_u(cU)
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(cl) < 2 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 < uint32(cm) {
		goto q
	}
p:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
d:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 72
	cV = *(*float64)(unsafe.Add(a, uint32(b)+976))
	aI = base.I32_trunc_sat_f64_u(cV)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(aI)
	p = base.F64_convert_i32_s(l6)
	if -1 < l6 {
		E = l6
		goto r
	}
	if base.F64_gt(p, float64(0)) != 0 {
		goto s
	}
	aJ = 0
t:
	E = aJ
r:
	if 2147483646 < uint32(E) {
		goto i
	}
	if base.F64_ne(p, base.F64_convert_i32_u(E)) != 0 {
		goto i
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	Fn10112(m, aI, E, b+544)
	a = m.M
u:
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bs
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if cp == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cq != 0 {
		goto w
	}
v:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bt
	if base.I32_wrap_i64(V) != 4 {
		goto x
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	bu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W
	Fn9070(m, b+944, 0, b+496, b+480)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bz
	cW = *(*float64)(unsafe.Add(a, uint32(b)+976))
	G = 0
	Fn10112(m, base.I32_trunc_sat_f64_u(cW), G, b+464)
	a = m.M
	aL = Fn10106(m, G, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aa
	ab = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aL)
	Fn10112(m, aL, G, b+448)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bB
	switch l7 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	I = o + base.I32_trunc_sat_f64_u(da)
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cK) < 2 {
		goto B
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 < uint32(cL) {
		goto C
	}
B:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
f:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = p
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	az = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b1
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	a3 = b + 928
	a4 = b + 144
	a5 = b + 128
	a6 = b + 112
	a7 = b + 96
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn10114(m, cN, 4)
	a = m.M
	g = cO + v
	db = *(*float64)(unsafe.Add(a, uint32(a4)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = db
	aA = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto D
	}
	Fn10056(m, v)
	a = m.M
D:
	dc = *(*float64)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = dc
	aB = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(aB)
	if uint32(base.I32_wrap_i64(aB)) < 3 {
		goto E
	}
	Fn10056(m, v)
	a = m.M
E:
	dd = *(*float64)(unsafe.Add(a, uint32(a6)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dd
	aC = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(aC)
	if uint32(base.I32_wrap_i64(aC)) < 3 {
		goto F
	}
	Fn10056(m, v)
	a = m.M
F:
	de = *(*float64)(unsafe.Add(a, uint32(a7)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = de
	aD = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aD)
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto G
	}
	Fn10056(m, v)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, _consts[97]))
	cQ = Fn10113(m, cP+13, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_convert_i32_u(cQ)
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	Fn8920(m, b+880, b+80, b+64, b+48)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto h
m:
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int64)(unsafe.Add(a, uint32(F+cg)+8))
	if h == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = K
		x = w
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
		x = w
		goto b
	}
	if h&4398046511104 != 0 {
		aF = b + 912
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		ch = *(*int32)(unsafe.Add(a, uint32(q)))
		x = ch
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	x = w
	goto b
o:
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(F+cj)+16))
	if i == 0 {
		N = 0
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		aG = b + 912
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
q:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = *(*int64)(unsafe.Add(a, uint32(o+cn)+8))
	if j == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = R
		goto d
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = j
		goto d
	}
	if j&4398046511104 != 0 {
		aH = b + 880
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
s:
	aJ = -1
	goto t
i:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = p
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = S
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = z
	bo = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = z
	bq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bq
	Fn9292(m, b+880, b+592, b+576, b+560)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto u
w:
	cr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(o+cr)))
	if k == 0 {
		U = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = U
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = U
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
		goto e
	}
	if k&4398046511104 != 0 {
		aK = b + 880
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
x:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	Z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	Fn10147(m, b+944, b+528, b+512)
	a = m.M
	goto y
A:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = p
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bP
	aS = b + 960
	aT = b + 432
	aU = b + 416
	aV = b + 400
	aW = b + 384
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn10114(m, cB, 4)
	a = m.M
	e = cC + t
	c2 = *(*float64)(unsafe.Add(a, uint32(aT)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = c2
	am = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto H
	}
	Fn10056(m, t)
	a = m.M
H:
	c3 = *(*float64)(unsafe.Add(a, uint32(aU)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = c3
	an = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < 3 {
		goto I
	}
	Fn10056(m, t)
	a = m.M
I:
	c4 = *(*float64)(unsafe.Add(a, uint32(aV)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = c4
	ao = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ao)
	if uint32(base.I32_wrap_i64(ao)) < 3 {
		goto J
	}
	Fn10056(m, t)
	a = m.M
J:
	c5 = *(*float64)(unsafe.Add(a, uint32(aW)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = c5
	ap = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ap)
	if uint32(base.I32_wrap_i64(ap)) < 3 {
		goto K
	}
	Fn10056(m, t)
	a = m.M
K:
	cD = *(*int32)(unsafe.Add(a, _consts[97]))
	cE = Fn10113(m, cD+13, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_convert_i32_u(cE)
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = p
	aq = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	aX = b + 944
	aY = b + 368
	aZ = b + 352
	a0 = b + 336
	a1 = b + 320
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn10114(m, cF, 4)
	a = m.M
	f = cG + u
	c6 = *(*float64)(unsafe.Add(a, uint32(aY)))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = c6
	ar = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ar)
	if uint32(base.I32_wrap_i64(ar)) < 3 {
		goto L
	}
	Fn10056(m, u)
	a = m.M
L:
	c7 = *(*float64)(unsafe.Add(a, uint32(aZ)))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = c7
	as = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(as)
	if uint32(base.I32_wrap_i64(as)) < 3 {
		goto M
	}
	Fn10056(m, u)
	a = m.M
M:
	c8 = *(*float64)(unsafe.Add(a, uint32(a0)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = c8
	at = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(at)
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto N
	}
	Fn10056(m, u)
	a = m.M
N:
	c9 = *(*float64)(unsafe.Add(a, uint32(a1)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = c9
	au = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < 3 {
		goto O
	}
	Fn10056(m, u)
	a = m.M
O:
	cH = *(*int32)(unsafe.Add(a, _consts[97]))
	cI = Fn10113(m, cH+13, u)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_convert_i32_u(cI)
	bV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	Fn8920(m, b+880, b+304, b+288, b+272)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto h
z:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = p
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = A
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	aM = b + 960
	aN = b + 256
	aO = b + 240
	aP = b + 224
	aQ = b + 208
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Fn10114(m, ct, 4)
	a = m.M
	d = cu + s
	cX = *(*float64)(unsafe.Add(a, uint32(aN)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cX
	ad = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ad)
	if uint32(base.I32_wrap_i64(ad)) < 3 {
		goto P
	}
	Fn10056(m, s)
	a = m.M
P:
	cY = *(*float64)(unsafe.Add(a, uint32(aO)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cY
	ae = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto Q
	}
	Fn10056(m, s)
	a = m.M
Q:
	cZ = *(*float64)(unsafe.Add(a, uint32(aP)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cZ
	af = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto R
	}
	Fn10056(m, s)
	a = m.M
R:
	c0 = *(*float64)(unsafe.Add(a, uint32(aQ)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c0
	ag = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ag)
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto S
	}
	Fn10056(m, s)
	a = m.M
S:
	cv = *(*int32)(unsafe.Add(a, _consts[97]))
	cw = Fn10113(m, cv+13, s)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_convert_i32_u(cw)
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = o + base.I32_trunc_sat_f64_u(c1)
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cx) < 3 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 2 < uint32(cy) {
		goto U
	}
T:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ah
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ak
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn8920(m, b+880, b+192, b+176, b+160)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto h
U:
	cz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	l = *(*int64)(unsafe.Add(a, uint32(o+cz)+16))
	if l == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = ai
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
		goto g
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = l
		goto g
	}
	if l&4398046511104 != 0 {
		aR = b + 880
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
C:
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int64)(unsafe.Add(a, uint32(o+cM)+8))
	if n == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = aw
		goto f
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
		goto f
	}
	if n&4398046511104 != 0 {
		a2 = b + 880
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
}
func Fn9790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, V, W, f, d, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP int32
	var e, g, h, i, k, l, aQ, aR, aS, aT, aU, aV, aW, n, o, aX float64
	var aY, aZ, a0, a1, a2, a3, a4, j, a5, a6, c float64
	var p, q, r, a7, a8, s, t, a9, ba, bb, bc, u, bd, be, v, bf int64
	var bg, bh, bi, bj, w, bk, bl, bm, bn, bo, x, bp, bq, br, bs, bt int64
	var y, bu, bv, bw, bx, by, z, bz, bA, bB, bC, bD, A, bE, bF, bG int64
	var bH, bI, B, C, bJ, bK, D, bL, bM, bN, bO, bP, bQ, bR, E, bS int64
	var bT, F, bU, bV, bW, bX, bY, G, bZ, b0, b1, b2, b3, H, b4, b5 int64
	var b6, b7, b8, I, b9, ca, cb, cc, cd, J, ce, cf, cg, ch, ci, K int64
	var cj, ck, cl, cm, cn, L, co, cp, cq, cr, cs, N, ct, cu, cv, cw int64
	var cx, O, P, cy, cz, Q, R, cA, cB, S, cC, cD, cE, cF, cG, T int64
	var cH, cI, cJ, cK, cL int64
	_, _ = X, Y
	U = m.G0
	b = U - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(V-(b+848)) < 131073 {
		goto n
	}
	Fn8678(m, b+848)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if p != 1 {
		goto y
	}
	g = float64(1.234e+06)
	if base.F64_eq(e, float64(32)) != 0 {
		c = g
		goto b
	}
	if base.F64_eq(e, float64(9)) != 0 {
		c = g
		goto b
	}
	if base.F64_eq(e, float64(10)) != 0 {
		c = g
		goto b
	}
	if base.F64_ne(e, float64(13)) != 0 {
		goto e
	}
	c = g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2912
	return
a:
	return
e:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	r = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = r
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	i = float64(1.234e+06)
	Z = Fn10154(m, b+752, b+736)
	a = m.M
	if Z != 0 {
		c = i
		goto b
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = s
	t = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = t
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	aa = Fn10154(m, b+720, b+704)
	a = m.M
	if aa != 0 {
		c = i
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bc
	Fn9773(m, b+2896, b+688)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(u+-1) {
		goto z
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto f
	}
	c = i
	goto b
y:
	f = base.I32_trunc_sat_f64_u(e)
	h = float64(1.234e+06)
	d = base.I32_wrap_i64(p)
	X = base.B2i32(d != 1)
	if d != 1 {
		goto A
	}
	if f == 32 {
		c = h
		goto b
	}
A:
	if d != 1 {
		goto B
	}
	if f == 9 {
		c = h
		goto b
	}
B:
	Y = base.B2i32(d != 1)
	if d != 1 {
		goto C
	}
	if f == 10 {
		c = h
		goto b
	}
C:
	if d != 1 {
		goto e
	}
	if f == 13 {
		c = h
		goto b
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4631952216750555136
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = v
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bf != v {
		goto D
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aQ, float64(48)) != 0 {
		goto o
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4634274385308418048
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = x
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp != x {
		goto E
	}
	aS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aS, float64(65)) != 0 {
		goto p
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4636526185122103296
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz != z {
		goto F
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aU, float64(97)) != 0 {
		goto q
	}
i:
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	C = 4636385447633747968
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	ap = Fn10154(m, b+464, b+448)
	a = m.M
	if ap != 0 {
		c = float64(1.234008e+06)
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4638707616191610880
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = D
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL != D {
		goto G
	}
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(aW, float64(128)) == 0 {
		goto r
	}
c:
	c = float64(1.234016e+06)
	goto b
z:
	if u == 0 {
		goto f
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	ac = Fn10003(m, b+672)
	a = m.M
	if ac != 0 {
		c = i
		goto b
	}
	goto f
d:
	c = float64(1.234008e+06)
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4633218854145753088
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = w
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bk != w {
		goto H
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aR, float64(57)) == 0 {
		goto g
	}
	goto d
D:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	ad = Fn10149(m, b+656, b+640)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 1 < uint32(ad) {
		goto g
	}
	goto o
H:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	af = Fn10149(m, b+624, b+608)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 1 {
		goto d
	}
	goto g
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4636033603912859648
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = y
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bu != y {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aT, float64(90)) == 0 {
		goto h
	}
	goto d
E:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	ah = Fn10149(m, b+592, b+576)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 1 < uint32(ah) {
		goto h
	}
	goto p
I:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	aj = Fn10149(m, b+560, b+544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 1 {
		goto d
	}
	goto h
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4638285403726544896
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = A
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE != A {
		goto J
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aV, float64(122)) == 0 {
		goto i
	}
	goto d
F:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	al = Fn10149(m, b+528, b+512)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 1 < uint32(al) {
		goto i
	}
	goto q
J:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	an = Fn10149(m, b+496, b+480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 1 {
		goto d
	}
	goto i
r:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn9777(m, b+2896, b+400)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(E+-1) {
		goto K
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto c
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679204965904809984
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = F
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU != F {
		goto L
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aX, float64(65281)) != 0 {
		goto t
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679208401878646784
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = H
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b4 != H {
		goto M
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(aZ, float64(65306)) != 0 {
		goto u
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667981563525332992
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = J
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce != J {
		goto N
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a1, float64(12289)) != 0 {
		goto v
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667985411816030208
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = L
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co != L {
		goto O
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a3, float64(12296)) != 0 {
		goto w
	}
m:
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = O
	P = 4667986511327657984
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = P
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	j = float64(1.234016e+06)
	aK = Fn10154(m, b+112, b+96)
	a = m.M
	if aK != 0 {
		c = j
		goto b
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Q
	R = 4667987061083471872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	aL = Fn10154(m, b+80, b+64)
	a = m.M
	if aL != 0 {
		c = j
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4677832637954392064
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = S
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cC != S {
		goto P
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(a5, float64(55296)) != 0 {
		goto x
	}
	goto d
G:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	aq = Fn10149(m, b+432, b+416)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto c
	}
	goto r
K:
	if E == 0 {
		goto s
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	at = Fn10003(m, b+384)
	a = m.M
	if at != 0 {
		goto c
	}
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679206890050158592
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = G
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ != G {
		goto Q
	}
	aY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(aY, float64(65295)) != 0 {
		goto c
	}
	goto j
L:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	au = Fn10149(m, b+368, b+352)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 1 < uint32(au) {
		goto j
	}
	goto t
Q:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	aw = Fn10149(m, b+336, b+320)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 1 {
		goto c
	}
	goto j
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4679209226512367616
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = I
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 != I {
		goto R
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a0, float64(65312)) != 0 {
		goto c
	}
	goto k
M:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	ay = Fn10149(m, b+304, b+288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 1 < uint32(ay) {
		goto k
	}
	goto u
R:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	aA = Fn10149(m, b+272, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 1 {
		goto c
	}
	goto k
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667982663036960768
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = K
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cj != K {
		goto S
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a2, float64(12291)) != 0 {
		goto c
	}
	goto l
N:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	aC = Fn10149(m, b+240, b+224)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 1 < uint32(aC) {
		goto l
	}
	goto v
S:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cn
	aE = Fn10149(m, b+208, b+192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 1 {
		goto c
	}
	goto l
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4667990359618355200
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = N
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ct != N {
		goto T
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a4, float64(12305)) != 0 {
		goto c
	}
	goto m
O:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	aG = Fn10149(m, b+176, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 1 < uint32(aG) {
		goto m
	}
	goto w
T:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	aI = Fn10149(m, b+144, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 1 {
		goto c
	}
	goto m
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4678113975492149248
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = T
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cH != T {
		goto U
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(a6, float64(57343)) == 0 {
		goto d
	}
	c = j
	goto b
P:
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cG
	aM = Fn10149(m, b+48, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 1 < uint32(aM) {
		goto d
	}
	goto x
U:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cL
	aO = Fn10149(m, b+16, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 1 {
		c = j
		goto b
	}
	goto d
	goto d
}
func Fn9867(m *base.Module, l0 int32) {
	a := m.M
	var o, p, c, f, q, d, i, r, b, s, t, u, v, w, x, y int32
	var z, j, g, A, B, h, k, l, C, D, E int32
	var F, e, G, n, H int64
	var I, J, K, L, N, O, P float64
	if l0 == 0 {
		goto a
	}
	if 1 <= l0 {
		goto c
	}
	i = 0
d:
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	b = r + l0
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10038(m, I, s)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10038(m, J, t)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10038(m, K, u)
	a = m.M
	L = *(*float64)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10038(m, L, v)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10038(m, N, w)
	a = m.M
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10038(m, O, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y != 1 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+96))
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10038(m, P, z)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(j) < 2 {
		goto f
	}
	Fn10038(m, base.F64_convert_i32_u(j), 72)
	a = m.M
f:
	g = b + 168
	A = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if A < 1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	h = g + B
	k = 0
h:
	H = *(*int64)(unsafe.Add(a, uint32(h)))
	Fn10070(m, H)
	a = m.M
	l = k + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l < C {
		h = h + 8
		k = l
		goto h
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D != 2 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn10101(m, g, g+E)
	a = m.M
a:
	return
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[50]))
	c = p + int32(uint32(l0)>>5)&67108832
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	e = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if F&e == 0 {
		d = o
		goto b
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	if q == f {
		goto i
	}
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if G&e == 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
i:
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if n&e != 0 {
		d = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n | e
	d = 1
b:
	i = d
	goto d
}
func Fn9868(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, e, c, r, s, d, f int32
	var g, t, u, v int32
	var w, x, y, z, A, B, C float64
	var D int64
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	b = h + l0
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10038(m, w, i)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10038(m, x, j)
	a = m.M
	y = *(*float64)(unsafe.Add(a, uint32(b)+32))
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10038(m, y, k)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(b)+48))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn10038(m, z, l)
	a = m.M
	A = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10038(m, A, n)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(b)+80))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10038(m, B, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if p != 1 {
	} else {
		C = *(*float64)(unsafe.Add(a, uint32(b)+96))
		q = *(*int32)(unsafe.Add(a, uint32(b)+104))
		Fn10038(m, C, q)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(e) < 2 {
	} else {
		Fn10038(m, base.F64_convert_i32_u(e), 72)
		a = m.M
	}
	c = b + 168
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r < 1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+128))
		d = c + s
		f = 0
		for {
			D = *(*int64)(unsafe.Add(a, uint32(d)))
			Fn10070(m, D)
			a = m.M
			g = f + 1
			t = *(*int32)(unsafe.Add(a, uint32(b)+132))
			if g < t {
				d = d + 8
				f = g
				continue
			}
			break
			break
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u != 2 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(b)+128))
		Fn10101(m, c, c+v)
		a = m.M
	}
	return
}
func Fn10071(m *base.Module, l0 int32) {
	a := m.M
	var u, i, j, k, l, e, v, w, b, f, x, c, n, y, o, z int32
	var A, B, C, D, g, E, F, G, h, H, I, p, J, K, L, N int32
	var O, q, P, Q, R, S, T int32
	var U, r, V, d, W, s, X, t, Y, Z, aa int64
	_ = Q
	if l0 < 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	i = int32(uint32(l0) >> 8)
	j = i & 8388576
	k = 3
	l = i & 28
	U = *(*int64)(unsafe.Add(a, uint32(u+j<<(uint(k)%32)+l<<(uint(k)%32))))
	e = int32(uint32(l0) >> 4)
	r = int64(1) << (uint(base.I64_extend_i32_u(e)) % 64)
	if U&r == 0 {
		goto b
	}
	if 1 <= l0 {
		goto f
	}
	n = 0
g:
	if n != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	o = 3
	X = *(*int64)(unsafe.Add(a, uint32(y+j<<(uint(o)%32)+l<<(uint(o)%32))))
	if X&r == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+e))))
	if A == 248 {
		goto b
	}
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	if C == B {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	g = int32(uint32(l0) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+g))))
	switch E + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	q = O + l0
	t = *(*int64)(unsafe.Add(a, uint32(q)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	if P != 11 {
		goto j
	}
	Fn9867(m, base.I32_wrap_i64(t))
	a = m.M
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int64)(unsafe.Add(a, uint32(R+l0)+8))
	Fn10070(m, Y)
	a = m.M
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int64)(unsafe.Add(a, uint32(S+l0)+16))
	Fn10070(m, Z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int64)(unsafe.Add(a, uint32(T+l0)+40))
	Fn10070(m, aa)
	a = m.M
b:
	return
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	b = w + int32(uint32(l0)>>5)&67108832
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if V&d == 0 {
		c = v
		goto c
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[98]))
	if x == f {
		goto l
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if W&d == 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
l:
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if s&d != 0 {
		c = f
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s | d
	c = 1
c:
	n = c
	goto g
e:
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	N = 248
	*(*uint8)(unsafe.Add(a, uint32(L+e))) = uint8(N)
	goto a
i:
	if l0&8191 != 0 {
		goto a
	}
	goto e
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	h = G + g*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if H&8 == F {
		p = g
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = I
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	K = base.I32_rem_u_s(l0-p<<13, J)
	if K == 0 {
		goto e
	}
	goto a
j:
	Fn10070(m, t)
	a = m.M
	goto k
}
func Fn10072(m *base.Module, l0 int32) {
	a := m.M
	var u, k, v, j, w, x, y, b, l, z, A, c, n, B, C, d int32
	var o, D, E, e, p int32
	var f, F, q, g, G, r, h, H, s, i, I, t int64
	var J, K, L, N float64
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	k = u + l0
	f = *(*int64)(unsafe.Add(a, uint32(k)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	if v != 11 {
		y = m.G0
		b = y - 16
		m.G0 = b
		if uint64(f) < 18444492273895866368 {
		} else {
			if f&4398046511104 == 0 {
				*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
				q = int64(uint64(f)>>43) & 255
			} else {
				Fn9998(m, b, f)
				a = m.M
				F = *(*int64)(unsafe.Add(a, uint32(b)+8))
				q = F
			}
			l = base.I32_wrap_i64(q)
			if uint32(l) < 3 {
			} else {
				J = *(*float64)(unsafe.Add(a, uint32(b)))
				Fn10038(m, J, l)
				a = m.M
			}
		}
		m.G0 = b + 16
	} else {
		j = base.I32_wrap_i64(f)
		if j == 0 {
		} else {
			w = Fn10061(m, j)
			a = m.M
			if w == 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn10166(m, x+j)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int64)(unsafe.Add(a, uint32(z+l0)+8))
	A = m.G0
	c = A - 16
	m.G0 = c
	if uint64(g) < 18444492273895866368 {
	} else {
		if g&4398046511104 == 0 {
			*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
			r = int64(uint64(g)>>43) & 255
		} else {
			Fn9998(m, c, g)
			a = m.M
			G = *(*int64)(unsafe.Add(a, uint32(c)+8))
			r = G
		}
		n = base.I32_wrap_i64(r)
		if uint32(n) < 3 {
		} else {
			K = *(*float64)(unsafe.Add(a, uint32(c)))
			Fn10038(m, K, n)
			a = m.M
		}
	}
	m.G0 = c + 16
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int64)(unsafe.Add(a, uint32(B+l0)+16))
	C = m.G0
	d = C - 16
	m.G0 = d
	if uint64(h) < 18444492273895866368 {
	} else {
		if h&4398046511104 == 0 {
			*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
			s = int64(uint64(h)>>43) & 255
		} else {
			Fn9998(m, d, h)
			a = m.M
			H = *(*int64)(unsafe.Add(a, uint32(d)+8))
			s = H
		}
		o = base.I32_wrap_i64(s)
		if uint32(o) < 3 {
		} else {
			L = *(*float64)(unsafe.Add(a, uint32(d)))
			Fn10038(m, L, o)
			a = m.M
		}
	}
	m.G0 = d + 16
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int64)(unsafe.Add(a, uint32(D+l0)+40))
	E = m.G0
	e = E - 16
	m.G0 = e
	if uint64(i) < 18444492273895866368 {
	} else {
		if i&4398046511104 == 0 {
			*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
			t = int64(uint64(i)>>43) & 255
		} else {
			Fn9998(m, e, i)
			a = m.M
			I = *(*int64)(unsafe.Add(a, uint32(e)+8))
			t = I
		}
		p = base.I32_wrap_i64(t)
		if uint32(p) < 3 {
		} else {
			N = *(*float64)(unsafe.Add(a, uint32(e)))
			Fn10038(m, N, p)
			a = m.M
		}
	}
	m.G0 = e + 16
	return
}
func Fn10074(m *base.Module, l0 int32) {
	a := m.M
	var O, P, d, p, Q, q, r, b, R, s, S, t, u, v, w, h int32
	var T, U, x, V, W, X, Y, Z, i, aa, ab, ac, j, ad, ae, y int32
	var af, ag, ah, ai, aj, k, z, c, ak, A, al, B, C, D, E, l int32
	var am, an, F, ao, ap, aq, ar, as, n, at, au, av, o, aw, ax, G int32
	var ay, az, aA, aB, aC, H, aD, e, I int32
	var f, aE, J, aF, K, aG, aH, L, aI, g, aJ, N int64
	var aK, aL float64
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int64)(unsafe.Add(a, uint32(O+l0)))
	P = m.G0
	d = P - 16
	m.G0 = d
	if uint64(f) < 18444492273895866368 {
		goto e
	}
	if f&4398046511104 == 0 {
		goto k
	}
	Fn9998(m, d, f)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = aE
l:
	p = base.I32_wrap_i64(J)
	if uint32(p) < 3 {
		goto e
	}
	aK = *(*float64)(unsafe.Add(a, uint32(d)))
	Fn10038(m, aK, p)
	a = m.M
e:
	m.G0 = d + 16
	Q = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+l0)+8))
	if r == Q {
		k = q
		goto m
	}
	b = r
n:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(R+b)+24))
	if b < 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	t = int32(uint32(b) >> 8)
	u = t & 8388576
	v = 3
	w = t & 28
	aF = *(*int64)(unsafe.Add(a, uint32(S+u<<(uint(v)%32)+w<<(uint(v)%32))))
	h = int32(uint32(b) >> 4)
	K = int64(1) << (uint(base.I64_extend_i32_u(h)) % 64)
	if aF&K == 0 {
		goto c
	}
	T = Fn10061(m, b)
	a = m.M
	if T != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[50]))
	x = 3
	aG = *(*int64)(unsafe.Add(a, uint32(U+u<<(uint(x)%32)+w<<(uint(x)%32))))
	if aG&K == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[92]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+h))))
	if W == 248 {
		goto c
	}
f:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[49]))
	if Y == X {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[100]))
	i = int32(uint32(b) >> 13)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+i))))
	switch aa + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	Fn10072(m, b)
	a = m.M
c:
	if s != 0 {
		b = s
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aj
m:
	z = *(*int32)(unsafe.Add(a, uint32(k+l0)+16))
	if z == 0 {
		H = k
		goto q
	}
	c = z
r:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(ak+c)+24))
	if c < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[50]))
	B = int32(uint32(c) >> 8)
	C = B & 8388576
	D = 3
	E = B & 28
	aH = *(*int64)(unsafe.Add(a, uint32(al+C<<(uint(D)%32)+E<<(uint(D)%32))))
	l = int32(uint32(c) >> 4)
	L = int64(1) << (uint(base.I64_extend_i32_u(l)) % 64)
	if aH&L == 0 {
		goto d
	}
	am = Fn10061(m, c)
	a = m.M
	if am != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[50]))
	F = 3
	aI = *(*int64)(unsafe.Add(a, uint32(an+C<<(uint(F)%32)+E<<(uint(F)%32))))
	if aI&L == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[92]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+l))))
	if ap == 248 {
		goto d
	}
g:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[49]))
	if ar == aq {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	n = int32(uint32(c) >> 13)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+n))))
	switch at + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	Fn10072(m, c)
	a = m.M
d:
	if A != 0 {
		c = A
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	H = aC
q:
	g = *(*int64)(unsafe.Add(a, uint32(H+l0)+24))
	aD = m.G0
	e = aD - 16
	m.G0 = e
	if uint64(g) < 18444492273895866368 {
		goto h
	}
	if g&4398046511104 == 0 {
		goto u
	}
	Fn9998(m, e, g)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	N = aJ
v:
	I = base.I32_wrap_i64(N)
	if uint32(I) < 3 {
		goto h
	}
	aL = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn10038(m, aL, I)
	a = m.M
h:
	m.G0 = e + 16
	return
k:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	J = int64(uint64(f)>>43) & 255
	goto l
i:
	ah = *(*int32)(unsafe.Add(a, _consts[92]))
	ai = 248
	*(*uint8)(unsafe.Add(a, uint32(ah+h))) = uint8(ai)
	goto a
p:
	if b&8191 != 0 {
		goto a
	}
	goto i
o:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[101]))
	j = ac + i*12
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ad&8 == ab {
		y = i
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	y = ae
w:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ag = base.I32_rem_u_s(b-y<<13, af)
	if ag == 0 {
		goto i
	}
	goto a
j:
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	aB = 248
	*(*uint8)(unsafe.Add(a, uint32(aA+l))) = uint8(aB)
	goto b
t:
	if c&8191 != 0 {
		goto b
	}
	goto j
s:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[101]))
	o = av + n*12
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if aw&8 == au {
		G = n
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = ax
x:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	az = base.I32_rem_u_s(c-G<<13, ay)
	if az == 0 {
		goto j
	}
	goto b
u:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	N = int64(uint64(g)>>43) & 255
	goto v
}
func Fn10076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dg, c, dh, bT, bU, az, di, aA, dj, dk, aB, aC, s, dl, dm, dn int32
	var aD, do, aE, bV, aF, bW, aG, bX, h, dp, G, bY, dq, aH, aI, t int32
	var dr, ds, dt, aJ, du, bZ, b0, b1, b2, i, b3, dv, H, b4, dw, aK int32
	var aL, u, dx, dy, dz, aM, dA, b5, I, J, dB, dC, g, b, dD, K int32
	var dE, dF, b6, dG, dH, dI, aN, dJ, dK, dL, aO, dM, dN, b7, dO, dP int32
	var dQ, dR, b8, dS, dT, aP, dU, dV, dW, dX, dY, b9, j, ca, dZ, d0 int32
	var L, cb, d, cc, d1, N, O, cd, aQ, aR, ce, cf, aS, cg, ch, aT int32
	var ci, aU, aV, P, d2, d3, cj, ck, cl, cm, cn, co, cp, Q, cq, d4 int32
	var aW, cr, cs, d5, ct, d6, aX, v, d7, cu, cv, cw, cx, d8, cy, cz int32
	var R, d9, S, ea, eb, ec, ed, k, ee, T, cA, ef, aY, aZ, w, eg int32
	var eh, ei, a0, ej, ek, cB, cC, a1, el, cD, em, a2, cE, a3, en, cF int32
	var eo, cG, ep, eq, er, cH, a4, es, a5, et, eu, a6, a7, x, ev, ew int32
	var ex, a8, ey, ez, a9, U, cI, cJ, ba, eA, bb, eB, eC, bc, bd, y int32
	var eD, eE, eF, be, bf, eG, bg, eH, eI, bh, bi, z, eJ, eK, eL, bj int32
	var eM, V, eN, eO, eP, bk, W, e, f, eQ, cK, X, eR, bl, bm, eS int32
	var cL, bn, eT, eU, eV, eW, bo, eX, eY, eZ, bp, e0, e1, cM, e2, e3 int32
	var e4, e5, e6, l, e7, e8, e9, bq, fa, fb, fc, br, fd, fe, cN, ff int32
	var fg, fh, fi, fj, fk, fl, fm, bs, fn, fo, fp, bt, fq, fr, cO, fs int32
	var ft, fu, fv, fw, n, fx, fy, fz, bu, fA, fB, fC, bv, fD, fE, cP int32
	var fF, fG, fH, fI, fJ, Y, fK, fL, fM, cQ, Z, fN, bw, bx, fO, cR int32
	var by, fP, fQ, aa, fR, cS, cT, cU, fS, fT, fU, ab, cV, bz, cW, cX int32
	var fV, A, fW, ac, cY, fX, bA, bB, B, fY, fZ, f0, bC, f1, C, f2 int32
	var ad, cZ, f3, bD, bE, D, f4, f5, f6, bF, f7, f8, f9, bG, ga, ae int32
	var c0, gb, bH, bI, E, gc, gd, ge, bJ, gf, c1, af, gg, ag, gh, gi int32
	var gj, c2, c3, bK, gk, bL, gl, gm, bM, bN, F, gn, gp, gq, bO, gr int32
	var gs, c4, c5, gt, bP, gu, ah, gv, gw, gx, gy, c6, c7, gz, bQ, gA int32
	var ai, gB, gC int32
	var aj, gD, ak, gE, al, gF, c8, gG, am, gH, an, gI, ao, gJ, ap, gK float64
	var gL, o, gM, gN, p, gO, aq, gP, ar, gQ float64
	var gR, as, gS, c9, gT, gU, at, gV, da, gW, gX, gY, au, gZ, db, g0 int64
	var av, g1, dc, g2, g3, q, g4, bR, r, g5, bS, g6, aw, g7, dd, g8 int64
	var ax, g9, de, ha, ay, hb, df int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dk, dq, dw, d4, ef, eu, eC, eI, eQ, eT, fj, fM, fP, fX, f3, f7
	_, _ = gb, gm
	dg = m.G0
	c = dg - 16
	m.G0 = c
	switch l1 + -5 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	case 4:
		goto T
	case 6, 7:
		goto U
	case 10:
		goto V
	case 23:
		goto W
	case 24:
		goto X
	case 25, 26:
		goto Y
	case 27:
		goto Z
	case 32:
		goto aa
	case 33, 34:
		goto ab
	case 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		goto ac
	case 53:
		goto ad
	case 67:
		goto ae
	case 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto af
	}
a:
	m.G0 = c + 16
	return
af:
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = gy + l0
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if c7 == gx {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	bQ = c7 - gz + -4
	if 1 <= bQ {
		goto ag
	}
ah:
	goto a
V:
	gr = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	c4 = gs + l0
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c5 == gr {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	bP = c5 - gt + -4
	if 1 <= bP {
		goto ai
	}
aj:
	goto a
T:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+l0)))
	aq = base.F64_convert_i32_u(f9)
	bG = 195
	ga = *(*int32)(unsafe.Add(a, _consts[102]))
	if ga != 0 {
		goto ak
	}
	Fn10067(m, aq, bG)
	a = m.M
x:
	gf = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(c1+l0)+12))
	if af == gf {
		c2 = c1
		goto al
	}
	if 1 <= af {
		goto am
	}
an:
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = gj
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+l0)+16))
	if c3 == 0 {
		goto a
	}
	ar = base.F64_convert_i32_s(c3)
	bK = 72
	gk = *(*int32)(unsafe.Add(a, _consts[102]))
	if gk != 0 {
		goto ao
	}
	Fn10067(m, ar, bK)
	a = m.M
y:
	goto a
ac:
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int64)(unsafe.Add(a, uint32(f1+l0)))
	if 18444492273895866367 < uint64(r) {
		goto ap
	}
	p = base.F64_reinterpret_i64(r)
	bS = 1
z:
	C = base.I32_wrap_i64(bS)
	f2 = *(*int32)(unsafe.Add(a, _consts[102]))
	if f2 != 0 {
		goto aq
	}
	Fn10067(m, p, C)
	a = m.M
A:
	goto a
Q:
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int64)(unsafe.Add(a, uint32(fV+l0)))
	if 18444492273895866367 < uint64(q) {
		goto ar
	}
	o = base.F64_reinterpret_i64(q)
	bR = 1
B:
	A = base.I32_wrap_i64(bR)
	fW = *(*int32)(unsafe.Add(a, _consts[102]))
	if fW != 0 {
		goto as
	}
	Fn10067(m, o, A)
	a = m.M
C:
	goto a
X:
	fP = 0
	fQ = m.G0
	aa = fQ - 16
	m.G0 = aa
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*int32)(unsafe.Add(a, uint32(fR+l0)))
	Fn10079(m, cS)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = Fn10081(m, cS, aa+12)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(cT+cU)))
	Fn10070(m, g2)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, _consts[98]))
	if fS != 0 {
		goto at
	}
	ab = 1
au:
	cV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if uint32(cV) <= uint32(ab) {
		goto av
	}
	bz = cU + ab<<3 + cT + 8
	cW = ab
aw:
	g3 = *(*int64)(unsafe.Add(a, uint32(bz)))
	Fn10070(m, g3)
	a = m.M
	cX = cW + 3
	if uint32(cX) < uint32(cV) {
		bz = bz + 24
		cW = cX
		goto aw
	}
av:
	Fn10021(m, 35132708, l0)
	a = m.M
	m.G0 = aa + 16
	goto a
W:
	fM = 35132696
	cQ = *(*int32)(unsafe.Add(a, _consts[108]))
	Z = *(*int32)(unsafe.Add(a, _consts[109]))
	fN = *(*int32)(unsafe.Add(a, _consts[110]))
	if Z != fN {
		cR = cQ
		by = Z
		goto ax
	}
	if Z != 0 {
		goto ay
	}
	bw = 64
az:
	*(*int32)(unsafe.Add(a, _consts[110])) = bw
	bx = Fn8674(m, cQ, bw<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[108])) = bx
	if bx == 0 {
		goto aA
	}
	fO = *(*int32)(unsafe.Add(a, _consts[109]))
	cR = bx
	by = fO
ax:
	*(*int32)(unsafe.Add(a, _consts[109])) = by + 1
	*(*int32)(unsafe.Add(a, uint32(cR+by<<2))) = l0
	goto a
Y:
	eP = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = eP + l0
	W = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	e = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	f = *(*int32)(unsafe.Add(a, uint32(bk)))
	eQ = 35132684
	cK = *(*int32)(unsafe.Add(a, _consts[111]))
	X = *(*int32)(unsafe.Add(a, _consts[112]))
	eR = *(*int32)(unsafe.Add(a, _consts[113]))
	if X != eR {
		cL = cK
		bn = X
		goto aB
	}
	if X != 0 {
		goto aC
	}
	bl = 64
aD:
	*(*int32)(unsafe.Add(a, _consts[113])) = bl
	bm = Fn8674(m, cK, bl<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[111])) = bm
	if bm == 0 {
		goto aE
	}
	eS = *(*int32)(unsafe.Add(a, _consts[112]))
	cL = bm
	bn = eS
aB:
	*(*int32)(unsafe.Add(a, _consts[112])) = bn + 1
	*(*int32)(unsafe.Add(a, uint32(cL+bn<<2))) = l0
	if f == 0 {
		goto b
	}
	eT = Fn10061(m, f)
	a = m.M
	if f < 1 {
		goto d
	}
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[49]))
	if eV == eU {
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, _consts[100]))
	bo = int32(uint32(f) >> 13)
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW+bo))))
	switch eX + -1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
d:
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(e6+f)+4))
	if l == f+16 {
		goto b
	}
	if l < 1 {
		goto b
	}
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e8 == e7 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[100]))
	bq = int32(uint32(l) >> 13)
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+bq))))
	switch fa + -1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
b:
	if e == 0 {
		goto c
	}
	fj = Fn10061(m, e)
	a = m.M
	if e < 1 {
		goto e
	}
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[49]))
	if fl == fk {
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, _consts[100]))
	bs = int32(uint32(e) >> 13)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+bs))))
	switch fn + -1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
e:
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(fw+e)+4))
	if n == e+16 {
		goto c
	}
	if n < 1 {
		goto c
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[49]))
	if fy == fx {
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, _consts[100]))
	bu = int32(uint32(n) >> 13)
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+bu))))
	switch fA + -1 {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
c:
	if W == 0 {
		goto a
	}
	if 1 <= W {
		goto aN
	}
aO:
	goto a
U:
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = ez + l0
	U = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cJ == ey {
		goto i
	}
	ao = base.F64_convert_i32_s(cJ)
	ba = 72
	eA = *(*int32)(unsafe.Add(a, _consts[102]))
	if eA != 0 {
		goto aP
	}
	Fn10067(m, ao, ba)
	a = m.M
i:
	if cI == 0 {
		goto j
	}
	ap = base.F64_convert_i32_s(cI)
	bf = 72
	eG = *(*int32)(unsafe.Add(a, _consts[102]))
	if eG != 0 {
		goto aQ
	}
	Fn10067(m, ap, bf)
	a = m.M
j:
	if U == 0 {
		goto a
	}
	if 1 <= U {
		goto aR
	}
aS:
	goto a
R:
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*int32)(unsafe.Add(a, uint32(er+l0)+4))
	if cH == eq {
		goto a
	}
	an = base.F64_convert_i32_s(cH)
	a4 = 37
	es = *(*int32)(unsafe.Add(a, _consts[102]))
	if es != 0 {
		goto aT
	}
	Fn10067(m, an, a4)
	a = m.M
D:
	goto a
ab:
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn10166(m, ep+l0)
	a = m.M
	goto a
Z:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	gW = *(*int64)(unsafe.Add(a, uint32(ek+l0)))
	Fn10070(m, gW)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+l0)+8))
	if cC == ej {
		a2 = cB
		goto aU
	}
	a1 = cC
aV:
	el = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*int32)(unsafe.Add(a, uint32(el+a1)+24))
	Fn10071(m, a1)
	a = m.M
	if cD != 0 {
		a1 = cD
		goto aV
	}
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = em
aU:
	cE = *(*int32)(unsafe.Add(a, uint32(a2+l0)+16))
	if cE == 0 {
		cG = a2
		goto aW
	}
	a3 = cE
aX:
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*int32)(unsafe.Add(a, uint32(en+a3)+24))
	Fn10071(m, a3)
	a = m.M
	if cF != 0 {
		a3 = cF
		goto aX
	}
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = eo
aW:
	gX = *(*int64)(unsafe.Add(a, uint32(cG+l0)+24))
	Fn10070(m, gX)
	a = m.M
	goto a
ad:
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = d8 + l0
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	R = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if 1 <= R {
		goto aY
	}
aZ:
	if cz == 0 {
		goto a
	}
	am = base.F64_convert_i32_u(cz)
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+R)+8))
	if ed != 0 {
		goto a0
	}
	k = 195
a1:
	ee = *(*int32)(unsafe.Add(a, _consts[102]))
	if ee != 0 {
		goto a2
	}
	Fn10067(m, am, k)
	a = m.M
E:
	goto a
ae:
	Fn10069(m, l0)
	a = m.M
	goto a
S:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = b1 + l0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+5)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 != 0 {
		goto a3
	}
	if i == 0 {
		b5 = b1
		goto a4
	}
a3:
	al = base.F64_convert_i32_s(b3)
	dv = *(*int32)(unsafe.Add(a, _consts[102]))
	if dv != 0 {
		goto a5
	}
	Fn10067(m, al, i)
	a = m.M
F:
	dA = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = dA
a4:
	I = b5 + l0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if J == 0 {
		goto a6
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	g = dB
a7:
	b = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if b == 0 {
		d = g
		goto g
	}
	if b == l0+16 {
		d = g
		goto g
	}
	if 1 <= b {
		goto a8
	}
a9:
	if J != 0 {
		goto ba
	}
	b6 = 249
bb:
	if b < 1 {
		goto f
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[49]))
	if dH == dG {
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, _consts[100]))
	aN = int32(uint32(b) >> 13)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+aN))))
	switch dJ + -1 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	}
f:
	if b < 1 {
		d = g
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, _consts[50]))
	b8 = int32(uint32(b) >> 5)
	gT = *(*int64)(unsafe.Add(a, uint32(dR+b8&67108608+b8&224)))
	if int64(uint64(gT)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		d = g
		goto g
	}
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[100]))
	aP = int32(uint32(b) >> 13)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT+aP))))
	switch dU + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
		b9 = dS
	}
bg:
	j = b9
bh:
	if J == 0 {
		goto bi
	}
	if 71 < uint32(j) {
		goto bj
	}
	if uint32(j) < 8 {
		goto bk
	}
	ca = int32(uint32(j+-8) >> 3)
bl:
	L = ca
G:
	if uint32(g) < uint32(L) {
		goto bm
	}
	cb = L
bn:
	d = cb
g:
	if J == 0 {
		goto bo
	}
	cc = 0
	if uint32(d) <= uint32(cc) {
		goto bp
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[49]))
	N = cc
bq:
	O = N & 7
	cd = N & -8
	aQ = cd + 8
	if uint32(d) < uint32(aQ) {
		goto br
	}
	aR = aQ
bs:
	ce = aR - cd
	if uint32(ce) <= uint32(O) {
		goto bt
	}
	cf = 3
	aS = int32(uint32(N)>>(uint(cf)%32)) * 72
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = O << (uint(cf) % 32)
	aT = cg + b + O
	ci = O
	aU = cg + (b + 8) + ch
	aV = b + ch
bu:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(aT+aS))))
	if uint32(P) < 3 {
		goto h
	}
	if P != 255 {
		goto bv
	}
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = d3 + aS + aV
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	cl = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	if cl == d2 {
		goto bw
	}
	Fn10038(m, base.F64_convert_i32_u(cl), 6)
	a = m.M
bw:
	if ck == 0 {
		goto h
	}
	Fn10038(m, base.F64_convert_i32_u(ck), 6)
	a = m.M
h:
	cm = 1
	cn = 8
	co = ci + cm
	if uint32(co) < uint32(ce) {
		aT = aT + cm
		ci = co
		aU = aU + cn
		aV = aV + cn
		goto bu
	}
bt:
	if uint32(aQ) < uint32(d) {
		N = aR
		goto bq
	}
bp:
	goto a
aa:
	dh = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+l0)))
	if bU == dh {
		aE = bT
		goto bx
	}
	aj = base.F64_convert_i32_u(bU)
	az = 37
	di = *(*int32)(unsafe.Add(a, _consts[102]))
	if di != 0 {
		goto by
	}
	Fn10067(m, aj, az)
	a = m.M
H:
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = do
bx:
	bV = *(*int32)(unsafe.Add(a, uint32(aE+l0)+4))
	if bV == 0 {
		goto a
	}
	aF = l0 + 16
	bW = bV
	aG = aE
bz:
	bX = aG + aF
	h = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if uint32(h) < 3 {
		bZ = aG
		goto bA
	}
	ak = *(*float64)(unsafe.Add(a, uint32(bX+-8)))
	dp = *(*int32)(unsafe.Add(a, _consts[102]))
	if dp != 0 {
		goto bB
	}
	Fn10067(m, ak, h)
	a = m.M
I:
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = du
bA:
	b0 = bW + -1
	if b0 != 0 {
		aF = aF + 16
		bW = b0
		aG = bZ
		goto bz
	}
	goto a
by:
	aA = base.I32_trunc_sat_f64_s(aj)
	if aA != 0 {
		goto bC
	}
bD:
	goto H
bC:
	dj = *(*int32)(unsafe.Add(a, _consts[49]))
	if aA < 1 {
		goto bE
	}
	if !(uint32(aA) < uint32(dj)) {
	}
bE:
	dk = 0
	aB = *(*int32)(unsafe.Add(a, _consts[103]))
	aC = *(*int32)(unsafe.Add(a, _consts[104]))
	if aC == 16 {
		s = aB << 4
		dl = 0
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = dl
		dm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106]))) = az
		gD = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[107]))) = aj
		*(*int32)(unsafe.Add(a, _consts[103])) = (aB + 1) & 15
		Fn10067(m, gD, dm)
		a = m.M
		goto H
	}
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = aC + 1
	aD = (aB + aC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105]))) = dn
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106]))) = az
	*(*float64)(unsafe.Add(a, uint32(aD)+uint32(_consts[107]))) = aj
	goto bD
bB:
	G = base.I32_trunc_sat_f64_s(ak)
	if G != 0 {
		goto bF
	}
	if h != 4 {
		goto k
	}
bF:
	bY = *(*int32)(unsafe.Add(a, _consts[49]))
	if h&-129 != 67 {
		goto bG
	}
	if uint32(G) < uint32(bY) {
		goto k
	}
bG:
	if G < 1 {
		goto bH
	}
	if !(uint32(G) < uint32(bY)) {
	}
bH:
	dq = 0
	aH = *(*int32)(unsafe.Add(a, _consts[103]))
	aI = *(*int32)(unsafe.Add(a, _consts[104]))
	if aI != 16 {
		goto bI
	}
	t = aH << 4
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105]))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106]))) = h
	gE = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[107]))) = ak
	*(*int32)(unsafe.Add(a, _consts[103])) = (aH + 1) & 15
	Fn10067(m, gE, ds)
	a = m.M
	goto I
k:
	goto I
bI:
	dt = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = aI + 1
	aJ = (aH + aI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105]))) = dt
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106]))) = h
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107]))) = ak
	goto k
a5:
	H = base.I32_trunc_sat_f64_s(al)
	if H != 0 {
		goto bJ
	}
	if i != 4 {
		goto l
	}
bJ:
	b4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if i&-129 != 67 {
		goto bK
	}
	if uint32(H) < uint32(b4) {
		goto l
	}
bK:
	if H < 1 {
		goto bL
	}
	if !(uint32(H) < uint32(b4)) {
	}
bL:
	dw = 0
	aK = *(*int32)(unsafe.Add(a, _consts[103]))
	aL = *(*int32)(unsafe.Add(a, _consts[104]))
	if aL != 16 {
		goto bM
	}
	u = aK << 4
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106]))) = i
	gF = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[107]))) = al
	*(*int32)(unsafe.Add(a, _consts[103])) = (aK + 1) & 15
	Fn10067(m, gF, dy)
	a = m.M
	goto F
l:
	goto F
bM:
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = aL + 1
	aM = (aK + aL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[105]))) = dz
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[106]))) = i
	*(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[107]))) = al
	goto l
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(I)))
	g = dC
	goto a7
a8:
	dD = *(*int32)(unsafe.Add(a, _consts[50]))
	K = dD + int32(uint32(b)>>5)&67108832
	gR = *(*int64)(unsafe.Add(a, uint32(K)))
	as = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if gR&as == 0 {
		goto m
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[98]))
	if dF == dE {
		goto bN
	}
	gS = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if gS&as == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
bN:
	c9 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if c9&as != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = c9 | as
m:
	goto a9
ba:
	b6 = 245
	goto bb
J:
	dQ = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*uint8)(unsafe.Add(a, uint32(dQ+int32(uint32(b)>>4)))) = uint8(b6)
	goto f
bd:
	if b&8191 != 0 {
		goto f
	}
	goto J
bc:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[101]))
	aO = dL + aN*12
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	if dM&8 == dK {
		b7 = aN
		goto bO
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	b7 = dN
bO:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	dP = base.I32_rem_u_s(b-b7<<13, dO)
	if dP == 0 {
		goto J
	}
	goto f
bf:
	dX = *(*int32)(unsafe.Add(a, _consts[101]))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+aP*12)+8))
	b9 = dY << 13
	goto bg
be:
	dV = *(*int32)(unsafe.Add(a, _consts[101]))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dV+aP*12))))
	j = dW
	goto bh
bi:
	d0 = base.I32_div_u_s(j, int32(20))
	L = d0
	goto G
bj:
	dZ = base.I32_div_u_s(j, int32(72))
	L = dZ << 3
	goto G
bk:
	ca = 0
	goto bl
bm:
	cb = g
	goto bn
bo:
	cp = 0
	if uint32(d) <= uint32(cp) {
		goto bP
	}
	Q = b + 0
	cq = d - cp
bQ:
	d4 = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = aW + Q
	cs = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	d5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(cs) < uint32(d5) {
		aX = aW
		goto K
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cr+18))))
	if uint32(ct) < 3 {
		aX = aW
		goto K
	}
	Fn10038(m, base.F64_convert_i32_u(cs), ct)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = d6
K:
	v = aX + Q
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if d7&1 == 0 {
		goto bR
	}
	cu = *(*int32)(unsafe.Add(a, uint32(v+12)))
	cv = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cv == 0 {
		goto bS
	}
	Fn10038(m, base.F64_convert_i32_u(cv), 6)
	a = m.M
bS:
	if cu == 0 {
		goto n
	}
	Fn10038(m, base.F64_convert_i32_u(cu), 6)
	a = m.M
n:
	cx = cq + -1
	if cx != 0 {
		Q = Q + 20
		cq = cx
		goto bQ
	}
bP:
	goto a
br:
	aR = d
	goto bs
bv:
	c8 = *(*float64)(unsafe.Add(a, uint32(aU+aS)))
	if P&127 != 67 {
		goto bT
	}
	if uint32(base.I32_trunc_sat_f64_u(c8)) < uint32(d1) {
		goto h
	}
bT:
	Fn10038(m, c8, P)
	a = m.M
	goto h
bR:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(v+17))))
	if uint32(cw) < 3 {
		goto n
	}
	gG = *(*float64)(unsafe.Add(a, uint32(v+8)))
	Fn10038(m, gG, cw)
	a = m.M
	goto n
aY:
	d9 = *(*int32)(unsafe.Add(a, _consts[50]))
	S = d9 + int32(uint32(R)>>5)&67108832
	gU = *(*int64)(unsafe.Add(a, uint32(S)))
	at = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(R)>>4))) % 64)
	if gU&at == 0 {
		goto o
	}
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[98]))
	if eb == ea {
		goto bU
	}
	gV = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if gV&at == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
bU:
	da = *(*int64)(unsafe.Add(a, uint32(S)+8))
	if da&at != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = da | at
o:
	goto aZ
a0:
	k = 67
	goto a1
a2:
	T = base.I32_trunc_sat_f64_s(am)
	if T != 0 {
		goto bV
	}
	if k != 4 {
		goto p
	}
bV:
	cA = *(*int32)(unsafe.Add(a, _consts[49]))
	if k&-129 != 67 {
		goto bW
	}
	if uint32(T) < uint32(cA) {
		goto p
	}
bW:
	if T < 1 {
		goto bX
	}
	if !(uint32(T) < uint32(cA)) {
	}
bX:
	ef = 0
	aY = *(*int32)(unsafe.Add(a, _consts[103]))
	aZ = *(*int32)(unsafe.Add(a, _consts[104]))
	if aZ != 16 {
		goto bY
	}
	w = aY << 4
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105]))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106]))) = k
	gH = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[107]))) = am
	*(*int32)(unsafe.Add(a, _consts[103])) = (aY + 1) & 15
	Fn10067(m, gH, eh)
	a = m.M
	goto E
p:
	goto E
bY:
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = aZ + 1
	a0 = (aY + aZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[105]))) = ei
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[106]))) = k
	*(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[107]))) = am
	goto p
aT:
	a5 = base.I32_trunc_sat_f64_s(an)
	if a5 != 0 {
		goto bZ
	}
b0:
	goto D
bZ:
	et = *(*int32)(unsafe.Add(a, _consts[49]))
	if a5 < 1 {
		goto b1
	}
	if !(uint32(a5) < uint32(et)) {
	}
b1:
	eu = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[103]))
	a7 = *(*int32)(unsafe.Add(a, _consts[104]))
	if a7 == 16 {
		x = a6 << 4
		ev = 0
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105]))) = ev
		ew = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106]))) = a4
		gI = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))) = an
		*(*int32)(unsafe.Add(a, _consts[103])) = (a6 + 1) & 15
		Fn10067(m, gI, ew)
		a = m.M
		goto D
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = a7 + 1
	a8 = (a6 + a7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[105]))) = ex
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[106]))) = a4
	*(*float64)(unsafe.Add(a, uint32(a8)+uint32(_consts[107]))) = an
	goto b0
aP:
	bb = base.I32_trunc_sat_f64_s(ao)
	if bb != 0 {
		goto b2
	}
b3:
	goto i
b2:
	eB = *(*int32)(unsafe.Add(a, _consts[49]))
	if bb < 1 {
		goto b4
	}
	if !(uint32(bb) < uint32(eB)) {
	}
b4:
	eC = 0
	bc = *(*int32)(unsafe.Add(a, _consts[103]))
	bd = *(*int32)(unsafe.Add(a, _consts[104]))
	if bd == 16 {
		y = bc << 4
		eD = 0
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105]))) = eD
		eE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106]))) = ba
		gJ = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[107]))) = ao
		*(*int32)(unsafe.Add(a, _consts[103])) = (bc + 1) & 15
		Fn10067(m, gJ, eE)
		a = m.M
		goto i
	}
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bd + 1
	be = (bc + bd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[105]))) = eF
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[106]))) = ba
	*(*float64)(unsafe.Add(a, uint32(be)+uint32(_consts[107]))) = ao
	goto b3
aQ:
	bg = base.I32_trunc_sat_f64_s(ap)
	if bg != 0 {
		goto b5
	}
b6:
	goto j
b5:
	eH = *(*int32)(unsafe.Add(a, _consts[49]))
	if bg < 1 {
		goto b7
	}
	if !(uint32(bg) < uint32(eH)) {
	}
b7:
	eI = 0
	bh = *(*int32)(unsafe.Add(a, _consts[103]))
	bi = *(*int32)(unsafe.Add(a, _consts[104]))
	if bi == 16 {
		z = bh << 4
		eJ = 0
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105]))) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106]))) = bf
		gK = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[107]))) = ap
		*(*int32)(unsafe.Add(a, _consts[103])) = (bh + 1) & 15
		Fn10067(m, gK, eK)
		a = m.M
		goto j
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bi + 1
	bj = (bh + bi) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[105]))) = eL
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[106]))) = bf
	*(*float64)(unsafe.Add(a, uint32(bj)+uint32(_consts[107]))) = ap
	goto b6
aR:
	eM = *(*int32)(unsafe.Add(a, _consts[50]))
	V = eM + int32(uint32(U)>>5)&67108832
	gY = *(*int64)(unsafe.Add(a, uint32(V)))
	au = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(U)>>4))) % 64)
	if gY&au == 0 {
		goto q
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[98]))
	if eO == eN {
		goto b8
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(V)+16))
	if gZ&au == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
b8:
	db = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if db&au != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = db | au
q:
	goto aS
aE:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bl = X << 1
	goto aD
L:
	e4 = *(*int32)(unsafe.Add(a, _consts[92]))
	e5 = 246
	*(*uint8)(unsafe.Add(a, uint32(e4+int32(uint32(f)>>4)))) = uint8(e5)
	goto d
aG:
	if f&8191 != 0 {
		goto d
	}
	goto L
aF:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[101]))
	bp = eZ + bo*12
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
	if e0&8 == eY {
		cM = bo
		goto b9
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	cM = e1
b9:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	e3 = base.I32_rem_u_s(f-cM<<13, e2)
	if e3 == 0 {
		goto L
	}
	goto d
M:
	fh = *(*int32)(unsafe.Add(a, _consts[92]))
	fi = 246
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(l)>>4)))) = uint8(fi)
	goto b
aI:
	if l&8191 != 0 {
		goto b
	}
	goto M
aH:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[101]))
	br = fc + bq*12
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	if fd&8 == fb {
		cN = bq
		goto ca
	}
	fe = *(*int32)(unsafe.Add(a, uint32(br)+8))
	cN = fe
ca:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	fg = base.I32_rem_u_s(l-cN<<13, ff)
	if fg == 0 {
		goto M
	}
	goto b
N:
	fu = *(*int32)(unsafe.Add(a, _consts[92]))
	fv = 246
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(e)>>4)))) = uint8(fv)
	goto e
aK:
	if e&8191 != 0 {
		goto e
	}
	goto N
aJ:
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[101]))
	bt = fp + bs*12
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+2)))
	if fq&8 == fo {
		cO = bs
		goto cb
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	cO = fr
cb:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	ft = base.I32_rem_u_s(e-cO<<13, fs)
	if ft == 0 {
		goto N
	}
	goto e
O:
	fH = *(*int32)(unsafe.Add(a, _consts[92]))
	fI = 246
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(n)>>4)))) = uint8(fI)
	goto c
aM:
	if n&8191 != 0 {
		goto c
	}
	goto O
aL:
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[101]))
	bv = fC + bu*12
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+2)))
	if fD&8 == fB {
		cP = bu
		goto cc
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	cP = fE
cc:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	fG = base.I32_rem_u_s(n-cP<<13, fF)
	if fG == 0 {
		goto O
	}
	goto c
aN:
	fJ = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = fJ + int32(uint32(W)>>5)&67108832
	g0 = *(*int64)(unsafe.Add(a, uint32(Y)))
	av = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(W)>>4))) % 64)
	if g0&av == 0 {
		goto r
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[98]))
	if fL == fK {
		goto cd
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if g1&av == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
cd:
	dc = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if dc&av != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dc | av
r:
	goto aO
aA:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bw = Z << 1
	goto az
at:
	fT = *(*int32)(unsafe.Add(a, _consts[0]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+l0)+4))
	ab = fU
	goto au
ar:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		g4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gL = *(*float64)(unsafe.Add(a, uint32(c)))
		o = gL
		bR = g4
		goto B
	}
	o = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	bR = int64(uint64(q)>>43) & 255
	goto B
as:
	ac = base.I32_trunc_sat_f64_s(o)
	if ac != 0 {
		goto ce
	}
	if A != 4 {
		goto s
	}
ce:
	cY = *(*int32)(unsafe.Add(a, _consts[49]))
	if A&-129 != 67 {
		goto cf
	}
	if uint32(ac) < uint32(cY) {
		goto s
	}
cf:
	if ac < 1 {
		goto cg
	}
	if !(uint32(ac) < uint32(cY)) {
	}
cg:
	fX = 0
	bA = *(*int32)(unsafe.Add(a, _consts[103]))
	bB = *(*int32)(unsafe.Add(a, _consts[104]))
	if bB != 16 {
		goto ch
	}
	B = bA << 4
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105]))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[106]))) = A
	gM = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[107]))) = o
	*(*int32)(unsafe.Add(a, _consts[103])) = (bA + 1) & 15
	Fn10067(m, gM, fZ)
	a = m.M
	goto C
s:
	goto C
ch:
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bB + 1
	bC = (bA + bB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[105]))) = f0
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[106]))) = A
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[107]))) = o
	goto s
ap:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		g5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
		gN = *(*float64)(unsafe.Add(a, uint32(c)))
		p = gN
		bS = g5
		goto z
	}
	p = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	bS = int64(uint64(r)>>43) & 255
	goto z
aq:
	ad = base.I32_trunc_sat_f64_s(p)
	if ad != 0 {
		goto ci
	}
	if C != 4 {
		goto t
	}
ci:
	cZ = *(*int32)(unsafe.Add(a, _consts[49]))
	if C&-129 != 67 {
		goto cj
	}
	if uint32(ad) < uint32(cZ) {
		goto t
	}
cj:
	if ad < 1 {
		goto ck
	}
	if !(uint32(ad) < uint32(cZ)) {
	}
ck:
	f3 = 0
	bD = *(*int32)(unsafe.Add(a, _consts[103]))
	bE = *(*int32)(unsafe.Add(a, _consts[104]))
	if bE != 16 {
		goto cl
	}
	D = bD << 4
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106]))) = C
	gO = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[107]))) = p
	*(*int32)(unsafe.Add(a, _consts[103])) = (bD + 1) & 15
	Fn10067(m, gO, f5)
	a = m.M
	goto A
t:
	goto A
cl:
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bE + 1
	bF = (bD + bE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105]))) = f6
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[106]))) = C
	*(*float64)(unsafe.Add(a, uint32(bF)+uint32(_consts[107]))) = p
	goto t
ak:
	ae = base.I32_trunc_sat_f64_s(aq)
	if ae != 0 {
		goto cm
	}
P:
	goto x
cm:
	c0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(ae) < uint32(c0) {
		goto P
	}
	if ae < 1 {
		goto cn
	}
	if !(uint32(ae) < uint32(c0)) {
	}
cn:
	gb = 0
	bH = *(*int32)(unsafe.Add(a, _consts[103]))
	bI = *(*int32)(unsafe.Add(a, _consts[104]))
	if bI == 16 {
		E = bH << 4
		gc = 0
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = gc
		gd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106]))) = bG
		gP = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[107]))) = aq
		*(*int32)(unsafe.Add(a, _consts[103])) = (bH + 1) & 15
		Fn10067(m, gP, gd)
		a = m.M
		goto x
	}
	ge = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bI + 1
	bJ = (bH + bI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105]))) = ge
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[106]))) = bG
	*(*float64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[107]))) = aq
	goto P
am:
	gg = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = gg + int32(uint32(af)>>5)&67108832
	g6 = *(*int64)(unsafe.Add(a, uint32(ag)))
	aw = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(af)>>4))) % 64)
	if g6&aw == 0 {
		goto u
	}
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[98]))
	if gi == gh {
		goto co
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	if g7&aw == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
co:
	dd = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if dd&aw != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = dd | aw
u:
	goto an
ao:
	bL = base.I32_trunc_sat_f64_s(ar)
	if bL != 0 {
		goto cp
	}
cq:
	goto y
cp:
	gl = *(*int32)(unsafe.Add(a, _consts[49]))
	if bL < 1 {
		goto cr
	}
	if !(uint32(bL) < uint32(gl)) {
	}
cr:
	gm = 0
	bM = *(*int32)(unsafe.Add(a, _consts[103]))
	bN = *(*int32)(unsafe.Add(a, _consts[104]))
	if bN == 16 {
		F = bM << 4
		gn = 0
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105]))) = gn
		gp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106]))) = bK
		gQ = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[107]))) = ar
		*(*int32)(unsafe.Add(a, _consts[103])) = (bM + 1) & 15
		Fn10067(m, gQ, gp)
		a = m.M
		goto y
	}
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = bN + 1
	bO = (bM + bN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[105]))) = gq
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[106]))) = bK
	*(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[107]))) = ar
	goto cq
ai:
	gu = *(*int32)(unsafe.Add(a, _consts[50]))
	ah = gu + int32(uint32(bP)>>5)&67108832
	g8 = *(*int64)(unsafe.Add(a, uint32(ah)))
	ax = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bP)>>4))) % 64)
	if g8&ax == 0 {
		goto v
	}
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[98]))
	if gw == gv {
		goto cs
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	if g9&ax == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
cs:
	de = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if de&ax != 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = de | ax
v:
	goto aj
ag:
	gA = *(*int32)(unsafe.Add(a, _consts[50]))
	ai = gA + int32(uint32(bQ)>>5)&67108832
	ha = *(*int64)(unsafe.Add(a, uint32(ai)))
	ay = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(bQ)>>4))) % 64)
	if ha&ay == 0 {
		goto w
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[98]))
	if gC == gB {
		goto ct
	}
	hb = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if hb&ay == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
ct:
	df = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if df&ay != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = df | ay
w:
	goto ah
}
func Fn10089(m *base.Module, l0 int32) {
	a := m.M
	var Q, x, y, R, h, S, T, z, U, i, V, W, X, Y, Z, j int32
	var aa, ab, A, ac, k, ad, ae, af, ag, ah, c, ai, l, aj, ak, n int32
	var al, am, an, ao, ap, o, B, aq, ar, as, p, C, D, q, e, E int32
	var at, au, F, r, av, s, aw, ax, t, u, d, ay, az, aA, v, b int32
	var aB, G, aC, aD, aE, H, aF, aG, I, J, aH, aI, w, K, aJ, L int32
	var N, aK, O, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, f, aU, P, aV, aW, aX int64
	var g, aY float64
	_, _, _, _ = aq, ax, aH, aM
	if l0 < 1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	x = int32(uint32(l0) >> 5)
	aR = *(*int64)(unsafe.Add(a, uint32(Q+x&67108608+x&224)))
	y = int32(uint32(l0) >> 4)
	if int64(uint64(aR)>>(uint(base.I64_extend_i32_u(y))%64))&1 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[92]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(R+y))))
	switch h + -245 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto b
	case 8:
		goto q
	}
	if 194 < uint32((h+-1)&255) {
		goto b
	}
	Fn10076(m, l0, h)
	a = m.M
b:
	return
l:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn10166(m, aQ+l0)
	a = m.M
	return
m:
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aK + l0
	P = *(*int64)(unsafe.Add(a, uint32(O)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O)+32)))
	if aL != 11 {
		goto r
	}
	Fn9867(m, base.I32_wrap_i64(P))
	a = m.M
s:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int64)(unsafe.Add(a, uint32(aN+l0)+8))
	Fn10070(m, aV)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int64)(unsafe.Add(a, uint32(aO+l0)+16))
	Fn10070(m, aW)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int64)(unsafe.Add(a, uint32(aP+l0)+40))
	Fn10070(m, aX)
	a = m.M
	return
q:
	if l0 < 1 {
		goto c
	}
	b = l0
t:
	aB = *(*int32)(unsafe.Add(a, _consts[50]))
	G = int32(uint32(b) >> 5)
	aU = *(*int64)(unsafe.Add(a, uint32(aB+G&67108608+G&224)))
	if int64(uint64(aU)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto c
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+b)+4))
	H = 195
	Fn10038(m, base.F64_convert_i32_u(aE), H)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+b)+8))
	Fn10038(m, base.F64_convert_i32_u(aG), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I+b)+12))
	if J == aC {
		w = I
		goto u
	}
	aH = Fn10061(m, J)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	w = aI
u:
	K = *(*int32)(unsafe.Add(a, uint32(w+b)+16))
	if K == 0 {
		L = w
		goto v
	}
	Fn10038(m, base.F64_convert_i32_s(K), 72)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aJ
v:
	N = *(*int32)(unsafe.Add(a, uint32(L+b)))
	if 0 < N {
		b = N
		goto t
	}
c:
	return
p:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(au+l0)+4))
	if F == at {
		goto b
	}
	g = base.F64_convert_i32_s(F)
	r = 37
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	if av != 0 {
		goto w
	}
	Fn10067(m, g, r)
	a = m.M
d:
	return
o:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[100]))
	n = int32(uint32(l0) >> 13)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+n))))
	switch al + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		o = aj
	}
e:
	B = int32(uint32(o) >> 3)
	if B == 0 {
		goto z
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	p = ar + l0
	C = B
A:
	f = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(f) < 18444492273895866368 {
		goto a
	}
	D = base.I32_wrap_i64(int64(uint64(f) >> 43))
	q = D & 255
	if uint32(q) < 3 {
		goto a
	}
	e = base.I32_wrap_i64(f)
	if q != 4 {
		goto B
	}
	if f&4398046511104 == 0 {
		goto a
	}
	Fn10038(m, base.F64_add(base.F64_convert_i32_u(e), float64(2.251799813685248e+15)), 4)
	a = m.M
a:
	E = C + -1
	if E != 0 {
		p = p + 8
		C = E
		goto A
	}
z:
	return
k:
	if l0 < 1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[50]))
	A = int32(uint32(l0) >> 5)
	aT = *(*int64)(unsafe.Add(a, uint32(ab+A&67108608+A&224)))
	if int64(uint64(aT)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[100]))
	k = int32(uint32(l0) >> 13)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+k))))
	switch ad + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
E:
	l = 0
g:
	Fn10077(m, l0, 0, l)
	a = m.M
f:
	return
n:
	if l0 < 1 {
		goto h
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	z = int32(uint32(l0) >> 5)
	aS = *(*int64)(unsafe.Add(a, uint32(T+z&67108608+z&224)))
	if int64(uint64(aS)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[100]))
	i = int32(uint32(l0) >> 13)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+i))))
	switch V + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		j = S
	}
i:
	aa = base.I32_div_u_s(j, int32(20))
	Fn10078(m, l0, 0, aa)
	a = m.M
h:
	return
G:
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+i*12)+8))
	j = Z << 13
	goto i
F:
	W = *(*int32)(unsafe.Add(a, _consts[101]))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+i*12))))
	j = X
	goto i
H:
	ai = base.I32_div_u_s(c, int32(72))
	l = ai << 3
	goto g
j:
	if 71 < uint32(c) {
		goto H
	}
	if uint32(c) <= 7 {
		goto E
	}
	l = int32(uint32(c+-8) >> 3)
	goto g
D:
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+k*12)+8))
	c = ah << 13
	goto j
C:
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+k*12))))
	c = af
	goto j
y:
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+n*12)+8))
	o = ap << 13
	goto e
x:
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+n*12))))
	o = an
	goto e
B:
	if e == 0 {
		goto a
	}
	if uint32(as) <= uint32(e) {
		goto I
	}
	if D&127 == 67 {
		goto a
	}
I:
	Fn10038(m, base.F64_convert_i32_u(e), q)
	a = m.M
	goto a
w:
	s = base.I32_trunc_sat_f64_s(g)
	if s != 0 {
		goto J
	}
K:
	goto d
J:
	aw = *(*int32)(unsafe.Add(a, _consts[49]))
	if s < 1 {
		goto L
	}
	if !(uint32(s) < uint32(aw)) {
	}
L:
	ax = 0
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	if u == 16 {
		d = t << 4
		ay = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = ay
		az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = r
		aY = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = g
		*(*int32)(unsafe.Add(a, _consts[103])) = (t + 1) & 15
		Fn10067(m, aY, az)
		a = m.M
		goto d
	}
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = u + 1
	v = (t + u) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106]))) = r
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = g
	goto K
r:
	Fn10070(m, P)
	a = m.M
	goto s
}
func Fn10098(m *base.Module, l0 float64) {
	a := m.M
	var b, l, n, o, d, p, q, r, f, s, t, u, j, v, w, x int32
	var g, c, y, z, A, e, B, C, D, h, E, F, G, k, H, I int32
	var J, i int32
	if base.F64_gt(l0, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(4.294967296e+09)) == 0 {
		goto a
	}
	if base.F64_ne(l0, base.F64_trunc(l0)) != 0 {
		goto a
	}
	b = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l0))
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(b) < uint32(l) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(n) <= uint32(b) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[100]))
	d = int32(uint32(b) >> 13)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	switch p + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
a:
	if base.F64_ge(l0, float64(2.251799813685248e+15)) == 0 {
		goto b
	}
	if base.F64_lt(l0, float64(2.251804108652544e+15)) == 0 {
		goto b
	}
	c = base.I32_trunc_sat_f64_u(base.F64_add(l0, float64(-2.251799813685248e+15)))
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(c) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(z) <= uint32(c) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	e = int32(uint32(c) >> 13)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+e))))
	switch B + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	return
c:
	Fn10100(m, g)
	a = m.M
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[101]))
	x = *(*int32)(unsafe.Add(a, uint32(w+d*12)+8))
	g = x << 13
	goto c
f:
	g = b & -8192
	goto c
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	f = r + d*12
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if t&8 == q {
		j = d
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = u
k:
	v = base.I32_rem_u_s(b-j<<13, s)
	g = b - v
	goto c
d:
	Fn10100(m, i)
	a = m.M
	goto b
j:
	I = *(*int32)(unsafe.Add(a, _consts[101]))
	J = *(*int32)(unsafe.Add(a, uint32(I+e*12)+8))
	i = J << 13
	goto d
i:
	i = c & -8192
	goto d
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	h = D + e*12
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if F&8 == C {
		k = e
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = G
l:
	H = base.I32_rem_u_s(c-k<<13, E)
	i = c - H
	goto d
}
func Fn10099(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, d, n, o, p, g, q, r, s, i, t, u, v, b int32
	var w, x, y, z, A, B, C, h, D, E, F, G, H, c, e, I int32
	var J, f, K int32
	var L float64
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(l0) < uint32(j) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(k) <= uint32(l0) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[100]))
	d = int32(uint32(l0) >> 13)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+d))))
	switch n + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
b:
	return
c:
	w = Fn10061(m, b)
	a = m.M
	if w == 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(b)>>4)))))
	if z == x {
		goto i
	}
	Fn10089(m, b)
	a = m.M
d:
	goto b
h:
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	v = *(*int32)(unsafe.Add(a, uint32(u+d*12)+8))
	b = v << 13
	goto c
g:
	b = l0 & -8192
	goto c
f:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[101]))
	g = p + d*12
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if r&8 == o {
		i = d
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = s
j:
	t = base.I32_rem_u_s(l0-i<<13, q)
	b = l0 - t
	goto c
a:
	goto d
i:
	A = Fn10058(m, b)
	a = m.M
	if A != 0 {
		Fn10060(m, b, 7)
		a = m.M
		goto d
	}
	B = Fn10059(m, b)
	a = m.M
	if B != 0 {
		Fn10060(m, b, 72)
		a = m.M
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	h = int32(uint32(b) >> 13)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+h))))
	switch D + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto a
	}
e:
	if uint32(c) < 4 {
		goto a
	}
	e = 0
m:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(I+b+e)))
	Fn10099(m, J)
	a = m.M
	if uint32(e+8) <= uint32(c) {
		e = e + 4
		goto m
	}
	if uint32(c) < 8 {
		goto a
	}
	f = 0
n:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(K+b+f)))
	Fn10098(m, L)
	a = m.M
	if uint32(f+16) <= uint32(c) {
		f = f + 8
		goto n
	}
	goto a
l:
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	H = *(*int32)(unsafe.Add(a, uint32(G+h*12)+8))
	c = H << 13
	goto e
k:
	E = *(*int32)(unsafe.Add(a, _consts[101]))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E+h*12))))
	c = F
	goto e
}
func Fn10100(m *base.Module, l0 int32) {
	a := m.M
	var aj, ak, f, o, al, g, I, am, an, ao, ap, J, K, aq, p, ar int32
	var as, q, at, au, av, aw, ax, r, ay, az, L, aA, aB, N, h, aC int32
	var s, t, aD, aE, O, u, P, aF, Q, R, aG, v, aH, aI, aJ, aK int32
	var aL, w, aM, S, aN, x, T, U, V, b, aO, W, aP, aQ, y, aR int32
	var aS, aT, aU, aV, z, X, Y, A, aW, Z, i, aX, B, C, aY, aZ int32
	var aa, D, ab, a0, E, a1, a2, a3, a4, a5, e, j, a6, a7, d, a8 int32
	var a9, ba, k, bb, bc, bd, F, be, bf, bg, ac, bh, bi, bj, G, l int32
	var bk, bl int32
	var bm, n, bn, ad, bo, bp, H, ae, bq, af, ag, ah, ai int64
	var c float64
	_, _, _, _, _, _ = aB, aD, aO, aW, aY, a6
	if 1 <= l0 {
		goto p
	}
	I = 0
q:
	if I == 0 {
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(l0)>>4)))))
	if ao == am {
		goto r
	}
	if l0 < 1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	J = int32(uint32(l0) >> 5)
	bo = *(*int64)(unsafe.Add(a, uint32(ap+J&67108608+J&224)))
	K = int32(uint32(l0) >> 4)
	if int64(uint64(bo)>>(uint(base.I64_extend_i32_u(K))%64))&1 == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[92]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aq+K))))
	switch p + -245 {
	case 0:
		goto s
	default:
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
	case 7:
		goto a
	case 8:
		goto y
	}
	if 194 < uint32((p+-1)&255) {
		goto a
	}
	Fn10076(m, l0, p)
	a = m.M
a:
	return
b:
	return
p:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	f = ak + int32(uint32(l0)>>5)&67108832
	bm = *(*int64)(unsafe.Add(a, uint32(f)))
	n = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if bm&n == 0 {
		g = aj
		goto c
	}
	o = 0
	al = *(*int32)(unsafe.Add(a, _consts[98]))
	if al == o {
		goto z
	}
	bn = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if bn&n == 0 {
		g = o
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 1
z:
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if ad&n != 0 {
		g = o
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ad | n
	g = 1
c:
	I = g
	goto q
r:
	aA = Fn10058(m, l0)
	a = m.M
	if aA == 0 {
		goto A
	}
	aB = 0
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	h = *(*int32)(unsafe.Add(a, _consts[115]))
	aC = *(*int32)(unsafe.Add(a, _consts[116]))
	if h != aC {
		O = N
		u = h
		goto B
	}
	if h != 0 {
		goto C
	}
	s = 4096
D:
	t = Fn8674(m, N, s<<3)
	a = m.M
	if t == 0 {
		goto E
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = s
	*(*int32)(unsafe.Add(a, _consts[114])) = t
	aE = *(*int32)(unsafe.Add(a, _consts[115]))
	O = t
	u = aE
B:
	*(*int32)(unsafe.Add(a, _consts[115])) = u + 1
	P = O + u<<3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(P))) = l0
	return
t:
	Fn9868(m, l0)
	a = m.M
	goto a
u:
	Fn10072(m, l0)
	a = m.M
	goto a
y:
	Fn10087(m, l0)
	a = m.M
	goto a
x:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(az+l0)+4))
	if L == ay {
		goto a
	}
	Fn10038(m, base.F64_convert_i32_s(L), 37)
	a = m.M
	goto a
w:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	q = int32(uint32(l0) >> 13)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+q))))
	switch at + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		r = ar
	}
g:
	Fn10068(m, l0, int32(uint32(r)>>3))
	a = m.M
	goto a
s:
	Fn10082(m, l0)
	a = m.M
	goto a
v:
	Fn10084(m, l0)
	a = m.M
	goto a
G:
	aw = *(*int32)(unsafe.Add(a, _consts[101]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+q*12)+8))
	r = ax << 13
	goto g
F:
	au = *(*int32)(unsafe.Add(a, _consts[101]))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+q*12))))
	r = av
	goto g
A:
	if l0 < 1 {
		goto h
	}
	aF = 0
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	R = int32(uint32(l0) >> 5)
	bp = *(*int64)(unsafe.Add(a, uint32(Q+R&67108608+R&224)))
	if int64(uint64(bp)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, _consts[100]))
	v = int32(uint32(l0) >> 13)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+v))))
	switch aH + -1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		w = aF
	}
i:
	H = base.I64_extend_i32_u(w)
K:
	if H < 16 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aN + l0
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(T) < uint32(U) {
		goto L
	}
	V = U
M:
	ae = base.I64_extend_i32_u(V) << 3
	b = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if b != l0+16 {
		goto N
	}
	A = base.B2i32(uint64(ae+16) <= uint64(H))
j:
	if A == 0 {
		goto O
	}
	aW = 0
	Z = *(*int32)(unsafe.Add(a, _consts[114]))
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	aX = *(*int32)(unsafe.Add(a, _consts[116]))
	if i != aX {
		aa = Z
		D = i
		goto P
	}
	if i != 0 {
		goto Q
	}
	B = 4096
R:
	C = Fn8674(m, Z, B<<3)
	a = m.M
	if C == 0 {
		goto S
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = B
	*(*int32)(unsafe.Add(a, _consts[114])) = C
	aZ = *(*int32)(unsafe.Add(a, _consts[115]))
	aa = C
	D = aZ
P:
	*(*int32)(unsafe.Add(a, _consts[115])) = D + 1
	ab = aa + D<<3
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 72
	*(*int32)(unsafe.Add(a, uint32(ab))) = l0
	return
E:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	s = h << 1
	goto D
O:
	a0 = *(*int32)(unsafe.Add(a, _consts[100]))
	E = int32(uint32(l0) >> 13)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+E))))
	switch a1 + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto b
	}
h:
	A = 0
	goto j
k:
	A = Y
	goto j
H:
	aM = 0
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(S) <= uint32(l0) {
		Y = aM
		goto k
	}
	H = base.I64_extend_i32_u(S) - base.I64_extend_i32_u(l0)
	goto K
J:
	aK = *(*int32)(unsafe.Add(a, _consts[101]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+v*12)+8))
	w = aL << 13
	goto i
I:
	aI = *(*int32)(unsafe.Add(a, _consts[101]))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+v*12))))
	w = aJ
	goto i
L:
	V = T
	goto M
N:
	aO = base.B2i32(b < 1)
	if b < 1 {
		goto l
	}
	W = int32(uint32(b) >> 5)
	bq = *(*int64)(unsafe.Add(a, uint32(Q+W&67108608+W&224)))
	if int64(uint64(bq)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto l
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[100]))
	y = int32(uint32(b) >> 13)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+y))))
	switch aR + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
		z = aP
	}
m:
	ai = base.I64_extend_i32_u(z)
X:
	Y = base.B2i32(ae <= ai)
	goto k
l:
	af = -1
	X = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(X) <= uint32(b) {
		goto Y
	}
	ag = base.I64_extend_i32_u(X) - base.I64_extend_i32_s(b)
Z:
	if b < 1 {
		goto aa
	}
	ah = ag
ab:
	ai = ah
	goto X
W:
	aU = *(*int32)(unsafe.Add(a, _consts[101]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+y*12)+8))
	z = aV << 13
	goto m
V:
	aS = *(*int32)(unsafe.Add(a, _consts[101]))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS+y*12))))
	z = aT
	goto m
Y:
	ag = af
	goto Z
aa:
	ah = af
	goto ab
S:
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	B = i << 1
	goto R
n:
	if uint32(e) < 4 {
		goto b
	}
	j = 0
ac:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(a7+l0+j)))
	a8 = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(d) < uint32(a8) {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(a9) <= uint32(d) {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[100]))
	k = int32(uint32(d) >> 13)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+k))))
	switch bb + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
d:
	if uint32(j+8) <= uint32(e) {
		j = j + 4
		goto ac
	}
	if uint32(e) < 8 {
		goto b
	}
	l = 0
ag:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*float64)(unsafe.Add(a, uint32(bl+l0+l)))
	if base.F64_gt(c, float64(0)) == bk {
		goto e
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto e
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto e
	}
	Fn10099(m, base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c)))
	a = m.M
e:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto o
	}
	Fn10099(m, base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15))))
	a = m.M
o:
	if uint32(l+16) <= uint32(e) {
		l = l + 8
		goto ag
	}
	goto b
U:
	a4 = *(*int32)(unsafe.Add(a, _consts[101]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+E*12)+8))
	e = a5 << 13
	goto n
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[101]))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2+E*12))))
	e = a3
	goto n
f:
	Fn10100(m, G)
	a = m.M
	goto d
af:
	bi = *(*int32)(unsafe.Add(a, _consts[101]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+k*12)+8))
	G = bj << 13
	goto f
ae:
	G = d & -8192
	goto f
ad:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[101]))
	F = bd + k*12
	be = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if bf&8 == bc {
		ac = k
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ac = bg
ah:
	bh = base.I32_rem_u_s(d-ac<<13, be)
	G = d - bh
	goto f
}
func Fn10101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, w, x, y, g, z, A, B, k, C, D, E, r, F, G int32
	var H, l, d, I, J, K, h, L, N, O, n, P, Q, R, s, S int32
	var T, U, o, e, V, W, X, i, Y, Z, aa, p, ab, ac, ad, t int32
	var ae, af, ag, q, u int32
	var j, ah, v int64
	var b float64
	if uint32(l1) <= uint32(l0) {
		goto i
	}
	f = l0
j:
	j = *(*int64)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto b
	}
	c = base.I32_wrap_i64(j)
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(c) < uint32(w) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(x) <= uint32(c) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	g = int32(uint32(c) >> 13)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+g))))
	switch z + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
c:
	d = base.I32_wrap_i64(int64(uint64(j) >> 32))
	I = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(d) < uint32(I) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(J) <= uint32(d) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[100]))
	h = int32(uint32(d) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+h))))
	switch L + -1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
d:
	ah = int64(*(*uint32)(unsafe.Add(a, _consts[0])))
	v = j - ah
	if 4294967295 < uint64(v) {
		goto a
	}
	e = base.I32_wrap_i64(v)
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(e) < uint32(V) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(W) <= uint32(e) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	i = int32(uint32(e) >> 13)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+i))))
	switch Y + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
a:
	b = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_gt(b, float64(0)) == 0 {
		goto e
	}
	if base.F64_lt(b, float64(4.294967296e+09)) == 0 {
		goto e
	}
	if base.F64_ne(b, base.F64_trunc(b)) != 0 {
		goto e
	}
	Fn10099(m, base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b)))
	a = m.M
e:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto b
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto b
	}
	Fn10099(m, base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15))))
	a = m.M
b:
	u = f + 8
	if uint32(u) < uint32(l1) {
		f = u
		goto j
	}
i:
	return
f:
	Fn10100(m, l)
	a = m.M
	goto c
m:
	G = *(*int32)(unsafe.Add(a, _consts[101]))
	H = *(*int32)(unsafe.Add(a, uint32(G+g*12)+8))
	l = H << 13
	goto f
l:
	l = c & -8192
	goto f
k:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[101]))
	k = B + g*12
	C = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if D&8 == A {
		r = g
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = E
t:
	F = base.I32_rem_u_s(c-r<<13, C)
	l = c - F
	goto f
g:
	Fn10100(m, o)
	a = m.M
	goto d
p:
	T = *(*int32)(unsafe.Add(a, _consts[101]))
	U = *(*int32)(unsafe.Add(a, uint32(T+h*12)+8))
	o = U << 13
	goto g
o:
	o = d & -8192
	goto g
n:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[101]))
	n = O + h*12
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if Q&8 == N {
		s = h
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	s = R
u:
	S = base.I32_rem_u_s(d-s<<13, P)
	o = d - S
	goto g
h:
	Fn10100(m, q)
	a = m.M
	goto a
s:
	af = *(*int32)(unsafe.Add(a, _consts[101]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+i*12)+8))
	q = ag << 13
	goto h
r:
	q = e & -8192
	goto h
q:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	p = aa + i*12
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if ac&8 == Z {
		t = i
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	t = ad
v:
	ae = base.I32_rem_u_s(e-t<<13, ab)
	q = e - ae
	goto h
}
func Fn10166(m *base.Module, l0 int32) {
	a := m.M
	var t, aC, u, aD, v, aE, w, aF, x, aG, y, aH, z, aI, A, aJ float64
	var aK, aL float64
	var c, aM, B, an, aN, L, N, d, aO, aP, aQ, O, e, aR, C, ao int32
	var aS, P, Q, f, aT, aU, aV, R, g, aW, D, ap, aX, S, T, h int32
	var aY, aZ, a0, U, i, a1, E, aq, a2, V, W, j, a3, a4, a5, X int32
	var k, a6, F, ar, a7, Y, Z, l, a8, a9, ba, aa, n, bb, G, as int32
	var bc, ab, ac, o, bd, be, bf, ad, bg, p, bh, H, at, bi, ae, af int32
	var q, bj, bk, bl, ag, au, ah, bm, ai, bn, bo, aj, ak, r, bp, bq int32
	var br, al, I, bs, bt, am, av, bu, b, aw, ax, bv, bw, bx, ay, J int32
	var az int32
	var s, by, aA, K, bz, aB int64
	_, _, _, _, _, _, _, _ = aN, aS, aX, a2, a7, bc, bi, bo
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, _consts[102]))
	if aM != 0 {
		goto r
	}
	Fn10067(m, t, c)
	a = m.M
j:
	u = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aR = *(*int32)(unsafe.Add(a, _consts[102]))
	if aR != 0 {
		goto s
	}
	Fn10067(m, u, e)
	a = m.M
k:
	v = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aW = *(*int32)(unsafe.Add(a, _consts[102]))
	if aW != 0 {
		goto t
	}
	Fn10067(m, v, g)
	a = m.M
l:
	w = *(*float64)(unsafe.Add(a, uint32(l0)+48))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, _consts[102]))
	if a1 != 0 {
		goto u
	}
	Fn10067(m, w, i)
	a = m.M
m:
	x = *(*float64)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a6 = *(*int32)(unsafe.Add(a, _consts[102]))
	if a6 != 0 {
		goto v
	}
	Fn10067(m, x, k)
	a = m.M
n:
	y = *(*float64)(unsafe.Add(a, uint32(l0)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bb = *(*int32)(unsafe.Add(a, _consts[102]))
	if bb != 0 {
		goto w
	}
	Fn10067(m, y, n)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bg != 1 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(l0)+96))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bh = *(*int32)(unsafe.Add(a, _consts[102]))
	if bh != 0 {
		goto x
	}
	Fn10067(m, z, p)
	a = m.M
a:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(au) < 2 {
		goto b
	}
	A = base.F64_convert_i32_u(au)
	ah = 72
	bm = *(*int32)(unsafe.Add(a, _consts[102]))
	if bm != 0 {
		goto y
	}
	Fn10067(m, A, ah)
	a = m.M
b:
	I = l0 + 168
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bs < 1 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	am = I + bt
	av = 0
A:
	s = *(*int64)(unsafe.Add(a, uint32(am)))
	bu = m.G0
	b = bu - 16
	m.G0 = b
	if uint64(s) < 18444492273895866368 {
		goto p
	}
	if s&4398046511104 == 0 {
		goto B
	}
	Fn9998(m, b, s)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aA = by
C:
	aw = base.I32_wrap_i64(aA)
	if uint32(aw) < 3 {
		goto p
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn10038(m, aK, aw)
	a = m.M
p:
	m.G0 = b + 16
	ax = av + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ax < bv {
		am = am + 8
		av = ax
		goto A
	}
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bw != 2 {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ay = I + bx
	if uint32(ay) <= uint32(I) {
		goto q
	}
	J = I
D:
	K = *(*int64)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto E
	}
	Fn10099(m, base.I32_wrap_i64(K))
	a = m.M
	Fn10099(m, base.I32_wrap_i64(int64(uint64(K)>>32)))
	a = m.M
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[0])))
	aB = K - bz
	if 4294967295 < uint64(aB) {
		goto F
	}
	Fn10099(m, base.I32_wrap_i64(aB))
	a = m.M
F:
	aL = *(*float64)(unsafe.Add(a, uint32(J)))
	Fn10098(m, aL)
	a = m.M
E:
	az = J + 8
	if uint32(az) < uint32(ay) {
		J = az
		goto D
	}
q:
	return
r:
	B = base.I32_trunc_sat_f64_s(t)
	if B != 0 {
		goto G
	}
	if c != 4 {
		goto c
	}
G:
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	if c&-129 != 67 {
		goto H
	}
	if uint32(B) < uint32(an) {
		goto c
	}
H:
	if B < 1 {
		goto I
	}
	if !(uint32(B) < uint32(an)) {
	}
I:
	aN = 0
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	N = *(*int32)(unsafe.Add(a, _consts[104]))
	if N != 16 {
		goto J
	}
	d = L << 4
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = c
	aC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = t
	*(*int32)(unsafe.Add(a, _consts[103])) = (L + 1) & 15
	Fn10067(m, aC, aP)
	a = m.M
	goto j
c:
	goto j
J:
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = N + 1
	O = (L + N) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106]))) = c
	*(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[107]))) = t
	goto c
s:
	C = base.I32_trunc_sat_f64_s(u)
	if C != 0 {
		goto K
	}
	if e != 4 {
		goto d
	}
K:
	ao = *(*int32)(unsafe.Add(a, _consts[49]))
	if e&-129 != 67 {
		goto L
	}
	if uint32(C) < uint32(ao) {
		goto d
	}
L:
	if C < 1 {
		goto M
	}
	if !(uint32(C) < uint32(ao)) {
	}
M:
	aS = 0
	P = *(*int32)(unsafe.Add(a, _consts[103]))
	Q = *(*int32)(unsafe.Add(a, _consts[104]))
	if Q != 16 {
		goto N
	}
	f = P << 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = e
	aD = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = u
	*(*int32)(unsafe.Add(a, _consts[103])) = (P + 1) & 15
	Fn10067(m, aD, aU)
	a = m.M
	goto k
d:
	goto k
N:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = Q + 1
	R = (P + Q) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105]))) = aV
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106]))) = e
	*(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[107]))) = u
	goto d
t:
	D = base.I32_trunc_sat_f64_s(v)
	if D != 0 {
		goto O
	}
	if g != 4 {
		goto e
	}
O:
	ap = *(*int32)(unsafe.Add(a, _consts[49]))
	if g&-129 != 67 {
		goto P
	}
	if uint32(D) < uint32(ap) {
		goto e
	}
P:
	if D < 1 {
		goto Q
	}
	if !(uint32(D) < uint32(ap)) {
	}
Q:
	aX = 0
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	if T != 16 {
		goto R
	}
	h = S << 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106]))) = g
	aE = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = v
	*(*int32)(unsafe.Add(a, _consts[103])) = (S + 1) & 15
	Fn10067(m, aE, aZ)
	a = m.M
	goto l
e:
	goto l
R:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = T + 1
	U = (S + T) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105]))) = a0
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106]))) = g
	*(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[107]))) = v
	goto e
u:
	E = base.I32_trunc_sat_f64_s(w)
	if E != 0 {
		goto S
	}
	if i != 4 {
		goto f
	}
S:
	aq = *(*int32)(unsafe.Add(a, _consts[49]))
	if i&-129 != 67 {
		goto T
	}
	if uint32(E) < uint32(aq) {
		goto f
	}
T:
	if E < 1 {
		goto U
	}
	if !(uint32(E) < uint32(aq)) {
	}
U:
	a2 = 0
	V = *(*int32)(unsafe.Add(a, _consts[103]))
	W = *(*int32)(unsafe.Add(a, _consts[104]))
	if W != 16 {
		goto V
	}
	j = V << 4
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))) = i
	aF = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))) = w
	*(*int32)(unsafe.Add(a, _consts[103])) = (V + 1) & 15
	Fn10067(m, aF, a4)
	a = m.M
	goto m
f:
	goto m
V:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = W + 1
	X = (V + W) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105]))) = a5
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[106]))) = i
	*(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[107]))) = w
	goto f
v:
	F = base.I32_trunc_sat_f64_s(x)
	if F != 0 {
		goto W
	}
	if k != 4 {
		goto g
	}
W:
	ar = *(*int32)(unsafe.Add(a, _consts[49]))
	if k&-129 != 67 {
		goto X
	}
	if uint32(F) < uint32(ar) {
		goto g
	}
X:
	if F < 1 {
		goto Y
	}
	if !(uint32(F) < uint32(ar)) {
	}
Y:
	a7 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[103]))
	Z = *(*int32)(unsafe.Add(a, _consts[104]))
	if Z != 16 {
		goto Z
	}
	l = Y << 4
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105]))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))) = k
	aG = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))) = x
	*(*int32)(unsafe.Add(a, _consts[103])) = (Y + 1) & 15
	Fn10067(m, aG, a9)
	a = m.M
	goto n
g:
	goto n
Z:
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = Z + 1
	aa = (Y + Z) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105]))) = ba
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[106]))) = k
	*(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[107]))) = x
	goto g
w:
	G = base.I32_trunc_sat_f64_s(y)
	if G != 0 {
		goto aa
	}
	if n != 4 {
		goto h
	}
aa:
	as = *(*int32)(unsafe.Add(a, _consts[49]))
	if n&-129 != 67 {
		goto ab
	}
	if uint32(G) < uint32(as) {
		goto h
	}
ab:
	if G < 1 {
		goto ac
	}
	if !(uint32(G) < uint32(as)) {
	}
ac:
	bc = 0
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	ac = *(*int32)(unsafe.Add(a, _consts[104]))
	if ac != 16 {
		goto ad
	}
	o = ab << 4
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105]))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106]))) = n
	aH = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))) = y
	*(*int32)(unsafe.Add(a, _consts[103])) = (ab + 1) & 15
	Fn10067(m, aH, be)
	a = m.M
	goto o
h:
	goto o
ad:
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = ac + 1
	ad = (ab + ac) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[105]))) = bf
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[106]))) = n
	*(*float64)(unsafe.Add(a, uint32(ad)+uint32(_consts[107]))) = y
	goto h
x:
	H = base.I32_trunc_sat_f64_s(z)
	if H != 0 {
		goto ae
	}
	if p != 4 {
		goto i
	}
ae:
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	if p&-129 != 67 {
		goto af
	}
	if uint32(H) < uint32(at) {
		goto i
	}
af:
	if H < 1 {
		goto ag
	}
	if !(uint32(H) < uint32(at)) {
	}
ag:
	bi = 0
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	if af != 16 {
		goto ah
	}
	q = ae << 4
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106]))) = p
	aI = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[107]))) = z
	*(*int32)(unsafe.Add(a, _consts[103])) = (ae + 1) & 15
	Fn10067(m, aI, bk)
	a = m.M
	goto a
i:
	goto a
ah:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = af + 1
	ag = (ae + af) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105]))) = bl
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106]))) = p
	*(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[107]))) = z
	goto i
y:
	ai = base.I32_trunc_sat_f64_s(A)
	if ai != 0 {
		goto ai
	}
aj:
	goto b
ai:
	bn = *(*int32)(unsafe.Add(a, _consts[49]))
	if ai < 1 {
		goto ak
	}
	if !(uint32(ai) < uint32(bn)) {
	}
ak:
	bo = 0
	aj = *(*int32)(unsafe.Add(a, _consts[103]))
	ak = *(*int32)(unsafe.Add(a, _consts[104]))
	if ak == 16 {
		r = aj << 4
		bp = 0
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105]))) = bp
		bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = ah
		aJ = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
		*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))) = A
		*(*int32)(unsafe.Add(a, _consts[103])) = (aj + 1) & 15
		Fn10067(m, aJ, bq)
		a = m.M
		goto b
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = ak + 1
	al = (aj + ak) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[105]))) = br
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[106]))) = ah
	*(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[107]))) = A
	goto aj
B:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	aA = int64(uint64(s)>>43) & 255
	goto C
}
