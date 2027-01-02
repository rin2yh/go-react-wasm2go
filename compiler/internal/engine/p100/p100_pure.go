package p100

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p99"
	"unsafe"
)

func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, az, k, d, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, s, e, a5, t, a6, a7, u, v int32
	var w, p, l, a8, a9, ba, j, n, x, bb, bc int32
	var c, y, bd, be, bf, bg, bh, bi, bj, z, A, B, bk, q, bl, bm int64
	var o, C, bn, bo, bp, D, bq, br, bs, bt, bu, bv, bw, bx, by, E int64
	var bz, bA, bB, bC, F, G, f, H, I, J, K, bD, bE, L, g, N int64
	var O, P, Q, bF, bG, bH, bI, bJ, bK, bL, bM, bN, R, bO, S, bP int64
	var bQ, bR, bS, bT, r, bU, bV, bW, T, U, V, bX, W, bY, bZ, b0 int64
	var b1, b2, X, Y, Z, aa, ab, b3, ac, h, ad, ae, b4, b5, af, ag int64
	var ah, b6, b7, b8, ai, i, aj, ak, b9, ca, al, cb, am, cc, an, cd int64
	var ce, cf, cg, ch, ao, ci, cj, ck, cl, cm int64
	var cn, co, cp, ap, aq, cq, cr, ar, cs, as, at, ct, cu, cv, cw float64
	au = m.G0
	b = au - 3488
	m.G0 = b
	if 33030144 <= uint32(b+1424) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1424)) < 131073 {
		goto c
	}
	Fn8678(m, b+1424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if y != 1 {
		q = y
		goto g
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = be
	Fn8863(m, b+3472, b+784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	if base.F64_eq(cn, float64(0)) != 0 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bf&4294967167 != 67 {
		goto i
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bh
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 4683509416488599552
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = 4692612135816003584
	Fn10143(m, l4, 3, b+1152)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = bk
g:
	if q&4294967167 != 67 {
		goto k
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	az = Fn10129(m, b+672, 127608, 1)
	a = m.M
	if az != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	co = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(l1)
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = C
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	Fn9881(m, b+1376, b+656, b+640)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	Fn10157(m, b+1360, b+624, 248976, 4424568)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cp = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	Fn10157(m, b+1328, b+608, 312776, 4424640)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	Fn9876(m, b+1040, b+592, b+576, b+560, b+544)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(E+-1) {
		goto l
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto b
	}
d:
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bH&4294967167 != 67 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bJ
n:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bN
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = R
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	Fn10157(m, b+3472, b+496, 312776, 4424712)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bP
	if S&4294967167 != 67 {
		goto o
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bR
p:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4692612410693910528
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = 4692613372766584832
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bW
	cr = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4692612823010770944
	Fn10143(m, b+1312, 5, b+960)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	if aN != 0 {
		ar = float64(87784)
		goto q
	}
	aO = Fn9337(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ar = base.F64_convert_i32_u(aO)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ar
	T = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = T
	U = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = V
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	Fn9303(m, b+1296, b+464, b+448, -1177073701)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1304))
	if aR != 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = 4627730092099895296
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = W
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if bY != W {
		goto s
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_lt(cs, float64(25)) != 0 {
		goto e
	}
f:
	ac = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ac
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h
	ae = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	Fn9118(m, b+1280, b+288, b+272, b+256, b+240)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	if aZ != 0 {
		at = float64(87784)
		goto t
	}
	a0 = Fn9337(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	at = base.F64_convert_i32_u(a0)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = at
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = af
	ag = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	Fn9183(m, b+3472, b+224, b+208, b+192, -1177073701)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
u:
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ct = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cb
	Fn10157(m, b+3472, b+176, 312776, 4424784)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = am
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cc
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	s = 3
	Fn9120(m, b+1344, s)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	e = k + base.I32_trunc_sat_f64_u(cw)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(am)
	a5 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4692618458007863296
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cv
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cu
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	if t != 0 {
		goto v
	}
	a6 = Fn10115(m, 516616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a6)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	Fn9394(m, b+3472, b+160, 2313384, b+144)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
w:
	u = 72
	v = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[5]))))
	p = v * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	if uint32(a8) <= uint32(l) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))) = l + w
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(l)>>4)))) = uint8(u)
	j = l
y:
	n = k + j
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	Fn10109(m, j, x, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(j)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ao
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	Fn9309(m, b+816, b+112, b+96)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	Fn10015(m, b+80)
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
k:
	L = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = L
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	O = 4692611448621236224
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	Q = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g
	Fn9118(m, b+1136, b+752, b+736, b+720, b+704)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	Fn10015(m, b+688)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	I = 4692611448621236224
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	K = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	Fn9118(m, b+1264, b+64, b+48, b+32, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn10015(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	Fn9072(m, b+3472, b+768)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto z
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
A:
	m.G0 = b + 3488
	return
l:
	if E == 0 {
		goto d
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	aE = Fn10003(m, b+528)
	a = m.M
	if aE == 0 {
		goto d
	}
	goto b
z:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto A
m:
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	Fn9072(m, b+3472, b+512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
o:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	Fn9072(m, b+3472, b+480)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto p
r:
	ai = 6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ai
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	ak = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aj
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	Fn9118(m, b+1280, b+432, b+416, b+400, b+384)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto u
e:
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU != 0 {
		as = float64(87784)
		goto B
	}
	aV = Fn9337(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	as = base.F64_convert_i32_u(aV)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = as
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = X
	Y = 4681403301965594624
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	aa = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	Fn9183(m, b+3472, b+336, b+320, b+304, -1177073701)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
s:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	aS = Fn10149(m, b+368, b+352)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != -1 {
		goto f
	}
	goto e
v:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto w
x:
	ba = Fn10019(m, w, u)
	a = m.M
	j = ba
	goto y
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var dv, b, dw, dx, dy, aB, aC, dz, dA, U, aD, V, k, dB, aE, dC int32
	var dD, c, e, dE, dF, dG, dH, W, dI, dJ, dK, dL, X, dM, dN, dO int32
	var l, A, dP, f, aF, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, n int32
	var B, d0, g, aG, d1, d2, d3, d4, d5, d6, d7, d8, d9, o, C, ea int32
	var h, aH, eb, ec, ed, ee, ef, eg, eh, ei, ej, aI, p, ek, D, Y int32
	var el, aJ, aK, aL, aM, em, en, eo, Z, ep, aN, q, eq, E, aa, er int32
	var aO, aP, aQ, aR, es, et, eu, ab, ev, aS, r, ew, F, ac, ex, aT int32
	var aU, aV, aW, ey, ez, eA, eB, aX, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, aY, s, eQ, G, ad, eR, aZ, a0, a1, a2 int32
	var eS, a3, H, eT, I, ae, eU, a4, a5, a6, eV, eW, a7, eX, a8, eY int32
	var a9, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, ba, fb, bb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, bc, t, fo, J int32
	var af, fp, bd, be, bf, bg, fq, bh, K, fr, L, ag, fs, bi, bj, bk int32
	var ft, fu, fv, fw, fx, ah, fy, fz, fA, fB, fC, bl, N, fD, O, ai int32
	var fE, bm, bn, bo, fF, fG, fH, fI, fJ, fK int32
	var d, bp, fL, fM, bq, fN, fO, br, fP, fQ, fR, fS, fT, bs, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, bt, f3, f4, f5, f6, f7, f8, f9, ga int64
	var bu, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, bv, gv, gw, gx, gy, gz, gA, gB, gC, bw, bx, by int64
	var bz, gD, aj, bA, bB, bC, bD, gE, ak, bE, bF, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, bG, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, bH, g3, g4, g5, g6, g7, g8, g9, ha, bI, bJ, bK int64
	var bL, hb, al, bM, bN, bO, bP, hc, am, bQ, bR, hd, he, hf, hg, hh int64
	var hi, hj, hk, bS, hl, hm, hn, bT, ho, hp, hq, hr, hs, bU, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, bV, bW, bX, bY, hD, an, bZ, b0 int64
	var b1, b2, hE, ao, b3, b4, hF, hG, hH, hI, hJ, hK, hL, hM, hN, b5 int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, ap, hW, hX, hY, hZ, b6, h0, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, aq, ia, ib, ic, id, b7, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, iq, b8, P, b9, ca, cb, ir int64
	var is, cc, cd, ce, cf, cg, ch, it, iu, ci, cj, iv, iw, ix, iy, iz int64
	var iA, iB, iC, ck, iD, iE, cl, cm, ar, as, cn, co, iF, iG, iH, iI int64
	var cp, cq, cr, cs, ct, cu, iJ, iK, iL, iM, cv, cw, iN, iO, iP, iQ int64
	var iR, iS, iT, cx, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var cy, cz, cA, cB, Q, i6, cC, cD, at, au, i7, i8, i9, ja, jb, jc int64
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, cE, jr int64
	var js, cF, cG, av, aw, jt, ju, jv, jw, jx, jy, jz, jA, cH, cI, ax int64
	var ay, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int64
	var jQ, jR, jS, R, jT, jU, jV, cJ, cK, jW, jX, jY, jZ, S, j0, j1 int64
	var j2, j3, j4, j5, j6, j7, j8, j9, cL, ka, kb, kc, kd, az, aA, ke int64
	var kf, kg, kh, ki, kj, cM, cN, kk, kl, km, kn, ko, kp, kq, kr, T int64
	var ks, kt, ku, kv, kw, kx, ky, kz, kA, cO, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, cP, kL, kM, kN, kO, kP, cQ, kQ, kR, kS, kT, cR int64
	var kU, cS, cT, kV, kW, kX, kY, kZ, k0, cU, cV, k1, k2, cW, cX, cY int64
	var cZ, i, c0, k3, k4, k5, k6, k7, k8, c1, c2, k9, la, lb, lc, c3 int64
	var c4, c5, c6, c7, c8, ld, j, le, lf, c9, da, lg, db, dc, lh, li float64
	var lj, dd, de, u, v, lk, ll, lm, ln, df, dg, w, x, lo, lp, lq float64
	var lr, dh, di, y, z, ls, lt, dj, dk, lu, lv, dl, dm, lw, lx, ly float64
	var dn, do, lz, lA, lB, lC, lD, dp, dq, lE, dr, ds, lF, lG, lH, lI float64
	var lJ, dt, du, lK, lL, lM float64
	dv = m.G0
	b = dv - 5120
	m.G0 = b
	if 33030144 <= uint32(b+3056) {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dw-(b+3056)) < 131073 {
		goto s
	}
	Fn8678(m, b+3056)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
s:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	bp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bp+-1) {
		goto aj
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l6)))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto t
	}
d:
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bq+-1) {
		goto ak
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(l6)))
	c7 = float64(0)
	U = base.F64_gt(c6, c7) | base.F64_lt(c6, c7)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 2
	c8 = base.F64_convert_i32_s(U)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = c8
	aD = 2
	Fn9120(m, b+3024, aD)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	ld = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	k = V + base.I32_trunc_sat_f64_u(ld)
	dB = 514
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(dB)
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = c8
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	if aE != 0 {
		goto al
	}
	dC = Fn10115(m, 468696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(dC)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = br
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fR
	Fn9394(m, b+5104, b+2336, 2287968, b+2320)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
am:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l6))) = fT
	c = V
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	j = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = j
	e = c + l2
	le = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = le
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bs
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fU
	Fn9164(m, b+5104, b+2304, b+2288)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_eq(lf, float64(0)) != 0 {
		goto ao
	}
	fX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fY
	Fn10157(m, b+3008, b+288, 466240, 4221600)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f2
	Fn10157(m, b+2976, b+272, 466240, 4221672)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bt+-1) {
		goto ap
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	da = float64(0)
	W = base.F64_gt(c9, da) | base.F64_lt(c9, da)
v:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if dI != 2 {
		goto c
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	if W != base.I32_trunc_sat_f64_u(lg) {
		goto c
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f6
	Fn10157(m, b+2960, b+240, 466256, 4221744)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ga
	Fn10157(m, b+2928, b+224, 466256, 4221816)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(bu+-1) {
		goto aq
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	dc = float64(0)
	X = base.F64_gt(db, dc) | base.F64_lt(db, dc)
w:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if dM != 2 {
		goto c
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if X != base.I32_trunc_sat_f64_u(lh) {
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dN == 0 {
		goto ar
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gg
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 5120
	return
a:
	return
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 2
	aB = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	aC = base.B2i32(uint32(aB&-5) < 3) | base.B2i32(aB&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(aC)
	if aC != 0 {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	c = dz
	goto an
aj:
	if bp == 0 {
		goto d
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fM
	dy = Fn10003(m, b+2368)
	a = m.M
	if dy == 0 {
		goto d
	}
	goto t
ak:
	if base.B2i32(bq == 0) != 0 {
		U = 0
		goto u
	}
	fN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fO
	dA = Fn10003(m, b+2352)
	a = m.M
	U = dA
	goto u
al:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aE)
	goto am
e:
	Fn10017(m, 42, 243456)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10017(m, 42, 243456)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = j
	gN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gO
	lk = *(*float64)(unsafe.Add(a, uint32(e)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = lk
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bG
	gP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gP
	Fn9164(m, b+5104, b+2272, b+2256)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ll = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_eq(ll, float64(0)) != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = j
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gS
	lm = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = lm
	gT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gU
	Fn10157(m, b+5104, b+464, 3152, 4222032)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gY
	n = b + 2752
	B = b + 448
	d0 = m.G0
	g = d0 - 48
	m.G0 = g
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aG == 6 {
		goto at
	}
	if aG != 33 {
		goto au
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = g0
	Fn8721(m, g+32, g+16)
	a = m.M
	g1 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = g2
	Fn8779(m, n, g)
	a = m.M
x:
	m.G0 = g + 48
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(bH+-1) {
		goto av
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto y
	}
	goto f
ap:
	if base.B2i32(bt == 0) != 0 {
		W = 0
		goto v
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f4
	dH = Fn10003(m, b+256)
	a = m.M
	W = dH
	goto v
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = j
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gj
	li = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = li
	gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gl
	Fn10157(m, b+5104, b+192, 151256, 4221888)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	l = b + 2800
	A = b + 176
	dP = m.G0
	f = dP - 48
	m.G0 = f
	aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aF == 6 {
		goto aw
	}
	if aF != 33 {
		goto ax
	}
	gr = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gs
	Fn8721(m, f+32, f+16)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = gu
	Fn8779(m, l, f)
	a = m.M
z:
	m.G0 = f + 48
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(bv+-1) {
		goto ay
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto A
	}
	goto e
aq:
	if base.B2i32(bu == 0) != 0 {
		X = 0
		goto w
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gc
	dL = Fn10003(m, b+208)
	a = m.M
	X = dL
	goto w
ar:
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	lj = *(*float64)(unsafe.Add(a, uint32(A)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+base.I32_trunc_sat_f64_u(lj))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(dS)>>4) & 1)
	goto z
ax:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto z
A:
	Fn9120(m, b+2912, 8)
	a = m.M
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gy
	Fn10157(m, b+2896, b+144, 376, 4221960)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gC
	Fn9306(m, b+5104, b+128, b+112)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	bx = bw + -1
	if 3 < uint64(bx) {
		goto h
	}
	switch base.I32_wrap_i64(bx) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto az
	}
	by = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(by) {
		goto aA
	}
	bz = by
aB:
	aj = bz
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aj
	v = *(*float64)(unsafe.Add(a, uint32(l6)))
	bA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bB = bA + -1
	if 3 < uint64(bB) {
		goto i
	}
	switch base.I32_wrap_i64(bB) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aC
	}
	bC = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(bC) {
		goto aD
	}
	bD = bC
aE:
	ak = bD
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ak
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	Fn9895(m, b+2880, b+96, b+80, b+64, 2, b+2784)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dX == 0 {
		goto aF
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gK
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
ay:
	if bv == 0 {
		goto e
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gw
	dT = Fn10003(m, b+160)
	a = m.M
	if dT == 0 {
		goto e
	}
	goto A
h:
	aj = bw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto B
az:
	if base.F64_ge(u, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto h
	}
aG:
	gD = Fn9997(m, u)
	a = m.M
	aj = gD
	goto B
aA:
	bz = 9221120237041090560
	goto aB
i:
	ak = bA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto C
aC:
	if base.F64_ge(v, float64(0)) == 0 {
		goto aH
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto i
	}
aH:
	gE = Fn9997(m, v)
	a = m.M
	ak = gE
	goto C
aD:
	bD = 9221120237041090560
	goto aE
aF:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
	goto b
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = j
	lo = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = lo
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bS
	hl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hm = *(*int64)(unsafe.Add(a, uint32(l4)))
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hl
	Fn9164(m, b+5104, b+2240, b+2224)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	lp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if base.F64_ne(lp, float64(0)) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = j
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	lq = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bT
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ho
	o = b + 2704
	C = b + 624
	ea = m.G0
	h = ea - 48
	m.G0 = h
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aH == 6 {
		goto aJ
	}
	if aH != 33 {
		goto aK
	}
	hp = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hq
	Fn8721(m, h+32, h+16)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = hs
	Fn8779(m, o, h)
	a = m.M
D:
	m.G0 = h + 48
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(bU+-1) {
		goto aL
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto E
	}
	goto g
at:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ln = *(*float64)(unsafe.Add(a, uint32(B)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+base.I32_trunc_sat_f64_u(ln))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(d3)>>4) & 1)
	goto x
au:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto x
y:
	Fn9120(m, b+2960, 8)
	a = m.M
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g6
	Fn10157(m, b+2944, b+416, 376, 4222104)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ha
	Fn9306(m, b+5104, b+400, b+384)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bJ = bI + -1
	if 3 < uint64(bJ) {
		goto j
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aM
	}
	bK = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bK) {
		goto aN
	}
	bL = bK
aO:
	al = bL
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = al
	x = *(*float64)(unsafe.Add(a, uint32(l6)))
	bM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bN = bM + -1
	if 3 < uint64(bN) {
		goto k
	}
	switch base.I32_wrap_i64(bN) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aP
	}
	bO = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(bO) {
		goto aQ
	}
	bP = bO
aR:
	am = bP
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = am
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bR
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bR
	Fn9895(m, b+2928, b+368, b+352, b+336, 2, b+2736)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d8 == 0 {
		goto aS
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hi
	Fn10004(m, l0, b+320, b+304)
	a = m.M
	goto b
av:
	if bH == 0 {
		goto f
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g4
	d4 = Fn10003(m, b+432)
	a = m.M
	if d4 == 0 {
		goto f
	}
	goto y
j:
	al = bI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto F
aM:
	if base.F64_ge(w, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto j
	}
aT:
	hb = Fn9997(m, w)
	a = m.M
	al = hb
	goto F
aN:
	bL = 9221120237041090560
	goto aO
k:
	am = bM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto G
aP:
	if base.F64_ge(x, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto k
	}
aU:
	hc = Fn9997(m, x)
	a = m.M
	am = hc
	goto G
aQ:
	bP = 9221120237041090560
	goto aR
aS:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hk
	goto b
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ej == 0 {
		goto aV
	}
	aI = 0
	ls = *(*float64)(unsafe.Add(a, uint32(l4)))
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if hN == 7 {
		goto aW
	}
	p = aI
aX:
	if p == 0 {
		D = aI
		goto aY
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	D = ek
aY:
	if D == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[13])))
	if int32(uint32(Y)>>16) != D {
		goto H
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	el = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aJ = c + el
	aK = Y & 65535
	aL = 3
	aM = aK << (uint(aL) % 32)
	lt = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(aJ+aM+Y&65528)+8)) = lt
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aM&524224))) = uint8(b5)
	if uint32(base.I32_wrap_i64(b5)) < uint32(aL) {
		goto I
	}
	Fn10056(m, p)
	a = m.M
I:
	hS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hV
	Fn10157(m, b+5104, b+2176, 466240, 4222320)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ap
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hW
	if 1 < uint64(ap+-1) {
		goto aZ
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	dk = float64(0)
	Z = base.F64_gt(dj, dk) | base.F64_lt(dj, dk)
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_s(Z)
	ep = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if ep == 0 {
		goto a0
	}
	aN = 0
	lu = *(*float64)(unsafe.Add(a, uint32(l4)))
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if hZ == 7 {
		goto a1
	}
	q = aN
a2:
	if q == 0 {
		E = aN
		goto a3
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	E = eq
a3:
	if E == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[14])))
	if int32(uint32(aa)>>16) != E {
		goto K
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	er = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aO = c + er
	aP = aa & 65535
	aQ = 3
	aR = aP << (uint(aQ) % 32)
	lv = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(aO+aR+aa&65528)+8)) = lv
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aR&524224))) = uint8(b6)
	if uint32(base.I32_wrap_i64(b6)) < uint32(aQ) {
		goto L
	}
	Fn10056(m, q)
	a = m.M
L:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h9
	Fn10157(m, b+5104, b+2112, 466256, 4222464)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aq
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ia
	if 1 < uint64(aq+-1) {
		goto a4
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	dm = float64(0)
	ab = base.F64_gt(dl, dm) | base.F64_lt(dl, dm)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_s(ab)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if ev == 0 {
		goto a5
	}
	aS = 0
	lw = *(*float64)(unsafe.Add(a, uint32(l4)))
	id = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if id == 7 {
		goto a6
	}
	r = aS
a7:
	if r == 0 {
		F = aS
		goto a8
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	F = ew
a8:
	if F == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[15])))
	if int32(uint32(ac)>>16) != F {
		goto N
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	ex = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aT = c + ex
	aU = ac & 65535
	aV = 3
	aW = aU << (uint(aV) % 32)
	lx = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(aT+aW+ac&65528)+8)) = lx
	*(*uint8)(unsafe.Add(a, uint32(aT+aU+aW&524224))) = uint8(b7)
	if uint32(base.I32_wrap_i64(b7)) < uint32(aV) {
		goto O
	}
	Fn10056(m, r)
	a = m.M
O:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = io
	Fn9918(m, b+5104, b+2048)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iq
	b8 = 4691778018807382016
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b8
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = P
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = P
	Fn9329(m, b+5104, b+2032, b+2016)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cb
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ca
	Fn9888(m, b+2992, b+2000, b+1984)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+3000))
	if aX == 81 {
		goto a9
	}
	if aX != 72 {
		goto ba
	}
	ly = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	eC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ly))+12))
	if eC == 0 {
		goto bb
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cc
	Fn10157(m, b+2928, b+1840, 97264, 4222608)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ce = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cg
	it = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iu
	Fn9870(m, b+2960, b+1824, b+1808, b+1792)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
bc:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iA
P:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if eP == 0 {
		goto bd
	}
	aY = 0
	lz = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if iT == 7 {
		goto be
	}
	s = aY
bf:
	if s == 0 {
		G = aY
		goto bg
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	G = eQ
bg:
	if G == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[16])))
	if int32(uint32(ad)>>16) != G {
		goto Q
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	eR = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aZ = c + eR
	a0 = ad & 65535
	a1 = 3
	a2 = a0 << (uint(a1) % 32)
	lA = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(aZ+a2+ad&65528)+8)) = lA
	*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a2&524224))) = uint8(cx)
	if uint32(base.I32_wrap_i64(cx)) < uint32(a1) {
		goto R
	}
	Fn10056(m, s)
	a = m.M
R:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = i1
	a3 = 0
	lB = *(*float64)(unsafe.Add(a, uint32(l4)))
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if i2 == 7 {
		goto bh
	}
	H = a3
bi:
	if H == 0 {
		I = a3
		goto bj
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eT
bj:
	if I == 0 {
		goto S
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[17])))
	if int32(uint32(ae)>>16) != I {
		goto S
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	a4 = c + eU
	a5 = ae & 65535
	a6 = a5 << 3
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i3
	lC = *(*float64)(unsafe.Add(a, uint32(a4+a6+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lC
bk:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = cz
	cA = 4683485776988602368
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cB
	Fn9888(m, b+5104, b+1632, b+1616)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Q
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i6
	if Q == 0 {
		goto T
	}
	lD = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	a7 = base.I32_trunc_sat_f64_u(lD)
	if Q != 7 {
		goto bl
	}
	if a7 == 0 {
		goto T
	}
bl:
	eX = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	eY = Fn10113(m, a8+3792, eX)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(eY)
	a9 = base.I32_wrap_i64(Q)
	if a9 == 81 {
		goto bm
	}
	if a9 != 72 {
		goto bn
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c+a7)+12))
	if eZ == 0 {
		goto bo
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cC
	Fn10157(m, b+5104, b+1440, 97256, 4222968)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = at
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jc
	Fn9876(m, b+5104, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = je
bp:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jo
U:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = R
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jT
	if R == 0 {
		goto V
	}
	lE = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	ba = base.I32_trunc_sat_f64_u(lE)
	if R != 7 {
		goto bq
	}
	if ba == 0 {
		goto V
	}
bq:
	fb = Fn10113(m, a8+3793, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(fb)
	bb = base.I32_wrap_i64(R)
	if bb == 81 {
		goto br
	}
	if bb != 72 {
		goto bs
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+ba)+12))
	if fc == 0 {
		goto bt
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jV
	Fn10157(m, b+2880, b+1088, 129848, 4223112)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cJ
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jZ
	Fn9870(m, b+2912, b+1072, b+1056, b+1040)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
bu:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = j7
W:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if fn == 0 {
		goto bv
	}
	bc = 0
	lF = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if kA == 7 {
		goto bw
	}
	t = bc
bx:
	if t == 0 {
		J = bc
		goto by
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	J = fo
by:
	if J == 0 {
		goto X
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[19])))
	if int32(uint32(af)>>16) != J {
		goto X
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	fp = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bd = c + fp
	be = af & 65535
	bf = 3
	bg = be << (uint(bf) % 32)
	lG = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(bd+bg+af&65528)+8)) = lG
	*(*uint8)(unsafe.Add(a, uint32(bd+be+bg&524224))) = uint8(cO)
	if uint32(base.I32_wrap_i64(cO)) < uint32(bf) {
		goto Y
	}
	Fn10056(m, t)
	a = m.M
Y:
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kG
	bh = 0
	lH = *(*float64)(unsafe.Add(a, uint32(l4)))
	kH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if kH == 7 {
		goto bz
	}
	K = bh
bA:
	if K == 0 {
		L = bh
		goto bB
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fr
bB:
	if L == 0 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[20])))
	if int32(uint32(ag)>>16) != L {
		goto Z
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bi = c + fs
	bj = ag & 65535
	bk = bj << 3
	kI = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kI
	lI = *(*float64)(unsafe.Add(a, uint32(bi+bk+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lI
bC:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cP
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = kL
	if base.I32_wrap_i64(cP) != 72 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	fu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lJ))))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(fu)
bE:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(cQ+-1) {
		goto bF
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto l
	}
bG:
	bl = 0
	lL = *(*float64)(unsafe.Add(a, uint32(l4)))
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if k5 == 7 {
		goto bH
	}
	N = bl
