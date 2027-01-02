package p225

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p224"
	"math"
	"unsafe"
)

func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, am, an, ao, ap, i, c, aq, ar, as, at, j, au, k, t int32
	var av, v, w, x, y, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH int32
	var z, A, aI, aJ, aK, B, C, d, D, aL, l, aM, aN, aO, aP, aQ int64
	var aR, aS, aT, E, e, F, G, aU, aV, aW, aX, H, I, f, J, u int64
	var K, aY, aZ, a0, a1, L, n, N, a2, a3, a4, a5, O, o, P, a6 int64
	var a7, a8, a9, ba, bb, Q, R, g, S, T, U, p, bc, bd, be, bf int64
	var bg, bh, bi, bj, V, W, h, X, Y, Z, q, bk, bl, bm, bn, bo int64
	var bp, bq, br, aa, ab, ac, ad, bs, bt, ae, af, r, bu, bv, bw, bx int64
	var by, bz, ag, s, ah, bA, bB, bC, bD, bE, bF, bG, bH int64
	var ai, aj, bI, bJ, bK, bL, ak, bM, bN, bO, bP, bQ, bR, bS, bT, bU float64
	var bV, bW, bX, bY float64
	al = m.G0
	b = al - 3408
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+1328)) < 131073 {
		goto c
	}
	Fn8678(m, b+1328)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(A+-1) {
		goto g
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 871832)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ap = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aK
	bI = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bI
	B = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aL
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	Fn9121(m, b+1264, b+864, b+848, b+832)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aT
	Fn9933(m, b+3392, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = E
	bK = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bK
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = e
	F = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = G
	bL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = F
	Fn9933(m, b+3392, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	H = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = H
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	J = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	Fn9121(m, b+1312, b+656, b+640, b+624)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if base.I32_wrap_i64(u) == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = ak
	if u == 7 {
		goto i
	}
	j = 0
j:
	if j == 0 {
		k = ap
		goto k
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(i+j)+6)))
	k = au
k:
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(i+k<<2&28)+uint32(_consts[6])))
	if int32(uint32(t)>>16) != k {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	av = *(*int32)(unsafe.Add(a, uint32(i+j)+12))
	v = i + av
	w = t & 65535
	x = 3
	y = w << (uint(x) % 32)
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(v+y+t&65528)+8)) = bM
	*(*uint8)(unsafe.Add(a, uint32(v+w+y&524224))) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < uint32(x) {
		goto b
	}
	Fn10056(m, j)
	a = m.M