bI:
	if N == 0 {
		O = bl
		goto bJ
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fD
bJ:
	if O == 0 {
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[21])))
	if int32(uint32(ai)>>16) != O {
		goto aa
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bm = c + fE
	bn = ai & 65535
	bo = bn << 3
	k6 = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k6
	lM = *(*float64)(unsafe.Add(a, uint32(bm+bo+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lM
bK:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c1
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = la
	Fn9881(m, b+5104, b+816, b+800)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fH == 0 {
		goto bL
	}
	lb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lc
	goto b
aJ:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	lr = *(*float64)(unsafe.Add(a, uint32(C)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+base.I32_trunc_sat_f64_u(lr))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(ed)>>4) & 1)
	goto D
aK:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto D
E:
	Fn9120(m, b+5104, 8)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hy
	Fn10157(m, b+2960, b+592, 376, 4222176)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hC
	Fn9306(m, b+5104, b+576, b+560)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bW = bV + -1
	if 3 < uint64(bW) {
		goto m
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bM
	}
	bX = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bX) {
		goto bN
	}
	bY = bX
bO:
	an = bY
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = an
	z = *(*float64)(unsafe.Add(a, uint32(l6)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto n
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bP
	}
	b1 = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(b1) {
		goto bQ
	}
	b2 = b1
bR:
	ao = b2
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ao
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b4
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b4
	Fn9895(m, b+2944, b+544, b+528, b+512, 2, b+2688)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ei == 0 {
		goto bS
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hK
	Fn10004(m, l0, b+496, b+480)
	a = m.M
	goto b
aL:
	if bU == 0 {
		goto g
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hu
	ee = Fn10003(m, b+608)
	a = m.M
	if ee == 0 {
		goto g
	}
	goto E
m:
	an = bV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto ab
bM:
	if base.F64_ge(y, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto m
	}
bT:
	hD = Fn9997(m, y)
	a = m.M
	an = hD
	goto ab
bN:
	bY = 9221120237041090560
	goto bO
n:
	ao = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto ac
bP:
	if base.F64_ge(z, float64(0)) == 0 {
		goto bU
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto n
	}
bU:
	hE = Fn9997(m, z)
	a = m.M
	ao = hE
	goto ac
bQ:
	b2 = 9221120237041090560
	goto bR
bS:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hM
	goto b
ad:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iS
	goto P
o:
	cv = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cw
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cw
	Fn9179(m, b+5104, b+1872, b+1856)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iQ
	goto ad
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	p = base.I32_trunc_sat_f64_u(ls)
	goto aX
H:
	hO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hR
	Fn9166(m, b+5104, b+2208, 149184, b+2192, 4222248, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto I
aZ:
	if base.B2i32(ap == 0) != 0 {
		Z = 0
		goto J
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hY
	eo = Fn10003(m, b+2160)
	a = m.M
	Z = eo
	goto J
a1:
	q = base.I32_trunc_sat_f64_u(lu)
	goto a2
K:
	h0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h3
	Fn9166(m, b+5104, b+2144, 466240, b+2128, 4222392, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto L
a4:
	if base.B2i32(aq == 0) != 0 {
		ab = 0
		goto M
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ic
	eu = Fn10003(m, b+2096)
	a = m.M
	ab = eu
	goto M
a6:
	r = base.I32_trunc_sat_f64_u(lw)
	goto a7
N:
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ii
	Fn9166(m, b+5104, b+2080, 466256, b+2064, 4222536, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto O
ba:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cp
	Fn10157(m, b+2864, b+1744, 97264, 6238824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cs
	ct = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cr
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iK
	Fn9870(m, b+5104, b+1728, b+1712, b+1696)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iM
	goto P
a9:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iC
	Fn8778(m, b+2608, b+1968)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(ck+-1) {
		goto bV
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto ae
	}
	goto o
bb:
	ci = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cj
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cj
	Fn9192(m, b+5104, b+1776, b+1760)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iy
	goto bc
ae:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cl
	Fn10157(m, b+5104, b+1936, 97264, 4222680)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ar
	cn = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ar
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iG
	Fn9870(m, b+5104, b+1920, b+1904, b+1888)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iI
	goto ad
bV:
	if ck == 0 {
		goto o
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iE
	eG = Fn10003(m, b+1952)
	a = m.M
	if eG == 0 {
		goto o
	}
	goto ae
af:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jS
	goto U
p:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jO
	Fn9106(m, b+5104, b+1488, b+1472, b+1456)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jQ
	goto af
T:
	Fn10017(m, 42, 97192)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 42, 96824)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	s = base.I32_trunc_sat_f64_u(lz)
	goto bf
Q:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iX
	Fn9166(m, b+5104, b+1680, 151256, b+1664, 4222752, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto R
bh:
	H = base.I32_trunc_sat_f64_u(lB)
	goto bi
S:
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i5
	Fn9162(m, b+5104, b+1648, 151256, 4222824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto bk
bn:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cH
	Fn10157(m, b+5104, b+1312, 97256, 6238896)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ax
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jG
	Fn9876(m, b+5104, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jI
	goto U
bm:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jq
	Fn8778(m, b+2528, b+1600)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if 1 < uint64(cE+-1) {
		goto bW
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto ag
	}
	goto p
bo:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jk
	Fn8733(m, b+5104, b+1360, b+1344, b+1328)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jm
	goto bp
ag:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cF
	Fn10157(m, b+5104, b+1568, 97256, 4223040)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = av
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jy
	Fn9876(m, b+5104, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jA
	goto af
bW:
	if cE == 0 {
		goto p
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = js
	e3 = Fn10003(m, b+1584)
	a = m.M
	if e3 == 0 {
		goto p
	}
	goto ag
ah:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kz
	goto W
q:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = T
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	Fn9052(m, b+5104, b+1136, b+1120, b+1104)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kx
	goto ah
V:
	Fn10017(m, 42, 97192)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cM
	Fn10157(m, b+2848, b+976, 129848, 6238968)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kp
	Fn9870(m, b+5104, b+960, b+944, b+928)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kr
	goto W
br:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j9
	Fn8778(m, b+2496, b+1232)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(cL+-1) {
		goto bX
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto ai
	}
	goto q
bt:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = S
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	Fn8724(m, b+5104, b+1024, b+1008, b+992)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = j5
	goto bu
ai:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kd
	Fn10157(m, b+5104, b+1200, 129848, 4223184)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kh
	Fn9870(m, b+5104, b+1184, b+1168, b+1152)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kj
	goto ah
bX:
	if cL == 0 {
		goto q
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = kb
	fg = Fn10003(m, b+1216)
	a = m.M
	if fg == 0 {
		goto q
	}
	goto ai
bv:
	Fn10017(m, 42, 96824)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	t = base.I32_trunc_sat_f64_u(lF)
	goto bx
X:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kE
	Fn9166(m, b+5104, b+912, 3128, b+896, 4223256, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto Y
bz:
	K = base.I32_trunc_sat_f64_u(lH)
	goto bA
Z:
	kJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kK
	Fn9162(m, b+5104, b+880, 3128, 4223328)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto bC
bD:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kN
	Fn9872(m, b+5104, b+864)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kP
	goto bE
l:
	kS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kT
	Fn10155(m, b+5104, b+784, 151256, 4223400, 1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cR
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kU
	ah = base.I32_wrap_i64(cR)
	if ah < 6 {
		goto r
	}
	lK = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.B2i32(ah == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lK) == 0) != 0 {
		goto r
	}
	if ah|128 == 195 {
		goto r
	}
	cS = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cT
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	Fn9293(m, b+5104, b+768, b+752)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kY
bY:
	cU = 4691796573066100736
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cU
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cV
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k2
	Fn9233(m, b+5104, b+736, b+720)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cX
	cY = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cY
	cZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cZ
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = i
	c0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	Fn9125(m, b+2432, b+704, b+688, b+672, b+656)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k4
	Fn10015(m, b+640)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	if cQ == 0 {
		goto l
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kR
	fw = Fn10003(m, b+848)
	a = m.M
	if fw != 0 {
		goto bG
	}
	goto l
r:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = k0
	goto bY
bH:
	N = base.I32_trunc_sat_f64_u(lL)
	goto bI
aa:
	k7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = k8
	Fn9162(m, b+5104, b+832, 444352, 4223472)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto bK
bL:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(l0))) = c3
	goto b
}
func Fn1362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bZ, a, b0, b1, b2, f, e, d, b3, b4, b5, F, b6, b7, b8, b9 int32
	var G, ca, cb, cc, cd, H, ce, cf, cg, ch, I, ci, cj, ck, cl, J int32
	var cm, cn, co, cp, cq, cr, K, L, cs, ct, cu, cv, N, cw, cx, cy int32
	var cz, cA, O, cB, cC, cD, P, cE, cF, cG, cH, cI, cJ, cK, Q, R int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, S, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, T, dn, do, dp, U, V, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4 int32
	var c, d5, d6, W, d7, d8, X, d9, ea, eb, ec, ed, Y, ee, ef, Z int64
	var aa, eg, eh, ab, ac, ei, ej, ad, ek, el, ae, af, em, en, ag, eo int64
	var ep, w, eq, ah, er, es, ai, et, eu, aj, ak, ev, ew, ex, ey, ez int64
	var al, eA, eB, am, eC, eD, an, eE, eF, eG, ao, eH, eI, ap, eJ, eK int64
	var aq, eL, ar, eM, eN, as, eO, eP, at, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, k, e0, e1, e2, e3, e4, e5, e6, e7, e8, au, av, x int64
	var e9, fa, fb, fc, fd, fe, aw, ax, ff, fg, fh, ay, az, fi, fj, l int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, aA, ft, fu, fv, fw, fx, fy int64
	var fz, aB, aC, aD, fA, fB, aE, aF, fC, fD, fE, fF, fG, fH, fI, aG int64
	var aH, aI, fJ, fK, aJ, aK, fL, fM, fN, fO, fP, fQ, fR, aL, aM, aN int64
	var fS, fT, aO, aP, fU, fV, fW, fX, fY, fZ, f0, aQ, aR, aS, f1, f2 int64
	var f3, f4, f5, f6, f7, y, f8, f9, ga, gb, gc, gd, ge, gf, gg, aT int64
	var aU, aV, gh, gi, aW, aX, aY, gj, gk, aZ, gl, gm, gn, gp, gq, gr int64
	var gs, a0, a1, a2, a3, gt, gu, a4, gv, gw, a5, gx, gy, gz, gA, gB int64
	var a6, a7, a8, a9, gC, gD, gE, gF, gG, ba, gH, gI, gJ, gK, gL, bb int64
	var gM, gN, gO, gP, n, bc, bd, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var be, bf, o, gZ, g0, g1, g2, bg, g3, g4, g5, p, bh, bi, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, bj, bk, bl, bm, hf, hg, hh, bn, bo int64
	var bp, hi, hj, hk, hl, bq, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, br, hW, hX, hY, hZ, g int64
	var h0, h1, h2, h3, bs, h4, h5, h6, bt, h7, h8, h9, ia, bu, ib, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int64
	var iu, iv, iw, ix, iy, bv, bw, q, iz, iA, iB, iC, bx, by, iD, iE int64
	var iF, bz, bA, bB, iG, iH, iI, iJ, i, iK, r, iL, iM, iN, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, s, t, jj int64
	var jk, jl, jm, bC, bD, h, jn, jo, jp, jq, bE, jr, js, bF, jt, ju int64
	var j, jv, u, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, bG, bH, v, jS, jT, jU, jV int64
	var bI int64
	var jW, bJ, bK, bL, bM, jX, jY, jZ, bN, bO, bP, j0, j1, j2, bQ, j3 float64
	var bR, j4, j5, bS, j6, j7, bT, bU, bV, j8, j9, bW, bX, bY, z, A float64
	var ka, B, C, D, E float64
	bZ = m.G0
	a = bZ - 5920
	m.G0 = a
	if 33030144 <= uint32(a+3856) {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(b0-(a+3856)) < 131073 {
		goto g
	}
	Fn8678(m, a+3856)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = d6
	Fn10157(m, a+3840, a+2000, 125304, 5686152)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3848))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	jW = *(*float64)(unsafe.Add(b, uint32(a)+3840))
	d = e + base.I32_trunc_sat_f64_u(jW)
	b3 = *(*int32)(unsafe.Add(b, uint32(d)))
	switch b3 + -7 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694965228138397696
c:
	m.G0 = a + 5920
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = bW
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = by
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iF
	Fn10157(m, a+5904, a+736, 747848, 5686656)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bz
	Fn1361(m, a+3680, l1, a+720)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	if 1 < uint64(bB+-1) {
		goto M
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+3680))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto i
	}
j:
	jt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ju
	Fn10157(m, a+5904, a+528, 747848, 5687016)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = j
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = jv
	if j == 0 {
		goto N
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	if j != 7 {
		u = j
		E = D
		goto k
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		u = j
		E = D
		goto k
	}
N:
	u = 195
	E = float64(781680)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = u
	if u&4294967167 != 67 {
		goto O
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jx
P:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if jC&4294967167 != 67 {
		goto Q
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jE
R:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jK
	Fn10157(m, a+3760, a+480, 724936, 5687088)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jM
	Fn9896(m, a+3744, a+464)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	if jN&4294967167 != 67 {
		goto S
	}
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jP
l:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = bH
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 4694961586006130688
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jT
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4694962204481421312
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jV
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = v
	bI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bI
	Fn10143(m, l0, 7, a+2880)
	b = m.M
	goto c
m:
	bW = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = bT
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = bm
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hh
	Fn10157(m, a+5904, a+1104, 747848, 5687232)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bn
	Fn1361(m, a+3616, l1, a+1088)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	if 1 < uint64(bp+-1) {
		goto T
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+3616))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto o
	}
p:
	h9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ia
	Fn10157(m, a+5904, a+896, 747848, 5687592)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bu
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ib
	if bu&4294967167 != 67 {
		goto U
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = id
V:
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if ij&4294967167 != 67 {
		goto W
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = il
X:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ir
	Fn10157(m, a+3776, a+848, 725136, 5687664)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = it
	Fn9896(m, a+3760, a+832)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	if iu&4294967167 != 67 {
		goto Y
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = iw
Z:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bw
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4694962341920374784
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4694962204481421312
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = q
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bx
	Fn10143(m, l0, 7, a+2576)
	b = m.M
	goto c
q:
	bT = float64(127448)
	goto n
d:
	bg = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = bg
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(l1)
	U = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = base.F64_convert_i32_u(U)
	V = e + U
	g3 = int64(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[24]))))
	j7 = *(*float64)(unsafe.Add(b, uint32(V)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g5
	Fn10157(m, a+3776, a+368, 473728, 5686512)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = p
	bh = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bh
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g9
	Fn9876(m, a+3760, a+352, a+336, a+320, a+304)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	if ha&4294967167 != 67 {
		goto aa
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = hc
ab:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = bk
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = 4694961104969793536
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = 4694961448567177216
	Fn10143(m, l0, 3, a+3168)
	b = m.M
	goto c
r:
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = bR
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = a9
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gE
	Fn10157(m, a+3760, a+1824, 212688, 5688600)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(b, uint32(a)+3768))
	if dh != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = 1
	j4 = *(*float64)(unsafe.Add(b, uint32(a)+3760))
	di = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(j4))))
	*(*float64)(unsafe.Add(b, uint32(a)+3744)) = base.F64_convert_i32_u(di)
ad:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 4607182418800017408
	ba = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ba
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	if gH != ba {
		goto ae
	}
	j5 = *(*float64)(unsafe.Add(b, uint32(a)+3744))
	if base.F64_gt(j5, float64(1)) == 0 {
		goto s
	}
af:
	bS = float64(474904)
ag:
	*(*float64)(unsafe.Add(b, uint32(a)+3728)) = bS
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = bb
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = gM
	dm = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	T = e + dm
	gN = int64(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = gN
	j6 = *(*float64)(unsafe.Add(b, uint32(T)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = j6
	gO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gP
	Fn10157(m, a+3648, a+1760, 212688, 5688672)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = n
	bc = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bc
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bc
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gT
	Fn9876(m, a+3600, a+1744, a+1728, a+1712, a+1696)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	if gU&4294967167 != 67 {
		goto ah
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = gW
ai:
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = bf
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4694964747102060544
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = 4694964815821537280
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = g2
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = 4693622587001929728
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 0
	Fn10143(m, l0, 7, a+2112)
	b = m.M
	goto c
t:
	bR = float64(474904)
	goto r
aj:
	gv = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gw
	Fn10157(m, a+5904, a+1632, 747848, 5688816)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = a5
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = gx
	if a5&4294967167 != 67 {
		goto ak
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = gz
al:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 4694965434296827904
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 0
	Fn10143(m, l0, 3, a+2016)
	b = m.M
	goto c
am:
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = a3
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gu
	a4 = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = a3
	dd = Fn10130(m, a+1664, a+1648)
	b = m.M
	if dd != 0 {
		goto aj
	}
	goto b
u:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4694965021979967488
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 0
	Fn10143(m, l0, 3, a+2064)
	b = m.M
	goto c
an:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = gs
	Fn9072(m, a+5904, a+1936)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = 4607182418800017408
	aZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = aZ
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if gl != aZ {
		goto ao
	}
	j3 = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	if base.F64_gt(j3, float64(1)) == 0 {
		goto w
	}
	goto t
ap:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gk
	Fn9872(m, a+3808, a+1872)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto v
x:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = 4694964334785200128
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 0
	Fn10143(m, l0, 3, a+2288)
	b = m.M
	goto c
aq:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gi
	Fn9072(m, a+5904, a+1552)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto x
ar:
	fA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fB
	Fn10157(m, a+5904, a+1440, 444352, 5687880)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aE
	cT = Fn10129(m, a+1424, 722592, 9)
	b = m.M
	if cT == 0 {
		goto as
	}
	fC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fD
	Fn10157(m, a+3808, a+1408, 722640, 5687952)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if fE&4294967167 != 67 {
		goto at
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fG
au:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = 4694962960395665408
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2480)
	b = m.M
	goto c
y:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 4694962548078804992
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2528)
	b = m.M
	goto c
av:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fz
	Fn9072(m, a+5904, a+1456)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto y
e:
	bT = float64(127432)
	goto n
aw:
	if w == 0 {
		goto e
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fx
	cQ = Fn10003(m, a+1120)
	b = m.M
	if cQ != 0 {
		goto q
	}
	goto e
f:
	bW = float64(127440)
	goto h
ax:
	if ae == 0 {
		goto f
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fv
	cP = Fn10003(m, a+752)
	b = m.M
	if cP != 0 {
		goto m
	}
	goto f
ay:
	fb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fc
	Fn10157(m, a+3824, a+400, 473728, 5686368)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(b, uint32(a)+3832))
	if cI != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 1
	jZ = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	cJ = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jZ))))
	bN = base.F64_convert_i32_u(cJ)
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = bN
	bP = bN
aA:
	if base.F64_eq(bP, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(l1)
	P = e + l1
	eX = int64(*(*uint8)(unsafe.Add(b, uint32(P)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = eX
	jY = *(*float64)(unsafe.Add(b, uint32(P)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = jY
	eY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eZ
	Fn10157(m, a+3760, a+64, 45304, 5686296)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e3
	Fn9870(m, a+3744, a+48, a+32, a+16)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	if e4&4294967167 != 67 {
		goto aB
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = e6
aC:
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = av
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = 4694960486494502912
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = 4694960692652933120
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = 4694960830091886592
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = x
	Fn10143(m, l0, 5, a+3328)
	b = m.M
	goto c
aD:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eU
	Fn9072(m, a+5904, a+80)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto A
G:
	if f != 195 {
		goto aE
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	O = cz
aF:
	if O != 105 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ar
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eN
	as = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ar
	cB = Fn10130(m, a+1984, a+1968)
	b = m.M
	if cB == 0 {
		goto b
	}
	eO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eP
	Fn10157(m, a+5904, a+1952, 747848, 5688744)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = at
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = eQ
	if at&4294967167 != 67 {
		goto an
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = eS
	goto u
L:
	if f != 195 {
		goto aG
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	N = cu
aH:
	if N != 117 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ao
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eI
	ap = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ao
	cw = Fn10130(m, a+1920, a+1904)
	b = m.M
	if cw == 0 {
		goto b
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eK
	Fn10157(m, a+5904, a+1888, 212688, 5688528)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aq
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = eL
	if base.I32_wrap_i64(aq) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = 1
	jX = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	cy = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(jX))))
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = base.F64_convert_i32_u(cy)
	goto v
K:
	if f != 195 {
		goto aI
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	K = cq
aJ:
	L = K & 65535
	if L == 105 {
		goto am
	}
	if L != 110 {
		goto b
	}
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = al
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eB
	am = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = al
	cs = Fn10130(m, a+1600, a+1584)
	b = m.M
	if cs == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = eD
	Fn10157(m, a+5904, a+1568, 748272, 5688456)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = an
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = eE
	if an&4294967167 != 67 {
		goto aq
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = eG
	goto x
J:
	if f != 195 {
		goto aK
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	J = ck
aL:
	if J != 105 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ah
	er = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = es
	ai = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ah
	cm = Fn10130(m, a+1536, a+1520)
	b = m.M
	if cm == 0 {
		goto b
	}
	et = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eu
	Fn10157(m, a+5904, a+1504, 444352, 5687736)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aj
	co = Fn10129(m, a+1488, 726216, 11)
	b = m.M
	if co == 0 {
		goto ar
	}
	ev = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ew
	Fn10157(m, a+3808, a+1472, 142880, 5687808)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if ex&4294967167 != 67 {
		goto av
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ez
	goto y
F:
	if f != 195 {
		goto aM
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = cg
aN:
	if I != 116 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = af
	em = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = en
	ag = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = af
	ci = Fn10130(m, a+1168, a+1152)
	b = m.M
	if ci == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ep
	Fn10157(m, a+5904, a+1136, 723208, 5687160)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = w
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = eq
	if 1 < uint64(w+-1) {
		goto aw
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto e
	}
	goto q
E:
	if f != 195 {
		goto aO
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = cc
aP:
	if H != 116 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = ac
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ej
	ad = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ac
	ce = Fn10130(m, a+800, a+784)
	b = m.M
	if ce == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = el
	Fn10157(m, a+3824, a+768, 723208, 5686584)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	if 1 < uint64(ae+-1) {
		goto ax
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) != 1 {
		goto f
	}
	goto m
I:
	if f != 195 {
		goto aQ
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = b8
aR:
	if G != 105 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = Y
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ef
	Z = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = Y
	ca = Fn10130(m, a+432, a+416)
	b = m.M
	if ca != 0 {
		goto ay
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = aa
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eh
	ab = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aa
	cb = Fn10130(m, a+160, a+144)
	b = m.M
	if cb == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694965228138397696
	goto c
H:
	if f != 195 {
		goto aS
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = b4
aT:
	if F != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = W
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3840))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3848))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d8
	X = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	b6 = Fn10130(m, a+128, a+112)
	b = m.M
	if b6 == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ea
	Fn10157(m, a+3824, a+96, 232304, 5686224)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	if eb&4294967167 != 67 {
		goto aD
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ed
	goto A
aS:
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = b5
	goto aT
aQ:
	b9 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = b9
	goto aR
aO:
	cd = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cd
	goto aP
aM:
	ch = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = ch
	goto aN
aK:
	cl = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	J = cl
	goto aL
aI:
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	K = cr
	goto aJ
aG:
	cv = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	N = cv
	goto aH
aE:
	cA = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	O = cA
	goto aF
aB:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a))) = e8
	Fn9072(m, a+5904, a)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aC
z:
	ax = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ax
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = base.F64_convert_i32_u(Q)
	R = e + Q
	ff = int64(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[26]))))
	j0 = *(*float64)(unsafe.Add(b, uint32(R)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(b, uint32(a)+3760)) = j0
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fh
	Fn10157(m, a+3744, a+272, 473728, 5686440)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ay = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ay
	az = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ay
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fj
	Fn9878(m, a+3728, a+256, a+240)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fn
	Fn9870(m, a+3712, a+224, a+208, a+192)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if fo&4294967167 != 67 {
		goto aU
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fq
aV:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4694960967530840064
	ft = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ft
	j1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = j1
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4694960486494502912
	Fn10143(m, l0, 3, a+3248)
	b = m.M
	goto c
aW:
	if base.I32_wrap_i64(aw) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bO) != 1 {
		goto d
	}
	goto z
az:
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fe
	Fn9872(m, a+3808, a+384)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+3808))
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if aw != 1 {
		goto aW
	}
	bP = bO
	goto aA
aU:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fs
	Fn9072(m, a+5904, a+176)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto aV
as:
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fK
	Fn10157(m, a+5904, a+1376, 444352, 5688024)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aJ
	cX = Fn10129(m, a+1360, 206696, 8)
	b = m.M
	if cX == 0 {
		goto aX
	}
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fM
	Fn10157(m, a+3808, a+1344, 206696, 5688096)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if fN&4294967167 != 67 {
		goto aY
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fP
aZ:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 4694963372712525824
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2432)
	b = m.M
	goto c
at:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fI
	Fn9072(m, a+5904, a+1392)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto au
aX:
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fT
	Fn10157(m, a+5904, a+1312, 444352, 5688168)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aO
	c1 = Fn10129(m, a+1296, 244120, 5)
	b = m.M
	if c1 == 0 {
		goto a0
	}
	fU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fV
	Fn10157(m, a+3808, a+1280, 137896, 5688240)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	if fW&4294967167 != 67 {
		goto a1
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = fY
a2:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = aR
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4694963716309909504
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 0
	Fn10143(m, l0, 3, a+2384)
	b = m.M
	goto c
aY:
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fR
	Fn9072(m, a+5904, a+1328)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aZ
a0:
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3824)) = base.F64_convert_i32_u(l1)
	S = e + l1
	f1 = int64(*(*uint8)(unsafe.Add(b, uint32(S)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = f1
	j2 = *(*float64)(unsafe.Add(b, uint32(S)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = j2
	f2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = f3
	Fn10157(m, a+3792, a+1248, 444352, 5688312)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = f7
	Fn9878(m, a+5904, a+1232, a+1216)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if y == 0 {
		goto B
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if y != 7 {
		goto a3
	}
	if base.I32_trunc_sat_f64_u(bQ) == 0 {
		goto B
	}
a3:
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+3776)) = bQ
a4:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	if gc&4294967167 != 67 {
		goto a5
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ge
a6:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4694964197346246656
	Fn10143(m, l0, 3, a+2336)
	b = m.M
	goto c
a1:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = f0
	Fn9072(m, a+5904, a+1264)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto a2
B:
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f9
	Fn10157(m, a+3760, a+1200, 444352, 5688384)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = gb
	goto a4
a5:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gg
	Fn9072(m, a+5904, a+1184)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto a6
w:
	bR = float64(0)
	goto r
ao:
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gq
	da = Fn10149(m, a+1856, a+1840)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 1 {
		goto t
	}
	goto w
ak:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gB
	Fn9072(m, a+5904, a+1616)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto al
ac:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = gG
	Fn9872(m, a+3744, a+1808)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ad
s:
	bS = float64(0)
	goto ag
ae:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gL
	dk = Fn10149(m, a+1792, a+1776)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 1 {
		goto af
	}
	goto s
ah:
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gY
	Fn9072(m, a+5904, a+1680)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ai
aa:
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = he
	Fn9072(m, a+5904, a+288)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ab
o:
	hk = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hl
	Fn10157(m, a+5904, a+1056, 747848, 5687304)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = bq
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = hm
	if bq&4294967167 != 67 {
		goto a7
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ho
a8:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hu
	Fn10157(m, a+3792, a+1024, 760432, 5687376)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	if hv&4294967167 != 67 {
		goto a9
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = hx
ba:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	if hC&4294967167 != 67 {
		goto bb
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = hE
bc:
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hK
	Fn10157(m, a+3744, a+976, 725136, 5687448)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hM
	Fn9896(m, a+3728, a+960)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	if hN&4294967167 != 67 {
		goto bd
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = hP
be:
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hV
	Fn10157(m, a+5904, a+928, 760424, 5687520)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	j8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = br
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = j8
	if br&4294967167 != 67 {
		goto bf
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hX
bg:
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = 4694962341920374784
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = h1
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = 4694961929603514368
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = g
	bs = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bs
	j9 = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = g
	bt = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bt
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = h4
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = j9
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bs
	Fn10143(m, l0, 11, a+2688)
	b = m.M
	goto c
T:
	if bp == 0 {
		goto p
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hj
	dv = Fn10003(m, a+1072)
	b = m.M
	if dv == 0 {
		goto p
	}
	goto o
a7:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hq
	Fn9072(m, a+5904, a+1040)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto a8
a9:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hz
	Fn9072(m, a+5904, a+1008)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto ba
bb:
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hG
	Fn9072(m, a+5904, a+992)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bc
bd:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hR
	Fn9072(m, a+5904, a+944)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto be
bf:
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hZ
	Fn9072(m, a+2864, a+912)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bg
U:
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3832))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3824))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ig
	Fn9072(m, a+5904, a+880)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto V
W:
	im = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = in
	Fn9072(m, a+5904, a+864)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto X
Y:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = iy
	Fn9072(m, a+5904, a+816)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto Z
i:
	iI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = iJ
	Fn10157(m, a+5904, a+688, 747848, 5686728)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = i
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = iK
	if i == 0 {
		goto bh
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+3824))
	if i != 7 {
		r = i
		A = z
		goto C
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		r = i
		A = z
		goto C
	}
bh:
	r = 195
	A = float64(781680)
C:
	*(*float64)(unsafe.Add(b, uint32(a)+3808)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = r
	if r&4294967167 != 67 {
		goto bi
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = iM
bj:
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iS
	Fn10157(m, a+3776, a+656, 760432, 5686800)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	if iT&4294967167 != 67 {
		goto bk
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = iV
bl:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	if i0&4294967167 != 67 {
		goto bm
	}
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = i2
bn:
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = i8
	Fn10157(m, a+3728, a+608, 724936, 5686872)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ja
	Fn9896(m, a+3712, a+592)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	if jb&4294967167 != 67 {
		goto bo
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jd
bp:
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	ka = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	Fn10157(m, a+5904, a+560, 760424, 5686944)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if s == 0 {
		goto bq
	}
	B = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	if s != 7 {
		t = s
		C = B
		goto D
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		t = s
		C = B
		goto D
	}
bq:
	t = 195
	C = float64(781712)
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3664)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = t
	if t&4294967167 != 67 {
		goto br
	}
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = jk
bs:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = bD
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = 4694961586006130688
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = jo
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = 4694961929603514368
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = jq
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = h
	bE = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bE
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = js
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = ji
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = ka
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = h
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bF
	Fn10143(m, l0, 11, a+2992)
	b = m.M
	goto c
M:
	if bB == 0 {
		goto j
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = iH
	dO = Fn10003(m, a+704)
	b = m.M
	if dO == 0 {
		goto j
	}
	goto i
bi:
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = iO
	Fn9072(m, a+5904, a+672)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto bj
bk:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3784))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3776))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iX
	Fn9072(m, a+5904, a+640)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bl
bm:
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = i4
	Fn9072(m, a+5904, a+624)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto bn
bo:
	je = *(*int64)(unsafe.Add(b, uint32(a)+3720))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3712))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = jf
	Fn9072(m, a+5904, a+576)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto bp
br:
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = jm
	Fn9072(m, a+5904, a+544)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto bs
O:
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3816))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3808))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = jz
	Fn9072(m, a+5904, a+512)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto P
Q:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = jG
	Fn9072(m, a+5904, a+496)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto R
S:
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3752))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3744))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jR
	Fn9072(m, a+5904, a+448)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn1530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c4, b, c5, c6, c7, c8, c9, aq, da, db, dc, dd, de, df, ar, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, as, du, dv int32
	var g, k, dw, dx, dy, dz, at, au, dA, dB, dC, dD, dE, av, dF, dG int32
	var dH, dI, aw, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ax, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ay, az, d5, d6, d7, d8 int32
	var d9, aA, ea, eb, ec, ed, aB, ee, ef, eg, eh, n, A, aC, ei, ej int32
	var ek, el, em, en, eo, o, B, aD, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var c, eI, eJ, aE, eK, eL, aF, eM, eN, eO, C, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, aG, eX, eY, aH, eZ, e0, e1, D, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, aI, fa, fb, fc, fd, fe, ff, fg, aJ, aK, fh, fi, fj int64
	var fk, fl, aL, aM, aN, fm, fn, fo, fp, aO, fq, aP, l, fr, fs, ft int64
	var fu, fv, fw, fx, fy, aQ, fz, E, fA, fB, aR, fC, fD, fE, aS, fF int64
	var aT, aU, fG, fH, aV, fI, fJ, fK, fL, fM, aW, fN, fO, fP, fQ, aX int64
	var h, fR, fS, fT, R, aY, aZ, a0, a1, fU, fV, fW, fX, F, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, a2, f8, f9, a3, a4, S, T, ga int64
	var gb, gc, gd, ge, gf, a5, a6, a7, a8, gg, gh, gi, gj, G, gk, gl int64
	var gm, gn, gp, gq, gr, gs, gt, gu, a9, ba, gv, gw, H, gx, gy, gz int64
	var gA, gB, gC, gD, gE, bb, gF, gG, gH, gI, bc, bd, gJ, gK, gL, gM int64
	var gN, gO, gP, gQ, gR, gS, gT, gU, I, gV, gW, gX, gY, gZ, g0, g1 int64
	var J, g2, g3, be, g4, g5, g6, g7, bf, i, g8, g9, ha, K, hb, hc int64
	var hd, bg, bh, bi, bj, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, bk, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, bl int64
	var hD, hE, bm, bn, U, V, hF, hG, hH, hI, hJ, hK, hL, hM, bo, bp int64
	var bq, br, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bs, hZ int64
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, bt, il, im, in, io, ip, iq, ir, is, L, bu, bv int64
	var bw, it, W, bx, by, bz, bA, iu, X, bB, bC, bD, bE, iv, Y, bF int64
	var bG, bH, bI, iw, Z, bJ, bK, bL, ix, aa, N, bM, bN, bO, iy, ab int64
	var O, bP, bQ, bR, iz, ac, iA, iB, iC, iD, iE, iF, iG, iH, bS, iI int64
	var bT, bU, iJ, iK, bV, iL, iM, bW, bX, iN, iO, iP, iQ, ad, iR, iS int64
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, ae, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, bY, jq, jr, js, jt, ju, jv, P, bZ, b0, b1, b2, jw, af int64
	var b3, b4, b5, b6, jx, ag, b7, b8, b9, ca, jy, ah, cb, cc, cd, jz int64
	var ai, ce, cf, cg, jA, aj, ch, ci, cj, jB, ak, jC, jD, jE, jF, jG int64
	var jH, Q, ck, cl, cm, cn, co, jI, al, cp, cq, cr, cs, jJ, am, ct int64
	var cu, cv, jK, an, cw, cx, cy, cz, jL, ao, cA, cB, cC, cD, jM, ap int64
	var jN, jO, jP, jQ, jR, jS int64
	var cE, cF, jT, cG, cH, jU, cI, cJ, jV, cK, jW, jX, cL, d, jY, jZ float64
	var j0, j1, j2, j3, cM, cN, cO, j4, cP, cQ, j5, cR, cS, j6, j, cT float64
	var cU, cV, j7, cW, cX, j8, j9, p, q, r, e, f, ka, cY, cZ, c0 float64
	var c1, kb, c2, c3, kc, kd, s, t, u, v, w, x, y, z float64
	c4 = m.G0
	b = c4 - 5344
	m.G0 = b
	if 33030144 <= uint32(b+3280) {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c5-(b+3280)) < 131073 {
		goto A
	}
	Fn8678(m, b+3280)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eJ
	Fn1527(m, b+5328, l1, b+2256)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(aE+-1) {
		goto aw
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto B
	}
C:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eW
	Fn1528(m, b+5328, l1, b+2128)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(aG+-1) {
		goto ax
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto D
	}
E:
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e9
	Fn1529(m, b+5328, l1, b+2000)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(aI+-1) {
		goto ay
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		goto c
	}
az:
	aJ = 195
	cK = float64(587528)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = cK
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if aK == 1 {
		aL = aK
		goto aB
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fi
	Fn9067(m, b+5328, b+1936)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fk
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	aL = fl
aB:
	if base.I32_wrap_i64(aL) != 4 {
		goto aC
	}
	aM = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aN
	Fn9085(m, b+2800, b+1920)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fp
	Fn9070(m, b+5328, 0, b+1904, b+1888)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aO
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fq
	jW = *(*float64)(unsafe.Add(a, uint32(l5)))
	l = aO
	d = jW
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = d
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fs
	Fn10157(m, b+3248, b+1872, 585704, 4519392)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if ft != 1 {
		goto F
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if fu != 1 {
		goto F
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	if base.F64_gt(jY, jZ) != 0 {
		goto G
	}
aE:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	k = g + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	j2 = *(*float64)(unsafe.Add(a, uint32(k)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aS
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fF
	Fn10157(m, b+5328, b+1824, 587208, 4519536)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aU
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fH
	j3 = *(*float64)(unsafe.Add(a, uint32(k)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aT
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aV
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fI
	Fn10157(m, b+3168, b+1808, 587280, 4519608)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fM
	Fn1529(m, b+5328, l1, b+1792)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(aW+-1) {
		goto aF
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto H
	}
I:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fQ
	Fn10157(m, b+3136, b+1760, 146384, 4519680)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, _consts[30]))
	if dB != 0 {
		cO = float64(87744)
		goto aG
	}
	dC = Fn9340(m)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cO = base.F64_convert_i32_u(dC)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = cO
	aX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aX
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aX
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fT
	Fn9128(m, b+3120, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if R == 0 {
		goto aH
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	av = base.I32_trunc_sat_f64_u(j4)
	if R != 7 {
		goto J
	}
	if av != 0 {
		goto J
	}
aH:
	Fn10017(m, 42, 97192)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 5344
	return
B:
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = c9 + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+112)))
	jT = *(*float64)(unsafe.Add(a, uint32(aq)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aF
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eM
	Fn10157(m, b+3248, b+2224, 587240, 4518888)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eO
	Fn10157(m, b+3216, b+2208, 433376, 4518960)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = C
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eU
	Fn9876(m, l0, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
aw:
	if aE == 0 {
		goto C
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eL
	c8 = Fn10003(m, b+2240)
	a = m.M
	if c8 == 0 {
		goto C
	}
	goto B
D:
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = df + l1
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+112)))
	jU = *(*float64)(unsafe.Add(a, uint32(ar)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aH
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eZ
	Fn10157(m, b+3248, b+2096, 587224, 4519104)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e1
	Fn10157(m, b+3216, b+2080, 433376, 4519176)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = D
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e7
	Fn9876(m, l0, b+2064, b+2048, b+2032, b+2016)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
ax:
	if aG == 0 {
		goto E
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eY
	de = Fn10003(m, b+2112)
	a = m.M
	if de == 0 {
		goto E
	}
	goto D
c:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fd
	Fn10157(m, b+3264, b+1968, 587568, 4519320)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ff
	Fn9919(m, b+5328, b+1952)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	jV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	aJ = fg
	cK = jV
	goto aA
ay:
	if aI == 0 {
		goto c
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fb
	dk = Fn10003(m, b+1984)
	a = m.M
	if dk != 0 {
		goto az
	}
	goto c
aC:
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aP
	jX = *(*float64)(unsafe.Add(a, uint32(l5)))
	cL = base.F64_add(jX, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l5))) = cL
	l = aP
	d = cL
	goto aD
G:
	dt = *(*int32)(unsafe.Add(a, _consts[1]))
	as = dt + l1
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(as)+112)))
	j0 = *(*float64)(unsafe.Add(a, uint32(as)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fz
	Fn10157(m, b+5328, b+64, 587184, 4519464)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = j1
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fB
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fE
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
F:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fy
	dr = Fn10149(m, b+1856, b+1840)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 1 {
		goto aE
	}
	goto G
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = j
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g3
	Fn1529(m, b+5328, l1, b+1120)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(be+-1) {
		goto aI
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto L
	}
M:
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g7
	Fn10157(m, b+3104, b+1088, 146384, 4520112)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if d6 != 0 {
		cV = float64(87744)
		goto aJ
	}
	d7 = Fn9340(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cV = base.F64_convert_i32_u(d7)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cV
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bf
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bf
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ha
	Fn9128(m, b+5328, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = K
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hb
	if K == 0 {
		goto aK
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aA = base.I32_trunc_sat_f64_u(j7)
	if K != 7 {
		goto N
	}
	if aA != 0 {
		goto N
	}
aK:
	Fn10017(m, 42, 97192)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	at = 0
	au = Fn10106(m, at, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+au))) = at
	J = 72
	j = base.F64_convert_i32_u(au)
	goto K
aF:
	if aW == 0 {
		goto I
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fO
	dz = Fn10003(m, b+1776)
	a = m.M
	if dz == 0 {
		goto I
	}
	goto H
J:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[18]))
	dI = Fn10113(m, dH+5098, dG)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(dI)
	aw = base.I32_wrap_i64(R)
	if aw == 81 {
		goto aL
	}
	if aw != 72 {
		goto aM
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g+av)+12))
	if dJ == 0 {
		goto aN
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aY
	Fn10157(m, b+3040, b+1536, 97256, 4519824)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a0
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fX
	Fn9870(m, b+3072, b+1520, b+1504, b+1488)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
aO:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f5
O:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if ax == 81 {
		goto aP
	}
	if ax != 72 {
		goto aQ
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dT = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(j5))+12))
	if dT == 0 {
		goto aR
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gu
	Fn10157(m, b+5328, b+1248, 435952, 4519968)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a9
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gw
	Fn9881(m, b+3056, b+1232, b+1216)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aS:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gC
P:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	J = g1
	j = j6
	goto K
Q:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gs
	goto O
d:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = G
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	Fn9106(m, b+5328, b+1584, b+1568, b+1552)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gq
	goto Q
aM:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a5
	Fn10157(m, b+3008, b+1424, 97256, 6257904)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a7
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gj
	Fn9870(m, b+3088, b+1408, b+1392, b+1376)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto O
aL:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f7
	Fn8778(m, b+2688, b+1680)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(a2+-1) {
		goto aT
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto R
	}
	goto d
aN:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = F
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = F
	Fn8733(m, b+5328, b+1472, b+1456, b+1440)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f3
	goto aO
R:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a3
	Fn10157(m, b+5328, b+1648, 97256, 4519896)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = S
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gd
	Fn9870(m, b+5328, b+1632, b+1616, b+1600)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gf
	goto Q
aT:
	if a2 == 0 {
		goto d
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f9
	dN = Fn10003(m, b+1664)
	a = m.M
	if dN == 0 {
		goto d
	}
	goto R
S:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = g0
	goto P
e:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = I
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = I
	Fn9055(m, b+5328, b+1280, b+1264)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gY
	goto S
aQ:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gO
	Fn10157(m, b+3024, b+1168, 435952, 6257976)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gS
	Fn9881(m, b+5328, b+1152, b+1136)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gU
	goto P
aP:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gE
	Fn8778(m, b+2640, b+1360)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(bb+-1) {
		goto aU
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto T
	}
	goto e
aR:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = H
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = H
	Fn8739(m, b+5328, b+1200, b+1184)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gA
	goto aS
T:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gI
	Fn10157(m, b+5328, b+1328, 435952, 4520040)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bc
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gK
	Fn9881(m, b+5328, b+1312, b+1296)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gM
	goto S
aU:
	if bb == 0 {
		goto e
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gG
	dX = Fn10003(m, b+1344)
	a = m.M
	if dX == 0 {
		goto e
	}
	goto T
U:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ik
	Fn10157(m, b+5328, b+544, 444304, 4520472)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bt
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if im != 1 {
		goto V
	}
	if bt != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_add(j8, j9)
aV:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = L
	bu = J + -1
	if 3 < uint64(bu) {
		goto f
	}
	switch base.I32_wrap_i64(bu) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aW
	}
	bv = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bv) {
		goto aX
	}
	bw = bv
aY:
	W = bw
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = W
	p = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	by = bx + -1
	if 3 < uint64(by) {
		goto g
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aZ
	}
	bz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(bz) {
		goto a0
	}
	bA = bz
a1:
	X = bA
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = X
	q = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto h
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a2
	}
	bD = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bD) {
		goto a3
	}
	bE = bD
a4:
	Y = bE
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Y
	r = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	bG = bF + -1
	if 3 < uint64(bG) {
		goto i
	}
	switch base.I32_wrap_i64(bG) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto a5
	}
	bH = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(bH) {
		goto a6
	}
	bI = bH
a7:
	Z = bI
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Z
	bJ = l + -1
	if 3 < uint64(bJ) {
		goto j
	}
	switch base.I32_wrap_i64(bJ) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto a8
	}
	bK = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(bK) {
		goto a9
	}
	bL = bK
ba:
	aa = bL
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aa
	e = *(*float64)(unsafe.Add(a, uint32(l6)))
	N = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bM = N + -1
	if 3 < uint64(bM) {
		goto k
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bb
	}
	bN = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bN) {
		goto bc
	}
	bO = bN
bd:
	ab = bO
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ab
	f = *(*float64)(unsafe.Add(a, uint32(l7)))
	O = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bP = O + -1
	if 3 < uint64(bP) {
		goto l
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto be
	}
	bQ = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bQ) {
		goto bf
	}
	bR = bQ
bg:
	ac = bR
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ac
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iF
	Fn9895(m, b+5328, b+496, b+480, b+464, 7, b+2440)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(l1)
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(k)+112)))
	ka = *(*float64)(unsafe.Add(a, uint32(k)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iI
	Fn10157(m, b+2976, b+448, 587256, 4520544)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bT = 4680796921302876160
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bT
	bU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bU
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = iK
	Fn8778(m, b+2424, b+432)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	if 1 < uint64(bV+-1) {
		goto bh
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2424))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto ad
	}
ae:
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i4
	Fn10157(m, b+2912, b+288, 587584, 4520832)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ae
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = i5
	if 1 < uint64(ae+-1) {
		goto bi
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) != 1 {
		goto m
	}
af:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jf
	Fn9881(m, b+5328, b+240, b+224)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jh
bj:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jp
	Fn10157(m, b+5328, b+208, 444304, 4520976)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bY
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if jr != 1 {
		goto ag
	}
	if bY != 1 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_add(kc, kd)
bk:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = P
	s = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto n
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bl
	}
	b1 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(b1) {
		goto bm
	}
	b2 = b1
bn:
	af = b2
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = af
	t = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto o
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bo
	}
	b5 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(b5) {
		goto bp
	}
	b6 = b5
bq:
	ag = b6
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ag
	u = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	b8 = b7 + -1
	if 3 < uint64(b8) {
		goto p
	}
	switch base.I32_wrap_i64(b8) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto br
	}
	b9 = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(b9) {
		goto bs
	}
	ca = b9
bt:
	ah = ca
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ah
	cb = l + -1
	if 3 < uint64(cb) {
		goto q
	}
	switch base.I32_wrap_i64(cb) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bu
	}
	cc = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(cc) {
		goto bv
	}
	cd = cc
bw:
	ai = cd
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ai
	ce = N + -1
	if 3 < uint64(ce) {
		goto r
	}
	switch base.I32_wrap_i64(ce) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bx
	}
	cf = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cf) {
		goto by
	}
	cg = cf
bz:
	aj = cg
al:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aj
	ch = O + -1
	if 3 < uint64(ch) {
		goto s
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bA
	}
	ci = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ci) {
		goto bB
	}
	cj = ci
bC:
	ak = cj
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ak
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jH
	Fn9895(m, b+5328, b+160, b+144, b+128, 6, b+2344)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Q
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	w = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto t
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bD
	}
	cn = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(cn) {
		goto bE
	}
	co = cn
bF:
	al = co
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = al
	x = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	cq = cp + -1
	if 3 < uint64(cq) {
		goto u
	}
	switch base.I32_wrap_i64(cq) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto bG
	}
	cr = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cr) {
		goto bH
	}
	cs = cr
bI:
	am = cs
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = am
	ct = ck + -1
	if 3 < uint64(ct) {
		goto v
	}
	switch base.I32_wrap_i64(ct) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bJ
	}
	cu = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(cu) {
		goto bK
	}
	cv = cu
bL:
	an = cv
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = an
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto w
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto bM
	}
	cy = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(cy) {
		goto bN
	}
	cz = cy
bO:
	ao = cz
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ao
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cB = cA + -1
	if 3 < uint64(cB) {
		goto x
	}
	switch base.I32_wrap_i64(cB) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto bP
	}
	cC = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(cC) {
		goto bQ
	}
	cD = cC
bR:
	ap = cD
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ap
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jS
	Fn9895(m, l0, b+112, b+96, b+80, 5, b+2272)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto b
L:
	ay = 0
	az = Fn10106(m, ay, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+az))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(az)
	goto U
aI:
	if be == 0 {
		goto M
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g5
	d4 = Fn10003(m, b+1104)
	a = m.M
	if d4 == 0 {
		goto M
	}
	goto L
N:
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[18]))
	ed = Fn10113(m, ec+5099, eb)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(ed)
	Fn9120(m, b+5328, 2)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hd
	aB = base.I32_wrap_i64(K)
	if aB == 81 {
		goto bS
	}
	if aB != 72 {
		goto bT
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g+aA)+12))
	if ee == 0 {
		goto bU
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	Fn10157(m, b+2992, b+800, 221528, 4520328)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bi
	he = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hj
	Fn9876(m, b+5328, b+784, b+768, b+752, b+736)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hl
bV:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hA
as:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ib
	goto U
at:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = h9
	goto as
y:
	eo = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	o = Fn10049(m, eo, 72)
	a = m.M
	B = g + o
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o + 16
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hW
	Fn10109(m, o, aD, b+896)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hY
	Fn10109(m, o, 1, b+880)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(o)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h5
	Fn8959(m, b+5328, b+864, b+848, b+832, b+816)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = h7
	goto at
bT:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	Fn10157(m, b+2960, b+624, 221528, 6258048)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bq
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hS
	Fn9876(m, b+5328, b+608, b+592, b+576, b+560)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = hU
	goto as
bS:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hC
	Fn8778(m, b+2544, b+1008)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(bl+-1) {
		goto bW
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto au
	}
	goto y
bU:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	n = Fn10049(m, eh, 72)
	a = m.M
	A = g + n
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hn
	Fn10109(m, n, aC, b+720)
	a = m.M
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hp
	Fn10109(m, n, 1, b+704)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(n)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hw
	Fn9194(m, b+5328, b+688, b+672, b+656, b+640)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hy
	goto bV
au:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bm
	Fn10157(m, b+5328, b+976, 221528, 4520400)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hK
	Fn9876(m, b+5328, b+960, b+944, b+928, b+912)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hM
	goto at
bW:
	if bl == 0 {
		goto y
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hE
	ej = Fn10003(m, b+992)
	a = m.M
	if ej == 0 {
		goto y
	}
	goto au
V:
	in = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iq
	Fn9558(m, b+5328, b+528, b+512)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = is
	goto aV
f:
	W = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto W
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
bX:
	it = Fn9997(m, j)
	a = m.M
	W = it
	goto W
aX:
	bw = 9221120237041090560
	goto aY
g:
	X = bx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto X
aZ:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bY
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto g
	}
bY:
	iu = Fn9997(m, p)
	a = m.M
	X = iu
	goto X
a0:
	bA = 9221120237041090560
	goto a1
h:
	Y = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto Y
a2:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bZ
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto h
	}