b:
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = L
	bN = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bN
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = n
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = N
	bO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	Fn9876(m, b+3392, b+576, b+560, b+544, b+528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = O
	bP = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bP
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = P
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = O
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a9
	Fn9876(m, b+3392, b+512, b+496, b+480, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ba
	bR = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bR
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bb
	bS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bS
	Q = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Q
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = R
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g
	S = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	Fn8869(m, b+3392, b+448, b+432, b+416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = p
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	Fn9933(m, b+3392, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bi
	bT = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bT
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bj
	bU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bU
	V = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = W
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = h
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	Fn8869(m, b+3392, b+320, b+304, b+288)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Z
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	Fn9933(m, b+3392, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bq
	bV = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bV
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = br
	bW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bW
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ab
	ac = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ac
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	bs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn9121(m, b+3392, b+192, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	Fn9933(m, b+3392, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ag
	bX = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bX
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = s
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ah
	bY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	Fn9933(m, b+3392, b+64, b+48, b+32, b+16, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
	m.G0 = b + 3408
	return
g:
	if A == 0 {
		goto e
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	ao = Fn10003(m, b+880)
	a = m.M
	if ao == 0 {
		goto e
	}
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = base.I32_trunc_sat_f64_u(ak)
	goto j
f:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a1
	Fn9166(m, b+3392, b+608, 635352, b+592, 5910216, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, ai, d, l, h, aj, r, s, t, ak, al, am, u, n int32
	var v, e, an, w, ao, ap, aq, x, y, ar, as, at, z, o, A, f int32
	var au, B, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, C, D, p, i, aP, aQ, aR, aS, g, E int32
	var aT, j, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, F, a5, a6 int32
	var c, G, a7, a8, H, a9, ba, bb, bc, bd, I, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, J, bp, K, L, N, O, bq, br, bs, bt int64
	var P, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, Q, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, R, bO, bP, S, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, T, bZ, b0, b1, b2, b3, b4, U, b5, b6, b7, q, k int64
	var b8, b9, ca, cb, cc, cd, ce, cf, V, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, W, cw, X, cx, cy, Y, cz, Z, aa, ab, ac, ad, ae, af, cA float64
	var cB float64
	ag = m.G0
	b = ag - 2960
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+912)) < 131073 {
		goto d
	}
	Fn8678(m, b+912)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn10114(m, l1, 1)
	a = m.M
	h = d + l
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = cv
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(G)
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto h
	}
	Fn10056(m, l)
	a = m.M
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	Fn10157(m, b+896, b+640, 3152, 5602848)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+904)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	W = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(s)
	t = d + s
	H = int64(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	cw = *(*float64)(unsafe.Add(a, uint32(t)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	Fn10157(m, b+848, b+624, 127160, 5602920)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bb
	Fn10157(m, b+832, b+608, 721928, 5602992)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	Fn10157(m, b+816, b+592, 455464, 5603064)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = 0
	n = 2
	v = Fn10106(m, u, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+v))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	X = base.F64_convert_i32_u(v)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = X
	Fn9120(m, b+784, n)
	a = m.M
	cx = *(*float64)(unsafe.Add(a, uint32(b)+784))
	e = d + base.I32_trunc_sat_f64_u(cx)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(r)
	an = 72
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(an)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = X
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = W
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if w != 0 {
		goto i
	}
	ao = Fn10115(m, 755624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(ao)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	be = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	Fn9394(m, b+736, b+576, 2500440, b+560)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
j:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	Fn9876(m, b+880, b+544, b+528, b+512, b+496)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(x)
	y = d + x
	J = int64(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	cy = *(*float64)(unsafe.Add(a, uint32(y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bp
	Fn10157(m, b+736, b+480, 131176, 5603136)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	Fn10157(m, b+736, b+464, 721928, 5603208)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	Fn10157(m, b+736, b+448, 455464, 5603280)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = br
	z = 0
	o = 2
	A = Fn10106(m, z, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+A))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 72
	Y = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Y
	Fn9120(m, b+736, o)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	cz = *(*float64)(unsafe.Add(a, uint32(b)+784))
	f = d + base.I32_trunc_sat_f64_u(cz)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(r)
	au = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = Y
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = W
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	if B != 0 {
		goto k
	}
	av = Fn10115(m, 755656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(av)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = P
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	Fn9394(m, b+736, b+432, 2500512, b+416)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bE
	Fn9876(m, b+768, b+400, b+384, b+368, b+352)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if ay != 33 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, _consts[17]))
	if az != 0 {
		Z = float64(87832)
		goto n
	}
	aA = Fn9365(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = base.F64_convert_i32_u(aA)
n:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = Z
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	bF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Q
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	Fn9164(m, b+736, b+320, b+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
o:
	R = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(R+-1) {
		goto p
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto b
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(T+-1) {
		goto q
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+896))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(F)
	a5 = *(*int32)(unsafe.Add(a, uint32(d+F)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	Fn2197(m, l0, a5, b+32, b+16, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
r:
	m.G0 = b + 2960
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto l
m:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9034(m, b+736, b+336, 32, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bN
	goto o
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aG != 33 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	if aH != 0 {
		ac = float64(87832)
		goto t
	}
	aI = Fn9365(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ac = base.F64_convert_i32_u(aI)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ac
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bS
	Fn9164(m, b+736, b+256, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bU
	goto c
p:
	if R == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bP
	aF = Fn10003(m, b+288)
	a = m.M
	if aF != 0 {
		goto c
	}
	goto b
s:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	aL = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9034(m, b+736, b+272, 32, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bY
	goto c
e:
	aO = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[20]))))
	p = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	if uint32(aP) <= uint32(i) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = i + D
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	aR = 72
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(i)>>4)))) = uint8(aR)
	g = i
v:
	E = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aT + g
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b2
	aU = 0
	Fn10109(m, g, aU, b+208)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b4
	Fn10109(m, g, 1, b+192)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(g)
	aV = *(*int32)(unsafe.Add(a, _consts[17]))
	if aV != 0 {
		af = float64(87832)
		goto w
	}
	aW = Fn9365(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = base.F64_convert_i32_u(aW)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = af
	U = 6
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	Fn8940(m, b+864, b+176, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if q == 0 {
		goto g
	}
	if q != 7 {
		goto x
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto g
	}
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	a0 = Fn10113(m, aZ+6284, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(a0)
	if base.I32_wrap_i64(q) != 32 {
		goto y
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn8768(m, b+736, b+80, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
z:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	goto r
q:
	if T == 0 {
		goto f
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	aN = Fn10003(m, b+224)
	a = m.M
	if aN == 0 {
		goto f
	}
	goto e
u:
	aS = Fn10019(m, D, 72)
	a = m.M
	g = aS
	goto v
g:
	Fn10017(m, 42, 97192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	Fn10157(m, b+736, b+144, 54560, 6306504)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cB
	V = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	cg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	Fn9870(m, b+736, b+128, b+112, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	goto z
}
func Fn3046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, au, av, aw, ax, ay, az, r, aA, aB, g, s, aC, aD, E int64
	var aE, j, aF, aG, aH, aI, aJ, aK, F, aL, aM, aN, aO, aP, aQ, aR int64
	var k, G, d, H, I, aS, aT, J, aU, aV, aW, aX, aY, aZ, a0, K int64
	var a1, l, a2, a3, a4, a5, n, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	var bf, L, bg, bh, bi, bj, bk, bl, bm, N, e, O, P, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, Q int64
	var bB, b, R, t, u, bC, S, bD, T, bE, o, bF, bG, v, bH, U int32
	var bI, bJ, V, bK, bL, bM, bN, W, w, X, bO, Y, Z, aa, bP, x int32
	var bQ, bR, y, h, bS, z, A, bT, bU, bV, ab, bW, p, bX, bY, bZ int32
	var b0, b1, b2, b3, ac, B, ad, b4, ae, af, ag, b5, C, b6, b7, ah int32
	var ai, b8, aj, D, b9, ca, cb, ak, cc, al, am, i, cd, an, ce, ao int32
	var ap, cf, cg int32
	var ch, ci, q, cj, aq, ar, ck, cl, cm, cn, as, at float64
	_ = bG
	c = 0
	bB = m.G0
	b = bB - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if R != 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= u {
		goto p
	}
	r = -2251799813685248
q:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	v = u
g:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aB
	if v < 2 {
		s = -2251799813685248
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	g = *(*int64)(unsafe.Add(a, uint32(l1+bH)+176))
	if 18444492273895866367 < uint64(g) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g
i:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[1]))
	V = bJ + t
	ch = *(*float64)(unsafe.Add(a, uint32(V)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ch
	E = int64(*(*uint8)(unsafe.Add(a, uint32(V)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = E
	aE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aE
	Fn10157(m, b+624, b+352, 6328, 4473024)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	aF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aI
	Fn9870(m, b+464, b+336, b+320, b+304)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aK
	Fn9115(m, b+608, b+288)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bN != 1 {
		y = bI
		h = t
		goto s
	}
	W = t
t:
	w = l1 + 64
u:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = X
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bO == X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aL == 38 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 1
x:
	x = w
y:
	aM = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aN
	bQ = *(*int32)(unsafe.Add(a, _consts[25]))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bR == 1 {
		goto u
	}
	y = bQ
	h = W
s:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	Fn9150(m, b+480, b+272, b+256, y)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+488))
	q = *(*float64)(unsafe.Add(a, uint32(b)+480))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+608))
	A = z + base.I32_trunc_sat_f64_u(cj)
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bT) < 3 {
		goto z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 2 < uint32(bU) {
		goto A
	}
z:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(I+-1) {
		goto B
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = q
	al = 1
	am = h
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = al
	bt = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = by
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = am
	i = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if i == 0 {
		goto d
	}
	cd = 0
	an = *(*int32)(unsafe.Add(a, _consts[26]))
	if an == cd {
		goto d
	}
	if uint32(i) < uint32(an) {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = int32(uint32(i) >> 5)
	ap = ce + ao&134217472 + ao&224
	bz = *(*int64)(unsafe.Add(a, uint32(ap)))
	bA = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(bA^-1) == 0 {
		goto d
	}
D:
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(i)>>9)))) = uint8(cg)
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
e:
	m.G0 = b + 704
	return
l:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bm
	Fn9150(m, b+496, b+32, b+16, ah)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+528))
	D = aj + base.I32_trunc_sat_f64_u(cn)
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(b9) < 3 {
		goto E
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 2 < uint32(ca) {
		goto F
	}
E:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = N
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(P+-1) {
		goto G
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+368))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto f
	}
m:
	br = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bs
	al = 2
	am = ai
	goto C
n:
	B = l1 + 64
H:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ad
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if b4 == ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if bg == 38 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 1
K:
	C = B
L:
	bh = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b7 == 2 {
		goto H
	}
	ah = b6
	ai = ac
	goto l
o:
	au = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	T = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	switch R + -1 {
	case 0:
		W = T
		goto t
	case 1:
		ac = T
		goto n
	default:
	}
	bE = m.G0
	o = bE - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(o))) = 33554836
	bF = *(*int32)(unsafe.Add(a, _consts[29]))
	bG = Fn9991(m, bF, 33554854, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+bC)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
		v = u
		goto g
	}
	if f&4398046511104 == 0 {
		r = f
		goto q
	}
	S = b + 480
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	v = bD
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto i
r:
	if g&4398046511104 == 0 {
		s = g
		goto h
	}
	U = b + 480
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
	goto i
a:
	return
v:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bP
	goto x
w:
	ci = *(*float64)(unsafe.Add(a, uint32(w)))
	Y = base.I32_trunc_sat_f64_u(ci)
	if Y != 0 {
		goto M
	}
	Z = 2
N:
	*(*int32)(unsafe.Add(a, _consts[25])) = Z
	if Y != 0 {
		goto O
	}
	aa = l1 + 48
P:
	x = aa
	goto y
M:
	Z = 1
	goto N
O:
	aa = w
	goto P
A:
	bV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = *(*int64)(unsafe.Add(a, uint32(z+bV)+16))
	if d == 0 {
		H = 0
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = H
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		ab = b + 432
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	if y != 2 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
	goto e
B:
	if I == 0 {
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aT
	bW = Fn10003(m, b+240)
	a = m.M
	if bW == 0 {
		goto k
	}
	goto j
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	if base.I32_wrap_i64(k) != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(q) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
R:
	p = z + h
	ck = *(*float64)(unsafe.Add(a, uint32(p)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ck
	J = int64(*(*uint8)(unsafe.Add(a, uint32(p)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	Fn10157(m, b+480, b+224, 6328, 4473096)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aY
	Fn10157(m, b+480, b+208, 518488, 4473168)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	cl = *(*float64)(unsafe.Add(a, uint32(p)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cl
	K = int64(*(*uint8)(unsafe.Add(a, uint32(p)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = K
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	Fn10157(m, b+560, b+192, 6328, 4473240)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	Fn9870(m, b+544, b+176, b+160, b+144)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	Fn9933(m, b+400, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bf
	Fn9115(m, b+528, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = L
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b3 != 2 {
		ah = 0
		ai = h
		goto l
	}
	ac = h
	goto n
I:
	b5 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b5
	goto K
J:
	cm = *(*float64)(unsafe.Add(a, uint32(B)))
	ae = base.I32_trunc_sat_f64_u(cm)
	if ae != 0 {
		goto S
	}
	af = 2
T:
	*(*int32)(unsafe.Add(a, _consts[25])) = af
	if ae != 0 {
		goto U
	}
	ag = l1 + 48
V:
	C = ag
	goto L
S:
	af = 1
	goto T
U:
	ag = B
	goto V
F:
	cb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = *(*int64)(unsafe.Add(a, uint32(aj+cb)+16))
	if e == 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		ak = b + 368
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
f:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto e
G:
	if P == 0 {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	cc = Fn10003(m, b)
	a = m.M
	if cc == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, c, f, as, g, q, at, x, y, z int32
	var au, av, aw, ax, ay, A, h, az, i, r, aA, B, C, D, aB, aC int32
	var aD, E, j, aE, k, s, aF, F, G, H, aG, aH, I, l, aI, n int32
	var t, aJ, J, K, L, aK, aL, aM, aN, aO, N, o, aP, p, u, aQ int32
	var O, P, Q, aR, aS, aT, e, R, aU, aV, aW, aX int32
	var d, S, aY, aZ, a0, a1, a2, a3, v, w, a4, a5, a6, a7, T, a8 int64
	var a9, U, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var V, W, bo, bp, bq, br, X, bs, bt, bu, bv, bw, bx, Y, Z, by int64
	var bz, bA, bB, aa, ab, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, ac, ad, bY, bZ, b0 int64
	var b1, b2, b3, ae, b4, b5, b6, af, ag, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, ah int64
	var cj, ck, cl, ai, aj, cm, cn, co, ak, al, cp, cq, cr, cs, ct, cu float64
	var cv float64
	am = m.G0
	b = am - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ap != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
m:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if S != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aq
b:
	R = e + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	cv = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	Fn10157(m, b+816, b+128, 376, 2969448)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	Fn8763(m, b+624, b+112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	ag = 4687670243366010880
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	Fn9218(m, b+768, b+96, b+80, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ci
	Fn9876(m, b+672, b+48, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
o:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	m.G0 = b + 2912
	return
a:
	return
n:
	ar = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if S != 7 {
		goto p
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		e = c
		goto b
	}
p:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aZ
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 7 {
		goto q
	}
	f = 0
r:
	if f == 0 {
		g = ar
		goto s
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = as
s:
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[30])))
	if int32(uint32(q)>>16) != g {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	x = c + at
	y = q & 65535
	z = y << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a1
	cl = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cl
t:
	v = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	Fn9870(m, b+656, b+576, b+560, b+544)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(T+-1) {
		goto u
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		e = c
		goto b
	}
v:
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto f
	}
	if U != 7 {
		goto w
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto f
	}
w:
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	Fn10157(m, b+848, b+512, 130592, 2968800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bf
	Fn10157(m, b+832, b+496, 3152, 2968872)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	A = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bk == 7 {
		goto x
	}
	h = A
y:
	if h == 0 {
		i = A
		goto z
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = az
z:
	if i == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[31])))
	if int32(uint32(r)>>16) != i {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	B = c + aA
	C = r & 65535
	D = C << 3
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	co = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = co
A:
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = V
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	Fn9870(m, b+640, b+464, b+448, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(X+-1) {
		goto B
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+640))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto h
	}
c:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bT
	N = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bU == 7 {
		goto C
	}
	o = N
D:
	if o == 0 {
		p = N
		goto E
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aP
E:
	if p == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[32])))
	if int32(uint32(u)>>16) != p {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	O = c + aQ
	P = u & 65535
	Q = P << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	cu = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cu
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bY
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	Fn9876(m, b+672, b+192, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto o
q:
	f = base.I32_trunc_sat_f64_u(ck)
	goto r
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	Fn9162(m, b+672, b+592, 106240, 2968728)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto t
u:
	if T == 0 {
		e = c
		goto b
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a9
	aw = Fn10003(m, b+528)
	a = m.M
	if aw == 0 {
		e = c
		goto b
	}
	goto v
f:
	Fn10017(m, 42, 96968)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h = base.I32_trunc_sat_f64_u(cn)
	goto y
g:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	Fn9162(m, b+672, b+480, 106784, 2968944)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto A
h:
	E = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto F
	}
	j = E
G:
	if j == 0 {
		k = E
		goto H
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aE
H:
	if k == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[33])))
	if int32(uint32(s)>>16) != k {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + aF
	G = s & 65535
	H = G << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bv
	cq = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cq
I:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Y
	Fn10157(m, b+752, b+384, 245384, 2969088)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	I = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto J
	}
	l = I
K:
	if l == 0 {
		n = I
		goto L
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aI
L:
	if n == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[34])))
	if int32(uint32(t)>>16) != n {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	J = c + aJ
	K = t & 65535
	L = K << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	cs = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cs
M:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aa
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn9870(m, b+720, b+352, b+336, b+320)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	Fn10157(m, b+704, b+304, 128032, 2969232)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	Fn10157(m, b+688, b+288, 128016, 2969304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	Fn9876(m, b+672, b+272, b+256, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
B:
	if X == 0 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	aD = Fn10003(m, b+416)
	a = m.M
	if aD == 0 {
		goto c
	}
	goto h
F:
	j = base.I32_trunc_sat_f64_u(cp)
	goto G
k:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bx
	Fn9162(m, b+672, b+400, 245368, 2969016)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto I
J:
	l = base.I32_trunc_sat_f64_u(cr)
	goto K
l:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	Fn9162(m, b+672, b+368, 244872, 2969160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto M
C:
	o = base.I32_trunc_sat_f64_u(ct)
	goto D
i:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	Fn9162(m, b+672, b+208, 245352, 2969376)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, b, aC, aD, C, c, g, aE, h, v, aF, D, E, F, aG, aH int32
	var i, j, G, aI, k, w, aJ, H, I, J, aK, K, aL, l, x, aM int32
	var L, N, O, aN, aO, aP, aQ, P, aR, aS, Q, aT, aU, aV, aW, R int32
	var aX, aY, S, n, aZ, o, y, a0, T, U, V, a1, W, X, p, a2 int32
	var q, z, a3, Y, Z, aa, a4, ab, r, a5, s, A, a6, ac, ad, ae int32
	var a7, a8, a9, ba, bb, bc int32
	var d, bd, be, bf, bg, af, ag, bh, bi, bj, bk, bl, e, ah, bm, bn int64
	var bo, ai, aj, bp, bq, br, ak, al, am, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, f, t, an, bH, bI, ao, bJ, bK int64
	var bL, bM, bN, bO, bP, ap, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var aq, ar, as, at, b0, b1, b2, b3, au, av, aw, ax, b4, b5, b6, b7 int64
	var ay int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, B, ch, u, ci, az, aA, cj float64
	var ck, cl, cm, cn, co float64
	aB = m.G0
	b = aB - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+704)) < 131073 {
		goto d
	}
	Fn8678(m, b+704)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	C = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto p
	}
	g = C
q:
	if g == 0 {
		h = C
		goto r
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aE
r:
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(v)>>16) != h {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	D = c + aF
	E = v & 65535
	F = E << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	b9 = *(*float64)(unsafe.Add(a, uint32(D+F+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = b9
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af
	Fn10157(m, b+512, b+416, 125312, 3256728)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cb = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto t
	}
	i = 0
u:
	j = c + i
b:
	G = 0
	if i == G {
		k = G
		goto v
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	k = aI
v:
	if k == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+3256800+k<<2&28)))
	if int32(uint32(w)>>16) != k {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	H = c + aJ
	I = w & 65535
	J = I << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	cc = *(*float64)(unsafe.Add(a, uint32(H+J+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cc
w:
	e = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	ah = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	if e == 0 {
		goto g
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+624))
	K = base.I32_trunc_sat_f64_u(cd)
	if e != 7 {
		goto x
	}
	if K == 0 {
		goto g
	}
x:
	if i != 0 {
		goto y
	}
	l = 0
z:
	if l == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+3256872+l<<2&28)))
	if int32(uint32(x)>>16) != l {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	L = c + aM
	N = x & 65535
	O = N << 3
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bm
	ce = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ce
A:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	Fn10157(m, b+576, b+368, 125312, 3256944)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	Fn9067(m, b+592, b+352)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+592))
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+616)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if base.I32_wrap_i64(ak) != 4 {
		goto B
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	am = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = al
	Fn9085(m, b+560, b+336)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+568))
	P = base.B2i32(bs == 1)
C:
	if ak != 1 {
		goto i
	}
	if P == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	cg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_add(cf, cg)
D:
	if br == 0 {
		goto E
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bA
	Fn9166(m, b+528, b+288, 125312, b+272, 3257016, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if base.I32_wrap_i64(e) != 195 {
		goto c
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bB != 1 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ge(B, float64(0)) == 0 {
		goto c
	}
	Q = c + K
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(B, base.F64_convert_i32_s(aT)) == 0 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q+base.I32_trunc_sat_f64_u(B))+4)))
	f = 1
	u = base.F64_convert_i32_u(aU)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = u
	aW = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	R = c + aW
	ci = *(*float64)(unsafe.Add(a, uint32(R)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	an = int64(*(*uint8)(unsafe.Add(a, uint32(R)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	Fn9870(m, b+480, b+224, b+208, b+192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(ao+-1) {
		goto G
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto b
	}
j:
	if f != 1 {
		goto H
	}
	if base.F64_eq(u, float64(45)) != 0 {
		goto b
	}
k:
	S = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto I
	}
	n = S
J:
	if n == 0 {
		o = S
		goto K
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aZ
K:
	if o == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[36])))
	if int32(uint32(y)>>16) != o {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + a0
	U = y & 65535
	V = U << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	W = T + V + y&65528 + 8
	ap = bM
L:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	ck = *(*float64)(unsafe.Add(a, uint32(W)))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ck
	X = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto M
	}
	p = X
N:
	if p == 0 {
		q = X
		goto O
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a2
O:
	if q == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[37])))
	if int32(uint32(z)>>16) != q {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Y = c + a3
	Z = z & 65535
	aa = Z << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bR
	cm = *(*float64)(unsafe.Add(a, uint32(Y+aa+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cm
P:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ca
	ab = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bW == 7 {
		goto Q
	}
	r = ab
R:
	if r == 0 {
		s = ab
		goto S
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = a5
S:
	if s == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[38])))
	if int32(uint32(A)>>16) != s {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ac = c + a6
	ad = A & 65535
	ae = ad << 3
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bX
	co = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = co
o:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	Fn10157(m, b+512, b+112, 125312, 3257304)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn9874(m, b+512, b+96, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	aw = 4639200197400854528
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9876(m, b+512, b+48, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		ay = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
		*(*int64)(unsafe.Add(a, uint32(l0))) = ay
		m.G0 = b + 2752
		return
	}
a:
	return
p:
	g = base.I32_trunc_sat_f64_u(b8)
	goto q
e:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	Fn9162(m, b+512, b+432, 245536, 3256656)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
t:
	i = base.I32_trunc_sat_f64_u(cb)
	goto u
E:
	Fn10017(m, 42, 96824)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 97192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	Fn9162(m, b+512, b+400, 45304, 3256800)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto w
y:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	l = aL
	goto z
h:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bo
	Fn9162(m, b+512, b+384, 245536, 3256872)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 4607182418800017408
	P = 1
	goto C
i:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	Fn9558(m, b+544, b+320, b+304)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto D
c:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	Fn9869(m, b+512, b+256, b+240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+512))
	f = bG
	u = ch
	goto F
G:
	if ao == 0 {
		goto j
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bK
	aY = Fn10003(m, b+176)
	a = m.M
	if aY != 0 {
		goto b
	}
	goto j
H:
	if base.I32_wrap_i64(f) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(u) == 45 {
		goto b
	}
	goto k
I:
	n = base.I32_trunc_sat_f64_u(cj)
	goto J
l:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	Fn9162(m, b+512, b+160, 264992, 3257088)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	W = b + 512
	ap = bP
	goto L
M:
	p = base.I32_trunc_sat_f64_u(cl)
	goto N
m:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	Fn9162(m, b+512, b+144, 45304, 3257160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto P
Q:
	r = base.I32_trunc_sat_f64_u(cn)
	goto R
n:
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	Fn9162(m, b+512, b+128, 245536, 3257232)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, as, at, e, d, au, f, c, t, av, u, h, aw, v int32
	var ax, ay, az, aA, w, aB, x, y, aC, aD, z, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1 int32
	var i, a2, a3, B, a4, a5, a6, C, D, a7, a8, a9, ba, E, j, bb int64
	var g, F, k, bc, G, H, l, bd, I, be, J, K, L, N, bf, bg int64
	var bh, bi, O, bj, P, Q, R, S, bk, bl, T, U, V, W, X, Y int64
	var Z, aa, bm, ab, ac, n, ad, ae, af, o, ag, ah, ai, p, aj, ak int64
	var r, al, q, am, bn, bo, bp, bq, br, bs, bt, an, bu, bv, bw, ao int64
	var bx, by, bz, ap int64
	var bA, bB, s, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO float64
	_ = at
	aq = m.G0
	b = aq - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+960)) < 131073 {
		goto b
	}
	Fn8678(m, b+960)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	at = 0
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	d = Fn10114(m, l1, 16)
	a = m.M
	au = Fn10113(m, e+2517, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + f
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(au)
	Fn10056(m, d)
	a = m.M
	av = Fn10113(m, e+2520, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(av)
	Fn10056(m, d)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a3
	u = 2
	Fn9120(m, b+928, u)
	a = m.M
	bA = *(*float64)(unsafe.Add(a, uint32(b)+928))
	h = f + base.I32_trunc_sat_f64_u(bA)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aw)
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	if v != 0 {
		goto c
	}
	ax = Fn10115(m, 315600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ax)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	Fn9394(m, b+864, b+592, 2226552, b+576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	D = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	Fn9304(m, b+864, b+560, b+544, b+528)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	w = f + aA
	E = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1536)))
	bB = *(*float64)(unsafe.Add(a, uint32(w)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	bb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	Fn9881(m, b+864, b+512, b+496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = s
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(x)
	y = f + x
	F = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1552)))
	bC = *(*float64)(unsafe.Add(a, uint32(y)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	bc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	Fn9881(m, b+864, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+864))
	G = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bD
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	z = f + aD
	H = int64(*(*uint8)(unsafe.Add(a, uint32(z)+288)))
	bE = *(*float64)(unsafe.Add(a, uint32(z)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	Fn9881(m, b+864, b+448, b+432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+864))
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bF
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	aF = Fn10113(m, e+2511, 0)
	a = m.M
	aG = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aF)
	Fn10056(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	Fn10157(m, b+864, b+416, 314680, 3655248)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn9870(m, b+912, b+400, b+384, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	Fn4076(m, b+864, d, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+864))
	O = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bG
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	Fn10157(m, b+864, b+336, 314680, 3655320)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn9870(m, b+864, b+320, b+304, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn4076(m, b+864, d, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bH
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	aN = Fn10115(m, 315792)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aN)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	X = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	Fn8869(m, b+864, b+256, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bI
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	ac = 4689169977226297344
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	Fn9329(m, b+864, b+208, b+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bJ
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	af = 4689170526982111232
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn9329(m, b+864, b+176, b+160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bK
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ai = 4689170801860018176
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	aj = 4689171214176878592
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn9329(m, b+864, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bL
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aS = Fn10113(m, e+2515, d)
	a = m.M
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(aS)
	Fn10056(m, d)
	a = m.M
	aT = Fn10113(m, e+2516, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(aT)
	Fn10056(m, d)
	a = m.M
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aU)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = r
	al = 4689169977226297344
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn9329(m, b+864, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	am = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = bM
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bN = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bN
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW != 0 {
		goto o
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(v)
	goto d
o:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	Fn9166(m, b+864, b+80, 315992, b+64, 3659784, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	aZ = Fn10113(m, e+2522, d)
	a = m.M
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aZ)
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9166(m, b+944, b+48, 6328, b+32, 3660288, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	bO = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bO
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9166(m, b+864, b+16, 316456, b, 3660360, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 3008
	return
}
func Fn4128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, ay, az, D, c, e, aA, f, r, aB, E, F, G, aC, aD int32
	var H, g, aE, h, s, aF, I, J, K, aG, aH, L, i, aI, j, t int32
	var aJ, N, O, P, aK, aL, Q, k, aM, l, u, aN, R, S, T, aO int32
	var aP, aQ, aR, U, n, aS, o, v, aT, V, W, X, aU, aV, Y, p int32
	var aW, q, w, aX, Z, aa, ab, aY, aZ, ac, a0, a1, a2, a3, a4, a5 int32
	var a6 int32
	var d, a7, a8, a9, ba, bb, bc, x, y, ad, ae, bd, be, bf, bg, bh int64
	var bi, af, ag, bj, bk, bl, bm, bn, bo, bp, bq, z, A, ah, ai, br int64
	var bs, bt, bu, bv, bw, aj, ak, bx, by, bz, bA, al, bB, bC, bD, bE int64
	var bF, bG, bH, bI, B, C, am, an, bJ, bK, bL, bM, bN, bO, ao, ap int64
	var bP, bQ, aq, bR, bS, ar, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, as int64
	var cn, co, cp, cq, cr, cs, ct, cu, at, au, cv, cw, cx, cy, cz, av float64
	var aw float64
	ax = m.G0
	b = ax - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+784)) < 131073 {
		goto c
	}
	Fn8678(m, b+784)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a8
	D = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*float64)(unsafe.Add(a, uint32(l3)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a9 == 7 {
		goto n
	}
	e = D
o:
	if e == 0 {
		f = D
		goto p
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aA
p:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[40])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	E = c + aB
	F = r & 65535
	G = F << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ba
	co = *(*float64)(unsafe.Add(a, uint32(E+G+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = co
q:
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	ad = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	Fn9870(m, b+672, b+576, b+560, b+544)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bf == 7 {
		goto r
	}
	g = H
s:
	if g == 0 {
		h = H
		goto t
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aE
t:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[41])))
	if int32(uint32(s)>>16) != h {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	I = c + aF
	J = s & 65535
	K = J << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	cq = *(*float64)(unsafe.Add(a, uint32(I+K+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cq
u:
	af = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bk
	Fn9881(m, b+672, b+512, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bm
	L = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l3)))
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bn == 7 {
		goto v
	}
	i = L
w:
	if i == 0 {
		j = L
		goto x
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aI
x:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[42])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + aJ
	O = t & 65535
	P = O << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bo
	cs = *(*float64)(unsafe.Add(a, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cs
y:
	z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	ah = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ah
	Fn9870(m, b+672, b+464, b+448, b+432)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Q = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l3)))
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bt == 7 {
		goto z
	}
	k = Q
A:
	if k == 0 {
		l = Q
		goto B
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aM
B:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + aN
	S = u & 65535
	T = S << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bu
	cu = *(*float64)(unsafe.Add(a, uint32(R+T+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cu
C:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn9881(m, b+672, b+400, b+384)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	Fn10157(m, b+768, b+368, 6328, 3921792)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(al+-1) {
		goto D
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+768))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	ac = c + l1
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	cz = *(*float64)(unsafe.Add(a, uint32(ac)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cz
	if aq != 6 {
		goto E
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	Fn8778(m, b+608, b+144)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if 1 < uint64(ar+-1) {
		goto F
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto i
	}
j:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ck
	Fn9870(m, b+720, b+32, b+16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto G
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
H:
	m.G0 = b + 2832
	return
a:
	return
n:
	e = base.I32_trunc_sat_f64_u(cn)
	goto o
d:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bc
	Fn9162(m, b+672, b+592, 444072, 3921504)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto q
r:
	g = base.I32_trunc_sat_f64_u(cp)
	goto s
e:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	Fn9162(m, b+672, b+528, 444040, 3921576)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto u
v:
	i = base.I32_trunc_sat_f64_u(cr)
	goto w
f:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	Fn9162(m, b+672, b+480, 444072, 3921648)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto y
z:
	k = base.I32_trunc_sat_f64_u(ct)
	goto A
g:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	Fn9162(m, b+672, b+416, 444040, 3921720)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto C
h:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bE
	U = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l3)))
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bF == 7 {
		goto I
	}
	n = U
J:
	if n == 0 {
		o = U
		goto K
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aS
K:
	if o == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[44])))
	if int32(uint32(v)>>16) != o {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	V = c + aT
	W = v & 65535
	X = W << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	cw = *(*float64)(unsafe.Add(a, uint32(V+X+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cw
L:
	B = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = B
	am = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	Fn9870(m, b+672, b+320, b+304, b+288)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Y = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bL == 7 {
		goto M
	}
	p = Y
N:
	if p == 0 {
		q = Y
		goto O
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aW
O:
	if q == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[45])))
	if int32(uint32(w)>>16) != q {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + aX
	aa = w & 65535
	ab = aa << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	cy = *(*float64)(unsafe.Add(a, uint32(Z+ab+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cy
P:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	Fn9881(m, b+672, b+256, b+240)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
D:
	if al == 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bC
	aR = Fn10003(m, b+352)
	a = m.M
	if aR == 0 {
		goto b
	}
	goto h
I:
	n = base.I32_trunc_sat_f64_u(cv)
	goto J
l:
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	Fn9162(m, b+672, b+336, 444072, 3921864)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto L
M:
	p = base.I32_trunc_sat_f64_u(cx)
	goto N
m:
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bO
	Fn9162(m, b+672, b+272, 444040, 3921936)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto P
E:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	Fn10157(m, b+688, b+224, 96720, 6223920)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	Fn9876(m, b+736, b+208, b+192, b+176, b+160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto k
i:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	Fn10157(m, b+704, b+112, 96720, 3923304)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	Fn9876(m, b+720, b+96, b+80, b+64, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
F:
	if ar == 0 {
		goto j
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	a0 = Fn10003(m, b+128)
	a = m.M
	if a0 == 0 {
		goto j
	}
	goto i
G:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto H
}
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, as, at, e, d, au, f, c, t, av, u, h, aw, v int32
	var ax, ay, az, aA, w, aB, x, y, aC, aD, z, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, A, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1 int32
	var i, a2, a3, B, a4, a5, a6, C, D, a7, a8, a9, ba, E, j, bb int64
	var g, F, k, bc, G, H, l, bd, I, be, J, K, L, N, bf, bg int64
	var bh, bi, O, bj, P, Q, R, S, bk, bl, T, U, V, W, X, Y int64
	var Z, aa, bm, ab, ac, n, ad, ae, af, o, ag, ah, ai, p, aj, ak int64
	var r, al, q, am, bn, bo, bp, bq, br, bs, bt, an, bu, bv, bw, ao int64
	var bx, by, bz, ap int64
	var bA, bB, s, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO float64
	_ = at
	aq = m.G0
	b = aq - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+960)) < 131073 {
		goto b
	}
	Fn8678(m, b+960)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	at = 0
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	d = Fn10114(m, l1, 16)
	a = m.M
	au = Fn10113(m, e+4901, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + f
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = base.F64_convert_i32_u(au)
	Fn10056(m, d)
	a = m.M
	av = Fn10113(m, e+4904, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = base.F64_convert_i32_u(av)
	Fn10056(m, d)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a3
	u = 2
	Fn9120(m, b+928, u)
	a = m.M
	bA = *(*float64)(unsafe.Add(a, uint32(b)+928))
	h = f + base.I32_trunc_sat_f64_u(bA)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4607182418800017408
	aw = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aw)
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	if v != 0 {
		goto c
	}
	ax = Fn10115(m, 553288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ax)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	Fn9394(m, b+864, b+592, 2333616, b+576)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	D = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = C
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ba
	Fn9304(m, b+864, b+560, b+544, b+528)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	w = f + aA
	E = int64(*(*uint8)(unsafe.Add(a, uint32(w)+336)))
	bB = *(*float64)(unsafe.Add(a, uint32(w)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j
	bb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bb
	Fn9881(m, b+864, b+512, b+496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+864))
	g = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = s
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto e
	}
	Fn10056(m, d)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(x)
	y = f + x
	F = int64(*(*uint8)(unsafe.Add(a, uint32(y)+352)))
	bC = *(*float64)(unsafe.Add(a, uint32(y)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	bc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bc
	Fn9881(m, b+864, b+480, b+464)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+864))
	G = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bD
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	z = f + aD
	H = int64(*(*uint8)(unsafe.Add(a, uint32(z)+368)))
	bE = *(*float64)(unsafe.Add(a, uint32(z)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = H
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	Fn9881(m, b+864, b+448, b+432)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+864))
	I = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bF
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	aF = Fn10113(m, e+4895, 0)
	a = m.M
	aG = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aG)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(aF)
	Fn10056(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = be
	Fn10157(m, b+864, b+416, 314680, 4482312)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = K
	L = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = L
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	Fn9870(m, b+912, b+400, b+384, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	Fn4239(m, b+864, d, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+864))
	O = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bG
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	bj = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	Fn10157(m, b+864, b+336, 314680, 4482384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = R
	S = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	bk = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	Fn9870(m, b+864, b+320, b+304, b+288)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn4239(m, b+864, d, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+864))
	V = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bH
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	aN = Fn10115(m, 553432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aN)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W
	X = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	aa = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	Fn8869(m, b+864, b+256, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bI
	if uint32(base.I32_wrap_i64(ab)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	ac = 4689169977226297344
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ac
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	Fn9329(m, b+864, b+208, b+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bJ
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	af = 4689170526982111232
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn9329(m, b+864, b+176, b+160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bK
	if uint32(base.I32_wrap_i64(ah)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	ai = 4689170801860018176
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ai
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	aj = 4689171214176878592
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn9329(m, b+864, b+144, b+128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(ak)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bL
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	aS = Fn10113(m, e+4899, d)
	a = m.M
	A = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = base.F64_convert_i32_u(aS)
	Fn10056(m, d)
	a = m.M
	aT = Fn10113(m, e+4900, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = base.F64_convert_i32_u(aT)
	Fn10056(m, d)
	a = m.M
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(aU)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = r
	al = 4689169977226297344
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn9329(m, b+864, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+864))
	am = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = bM
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bN = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bN
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW != 0 {
		goto o
	}
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(v)
	goto d
o:
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	Fn9166(m, b+864, b+80, 315992, b+64, 4487496, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bt
	aZ = Fn10113(m, e+4906, d)
	a = m.M
	an = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(aZ)
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	Fn9166(m, b+944, b+48, 6328, b+32, 4488000, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	bO = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bO
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn9166(m, b+864, b+16, 316456, b, 4488072, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 3008
	return
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var ae, a, af, ag, ah, ai, aj, ak, al, am, an, ao, j, ap, f, u int32
	var k, v, aq, ar, as, at, au, av, aw, ax, ay, az, aA, w, c, aB int32
	var aC, aD, x, aE, aF, aG, aH, aI, y, h, aJ, i, l, aK, z, A int32
	var B, aL, aM, aN int32
	var g, aO, aP, aQ, aR, aS, aT, C, aU, aV, n, D, E, aW, aX, o int64
	var aY, F, G, aZ, a0, a1, a2, a3, a4, H, a5, a6, a7, a8, a9, I int64
	var J, ba, bb, K, bc, bd, be, bf, L, N, bg, bh, O, bi, bj, P int64
	var Q, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, R int64
	var by, bz, d, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, S, T, bS, U, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, p, q, r, s, b4, b5, b6, b7, b8, b9, V int64
	var ca, cb, cc, cd, W, t, ce, X, Y, Z, aa, ab, ac, ad, e, cf float64
	var cg float64
	ae = m.G0
	a = ae - 2880
	m.G0 = a
	if 33030144 <= uint32(a+832) {
		goto h
	}
	af = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(af-(a+832)) < 131073 {
		goto h
	}
	Fn8678(m, a+832)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = g
	aO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aP
	Fn10157(m, a+800, a+608, 128032, 3076368)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aR
	Fn10157(m, a+784, a+592, 128016, 3076440)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aT
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if C == 0 {
		goto i
	}
	if C != 7 {
		goto q
	}
	ca = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		goto i
	}
q:
	aU = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aV
	Fn10157(m, a+704, a+576, 97064, 3076512)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = n
	D = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = n & 4294967295
	if E != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	ak = *(*int32)(unsafe.Add(b, _consts[1]))
	cb = *(*float64)(unsafe.Add(b, uint32(a)+768))
	al = *(*int32)(unsafe.Add(b, uint32(ak+base.I32_trunc_sat_f64_u(cb))))
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(al)
	j = a + 800
j:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	cd = *(*float64)(unsafe.Add(b, uint32(j)))
	W = base.F64_add(cd, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = W
	t = W
s:
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = t
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = H
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = H
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a7
	Fn9878(m, a+752, a+496, a+480)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	ce = *(*float64)(unsafe.Add(b, uint32(a)+768))
	u = base.I32_trunc_sat_f64_u(ce)
	k = f + u
	v = base.I32_wrap_i64(E)
	X = t
t:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a9
	Fn10157(m, a+704, a+464, 267064, 3076584)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = I
	ba = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bb
	Fn9881(m, a+672, a+448, a+432)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+680))
	if 1 < uint64(K+-1) {
		goto u
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+672))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		goto b
	}
v:
	y = 0
	cf = *(*float64)(unsafe.Add(b, uint32(l1)))
	b0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if b0 == 7 {
		goto w
	}
	h = y
x:
	if h == 0 {
		i = y
		goto y
	}
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(f+h)+6)))
	i = aJ
y:
	if i == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(f+i<<2&28)+uint32(_consts[47])))
	if int32(uint32(l)>>16) != i {
		goto k
	}
	aK = *(*int32)(unsafe.Add(b, uint32(f+h)+12))
	z = f + aK
	A = l & 65535
	B = A << 3
	b1 = int64(*(*uint8)(unsafe.Add(b, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = b1
	cg = *(*float64)(unsafe.Add(b, uint32(z+B+l&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = cg
l:
	p = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = p
	Fn10157(m, a+704, a+384, 245448, 3076944)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = r
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	b6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b9
	Fn9876(m, a+704, a+368, a+352, a+336, a+320)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
c:
	V = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
	m.G0 = a + 2880
	return
a:
	return
i:
	Fn10017(m, 42, 96968)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aX
	Fn9872(m, a+704, a+560)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = o
	aY = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aY
	if base.I32_wrap_i64(o) != 4 {
		goto z
	}
	F = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = F
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = G
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = G
	Fn9070(m, a+704, 1, a+528, a+512)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = a2
	cc = *(*float64)(unsafe.Add(b, uint32(a)+784))
	t = cc
	goto s
z:
	if o == 1 {
		j = a + 800
		goto j
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a4
	Fn9067(m, a+704, a+544)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = a + 704
	goto j
b:
	be = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bf
	Fn10157(m, a+704, a+304, 267024, 3076656)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = L
	bg = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bh
	Fn9881(m, a+656, a+288, a+272)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(O+-1) {
		goto A
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+656))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto m
	}
n:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bt
	Fn10157(m, a+736, a+160, 267104, 3076800)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bx
	Fn9881(m, a+640, a+144, a+128)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+648))
	if 1 < uint64(R+-1) {
		goto B
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+640))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto d
	}
	goto c
u:
	if K == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bd
	as = Fn10003(m, a+416)
	b = m.M
	if as != 0 {
		goto v
	}
	goto b
d:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	e = base.F64_add(X, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = e
	if v != 72 {
		goto C
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto o
	}
	c = base.I32_trunc_sat_f64_u(e)
D:
	if 2147483646 < uint32(c) {
		goto p
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(aB) <= uint32(c) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aC) <= uint32(c) {
		goto e
	}
	aD = *(*int32)(unsafe.Add(b, uint32(k)+4))
	d = *(*int64)(unsafe.Add(b, uint32(f+aD+c<<3)))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d
f:
	T = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = T
	bS = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bS
	if base.I32_wrap_i64(T) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(u)
	U = 72
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = U
	bT = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a))) = bT
	Fn9424(m, a+704, a, c)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bV
F:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bX
g:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bZ
	X = e
	goto t
m:
	P = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	Fn10157(m, a+720, a+240, 267208, 3076728)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	bp = *(*int64)(unsafe.Add(b, uint32(l2)))
	bq = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bo
	Fn9876(m, a+704, a+224, a+208, a+192, a+176)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
A:
	if O == 0 {
		goto n
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bj
	av = Fn10003(m, a+256)
	b = m.M
	if av == 0 {
		goto n
	}
	goto m
B:
	if R == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bz
	aA = Fn10003(m, a+112)
	b = m.M
	if aA == 0 {
		goto c
	}
	goto d
e:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = S
	goto f
C:
	if v&-129 != 67 {
		goto G
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bJ
	Fn9060(m, a+704, a+64, a+48)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bL
	goto g
o:
	if base.F64_gt(e, float64(0)) != 0 {
		goto H
	}
	w = 0
I:
	c = w
	goto D
H:
	w = -1
	goto I
p:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bD
	Fn9878(m, a+704, a+32, a+16)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bF
	goto g
E:
	if d&4398046511104 != 0 {
		x = a + 704
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
G:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bP
	Fn9878(m, a+704, a+96, a+80)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bR
	goto g
w:
	h = base.I32_trunc_sat_f64_u(cf)
	goto x
k:
	b2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b3
	Fn9162(m, a+704, a+400, 221424, 3076872)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aA, b, aB, aC, aD, x, c, e, aE, f, r, aF, y, z, A, aG int32
	var aH, aI, aJ, aK, B, g, aL, h, s, aM, C, D, E, aN, aO, aP int32
	var F, i, aQ, j, t, aR, G, H, I, aS, J, aT, aU, aV, aW, K int32
	var k, aX, l, u, aY, L, N, O, aZ, a0, a1, P, n, a2, o, v int32
	var a3, Q, R, S, a4, a5, T, p, a6, q, w, a7, U, V, W, a8 int32
	var a9, ba int32
	var d, bb, bc, bd, be, bf, bg, X, Y, Z, aa, bh, bi, ab, bj, bk int64
	var ac, ad, bl, bm, ae, bn, bo, bp, bq, br, bs, bt, bu, bv, af, ag int64
	var ah, ai, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, aj, ak, al, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, am, an, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, ao, ap, aq int64
	var ar, b8, b9, ca, cb, cc, cd, as, at, au, av, ce, cf, cg, ch int64
	var ci, cj, aw, ax, ay, az, ck, cl, cm, cn, co, cp, cq, cr, cs, ct float64
	var cu float64
	aA = m.G0
	b = aA - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB-(b+816)) < 131073 {
		goto c
	}
	Fn8678(m, b+816)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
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
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bc
	Fn9907(m, b+688, b+560)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bd == 7 {
		goto l
	}
	e = x
m:
	if e == 0 {
		f = x
		goto n
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aE
n:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[48])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	y = c + aF
	z = r & 65535
	A = z << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = be
	cj = *(*float64)(unsafe.Add(a, uint32(y+A+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cj
o:
	X = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aa = 4688380252999647232
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = X
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	Fn9870(m, b+672, b+528, b+512, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ab+-1) {
		goto p
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto e
	}
b:
	K = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto q
	}
	k = K
r:
	if k == 0 {
		l = K
		goto s
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aX
s:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[49])))
	if int32(uint32(u)>>16) != l {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	L = c + aY
	N = u & 65535
	O = N << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bV
	cq = *(*float64)(unsafe.Add(a, uint32(L+O+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cq
t:
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	Fn9881(m, b+768, b+192, b+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if bU == 0 {
		goto u
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b3
	Fn9166(m, b+752, b+160, 141216, b+144, 3108336, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
v:
	P = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 == 7 {
		goto w
	}
	n = P
x:
	if n == 0 {
		o = P
		goto y
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a2
y:
	if o == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(v)>>16) != o {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Q = c + a3
	R = v & 65535
	S = R << 3
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	cs = *(*float64)(unsafe.Add(a, uint32(Q+S+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cs
z:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	aq = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	Fn9870(m, b+688, b+112, b+96, b+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	T = 0
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ca == 7 {
		goto A
	}
	p = T
B:
	if p == 0 {
		q = T
		goto C
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = a6
C:
	if q == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[51])))
	if int32(uint32(w)>>16) != q {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	U = c + a7
	V = w & 65535
	W = V << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	cu = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cu
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = au
	av = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = av
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ch
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		m.G0 = b + 2864
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(ci)
	goto m
d:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	Fn9162(m, b+688, b+544, 245184, 3107832)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto o
u:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ac
	ad = 4635892866424504320
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ad
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	Fn9906(m, b+640, b+464, b+448)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(ae+-1) {
		goto D
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+640))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto b
	}
E:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bq
	B = 0
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if br == 7 {
		goto F
	}
	g = B
G:
	if g == 0 {
		h = B
		goto H
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aL
H:
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if h == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[52])))
	if int32(uint32(s)>>16) != h {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	C = c + aM
	D = s & 65535
	E = D << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bt
	cl = *(*float64)(unsafe.Add(a, uint32(C+E+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cl
I:
	af = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ag
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ah
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	Fn9870(m, b+736, b+400, b+384, b+368)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if bs == 0 {
		goto J
	}
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	Fn9166(m, b+720, b+352, 141216, b+336, 3107976, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = 0
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto K
	}
	i = F
L:
	if i == 0 {
		j = F
		goto M
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aQ
M:
	if j == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[53])))
	if int32(uint32(t)>>16) != j {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	G = c + aR
	H = t & 65535
	I = H << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	cn = *(*float64)(unsafe.Add(a, uint32(G+I+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cn
N:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	J = c + l1
	al = int64(*(*uint8)(unsafe.Add(a, uint32(J)+144)))
	co = *(*float64)(unsafe.Add(a, uint32(J)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	bG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	Fn10157(m, b+688, b+304, 237912, 3108120)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn10157(m, b+704, b+288, 141216, 3108192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bN
	Fn9876(m, b+688, b+272, b+256, b+240, b+224)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto v
p:
	if ab == 0 {
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	aI = Fn10003(m, b+480)
	a = m.M
	if aI == 0 {
		goto b
	}
	goto e
D:
	if ae == 0 {
		goto b
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	aK = Fn10003(m, b+432)
	a = m.M
	if aK == 0 {
		goto b
	}
	goto E
F:
	g = base.I32_trunc_sat_f64_u(ck)
	goto G
j:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	Fn9162(m, b+688, b+416, 269696, 3107904)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto I
J:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	i = base.I32_trunc_sat_f64_u(cm)
	goto L
k:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	Fn9162(m, b+688, b+320, 245448, 3108048)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto N
q:
	k = base.I32_trunc_sat_f64_u(cp)
	goto r
f:
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	Fn9162(m, b+688, b+208, 269720, 3108264)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto t
w:
	n = base.I32_trunc_sat_f64_u(cr)
	goto x
g:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	Fn9162(m, b+688, b+128, 269784, 3108408)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto z
A:
	p = base.I32_trunc_sat_f64_u(ct)
	goto B
h:
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	Fn9162(m, b+688, b+64, 245008, 3108480)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, ay, az, aA, aB, x, c, y, aC, i, n, aD, d, z, aE int32
	var aF, aG, aH, aI, o, A, B, s, aJ, aK, aL, C, aM, D, t, aN int32
	var aO, aP, aQ, aR, aS, aT, E, j, aU, p, u, aV, F, G, H, I int32
	var aW, aX, aY, J, k, aZ, q, v, a0, K, L, N, O, a1, a2, a3 int32
	var P, l, a4, r, w, a5, Q, R, S, T, a6, a7, a8, a9, ba, bb int32
	var bc int32
	var e, U, bd, be, bf, bg, V, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var W, bq, br, bs, bt, X, bu, bv, bw, bx, by, bz, bA, Y, Z, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, aa, ab, bN, bO, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, ac, ad, f int64
	var ae, b3, b4, b5, af, b6, b7, b8, b9, ca, cb, cc, cd, ag, ah, g int64
	var ai, ce, cf, cg, aj, ch, ci, cj, ck, cl, cm, cn, co, ak, al, h int64
	var am, cp, cq, cr, an, cs, ct, cu, cv int64
	var ao, ap, aq, cw, ar, as, cx, at, au, av, aw, cy, cz, cA, cB, cC float64
	var cD float64
	ax = m.G0
	b = ax - 2944
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+880)) < 131073 {
		goto f
	}
	Fn8678(m, b+880)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(U+-1) {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 901664)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bg
	Fn8752(m, b+864, b+576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn10106(m, x, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+y))) = x
	aq = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aq
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	bh = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	Fn9212(m, b+2928, b+560, b+544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	i = b + 800
	n = b + 528
	aD = m.G0
	d = aD - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if z == 6 {
		goto r
	}
	if z != 33 {
		goto s
	}
	bm = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	Fn8721(m, d+32, d+16)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	Fn8779(m, i, d)
	a = m.M
i:
	m.G0 = d + 48
	W = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(W+-1) {
		goto t
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+800))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto j
	}
k:
	Fn10017(m, 42, 243880)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if U == 0 {
		goto h
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	aA = Fn10003(m, b+592)
	a = m.M
	if aA == 0 {
		goto h
	}
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	cw = *(*float64)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+base.I32_trunc_sat_f64_u(cw))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[54]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aG)>>4) & 1)
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto i
j:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bt
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aq
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	Fn9894(m, b+848, b+496, b+480, b+464, b+448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	o = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if o < 6 {
		goto b
	}
	if o&2147483519 == 67 {
		goto b
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+848))
	A = 0
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cx) != A) == A {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	at = *(*float64)(unsafe.Add(a, uint32(l3)))
	au = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if Z != 1 {
		goto u
	}
	if Y != 1 {
		goto c
	}
	if base.F64_ne(au, at) != 0 {
		goto c
	}
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aR == 0 {
		goto v
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b2
	ac = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	Fn8869(m, b+2928, b+224, b+208, b+192)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b4
	aT = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aT == 0 {
		goto w
	}
	E = 0
	cy = *(*float64)(unsafe.Add(a, uint32(b)+864))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if b5 == 7 {
		goto x
	}
	j = E
y:
	if j == 0 {
		p = E
		goto z
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	p = aU
z:
	if p == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[55])))
	if int32(uint32(u)>>16) != p {
		goto l
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+856))
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	F = c + aV
	G = u & 65535
	H = 3
	I = G << (uint(H) % 32)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(F+I+u&65528)+8)) = cz
	*(*uint8)(unsafe.Add(a, uint32(F+G+I&524224))) = uint8(af)
	if uint32(base.I32_wrap_i64(af)) < uint32(H) {
		goto m
	}
	Fn10056(m, j)
	a = m.M
m:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	ag = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	ah = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	Fn8869(m, b+2928, b+144, b+128, b+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cf
	aY = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aY == 0 {
		goto A
	}
	J = 0
	cA = *(*float64)(unsafe.Add(a, uint32(l0)))
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cg == 7 {
		goto B
	}
	k = J
C:
	if k == 0 {
		q = J
		goto D
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	q = aZ
D:
	if q == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[56])))
	if int32(uint32(v)>>16) != q {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	a0 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	K = c + a0
	L = v & 65535
	N = 3
	O = L << (uint(N) % 32)
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(K+O+v&65528)+8)) = cB
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < uint32(N) {
		goto o
	}
	Fn10056(m, k)
	a = m.M
o:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = co
	ak = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ak
	al = 6
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = al
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	Fn9121(m, b+2928, b+64, b+48, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cq
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if a3 == 0 {
		goto E
	}
	P = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l0)))
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cr == 7 {
		goto F
	}
	l = P
G:
	if l == 0 {
		r = P
		goto H
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	r = a4
H:
	if r == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[57])))
	if int32(uint32(w)>>16) != r {
		goto p
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+856))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	Q = c + a5
	R = w & 65535
	S = 3
	T = R << (uint(S) % 32)
	cD = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(Q+T+w&65528)+8)) = cD
	*(*uint8)(unsafe.Add(a, uint32(Q+R+T&524224))) = uint8(an)
	if uint32(base.I32_wrap_i64(an)) < uint32(S) {
		goto e
	}
	Fn10056(m, l)
	a = m.M
e:
	m.G0 = b + 2944
	return
t:
	if W == 0 {
		goto k
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = br
	aH = Fn10003(m, b+512)
	a = m.M
	if aH == 0 {
		goto k
	}
	goto j
c:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	Fn10157(m, b+832, b+368, 376, 6166680)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = o + -6
	if 27 < uint32(C) {
		goto d
	}
	if int32(1)<<(uint(C)%32)&134217731 == 0 {
		goto d
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	Fn8763(m, b+768, b+352)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if ab != 1 {
		goto I
	}
	if aa != 1 {
		goto b
	}
	if base.F64_eq(av, aw) != 0 {
		goto d
	}
	goto b
u:
	B = base.I32_wrap_i64(Y)
	s = base.I32_wrap_i64(Z)
	if s&-129 != 67 {
		goto J
	}
	if B&-129 == 67 {
		goto K
	}
J:
	if s != B {
		goto c
	}
	if s != 4 {
		goto L
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bE
	aJ = Fn10146(m, b+432, b+416)
	a = m.M
	if aJ != 0 {
		goto c
	}
	goto b
K:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	aK = Fn10130(m, b+400, b+384)
	a = m.M
	if aK != 0 {
		goto b
	}
	goto c
L:
	if base.I32_trunc_sat_f64_u(au) != base.I32_trunc_sat_f64_u(at) {
		goto c
	}
	goto b
d:
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bW
	Fn8763(m, b+752, b+272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	Fn9299(m, b+2928, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
I:
	D = base.I32_wrap_i64(aa)
	t = base.I32_wrap_i64(ab)
	if t&-129 != 67 {
		goto M
	}
	if D&-129 == 67 {
		goto N
	}
M:
	if t != D {
		goto b
	}
	if t != 4 {
		goto O
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	aN = Fn10146(m, b+336, b+320)
	a = m.M
	if aN == 0 {
		goto d
	}
	goto b
N:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	aO = Fn10130(m, b+304, b+288)
	a = m.M
	if aO == 0 {
		goto b
	}
	goto d
O:
	if base.I32_trunc_sat_f64_u(av) == base.I32_trunc_sat_f64_u(aw) {
		goto d
	}
	goto b
E:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 43, 262008)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	j = base.I32_trunc_sat_f64_u(cy)
	goto y
l:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b9
	Fn9166(m, b+2928, b+176, 455248, b+160, 6166752, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto m
B:
	k = base.I32_trunc_sat_f64_u(cA)
	goto C
n:
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ck
	Fn9166(m, b+2928, b+96, 893128, b+80, 6166824, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto o
F:
	l = base.I32_trunc_sat_f64_u(cC)
	goto G
p:
	cs = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cv
	Fn9166(m, b+2928, b+16, 624552, b, 6166896, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, Q, e, d, R, j, c, f, S, T, U, V, W int32
	var X, Y, l, g, Z, n, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD int32
	var h, aE, aF, o, aG, aH, aI, p, q, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, r, i, aR, s, aS, aT, k, aU, aV, aW, t, aX, aY, u, aZ int64
	var a0, v, a1, a2, w, a3, a4, x, a5, a6, y, a7, a8, z, a9, ba int64
	var A, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, E, bj, bk, F int64
	var bl, bm, G, bn, bo, H, bp, bq, I, br, bs, J, bt, bu, K, L int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK float64
	var bL, bM, bN, bO, bP, bQ float64
	_ = Q
	N = m.G0
	b = N - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+576)) < 131073 {
		goto b
	}
	Fn8678(m, b+576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	Q = 0
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	d = Fn10114(m, l1, 28)
	a = m.M
	R = Fn10113(m, e+4032, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + j
	f = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_convert_i32_u(R)
	Fn10056(m, d)
	a = m.M
	S = Fn10113(m, e+4034, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(S)
	Fn10056(m, d)
	a = m.M
	T = Fn10113(m, e+4036, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(T)
	Fn10056(m, d)
	a = m.M
	U = Fn10113(m, e+4038, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = base.F64_convert_i32_u(U)
	Fn10056(m, d)
	a = m.M
	V = Fn10113(m, e+4041, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+392)) = base.F64_convert_i32_u(V)
	Fn10056(m, d)
	a = m.M
	W = Fn10113(m, e+4042, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+416)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+408)) = base.F64_convert_i32_u(W)
	Fn10056(m, d)
	a = m.M
	X = Fn10113(m, e+4045, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+432)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+424)) = base.F64_convert_i32_u(X)
	Fn10056(m, d)
	a = m.M
	Y = Fn10113(m, e+4046, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+440)) = base.F64_convert_i32_u(Y)
	Fn10056(m, d)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	l = 2
	Fn9120(m, b+544, l)
	a = m.M
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	g = j + base.I32_trunc_sat_f64_u(bv)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Z)
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	if n != 0 {
		goto d
	}
	aa = Fn10115(m, 481264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aa)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	aG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aI
	Fn9394(m, b+480, b+432, 2293872, b+416)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	q = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = p
	aL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	Fn9304(m, b+480, b+400, b+384, b+368)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn10113(m, e+4052, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto f
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	Fn9166(m, b+560, b+352, 6328, b+336, 4331544, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bw
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	aR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	Fn9881(m, b+512, b+320, b+304)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if s == 0 {
		goto c
	}
	if s != 7 {
		goto g
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.I32_trunc_sat_f64_u(bx) == 0 {
		goto c
	}
g:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aT
	Fn10157(m, b+480, b+288, 178600, 4331616)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = k
	aU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	by = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*uint8)(unsafe.Add(a, uint32(c)+384)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+376)) = by
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	Fn10157(m, b+480, b+272, 178848, 4331688)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+480))
	t = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+264)) = bz
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto i
	}
	Fn10056(m, d)
	a = m.M
i:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn10157(m, b+480, b+256, 179096, 4331760)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+480))
	u = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bA
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto j
	}
	Fn10056(m, d)
	a = m.M
j:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a0
	Fn10157(m, b+480, b+240, 179232, 4331832)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+480))
	v = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bB
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto k
	}
	Fn10056(m, d)
	a = m.M
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn10157(m, b+480, b+224, 179528, 4331904)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+480))
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+160)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+152)) = bC
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto l
	}
	Fn10056(m, d)
	a = m.M
l:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a4
	Fn10157(m, b+480, b+208, 216848, 4331976)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+480))
	x = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+352)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+344)) = bD
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto m
	}
	Fn10056(m, d)
	a = m.M
m:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a6
	Fn10157(m, b+480, b+192, 180392, 4332048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+480))
	y = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+176)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+168)) = bE
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	Fn10157(m, b+480, b+176, 182584, 4332120)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+480))
	z = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(c)+312)) = bF
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto o
	}
	Fn10056(m, d)
	a = m.M
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	Fn10157(m, b+480, b+160, 182736, 4332192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+480))
	A = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+328)) = bG
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto p
	}
	Fn10056(m, d)
	a = m.M
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	Fn10157(m, b+480, b+144, 182800, 4332264)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	B = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+136)) = bH
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto q
	}
	Fn10056(m, d)
	a = m.M
q:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be
	Fn10157(m, b+480, b+128, 183224, 4332336)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+480))
	C = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = bI
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto r
	}
	Fn10056(m, d)
	a = m.M
r:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	Fn10157(m, b+480, b+112, 183536, 4332408)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(D)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = bJ
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto s
	}
	Fn10056(m, d)
	a = m.M
s:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	Fn10157(m, b+480, b+96, 185856, 4332480)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+480))
	E = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(c)+280)) = bK
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto t
	}
	Fn10056(m, d)
	a = m.M
t:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	Fn10157(m, b+480, b+80, 186576, 4332552)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+296)) = bL
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto u
	}
	Fn10056(m, d)
	a = m.M
u:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	Fn10157(m, b+480, b+64, 134064, 4332624)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+480))
	G = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(c)+120)) = bM
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto v
	}
	Fn10056(m, d)
	a = m.M
v:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn10157(m, b+480, b+48, 188632, 4332696)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+480))
	H = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+216)) = bN
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto w
	}
	Fn10056(m, d)
	a = m.M
w:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	Fn10157(m, b+480, b+32, 195712, 4332768)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+480))
	I = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(c)+200)) = bO
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto x
	}
	Fn10056(m, d)
	a = m.M
x:
	br = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn10157(m, b+480, b+16, 195976, 4332840)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(b)+480))
	J = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+240)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+232)) = bP
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto y
	}
	Fn10056(m, d)
	a = m.M
y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bu
	Fn10157(m, b+480, b, 196040, 4332912)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	K = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+248)) = bQ
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto z
	}
	Fn10056(m, d)
	a = m.M
z:
	aA = Fn10113(m, e+4040, d)
	a = m.M
	aB = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = base.F64_convert_i32_u(aA)
	Fn10056(m, d)
	a = m.M
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	m.G0 = b + 2624
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(n)
	goto e
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, T, U, k, r, s, V, e, t, u, W, v, w, l, X int64
	var Y, Z, aa, ab, ac, i, ad, ae, af, ag, ah, ai, x, aj, ak, al int64
	var am, an, ao, ap, y, d, z, A, aq, ar, as, at, B, au, av, aw int64
	var ax, ay, az, C int64
	var aA, b, D, E, aB, aC, F, aD, j, aE, aF, aG, G, aH, aI, aJ int32
	var aK, aL, aM, n, H, aN, I, J, K, aO, o, aP, aQ, p, aR, L int32
	var q, aS, aT, aU, N, aV, g, aW, O, aX, P, Q, aY, aZ int32
	var a0, h, a1, a2, R, S float64
	_ = aF
	c = 0
	aA = m.G0
	b = aA - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if D != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= aB {
		goto k
	}
	k = -2251799813685248