bZ:
	iv = Fn9997(m, q)
	a = m.M
	Y = iv
	goto Y
a3:
	bE = 9221120237041090560
	goto a4
i:
	Z = bF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto Z
a5:
	if base.F64_ge(r, float64(0)) == 0 {
		goto b0
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto i
	}
b0:
	iw = Fn9997(m, r)
	a = m.M
	Z = iw
	goto Z
a6:
	bI = 9221120237041090560
	goto a7
j:
	aa = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto aa
a8:
	if base.F64_ge(d, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto j
	}
b1:
	ix = Fn9997(m, d)
	a = m.M
	aa = ix
	goto aa
a9:
	bL = 9221120237041090560
	goto ba
k:
	ab = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto ab
bb:
	if base.F64_ge(e, float64(0)) == 0 {
		goto b2
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto k
	}
b2:
	iy = Fn9997(m, e)
	a = m.M
	ab = iy
	goto ab
bc:
	bO = 9221120237041090560
	goto bd
l:
	ac = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto ac
be:
	if base.F64_ge(f, float64(0)) == 0 {
		goto b3
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto l
	}
b3:
	iz = Fn9997(m, f)
	a = m.M
	ac = iz
	goto ac
bf:
	bR = 9221120237041090560
	goto bg
ad:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	Fn10157(m, b+2896, b+400, 96720, 4520616)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iQ
	Fn10157(m, b+2864, b+384, 587584, 4520688)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ad
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iR
	if 1 < uint64(ad+-1) {
		goto b4
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) != 1 {
		goto z
	}
av:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i2
	Fn9870(m, b+2928, b+336, b+320, b+304)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto bj
bh:
	if bV == 0 {
		goto ae
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iM
	eu = Fn10003(m, b+416)
	a = m.M
	if eu == 0 {
		goto ae
	}
	goto ad
z:
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iV
	Fn10157(m, b+5328, b+352, 164720, 4520760)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iW
	kb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = kb
	goto av
b4:
	if ad == 0 {
		goto z
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iT
	ex = Fn10003(m, b+368)
	a = m.M
	if ex != 0 {
		goto av
	}
	goto z
m:
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i9
	Fn10157(m, b+2880, b+256, 164720, 4520904)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jb
	goto af
bi:
	if ae == 0 {
		goto m
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i7
	eB = Fn10003(m, b+272)
	a = m.M
	if eB != 0 {
		goto af
	}
	goto m
ag:
	js = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jv
	Fn9558(m, b+2848, b+192, b+176)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bk
n:
	af = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto ah
bl:
	if base.F64_ge(s, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto n
	}
b5:
	jw = Fn9997(m, s)
	a = m.M
	af = jw
	goto ah
bm:
	b2 = 9221120237041090560
	goto bn
o:
	ag = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ai
bo:
	if base.F64_ge(t, float64(0)) == 0 {
		goto b6
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto o
	}
b6:
	jx = Fn9997(m, t)
	a = m.M
	ag = jx
	goto ai
bp:
	b6 = 9221120237041090560
	goto bq
p:
	ah = b7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aj
br:
	if base.F64_ge(u, float64(0)) == 0 {
		goto b7
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
b7:
	jy = Fn9997(m, u)
	a = m.M
	ah = jy
	goto aj
bs:
	ca = 9221120237041090560
	goto bt
q:
	ai = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto ak
bu:
	if base.F64_ge(d, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto q
	}
b8:
	jz = Fn9997(m, d)
	a = m.M
	ai = jz
	goto ak
bv:
	cd = 9221120237041090560
	goto bw
r:
	aj = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto al
bx:
	if base.F64_ge(e, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto r
	}
b9:
	jA = Fn9997(m, e)
	a = m.M
	aj = jA
	goto al
by:
	cg = 9221120237041090560
	goto bz
s:
	ak = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto am
bA:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ca
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto s
	}
ca:
	jB = Fn9997(m, f)
	a = m.M
	ak = jB
	goto am
bB:
	cj = 9221120237041090560
	goto bC
t:
	al = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto an
bD:
	if base.F64_ge(w, float64(0)) == 0 {
		goto cb
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto t
	}
cb:
	jI = Fn9997(m, w)
	a = m.M
	al = jI
	goto an
bE:
	co = 9221120237041090560
	goto bF
u:
	am = cp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto ao
bG:
	if base.F64_ge(x, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto u
	}
cc:
	jJ = Fn9997(m, x)
	a = m.M
	am = jJ
	goto ao
bH:
	cs = 9221120237041090560
	goto bI
v:
	an = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto ap
bJ:
	if base.F64_ge(v, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto v
	}
cd:
	jK = Fn9997(m, v)
	a = m.M
	an = jK
	goto ap
bK:
	cv = 9221120237041090560
	goto bL
w:
	ao = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto aq
bM:
	if base.F64_ge(y, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto w
	}
ce:
	jL = Fn9997(m, y)
	a = m.M
	ao = jL
	goto aq
bN:
	cz = 9221120237041090560
	goto bO
x:
	ap = cA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto ar
bP:
	if base.F64_ge(z, float64(0)) == 0 {
		goto cf
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto x
	}
cf:
	jM = Fn9997(m, z)
	a = m.M
	ap = jM
	goto ar
bQ:
	cD = 9221120237041090560
	goto bR
}
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cY, b, cZ, c0, e, ah, c, x, c1, ai, c2, c3, c4, g, c5, N int32
	var c6, aj, ak, c7, c8, c9, da, O, db, al, am, dc, dd, de, df, P int32
	var dg, an, ao, dh, di, dj, dk, Q, dl, ap, aq, dm, dn, do, dp, R int32
	var dq, ar, as, dr, ds, dt, du, S, dv, at, au, dw, dx, dy, dz, T int32
	var dA, av, aw, dB, dC, dD, dE, U, dF, ax, ay, dG, dH, dI, dJ, V int32
	var dK, az, aA, dL, dM, dN, dO, W, dP, aB, aC, dQ, dR, dS, dT, X int32
	var dU, aD, aE, dV, dW, dX, dY, dZ, Y, d0, aF, aG, d1, d2, d3, f int32
	var d4, aH, d5, d6, aI, d7, d8, aJ, d9, ea, aK, eb, ec, aL, ed, ee int32
	var aM, ef, aN, aO, eg, eh, aP, ei, aQ, aR, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, aS, Z, h, aT, et, eu, aU, ev, aa, ew, ex, ey int32
	var aV, aW, ez, eA, ab, aX, aY, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, q, y, aZ, eR, eS, eT, eU, eV, r int32
	var s, eW, eX, eY, a0, ac, i, a1, eZ, e0, a2, e1, ad, e2, e3, e4 int32
	var a3, e5, e6, e7, t, e8, a4, a5, j, a6, ae, e9, fa, fb, a7, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var d, a8, fm, fn, fo, a9, ba, fp, fq, fr, fs, ft, fu, fv, fw, bb int64
	var fx, fy, fz, bc, bd, fA, fB, fC, fD, fE, fF, fG, fH, be, fI, fJ int64
	var fK, bf, bg, fL, fM, fN, fO, fP, fQ, fR, fS, bh, fT, fU, fV, bi int64
	var bj, fW, fX, fY, fZ, f0, f1, f2, f3, bk, f4, f5, f6, bl, bm, f7 int64
	var f8, f9, ga, gb, gc, gd, ge, bn, gf, gg, gh, bo, bp, gi, gj, gk int64
	var gl, gm, gn, gp, gq, bq, gr, gs, gt, br, bs, gu, gv, gw, gx, gy int64
	var gz, gA, gB, bt, gC, gD, gE, bu, bv, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, bw, gN, gO, gP, bx, by, gQ, gR, gS, gT, gU, gV, gW, gX, bz int64
	var gY, gZ, g0, bA, bB, g1, g2, g3, g4, g5, g6, g7, g8, bC, g9, ha int64
	var hb, bD, bE, hc, hd, he, hf, hg, hh, hi, hj, bF, hk, hl, hm, bG int64
	var bH, hn, ho, hp, hq, bI, hr, z, hs, ht, hu, hv, hw, hx, hy, hz int64
	var bJ, hA, hB, hC, bK, bL, hD, hE, hF, hG, bM, A, hH, bN, B, hI int64
	var bO, C, hJ, bP, D, hK, bQ, E, hL, bR, F, hM, bS, G, hN, bT int64
	var bU, H, hO, bV, bW, I, hP, bX, hQ, hR, hS, hT, hU, hV, bY, bZ int64
	var b0, b1, hW, hX, hY, hZ, J, h0, h1, h2, h3, h4, h5, h6, h7, af int64
	var b2, b3, b4, h8, h9, b5, b6, k, ia, ib, l, b7, b8, ic, id, ie int64
	var ig, ih, ii, ij, b9, ca, ik, il, im, in, cb, cc, io, ip, cd, ce int64
	var iq, ir, is, it, cf, cg, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int64
	var iE, iF, ch, ci, iG, iH, cj, ck, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, cl, iW, iX, iY, iZ, i0, i1, i2, i3, i4 int64
	var cm, cn, co, i5, cp, i6, i7, i8, K, cq, i9, ja, jb, jc, jd, je int64
	var cr, cs, ct, cu, jf, cv, jg, jh, ji, jj, n, jk, jl, jm, jn, o int64
	var cw, cx, jo, jp, jq, jr, js, cy, cz, jt, cA, ju, cB, L, jv, jw int64
	var cC, jx, p, jy, ag, cD, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, u, jN, jO, jP, jQ, cE, cF, jR, jS, jT, jU, jV int64
	var jW, jX, jY int64
	var jZ, cG, j0, j1, j2, j3, j4, cH, j5, j6, j7, j8, j9, cI, ka, kb float64
	var kc, kd, ke, cJ, kf, kg, kh, ki, kj, cK, kk, kl, km, kn, ko, cL float64
	var kp, kq, kr, ks, kt, cM, ku, kv, kw, kx, ky, cN, kz, kA, kB, kC float64
	var kD, cO, kE, kF, kG, kH, kI, cP, kJ, kK, kL, kM, kN, cQ, kO, kP float64
	var kQ, kR, kS, cR, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4 float64
	var k5, k6, k7, k8, k9, la, lb, lc, cS, cT, ld, le, lf, lg, cU, cV float64
	var lh, v, li, lj, cW, lk, w, cX float64
	cY = m.G0
	b = cY - 5392
	m.G0 = b
	if 33030144 <= uint32(b+3344) {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+3344)) < 131073 {
		goto r
	}
	Fn8678(m, b+3344)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
r:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	e = Fn10114(m, l1, 3)
	a = m.M
	ah = 2
	Fn9120(m, b+3312, ah)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	x = c + base.I32_trunc_sat_f64_u(jZ)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4607182418800017408
	c1 = 1
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(c1)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if ai != 0 {
		goto z
	}
	c2 = Fn10115(m, 177832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(c2)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a8
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fo
	Fn9394(m, b+3328, b+2368, 2163192, b+2352)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
A:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a9
	ba = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ba
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a9
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fs
	Fn9304(m, b+3328, b+2336, b+2320, b+2304)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fu
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	c5 = Fn10113(m, g+473, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cG = base.F64_convert_i32_u(c5)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cG
	N = 2
	Fn9120(m, b+3040, N)
	a = m.M
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = fw
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j0))+24)) = 4607182418800017408
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j1))+16)) = uint8(N)
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j2))+32)) = cG
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	c6 = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j3))+17)) = uint8(c6)
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aj = c + base.I32_trunc_sat_f64_u(j4)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(N)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if ak != 0 {
		goto B
	}
	c7 = Fn10115(m, 177856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(c7)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bb
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fz
	Fn9394(m, b+3040, b+2288, 2163264, b+2272)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
C:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bc
	bd = 4682451136546865152
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bd
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bc
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fD
	Fn9304(m, b+3040, b+2256, b+2240, b+2224)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fF
	da = Fn10113(m, g+474, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cH = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cH
	O = 2
	Fn9120(m, b+3040, O)
	a = m.M
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = fH
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j5))+24)) = 4607182418800017408
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j6))+16)) = uint8(O)
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j7))+32)) = cH
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	db = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(j8))+17)) = uint8(db)
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	al = c + base.I32_trunc_sat_f64_u(j9)
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(O)
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if am != 0 {
		goto D
	}
	dc = Fn10115(m, 177888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(dc)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = be
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fK
	Fn9394(m, b+3040, b+2208, 2163336, b+2192)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
E:
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bf
	bg = 4683568790116499456
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bg
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bf
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fO
	Fn9304(m, b+3040, b+2176, b+2160, b+2144)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fQ
	df = Fn10113(m, g+475, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cI = base.F64_convert_i32_u(df)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cI
	P = 2
	Fn9120(m, b+3040, P)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = fS
	ka = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ka))+24)) = 4607182418800017408
	kb = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kb))+16)) = uint8(P)
	kc = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kc))+32)) = cI
	kd = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dg = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kd))+17)) = uint8(dg)
	ke = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	an = c + base.I32_trunc_sat_f64_u(ke)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(P)
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if ao != 0 {
		goto F
	}
	dh = Fn10115(m, 177920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(dh)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bh
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fV
	Fn9394(m, b+3040, b+2128, 2163408, b+2112)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
G:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bi
	bj = 4685344501395357696
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bj
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bi
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fZ
	Fn9304(m, b+3040, b+2096, b+2080, b+2064)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f1
	dk = Fn10113(m, g+476, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cJ = base.F64_convert_i32_u(dk)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cJ
	Q = 2
	Fn9120(m, b+3040, Q)
	a = m.M
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = f3
	kf = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kf))+24)) = 4607182418800017408
	kg = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kg))+16)) = uint8(Q)
	kh = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kh))+32)) = cJ
	ki = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dl = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ki))+17)) = uint8(dl)
	kj = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ap = c + base.I32_trunc_sat_f64_u(kj)
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(Q)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	if aq != 0 {
		goto H
	}
	dm = Fn10115(m, 177952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(dm)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bk
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f6
	Fn9394(m, b+3040, b+2048, 2163480, b+2032)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
I:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bl
	bm = 4683567140849057792
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bm
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bl
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ga
	Fn9304(m, b+3040, b+2016, b+2000, b+1984)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gc
	dp = Fn10113(m, g+477, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cK = base.F64_convert_i32_u(dp)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cK
	R = 2
	Fn9120(m, b+3040, R)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ge
	kk = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kk))+24)) = 4607182418800017408
	kl = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kl))+16)) = uint8(R)
	km = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(km))+32)) = cK
	kn = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dq = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kn))+17)) = uint8(dq)
	ko = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ar = c + base.I32_trunc_sat_f64_u(ko)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(R)
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if as != 0 {
		goto J
	}
	dr = Fn10115(m, 177984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(dr)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bn
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gh
	Fn9394(m, b+3040, b+1968, 2163552, b+1952)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
K:
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bo
	bp = 4682452236058492928
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bp
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bo
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gl
	Fn9304(m, b+3040, b+1936, b+1920, b+1904)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gn
	du = Fn10113(m, g+478, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cL = base.F64_convert_i32_u(du)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cL
	S = 2
	Fn9120(m, b+3040, S)
	a = m.M
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gq
	kp = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kp))+24)) = 4607182418800017408
	kq = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kq))+16)) = uint8(S)
	kr = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kr))+32)) = cL
	ks = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dv = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ks))+17)) = uint8(dv)
	kt = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	at = c + base.I32_trunc_sat_f64_u(kt)
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(S)
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if au != 0 {
		goto L
	}
	dw = Fn10115(m, 178016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(dw)
	bq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gt
	Fn9394(m, b+3040, b+1888, 2163624, b+1872)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
M:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = br
	bs = 4683566041337430016
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bs
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = br
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gx
	Fn9304(m, b+3040, b+1856, b+1840, b+1824)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gz
	dz = Fn10113(m, g+479, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cM = base.F64_convert_i32_u(dz)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cM
	T = 2
	Fn9120(m, b+3040, T)
	a = m.M
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gB
	ku = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ku))+24)) = 4607182418800017408
	kv = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kv))+16)) = uint8(T)
	kw = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kw))+32)) = cM
	kx = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dA = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kx))+17)) = uint8(dA)
	ky = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	av = c + base.I32_trunc_sat_f64_u(ky)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(T)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if aw != 0 {
		goto N
	}
	dB = Fn10115(m, 178048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(dB)
	bt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bt
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gE
	Fn9394(m, b+3040, b+1808, 2163696, b+1792)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
O:
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bu
	bv = 4683563842314174464
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bv
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bu
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gI
	Fn9304(m, b+3040, b+1776, b+1760, b+1744)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gK
	dE = Fn10113(m, g+480, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cN = base.F64_convert_i32_u(dE)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cN
	U = 2
	Fn9120(m, b+3040, U)
	a = m.M
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gM
	kz = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kz))+24)) = 4607182418800017408
	kA = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kA))+16)) = uint8(U)
	kB = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kB))+32)) = cN
	kC = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dF = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kC))+17)) = uint8(dF)
	kD = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ax = c + base.I32_trunc_sat_f64_u(kD)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(U)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if ay != 0 {
		goto P
	}
	dG = Fn10115(m, 178080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(dG)
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bw
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gP
	Fn9394(m, b+3040, b+1728, 2163768, b+1712)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
Q:
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bx
	by = 4683561643290918912
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = by
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bx
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gT
	Fn9304(m, b+3040, b+1696, b+1680, b+1664)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gV
	dJ = Fn10113(m, g+481, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cO = base.F64_convert_i32_u(dJ)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cO
	V = 2
	Fn9120(m, b+3040, V)
	a = m.M
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gX
	kE = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kE))+24)) = 4607182418800017408
	kF = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kF))+16)) = uint8(V)
	kG = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kG))+32)) = cO
	kH = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dK = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kH))+17)) = uint8(dK)
	kI = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	az = c + base.I32_trunc_sat_f64_u(kI)
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(V)
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if aA != 0 {
		goto R
	}
	dL = Fn10115(m, 178112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(dL)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bz
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g0
	Fn9394(m, b+3040, b+1648, 2163840, b+1632)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
S:
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bA
	bB = 4684973416220983296
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bB
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bA
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = g4
	Fn9304(m, b+3040, b+1616, b+1600, b+1584)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = g6
	dO = Fn10113(m, g+482, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cP = base.F64_convert_i32_u(dO)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cP
	W = 2
	Fn9120(m, b+3040, W)
	a = m.M
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g8
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kJ))+24)) = 4607182418800017408
	kK = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kK))+16)) = uint8(W)
	kL = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kL))+32)) = cP
	kM = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dP = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kM))+17)) = uint8(dP)
	kN = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aB = c + base.I32_trunc_sat_f64_u(kN)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(W)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	if aC != 0 {
		goto T
	}
	dQ = Fn10115(m, 178144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(dQ)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bC
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hb
	Fn9394(m, b+3040, b+1568, 2163912, b+1552)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
U:
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bD
	bE = 4682461032151515136
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bE
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bD
	he = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hf
	Fn9304(m, b+3040, b+1536, b+1520, b+1504)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hh
	dT = Fn10113(m, g+483, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cQ = base.F64_convert_i32_u(dT)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cQ
	X = 2
	Fn9120(m, b+3040, X)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hj
	kO = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kO))+24)) = 4607182418800017408
	kP = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kP))+16)) = uint8(X)
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kQ))+32)) = cQ
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	dU = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kR))+17)) = uint8(dU)
	kS = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aD = c + base.I32_trunc_sat_f64_u(kS)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(X)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if aE != 0 {
		goto V
	}
	dV = Fn10115(m, 178176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dV)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bF
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hm
	Fn9394(m, b+3040, b+1488, 2163984, b+1472)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