l:
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aG + E
	V = int64(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[59]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = V
	a0 = *(*float64)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	Fn10157(m, b+288, b+168, 3152, 4777296)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	aI = *(*int32)(unsafe.Add(a, _consts[24]))
	h = *(*float64)(unsafe.Add(a, uint32(b)+288))
	t = *(*int64)(unsafe.Add(a, uint32(b)+296))
	u = t + -1
	if 3 < uint64(u) {
		goto c
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto m
	}
	v = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(v) {
		goto n
	}
	w = v
o:
	l = w
f:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	Fn9927(m, b+352, 2, aI+7352, b+152, E, b+136, b+120, 1, b+232)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn9870(m, b+216, b+104, b+88, b+72)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9115(m, b+336, b+56)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = x
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aM != 1 {
		p = 0
		goto p
	}
q:
	n = l1 + 64
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = H
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if aN == H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if aj == 38 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 1
u:
	o = n
v:
	ak = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	aP = *(*int32)(unsafe.Add(a, _consts[25]))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aQ == 1 {
		goto r
	}
	p = aP
p:
	am = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	Fn9150(m, b+304, b+40, b+24, p)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	q = L + base.I32_trunc_sat_f64_u(a2)
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aS) < 3 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 2 < uint32(aT) {
		goto x
	}
w:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
b:
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if 1 < uint64(A+-1) {
		goto y
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+184))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto g
	}
h:
	au = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = ax
	g = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if g == 0 {
		goto d
	}
	aW = 0
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	if O == aW {
		goto d
	}
	if uint32(g) < uint32(O) {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, _consts[27]))
	P = int32(uint32(g) >> 5)
	Q = aX + P&134217472 + P&224
	ay = *(*int64)(unsafe.Add(a, uint32(Q)))
	az = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(az^-1) == 0 {
		goto d
	}
z:
	aY = *(*int32)(unsafe.Add(a, _consts[28]))
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(g)>>9)))) = uint8(aZ)
d:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
i:
	m.G0 = b + 400
	return
j:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	if D == 1 {
		goto q
	}
	aD = m.G0
	j = aD - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(j))) = 33554836
	aE = *(*int32)(unsafe.Add(a, _consts[29]))
	aF = Fn9991(m, aE, 33554854, j)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	f = *(*int64)(unsafe.Add(a, uint32(l1+aC)+168))
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
		goto e
	}
	if f&4398046511104 == 0 {
		k = f
		goto l
	}
	F = b + 368
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	goto e
a:
	return
c:
	l = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto f
m:
	if base.F64_ge(h, float64(0)) == 0 {
		goto A
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
A:
	W = Fn9997(m, h)
	a = m.M
	l = W
	goto f
n:
	w = 9221120237041090560
	goto o
s:
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = aO
	goto u
t:
	a1 = *(*float64)(unsafe.Add(a, uint32(n)))
	I = base.I32_trunc_sat_f64_u(a1)
	if I != 0 {
		goto B
	}
	J = 2
C:
	*(*int32)(unsafe.Add(a, _consts[25])) = J
	if I != 0 {
		goto D
	}
	K = l1 + 48
E:
	o = K
	goto v
B:
	J = 1
	goto C
D:
	K = n
	goto E
x:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(L+aU)+16))
	if d == 0 {
		z = 0
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		N = b + 184
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
g:
	if p != 2 {
		goto F
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto i
y:
	if A == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	aV = Fn10003(m, b+8)
	a = m.M
	if aV == 0 {
		goto h
	}
	goto g
F:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto i
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var N, a, O, P, Q, r, R, S, T, U, V, l, s, t, u, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, v, ar, w, d, as, x, at, au, av, aw, ax, ay int32
	var c, y, z, A, B, az, n, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	var aJ, g, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, C, a2, a3, D, E, o, a4, p, a5, a6, a7, h int64
	var a8, a9, ba, bb, bc, bd, be, bf, e, bg, bh, bi, bj, F, G, bk int64
	var bl, H, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, i, bI, bJ, bK, I, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, j, bU, bV, bW, bX, bY, J int64
	var f, bZ, K, b0, b1, q, b2, k, L, b3, b4, b5, b6, b7 float64
	N = m.G0
	a = N - 3072
	m.G0 = a
	if 33030144 <= uint32(a+1008) {
		goto c
	}
	O = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(O-(a+1008)) < 131073 {
		goto c
	}
	Fn8678(m, a+1008)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	Q = *(*int32)(unsafe.Add(b, _consts[24]))
	r = Q + 8450
	R = Fn10113(m, r, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(R)
	f = *(*float64)(unsafe.Add(b, uint32(l2)))
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	z = y + -1
	if 3 < uint64(z) {
		goto b
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto h
	}
	B = A
i:
	n = B
d:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = n
	aA = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aF
	Fn9927(m, a+976, 2, r, a+568, l1, a+552, a+536, 1, a+744)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aH
	Fn9115(m, a+960, a+520)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aJ
	Fn10116(m, a+504)
	b = m.M
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = g
	aK = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aL
	U = Fn9956(m, a+488, a+472, 0)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(b, _consts[1]))
	s = l + l1
	t = a + 680
	u = a + 616
k:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aN
	Fn9957(m, a+944, a+456)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aP
	X = Fn9958(m, a+440)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto l
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aR
	Fn9477(m, a+3056, a+424)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aT
l:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aV
	Fn10157(m, a+912, a+408, 183536, 4833960)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aX
	Fn10157(m, a+896, a+392, 111736, 4834032)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = a1
	Fn9900(m, a+928, a+376, a+360)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if C == 0 {
		goto e
	}
	if C != 7 {
		goto m
	}
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.I32_trunc_sat_f64_u(bZ) == 0 {
		goto e
	}
m:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a3
	Fn10157(m, a+3056, a+344, 642008, 4834104)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = D
	Fn10157(m, a+3056, a+328, 368, 4834176)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = o
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = a4
	p = 0
	K = float64(0)
	if o == p {
		q = K
		h = p
		goto f
	}
	if o != 7 {
		goto n
	}
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		q = K
		h = p
		goto f
	}
n:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a6
	Fn10157(m, a+3056, a+312, 139696, 4834248)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	q = b1
	h = a7
f:
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a8
	ag = Fn10129(m, a+296, 469880, 5)
	b = m.M
	if ag != 0 {
		goto o
	}
	k = float64(593128)
	e = 195
p:
	bg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bj
	Fn10157(m, a+3056, a+232, 642312, 4834536)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = F
	bk = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bl
	Fn10157(m, a+3056, a+216, 128032, 4834608)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = H
	L = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = L
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = e
	if e&4294967167 != 67 {
		goto q
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bn
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = e
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bo
r:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bv
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+712))
	bw = *(*int64)(unsafe.Add(b, uint32(a)+720))
	Fn10157(m, a+832, a+168, 642600, 4834968)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = by
	Fn6812(m, a+816, a+152)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if bz&4294967167 != 67 {
		goto s
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bB
t:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(u))) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = bH
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = 4693765729671970816
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 4693766760464121856
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bw
	*(*float64)(unsafe.Add(b, uint32(a)+648)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 4693765867110924288
	bI = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(t))) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 4693767241500459008
	v = 7
	Fn10143(m, a+3056, v, a+600)
	b = m.M
	b4 = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	b5 = *(*float64)(unsafe.Add(b, uint32(s)+uint32(_consts[61])))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[62]))))
	w = 5
	Fn9120(m, a+784, w)
	b = m.M
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+784))
	d = l + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(ar)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(H)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(bK)
	as = 195
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(as)
	*(*uint8)(unsafe.Add(b, uint32(d)+20)) = uint8(v)
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = b4
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = L
	*(*int64)(unsafe.Add(b, uint32(d)+40)) = 4693767447658889216
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = b5
	*(*int64)(unsafe.Add(b, uint32(d)+56)) = 0
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(w)
	x = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[63])))
	if x != 0 {
		goto u
	}
	at = Fn10115(m, 642648)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+584)) = base.F64_convert_i32_u(at)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	bL = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bN
	Fn9394(m, a+3056, a+120, 2395752, a+104)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bT
	Fn9870(m, a+3056, a+88, a+72, a+56)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = j
	bU = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	aw = Fn9956(m, a+40, a+24, 0)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto k
	}
j:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if bW != 0 {
		goto w
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+960))
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto x
	}
w:
	Fn10117(m)
	b = m.M
	bX = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bY
	Fn9116(m, a+3056, a+8)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
x:
	J = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(b, uint32(l0))) = J
	m.G0 = a + 3072
	return
a:
	return
b:
	n = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto d
g:
	if base.F64_ge(f, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	az = Fn9997(m, f)
	b = m.M
	n = az
	goto d
h:
	B = 9221120237041090560
	goto i
o:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ba
	Fn10157(m, a+864, a+280, 642008, 4834320)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bc
	Fn10157(m, a+848, a+264, 368, 4834392)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = be
	Fn10157(m, a+3056, a+248, 3152, 4834464)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	k = b2
	e = bf
	goto p
q:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bq
	Fn9072(m, a+712, a+200)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bs
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = e
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bt
	Fn9072(m, a+712, a+184)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto r
s:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bD
	Fn9072(m, a+3056, a+136)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto t
u:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(x)
	goto v
}
func Fn7257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, d, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var c, n, aI, f, aJ, aK, aL, aM, o, aN, aO, aP, aQ, aR, aS, aT int64
	var aU, p, q, aV, r, s, g, aW, aX, t, aY, aZ, u, a0, h, a1 int64
	var a2, a3, a4, v, a5, a6, w, a7, i, a8, a9, ba, bb, x, bc, bd int64
	var y, be, j, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, k int64
	var br, bs, z, bt, bu, A, bv, bw, B, C, bx, by, bz, bA, D, bB int64
	var bC, bD, bE, E, F, G, H, I, J, K, e, L, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, N, O, bS, P, Q, bT, R, S, bU, T, U, bV, V, l, W float64
	var X, Y, Z, aa, bW float64
	ab = m.G0
	b = ab - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1168) {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+1168)) < 131073 {
		goto h
	}
	Fn8678(m, b+1168)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	c = 0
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
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	d = ae + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = n
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aI
	Fn10157(m, b+1136, b+704, 107328, 2925168)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	Fn9870(m, b+992, b+688, b+672, b+656)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(o+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+992))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto i
	}
j:
	bS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bS
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	Fn10157(m, b+3216, b+592, 98952, 2925240)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = r
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aX
	Fn9870(m, b+960, b+576, b+560, b+544)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(t+-1) {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+960))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto d
	}