W:
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bG
	bH = 4684972316709355520
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bH
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bG
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hq
	Fn9304(m, b+3040, b+1456, b+1440, b+1424)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bI
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hr
	if base.I32_wrap_i64(bI) == 0 {
		goto X
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = z
	hs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = z
	Fn9166(m, b+3040, b+1408, 178208, b+1392, 2759568, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = hx
	dZ = Fn10113(m, g+484, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 6
	cR = base.F64_convert_i32_u(dZ)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cR
	Y = 2
	Fn9120(m, b+3040, Y)
	a = m.M
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hz
	kT = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kT))+24)) = 4607182418800017408
	kU = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kU))+16)) = uint8(Y)
	kV = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kV))+32)) = cR
	kW = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	d0 = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kW))+17)) = uint8(d0)
	kX = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aF = c + base.I32_trunc_sat_f64_u(kX)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(Y)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if aG != 0 {
		goto Y
	}
	d1 = Fn10115(m, 178224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(d1)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bJ
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hC
	Fn9394(m, b+3040, b+1376, 2164056, b+1360)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
Z:
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bK
	bL = 4683560543779291136
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bL
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bK
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hG
	Fn9304(m, b+3040, b+1344, b+1328, b+1312)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	f = c + e
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = c + d4
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+400)))
	kY = *(*float64)(unsafe.Add(a, uint32(aH)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = kY
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = A
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hH
	Fn9881(m, b+3040, b+1296, b+1280)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = c + d6
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+432)))
	kZ = *(*float64)(unsafe.Add(a, uint32(aI)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = kZ
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = B
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hI
	Fn9881(m, b+3040, b+1264, b+1248)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = c + d8
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aJ)+448)))
	k0 = *(*float64)(unsafe.Add(a, uint32(aJ)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hJ
	Fn9881(m, b+3040, b+1232, b+1216)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = c + ea
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(aK)+464)))
	k1 = *(*float64)(unsafe.Add(a, uint32(aK)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k1
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hK
	Fn9881(m, b+3040, b+1200, b+1184)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = c + ec
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(aL)+480)))
	k2 = *(*float64)(unsafe.Add(a, uint32(aL)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k2
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = E
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hL
	Fn9881(m, b+3040, b+1168, b+1152)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = c + ee
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+496)))
	k3 = *(*float64)(unsafe.Add(a, uint32(aM)+488))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k3
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hM
	Fn9881(m, b+3040, b+1136, b+1120)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(aN)
	aO = c + aN
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+384)))
	k4 = *(*float64)(unsafe.Add(a, uint32(aO)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k4
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hN
	Fn9881(m, b+3280, b+1104, b+1088)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = k5
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bT)
	if uint32(base.I32_wrap_i64(bT)) < 3 {
		goto aa
	}
	Fn10056(m, e)
	a = m.M
aa:
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = c + eh
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+416)))
	k6 = *(*float64)(unsafe.Add(a, uint32(aP)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bU
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = H
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hO
	Fn9881(m, b+3040, b+1072, b+1056)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bV)
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = k7
	if uint32(base.I32_wrap_i64(bV)) < 3 {
		goto ab
	}
	Fn10056(m, e)
	a = m.M
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(aQ)
	aR = c + aQ
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+512)))
	k8 = *(*float64)(unsafe.Add(a, uint32(aR)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = k8
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = I
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hP
	Fn9881(m, b+3264, b+1040, b+1024)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = k9
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bX)
	if uint32(base.I32_wrap_i64(bX)) < 3 {
		goto ac
	}
	Fn10056(m, e)
	a = m.M
ac:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hR
	Fn10157(m, b+3328, b+1008, 177664, 2759712)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hT
	Fn9551(m, b+3040, b+992)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hV
	em = Fn10113(m, g+485, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(em)
	la = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	en = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(la))+12))
	if en == 0 {
		goto ad
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bY
	Fn10157(m, b+3216, b+976, 167048, 2760000)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b0
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hZ
	Fn9870(m, b+3248, b+960, b+944, b+928)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
ae:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h7
	Fn10157(m, b+3040, b+864, 128384, 2760072)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = af
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = b2
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = b2
	b4 = af & 4294967295
	if b4 == 72 {
		goto af
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h9
	Fn9115(m, b+3040, b+848)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b5
	Fn10116(m, b+832)
	a = m.M
af:
	lb = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	aS = base.I32_trunc_sat_f64_u(lb)
	Z = c + aS
	h = 0
s:
	if b4 != 72 {
		goto ag
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aT <= h {
		goto d
	}
	if uint32(aT) <= uint32(h) {
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(et) <= uint32(h) {
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+eu+h<<3)))
	if k == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(k) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = k
f:
	co = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = co
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = i5
	if base.I32_wrap_i64(co) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(aS)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cp
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i6
	Fn9424(m, b+3040, b+368, h)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = i8
ai:
	r = b + 3216
	s = h + 1
g:
	K = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = K
	cq = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = K
	if K == 0 {
		goto t
	}
	if K != 7 {
		goto aj
	}
	le = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(le) == 0 {
		goto t
	}
aj:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ja
	Fn10157(m, b+3040, b+352, 128816, 2760144)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = je
	Fn10157(m, b+3040, b+336, 3128, 2760216)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cs
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cr
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cu
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jf
	cv = cu & 4294967295
	if cv == 72 {
		goto ak
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jh
	Fn9115(m, b+3152, b+320)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jj
	Fn10116(m, b+304)
	a = m.M
ak:
	lf = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	a0 = base.I32_trunc_sat_f64_u(lf)
	ac = c + a0
	i = 0
u:
	if cv != 72 {
		goto al
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a1 <= i {
		goto h
	}
	if uint32(a1) <= uint32(i) {
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(eZ) <= uint32(i) {
		goto i
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+e0+i<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = n
j:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cz
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jt
	if base.I32_wrap_i64(cz) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(a0)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ju
	Fn9424(m, b+3104, b+240, i)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
an:
	t = i + 1
k:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cB
	L = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = L
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jw
	v = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	Fn10157(m, b+3040, b+224, 112280, 2760288)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cC
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jx
	a4 = base.I32_wrap_i64(cC)
	if a4 != 72 {
		goto ao
	}
	if L != 1 {
		goto l
	}
	if base.F64_gt(v, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto v
	}
	j = base.I32_trunc_sat_f64_u(v)
ap:
	if 2147483646 < uint32(j) {
		goto w
	}
	if base.F64_ne(v, base.F64_convert_i32_u(j)) != 0 {
		goto w
	}
	li = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	a6 = base.I32_trunc_sat_f64_u(li)
	ae = c + a6
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(e9) <= uint32(j) {
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(fa) <= uint32(j) {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+fb+j<<3)))
	if p == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(p) {
		goto aq
	}
	w = base.F64_reinterpret_i64(p)
	u = 1
x:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = u
	if 1 < uint64(u+-1) {
		goto ar
	}
	cX = float64(0)
	if base.F64_gt(w, cX)|base.F64_lt(w, cX) == 1 {
		goto m
	}
y:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jY
	Fn9887(m, b+3040, b+16, b)
	a = m.M
	fj = m.ExcPending
	if fj == 0 {
		i = t
		goto u
	}
a:
	return
z:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(ai)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(aj)+6)) = uint16(ak)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(am)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(ao)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(ap)+6)) = uint16(aq)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(ar)+6)) = uint16(as)
	goto K
L:
	*(*uint16)(unsafe.Add(a, uint32(at)+6)) = uint16(au)
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(av)+6)) = uint16(aw)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(ay)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(aA)
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(aB)+6)) = uint16(aC)
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(aD)+6)) = uint16(aE)
	goto W
X:
	Fn10017(m, 42, 96824)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*uint16)(unsafe.Add(a, uint32(aF)+6)) = uint16(aG)
	goto Z
ad:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = J
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	Fn9190(m, b+3040, b+912, b+896, b+880)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = h5
	goto ae
as:
	Fn10017(m, 42, 96968)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cn
	goto f
d:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if ie != 0 {
		goto at
	}
	ld = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.I32_trunc_sat_f64_u(ld) == 0 {
		goto au
	}
at:
	Fn10117(m)
	a = m.M
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ih
	Fn9116(m, b+3040, b+784)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
au:
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ij
	ab = 0
	aX = Fn10106(m, ab, 2)
	a = m.M
	aY = c + aX
	*(*int32)(unsafe.Add(a, uint32(aY))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(aX)
	eB = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if eB == ab {
		goto av
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b9
	Fn10157(m, b+3232, b+768, 178256, 2760432)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = in
	Fn10157(m, b+3040, b+752, 128408, 2760504)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	Fn9551(m, b+3168, b+736)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ip
	Fn10157(m, b+3040, b+720, 112280, 2760576)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cd
	Fn9551(m, b+3136, b+704)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ir
	Fn10157(m, b+3120, b+688, 128504, 2760648)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = it
	Fn9551(m, b+3040, b+672)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cg
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	Fn9933(m, b+3040, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iD
aw:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if eS == 0 {
		goto ax
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i4
	Fn9166(m, b+3040, b+400, 178208, b+384, 2760936, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	*(*int64)(unsafe.Add(a, uint32(l0))) = cm
	m.G0 = b + 5392
	return
ag:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ib
	Fn9207(m, b+3200, b+816)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	lc = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	aa = c + base.I32_trunc_sat_f64_u(lc)
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ew) < 3 {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(ex) <= 2 {
		goto n
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+ey)+16))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = l
o:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(b8+-1) {
		goto az
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		r = b + 3200
		s = h
		goto g
	}
	goto d
ah:
	if k&4398046511104 != 0 {
		aU = b + 3040
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
n:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b7
	goto o
ay:
	if l&4398046511104 != 0 {
		aV = b + 2448
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto o
az:
	aW = b + 3200
	if b8 == 0 {
		r = aW
		s = h
		goto g
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = id
	ez = Fn10003(m, b+800)
	a = m.M
	if ez == 0 {
		r = aW
		s = h
		goto g
	}
	goto d
av:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iF
	Fn10157(m, b+3040, b+576, 128408, 2760720)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	Fn9551(m, b+3232, b+560)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iH
	Fn10157(m, b+3040, b+544, 112280, 2760792)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cj
	Fn9551(m, b+3040, b+528)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iL
	Fn10157(m, b+3168, b+512, 128504, 2760864)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iN
	Fn9551(m, b+3040, b+496)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iP
	eQ = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	q = Fn10049(m, eQ, 72)
	a = m.M
	y = c + q
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q + 16
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iR
	Fn10109(m, q, aZ, b+480)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iT
	Fn10109(m, q, 1, b+464)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iV
	Fn10109(m, q, 2, b+448)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(q)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cl
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iY
	Fn9289(m, b+3040, b+432, b+416)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i0
	goto aw
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto as
i:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cy
	goto j
h:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if jq != 0 {
		goto aA
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.I32_trunc_sat_f64_u(lh) == 0 {
		h = s
		goto s
	}
aA:
	Fn10117(m)
	a = m.M
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = js
	Fn9116(m, b+3040, b+256)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	h = s
	goto s
al:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jl
	Fn9207(m, b+3040, b+288)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jn
	lg = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	ad = c + base.I32_trunc_sat_f64_u(lg)
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(e2) < 3 {
		goto p
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(e3) <= 2 {
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+e4)+16))
	if o == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(o) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = o
q:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(cx+-1) {
		goto aC
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) != 1 {
		t = i
		goto k
	}
	goto h
am:
	if n&4398046511104 != 0 {
		a2 = b + 3040
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
p:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cw
	goto q
aB:
	if o&4398046511104 != 0 {
		a3 = b + 2416
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto q
aC:
	if cx == 0 {
		t = i
		goto k
	}
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jp
	e5 = Fn10003(m, b+272)
	a = m.M
	if e5 == 0 {
		t = i
		goto k
	}
	goto h
c:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	lk = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	w = lk
	u = jM
	goto x
l:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jL
	Fn9878(m, b+3040, b+176, b+160)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
ao:
	if a4&-129 != 67 {
		goto l
	}
	if L != 1 {
		goto l
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jH
	Fn9060(m, b+3040, b+208, b+192)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
v:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aD
	}
	a5 = 0
aE:
	j = a5
	goto ap
aD:
	a5 = -1
	goto aE
w:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jD
	Fn9878(m, b+3040, b+144, b+128)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(a6)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cD
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jz
	Fn9424(m, b+3040, b+112, j)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto c
aq:
	if p&4398046511104 == 0 {
		goto aF
	}
	a7 = b + 3040
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	lj = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cW = lj
	ag = jy
aG:
	if base.I32_wrap_i64(ag) != 0 {
		w = cW
		u = ag
		goto x
	}
	goto b
aF:
	cW = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	ag = int64(uint64(p)>>43) & 255
	goto aG
m:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jQ
	Fn10157(m, b+3040, b+80, 45712, 2760360)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cF
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cE
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jU
	Fn9897(m, b+3040, b+64, b+48, b+32)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	i = t
	goto u
ar:
	if u == 0 {
		goto y
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jO
	fg = Fn10003(m, b+96)
	a = m.M
	if fg == 0 {
		goto y
	}
	goto m
	goto m
}
func Fn5075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cV, b, cW, cX, cY, cZ, aA, c0, c1, c2, f, aB, c3, aC, c4, c5 int32
	var c6, c7, aD, c8, c9, da, db, aE, dc, dd, de, df, dg, aF, aG, dh int32
	var di, dj, r, dk, j, aH, dl, ah, aI, ai, aJ, dm, dn, do, k, aK int32
	var s, dp, dq, dr, ds, dt, du, dv, dw, aL, dx, dy, dz, aM, dA, dB int32
	var dC, dD, dE, dF, C, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, aN, dX, dY, dZ, d0, aO, e, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, aP, t, aQ, ed, aj, aR, ee int32
	var d, ef, ak, eg, u, aS, al, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, aT, l, g, aU, am, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aV, n, h, aW, an, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, D, E, aX, eU, aY, eV, aZ, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, a0, e5, e6, e7 int32
	var c, e8, e9, a1, fa, F, a2, a3, a4, a5, fb, fc, fd, fe, ff, a6 int64
	var fg, G, a7, a8, fh, fi, fj, fk, fl, fm, fn, fo, a9, fp, H, fq int64
	var fr, fs, ft, fu, fv, fw, fx, ba, fy, I, bb, bc, fz, fA, fB, fC int64
	var fD, fE, fF, fG, bd, fH, fI, be, fJ, fK, fL, fM, fN, J, fO, fP int64
	var fQ, fR, bf, fS, fT, bg, y, fU, fV, fW, bh, fX, fY, fZ, v, bi int64
	var bj, bk, f0, f1, K, bl, bm, bn, bo, bp, f2, bq, br, bs, f3, w int64
	var bt, bu, bv, L, bw, bx, f4, f5, f6, f7, f8, f9, by, ga, gb, gc int64
	var gd, ge, gf, gg, bz, bA, gh, gi, bB, gj, ao, ap, N, bC, bD, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, bE, gv, gw, gx, gy, gz, bF int64
	var gA, gB, gC, bG, gD, gE, gF, gG, gH, O, gI, gJ, gK, gL, P, bH int64
	var bI, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bJ, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, bK, Q, bL, g6, g7, g8, g9, ha, hb, hc int64
	var hd, bM, bN, he, hf, bO, hg, aq, ar, R, hh, hi, hj, hk, hl, hm int64
	var hn, ho, hp, hq, hr, hs, ht, hu, bP, hv, hw, hx, hy, hz, hA, hB int64
	var bQ, bR, bS, hC, hD, hE, S, bT, hF, hG, hH, hI, hJ, hK, hL, bU int64
	var hM, hN, hO, hP, hQ, hR, bV, bW, bX, hS, hT, hU, hV, hW, hX, hY int64
	var bY, bZ, b0, hZ, h0, h1, h2, h3, b1, h4, h5, h6, h7, b2, o, b3 int64
	var b4, h8, h9, ia, as, b5, b6, b7, ib, T, b8, b9, ic, id, ca, ie int64
	var ig, ih, ii, cb, ij, U, cc, cd, ik, il, ce, im, at, au, V, in int64
	var io, ip, iq, cf, ir, av, aw, W, is, it, iu, iv, iw, ix, cg, ch int64
	var iy, iz, ci, iA, iB, iC, iD, cj, ck, p, cl, cm, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, X, iZ, i0, i1, i2, cn, co, Y, i3, i4, i5, i6, i7, i8, i9 int64
	var ja, jb, jc, jd, je, cp, jf, jg, jh, ji, jj, cq, q, cr, cs, jk int64
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, Z, jz int64
	var jA, jB, jC, ct, cu, aa, jD, jE, jF, jG, jH, jI, jJ, jK, cv, jL int64
	var jM, jN, jO, jP, cw, jQ, ax, ay, ab, jR, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, cx, x, cy, cz, cA, cB, j1, j2, ac, cC, j3, j4, j5 int64
	var j6, j7, ad, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, cD int64
	var kk, ae, cE, cF, kl, km, kn, ko, kp, kq, kr, ks int64
	var kt, ku, af, kv, kw, kx, ky, kz, cG, cH, ag, cI, az, kA, kB, kC float64
	var kD, kE, kF, kG, kH, cJ, kI, kJ, cK, cL, cM, kK, kL, z, kM, kN float64
	var kO, cN, cO, kP, kQ, cP, cQ, kR, i, cR, kS, cS, cT, kT, kU, kV float64
	var kW, kX, kY, A, kZ, k0, B, cU, k1, k2, k3 float64
	_, _ = dl, eg
	cV = m.G0
	b = cV - 6336
	m.G0 = b
	if 33030144 <= uint32(b+4272) {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cW-(b+4272)) < 131073 {
		goto l
	}
	Fn8678(m, b+4272)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e9
	cY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if cY != 0 {
		goto m
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if base.I32_trunc_sat_f64_u(kt) != 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = cZ + l2
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+32)))
	ku = *(*float64)(unsafe.Add(a, uint32(aA)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a1
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	Fn10157(m, b+4208, b+80, 183536, 2925888)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = F
	a2 = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	Fn9870(m, b+4176, b+64, b+48, b+32)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c2 == 0 {
		goto J
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fe
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 6336
	return
a:
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = e4 + l2
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+32)))
	k3 = *(*float64)(unsafe.Add(a, uint32(a0)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cD
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kk
	Fn10157(m, b+4224, b+2880, 179040, 2926752)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ae
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cF
	kl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = km
	Fn9870(m, b+4192, b+2864, b+2848, b+2832)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e7 == 0 {
		goto K
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kq
	Fn10004(m, l0, b+2816, b+2800)
	a = m.M
	goto b
g:
	ht = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hu
	Fn8719(m, b+6320, b+1728)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.F64_eq(kL, float64(0)) != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	z = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = z
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aO + l2
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	kM = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bP
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hv
	Fn10157(m, b+4224, b+592, 178600, 2926968)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = hx
	if f == 81 {
		goto M
	}
	if f != 72 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(af))+12))
	if d2 == 0 {
		goto O
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hB
	Fn10157(m, b+4112, b+432, 97256, 2927040)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = z
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bR
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	kN = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bS
	hC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hD = *(*int64)(unsafe.Add(a, uint32(l5)))
	hE = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hC
	Fn9870(m, b+4176, b+416, b+400, b+384)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
P:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = hJ
o:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ad
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kb
	Fn9870(m, b+6320, b+256, b+240, b+224)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kd
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e3 == 0 {
		goto Q
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kh
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
J:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hs
	goto b
m:
	af = *(*float64)(unsafe.Add(a, uint32(l5)))
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	f = base.I32_wrap_i64(ff)
	if f == 7 {
		goto R
	}
	if f != 2 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_u(af)
	if aB == 1 {
		goto S
	}
	if aB != 0 {
		goto h
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = c3 + l2
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(aC)+32)))
	kv = *(*float64)(unsafe.Add(a, uint32(aC)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a6
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fg
	Fn10157(m, b+4224, b+3008, 179296, 2925960)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = G
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a8
	fh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fi
	Fn9870(m, b+4192, b+2992, b+2976, b+2960)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c6 == 0 {
		goto T
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fm
	Fn10004(m, l0, b+2944, b+2928)
	a = m.M
	goto b
h:
	if f&-129 != 67 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = db + l2
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+32)))
	kx = *(*float64)(unsafe.Add(a, uint32(aE)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fy
	Fn10157(m, b+4224, b+176, 188632, 2926104)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	fz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fA
	Fn9870(m, b+4192, b+160, b+144, b+128)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if de == 0 {
		goto V
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fE
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
R:
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = c7 + l2
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+32)))
	kw = *(*float64)(unsafe.Add(a, uint32(aD)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a9
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fp
	Fn10157(m, b+4224, b+3088, 186200, 2926032)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = H
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fr
	Fn9881(m, b+4208, b+3072, b+3056)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if da == 0 {
		goto W
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fv
	Fn10004(m, l0, b+3040, b+3024)
	a = m.M
	goto b
T:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
W:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fx
	goto b
U:
	switch f + -1 {
	case 0:
		goto X
	default:
	case 3:
		goto Y
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gX
	Fn5073(m, b+6320, l2, b+2016)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if 1 < uint64(bJ+-1) {
		goto Z
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto p
	}
	goto g
V:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fG
	goto b
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 0
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = bE
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if gv != bE {
		goto aa
	}
	kH = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_lt(kH, float64(0)) != 0 {
		goto q
	}
	goto n
X:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bd
	df = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if df != 1 {
		goto r
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fI
	Fn8709(m, b+6320, b+2592)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.F64_eq(ky, float64(0)) != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = aF + l2
	be = int64(*(*uint8)(unsafe.Add(a, uint32(aG)+32)))
	kz = *(*float64)(unsafe.Add(a, uint32(aG)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = be
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fJ
	Fn10157(m, b+4224, b+2272, 186552, 2926176)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fN
	Fn8819(m, b+4192, b+2256)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = J
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fR
	Fn9870(m, b+4160, b+2240, b+2224, b+2208)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aL = aF
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 0
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = by
	ga = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ga != by {
		goto ac
	}
	kE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_lt(kE, float64(0)) == 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	aM = aL + l2
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+32)))
	kG = *(*float64)(unsafe.Add(a, uint32(aM)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bB
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gj
	Fn10157(m, b+6320, b+2128, 195712, 2926536)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ao
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = N
	bC = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ao
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gl
	Fn9876(m, b+6320, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = gn
ad:
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC == 0 {
		goto ae
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gs
	Fn10004(m, l0, b+2048, b+2032)
	a = m.M
	goto b
r:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bf
	fS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fT
	r = b + 2576
	dk = m.G0
	j = dk - 32
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(r)+8)))
	if bg == 1 {
		goto af
	}
	cG = float64(0)
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = cG
	if bg != 1 {
		goto ah
	}
	cH = *(*float64)(unsafe.Add(a, uint32(r)))
	y = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = y
	fU = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fW
	aH = Fn10151(m, j+16, j)
	a = m.M
	if aH != 2 {
		k = aH
		goto c
	}
	dl = base.B2i32(base.I32_wrap_i64(y) == 2)
	if base.I32_wrap_i64(y) == 2 {
		goto ai
	}
	ag = cH
aj:
	if base.I32_wrap_i64(y) == 2 {
		goto ak
	}
	bh = y
al:
	ah = base.I32_wrap_i64(bh)
	aI = ah & -129
	if aI != 67 {
		goto u
	}
	if ah != 1 {
		goto u
	}
	if base.F64_eq(ag, float64(0)) != 0 {
		goto v
	}
	k = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 2
	if k != 0 {
		goto am
	}
	cI = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = cI
ah:
	m.G0 = j + 32
	az = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = az
	kA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	s = aK + l2
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = fX
	kB = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kB
	if base.F64_eq(kA, float64(0)) != 0 {
		goto ao
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fZ
	Fn10157(m, b+4224, b+2496, 186552, 2926248)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = v
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = v
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bj
	Fn9870(m, b+4144, b+2480, b+2464, b+2448)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = az
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	kC = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bp
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = f2
	Fn10157(m, b+6320, b+2432, 179096, 2926392)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = br
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(s)+32)))
	kD = *(*float64)(unsafe.Add(a, uint32(s)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bs
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f3
	Fn10157(m, b+4128, b+2416, 186552, 2926464)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = w
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = w
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bu
	Fn9870(m, b+4096, b+2400, b+2384, b+2368)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = L
	bw = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bw
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bx
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f9
	Fn9933(m, b+4160, b+2352, b+2336, b+2320, b+2304, b+2288)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aL = aK
	goto ab
af:
	cG = float64(1)
	goto ag
ai:
	ag = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cH))
	goto aj
v:
	aJ = base.I32_trunc_sat_f64_u(ag)
	if aJ != 0 {
		goto aq
	}
	k = 1
	goto c
u:
	ai = 0
	if ah != 1 {
		k = ai
		goto c
	}
	if aI != 67 {
		k = ai
		goto c
	}
	if base.F64_ne(ag, float64(0)) != 0 {
		k = ai
		goto c
	}
	goto v
ak:
	bh = 1
	goto al
aq:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*int32)(unsafe.Add(a, uint32(dn+aJ)))
	k = base.B2i32(do == dm)
	goto c
am:
	cI = float64(0)
	goto an
ao:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = f1
	Fn10157(m, b+4224, b+2560, 186552, 2926320)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = K
	bl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bl
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bn
	Fn9870(m, b+4144, b+2544, b+2528, b+2512)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto ap
s:
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = gg
	bz = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bA
	gh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bA
	Fn8764(m, b+6320, b+2160, b+2144)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	kF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.F64_eq(kF, float64(0)) != 0 {
		goto ad
	}
	goto t
ac:
	gb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ge
	dx = Fn10149(m, b+2192, b+2176)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == -1 {
		goto t
	}
	goto s
ae:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gu
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	cJ = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = cJ
	dF = *(*int32)(unsafe.Add(a, _consts[1]))
	C = dF + l2
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	kI = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bF
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gA
	Fn10157(m, b+4224, b+2784, 195712, 2926608)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cJ
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = gC
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(C)+32)))
	kJ = *(*float64)(unsafe.Add(a, uint32(C)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bG
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gD
	Fn10157(m, b+4128, b+2768, 179040, 2926680)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gH
	Fn9067(m, b+4096, b+2752)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if dJ != 4 {
		goto ar
	}
	Fn9010(m, b+4080, 1, float64(0), cK)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
as:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = O
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = O
	gK = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gL
	Fn9870(m, b+4064, b+2736, b+2720, b+2704)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = P
	bH = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bI
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gP
	Fn9876(m, b+4048, b+2688, b+2672, b+2656, b+2640)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dN == 0 {
		goto at
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gT
	Fn10004(m, l0, b+2624, b+2608)
	a = m.M
	goto b
aa:
	gw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gz
	dD = Fn10149(m, b+2912, b+2896)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != -1 {
		goto n
	}
	goto q
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_neg(cK)
	goto as
at:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	goto b
p:
	if f != 9 {
		goto au
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g1
	Fn8799(m, b+4256, b+1968)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
av:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = g5
	bK = 4686520429081264128
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bK
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = Q
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Q
	Fn9329(m, b+6320, b+1952, b+1936)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g9
	Fn9896(m, b+4240, b+1920)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hd
	Fn9603(m, b+4224, b+1904, b+1888)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bM
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bM
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hf
	Fn9878(m, b+4016, b+1872, b+1856)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(l2)
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = dW + l2
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+32)))
	kK = *(*float64)(unsafe.Add(a, uint32(aN)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bO
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hg
	Fn10157(m, b+6320, b+1840, 188248, 2926896)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ar
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aq
	hh = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hk
	Fn9876(m, b+4192, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dZ == 0 {
		goto aw
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ho
	Fn10004(m, l0, b+1760, b+1744)
	a = m.M
	goto b
Z:
	if bJ == 0 {
		goto g
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gZ
	dP = Fn10003(m, b+2000)
	a = m.M
	if dP == 0 {
		goto g
	}
	goto p
au:
	g2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g3
	Fn10157(m, b+4256, b+1984, 46288, 2926824)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto av
aw:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hq
	goto b
w:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = j7
	goto o
i:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = z
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ac
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cC
	k2 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = k2
	j3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ac
	Fn9106(m, b+4096, b+480, b+464, b+448)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto w
L:
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h3
	Fn5074(m, b+6320, b+1712)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if 1 < uint64(b1+-1) {
		goto ax
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto x
	}
y:
	cx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cx
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = x
	cy = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cy
	cz = 4686521803470798848
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = x
	cB = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	Fn9118(m, b+3168, b+672, b+656, b+640, b+624)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j2
	Fn10015(m, b+608)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	hV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hY
	Fn10157(m, b+4080, b+320, 97256, 6193032)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = z
	bY = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = bZ
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	kQ = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = b0
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hZ
	Fn9870(m, b+4192, b+304, b+288, b+272)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto o
M:
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hL
	Fn8778(m, b+3440, b+576)
	a = m.M
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(bU+-1) {
		goto ay
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto z
	}
	goto i
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = z
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = S
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bT
	kO = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = kO
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	Fn8733(m, b+4176, b+368, b+352, b+336)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto P
z:
	hO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hR
	Fn10157(m, b+4064, b+544, 97256, 6192960)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = bW
	kP = *(*float64)(unsafe.Add(a, uint32(e)+40))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = kP
	hS = *(*int64)(unsafe.Add(a, uint32(l5)))
	hT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bX
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hS
	Fn9870(m, b+4096, b+528, b+512, b+496)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto w
ay:
	if bU == 0 {
		goto i
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hN
	d6 = Fn10003(m, b+560)
	a = m.M
	if d6 == 0 {
		goto i
	}
	goto z
x:
	aP = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = Fn10106(m, aP, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+aQ))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(aQ)
	h6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h7
	Fn9551(m, b+4256, b+1680)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	kR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	aj = base.I32_trunc_sat_f64_u(kR)
	aR = t + aj
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 0 < ee {
		goto az
	}
	cU = base.F64_convert_i32_u(l2)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = cU
	aZ = t + l2
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+32)))
	k1 = *(*float64)(unsafe.Add(a, uint32(aZ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jQ
	Fn10157(m, b+6320, b+768, 186576, 2927688)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ax
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ax
	jR = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jS
	Fn9870(m, b+6320, b+752, b+736, b+720)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = jU
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eY == 0 {
		goto aB
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jY
	Fn10004(m, l0, b+704, b+688)
	a = m.M
	goto b
ax:
	if b1 == 0 {
		goto y
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h5
	ec = Fn10003(m, b+1696)
	a = m.M
	if ec == 0 {
		goto y
	}
	goto x
az:
	d = t + l2
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	i = base.F64_convert_i32_u(l2)
	ak = base.I32_trunc_sat_f64_u(af)
	cR = base.F64_convert_i32_u(ak)
	eg = base.B2i32(f != 72)
	u = 0
aC:
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	al = aS + aj
	eh = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(eh) <= uint32(u) {
		goto aD
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(u) < uint32(ei) {
		goto aE
	}
aD:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = b2
d:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if ek != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(aj)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b4
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = h8
	Fn9424(m, b+6320, b+1664, u)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ia
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 37
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = as
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = i
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	kS = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b7
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ib
	Fn10157(m, b+4176, b+1648, 6328, 2927184)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = T
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b8
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = id
	Fn9870(m, b+3376, b+1632, b+1616, b+1600)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(ca+-1) {
		goto aG
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = i
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cf
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ir
	Fn10157(m, b+6320, b+1424, 188632, 2927400)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = av
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = av
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = it
	Fn9870(m, b+6320, b+1408, b+1392, b+1376)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = iv
C:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ix
	kW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	ew = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(kW))+12))
	if ew == 0 {
		goto aH
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cg
	Fn10157(m, b+4128, b+1360, 111680, 2927472)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = iz
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kX = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = ci
	iA = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iA
	Fn10157(m, b+4064, b+1344, 186784, 2927544)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = i
	iB = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = iC
	iD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	kY = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = iD
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if f != 72 {
		goto aI
	}
	if cj != 1 {
		goto j
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto D
	}
	l = base.I32_trunc_sat_f64_u(A)
aJ:
	if 2147483646 < uint32(l) {
		goto E
	}
	if base.F64_ne(A, base.F64_convert_i32_u(l)) != 0 {
		goto E
	}
	g = b + 3888
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	am = aU + ak
	ez = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(ez) <= uint32(l) {
		goto aK
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(l) < uint32(eA) {
		goto aL
	}
aK:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(g))) = ck
e:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+3896))
	if eC != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = cR
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cm
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iE
	Fn9424(m, b+6320, b+1232, l)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = iG
aM:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = iI
k:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = X
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = X
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = i2
	Fn9870(m, b+6320, b+1216, b+1200, b+1184)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = co
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Y
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = co
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i8
	Fn9933(m, b+3872, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = je
	Fn9870(m, b+4192, b+1088, b+1072, b+1056)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
aN:
	aY = u + 1
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aY < eV {
		u = aY
		goto aC
	}
	cU = i
	goto aA
aE:
	ej = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aS+ej+u<<3)))
	if o == 0 {
		b3 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = b3
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = b3
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn9998(m, b+4224, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
A:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ii
	ep = Fn10129(m, b+1568, 2752, 9)
	a = m.M
	if ep == 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = i
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kT = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cb
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ij
	Fn10157(m, b+4080, b+1552, 188632, 2927256)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = U
	cc = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cc
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = il
	Fn9870(m, b+3968, b+1536, b+1520, b+1504)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto C
aG:
	if ca == 0 {
		goto B
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ig
	eo = Fn10003(m, b+1584)
	a = m.M
	if eo == 0 {
		goto B
	}
	goto A
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = i
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = kU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ce
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = im
	Fn10157(m, b+6320, b+1488, 183536, 2927328)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = at
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = at
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = io
	Fn9870(m, b+6320, b+1472, b+1456, b+1440)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = iq
	goto C
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = i
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	kZ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jf
	Fn10157(m, b+4112, b+1040, 186784, 2927616)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = i
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = jh
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	k0 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = ji
	if f != 72 {
		goto F
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if jj != 1 {
		goto F
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto G
	}
	n = base.I32_trunc_sat_f64_u(B)
aP:
	if 2147483646 < uint32(n) {
		goto H
	}
	if base.F64_ne(B, base.F64_convert_i32_u(n)) != 0 {
		goto H
	}
	h = b + 3936
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	an = aW + ak
	eL = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(eL) <= uint32(n) {
		goto aQ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(n) < uint32(eM) {
		goto aR
	}
aQ:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(h))) = cq
f:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+3944))
	if eO != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = cR
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cs
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jk
	Fn9424(m, b+6320, b+960, n)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = jm
aS:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = jo
I:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Z
	jz = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	jB = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jC
	Fn9870(m, b+6320, b+944, b+928, b+912)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = cu
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aa
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cu
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jI
	Fn9933(m, b+3920, b+896, b+880, b+864, b+848, b+832)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	D = Fn10049(m, ef, 72)
	a = m.M
	E = t + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jK
	Fn10109(m, D, aX, b+816)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(D)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cv
	jL = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jN
	Fn9301(m, b+6320, b+800, b+784)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = jP
	goto aN
j:
	iT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iW
	Fn9878(m, b+6320, b+1296, b+1280)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = iY
	goto k
aI:
	if f&-129 != 67 {
		goto j
	}
	if cj != 1 {
		goto j
	}
	iN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iQ
	Fn9060(m, b+6320, b+1328, b+1312)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = iS
	goto k
D:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aT
	}
	aT = 0
aU:
	l = aT
	goto aJ
aT:
	aT = -1
	goto aU
E:
	iJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iM
	Fn9878(m, b+3904, b+1264, b+1248)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto k
aL:
	eB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aU+eB+l<<3)))
	if p == 0 {
		cl = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = cl
		*(*int64)(unsafe.Add(a, uint32(g))) = cl
		goto e
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = p
		goto e
	}
	if p&4398046511104 != 0 {
		Fn9998(m, g, p)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto e
F:
	jt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jw
	Fn9878(m, b+6320, b+1024, b+1008)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = jy
	goto I
G:
	if base.F64_gt(B, float64(0)) != 0 {
		goto aV
	}
	aV = 0
aW:
	n = aV
	goto aP
aV:
	aV = -1
	goto aW
H:
	jp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = js
	Fn9878(m, b+4048, b+992, b+976)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto I
aR:
	eN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aW+eN+n<<3)))
	if q == 0 {
		cr = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = cr
		*(*int64)(unsafe.Add(a, uint32(h))) = cr
		goto f
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = q
		goto f
	}
	if q&4398046511104 != 0 {
		Fn9998(m, h, q)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
aB:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j0
	goto b
Q:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kj
	goto b
K:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ks
	goto b
}