p:
	V = float64(98992)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = V
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	Fn10157(m, b+3216, b+432, 111736, 2925528)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	k = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = l
	if 1 < uint64(k+-1) {
		goto r
	}
	W = float64(0)
	if base.F64_gt(l, W)|base.F64_lt(l, W) != 1 {
		goto e
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(z+-1) {
		goto s
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) != 1 {
		goto f
	}
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aE == 0 {
		goto u
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	Fn9166(m, b+3216, b+208, 97528, b+192, 2925672, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aG == 0 {
		goto v
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	Fn10004(m, l0, b+176, b+160)
	a = m.M
b:
	m.G0 = b + 3232
	return
a:
	return
u:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai == 0 {
		goto w
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	Fn10004(m, l0, b+624, b+608)
	a = m.M
	goto b
n:
	if o == 0 {
		goto j
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aO
	ah = Fn10003(m, b+640)
	a = m.M
	if ah == 0 {
		goto j
	}
	goto i
w:
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
d:
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bT
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = u
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	Fn10157(m, b+1088, b+512, 103912, 2925312)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	Fn9870(m, b+928, b+496, b+480, b+464)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(v+-1) {
		goto x
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+928))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) != 1 {
		goto g
	}
y:
	V = float64(98528)
	goto q
o:
	if t == 0 {
		goto d
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aZ
	al = Fn10003(m, b+528)
	a = m.M
	if al != 0 {
		goto p
	}
	goto d
g:
	bU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = bU
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a7
	Fn10157(m, b+1056, b+400, 97880, 2925384)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bb
	Fn9870(m, b+896, b+384, b+368, b+352)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(x+-1) {
		goto z
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+896))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto k
	}
	goto c
x:
	if v == 0 {
		goto g
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	ao = Fn10003(m, b+448)
	a = m.M
	if ao != 0 {
		goto y
	}
	goto g
k:
	bV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bV
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	be = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	Fn10157(m, b+1024, b+320, 182800, 2925456)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	Fn9870(m, b+1008, b+304, b+288, b+272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au == 0 {
		goto A
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	Fn10004(m, l0, b+256, b+240)
	a = m.M
	goto b
z:
	if x == 0 {
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bd
	ar = Fn10003(m, b+336)
	a = m.M
	if ar == 0 {
		goto c
	}
	goto k
A:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 0
	goto c
r:
	if k == 0 {
		goto e
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	aw = Fn10003(m, b+416)
	a = m.M
	if aw != 0 {
		goto c
	}
	goto e
f:
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(A+-1) {
		goto B
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto l
	}
m:
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	Fn10157(m, b+3216, b+96, 97528, 2925600)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	D = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = bW
	if D&4294967167 != 67 {
		goto C
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bC
D:
	E = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4686488268366151680
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4686514931523125248
	Fn10143(m, b+3216, 3, b+784)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = I
	J = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = J
	K = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = K
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	L = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn9118(m, b+768, b+64, b+48, b+32, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bG
	Fn10015(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if z == 0 {
		goto f
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	ax = Fn10003(m, b+224)
	a = m.M
	if ax != 0 {
		goto t
	}
	goto f
l:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto E
	}
	B = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	Fn10004(m, l0, b+128, b+112)
	a = m.M
	goto b
B:
	if A == 0 {
		goto m
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	ay = Fn10003(m, b+144)
	a = m.M
	if ay == 0 {
		goto m
	}
	goto l
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
C:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	Fn9072(m, b+832, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
v:
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto b
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var I, b, J, K, L, N, O, P, Q, R, S, T, U, g, e, V int32
	var W, X, h, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq int32
	var c, ar, as, k, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var l, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3, a4, a5, a6, a7, i int64
	var n, o, a8, a9, p, ba, bb, j, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, q, r, bo, bp, bq, br, bs, bt, bu, bv, s, t int64
	var bw, bx, u, v, by, bz, bA, bB, bC, bD, w, bE, bF, bG, bH, x int64
	var y, bI, bJ, bK, bL, bM, bN, bO, bP, d, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int64
	var z, A, B, b8, b9, C, D, E, ca, F, G, H float64
	_ = ao
	I = m.G0
	b = I - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1152) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+1152)) < 131073 {
		goto d
	}
	Fn8678(m, b+1152)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	c = 0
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
	ar = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = as
	Fn10157(m, b+1136, b+800, 97256, 4461144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(k+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 37
	B = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = B
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	e = g + l2
	l = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aV
	Fn10157(m, b+1104, b+768, 438688, 4461432)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aZ
	Fn10157(m, b+1072, b+752, 97256, 4461504)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a7
	Fn9933(m, b+976, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if i == 0 {
		goto l
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	h = base.I32_trunc_sat_f64_u(b9)
	if i != 7 {
		goto e
	}
	if h != 0 {
		goto e
	}
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y == 0 {
		goto m
	}
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a9
	Fn10004(m, l0, b+208, b+192)
	a = m.M
b:
	m.G0 = b + 3200
	return
a:
	return
c:
	O = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if O != 9 {
		goto n
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aw
	Fn8799(m, b+1120, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
o:
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aA
	Fn10157(m, b+1040, b+144, 439728, 4461288)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aC
	Fn10157(m, b+1008, b+128, 451688, 4461360)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	Fn7542(m, b+992, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U == 0 {
		goto p
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
j:
	if k == 0 {
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = au
	N = Fn10003(m, b+784)
	a = m.M
	if N != 0 {
		goto k
	}
	goto c
n:
	ax = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn10157(m, b+1120, b+176, 46288, 4461216)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
e:
	p = i & 4294967295
	if p != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(g+h)))
	C = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = C
	E = C
r:
	if base.F64_eq(E, float64(1)) != 0 {
		goto f
	}
g:
	bk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bl
	Fn10157(m, b+912, b+640, 437744, 4461576)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bn
	q = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	bo = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	Fn9878(m, b+1120, b+624, b+608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	Fn9878(m, b+912, b+592, b+576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bv
	s = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	bw = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bx
	Fn9878(m, b+1088, b+560, b+544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = v
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	Fn9878(m, b+912, b+528, b+512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bB
	if p != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(g+h)))
	F = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = F
	H = F
t:
	if base.F64_eq(H, float64(5)) != 0 {
		goto h
	}
i:
	bO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bP
u:
	an = *(*int32)(unsafe.Add(a, _consts[24]))
	ao = Fn10113(m, an+4724, l2)
	a = m.M
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	Fn7546(m, b+912, b+384, l2, b+368, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto v
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b5
	Fn10004(m, l0, b+272, b+256)
	a = m.M
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = B
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bd
	ca = *(*float64)(unsafe.Add(a, uint32(e)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ca
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab == 0 {
		goto w
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bh
	Fn10004(m, l0, b+240, b+224)
	a = m.M
	goto b
x:
	if base.I32_wrap_i64(j) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(D) != 1 {
		goto g
	}
	goto f
q:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bb
	Fn9872(m, b+912, b+656)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = j
	bc = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bc
	D = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if j != 1 {
		goto x
	}
	E = D
	goto r
w:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto b
h:
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	Fn10157(m, b+1024, b+480, 97256, 4461648)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	Fn10157(m, b+1008, b+464, 261248, 4461720)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	y = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = x
	bI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	Fn9878(m, b+992, b+448, b+432)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	Fn9878(m, b+1040, b+416, b+400)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto u
y:
	if base.I32_wrap_i64(w) != 1 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(G) != 5 {
		goto i
	}
	goto h
s:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	Fn9872(m, b+1056, b+496)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	w = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if w != 1 {
		goto y
	}
	H = G
	goto t
v:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto b
}
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, v, as, at, au, av, w, d, f, aw, g int32
	var p, ax, x, y, z, ay, az, aA, A, h, aB, i, q, aC, B, C int32
	var D, aD, E, aE, aF, aG, aH, aI, F, G, aJ, aK, aL, aM, aN, aO int32
	var e, H, j, aP, k, r, aQ, I, J, K, aR, aS, aT, aU, L, l int32
	var aV, n, s, aW, N, O, P, aX, aY, aZ int32
	var c, Q, a0, a1, a2, a3, t, a4, a5, R, a6, a7, a8, a9, ba, bb int64
	var bc, bd, S, T, o, U, V, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, W, bo, bp, bq, X, Y, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, u, bD, Z, bE, bF, bG, aa, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, ab, ac, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, ad, b8, b9, ca, cb, cc, cd, ce, cf int64
	var ae, af, cg, ch, ci, cj, ck, cl, cm, cn int64
	var ag, ah, co, ai, aj, cp, cq, cr, cs, ct, cu, ak, cv, cw, al, am float64
	var cx, cy float64
	an = m.G0
	b = an - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+880)) < 131073 {
		goto d
	}
	Fn8678(m, b+880)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	c = 0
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
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(Q+-1) {
		goto n
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto e
	}
b:
	cm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	m.G0 = b + 2928
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	Fn10157(m, b+864, b+576, 136208, 3391656)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if t == 0 {
		goto c
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+864))
	v = base.I32_trunc_sat_f64_u(co)
	if t != 7 {
		goto p
	}
	if v == 0 {
		goto c
	}
p:
	if base.I32_wrap_i64(t) != 72 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(as+v)))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(at)
r:
	R = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(R+-1) {
		goto s
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto f
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aM == 0 {
		goto o
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	Fn9166(m, b+720, b+224, 136208, b+208, 3392088, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aO
t:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bR
	H = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto u
	}
	j = H
v:
	if j == 0 {
		k = H
		goto w
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = aP
w:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[64])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	I = e + aQ
	J = r & 65535
	K = J << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	cw = *(*float64)(unsafe.Add(a, uint32(I+K+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cw
x:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bX
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	Fn9878(m, b+816, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	Fn9876(m, b+720, b+144, b+128, b+112, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ad+-1) {
		goto y
	}
	al = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto h
	}
	goto b
n:
	if Q == 0 {
		goto b
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	aq = Fn10003(m, b+592)
	a = m.M
	if aq == 0 {
		goto b
	}
	goto e
q:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a5
	Fn9872(m, b+848, b+560)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto r
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a9
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ba == 7 {
		goto z
	}
	f = w
A:
	if f == 0 {
		g = w
		goto B
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aw
B:
	if g == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[65])))
	if int32(uint32(p)>>16) != g {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + ax
	y = p & 65535
	z = y << 3
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bb
	cq = *(*float64)(unsafe.Add(a, uint32(x+z+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cq
C:
	S = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	U = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = U
	V = 4688800816197271552
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = be
	Fn9876(m, b+704, b+512, b+496, b+480, b+464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if aA == 2 {
		goto D
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	A = 0
	cr = *(*float64)(unsafe.Add(a, uint32(l2)))
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bi == 7 {
		goto E
	}
	h = A
F:
	if h == 0 {
		i = A
		goto G
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = aB
G:
	if i == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[66])))
	if int32(uint32(q)>>16) != i {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	B = d + aC
	C = q & 65535
	D = C << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	cs = *(*float64)(unsafe.Add(a, uint32(B+D+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cs
H:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	E = d + l1
	ct = *(*float64)(unsafe.Add(a, uint32(E)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ct
	W = int64(*(*uint8)(unsafe.Add(a, uint32(E)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	Fn10157(m, b+768, b+432, 234480, 3391872)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bq
	Fn10157(m, b+752, b+416, 136208, 3391944)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	br = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	Fn9878(m, b+736, b+400, b+384)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bv
	Fn9876(m, b+720, b+368, b+352, b+336, b+320)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
D:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bC
	Fn10157(m, b+720, b+304, 136208, 3392016)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = u
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bD
	if u == 0 {
		goto k
	}
	if u != 7 {
		goto I
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto k
	}
I:
	F = 0
	G = Fn10106(m, F, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+G))) = F
	ak = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ak
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	Fn9212(m, b+720, b+288, b+272)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = ak
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	Fn9893(m, b+720, b+256, b+240)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = d
	goto t
s:
	if R == 0 {
		goto c
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	av = Fn10003(m, b+544)
	a = m.M
	if av == 0 {
		goto c
	}
	goto f
z:
	f = base.I32_trunc_sat_f64_u(cp)
	goto A
i:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	Fn9162(m, b+720, b+528, 244760, 3391728)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto C
E:
	h = base.I32_trunc_sat_f64_u(cr)
	goto F
j:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	Fn9162(m, b+720, b+448, 245448, 3391800)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto H
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	j = base.I32_trunc_sat_f64_u(cv)
	goto v
g:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	Fn9162(m, b+720, b+192, 244976, 3392160)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto x
h:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cb
	L = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cc == 7 {
		goto J
	}
	l = L
K:
	if l == 0 {
		n = L
		goto L
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = aV
L:
	if n == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[67])))
	if int32(uint32(s)>>16) != n {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	N = e + aW
	O = s & 65535
	P = O << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	cy = *(*float64)(unsafe.Add(a, uint32(N+P+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cy
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cl
	Fn9876(m, b+720, b+48, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
y:
	if ad == 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	aU = Fn10003(m, b+80)
	a = m.M
	if aU == 0 {
		goto b
	}
	goto h
J:
	l = base.I32_trunc_sat_f64_u(cx)
	goto K
l:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	Fn9162(m, b+720, b+64, 244976, 3392232)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, T, U, e, V, f, W, g, d, X, r, i, Y, s, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, t, u, an int32
	var v, w, ao, ap, aq, ar, as, at, au, av, aw, x, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var c, y, aL, aM, aN, z, A, aO, aP, aQ, aR, B, aS, j, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, C, a1, a2, a3, a4, a5, D, a6, a7, a8 int64
	var E, a9, k, ba, bb, bc, bd, F, be, bf, bg, G, l, bh, H, n int64
	var bi, I, J, bj, bk, p, bl, bm, bn, q, bo, h, K, L, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, N, O, bz, bA, P, Q, bB, bC int64
	var bD, bE, bF, bG, o, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, R int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1 float64
	S = m.G0
	b = S - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+1008)) < 131073 {
		goto b
	}
	Fn8678(m, b+1008)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	e = Fn10114(m, l1, 5)
	a = m.M
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	W = Fn10113(m, f+2559, V)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + g
	X = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(W)
	Fn10056(m, e)
	a = m.M
	r = 2
	Fn9120(m, b+976, r)
	a = m.M
	bT = *(*float64)(unsafe.Add(a, uint32(b)+976))
	i = g + base.I32_trunc_sat_f64_u(bT)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	if s != 0 {
		goto e
	}
	Z = Fn10115(m, 427272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(Z)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = y
	aL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aN
	Fn9394(m, b+992, b+624, 2251608, b+608)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	A = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aR
	Fn9304(m, b+992, b+592, b+576, b+560)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = B
	aS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aS
	if base.I32_wrap_i64(B) == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	Fn9166(m, b+752, b+544, 6328, b+528, 3672888, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aW
	ad = Fn10113(m, f+2570, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto h
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	Fn9166(m, b+992, b+512, 3120, b+496, 3674544, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn10113(m, f+2572, e)
	a = m.M
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ag)
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = C
	Fn9166(m, b+752, b+480, 427456, b+464, 3674688, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a5
	ai = Fn10113(m, f+2573, e)
	a = m.M
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ai)
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	Fn9166(m, b+752, b+448, 427520, b+432, 3674976, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = E
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a9
	if base.I32_wrap_i64(E) == 0 {
		goto i
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	Fn9166(m, b+752, b+416, 427536, b+400, 3675048, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bd
	al = Fn10113(m, f+2571, e)
	a = m.M
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(al)
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = F
	Fn9166(m, b+752, b+384, 318752, b+368, 3675192, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(t)
	u = g + t
	G = int64(*(*uint8)(unsafe.Add(a, uint32(u)+576)))
	bU = *(*float64)(unsafe.Add(a, uint32(u)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bU
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	bh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn9881(m, b+896, b+352, b+336)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(v)
	w = g + v
	H = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1728)))
	bV = *(*float64)(unsafe.Add(a, uint32(w)+1720))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = bV
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bi
	Fn9881(m, b+880, b+320, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = bW
	I = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(I)
	if uint32(base.I32_wrap_i64(I)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	J = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if J == 0 {
		goto c
	}
	if J != 7 {
		goto k
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(bX) == 0 {
		goto c
	}
k:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	Fn10157(m, b+752, b+288, 216848, 3675264)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	bl = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bl
	bY = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bY
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto l
	}
	Fn10056(m, e)
	a = m.M
l:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	Fn10157(m, b+752, b+272, 183536, 3675336)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = q
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bo
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bZ
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto m
	}
	Fn10056(m, e)
	a = m.M
m:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	Fn9311(m, b+752, b+256, b+240)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	L = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = b0
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto n
	}
	Fn10056(m, e)
	a = m.M
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bq
	as = Fn10113(m, f+2574, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if at == 0 {
		goto o
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn9166(m, b+864, b+224, 427544, b+208, 3675408, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	Fn10157(m, b+752, b+192, 6328, 3675480)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn9551(m, b+752, b+176)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	x = 0
	ax = Fn10113(m, f+2575, x)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ax)
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	ay = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(b1))+12))
	if ay == x {
		goto p
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn10157(m, b+800, b+160, 97256, 3675552)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn9870(m, b+832, b+144, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if aC == 0 {
		goto q
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	Fn9166(m, b+816, b+48, 427536, b+32, 3675624, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn9166(m, b+752, b+16, 6328, b, 3675696, 1)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
		m.G0 = b + 3056
		return
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(s)
	goto f
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96968)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10017(m, 42, 96824)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn8733(m, b+832, b+96, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, ac, aZ, ad, a0, a1, a2, l, ae, a3, a4, a5, af, w, a6, ag int64
	var a7, a8, a9, ba, bb, ah, bc, bd, be, bf, ai, aj, ak, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, al, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, am, j, bz, bA, bB, bC, bD, n, an, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, ao, bN, bO, bP, bQ, bR int64
	var bS, b, bT, o, bU, e, c, bV, x, y, ap, aq, ar, s, N, as int32
	var at, O, z, bW, P, Q, t, au, d, h, av, q, bX, bY, bZ, b0 int32
	var aw, b1, ax, A, ay, b2, B, C, R, az, aA, aB, aC, S, b3, b4 int32
	var b5, b6, b7, aD, aE, D, aF, b8, u, aG, T, E, b9, U, aH, V int32
	var k, ca, cb, cc, aI, W, cd, ce, cf, v, aJ, cg, F, aK, ch, G int32
	var X, aL, aM, aN, aO, H, ci, aP, aQ, cj, aR, ck, cl, cm int32
	var cn, r, I, aS, Y, aT, J, f, Z, aU, K, aV, aW, aa, co, cp float64
	var cq, p, cr, L, g, aX, ab, aY float64
	i = 0
	bS = m.G0
	b = bS - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT != 0 {
		goto B
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l3))) = ac
B:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = base.I32_wrap_i64(aZ)
	if uint32(o+-92) <= 4294967283 {
		goto C
	}
	bU = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = e + base.I32_trunc_sat_f64_u(cn)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e+(bV-x)+-4)))
	if y < bU {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < ap {
		z = ap
		goto f
	}
	if 83 <= uint32(o) {
		goto D
	}
	s = 1
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < N {
		goto E
	}
	if y < x {
		goto e
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(y-x), base.F64_convert_i32_u(s)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto n
	}
	O = base.I32_trunc_sat_f64_s(r)
F:
	if -1 < O {
		z = O
		goto f
	}
e:
	Fn10017(m, 42, 52488)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn10017(m, 42, 52456)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW != 6 {
		goto G
	}
	P = 0
	Q = Fn10106(m, P, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(Q)
	if z == P {
		E = P
		goto H
	}
	t = o & 255
	au = 0
	d = au
	h = au
I:
	if 80 < t {
		goto J
	}
	if t == 67 {
		goto o
	}
	if base.B2i32(t == 72) == 0 {
		goto p
	}
	I = base.F64_convert_i32_s(d)
	if -1 < d {
		q = d
		goto K
	}
	if base.F64_gt(I, float64(0)) != 0 {
		goto L
	}
	av = 0
M:
	q = av
K:
	if 2147483646 < uint32(q) {
		goto q
	}
	if base.F64_ne(I, base.F64_convert_i32_u(q)) != 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bX) <= uint32(q) {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(q) < uint32(bY) {
		goto N
	}
r:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
h:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
O:
	be = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bf
	K = I
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = K
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	bm = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	Fn9933(m, b+480, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(al+-1) {
		goto P
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto s
	}
	u = h
j:
	aG = d + 1
	if aG < d {
		goto Q
	}
	T = aG
R:
	if T < z {
		d = T
		h = u
		goto I
	}
	E = u
H:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = am
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_s(E)
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn9098(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if E < 1 {
		goto t
	}
	U = e + Q
	aH = 0
	V = aH
	k = aH
S:
	bC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(ca) <= uint32(k) {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cb) <= uint32(k) {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+(V+cc))))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
l:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	W = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if W == 72 {
		goto U
	}
	if W == 81 {
		goto V
	}
	if W != 0 {
		goto W
	}
	Fn10017(m, 42, 66160)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if !(85 <= uint32(o)) {
		s = 2
		goto g
	}
	if !(87 <= uint32(o)) {
		s = 4
		goto g
	}
	if o == 90 {
		goto X
	}
	aq = 8
Y:
	if o == 89 {
		goto Z
	}
	ar = aq
aa:
	s = ar
	goto g
X:
	aq = 4
	goto Y
Z:
	ar = 2
	goto aa
E:
	if y < N*s+x {
		goto e
	}
	z = N
	goto f
n:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ab
	}
	as = 2147483647
ac:
	if base.F64_ne(r, r) != 0 {
		goto ad
	}
	at = as
ae:
	O = at
	goto F
ab:
	as = -2147483648
	goto ac
ad:
	at = 0
	goto ae
G:
	Fn10017(m, 42, 55168)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	aU = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aU
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	Fn9290(m, b+544, b+320, b+304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bb
	K = aU
	goto i
af:
	Y = base.F64_convert_i32_s(d)
	if -1 < d {
		A = d
		goto ag
	}
	if base.F64_gt(Y, float64(0)) != 0 {
		goto ah
	}
	ax = 0
ai:
	A = ax
ag:
	af = 0
	aT = float64(0)
	if base.F64_ne(Y, base.F64_convert_i32_u(A)) != 0 {
		w = af
		Z = aT
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay != -1 {
		S = ay
		goto v
	}
	J = float64(0)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e+(b2-B)+-4)))
	if C < 0 {
		f = J
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < R {
		goto aj
	}
	if C < B {
		f = J
		goto b
	}
	az = C - B
	if 0 <= az {
		aA = az
		goto w
	}
	f = J
b:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	S = base.I32_trunc_sat_f64_s(f)
v:
	if uint32(S) <= uint32(A) {
		w = af
		Z = aT
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+b3+A)+4)))
	w = 1
	Z = base.F64_convert_i32_u(b4)
u:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a6
	K = Y
	goto i
q:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = I
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	Fn9290(m, b+560, b+352, b+336)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto O
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+b0+q<<3)))
	if l == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(l) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	goto h
o:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	aS = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aS
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	Fn9060(m, b+576, b+384, b+368)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	K = aS
	goto i
J:
	if t == 81 {
		goto af
	}
	if base.B2i32(t == 195) == 0 {
		goto p
	}
	goto o
L:
	av = -1
	goto M
a:
	return
ak:
	if l&4398046511104 != 0 {
		aw = b + 544
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
ah:
	ax = -1
	goto ai
w:
	f = base.F64_convert_i32_u(aA)
	goto b
aj:
	if C < R+B {
		f = J
		goto b
	}
	aA = R
	goto w
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto al
	}
	aB = 2147483647
am:
	if base.F64_ne(f, f) != 0 {
		goto an
	}
	aC = aB
ao:
	S = aC
	goto v
al:
	aB = -2147483648
	goto am
an:
	aC = 0
	goto ao
s:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	aa = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = aa
	aD = h + 1
	if -1 < h {
		D = h
		goto ap
	}
	if base.F64_gt(aa, float64(0)) != 0 {
		goto aq
	}
	aE = 0
ar:
	D = aE
ap:
	if aD < h {
		goto as
	}
	aF = aD
at:
	if 2147483646 < uint32(D) {
		goto y
	}
	if base.F64_ne(aa, base.F64_convert_i32_u(D)) != 0 {
		goto y
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	Fn10112(m, Q, D, b+144)
	a = m.M
au:
	u = aF
	goto j
P:
	if al == 0 {
		u = h
		goto j
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	b7 = Fn10003(m, b+208)
	a = m.M
	if b7 == 0 {
		u = h
		goto j
	}
	goto s
aq:
	aE = -1
	goto ar
as:
	aF = 2147483647
	goto at
y:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn9292(m, b+544, b+192, b+176, b+160)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto au
Q:
	T = 2147483647
	goto R
t:
	m.G0 = b + 624
	return
k:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	goto l
T:
	if n&4398046511104 != 0 {
		aI = b + 544
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
c:
	aR = k + 1
	if E != aR {
		V = V + 8
		k = aR
		goto S
	}
	goto t
W:
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(k)
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	Fn9292(m, b+544, b+32, b+16, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
V:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if bI != 1 {
		goto av
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+560))
	p = cp
aw:
	cr = *(*float64)(unsafe.Add(a, uint32(b)+576))
	v = e + base.I32_trunc_sat_f64_u(cr)
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aJ != -1 {
		H = aJ
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aK = cg - F + e
	ch = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ch&2147483647 == 2147483646 {
		H = 0
		goto m
	}
	L = float64(0)
	G = *(*int32)(unsafe.Add(a, uint32(aK+-4)))
	if G < 0 {
		g = L
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < X {
		goto ax
	}
	if G < F {
		g = L
		goto d
	}
	aL = G - F
	if 0 <= aL {
		aM = aL
		goto z
	}
	g = L
d:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto A
	}
	H = base.I32_trunc_sat_f64_s(g)
m:
	if uint32(H) <= uint32(k) {
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
az:
	*(*uint8)(unsafe.Add(a, uint32(e+(k+ci)+4))) = uint8(aQ)
	goto c
U:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	co = *(*float64)(unsafe.Add(a, uint32(b)+576))
	Fn10112(m, base.I32_trunc_sat_f64_u(co), k, b+48)
	a = m.M
	goto c
av:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ce != 1 {
		goto aA
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
aB:
	cq = *(*float64)(unsafe.Add(a, uint32(b)+544))
	p = cq
	goto aw
aA:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	Fn9062(m, b+544, b+64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto aB
z:
	g = base.F64_convert_i32_u(aM)
	goto d
ax:
	if G < X+F {
		g = L
		goto d
	}
	aM = X
	goto z
A:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aC
	}
	aN = 2147483647
aD:
	if base.F64_ne(g, g) != 0 {
		goto aE
	}
	aO = aN
aF:
	H = aO
	goto m
aC:
	aN = -2147483648
	goto aD
aE:
	aO = 0
	goto aF
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aP = 0
		goto aG
	}
	aX = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aX)), p)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto aH
	}
	aY = ab
aI:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
aG:
	aQ = aP
	goto az
aH:
	aY = base.F64_add(ab, aX)
	goto aI
}
func Fn9073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, F, g, a8, a9, ba, bb, bc, bd, be, bf, T, U, bg, bh, V int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, W, br, bs, bt, X, bu, bv int64
	var bw, Y, bx, by, bz, Z, bA, bB, bC, bD, bE, bF, bG, bH, bI, aa int64
	var bJ, bK, bL, bM, bN, ab, bO, bP, bQ, bR, bS, bT, bU, ac, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, ad, b6, b7, b8, b9, ca, cb int64
	var cc int64
	var cd, b, G, ce, ae, cf, cg, ch, af, ag, ci, ah, p, cj, q, r int32
	var ai, l, aj, ak, n, al, H, ck, am, I, o, an, ao, ap, cl, cm int32
	var cn, aq, ar, as, at, s, t, u, co, cp, au, av, aw, ax, cq, h int32
	var cr, cs, ay, az, J, ct, K, aA, aB, aC, aD, aE, v, aF, aG, L int32
	var N, O, aH, aI, aJ, aK, w, cu, cv, cw, cx, cy, cz, cA, aL, aM int32
	var aN, aO, x, y, cB, cC, cD, aP, aQ, z, aR, P, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, aS, aT, aU, aV, A, B, cN, cO, cP, aW, aX int32
	var C, aY, Q, cQ, cR, cS, cT, cU, cV int32
	var cW, aZ, cX, D, a0, cY, i, R, a1, a2, E, a3, a4, c, a5, cZ float64
	var c0, c1, j, k, a6, d, e, S, c2, c3, c4, a7 float64
	f = 0
	cd = m.G0
	b = cd - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == f {
		goto m
	}
	if F != 7 {
		goto v
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cW) == 0 {
		goto m
	}
v:
	G = base.I32_wrap_i64(F)
	if uint32(G+-1) < 2 {
		goto n
	}
	if G == 195 {
		goto n
	}
	if G != 67 {
		goto w
	}
n:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a9
	Fn8968(m, b+608, b+544, b+528, b+512)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
x:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bd
	aZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ae != 72 {
		goto y
	}
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+base.I32_trunc_sat_f64_u(aZ))))
	c = base.F64_convert_i32_u(cg)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = base.F64_mul(c, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = a5
	if cn != 72 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 72
	cZ = *(*float64)(unsafe.Add(a, uint32(l0)))
	aq = base.I32_trunc_sat_f64_u(cZ)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aq)
	ar = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if ar != 1 {
		goto z
	}
	s = base.I32_trunc_sat_f64_s(c)
A:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	u = t + base.I32_trunc_sat_f64_u(c0)
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if co < s {
		goto e
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	Fn9319(m, b+640, b+432)
	a = m.M
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(c1, float64(0)) != 0 {
		goto B
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	Fn9320(m, b+640, b+416)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aw = base.I32_trunc_sat_f64_s(j)
C:
	ax = 1
	if s < ax {
		K = ax
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	h = 0
D:
	if uint32(cq) <= uint32(h) {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(cr) <= uint32(h) {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int64)(unsafe.Add(a, uint32(t+cs+h<<3)))
	if bo == 0 {
		goto f
	}
	ay = 1
	az = h + ay
	if az < h {
		goto E
	}
	J = az
F:
	if J < s {
		h = J
		goto D
	}
	K = ay
p:
	if K&aw == 0 {
		goto e
	}
B:
	if ar == 0 {
		goto G
	}
	aC = base.I32_trunc_sat_f64_s(c)
H:
	aD = Fn10111(m, aq, aC)
	a = m.M
	aE = 2147483647
	if uint32(aD) < uint32(aE) {
		goto I
	}
	v = aE
J:
	k = base.F64_add(base.F64_mul(base.F64_add(c, float64(-1)), float64(8)), base.F64_convert_i32_u(v))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	L = base.I32_trunc_sat_f64_s(k)
K:
	if L <= v {
		goto g
	}
	N = v
	O = L
L:
	aH = t + N
	bp = *(*int64)(unsafe.Add(a, uint32(aH)))
	aI = t + O
	bq = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = bq
	*(*int64)(unsafe.Add(a, uint32(aI))) = bp
	aJ = N + 8
	aK = O + -8
	if aJ < aK {
		N = aJ
		O = aK
		goto L
	}
g:
	m.G0 = b + 656
	return
e:
	a6 = base.F64_floor(a5)
	if base.F64_eq(a6, float64(0)) != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	d = float64(0)
M:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	br = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	e = base.F64_add(base.F64_sub(c, d), float64(-1))
	Fn9189(m, b+640, b+400, b+384)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(S, float64(0)) != 0 {
		goto N
	}
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	bu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	Fn9193(m, b+576, b+368, b+352)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
N:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	Fn9189(m, b+640, b+336, b+320)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(c2, float64(0)) != 0 {
		goto O
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn9193(m, b+560, b+208, b+192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	if base.F64_eq(S, float64(0)) != 0 {
		goto P
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	Fn9210(m, b+640, b+80, b+64, b+48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn9210(m, b+640, b+32, b+16, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
c:
	a7 = base.F64_add(d, float64(1))
	if base.F64_ne(a7, a6) != 0 {
		d = a7
		goto M
	}
	goto g
f:
	K = 0
	goto p
m:
	Fn10017(m, 42, 4816)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bb
	goto x
a:
	return
y:
	if 11 < uint32(ae+-80) {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	af = *(*int32)(unsafe.Add(a, uint32(ch+base.I32_trunc_sat_f64_u(aZ))))
	if af != -1 {
		ap = af
		goto R
	}
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	ag = b + 448
	ci = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*float64)(unsafe.Add(a, uint32(ag)))
	p = ah + base.I32_trunc_sat_f64_u(cX)
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(ah+(cj-q)+-4)))
	if ci <= r {
		goto S
	}
	o = -1
h:
	an = 0
	if an < o {
		goto T
	}
	ao = an
U:
	ap = ao
R:
	c = base.F64_convert_i32_s(ap)
	goto b
Q:
	T = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = U
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	Fn9290(m, b+640, b+496, b+480)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	V = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = a0
	if base.I32_wrap_i64(V) == 1 {
		i = a0
		goto V
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	Fn9062(m, b+640, b+464)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+640))
	i = cY
V:
	R = float64(0)
	if base.F64_gt(i, R)|base.F64_lt(i, R) != 1 {
		c = R
		goto b
	}
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		E = i
		goto W
	}
	a1 = float64(0)
	a2 = base.F64_trunc(i)
	if base.F64_eq(a2, a1) != 0 {
		c = a1
		goto b
	}
	E = a2
W:
	a3 = float64(0)
	if base.F64_le(E, a3) != 0 {
		c = a3
		goto b
	}
	a4 = float64(9.007199254740991e+15)
	if base.F64_gt(E, a4) != 0 {
		c = a4
		goto b
	}
	c = E
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < ai {
		I = ai
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if 83 <= l {
		goto X
	}
	n = 1
j:
	al = -1
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if al < H {
		goto Y
	}
	if r < q {
		I = al
		goto i
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(r-q), base.F64_convert_i32_u(n)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto r
	}
	o = base.I32_trunc_sat_f64_s(D)
	goto h
i:
	o = I
	goto h
X:
	if !(85 <= uint32(l)) {
		n = 2
		goto j
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto j
	}
	if l == 90 {
		goto Z
	}
	aj = 8
aa:
	if l == 89 {
		goto ab
	}
	ak = aj
ac:
	n = ak
	goto j
Z:
	aj = 4
	goto aa
ab:
	ak = 2
	goto ac
Y:
	if r < H*n+q {
		goto ad
	}
	am = H
ae:
	I = am
	goto i
r:
	ck = Fn10005(m, D)
	a = m.M
	o = ck
	goto h
ad:
	am = -1
	goto ae
T:
	ao = o
	goto U
z:
	if base.F64_lt(c, float64(0)) != 0 {
		goto af
	}
	as = 2147483647
ag:
	if base.F64_ne(c, c) != 0 {
		goto ah
	}
	at = as
ai:
	s = at
	goto A
af:
	as = -2147483648
	goto ag
ah:
	at = 0
	goto ai
o:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aj
	}
	au = 2147483647
ak:
	if base.F64_ne(j, j) != 0 {
		goto al
	}
	av = au
am:
	aw = av
	goto C
aj:
	au = -2147483648
	goto ak
al:
	av = 0
	goto am
E:
	J = 2147483647
	goto F
G:
	if base.F64_lt(c, float64(0)) != 0 {
		goto an
	}
	aA = 2147483647
ao:
	if base.F64_ne(c, c) != 0 {
		goto ap
	}
	aB = aA
aq:
	aC = aB
	goto H
an:
	aA = -2147483648
	goto ao
ap:
	aB = 0
	goto aq
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ar
	}
	aF = 2147483647
as:
	if base.F64_ne(k, k) != 0 {
		goto at
	}
	aG = aF
au:
	L = aG
	goto K
I:
	v = aD
	goto J
ar:
	aF = -2147483648
	goto as
at:
	aG = 0
	goto au
P:
	b0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	Fn9210(m, b+640, b+176, b+160, b+144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	c4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	if cM != 72 {
		goto s
	}
	aS = base.I32_trunc_sat_f64_u(c4)
	aT = base.F64_gt(e, float64(-2.147483649e+09)) & base.F64_lt(e, float64(2.147483648e+09))
	if aT != 1 {
		goto av
	}
	A = base.I32_trunc_sat_f64_s(e)
aw:
	B = w + aS
	cN = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(cN) <= uint32(A) {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(cO) <= uint32(A) {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b6 = *(*int64)(unsafe.Add(a, uint32(w+cP+A<<3)))
	if b6 == 0 {
		goto k
	}
	if aT == 0 {
		goto ax
	}
	C = base.I32_trunc_sat_f64_s(e)
ay:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aY + aS
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cQ) <= uint32(C) {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cR) <= uint32(C) {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int64)(unsafe.Add(a, uint32(aY+cS+C<<3))) = 0
t:
	goto c
O:
	if base.F64_eq(S, float64(0)) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	c3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ab
	if cA != 72 {
		goto u
	}
	aL = base.I32_trunc_sat_f64_u(c3)
	aM = base.F64_gt(d, float64(-2.147483649e+09)) & base.F64_lt(d, float64(2.147483648e+09))
	if aM != 1 {
		goto az
	}
	x = base.I32_trunc_sat_f64_s(d)
aA:
	y = w + aL
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(cB) <= uint32(x) {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(cC) <= uint32(x) {
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bO = *(*int64)(unsafe.Add(a, uint32(w+cD+x<<3)))
	if bO == 0 {
		goto l
	}
	if aM == 0 {
		goto aB
	}
	z = base.I32_trunc_sat_f64_s(d)
aC:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aR + aL
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cE) <= uint32(z) {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cF) <= uint32(z) {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int64)(unsafe.Add(a, uint32(aR+cG+z<<3))) = 0
d:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = e
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ac
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	bY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	Fn9210(m, b+640, b+256, b+240, b+224)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto c
u:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bQ
	Fn9074(m, b+640, b+304)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	Fn8736(m, b+624, b+288, b+272)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto d
az:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aD
	}
	aN = 2147483647
aE:
	if base.F64_ne(d, d) != 0 {
		goto aF
	}
	aO = aN
aG:
	x = aO
	goto aA
aD:
	aN = -2147483648
	goto aE
aF:
	aO = 0
	goto aG
l:
	cH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if cH == 0 {
		goto d
	}
	goto u
aB:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aH
	}
	aP = 2147483647
aI:
	if base.F64_ne(d, d) != 0 {
		goto aJ
	}
	aQ = aP
aK:
	z = aQ
	goto aC
aH:
	aP = -2147483648
	goto aI
aJ:
	aQ = 0
	goto aK
s:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	Fn9074(m, b+640, b+128)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn8736(m, b+624, b+112, b+96)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
av:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aL
	}
	aU = 2147483647
aM:
	if base.F64_ne(e, e) != 0 {
		goto aN
	}
	aV = aU
aO:
	A = aV
	goto aw
aL:
	aU = -2147483648
	goto aM
aN:
	aV = 0
	goto aO
k:
	cT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cT == 0 {
		goto c
	}
	goto s
ax:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aP
	}
	aW = 2147483647
aQ:
	if base.F64_ne(e, e) != 0 {
		goto aR
	}
	aX = aW
aS:
	C = aX
	goto ay
aP:
	aW = -2147483648
	goto aQ
aR:
	aX = 0
	goto aS
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, U, aZ, a0, V, W, a1, X, Y, a2, a3, a4, a5, j, a6, a7 int64
	var k, Z, aa, a8, a9, ba, bb, bc, ab, bd, be, bf, ac, ad, ae, bg int64
	var bh, bi, bj, l, B, bk, af, ag, bl, bm, bn, bo, bp, bq, ah, br int64
	var bs, ai, aj, ak, bt, bu, bv, bw, al, am, an, ao, C, n, bx, o int64
	var by, bz, bA, bB, bC, bD, ap, bE, bF, bG, bH, bI, bJ int64
	var bK, b, bL, D, aq, E, F, bM, f, ar, as, at, c, t, au, av int32
	var aw, bN, ax, ay, bO, az, aA, bP, bQ, bR, aB, bS, bT, G, bU, bV int32
	var bW, H, bX, bY, aC, bZ, b0, b1, b2, I, J, i, aD, b3, b4, aE int32
	var b5, b6, b7, b8, aF, b9, ca, u, e, q, cb, K, cc, cd, ce, cf int32
	var aG, r, aH, cg, v, w, L, aI, aJ, aK, aL, N, ch, ci, cj, ck int32
	var cl, cm, s, aM, cn, x, y, O, aN, aO, aP, aQ, P, co, cp, Q int32
	var cq, cr, cs, aR, ct, cu, cv, cw int32
	var R, S, aS, cx, cy, cz, aT, aU, cA, cB, z, g, aV, A, h, aW float64
	var T, cC, p, aX, aY, cD float64
	_ = cb
	d = 0
	bK = m.G0
	b = bK - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bL == 0 {
		goto F
	}
	D = 0
	aq = 4
	E = Fn10106(m, D, aq)
	a = m.M
	F = Fn10106(m, D, aq)
	a = m.M
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	f = Fn10049(m, bM, D)
	a = m.M
	if -1 < E {
		at = E
		goto G
	}
	R = base.F64_convert_i32_u(E)
	if base.F64_lt(R, float64(0)) != 0 {
		goto H
	}
	ar = 2147483647
I:
	if base.F64_ne(R, R) != 0 {
		goto J
	}
	as = ar
K:
	at = as
G:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	t = c + f
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if -1 < F {
		aw = F
		goto L
	}
	S = base.F64_convert_i32_u(F)
	if base.F64_lt(S, float64(0)) != 0 {
		goto M
	}
	au = 2147483647
N:
	if base.F64_ne(S, S) != 0 {
		goto O
	}
	av = au
P:
	aw = av
L:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aw
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 31
	aS = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aS
	if f == 0 {
		goto b
	}
	bN = 0
	ax = *(*int32)(unsafe.Add(a, _consts[26]))
	if ax == bN {
		goto b
	}
	ay = int32(uint32(f) >> 4)
	if uint32(f) < uint32(ax) {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, _consts[27]))
	az = int32(uint32(f) >> 5)
	aA = bO + az&134217472 + az&224
	aZ = *(*int64)(unsafe.Add(a, uint32(aA)))
	a0 = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	if aZ&(int64(1)<<(uint(base.I64_extend_i32_u(ay))%64))&(a0^-1) == 0 {
		goto R
	}
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[28]))
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(bP+int32(uint32(f)>>9)))) = uint8(bQ)
R:
	bR = *(*int32)(unsafe.Add(a, _consts[23]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ay))))
	if aB == 31 {
		goto b
	}
	if aB == 246 {
		goto b
	}
	bS = 31
	bT = *(*int32)(unsafe.Add(a, _consts[70]))
	G = int32(uint32(f) >> 13)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+G))))
	switch bU + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
b:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if V == 0 {
		goto d
	}
	if V != 7 {
		goto U
	}
	cx = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(cx) == 0 {
		goto d
	}
U:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	Y = W & 4294967295
	if Y == 72 {
		goto V
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a3
	Fn9115(m, b+464, b+288)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	Fn10116(m, b+272)
	a = m.M
V:
	cy = *(*float64)(unsafe.Add(a, uint32(b)+464))
	I = c + base.I32_trunc_sat_f64_u(cy)
	cz = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = c + base.I32_trunc_sat_f64_u(cz)
	i = 0
W:
	if Y != 72 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if aD <= i {
		goto h
	}
	if uint32(aD) <= uint32(i) {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(b3) <= uint32(i) {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+b4+i<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j
j:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	u = i + 1
k:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	ac = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	e = base.I32_wrap_i64(ac)
	if e&-129 == 67 {
		goto l
	}
	if e < 6 {
		goto l
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+448))
	q = base.I32_trunc_sat_f64_u(cB)
	if base.B2i32(e == 7)&base.B2i32(q == 0) != 0 {
		goto l
	}
	cb = base.B2i32(80 < e)
	if 80 < e {
		goto Z
	}
	if e == 67 {
		goto r
	}
	if e != 72 {
		goto s
	}
	K = c + q
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if cc == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if cd != 0 {
		goto aa
	}
t:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = am
m:
	an = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
ab:
	T = float64(0)
	C = 0
	Q = c + q
	cq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cq) < 2 {
		o = C
		p = T
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cr) < 2 {
		o = C
		p = T
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+cs)+8))
	if n == 0 {
		o = C
		p = T
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto ac
	}
	o = 1
	p = base.F64_reinterpret_i64(n)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = p
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	Fn8810(m, b+384, b+80, b+64, b+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	i = u
	goto W
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 31
	*(*float64)(unsafe.Add(a, uint32(l0))) = aS
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ap+-1) {
		goto ad
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto o
	}
e:
	m.G0 = b + 496
	return
F:
	Fn10017(m, 42, 5160)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ar = -2147483648
	goto I
J:
	as = 0
	goto K
M:
	au = -2147483648
	goto N
O:
	av = 0
	goto P
u:
	b1 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(f)>>4)))) = uint8(bS)
	goto b
T:
	if f&8191 != 0 {
		goto b
	}
	goto u
S:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[71]))
	H = bW + G*12
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if bX&8 == bV {
		aC = G
		goto ae
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aC = bY
ae:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	b0 = base.I32_rem_u_s(f-aC<<13, bZ)
	if b0 == 0 {
		goto u
	}
	goto b
a:
	return
i:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	goto j
h:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if ba != 0 {
		goto af
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto d
	}
af:
	Fn10117(m)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	Fn9116(m, b+384, b+224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
X:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	Fn9207(m, b+432, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(b6) < 3 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(b7) <= 2 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+b8)+16))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k
q:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(aa+-1) {
		goto ah
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) != 1 {
		u = i
		goto k
	}
	goto h
Y:
	if j&4398046511104 != 0 {
		aE = b + 384
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
p:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Z
	goto q
ag:
	if k&4398046511104 != 0 {
		aF = b + 368
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto q
ah:
	if aa == 0 {
		u = i
		goto k
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	b9 = Fn10003(m, b+240)
	a = m.M
	if b9 == 0 {
		u = i
		goto k
	}
	goto h
v:
	s = c + q
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if aM != -1 {
		P = aM
		goto w
	}
	A = float64(0)
	cn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	x = *(*int32)(unsafe.Add(a, uint32(s)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c+(cn-x)+-4)))
	if y < 0 {
		h = A
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < O {
		goto ai
	}
	if y < x {
		h = A
		goto f
	}
	aN = y - x
	if 0 <= aN {
		aO = aN
		goto x
	}
	h = A
f:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto y
	}
	P = base.I32_trunc_sat_f64_s(h)
w:
	if 2 <= uint32(P) {
		goto aj
	}
	al = 0
	aW = float64(0)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aW
	goto n
z:
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	bt = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9290(m, b+384, b+112, b+96)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bw
	goto n
l:
	Fn10017(m, 42, 5568)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bq
	if 80 < e {
		goto al
	}
	if e == 67 {
		goto B
	}
	if e == 72 {
		goto ab
	}
	goto z
s:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	bl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	Fn9290(m, b+384, b+176, b+160)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	goto A
am:
	r = c + q
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH != -1 {
		N = aH
		goto C
	}
	z = float64(0)
	cg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = *(*int32)(unsafe.Add(a, uint32(r)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c+(cg-v)+-4)))
	if w < 0 {
		g = z
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < L {
		goto an
	}
	if w < v {
		g = z
		goto g
	}
	aI = w - v
	if 0 <= aI {
		aJ = aI
		goto D
	}
	g = z
g:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto E
	}
	N = base.I32_trunc_sat_f64_s(g)
C:
	if N != 0 {
		goto ao
	}
	B = 0
	aV = float64(0)
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	bk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bk
	goto v
aa:
	cf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+cf)))
	if l == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(l) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	goto m
r:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	bg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	Fn9060(m, b+384, b+208, b+192)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bj
	goto A
Z:
	if e == 81 {
		goto am
	}
	if e != 195 {
		goto s
	}
	goto r
aq:
	if l&4398046511104 != 0 {
		aG = b + 384
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto m
D:
	g = base.F64_convert_i32_u(aJ)
	goto g
an:
	if w < L+v {
		g = z
		goto g
	}
	aJ = L
	goto D
E:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ar
	}
	aK = 2147483647
as:
	if base.F64_ne(g, g) != 0 {
		goto at
	}
	aL = aK
au:
	N = aL
	goto C
ar:
	aK = -2147483648
	goto as
at:
	aL = 0
	goto au
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c+ch)+4)))
	B = 1
	aV = base.F64_convert_i32_u(ci)
	goto ap
B:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	br = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bs
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	Fn9060(m, b+400, b+144, b+128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto n
al:
	if e == 81 {
		goto v
	}
	if e != 195 {
		goto z
	}
	goto B
x:
	h = base.F64_convert_i32_u(aO)
	goto f
ai:
	if y < O+x {
		h = A
		goto f
	}
	aO = O
	goto x
y:
	if base.F64_lt(h, float64(0)) != 0 {
		goto av
	}
	aP = 2147483647
aw:
	if base.F64_ne(h, h) != 0 {
		goto ax
	}
	aQ = aP
ay:
	P = aQ
	goto w
av:
	aP = -2147483648
	goto aw
ax:
	aQ = 0
	goto ay
aj:
	co = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c+co)+5)))
	al = 1
	aW = base.F64_convert_i32_u(cp)
	goto ak
ac:
	if n&4398046511104 != 0 {
		aR = b + 384
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		bx = *(*int64)(unsafe.Add(a, uint32(b)+392))
		cC = *(*float64)(unsafe.Add(a, uint32(b)+384))
		o = bx
		p = cC
		goto c
	}
	o = int64(uint64(n)>>43) & 255
	p = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
o:
	cD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cD) == 87936 {
		goto e
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	Fn9117(m, b+384, b+16, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto e
ad:
	if ap == 0 {
		goto e
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	cv = Fn10003(m, b+32)
	a = m.M
	if cv == 0 {
		goto e
	}
	goto o
	goto o
}
func Fn9791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var o, i, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var p, q, am, an, ao, r, ap, aq, s, ar, as, t, j, at, au, av int32
	var aw, ax, ay, az int32
	var c, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, u int64
	var v, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, d, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, w, bE, bF, bG, bH, bI, x, bJ, bK, bL int64
	var bM, bN, y, bO, bP, bQ, bR, bS, z, bT, bU, bV, bW, bX, A, bY int64
	var bZ, b0, b1, b2, B, b3, b4, b5, b6, b7, C, D, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, E, cl, cm, e, cn, co, cp, k, l, cq, F, f, G float64
	var cr, h, H, cs, n, I, ct, cu float64
	_, _, _ = ac, ad, at
	J = m.G0
	b = J - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+864)) < 131073 {
		goto g
	}
	Fn8678(m, b+864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(ci))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(P)
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	Fn9788(m, b+832, b+688, b+672)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	Fn9790(m, b+816, b+656)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aP
	Fn9789(m, l0, b+640, b+624)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	U = Fn10129(m, b+608, 1234024, 1)
	a = m.M
	if U != 0 {
		goto b
	}
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aS != 1 {
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if aT != 1 {
		goto i
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l0)))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_lt(cj, ck) != 0 {
		goto j
	}
b:
	m.G0 = b + 2928
	return
a:
	return
o:
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aB
	Fn9872(m, b+832, b+704)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto p
j:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	Fn9788(m, b+784, b+560, b+544)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	Fn9790(m, b+2912, b+528)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+824))
	E = *(*float64)(unsafe.Add(a, uint32(b)+816))
	v = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if v != 1 {
		goto q
	}
	if u != 1 {
		goto e
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.F64_eq(cl, E) != 0 {
		goto f
	}
e:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bd
	ab = Fn10129(m, b+416, 1234016, 1)
	a = m.M
	if ab == 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+784))
	d = *(*int64)(unsafe.Add(a, uint32(b)+792))
	ac = base.B2i32(d != 1)
	if d != 1 {
		goto r
	}
	if base.F64_eq(e, float64(39)) != 0 {
		goto d
	}
	if base.F64_eq(e, float64(8217)) != 0 {
		goto d
	}
	if base.F64_eq(e, float64(46)) != 0 {
		goto d
	}
	if base.F64_ne(e, float64(44)) != 0 {
		goto b
	}
d:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bh
	Fn9789(m, b+768, b+400, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if bi != 1 {
		goto k
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if bj != 1 {
		goto k
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+768))
	co = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_ge(cn, co) != 0 {
		goto b
	}
s:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = br
	Fn9788(m, b+832, b+336, b+320)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	Fn9790(m, b+720, b+304)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	aj = Fn10129(m, b+288, 1234016, 1)
	a = m.M
	if aj == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bz
	Fn9788(m, b+752, b+272, b+256)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bD
	Fn9788(m, b+736, b+240, b+224)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4631952216750555136
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = w
	bE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bE != w {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	cp = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = base.F64_ge(cp, float64(48))
	if p != 0 {
		goto u
	}
	k = float64(0)
v:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = k
	if p != 0 {
		goto l
	}
	f = k
m:
	G = float64(0)
	if base.F64_gt(f, G)|base.F64_lt(f, G) != 1 {
		h = f
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4631952216750555136
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = y
	bO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bO != y {
		goto x
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+736))
	s = base.F64_ge(cr, float64(48))
y:
	h = base.F64_convert_i32_u(s)
w:
	H = float64(0)
	if base.F64_gt(h, H)|base.F64_lt(h, H) != 1 {
		n = h
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4633218854145753088
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = z
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bT != z {
		goto A
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+736))
	t = base.F64_le(cs, float64(57))
B:
	n = base.F64_convert_i32_u(t)
z:
	I = float64(0)
	if base.F64_gt(n, I)|base.F64_lt(n, I) != 0 {
		goto c
	}
	if d != 1 {
		goto C
	}
	if base.F64_eq(e, float64(39)) != 0 {
		goto c
	}
	if base.F64_eq(e, float64(8217)) != 0 {
		goto c
	}
	if base.F64_ne(e, float64(46)) != 0 {
		goto b
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4631952216750555136
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = A
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bY != A {
		goto E
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ge(ct, float64(48)) != 0 {
		goto n
	}
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = D
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	Fn9789(m, l0, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
i:
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aX
	V = Fn10149(m, b+592, b+576)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		goto b
	}
	goto j
f:
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cf
	Fn9789(m, b+2912, b+448, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
	goto h
q:
	o = base.I32_wrap_i64(u)
	i = base.I32_wrap_i64(v)
	if i&-129 != 67 {
		goto F
	}
	if o&-129 == 67 {
		goto G
	}
F:
	if i != o {
		goto e
	}
	if i != 4 {
		goto H
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	Z = Fn10146(m, b+512, b+496)
	a = m.M
	if Z == 0 {
		goto f
	}
	goto e
H:
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.I32_trunc_sat_f64_u(cm) == base.I32_trunc_sat_f64_u(E) {
		goto f
	}
	goto e
G:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	aa = Fn10130(m, b+480, b+464)
	a = m.M
	if aa == 0 {
		goto e
	}
	goto f
r:
	g = base.I32_trunc_sat_f64_u(e)
	ad = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto I
	}
	if g == 39 {
		goto d
	}
I:
	if base.I32_wrap_i64(d) != 1 {
		goto J
	}
	if g == 8217 {
		goto d
	}
J:
	if base.I32_wrap_i64(d) != 1 {
		goto K
	}
	if g == 46 {
		goto d
	}
K:
	if base.I32_wrap_i64(d) != 1 {
		goto b
	}
	if g != 44 {
		goto b
	}
	goto d
k:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	af = Fn10149(m, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if uint32(af) < 2 {
		goto b
	}
	goto s
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4633218854145753088
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = x
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if bJ != x {
		goto L
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+752))
	r = base.F64_le(cq, float64(57))
M:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	F = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = F
	f = F
	goto m
t:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	q = Fn10149(m, b+208, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 2
	if uint32(q) < 2 {
		goto N
	}
	l = float64(0)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = l
	if 1 < uint32(q) {
		f = l
		goto m
	}
	goto l
u:
	k = float64(1)
	goto v
N:
	l = float64(1)
	goto O
L:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	an = Fn10149(m, b+176, b+160)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = base.B2i32(an < 1)
	goto M
x:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	ap = Fn10149(m, b+144, b+128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = base.B2i32(uint32(ap) < 2)
	goto y
A:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	ar = Fn10149(m, b+112, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = base.B2i32(ar < 1)
	goto B
C:
	j = base.I32_trunc_sat_f64_u(e)
	at = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto P
	}
	if j == 39 {
		goto c
	}
P:
	if base.I32_wrap_i64(d) != 1 {
		goto Q
	}
	if j == 8217 {
		goto c
	}
Q:
	if base.I32_wrap_i64(d) != 1 {
		goto b
	}
	if j != 46 {
		goto b
	}
	goto D
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4633218854145753088
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = B
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if b3 != B {
		goto R
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_le(cu, float64(57)) != 0 {
		goto b
	}
	goto c
E:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	au = Fn10149(m, b+80, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 1 < uint32(au) {
		goto c
	}
	goto n
R:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	aw = Fn10149(m, b+48, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 1 {
		goto b
	}
	goto c
	goto c
}
