package p207

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p206"
	"unsafe"
)

func Fn78(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ap, a, aq, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC int32
	var z, k, A, B, i, n, aD, aE, C, aF, aG, D, E, f, F, o int32
	var aH, aI, aJ, G, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, H, aX, I, d, J, aY, aZ, a0, K, L, a1, a2, a3, a4, a5 int32
	var c, N, O, P, Q, a6, a7, R, S, T, U, a8, a9, ba, bb, bc int64
	var bd, be, bf, V, W, bg, bh, bi, bj, bk, bl, X, Y, bm, bn, bo int64
	var bp, bq, br, bs, bt, Z, aa, bu, bv, g, ab, ac, bw, ad, bx, p int64
	var by, bz, bA, ae, bB, h, bC, q, af, bD, bE, r, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, s, t, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var cd, ce, ag, cf, cg, ch, ah, ai, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, l, aj, cs, ct, cu, cv, u, v, w, x, cw, cx, cy, cz int64
	var ak int64
	var cA, j, cB, cC, al, cD, y, cE, cF, cG, cH, cI, am, cJ, cK, an float64
	var ao float64
	ap = m.G0
	a = ap - 3120
	m.G0 = a
	if 33030144 <= uint32(a+1072) {
		goto h
	}
	aq = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aq-(a+1072)) < 131073 {
		goto h
	}
	Fn8678(m, a+1072)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	c = 0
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
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = N
	O = 4663697316467703808
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = O
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = P
	Q = 4633641066610819072
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = Q
	Fn8883(m, a+1056, a+736, a+720)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, _consts[1]))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a6
	a7 = *(*int64)(unsafe.Add(b, _consts[2]))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a7
	Fn10157(m, a+1040, a+704, 97312, 3718752)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = R
	Fn10157(m, a+1008, a+688, 434200, 3718824)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = T
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bb
	Fn9870(m, a+976, a+672, a+656, a+640)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bd
	e = *(*int32)(unsafe.Add(b, _consts[3]))
i:
	be = *(*int64)(unsafe.Add(b, _consts[1]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = be
	bf = *(*int64)(unsafe.Add(b, _consts[2]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bf
	Fn10157(m, a+1024, a+624, 97312, 3718968)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = V
	Fn10157(m, a+992, a+608, 434200, 3719040)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bj
	Fn10157(m, a+944, a+592, 142488, 3719112)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bl
	Fn10157(m, a+928, a+576, 97528, 3719184)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = X
	Y = 4682414302907334656
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = X
	bm = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = br
	Fn9876(m, a+816, a+560, a+544, a+528, a+512)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bt
	Fn10157(m, a+816, a+496, 430656, 3719256)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = Z
	Fn9551(m, a+816, a+480)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bv
	cA = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	z = base.I32_trunc_sat_f64_u(cA)
	k = e + z
	A = *(*int32)(unsafe.Add(b, uint32(k)))
	if A < 1 {
		goto m
	}
	B = A
	i = 0
	n = e
n:
	if uint32(B) <= uint32(i) {
		goto c
	}
	aD = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aD) <= uint32(i) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(b, uint32(k)+4))
	g = *(*int64)(unsafe.Add(b, uint32(n+aE)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g
d:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ac
	bw = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bw
	if base.I32_wrap_i64(ac) != 0 {
		goto p
	}
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = base.F64_convert_i32_u(z)
	ad = 72
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ad
	bx = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bx
	Fn9424(m, a+960, a+464, i)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	p = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = p
	by = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bA
	j = *(*float64)(unsafe.Add(b, uint32(a)+960))
	Fn10157(m, a+816, a+448, 430656, 3719328)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ae
	bB = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bB
	D = base.I32_wrap_i64(ae)
	if D != 72 {
		goto q
	}
	if p != 1 {
		goto e
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(j)
r:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(j, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	cB = *(*float64)(unsafe.Add(b, uint32(a)+944))
	F = base.I32_trunc_sat_f64_u(cB)
	o = e + F
	aH = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aH) <= uint32(f) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(aI) <= uint32(f) {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(o)+4))
	h = *(*int64)(unsafe.Add(b, uint32(e+aJ+f<<3)))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	r = 1
	y = base.F64_reinterpret_i64(h)
l:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = r
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = y
f:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bY
	bZ = *(*int64)(unsafe.Add(b, _consts[2]))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(b, _consts[1]))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b0
	Fn10157(m, a+816, a+320, 97312, 3719400)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	Fn10157(m, a+816, a+304, 434200, 3719472)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b1
	cE = *(*float64)(unsafe.Add(b, uint32(a)+816))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = cE
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b3
	Fn10157(m, a+816, a+288, 431160, 3719544)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	cF = *(*float64)(unsafe.Add(b, uint32(a)+816))
	Fn10157(m, a+816, a+272, 431216, 3719616)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+824))
	cG = *(*float64)(unsafe.Add(b, uint32(a)+816))
	Fn10157(m, a+880, a+256, 431136, 3719688)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(a)+888))
	if aT != 72 {
		goto t
	}
	cH = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aU = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(cH))))
	H = 1
	am = base.F64_convert_i32_u(aU)
u:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cd
	Fn10157(m, a+816, a+224, 139696, 3719760)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ce = *(*int64)(unsafe.Add(b, uint32(a)+824))
	I = 4
	Fn9120(m, a+864, I)
	b = m.M
	cK = *(*float64)(unsafe.Add(b, uint32(a)+864))
	d = e + base.I32_trunc_sat_f64_u(cK)
	*(*uint8)(unsafe.Add(b, uint32(d)+18)) = uint8(H)
	*(*uint8)(unsafe.Add(b, uint32(d)+16)) = uint8(b6)
	*(*uint8)(unsafe.Add(b, uint32(d)+17)) = uint8(b9)
	*(*uint8)(unsafe.Add(b, uint32(d)+19)) = uint8(ce)
	*(*float64)(unsafe.Add(b, uint32(d)+32)) = cG
	*(*float64)(unsafe.Add(b, uint32(d)+24)) = cF
	*(*float64)(unsafe.Add(b, uint32(d)+40)) = am
	*(*float64)(unsafe.Add(b, uint32(d)+48)) = cJ
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(I)
	J = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[4])))
	if J != 0 {
		goto v
	}
	aY = Fn10115(m, 434232)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(aY)
	ag = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	cf = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ch
	Fn9394(m, a+816, a+208, 2254992, a+192)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
w:
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ah
	ai = 4691203249103962112
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ai
	ci = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ah
	cm = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cp
	Fn9933(m, a+816, a+176, a+160, a+144, a+128, a+112)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	K = i + 1
	L = *(*int32)(unsafe.Add(b, uint32(k)))
	if K < L {
		B = L
		i = K
		n = n + 8
		goto n
	}
m:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cr
	Fn10157(m, a+816, a+96, 317016, 3718896)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = l
	aj = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = l
	if 1 < uint64(l+-1) {
		goto x
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto i
	}
g:
	cu = *(*int64)(unsafe.Add(b, _consts[2]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cu
	cv = *(*int64)(unsafe.Add(b, _consts[1]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cv
	Fn10157(m, a+816, a+64, 97312, 3719832)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	Fn10157(m, a+816, a+48, 434200, 3719904)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a))) = cz
	Fn9870(m, a+816, a+32, a+16, a)
	b = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		ak = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ak
		*(*int64)(unsafe.Add(b, uint32(l0))) = ak
		m.G0 = a + 3120
		return
	}
a:
	return
c:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ab
	goto d
o:
	if g&4398046511104 != 0 {
		C = a + 816
		*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
e:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bU
	Fn9878(m, a+816, a+400, a+384)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bW
	goto f
q:
	if D&-129 != 67 {
		goto e
	}
	if p != 1 {
		goto e
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bO
	Fn9060(m, a+816, a+432, a+416)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bQ
	goto f
j:
	if base.F64_gt(j, float64(0)) != 0 {
		goto y
	}
	E = 0
z:
	f = E
	goto r
y:
	E = -1
	goto z
k:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bI
	Fn9878(m, a+816, a+368, a+352)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bK
	goto f
b:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_convert_i32_u(F)
	af = 72
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = af
	bD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bD
	Fn9424(m, a+816, a+336, f)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+824))
	cD = *(*float64)(unsafe.Add(b, uint32(a)+816))
	r = bE
	y = cD
	goto l
s:
	if h&4398046511104 == 0 {
		goto A
	}
	G = a + 816
	*(*int64)(unsafe.Add(b, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bC = *(*int64)(unsafe.Add(b, uint32(a)+824))
	cC = *(*float64)(unsafe.Add(b, uint32(a)+816))
	q = bC
	al = cC
B:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		y = al
		goto l
	}
	goto b
A:
	q = int64(uint64(h)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto B
t:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cb
	Fn9872(m, a+816, a+240)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(a)+824)))
	cI = *(*float64)(unsafe.Add(b, uint32(a)+816))
	H = aW
	am = cI
	goto u
v:
	*(*uint16)(unsafe.Add(b, uint32(d)+6)) = uint16(J)
	goto w
x:
	if l == 0 {
		goto g
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ct
	a2 = Fn10003(m, a+80)
	b = m.M
	if a2 != 0 {
		goto i
	}
	goto g
	goto g
}
func Fn369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, C, e, g, ar, h, z, as, D, E, F, at, au int32
	var d, av, aw, ax, ay, az, aA, aB, aC, aD, aE, i, aF, aG, G, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, H, I, A, j, aR, aS, aT int32
	var aU, f, J, aV, k, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var c, a4, a5, a6, a7, B, a8, a9, ba, K, L, l, N, bb, O, bc int64
	var bd, n, be, P, bf, o, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var p, Q, bq, br, bs, R, bt, bu, q, S, bv, bw, bx, T, by, bz int64
	var bA, U, bB, bC, bD, r, bE, bF, bG, bH, bI, bJ, V, bK, bL, W int64
	var bM, s, bN, t, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, u, X int64
	var bY, bZ, b0, Y, b1, b2, b3, b4, v, Z, b5, b6, b7, w, aa, b8 int64
	var b9, ca, ab, x, cb, cc, cd, y, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, ac, ad, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, ae, af, cE, cF, cG, ag, ah, cH, ai, aj, cI, cJ float64
	var ak, al, cK, cL, cM, am, an, cN, cO, cP, cQ float64
	ao = m.G0
	b = ao - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ap-(b+1520)) < 131073 {
		goto g
	}
	Fn8678(m, b+1520)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	C = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 7 {
		goto n
	}
	g = C
o:
	if g == 0 {
		h = C
		goto p
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+g)+6)))
	h = ar
p:
	if h == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(z)>>16) != h {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+g)+12))
	D = e + as
	E = z & 65535
	F = E << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a5
	cB = *(*float64)(unsafe.Add(a, uint32(D+F+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = cB
q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = B
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a8
	if B == 0 {
		goto i
	}
	if B != 7 {
		goto r
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.I32_trunc_sat_f64_u(cC) == 0 {
		goto i
	}
r:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	Fn10157(m, b+1472, b+896, 129200, 4042464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(l1)
	d = e + l1
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	cD = *(*float64)(unsafe.Add(a, uint32(d)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cD
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = K
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	Fn9870(m, b+1264, b+880, b+864, b+848)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(O+-1) {
		goto s
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto j
	}
k:
	cG = *(*float64)(unsafe.Add(a, uint32(d)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cG
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = p
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bs
	Fn9870(m, b+1200, b+704, b+688, b+672)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	if 1 < uint64(R+-1) {
		goto t
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto d
	}
c:
	W = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	cK = *(*float64)(unsafe.Add(a, uint32(d)+280))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cL
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = W
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	Fn9881(m, b+1392, b+464, b+448)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = t
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	Fn9870(m, b+1376, b+432, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto u
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	Fn10004(m, l0, b+384, b+368)
	a = m.M
b:
	m.G0 = b + 3568
	return
a:
	return
n:
	g = base.I32_trunc_sat_f64_u(cA)
	goto o
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a7
	Fn9162(m, b+1280, b+912, 214592, 4042392)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
i:
	Fn10017(m, 42, 96968)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cE = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cE
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n
	be = int64(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = be
	cF = *(*float64)(unsafe.Add(a, uint32(d)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = cF
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bf
	Fn9881(m, b+1424, b+816, b+800)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = o
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bj
	Fn9870(m, b+1408, b+784, b+768, b+752)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto v
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bn
	Fn10004(m, l0, b+736, b+720)
	a = m.M
	goto b
s:
	if O == 0 {
		goto k
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bd
	aw = Fn10003(m, b+832)
	a = m.M
	if aw == 0 {
		goto k
	}
	goto j
v:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto b
e:
	cM = *(*float64)(unsafe.Add(a, uint32(d)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cM
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = u
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	Fn9870(m, b+1056, b+352, b+336, b+320)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(Y+-1) {
		goto w
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto l
	}
m:
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	ad = 4683614969604866048
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ad
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9900(m, b+1504, b+64, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	Fn370(m, b+1280, l1, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ct
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto x
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
d:
	cH = *(*float64)(unsafe.Add(a, uint32(d)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cH
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = q
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bx
	Fn9870(m, b+1168, b+640, b+624, b+608)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(T+-1) {
		goto y
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto f
	}
	goto c
t:
	if R == 0 {
		goto d
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bu
	aC = Fn10003(m, b+656)
	a = m.M
	if aC != 0 {
		goto c
	}
	goto d
f:
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bA
	cI = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cI
	Fn9120(m, b+1408, 2)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	i = e + base.I32_trunc_sat_f64_u(cJ)
	aF = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4676845276512649216
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aG)
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if G != 0 {
		goto z
	}
	aH = Fn10115(m, 454064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aH)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	Fn9394(m, b+1280, b+576, 2269032, b+560)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
A:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = r
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	Fn9876(m, b+1120, b+544, b+528, b+512, b+496)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(V+-1) {
		goto B
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto c
	}
	goto e
y:
	if T == 0 {
		goto f
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bz
	aE = Fn10003(m, b+592)
	a = m.M
	if aE != 0 {
		goto c
	}
	goto f
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(G)
	goto A
B:
	if V == 0 {
		goto e
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	aK = Fn10003(m, b+480)
	a = m.M
	if aK == 0 {
		goto e
	}
	goto c
u:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto b
l:
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b3
	cN = *(*float64)(unsafe.Add(a, uint32(d)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = cN
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b4
	cO = *(*float64)(unsafe.Add(a, uint32(d)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cO
	aQ = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[8]))))
	A = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(aR) <= uint32(j) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = j + I
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = 72
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(j)>>4)))) = uint8(aT)
	f = j
D:
	J = 0
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	k = aV + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	cP = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cP
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = v
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	Fn9881(m, b+1024, b+288, b+272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b7
	Fn10112(m, f, 0, b+256)
	a = m.M
	cQ = *(*float64)(unsafe.Add(a, uint32(d)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cQ
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = w
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	Fn9881(m, b+992, b+240, b+224)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ca
	Fn10112(m, f, 1, b+208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(f)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ab
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	Fn9870(m, b+1312, b+192, b+176, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	Fn9870(m, b+1296, b+144, b+128, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto E
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	Fn10004(m, l0, b+96, b+80)
	a = m.M
	goto b
w:
	if Y == 0 {
		goto m
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	aP = Fn10003(m, b+304)
	a = m.M
	if aP == 0 {
		goto m
	}
	goto l
C:
	aU = Fn10019(m, I, 72)
	a = m.M
	f = aU
	goto D
E:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	goto b
x:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto b
}
func Fn616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aS, b, aT, aU, f, aV, aW, c, i, K, aX, j, aY, k, w, aZ int32
	var L, N, O, a0, P, Q, l, a1, n, x, a2, R, S, T, a3, a4 int32
	var U, o, a5, p, y, a6, V, W, X, a7, Y, q, a8, r, z, a9 int32
	var Z, aa, ab, ba, bb, bc, bd, ac, s, be, t, A, bf, ad, ae, af int32
	var bg, ag, u, bh, v, B, bi, ah, ai, aj, bj, bk, ak, d, bl, bm int32
	var al, bn, bo, bp, bq, g, br, am, bs, bt, bu, h, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE int32
	var e, an, bF, bG, C, bH, bI, bJ, ao, bK, bL, bM, bN, D, bO, bP int64
	var bQ, bR, ap, aq, bS, bT, bU, bV, bW, bX, ar, as, bY, bZ, b0, b1 int64
	var at, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, au, av, ce int64
	var cf, cg, ch, aw, ci, cj, ck, cl, cm, cn, co, E, cp, cq, F, ax int64
	var cr, cs, ct, cu, cv, cw, cx, ay, az, cy, cz, cA, aA, cB, cC, cD int64
	var aB, aC, aD, cE, cF, cG, aE, aF, aG, cH, cI, cJ, aH, aI, aJ, cK int64
	var cL, cM, aK, aL, aM, cN, cO, cP, aN, aO, aP, cQ, cR, cS, G int64
	var cT, H, cU, aQ, aR, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 float64
	var c6, c7, c8, c9, I, da, J, db float64
	aS = m.G0
	b = aS - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+880)) < 131073 {
		goto c
	}
	Fn8678(m, b+880)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	f = Fn10114(m, 0, 2)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == e {
		goto d
	}
	if an != 7 {
		goto r
	}
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(cT) == 0 {
		goto d
	}
r:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	Fn10157(m, b+864, b+576, 440760, 3775848)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	H = *(*float64)(unsafe.Add(a, uint32(b)+864))
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	i = c + f
	C = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = H
	K = base.I32_wrap_i64(C)
	if uint32(K) < 3 {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bI
	Fn10157(m, b+848, b+560, 441504, 3775920)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto t
	}
	j = 0
u:
	if j == 0 {
		k = aW
		goto v
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aY
v:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+856))
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if k == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[12])))
	if int32(uint32(w)>>16) != k {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	L = c + aZ
	N = w & 65535
	O = N << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	P = L + O + w&65528 + 8
	D = bK
w:
	aR = *(*float64)(unsafe.Add(a, uint32(P)))
	if D != 1 {
		goto x
	}
	if base.F64_ne(aR, float64(32)) != 0 {
		goto b
	}
f:
	if ao != 1 {
		goto y
	}
	if base.F64_eq(aQ, float64(10)) != 0 {
		goto g
	}
h:
	ac = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 7 {
		goto z
	}
	s = ac
A:
	if s == 0 {
		t = ac
		goto B
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = be
B:
	if t == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[13])))
	if int32(uint32(A)>>16) != t {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ad = c + bf
	ae = A & 65535
	af = ae << 3
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cb
	c4 = *(*float64)(unsafe.Add(a, uint32(ad+af+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c4
C:
	au = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = au
	ag = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto D
	}
	u = ag
E:
	if u == 0 {
		v = ag
		goto F
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bh
F:
	if v == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[14])))
	if int32(uint32(B)>>16) != v {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ah = c + bi
	ai = B & 65535
	aj = ai << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cf
	c6 = *(*float64)(unsafe.Add(a, uint32(ah+aj+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c6
G:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aw
	ci = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cj != 1 {
		goto k
	}
	if aw != 1 {
		goto k
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	E = 1
	I = base.F64_add(c7, c8)
H:
	if K != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto l
	}
	ak = 4
	Fn9120(m, b+784, ak)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	da = *(*float64)(unsafe.Add(a, uint32(b)+848))
	d = c + base.I32_trunc_sat_f64_u(da)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	bm = 7
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(bm)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if al != 0 {
		goto I
	}
	bn = Fn10115(m, 441760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bn)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	cr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	Fn9394(m, b+784, b+16, 2260896, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
J:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
K:
	m.G0 = b + 2928
	return
a:
	return
m:
	co = *(*int64)(unsafe.Add(a, uint32(b)+792))
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	E = co
	I = c9
	goto H
d:
	Fn10017(m, 42, 96968)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = base.I32_trunc_sat_f64_u(cU)
	goto u
e:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	Fn9162(m, b+784, b+544, 441560, 3775992)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	P = b + 784
	D = bN
	goto w
b:
	Q = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bO == 7 {
		goto L
	}
	l = Q
M:
	if l == 0 {
		n = Q
		goto N
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a1
N:
	if n == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[16])))
	if int32(uint32(x)>>16) != n {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + a2
	S = x & 65535
	T = S << 3
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	cW = *(*float64)(unsafe.Add(a, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cW
O:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ap
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bT
	Fn9881(m, b+784, b+512, b+496)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
x:
	if base.I32_wrap_i64(D) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aR) == 32 {
		goto f
	}
	goto b
L:
	l = base.I32_trunc_sat_f64_u(cV)
	goto M
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bR
	Fn9162(m, b+784, b+528, 441728, 3776064)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto O
g:
	U = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bU == 7 {
		goto P
	}
	o = U
Q:
	if o == 0 {
		p = U
		goto R
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a5
R:
	if p == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[17])))
	if int32(uint32(y)>>16) != p {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + a6
	W = y & 65535
	X = W << 3
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bV
	cY = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cY
S:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ar
	Y = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bY == 7 {
		goto T
	}
	q = Y
U:
	if q == 0 {
		r = Y
		goto V
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = a8
V:
	if r == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[18])))
	if int32(uint32(z)>>16) != r {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + a9
	aa = z & 65535
	ab = aa << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	c0 = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = c0
W:
	at = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if b3 != 1 {
		goto q
	}
	if at != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(c1, c2)
X:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b9
	Fn9914(m, b+784, b+352)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto m
y:
	if base.I32_wrap_i64(ao) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aQ) != 10 {
		goto h
	}
	goto g
P:
	o = base.I32_trunc_sat_f64_u(cX)
	goto Q
o:
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	Fn9162(m, b+784, b+416, 441472, 3776136)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto S
T:
	q = base.I32_trunc_sat_f64_u(cZ)
	goto U
p:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b1
	Fn9162(m, b+784, b+400, 441480, 3776208)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto W
q:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b7
	Fn9558(m, b+800, b+384, b+368)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto X
z:
	s = base.I32_trunc_sat_f64_u(c3)
	goto A
i:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cd
	Fn9162(m, b+784, b+480, 441472, 3776280)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto C
D:
	u = base.I32_trunc_sat_f64_u(c5)
	goto E
j:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ch
	Fn9162(m, b+784, b+464, 441480, 3776352)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto G
k:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	Fn9558(m, b+784, b+448, b+432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto m
l:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cx
	Fn10157(m, b+784, b+336, 440968, 3776424)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cz
	Fn9881(m, b+832, b+320, b+304)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn9120(m, b+816, 7)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+816))
	g = c + base.I32_trunc_sat_f64_u(J)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(E)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = I
	db = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = db
	cA = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cA)
	br = 2
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(br)
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if am != 0 {
		goto Y
	}
	bs = Fn10115(m, 441808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(bs)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn9394(m, b+784, b+288, 2260968, b+272)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
Z:
	bu = 0
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	bv = Fn10113(m, h+2925, bu)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(bv)
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aB
	aC = 4691334365865574400
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cG
	Fn9217(m, b+784, b+256, b+240, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn10113(m, h+2926, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(bx)
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aE
	aF = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aF
	aG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	Fn9217(m, b+784, b+208, b+192, b+176)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn10113(m, h+2927, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(bz)
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	aI = 4681419794640011264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aI
	aJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cM
	Fn9433(m, b+784, b+160, b+144, b+128)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn10113(m, h+2928, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(bB)
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = 4691332716598132736
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	Fn9217(m, b+784, b+112, b+96, b+80)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn10113(m, h+2929, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(bD)
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	aO = 4691332716598132736
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aO
	aP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cS
	Fn9433(m, b+784, b+64, b+48, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = J
	if uint32(base.I32_wrap_i64(G)) < 3 {
		goto aa
	}
	Fn10056(m, f)
	a = m.M
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto K
I:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(al)
	goto J
Y:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(am)
	goto Z
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, a0, b, w, aa, N, O, P, ab, a1, a2, t, l, a3, a4, a5 int32
	var ac, ad, a6, a7, ae, Q, R, x, af, a8, a9, ag, ba, ah, bb, ai int32
	var aj, n, o, p, ak, bc, bd, be, bf, bg, bh, bi, bj, d, e, c int32
	var bk, al, B, u, bl, h, am, bm, S, an, T, ao, bn, bo, bp, q int32
	var bq, br, C, v, bs, i, ap, bt, U, aq, V, ar, bu, bv, bw, r int32
	var as, bx, by, D, bz, at, bA, bB, au, bC, av, g, bD, aw, bE, bF int32
	var bG, E, bH, ax, bI, bJ, ay, F, bK, bL, bM, bN, bO, G, H, az int32
	var bP, bQ, bR, bS, aA, aB, W, aC, aD, bT, X, bU, bV, bW, bX int32
	var f, aE, bY, Y, bZ, b0, b1, b2, b3, j, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, aF, cc, cd, aG, y, ce, cf, cg, aH, ch, ci, cj, ck, aI int64
	var z, cl, cm, cn, aJ, aK, co, cp, s, cq, cr, I, cs, ct, cu, cv int64
	var aL, cw, cx, cy, cz, cA, aM, cB, cC, cD, aN, aO, J, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, aP, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, Z, aQ, c9, aR, aS, aT, K, aU, da, db, aV, aW, L, aX, dc float64
	var dd, k, aY, de, df, dg, dh, aZ, di float64
	_, _, _, _, _, _, _ = a5, a7, a8, bg, bi, bm, bt
	A = 0
	a0 = m.G0
	b = a0 - 3120
	m.G0 = b
	w = b + 1016
	aa = -1
	N = A
	O = A
	P = A
	ab = A
v:
	if aa == 1 {
		n = N
		o = O
		p = P
		ak = ab
		goto h
	}
	if 33030144 <= uint32(b+1024) {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+1024)) < 131073 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = P
	Fn8678(m, b+1024)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	f = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	l = t + l1
	c8 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bY
	Fn10157(m, b+832, b+536, 469552, 5582112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = Z
	if 1 < uint64(Y+-1) {
		goto w
	}
	aQ = float64(0)
	if base.F64_gt(Z, aQ)|base.F64_lt(Z, aQ) != 1 {
		goto e
	}
x:
	a5 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	ad = ac + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = ad
	a6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if ac < a6 {
		ah = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = t
	a7 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[21]))
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if ae <= Q {
		af = Q
		goto y
	}
	R = Q
z:
	if R != 0 {
		goto A
	}
	x = 8
B:
	if x < ae {
		R = x
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = x
	af = x
y:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = Fn8674(m, a9, af*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = ag
	if ag != 0 {
		goto C
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	m.G0 = b + 3120
	return
d:
	goto D
a:
	bS = int32(m.ExcTag)
	c5 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bS == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cb
	Fn10157(m, b+768, b+408, 3152, 5582328)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aF
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = c9
	al = 1
	aR = float64(0)
	if base.I32_wrap_i64(aF) != al {
		D = al
		k = aR
		s = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	B = b + 752
	u = b + 392
	bl = m.G0
	h = bl - 32
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	if aG == 1 {
		goto G
	}
	aS = float64(0)
H:
	*(*float64)(unsafe.Add(a, uint32(B))) = aS
	if aG != 1 {
		goto I
	}
	aT = *(*float64)(unsafe.Add(a, uint32(u)))
	y = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = y
	ce = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cg
	am = Fn10151(m, h+16, h)
	a = m.M
	if am != 2 {
		q = am
		goto b
	}
	bm = base.B2i32(base.I32_wrap_i64(y) == 2)
	if base.I32_wrap_i64(y) == 2 {
		goto J
	}
	K = aT
K:
	if base.I32_wrap_i64(y) == 2 {
		goto L
	}
	aH = y
M:
	S = base.I32_wrap_i64(aH)
	an = S & -129
	if an != 67 {
		goto l
	}
	if S != 1 {
		goto l
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto m
	}
	q = 0
b:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	if q != 0 {
		goto N
	}
	aU = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(B))) = aU
I:
	m.G0 = h + 32
	da = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.F64_ne(da, float64(0)) != 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if bq != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	ch = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	Fn8709(m, b+736, b+376)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_ne(db, float64(0)) != 0 {
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ck
	C = b + 720
	v = b + 360
	bs = m.G0
	i = bs - 32
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(v)+8)))
	if aI == 1 {
		goto P
	}
	aV = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(C))) = aV
	if aI != 1 {
		goto R
	}
	aW = *(*float64)(unsafe.Add(a, uint32(v)))
	z = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = z
	cl = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cn
	ap = Fn10151(m, i+16, i)
	a = m.M
	if ap != 2 {
		r = ap
		goto c
	}
	bt = base.B2i32(base.I32_wrap_i64(z) == 2)
	if base.I32_wrap_i64(z) == 2 {
		goto S
	}
	L = aW
T:
	if base.I32_wrap_i64(z) == 2 {
		goto U
	}
	aJ = z
V:
	U = base.I32_wrap_i64(aJ)
	aq = U & -129
	if aq != 67 {
		goto o
	}
	if U != 1 {
		goto o
	}
	if base.F64_eq(L, float64(0)) != 0 {
		goto p
	}
	r = 0
c:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	if r != 0 {
		goto W
	}
	aX = float64(1)
X:
	*(*float64)(unsafe.Add(a, uint32(C))) = aX
R:
	m.G0 = i + 32
	aK = 195
	as = 0
	dc = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.F64_eq(dc, float64(0)) != 0 {
		goto Y
	}
	D = as
	k = float64(432352)
	s = aK
g:
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cr
	Fn10157(m, b+688, b+328, 710344, 5582400)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+688))
	I = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aY
	if I == 0 {
		goto Z
	}
	at = base.I32_trunc_sat_f64_u(aY)
	if I != 7 {
		goto q
	}
	if at != 0 {
		goto q
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	Fn10017(m, 42, 97192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto k
e:
	d = l
	e = w
	c = t
	goto f
h:
	if ak != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = p
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b3
	Fn10157(m, b+992, b+504, 3152, 5582184)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	Fn9068(m, b+976, b+488, b+472, b+456)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if b1 != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = p
	Fn10017(m, 42, 96824)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto k
w:
	if Y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = t
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	a4 = Fn10003(m, b+520)
	a = m.M
	if a4 == 0 {
		goto e
	}
	goto x
j:
	bb = *(*int32)(unsafe.Add(a, _consts[23]))
	ai = bb + ah*164 + -164
	aj = b + 556
	if aj == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	n = l
	o = w
	p = t
	ak = 0
	goto h
C:
	ba = *(*int32)(unsafe.Add(a, _consts[21]))
	ah = ba
	goto j
A:
	x = R << 1
	goto B
ac:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bj + -1
	d = n
	e = o
	c = p
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = p
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	Fn9166(m, b+784, b+440, 3152, b+424, 5582256, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = bh + -1
	d = n
	e = o
	c = p
	goto f
G:
	aS = float64(1)
	goto H
J:
	K = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aT))
	goto K
m:
	ao = base.I32_trunc_sat_f64_u(K)
	if ao != 0 {
		goto ad
	}
	q = 1
	goto b
l:
	T = 0
	if S != 1 {
		q = T
		goto b
	}
	if an != 67 {
		q = T
		goto b
	}
	if base.F64_ne(K, float64(0)) != 0 {
		q = T
		goto b
	}
	goto m
L:
	aH = 1
	goto M
ad:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ao)))
	q = base.B2i32(bp == bn)
	goto b
N:
	aU = float64(0)
	goto O
P:
	aV = float64(1)
	goto Q
S:
	L = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aW))
	goto T
p:
	ar = base.I32_trunc_sat_f64_u(L)
	if ar != 0 {
		goto ae
	}
	r = 1
	goto c
o:
	V = 0
	if U != 1 {
		r = V
		goto c
	}
	if aq != 67 {
		r = V
		goto c
	}
	if base.F64_ne(L, float64(0)) != 0 {
		r = V
		goto c
	}
	goto p
U:
	aJ = 1
	goto V
ae:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+ar)))
	r = base.B2i32(bw == bu)
	goto c
W:
	aX = float64(0)
	goto X
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if bx != 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	co = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	Fn8709(m, b+704, b+344)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_eq(dd, float64(0)) == 0 {
		D = 1
		k = aR
		s = 0
		goto g
	}
af:
	D = as
	k = float64(432248)
	s = aK
	goto g
q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	au = c + bB
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(au)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cs
	de = *(*float64)(unsafe.Add(a, uint32(au)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = de
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	df = *(*float64)(unsafe.Add(a, uint32(d)+24))
	av = 4
	Fn9120(m, b+944, av)
	a = m.M
	dg = *(*float64)(unsafe.Add(a, uint32(b)+944))
	g = c + base.I32_trunc_sat_f64_u(dg)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4641803840935428096
	bD = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(bD)
	dh = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = dh
	cv = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bC)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = df
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if aw != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bE = Fn10115(m, 752792)
	a = m.M
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	Fn9394(m, b+656, b+312, 2497632, b+296)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = s
	if 1 < uint64(s+-1) {
		goto ai
	}
	aZ = float64(0)
	if base.F64_gt(k, aZ)|base.F64_lt(k, aZ) == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	ay = b + 912
	Fn9120(m, ay, 2)
	a = m.M
	F = ay
t:
	aN = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aO
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	cG = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	Fn9876(m, b+608, b+232, b+216, b+200, b+184)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	if base.I32_wrap_i64(I) != 72 {
		goto aj
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+at)+12))
	if bL == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	Fn10157(m, b+864, b+104, 111680, 5582472)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	Fn9870(m, b+880, b+88, b+72, b+56)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
ag:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aw)
	goto ah
r:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	Fn9120(m, b+896, 2)
	a = m.M
	di = *(*float64)(unsafe.Add(a, uint32(b)+896))
	E = c + base.I32_trunc_sat_f64_u(di)
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(E)+24)) = k
	bH = 1
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(bH)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if ax != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bI = Fn10115(m, 752856)
	a = m.M
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cB = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aM
	Fn9394(m, b+624, b+264, 2497704, b+248)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	F = b + 896
	goto t
ai:
	if D != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	bG = Fn10003(m, b+280)
	a = m.M
	if bG == 0 {
		goto s
	}
	goto r
al:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(ax)
	F = b + 896
	goto t
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	Fn10157(m, b+848, b+168, 111680, 6303408)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	Fn9870(m, b+560, b+152, b+136, b+120)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	G = Fn10049(m, bO, 72)
	a = m.M
	H = c + G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = az
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	cS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	Fn10109(m, G, az, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(G)
	*(*int32)(unsafe.Add(a, uint32(b)+3108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3116)) = c
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn9301(m, b+880, b+24, b+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto d
E:
	aA = int32(c5)
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = b + 556
	aD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aD == 0 {
		goto u
	}
	if aC == 0 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if bT == aC {
		goto am
	}
	X = 0
an:
	if X != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(b)+3116))
		bV = *(*int32)(unsafe.Add(a, uint32(b)+3112))
		bW = *(*int32)(unsafe.Add(a, uint32(b)+3108))
		aa = X
		N = bV
		O = bW
		P = bU
		ab = aB
		goto v
	}
	Fn66(m, W, aB)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	X = aD
	goto an
}
func Fn1075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, c, d, e, S, p, T, U, V, q, W, X, Y int32
	var r, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, f, g, s int32
	var al, am, an, ao, ap, aq, ar, as, at, h, i, t, au, av, aw, ax int32
	var ay int32
	var j, u, v, az, aA, aB, aC, aD, aE, aF, aG, aH, w, aI, k, l int64
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, x, y, a9, ba, n, bb int64
	var bc, bd, be, bf, bg, bh, z, A, B, C, D, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, o, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, E, F, G, H, I, bE, bF, bG, bH, bI, bJ, bK, J int64
	var bL, bM, bN, K, L, N, O float64
	P = m.G0
	b = P - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+736)) < 131073 {
		goto b
	}
	Fn8678(m, b+736)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	d = Fn10114(m, l1, 1)
	a = m.M
	e = c + d
	bL = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bL
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	p = c + S
	v = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))))
	bM = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	az = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	Fn10157(m, b+688, b+528, 127168, 5828928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	Fn9876(m, b+720, b+512, b+496, b+480, b+464)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	q = c + V
	w = int64(*(*uint8)(unsafe.Add(a, uint32(q)+2816)))
	bN = *(*float64)(unsafe.Add(a, uint32(q)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	aI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aI
	Fn10157(m, b+720, b+448, 127168, 5829000)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	Fn9876(m, b+720, b+432, b+416, b+400, b+384)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	Y = 0
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	Z = Fn10113(m, r+7068, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aa == Y {
		goto h
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn9166(m, b+640, b+368, 56584, b+352, 5829144, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	ac = Fn10113(m, r+7069, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ad == 0 {
		goto i
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	Fn9166(m, b+640, b+336, 56576, b+320, 5829288, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	Fn10157(m, b+720, b+304, 721928, 5829360)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	Fn10157(m, b+704, b+288, 723760, 5829432)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x
	Fn10157(m, b+640, b+272, 725136, 5829504)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	bb = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	if 1 < uint64(n+-1) {
		goto j
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+704))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ao == 0 {
		goto l
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	Fn9166(m, b+640, b+160, 838920, b+144, 5829648, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	Fn10157(m, b+640, b+128, 724936, 5829720)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	bv = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
	if 1 < uint64(o+-1) {
		goto m
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+704))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 0
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if aw == 0 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn9166(m, b+640, b+16, 838936, b, 5829864, 1)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		m.G0 = b + 2784
		return
	}
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 96824)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	Fn10157(m, b+672, b+240, 725136, 5829576)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	f = Fn10049(m, ak, 72)
	a = m.M
	g = c + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	bg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	Fn10109(m, f, s, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	z = 4680768334000553984
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(f)
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	C = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = C
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn8706(m, b+640, b+208, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bk
	goto k
j:
	if n == 0 {
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	ai = Fn10003(m, b+256)
	a = m.M
	if ai == 0 {
		goto d
	}
	goto c
l:
	Fn10017(m, 42, 96824)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	Fn10157(m, b+640, b+96, 724936, 5829792)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	at = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	h = Fn10049(m, at, 72)
	a = m.M
	i = c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h + 16
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	bC = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	Fn10109(m, h, t, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	E = 4680768334000553984
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = E
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(h)
	G = 6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = H
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	Fn8706(m, b+640, b+64, b+48, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	goto n
m:
	if o == 0 {
		goto f
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	ar = Fn10003(m, b+112)
	a = m.M
	if ar == 0 {
		goto f
	}
	goto e
o:
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, b, at, au, av, C, aw, ax, ay, d, e, az, aA, D, w, aB int32
	var aC, aD, E, aE, aF, aG, aH, aI, F, aJ, G, aK, k, l, aL, H int32
	var aM, aN, x, aO, aP, aQ, I, J, g, aR, K, aS, aT, aU, aV, aW int32
	var L, N, h, aX, O, aY, aZ, a0, a1, P, a2, a3, y, Q, f, a4 int32
	var a5, R, a6, a7, a8, a9, ba, bb, bc, n, o, S, T, bd, be, bf int32
	var bg int32
	var c, bh, bi, U, bj, bk, bl, i, V, bm, bn, bo, p, bp, bq, br int64
	var bs, bt, bu, bv, bw, W, q, bx, by, bz, bA, X, bB, bC, bD, z int64
	var bE, bF, bG, bH, bI, bJ, r, bK, bL, Y, bM, bN, bO, bP, bQ, Z int64
	var bR, bS, bT, bU, bV, aa, bW, bX, bY, ab, ac, s, bZ, b0, b1, b2 int64
	var b3, b4, ad, b5, b6, ae, b7, b8, af, ag, b9, ca, cb, t, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, ah, cs int64
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ai int64
	var aj, cD, j, u, ak, cE, v, cF, cG, al, cH, A, am, cI, cJ, cK float64
	var B, cL, an, cM, cN, ao, cO, ap, cP, cQ, aq, ar, cR float64
	as = m.G0
	b = as - 3200
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+1120)) < 131073 {
		goto e
	}
	Fn8678(m, b+1120)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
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
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bi
	Fn10157(m, b+3184, b+720, 3152, 5545392)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	aj = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aj
	if base.I32_wrap_i64(U) != 72 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(aj))))
	i = 1
	j = base.F64_convert_i32_u(aw)
	d = C
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = u
	e = d + l1
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	ak = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = ak
	if V != 72 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ak))))
	p = 1
	v = base.F64_convert_i32_u(az)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	if i != 1 {
		goto m
	}
	if p != 1 {
		goto c
	}
	if base.F64_ne(j, v) != 0 {
		goto c
	}
b:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 3200
	return
a:
	return
i:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bk
	Fn9872(m, b+3184, b+704)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	cD = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	i = bl
	j = cD
	d = ay
	goto j
k:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	Fn9872(m, b+3184, b+688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	p = bo
	v = cE
	goto l
f:
	Fn10017(m, 42, 97192)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	E = d + aD
	cF = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cF
	W = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bz
	Fn9870(m, b+3184, b+608, b+592, b+576)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = u
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	al = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = al
	if X != 72 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(al))))
	z = 1
	A = base.F64_convert_i32_u(aF)
o:
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = i
	if i != 1 {
		goto g
	}
	if z != 1 {
		goto g
	}
	F = base.F64_gt(j, A)
p:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	Fn10157(m, b+3184, b+512, 710344, 5545464)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	am = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = am
	if r == 0 {
		goto f
	}
	G = base.I32_trunc_sat_f64_u(am)
	if r != 7 {
		goto q
	}
	if G == 0 {
		goto f
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = u
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	k = d + aK
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bK
	cI = *(*float64)(unsafe.Add(a, uint32(k)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cI
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bL
	cJ = *(*float64)(unsafe.Add(a, uint32(k)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cJ
	Fn9120(m, b+1024, 2)
	a = m.M
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	l = d + base.I32_trunc_sat_f64_u(cK)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = cG
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aL)
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if H != 0 {
		goto r
	}
	aM = Fn10115(m, 750008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aM)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	Fn9394(m, b+3184, b+496, 2494176, b+480)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	B = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = base.I64_extend_i32_u(x) & 255
	if F == 0 {
		goto t
	}
	if x&255 != 72 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(B))))
	an = base.F64_convert_i32_u(aO)
	I = 1
v:
	J = 2
	Fn9120(m, b+960, J)
	a = m.M
	cM = *(*float64)(unsafe.Add(a, uint32(b)+960))
	g = d + base.I32_trunc_sat_f64_u(cM)
	aR = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694671040058490880
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if K != 0 {
		goto w
	}
	aS = Fn10115(m, 750032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aS)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	Fn9394(m, b+3184, b+400, 2494248, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ac
	Fn9876(m, b+992, b+368, b+352, b+336, b+320)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	Fn10157(m, b+976, b+304, 3152, 5545536)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	ap = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = base.I64_extend_i32_u(P) & 255
	cP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cP
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ad
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+976))
	Fn10157(m, b+928, b+288, 721672, 5545608)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if 1 < uint64(ae+-1) {
		goto x
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ar = float64(0)
	y = base.F64_gt(aq, ar) | base.F64_lt(aq, ar) ^ 1
h:
	Q = 5
	Fn9120(m, b+912, Q)
	a = m.M
	cR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	f = d + base.I32_trunc_sat_f64_u(cR)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(P)
	a4 = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(a4)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(b6)
	a5 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(a5)
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cQ
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ap
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(y)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if R != 0 {
		goto y
	}
	a6 = Fn10115(m, 750096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(a6)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cb
	Fn9394(m, b+3184, b+256, 2494392, b+240)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
z:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = t
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	ce = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	Fn9876(m, b+896, b+224, b+208, b+192, b+176)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if base.I32_wrap_i64(r) != 72 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+G)+12))
	if a9 == 0 {
		goto B
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	Fn10157(m, b+880, b+96, 111680, 5545680)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn9870(m, b+3184, b+80, b+64, b+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
m:
	D = base.I32_wrap_i64(p)
	w = base.I32_wrap_i64(i)
	if w&-129 != 67 {
		goto C
	}
	if D&-129 == 67 {
		goto D
	}
C:
	if w != D {
		goto c
	}
	if w != 4 {
		goto E
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bs
	aB = Fn10146(m, b+672, b+656)
	a = m.M
	if aB != 0 {
		goto c
	}
	goto b
D:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	aC = Fn10130(m, b+640, b+624)
	a = m.M
	if aC != 0 {
		goto b
	}
	goto c
E:
	if base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(v) {
		goto c
	}
	goto b
n:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	Fn9872(m, b+3184, b+560)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	z = bD
	A = cH
	goto o
g:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	aH = Fn10149(m, b+544, b+528)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = base.B2i32(aH == 1)
	goto p
r:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(H)
	goto s
t:
	if x&255 != 72 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(B))))
	ao = base.F64_convert_i32_u(aU)
	L = 1
G:
	N = 2
	Fn9120(m, b+960, N)
	a = m.M
	cO = *(*float64)(unsafe.Add(a, uint32(b)+960))
	h = d + base.I32_trunc_sat_f64_u(cO)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694672758045409280
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if O != 0 {
		goto H
	}
	aY = Fn10115(m, 750064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(aY)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aa
	bW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	Fn9394(m, b+3184, b+448, 2494320, b+432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
u:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	Fn9872(m, b+3184, b+416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3192)))
	cL = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	an = cL
	I = aQ
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(K)
	goto d
F:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	Fn9872(m, b+3184, b+464)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3192)))
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	ao = cN
	L = aW
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(O)
	goto d
x:
	if base.B2i32(ae == 0) != 0 {
		y = 1
		goto h
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	a3 = Fn10003(m, b+272)
	a = m.M
	y = base.B2i32(a3 == 0)
	goto h
y:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(R)
	goto z
A:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	Fn10157(m, b+864, b+160, 111680, 6297432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cC
	Fn9870(m, b+3184, b+144, b+128, b+112)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
B:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	n = Fn10049(m, bc, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	S = 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	cq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cr
	Fn10109(m, n, T, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(n)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = cu
	Fn9301(m, b+3184, b+S, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, w, s, aR, g, t, aS, d, J, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, K, e, a5, L, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf int32
	var c, bg, bh, N, bi, bj, bk, bl, bm, O, bn, bo, bp, bq, P, br int64
	var bs, bt, bu, bv, bw, bx, by, Q, R, S, bz, x, T, U, V, W int64
	var bA, y, X, Y, Z, aa, bB, z, ab, ac, ad, ae, bC, A, af, ag int64
	var ah, bD, B, ai, aj, ak, al, bE, C, am, an, ao, ap, bF, D, aq int64
	var ar, as, at, bG, E, au, av, aw, ax, bH, F, ay, az, aA, aB, bI int64
	var G, aC, aD, bJ, bK, bL, bM, H, I, bN, bO, bP, f, aE, bQ, bR int64
	var bS, u, bT, bU, bV, bW, bX, aF, bY, bZ, b0, b1, b2, aG, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var h, cz, i, cA, aH, aI, j, k, l, n, o, p, q, r, aJ, aK float64
	var cB, v, cC, cD, cE, aL, aM float64
	aN = m.G0
	b = aN - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+896)) < 131073 {
		goto n
	}
	Fn8678(m, b+896)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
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
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	Fn3300(m, b+848, l1, b+560)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+856))
	h = *(*float64)(unsafe.Add(a, uint32(b)+848))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	s = w + l1
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	cz = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cz
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bk
	Fn10157(m, b+720, b+544, 268120, 4543008)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	O = *(*int64)(unsafe.Add(a, uint32(b)+728))
	i = *(*float64)(unsafe.Add(a, uint32(b)+720))
	g = b + 704
	t = b + 528
	aS = m.G0
	d = aS - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if J == 6 {
		goto D
	}
	if J != 33 {
		goto E
	}
	bn = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bo
	Fn8721(m, d+32, d+16)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bq
	Fn8779(m, g, d)
	a = m.M
o:
	m.G0 = d + 48
	P = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(P+-1) {
		goto F
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+704))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) == 1 {
		goto p
	}
q:
	Fn10017(m, 42, 243456)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
D:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	cA = *(*float64)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+base.I32_trunc_sat_f64_u(cA))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[36]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(aV)>>4) & 1)
	goto o
E:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto o
p:
	Fn9120(m, b+832, 4)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	Fn10157(m, b+816, b+496, 376, 4543080)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = by
	Fn9306(m, b+720, b+480, b+464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Q = O + -1
	if 3 < uint64(Q) {
		goto c
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto G
	}
	R = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(R) {
		goto H
	}
	S = R
I:
	x = S
r:
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto J
	}
	V = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(V) {
		goto K
	}
	W = V
L:
	y = W
s:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Y = X + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto M
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto N
	}
	aa = Z
O:
	z = aa
t:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ac = ab + -1
	if 3 < uint64(ac) {
		goto f
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto P
	}
	ad = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ad) {
		goto Q
	}
	ae = ad
R:
	A = ae
u:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	af = N + -1
	if 3 < uint64(af) {
		goto g
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto S
	}
	ag = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ag) {
		goto T
	}
	ah = ag
U:
	B = ah
v:
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = B
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = ai + -1
	if 3 < uint64(aj) {
		goto h
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	ak = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ak) {
		goto W
	}
	al = ak
X:
	C = al
w:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	o = *(*float64)(unsafe.Add(a, uint32(l7)))
	am = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	an = am + -1
	if 3 < uint64(an) {
		goto i
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Y
	}
	ao = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ao) {
		goto Z
	}
	ap = ao
aa:
	D = ap
x:
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = D
	p = *(*float64)(unsafe.Add(a, uint32(l8)))
	aq = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto j
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ab
	}
	as = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(as) {
		goto ac
	}
	at = as
ad:
	E = at
y:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = E
	q = *(*float64)(unsafe.Add(a, uint32(l9)))
	au = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	av = au + -1
	if 3 < uint64(av) {
		goto k
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ae
	}
	aw = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aw) {
		goto af
	}
	ax = aw
ag:
	F = ax
z:
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	r = *(*float64)(unsafe.Add(a, uint32(l6)))
	ay = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	az = ay + -1
	if 3 < uint64(az) {
		goto l
	}
	switch base.I32_wrap_i64(az) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ah
	}
	aA = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aA) {
		goto ai
	}
	aB = aA
aj:
	G = aB
A:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aD
	Fn9895(m, b+864, b+448, b+432, b+416, 10, b+624)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bM
	Fn10157(m, b+720, b+400, 592976, 4543152)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = H
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = aJ
	I = 0
	aK = float64(0)
	if H == I {
		f = I
		v = aK
		goto B
	}
	if H != 7 {
		goto ak
	}
	if base.I32_trunc_sat_f64_u(aJ) == 0 {
		f = I
		v = aK
		goto B
	}
ak:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	Fn10157(m, b+720, b+384, 592992, 4543224)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = bP
	v = cB
B:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	if f == 0 {
		goto b
	}
	if f != 7 {
		goto al
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto b
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(l1)
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))))
	cC = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bQ
	Fn10157(m, b+800, b+368, 6328, 4543296)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
	Fn10157(m, b+784, b+352, 482320, 4543368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = u
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	Fn9870(m, b+720, b+336, b+320, b+304)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	K = 3
	Fn9120(m, b+768, K)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+768))
	e = w + base.I32_trunc_sat_f64_u(cE)
	a5 = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(a5)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4691573784522522624
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4693341112025219072
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cD
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	if L != 0 {
		goto am
	}
	a6 = Fn10115(m, 593032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(a6)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	Fn9394(m, b+720, b+288, 2346864, b+272)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
an:
	if base.I32_wrap_i64(f) != 6 {
		goto ao
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b2
	Fn8778(m, b+576, b+176)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aG+-1) {
		goto ap
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aM = float64(0)
	if base.F64_gt(aL, aM)|base.F64_lt(aL, aM) == 1 {
		goto m
	}
C:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cu
	Fn9870(m, b+720, b+64, b+48, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	Fn5723(m, l0, l1, b+16, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.G0 = b + 2944
	return
F:
	if P == 0 {
		goto q
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	aW = Fn10003(m, b+512)
	a = m.M
	if aW == 0 {
		goto q
	}
	goto p
c:
	x = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto c
	}
aq:
	bz = Fn9997(m, i)
	a = m.M
	x = bz
	goto r
H:
	S = 9221120237041090560
	goto I
d:
	y = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
J:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
ar:
	bA = Fn9997(m, j)
	a = m.M
	y = bA
	goto s
K:
	W = 9221120237041090560
	goto L
e:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
M:
	if base.F64_ge(k, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
as:
	bB = Fn9997(m, k)
	a = m.M
	z = bB
	goto t
N:
	aa = 9221120237041090560
	goto O
f:
	A = ab<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto f
	}
at:
	bC = Fn9997(m, l)
	a = m.M
	A = bC
	goto u
Q:
	ae = 9221120237041090560
	goto R
g:
	B = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
S:
	if base.F64_ge(h, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto g
	}
au:
	bD = Fn9997(m, h)
	a = m.M
	B = bD
	goto v
T:
	ah = 9221120237041090560
	goto U
h:
	C = ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto w
V:
	if base.F64_ge(n, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
av:
	bE = Fn9997(m, n)
	a = m.M
	C = bE
	goto w
W:
	al = 9221120237041090560
	goto X
i:
	D = am<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto x
Y:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
aw:
	bF = Fn9997(m, o)
	a = m.M
	D = bF
	goto x
Z:
	ap = 9221120237041090560
	goto aa
j:
	E = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto y
ab:
	if base.F64_ge(p, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto j
	}
ax:
	bG = Fn9997(m, p)
	a = m.M
	E = bG
	goto y
ac:
	at = 9221120237041090560
	goto ad
k:
	F = au<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto z
ae:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto k
	}
ay:
	bH = Fn9997(m, q)
	a = m.M
	F = bH
	goto z
af:
	ax = 9221120237041090560
	goto ag
l:
	G = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto A
ah:
	if base.F64_ge(r, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto l
	}
az:
	bI = Fn9997(m, r)
	a = m.M
	G = bI
	goto A
ai:
	aB = 9221120237041090560
	goto aj
am:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(L)
	goto an
ao:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	Fn10157(m, b+736, b+256, 96720, 6259344)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	Fn9876(m, b+720, b+240, b+224, b+208, b+192)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
m:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	Fn10157(m, b+752, b+144, 96720, 4543440)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	Fn9876(m, b+720, b+128, b+112, b+96, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
ap:
	if aG == 0 {
		goto C
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	a8 = Fn10003(m, b+160)
	a = m.M
	if a8 == 0 {
		goto C
	}
	goto m
	goto m
}
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a6, b, a7, a8, a9, R, c, d, ba, i, B, bb, S, T, U, bc int32
	var bd, be, j, C, bf, V, W, X, bg, bh, bi, k, D, bj, Y, Z int32
	var aa, bk, bl, bm, l, E, bn, ab, ac, ad, bo, bp, bq, n, F, br int32
	var ae, af, ag, bs, bt, bu, o, G, bv, ah, ai, aj, bw, bx, by, p int32
	var H, bz, ak, al, am, bA, bB, q, an, bC, r, I, bD, ao, ap, aq int32
	var bE, bF, bG, s, J, bH, ar, as, at, au, bI, av, t, bJ, u, K int32
	var bK, aw, ax, ay, bL, bM, v, az, bN, w, L, bO, aA, aB, aC, bP int32
	var bQ, aD, g, bR, x, N, bS, aE, aF, aG, aH, bT, aI, h, bU, y int32
	var O, bV, aJ, aK, aL, aM, bW, aN, z, bX, A, P, bY, aO, aP, aQ int32
	var bZ, b0, b1, b2 int32
	var aR, b3, b4, e, aS, b5, b6, b7, b8, aT, b9, ca, cb, cc, aU, cd int64
	var ce, cf, cg, aV, ch, ci, cj, ck, aW, cl, cm, cn, co, aX, cp, cq int64
	var cr, cs, aY, ct, cu, cv, cw, cx, cy, cz, cA, Q, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aZ, cP, cQ, cR, cS, cT int64
	var a0, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int64
	var a1, a2, f, a3, a4, c5, a5, c6, c7, c8, c9, da float64
	a6 = m.G0
	b = a6 - 2560
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a7-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aR+-1) {
		goto w
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto c
	}
d:
	Fn10017(m, 42, 455528)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(e) == 0 {
		goto x
	}
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	R = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if e == 7 {
		goto y
	}
	d = R
z:
	if d == 0 {
		i = R
		goto A
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = ba
A:
	if i == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[40])))
	if int32(uint32(B)>>16) != i {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	S = c + bb
	T = B & 65535
	U = T << 3
	*(*int64)(unsafe.Add(a, uint32(S+U+B&65528)+8)) = 0
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))) = uint8(bc)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aT
	if d != 0 {
		goto C
	}
	j = 0
D:
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[41])))
	if int32(uint32(C)>>16) != j {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	V = c + bf
	W = C & 65535
	X = W << 3
	*(*int64)(unsafe.Add(a, uint32(V+X+C&65528)+8)) = 0
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))) = uint8(bg)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aU
	if d != 0 {
		goto F
	}
	k = 0
G:
	if k == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[42])))
	if int32(uint32(D)>>16) != k {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	Y = c + bj
	Z = D & 65535
	aa = Z << 3
	*(*int64)(unsafe.Add(a, uint32(Y+aa+D&65528)+8)) = 0
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))) = uint8(bk)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aV
	if d != 0 {
		goto I
	}
	l = 0
J:
	if l == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[43])))
	if int32(uint32(E)>>16) != l {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ab = c + bn
	ac = E & 65535
	ad = ac << 3
	*(*int64)(unsafe.Add(a, uint32(ab+ad+E&65528)+8)) = 0
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))) = uint8(bo)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aW
	if d != 0 {
		goto L
	}
	n = 0
M:
	if n == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[44])))
	if int32(uint32(F)>>16) != n {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ae = c + br
	af = F & 65535
	ag = af << 3
	*(*int64)(unsafe.Add(a, uint32(ae+ag+F&65528)+8)) = 0
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))) = uint8(bs)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aX
	if d != 0 {
		goto O
	}
	o = 0
P:
	if o == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[45])))
	if int32(uint32(G)>>16) != o {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ah = c + bv
	ai = G & 65535
	aj = ai << 3
	*(*int64)(unsafe.Add(a, uint32(ah+aj+G&65528)+8)) = 0
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))) = uint8(bw)
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aY
	if d != 0 {
		goto R
	}
	p = 0
S:
	if p == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[46])))
	if int32(uint32(H)>>16) != p {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ak = c + bz
	al = H & 65535
	am = al << 3
	*(*int64)(unsafe.Add(a, uint32(ak+am+H&65528)+8)) = 0
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))) = uint8(bA)
T:
	q = 0
	an = Fn10106(m, q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+an))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	a3 = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = a3
	if d == q {
		r = q
		goto U
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	r = bC
U:
	if r == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[47])))
	if int32(uint32(I)>>16) != r {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ao = c + bD
	ap = I & 65535
	aq = ap << 3
	*(*float64)(unsafe.Add(a, uint32(ao+aq+I&65528)+8)) = a3
	bE = 72
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))) = uint8(bE)
	Fn10056(m, d)
	a = m.M
V:
	Fn9120(m, b+2544, 2)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = a4
	if d != 0 {
		goto W
	}
	s = 0
X:
	if s == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[48])))
	if int32(uint32(J)>>16) != s {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	ar = c + bH
	as = J & 65535
	at = 3
	au = as << (uint(at) % 32)
	*(*float64)(unsafe.Add(a, uint32(ar+au+J&65528)+8)) = a4
	*(*uint8)(unsafe.Add(a, uint32(ar+as+au&524224))) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < uint32(at) {
		goto n
	}
	Fn10056(m, d)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 0
	av = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto Y
	}
	t = av
Z:
	if t == 0 {
		u = av
		goto aa
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bJ
aa:
	if u == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[49])))
	if int32(uint32(K)>>16) != u {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aw = c + bK
	ax = K & 65535
	ay = ax << 3
	*(*int64)(unsafe.Add(a, uint32(aw+ay+K&65528)+8)) = 0
	bL = 2
	*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))) = uint8(bL)
ab:
	v = 0
	az = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+az))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 72
	a5 = base.F64_convert_i32_u(az)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = a5
	if d == v {
		w = v
		goto ac
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	w = bN
ac:
	if w == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[50])))
	if int32(uint32(L)>>16) != w {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	aA = c + bO
	aB = L & 65535
	aC = aB << 3
	*(*float64)(unsafe.Add(a, uint32(aA+aC+L&65528)+8)) = a5
	bP = 72
	*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))) = uint8(bP)
	Fn10056(m, d)
	a = m.M
ad:
	aD = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cO == 7 {
		goto ae
	}
	g = aD
af:
	if g == 0 {
		x = aD
		goto ag
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	x = bR
ag:
	if x == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[51])))
	if int32(uint32(N)>>16) != x {
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aE = c + bS
	aF = N & 65535
	aG = 3
	aH = aF << (uint(aG) % 32)
	c7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aE+aH+N&65528)+8)) = c7
	*(*uint8)(unsafe.Add(a, uint32(aE+aF+aH&524224))) = uint8(aZ)
	if uint32(base.I32_wrap_i64(aZ)) < uint32(aG) {
		goto r
	}
	Fn10056(m, g)
	a = m.M
r:
	aI = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cT == 7 {
		goto ah
	}
	h = aI
ai:
	if h == 0 {
		y = aI
		goto aj
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	y = bU
aj:
	if y == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[52])))
	if int32(uint32(O)>>16) != y {
		goto s
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aJ = c + bV
	aK = O & 65535
	aL = 3
	aM = aK << (uint(aL) % 32)
	c9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(aJ+aM+O&65528)+8)) = c9
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aM&524224))) = uint8(a0)
	if uint32(base.I32_wrap_i64(a0)) < uint32(aL) {
		goto t
	}
	Fn10056(m, h)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 0
	aN = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY == 7 {
		goto ak
	}
	z = aN
al:
	if z == 0 {
		A = aN
		goto am
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = bX
am:
	if A == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[53])))
	if int32(uint32(P)>>16) != A {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aO = c + bY
	aP = P & 65535
	aQ = aP << 3
	*(*int64)(unsafe.Add(a, uint32(aO+aQ+P&65528)+8)) = 0
	bZ = 2
	*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))) = uint8(bZ)
v:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	m.G0 = b + 2560
	return
w:
	if aR == 0 {
		goto d
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b4
	a9 = Fn10003(m, b+448)
	a = m.M
	if a9 == 0 {
		goto d
	}
	goto c
x:
	Fn10017(m, 42, 96824)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = base.I32_trunc_sat_f64_u(f)
	goto z
e:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b8
	Fn9166(m, b+2544, b+432, 455176, b+416, 4061832, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto B
C:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	j = be
	goto D
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cc
	Fn9166(m, b+2544, b+400, 430656, b+384, 4061904, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto E
F:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	k = bi
	goto G
g:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	Fn9166(m, b+2544, b+368, 455200, b+352, 4061976, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto H
I:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	l = bm
	goto J
h:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ck
	Fn9166(m, b+2544, b+336, 455248, b+320, 4062048, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto K
L:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	n = bq
	goto M
i:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = co
	Fn9166(m, b+2544, b+304, 268120, b+288, 4062120, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto N
O:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	o = bu
	goto P
j:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cs
	Fn9166(m, b+2544, b+272, 430584, b+256, 4062192, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto Q
R:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	p = by
	goto S
k:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cw
	Fn9166(m, b+2544, b+240, 455264, b+224, 4062264, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto T
l:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn9166(m, b+2544, b+208, 455176, b+192, 4062336, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto V
W:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	s = bG
	goto X
m:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cE
	Fn9166(m, b+2544, b+176, 430656, b+160, 4062408, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto n
Y:
	t = base.I32_trunc_sat_f64_u(c5)
	goto Z
o:
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	Fn9166(m, b+2544, b+144, 455200, b+128, 4062480, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ab
p:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	Fn9166(m, b+2544, b+112, 455248, b+96, 4062552, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ad
ae:
	g = base.I32_trunc_sat_f64_u(c6)
	goto af
q:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn9166(m, b+2544, b+80, 268120, b+64, 4062624, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto r
ah:
	h = base.I32_trunc_sat_f64_u(c8)
	goto ai
s:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	Fn9166(m, b+2544, b+48, 430584, b+32, 4062696, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto t
ak:
	z = base.I32_trunc_sat_f64_u(da)
	goto al
u:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c2
	Fn9166(m, b+2544, b+16, 455264, b, 4062768, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aC, b, aD, aE, y, f, z, A, aF, aG, aH, aI, B, p, aJ, e int32
	var C, aK, aL, D, aM, q, aN, aO, aP, E, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, F, G, H, I, J, d, a5 int32
	var K, a6, a7, a8, i, a9, ba, bb, bc, bd, be, bf, bg, bh, l, n int32
	var L, bi, bj, bk, bl int32
	var c, bm, bn, bo, bp, bq, br, N, O, P, bs, bt, bu, bv, j, g int64
	var bw, bx, by, bz, h, Q, R, bA, bB, bC, bD, bE, S, T, bF, bG int64
	var bH, bI, bJ, bK, U, V, bL, bM, bN, bO, bP, bQ, W, bR, r, bS int64
	var bT, X, Y, bU, bV, Z, aa, ab, ac, ad, ae, bW, bX, af, ag, ah int64
	var ai, k, bY, s, bZ, b0, b1, aj, b2, b3, b4, ak, al, b5, am, b6 int64
	var t, u, an, ao, ap, aq, ar, as, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, at, cp, cq, cr, cs, ct int64
	var cu, cv, au, av, aw, ax, ay, cw int64
	var az, o, cx, aA, aB, cy, cz, v, w, x, cA, cB, cC, cD, cE float64
	aC = m.G0
	b = aC - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aD-(b+992)) < 131073 {
		goto i
	}
	Fn8678(m, b+992)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn10106(m, y, 2)
	a = m.M
	A = f + z
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 72
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bn
	Fn10157(m, b+960, b+656, 597000, 4890408)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bp
	Fn10157(m, b+944, b+640, 596928, 4890480)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = br
	Fn10157(m, b+768, b+624, 135176, 4890552)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	az = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = az
	P = O & 4294967295
	if P == 72 {
		goto l
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
	Fn9115(m, b+912, b+608)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	Fn10116(m, b+592)
	a = m.M
l:
	B = base.I32_trunc_sat_f64_u(az)
	p = f + B
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	e = 0
	j = 7
	o = float64(0)
b:
	if P != 72 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C <= e {
		goto c
	}
	if uint32(C) <= uint32(e) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aK) <= uint32(e) {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+aL+e<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
e:
	al = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = al
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b5
	if base.I32_wrap_i64(al) != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(B)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	Fn9424(m, b+864, b+272, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
o:
	i = e + 1
f:
	t = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	Fn10157(m, b+768, b+256, 139696, 4890624)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	ba = Fn10129(m, b+240, 102208, 10)
	a = m.M
	if ba == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bb == 0 {
		goto q
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aq
	ar = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	Fn9303(m, b+816, b+224, b+208, -378767545)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	Fn10157(m, b+800, b+192, 183536, 4890696)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	Fn10157(m, b+784, b+176, 111736, 4890768)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cg
	Fn9870(m, b+848, b+160, b+144, b+128)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		e = i
		goto b
	}
a:
	return
d:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	goto e
c:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if bC != 0 {
		goto r
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cy) == 0 {
		goto s
	}
r:
	Fn10117(m)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	Fn9116(m, b+768, b+544)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
s:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	Fn2989(m, b+768, l1, b+528)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bI
	if j == 0 {
		goto t
	}
	if j != 7 {
		r = j
		v = o
		goto j
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		r = j
		v = o
		goto j
	}
t:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn10157(m, b+768, b+512, 128032, 4891272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = V
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = U
	Fn5533(m, b+896, l1, b+496, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	Fn10157(m, b+880, b+464, 183536, 4891344)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	Fn10157(m, b+768, b+448, 111736, 4891416)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = W
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bR
	cz = *(*float64)(unsafe.Add(a, uint32(b)+864))
	r = W
	v = cz
j:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	Fn10157(m, b+768, b+432, 597000, 4891488)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = X
	Fn10157(m, b+896, b+416, 596928, 4891560)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	Fn10157(m, b+768, b+400, 621896, 4891632)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Z
	Fn10157(m, b+768, b+384, 183536, 4891704)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	Fn10157(m, b+768, b+368, 111736, 4891776)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ad
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	Fn10157(m, b+768, b+352, 597000, 4891848)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	Fn10157(m, b+768, b+336, 596928, 4891920)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	Fn10157(m, b+768, b+320, 621912, 4891992)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bY
	if k == 0 {
		goto u
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if k != 7 {
		s = k
		x = w
		goto k
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		s = k
		x = w
		goto k
	}
u:
	F = 0
	G = Fn10106(m, F, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+G))) = F
	s = 72
	x = base.F64_convert_i32_u(G)
k:
	H = 0
	I = Fn10106(m, H, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+I))) = H
	J = 6
	Fn9120(m, l0, J)
	a = m.M
	cA = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = f + base.I32_trunc_sat_f64_u(cA)
	cB = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cB
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bZ)
	cC = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cC
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(r)
	cD = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cD
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(b1)
	a5 = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = x
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = base.F64_convert_i32_u(I)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	if K != 0 {
		goto v
	}
	a6 = Fn10115(m, 655312)
	a = m.M
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(a6)
	b2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn9394(m, b+768, b+304, 2410224, b+288)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
w:
	m.G0 = b + 3040
	return
m:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	Fn9207(m, b+768, b+576)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bz
	cx = *(*float64)(unsafe.Add(a, uint32(b)+912))
	q = f + base.I32_trunc_sat_f64_u(cx)
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aN) < 3 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aO) <= 2 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int64)(unsafe.Add(a, uint32(f+aP)+16))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(R+-1) {
		goto y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		i = e
		goto f
	}
	goto c
n:
	if g&4398046511104 != 0 {
		D = b + 768
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
g:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	goto h
x:
	if h&4398046511104 != 0 {
		E = b + 736
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
y:
	if R == 0 {
		i = e
		goto f
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	aQ = Fn10003(m, b+560)
	a = m.M
	if aQ == 0 {
		i = e
		goto f
	}
	goto c
v:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(K)
	goto w
p:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cv
	Fn10157(m, b+768, b+32, 594416, 4890984)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	Fn10157(m, b+768, b+16, 183536, 4891056)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn10157(m, b+768, b, 111736, 4891128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ay
	cw = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cw
	cE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	e = i
	j = ay
	o = cE
	goto b
q:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	Fn10157(m, b+832, b+112, 183536, 4890840)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ck
	Fn10157(m, b+768, b+96, 111736, 4890912)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cm
	l = Fn10049(m, aJ, 72)
	a = m.M
	n = f + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	cn = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	Fn10109(m, l, L, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(l)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	cp = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	Fn9301(m, b+768, b+64, b+48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	e = i
	goto b
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var af, a, ag, ah, ai, aj, ak, al, am, h, j, i, k, an, e, p int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, n, g, aI, q, aJ, aK, aL, aM, aN, aO, o, f int32
	var aP, r, aQ, aR, aS, aT, aU, aV int32
	var c, s, t, u, v, d, l, aW, aX, aY, aZ, a0, w, a1, a2, a3 int64
	var a4, a5, x, a6, a7, a8, a9, ba, bb, bc, bd, y, z, be, bf, bg int64
	var bh, bi, bj, A, bk, bl, B, C, D, E, bm, bn, bo, bp, F, G int64
	var H, I, bq, br, bs, bt, bu, J, K, L, N, bv, bw, bx, by, O int64
	var P, Q, R, S, bz, bA, bB, bC, bD, bE, bF, bG, T, U, V, bH int64
	var W, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, X, Y, Z, b1, aa, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, ab int64
	var cj, ac, ck, cl, ad, ae, cm, cn, co, cp, cq, cr, cs float64
	af = m.G0
	a = af - 3456
	m.G0 = a
	if 33030144 <= uint32(a+1408) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ag-(a+1408)) < 131073 {
		goto c
	}
	Fn8678(m, a+1408)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = s
	t = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = t
	u = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	Fn8869(m, a+1392, a+760, a+744, a+728)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[20]))
	ak = Fn10113(m, aj+8415, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(ak)
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = v
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = d
	l = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = l
	Fn258(m, a+1376, a+712, l1, a+696, a+680, a+664, a+648, a+632, a+616)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(a)+1384))
	if am != 7 {
		goto g
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+1376))
	if base.I32_trunc_sat_f64_u(cj) == 0 {
		goto h
	}
g:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 37
	ac = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = ac
	h = *(*int32)(unsafe.Add(b, _consts[3]))
	j = h + l1
	w = int64(*(*uint8)(unsafe.Add(b, uint32(j)+1120)))
	ck = *(*float64)(unsafe.Add(b, uint32(j)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = w
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a1
	i = a + 976
	k = a + 600
	an = m.G0
	e = an - 48
	m.G0 = e
	p = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if p == 6 {
		goto i
	}
	if p != 33 {
		goto j
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(k)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(k)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = a3
	Fn8721(m, e+32, e+16)
	b = m.M
	a4 = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = a5
	Fn8779(m, i, e)
	b = m.M
d:
	m.G0 = e + 48
	x = *(*int64)(unsafe.Add(b, uint32(a)+984))
	if 1 < uint64(x+-1) {
		goto k
	}
	ad = *(*float64)(unsafe.Add(b, uint32(a)+976))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(b, uint32(l0))) = ab
	m.G0 = a + 3456
	return
i:
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	ao = *(*int32)(unsafe.Add(b, _consts[3]))
	cl = *(*float64)(unsafe.Add(b, uint32(k)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao+base.I32_trunc_sat_f64_u(cl))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[36]))))
	*(*float64)(unsafe.Add(b, uint32(i))) = base.F64_convert_i32_u(int32(uint32(aq)>>4) & 1)
	goto d
j:
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(i))) = 0
	goto d
e:
	Fn9120(m, a+1296, 4)
	b = m.M
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a9
	Fn10157(m, a+1280, a+568, 376, 5008344)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1280))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1288))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bd
	Fn9306(m, a+960, a+552, a+536)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = -2251799813685248
	y = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = z
	be = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = z
	Fn9895(m, a+1344, a+520, a+504, a+488, 0, a+952)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bh
	Fn10157(m, a+1328, a+472, 183536, 5008416)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bj
	Fn10157(m, a+1312, a+456, 368, 5008488)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	if A == 0 {
		goto b
	}
	if A != 7 {
		goto l
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto b
	}
l:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bl
	Fn10157(m, a+960, a+440, 183536, 5008560)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = B
	Fn10157(m, a+960, a+424, 368, 5008632)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = D
	Fn10157(m, a+1248, a+408, 139696, 5008704)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bn
	aA = Fn10129(m, a+392, 469880, 5)
	b = m.M
	if aA == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bp
	Fn10157(m, a+960, a+376, 183536, 5008776)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = F
	Fn10157(m, a+960, a+360, 368, 5008848)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = H
	Fn10157(m, a+1232, a+344, 3152, 5008920)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	if bq&4294967167 != 67 {
		goto m
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bs
n:
	J = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = L
	N = 4681425292198150144
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = N
	Fn10143(m, a+960, 3, a+904)
	b = m.M
	bv = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bw
o:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = by
	O = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	Fn10157(m, a+960, a+312, 593312, 5008992)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1280)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = R
	S = int64(*(*uint8)(unsafe.Add(b, uint32(j)+1104)))
	cn = *(*float64)(unsafe.Add(b, uint32(j)+1096))
	*(*float64)(unsafe.Add(b, uint32(a)+1248)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = S
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bz
	Fn10157(m, a+960, a+296, 465008, 5009064)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bC&4294967167 != 67 {
		goto p
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bE
q:
	T = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 4693969551639969792
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = 4693969689078923264
	n = 3
	Fn10143(m, a+960, n, a+856)
	b = m.M
	co = *(*float64)(unsafe.Add(b, uint32(a)+960))
	bH = *(*int64)(unsafe.Add(b, uint32(a)+968))
	Fn9120(m, a+1184, n)
	b = m.M
	cp = *(*float64)(unsafe.Add(b, uint32(a)+1184))
	g = h + base.I32_trunc_sat_f64_u(cp)
	aI = 50115
	*(*uint16)(unsafe.Add(b, uint32(g)+16)) = uint16(aI)
	*(*uint8)(unsafe.Add(b, uint32(g)+18)) = uint8(bH)
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = 4693859600477192192
	*(*int64)(unsafe.Add(b, uint32(g)+32)) = 4693969070603632640
	*(*float64)(unsafe.Add(b, uint32(g)+40)) = co
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(n)
	q = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[55])))
	if q != 0 {
		goto r
	}
	aJ = Fn10115(m, 666304)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+840)) = base.F64_convert_i32_u(aJ)
	W = 72
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = W
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bK
	Fn9394(m, a+960, a+264, 2422536, a+248)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
s:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1184))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bQ
	Fn9870(m, a+1168, a+232, a+216, a+200)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bS
	Fn10157(m, a+1152, a+184, 593496, 5009136)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bU
	Fn10157(m, a+960, a+168, 128032, 5009208)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+968))
	cq = *(*float64)(unsafe.Add(b, uint32(a)+960))
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if bW&4294967167 != 67 {
		goto t
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bY
u:
	X = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 4693966940299853824
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = 4693971063468457984
	o = 3
	Fn10143(m, a+960, o, a+792)
	b = m.M
	cr = *(*float64)(unsafe.Add(b, uint32(a)+960))
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	Fn9120(m, a+1120, o)
	b = m.M
	cs = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	f = h + base.I32_trunc_sat_f64_u(cs)
	*(*uint8)(unsafe.Add(b, uint32(f)+17)) = uint8(bV)
	aP = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(aP)
	*(*uint8)(unsafe.Add(b, uint32(f)+18)) = uint8(b1)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(f)+32)) = cq
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = cr
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(o)
	r = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[56])))
	if r != 0 {
		goto v
	}
	aQ = Fn10115(m, 666376)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+776)) = base.F64_convert_i32_u(aQ)
	aa = 72
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = aa
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b4
	Fn9394(m, a+960, a+136, 2422608, a+120)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
w:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1160))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1152))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1168))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1176))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ca
	Fn9870(m, a+1104, a+104, a+88, a+72)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cg
	Fn9870(m, a+960, a+56, a+40, a+24)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ci
	Fn10015(m, a+8)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if x == 0 {
		goto f
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a7
	ar = Fn10003(m, a+584)
	b = m.M
	if ar == 0 {
		goto f
	}
	goto e
b:
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = 4693910521609453568
	goto o
m:
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bu
	Fn9072(m, a+960, a+328)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto n
p:
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bG
	Fn9072(m, a+960, a+280)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
r:
	*(*uint16)(unsafe.Add(b, uint32(g)+6)) = uint16(q)
	goto s
t:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b0
	Fn9072(m, a+960, a+152)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto u
v:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(r)
	goto w
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, aj, e, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, f, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH int32
	var c, D, aI, aJ, g, aK, aL, aM, aN, aO, aP, E, aQ, aR, aS, aT int64
	var h, i, aU, aV, aW, aX, aY, aZ, j, F, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, G, H, k, bf, bg, bh, bi int64
	var I, l, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, J, bu int64
	var bv, bw, bx, by, K, bz, bA, n, bB, bC, bD, bE, bF, bG, L, bH int64
	var bI, bJ, bK, o, p, bL, bM, bN, bO, bP, bQ, q, N, bR, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, O, P, r, b6 int64
	var b7, b8, b9, Q, s, ca, cb, cc, cd, ce, u, cf, cg, ch, ci, cj int64
	var ck, R, cl, cm, cn, co, cp int64
	var S, T, U, V, v, w, cq, cr, x, W, cs, y, X, Y, z, Z float64
	var A, B, ct, cu, C, aa, cv, d float64
	ab = m.G0
	b = ab - 3248
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+1184)) < 131073 {
		goto f
	}
	Fn8678(m, b+1184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	c = 0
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
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(D+-1) {
		goto m
	}
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto g
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(K+-1) {
		goto n
	}
	y = float64(0)
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(X, y)|base.F64_lt(X, y) == 1 {
		goto h
	}
	d = y
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 3248
	return
a:
	return
b:
	d = float64(1)
	goto d
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	Fn6258(m, b+3232, l1, b+704, b+688, b+672, b+656)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(E+-1) {
		goto o
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
p:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aT
	Fn10157(m, b+3232, b+624, 222304, 4411032)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if h == 0 {
		goto q
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if h != 7 {
		i = h
		w = v
		goto i
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		i = h
		w = v
		goto i
	}
q:
	i = 195
	w = float64(514200)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	if i&4294967167 != 67 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aV
s:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aZ
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	e = aj + l1
	cq = *(*float64)(unsafe.Add(a, uint32(e)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cq
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = F
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	Fn8818(m, b+1104, b+592, b+576, b+560)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if a3&4294967167 != 67 {
		goto t
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a5
u:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ba&4294967167 != 67 {
		goto v
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bc
w:
	G = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4692576951443914752
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 4692577776077635584
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = 4692578600711356416
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 4683926956029247488
	Fn10143(m, b+1168, 7, b+912)
	a = m.M
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+384)))
	cr = *(*float64)(unsafe.Add(a, uint32(e)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cr
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bl
	Fn9870(m, b+3232, b+512, b+496, b+480)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	Fn10157(m, b+3232, b+464, 514280, 4411104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	t = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = x
	if 1 < uint64(t+-1) {
		goto x
	}
	W = float64(0)
	if base.F64_gt(x, W)|base.F64_lt(x, W) == 1 {
		goto j
	}
	goto b
m:
	if D == 0 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aJ
	ae = Fn10003(m, b+720)
	a = m.M
	if ae == 0 {
		goto c
	}
	goto g
o:
	if E == 0 {
		goto c
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aR
	ag = Fn10003(m, b+640)
	a = m.M
	if ag == 0 {
		goto c
	}
	goto p
r:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aX
	Fn9072(m, b+3232, b+608)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
t:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a7
	Fn9072(m, b+3232, b+544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto u
v:
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	Fn9072(m, b+3232, b+528)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto w
j:
	bq = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	Fn10157(m, b+1152, b+432, 97312, 4411176)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	Fn10157(m, b+3232, b+416, 434200, 4411248)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cs
	J = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = by
	Fn9870(m, b+3232, b+400, b+384, b+368)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
x:
	if t == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	ap = Fn10003(m, b+448)
	a = m.M
	if ap == 0 {
		goto b
	}
	goto j
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bF
	Fn6258(m, b+3232, l1, b+336, b+320, b+304, b+288)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(L+-1) {
		goto y
	}
	z = float64(0)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.F64_gt(Z, z)|base.F64_lt(Z, z) == 1 {
		d = z
		goto d
	}
k:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	Fn10157(m, b+3232, b+256, 222304, 4411320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if o == 0 {
		goto z
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if o != 7 {
		p = o
		B = A
		goto l
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		p = o
		B = A
		goto l
	}
z:
	p = 195
	B = float64(514200)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = p
	if p&4294967167 != 67 {
		goto A
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bM
B:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bQ
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = q
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	f = ay + l1
	ct = *(*float64)(unsafe.Add(a, uint32(f)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = ct
	N = int64(*(*uint8)(unsafe.Add(a, uint32(f)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = N
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	Fn8818(m, b+1104, b+224, b+208, b+192)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if bU&4294967167 != 67 {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bW
D:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if b1&4294967167 != 67 {
		goto E
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = b3
F:
	O = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = P
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 4692576951443914752
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4692579150467170304
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = 4692578600711356416
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = 4683926956029247488
	Fn10143(m, b+1056, 7, b+752)
	a = m.M
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	cu = *(*float64)(unsafe.Add(a, uint32(f)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cu
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	Fn9870(m, b+3232, b+144, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	Fn10157(m, b+3232, b+96, 514280, 4411392)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	u = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = C
	if 1 < uint64(u+-1) {
		goto G
	}
	aa = float64(0)
	if base.F64_gt(C, aa)|base.F64_lt(C, aa) == 1 {
		goto e
	}
	goto b
n:
	Y = float64(0)
	if K == 0 {
		d = Y
		goto d
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bA
	at = Fn10003(m, b+352)
	a = m.M
	if at == 0 {
		d = Y
		goto d
	}
	goto h
y:
	if L == 0 {
		goto k
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	av = Fn10003(m, b+272)
	a = m.M
	if av == 0 {
		goto k
	}
	d = float64(0)
	goto d
A:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bO
	Fn9072(m, b+3232, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto B
C:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	Fn9072(m, b+3232, b+176)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
E:
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	Fn9072(m, b+3232, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto F
e:
	ch = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn10157(m, b+1152, b+64, 97312, 4411464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	Fn10157(m, b+3232, b+48, 434200, 4411536)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	R = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	Fn9870(m, b+3232, b+32, b+16, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
G:
	if u == 0 {
		goto b
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	aE = Fn10003(m, b+80)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, at, au, av, aw, ax, ay, az, aA, aB, w, n, aC, aD int32
	var aE, aF, g, x, o, f, y, aG, aH, z, aI, p, aJ, aK, aL, A int32
	var aM, aN, l, aO, B, q, d, C, aP, aQ, D, aR, r, aS, aT, aU int32
	var E, F, aV, aW, e, aX, aY, aZ, a0, G, s, a1, a2, a3, a4, a5 int32
	var a6, t, a7, H, a8 int32
	var c, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, I, J, bv, bw, bx, by, bz, bA, bB int64
	var bC, K, L, bD, N, bE, bF, bG, bH, h, bI, bJ, bK, bL, i, O int64
	var P, bM, bN, Q, R, bO, S, bP, u, v, T, bQ, U, V, bR, bS int64
	var bT, bU, j, bV, bW, bX, bY, k, W, X, bZ, b0, Y, Z, b1, aa int64
	var b2, b3, b4, b5, b6, ab, ac, b7, b8, b9, ca, ad, ae, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, af, cr, cs int64
	var ct, cu, cv, ag, cw, cx, cy int64
	var ah, ai, cz, cA, aj, ak, cB, cC, al, am, an, ao, ap, aq, cD, cE float64
	ar = m.G0
	b = ar - 2912
	m.G0 = b
	if 33030144 <= uint32(b+848) {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+848)) < 131073 {
		goto q
	}
	Fn8678(m, b+848)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
q:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch au + -11 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	Fn10157(m, b+2896, b+512, 293344, 6009648)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bi
r:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch ay + -11 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn10157(m, b+2896, b+464, 293344, 6009720)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bu
s:
	ah = *(*float64)(unsafe.Add(a, uint32(b)+832))
	I = *(*int64)(unsafe.Add(a, uint32(b)+808))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+800))
	J = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if J != 1 {
		goto A
	}
	if I != 1 {
		goto c
	}
	if base.F64_ne(ah, ai) != 0 {
		goto c
	}
d:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = L
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	N = L & 4294967295
	if N == 72 {
		goto B
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bF
	Fn9115(m, b+816, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	Fn10116(m, b+368)
	a = m.M
B:
	aF = 0
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+832))
	x = base.I32_trunc_sat_f64_u(cz)
	o = g + x
	f = aF
C:
	if N != 72 {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y <= f {
		goto e
	}
	if uint32(y) <= uint32(f) {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aG) <= uint32(f) {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(g+aH+f<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h
g:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	if base.I32_wrap_i64(R) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(x)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	Fn9424(m, b+768, b+320, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
F:
	l = f + 1
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = u
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = T
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	V = U & 4294967295
	if V == 72 {
		goto G
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	Fn9115(m, b+736, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	Fn10116(m, b+288)
	a = m.M
G:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+768))
	B = base.I32_trunc_sat_f64_u(cB)
	q = g + B
	d = 0
b:
	if V != 72 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C <= d {
		goto t
	}
	if uint32(C) <= uint32(d) {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aP) <= uint32(d) {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+aQ+d<<3)))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = j
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b1
	if base.I32_wrap_i64(Z) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(B)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b2
	Fn9424(m, b+704, b+240, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
J:
	e = d + 1
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b6
	Fn10157(m, b+2896, b+224, 183536, 6009792)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	Fn10157(m, b+688, b+208, 593888, 6009864)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b8
	Fn10157(m, b+672, b+192, 183536, 6009936)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	Fn10157(m, b+656, b+176, 593888, 6010008)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+664))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if ae != 1 {
		goto K
	}
	if ad != 1 {
		d = e
		goto b
	}
	if base.F64_ne(an, ao) != 0 {
		d = e
		goto b
	}
l:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	Fn10157(m, b+640, b+96, 430584, 6010080)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	Fn10157(m, b+624, b+80, 430584, 6010152)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	Fn6684(m, b+2896, b+64, b+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if 1 < uint64(af+-1) {
		goto L
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		d = e
		goto b
	}
M:
	t = 0
u:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if ct != 0 {
		goto N
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(cD) == 0 {
		goto O
	}
N:
	Fn10117(m)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cv
	Fn9116(m, b+2896, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
O:
	if t == 0 {
		f = l
		goto C
	}
	H = 1
	ag = 2
P:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if cw != 0 {
		goto Q
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cE) == 0 {
		goto R
	}
Q:
	Fn10117(m)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	Fn9116(m, b+2896, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
R:
	if H == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
v:
	m.G0 = b + 2912
	return
a:
	return
w:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	Fn8796(m, b+2896, b+544)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = be
	goto r
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	Fn8760(m, b+832, b+528)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto r
y:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	Fn8796(m, b+2896, b+496)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bq
	goto s
z:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	Fn8760(m, b+800, b+480)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto v
A:
	w = base.I32_wrap_i64(I)
	n = base.I32_wrap_i64(J)
	if n&-129 != 67 {
		goto T
	}
	if w&-129 == 67 {
		goto U
	}
T:
	if n != w {
		goto c
	}
	if n != 4 {
		goto V
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	aC = Fn10146(m, b+448, b+432)
	a = m.M
	if aC != 0 {
		goto c
	}
	goto d
V:
	if base.I32_trunc_sat_f64_u(ah) != base.I32_trunc_sat_f64_u(ai) {
		goto c
	}
	goto d
U:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bC
	aD = Fn10130(m, b+416, b+400)
	a = m.M
	if aD != 0 {
		goto d
	}
	goto c
e:
	H = 0
	ag = 0
	goto P
f:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Q
	goto g
D:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bJ
	Fn9207(m, b+2896, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	cA = *(*float64)(unsafe.Add(a, uint32(b)+816))
	p = g + base.I32_trunc_sat_f64_u(cA)
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aJ) < 3 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aK) <= 2 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+aL)+16))
	if i == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(i) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i
n:
	P = *(*int64)(unsafe.Add(a, uint32(b)+600))
	if 1 < uint64(P+-1) {
		goto X
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+592))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto e
	}
	l = f
	goto h
E:
	if h&4398046511104 != 0 {
		z = b + 2896
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
m:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = O
	goto n
W:
	if i&4398046511104 != 0 {
		A = b + 592
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto n
X:
	if P == 0 {
		l = f
		goto h
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bN
	aM = Fn10003(m, b+336)
	a = m.M
	if aM != 0 {
		goto e
	}
	l = f
	goto h
t:
	t = 1
	goto u
i:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Y
	goto j
H:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	Fn9207(m, b+2896, b+272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	cC = *(*float64)(unsafe.Add(a, uint32(b)+736))
	r = g + base.I32_trunc_sat_f64_u(cC)
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aS) < 3 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aT) <= 2 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+aU)+16))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k
p:
	X = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(X+-1) {
		goto Z
	}
	F = 1
	al = *(*float64)(unsafe.Add(a, uint32(b)+560))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != F {
		e = d
		goto k
	}
	t = F
	goto u
I:
	if j&4398046511104 != 0 {
		D = b + 2896
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
o:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = W
	goto p
Y:
	if k&4398046511104 != 0 {
		E = b + 560
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
Z:
	if X == 0 {
		e = d
		goto k
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b0
	aV = Fn10003(m, b+256)
	a = m.M
	if aV != 0 {
		goto t
	}
	e = d
	goto k
K:
	G = base.I32_wrap_i64(ad)
	s = base.I32_wrap_i64(ae)
	if s&-129 != 67 {
		goto aa
	}
	if G&-129 == 67 {
		goto ab
	}
aa:
	if s != G {
		d = e
		goto b
	}
	if s != 4 {
		goto ac
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	a1 = Fn10146(m, b+160, b+144)
	a = m.M
	if a1 != 0 {
		d = e
		goto b
	}
	goto l
ab:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	a2 = Fn10130(m, b+128, b+112)
	a = m.M
	if a2 == 0 {
		d = e
		goto b
	}
	goto l
ac:
	if base.I32_trunc_sat_f64_u(an) != base.I32_trunc_sat_f64_u(ao) {
		d = e
		goto b
	}
	goto l
L:
	if af == 0 {
		d = e
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	a6 = Fn10003(m, b+32)
	a = m.M
	if a6 == 0 {
		d = e
		goto b
	}
	goto M
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto v
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ar, b, as, at, au, av, d, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, s, t, p, f, aZ, a0, a1, a2, e, u, a3, g int32
	var a4, a5, a6, a7 int32
	var c, a8, a9, v, w, ba, bb, x, bc, bd, h, y, be, bf, bg, bh int64
	var bi, bj, bk, z, bl, bm, bn, A, bo, bp, B, i, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, C, D, bz, bA, E, F, bB, bC, bD, bE, G int64
	var H, bF, bG, bH, bI, I, bJ, bK, bL, bM, J, K, L, N, bN, bO int64
	var O, bP, bQ, P, j, bR, bS, bT, bU, bV, bW, bX, bY, bZ, Q, R int64
	var S, q, r, T, U, b0, b1, V, b2, b3, b4, b5, W, X, Y, Z int64
	var b6, b7, aa, b8, b9, ab, k, ca, cb, cc, cd, ce, cf, cg, ch, l int64
	var ac, ci, cj, ck, ad, n, cl, cm, cn, ae, o, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, cx, cy int64
	var cz, cA, af, ag, cB, cC, ah, ai, cD, aj, ak, al, am, cE, an, ao float64
	var ap, aq, cF, cG, cH, cI float64
	ar = m.G0
	b = ar - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+1520)) < 131073 {
		goto g
	}
	Fn8678(m, b+1520)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	c = 0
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
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a9
	Fn10157(m, b+1488, b+928, 131160, 4041888)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cz
	v = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	d = av + l1
	cA = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = w
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = w
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	Fn9889(m, b+1280, b+912, b+896)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(x+-1) {
		goto m
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto h
	}
i:
	cC = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cC
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = z
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bn
	Fn9889(m, b+1248, b+800, b+784)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(A+-1) {
		goto n
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto j
	}
k:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	aE = Fn10129(m, b+688, 6352, 1)
	a = m.M
	if aE == 0 {
		goto o
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = C
	D = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = D
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	Fn9900(m, b+1408, b+672, b+656)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = E
	F = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = F
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	Fn9900(m, b+1392, b+640, b+624)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bE
	Fn10157(m, b+1440, b+608, 454048, 4041960)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = G
	H = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = G
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	Fn9870(m, b+1184, b+592, b+576, b+560)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(I+-1) {
		goto p
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto l
	}
c:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	Fn10157(m, b+1104, b+384, 454048, 4042104)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = r
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = T
	U = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	Fn9870(m, b+1088, b+368, b+352, b+336)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(V+-1) {
		goto q
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto d
	}
e:
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cF
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	Fn9881(m, b+1296, b+224, b+208)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aX == 0 {
		goto r
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	Fn10004(m, l0, b+192, b+176)
	a = m.M
b:
	m.G0 = b + 3568
	return
a:
	return
h:
	cB = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = cB
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h
	be = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = be
	Fn9881(m, b+1456, b+864, b+848)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto s
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bi
	Fn10004(m, l0, b+832, b+816)
	a = m.M
	goto b
m:
	if x == 0 {
		goto i
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bd
	ax = Fn10003(m, b+880)
	a = m.M
	if ax == 0 {
		goto i
	}
	goto h
s:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
j:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	cD = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cD
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bq
	Fn9881(m, b+1424, b+752, b+736)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aD == 0 {
		goto t
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	Fn10004(m, l0, b+720, b+704)
	a = m.M
	goto b
n:
	if A == 0 {
		goto k
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bp
	aB = Fn10003(m, b+768)
	a = m.M
	if aB == 0 {
		goto k
	}
	goto j
t:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aP == 0 {
		goto u
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto b
l:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bM
	Fn10157(m, b+1360, b+528, 454048, 4042032)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	J = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = L
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	Fn9870(m, b+1152, b+512, b+496, b+480)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(O+-1) {
		goto v
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		goto c
	}
w:
	P = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cE = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cE
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bR
	Fn9881(m, b+1344, b+448, b+432)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto x
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bV
	Fn10004(m, l0, b+416, b+400)
	a = m.M
	goto b
p:
	if I == 0 {
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	aJ = Fn10003(m, b+544)
	a = m.M
	if aJ == 0 {
		goto c
	}
	goto l
v:
	if O == 0 {
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	aM = Fn10003(m, b+464)
	a = m.M
	if aM == 0 {
		goto c
	}
	goto w
x:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	goto b
u:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
f:
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ch
	cG = *(*float64)(unsafe.Add(a, uint32(d)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = cG
	aY = 2
	s = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[8]))))
	p = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(aZ) <= uint32(f) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = f + t
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	a1 = 72
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(f)>>4)))) = uint8(a1)
	e = f
z:
	u = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	g = a3 + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	cH = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = cH
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = l
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	Fn9881(m, b+1008, b+160, b+144)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	Fn10112(m, e, 0, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(l1)
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	cI = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cI
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	Fn9881(m, b+976, b+112, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	Fn10112(m, e, 1, b+80)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(e)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ae
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	co = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cq
	Fn9870(m, b+1104, b+64, b+48, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cs
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto A
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
d:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	Fn10157(m, b+1312, b+304, 454048, 4042176)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b7
	Fn9870(m, b+1056, b+288, b+272, b+256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aa+-1) {
		goto B
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto e
	}
	goto f
q:
	if V == 0 {
		goto d
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b3
	aS = Fn10003(m, b+320)
	a = m.M
	if aS != 0 {
		goto e
	}
	goto d
B:
	if aa == 0 {
		goto f
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	aV = Fn10003(m, b+240)
	a = m.M
	if aV == 0 {
		goto f
	}
	goto e
r:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	goto b
y:
	a2 = Fn10019(m, t, 72)
	a = m.M
	e = a2
	goto z
A:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto b
}
func Fn7669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var au, b, av, aw, z, c, e, ax, f, s, ay, A, B, C, az, aA int32
	var aB, D, g, aC, h, t, aD, E, F, G, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, H, aN, aO, i, aP, I, aQ, aR, aS, aT, J, j, aU int32
	var k, u, aV, K, L, N, aW, aX, aY, aZ, a0, a1, a2, O, l, a3 int32
	var n, v, a4, P, Q, R, a5, S, a6, a7, a8, T, o, a9, p, w int32
	var ba, U, V, W, bb, bc, bd int32
	var d, be, bf, bg, bh, X, Y, Z, aa, bi, bj, ab, bk, bl, bm, bn int64
	var bo, bp, bq, br, ac, ad, bs, bt, bu, bv, bw, bx, ae, by, bz, bA int64
	var bB, af, bC, bD, bE, bF, bG, bH, ag, bI, bJ, bK, bL, ah, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, ai, aj, b7, b8, b9, ca, cb, cc, cd, q, r, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, cn, x, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, y, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, ak, al, am, an, cR, cS, cT, cU, cV int64
	var cW int64
	var cX, cY, ao, ap, cZ, c0, c1, aq, ar, c2, c3, c4, c5, c6, c7, as float64
	var at, c8, c9, da, db float64
	au = m.G0
	b = au - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(av-(b+1024)) < 131073 {
		goto d
	}
	Fn8678(m, b+1024)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if be == 7 {
		goto p
	}
	e = z
q:
	if e == 0 {
		f = z
		goto r
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ax
r:
	if f == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[57])))
	if int32(uint32(s)>>16) != f {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	A = c + ay
	B = s & 65535
	C = B << 3
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bf
	cY = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cY
s:
	X = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Z
	aa = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = X
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	Fn9870(m, b+848, b+720, b+704, b+688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(ab+-1) {
		goto t
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto f
	}
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto u
	}
	if ae != 7 {
		goto h
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c1) != 0 {
		goto h
	}
u:
	Fn10017(m, 42, 96968)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(cX)
	goto q
e:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	Fn9162(m, b+864, b+736, 267904, 3481944)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto s
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 0
	da = *(*float64)(unsafe.Add(a, uint32(l2)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cN == 7 {
		goto w
	}
	o = T
x:
	if o == 0 {
		p = T
		goto y
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a9
y:
	if p == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[58])))
	if int32(uint32(w)>>16) != p {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	U = c + ba
	V = w & 65535
	W = V << 3
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cO
	db = *(*float64)(unsafe.Add(a, uint32(U+W+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = db
j:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	an = 4681932167058554880
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = an
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	cV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.G0 = b + 3072
	return
f:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bn
	D = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto z
	}
	g = D
A:
	if g == 0 {
		h = D
		goto B
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aC
B:
	if h == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[59])))
	if int32(uint32(t)>>16) != h {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	E = c + aD
	F = t & 65535
	G = F << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bp
	c0 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c0
C:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	Fn9881(m, b+960, b+640, b+624)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if aG == 0 {
		goto D
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	Fn9166(m, b+864, b+608, 147544, b+592, 3482088, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
t:
	if ab == 0 {
		goto g
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	aB = Fn10003(m, b+672)
	a = m.M
	if aB == 0 {
		goto g
	}
	goto f
z:
	g = base.I32_trunc_sat_f64_u(cZ)
	goto A
k:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = br
	Fn9162(m, b+864, b+656, 269720, 3482016)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto C
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	Fn10157(m, b+992, b+576, 136616, 3482160)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bB
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(af+-1) {
		goto E
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l4)))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto l
	}
m:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b2
	J = 0
	c5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3 == 7 {
		goto F
	}
	j = J
G:
	if j == 0 {
		k = J
		goto H
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
H:
	if k == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[60])))
	if int32(uint32(u)>>16) != k {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aV
	L = u & 65535
	N = L << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b4
	c6 = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = c6
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ai
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	Fn10157(m, b+864, b+352, 368, 3482520)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b9
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c7
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cb
	Fn10157(m, b+912, b+336, 128032, 3482592)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cd
	Fn10157(m, b+896, b+320, 128016, 3482664)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
	ce = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cg
	ck = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	Fn9924(m, b+864, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	Fn10157(m, b+864, b+208, 147544, 3482736)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = co
	if 1 < uint64(x+-1) {
		goto J
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+992))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) != 1 {
		goto c
	}
	goto b
l:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	Fn10155(m, b+976, b+544, 245448, 3482232, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	H = c + l1
	c2 = *(*float64)(unsafe.Add(a, uint32(H)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c2
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(H)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	bI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	Fn10157(m, b+912, b+528, 235184, 3482304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn10157(m, b+864, b+512, 3152, 3482376)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	Fn9120(m, b+880, 2)
	a = m.M
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+880))
	i = c + base.I32_trunc_sat_f64_u(c4)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bL)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = c3
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aP)
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if I != 0 {
		goto K
	}
	aQ = Fn10115(m, 296632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(aQ)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ah
	bM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	Fn9394(m, b+864, b+496, 2222448, b+480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
L:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bR
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	Fn9933(m, b+800, b+464, b+448, b+432, b+416, b+400)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b0
	Fn10015(m, b+384)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if af == 0 {
		goto m
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	aL = Fn10003(m, b+560)
	a = m.M
	if aL == 0 {
		goto m
	}
	goto l
K:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(I)
	goto L
F:
	j = base.I32_trunc_sat_f64_u(c5)
	goto G
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b6
	Fn9162(m, b+864, b+368, 280808, 3482448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto I
c:
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cu
	O = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv == 7 {
		goto M
	}
	l = O
N:
	if l == 0 {
		n = O
		goto O
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a3
O:
	if n == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[62])))
	if int32(uint32(v)>>16) != n {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + a4
	Q = v & 65535
	R = Q << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	S = P + R + v&65528 + 8
	y = cw
P:
	c9 = *(*float64)(unsafe.Add(a, uint32(S)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	cA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	Fn9870(m, b+864, b+160, b+144, b+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cG
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if a7 == 0 {
		goto v
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	Fn9166(m, b+864, b+112, 147544, b+96, 3482880, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	goto b
J:
	if x == 0 {
		goto c
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	a2 = Fn10003(m, b+192)
	a = m.M
	if a2 != 0 {
		goto b
	}
	goto c
M:
	l = base.I32_trunc_sat_f64_u(c8)
	goto N
o:
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	Fn9162(m, b+864, b+176, 245696, 3482808)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	S = b + 864
	y = cz
	goto P
w:
	o = base.I32_trunc_sat_f64_u(da)
	goto x
i:
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	Fn9162(m, b+864, b+80, 280672, 3482952)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ar, a, as, at, au, o, av, aw, ax, ay, az, aA, aB, aC, p, aD int32
	var aE, q, aF, aG, r, aH, aI, aJ, aK, aL, s, aM, t, aN, u, aO int32
	var aP, aQ, h, aR, v, aS, w, aT, aU, aV, i, aW, x, y, j, d int32
	var aX, aY, aZ, a0, c, z, a1, e, A, a2 int32
	var f, B, a3, a4, a5, a6, a7, a8, a9, ba, bb, C, D, bc, bd, E int64
	var F, be, bf, G, H, bg, bh, I, J, bi, bj, K, bk, bl, bm, bn int64
	var L, N, O, bo, bp, bq, br, bs, bt, bu, bv, P, Q, R, bw, bx int64
	var by, bz, bA, bB, bC, bD, S, T, bE, bF, bG, bH, U, bI, bJ, V int64
	var W, bK, bL, bM, bN, X, bO, bP, Y, Z, bQ, bR, bS, bT, aa, bU int64
	var bV, g, k, ab, ac, bW, bX, bY, bZ, b0, b1, ad, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, l, ca, ae, af, cb, cc, cd, ce, cf, cg, ag, ch int64
	var ci, cj, ck, cl, cm, cn, co, n, cp, ah, ai, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, aj, ak, al, am, an, ao, cM, cN, ap, aq, cO, cP float64
	var cQ, cR, cS, cT float64
	ar = m.G0
	a = ar - 3200
	m.G0 = a
	if 33030144 <= uint32(a+1152) {
		goto b
	}
	as = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(as-(a+1152)) < 131073 {
		goto b
	}
	Fn8678(m, a+1152)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(l1)
	au = *(*int32)(unsafe.Add(b, _consts[3]))
	o = au + l1
	B = int64(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	cI = *(*float64)(unsafe.Add(b, uint32(o)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = B
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a3
	Fn10157(m, a+1088, a+752, 581512, 4494120)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a5
	Fn10157(m, a+1072, a+736, 581728, 4494192)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bb
	Fn9870(m, a+1136, a+720, a+704, a+688)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = C
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = C
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bd
	Fn9878(m, a+1056, a+672, a+656)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = E
	be = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bf
	Fn9878(m, a+1040, a+640, a+624)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = G
	H = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = G
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bh
	Fn9878(m, a+1024, a+608, a+592)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if base.I32_wrap_i64(I) != 4 {
		goto g
	}
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = J
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bj
	K = 4636388754964724318
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	Fn9070(m, a+1120, 3, a+560, a+544)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bn
	L = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	if base.I32_wrap_i64(L) != 4 {
		goto i
	}
	N = 4636737291354636288
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = O
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = O
	Fn9070(m, a+912, 3, a+512, a+496)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = br
j:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bv
	P = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if base.I32_wrap_i64(P) != 4 {
		goto k
	}
	Q = 4637362376909166477
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Q
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = R
	Fn9070(m, a+912, 3, a+464, a+448)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bz
l:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bD
	aj = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.F64_gt(aj, float64(0.008856)) == 0 {
		goto m
	}
	S = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = S
	T = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = T
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = T
	Fn9473(m, a+912, a+432, a+416)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bH
n:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bJ
	al = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.F64_gt(al, float64(0.008856)) == 0 {
		goto o
	}
	V = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = W
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = W
	Fn9473(m, a+912, a+400, a+384)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bN
p:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bP
	an = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	if base.F64_gt(an, float64(0.008856)) == 0 {
		goto q
	}
	Y = 4599676419421066581
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = Y
	Z = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = Z
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Z
	Fn9473(m, a+912, a+368, a+352)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bT
r:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bV
	g = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	k = g & 4294967295
	if k != 4 {
		goto s
	}
	ab = 4637863191261478912
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ab
	ac = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ac
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bX
	Fn9070(m, a+912, 2, a+320, a+304)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bZ
	cM = *(*float64)(unsafe.Add(b, uint32(a)+1120))
	aq = cM
t:
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1008)) = base.F64_add(aq, float64(-16))
	if k == 4 {
		goto c
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	if ad&4294967295 == 4 {
		goto c
	}
	if ad == 1 {
		t = a + 1056
		goto u
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b3
	Fn9067(m, a+912, a+288)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	t = a + 912
u:
	cO = *(*float64)(unsafe.Add(b, uint32(t)))
	if g == 1 {
		u = a + 1040
		goto v
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b5
	Fn9067(m, a+800, a+272)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	u = a + 800
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cP = *(*float64)(unsafe.Add(b, uint32(u)))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_sub(cO, cP)
	h = a + 1120
d:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	cQ = *(*float64)(unsafe.Add(b, uint32(h)))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_mul(cQ, float64(500))
w:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cg
	if k == 4 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if ag&4294967295 == 4 {
		goto e
	}
	if g == 1 {
		v = a + 1040
		goto x
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ci
	Fn9067(m, a+912, a+176)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = a + 912
x:
	cR = *(*float64)(unsafe.Add(b, uint32(v)))
	if ag == 1 {
		w = a + 1024
		goto y
	}
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ck
	Fn9067(m, a+800, a+160)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	w = a + 800
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cS = *(*float64)(unsafe.Add(b, uint32(w)))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_sub(cR, cS)
	i = a + 1120
f:
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	cT = *(*float64)(unsafe.Add(b, uint32(i)))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_mul(cT, float64(200))
z:
	aW = 3
	x = int32(*(*uint8)(unsafe.Add(b, _consts[63])))
	y = int32(*(*uint16)(unsafe.Add(b, uint32(x<<1)+uint32(_consts[8]))))
	j = x * 12
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[9])))
	aX = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[10])))
	if uint32(aX) <= uint32(d) {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[9]))) = d + y
	aY = *(*int32)(unsafe.Add(b, _consts[11]))
	aZ = 72
	*(*uint8)(unsafe.Add(b, uint32(aY+int32(uint32(d)>>4)))) = uint8(aZ)
	c = d
B:
	z = 0
	a1 = *(*int32)(unsafe.Add(b, _consts[3]))
	e = a1 + c
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = aW
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(e))) = z
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cx
	A = 0
	Fn10109(m, c, A, a+64)
	b = m.M
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cz
	Fn10109(m, c, 1, a+48)
	b = m.M
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cB
	Fn10109(m, c, 2, a+32)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(c)
	a2 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a2 == A {
		goto C
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cF
	Fn10004(m, l0, a+16, a)
	b = m.M
D:
	m.G0 = a + 3200
	return
a:
	return
g:
	if I == 1 {
		p = a + 1056
		goto E
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bl
	Fn9067(m, a+912, a+576)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	p = a + 912
E:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cJ = *(*float64)(unsafe.Add(b, uint32(p)))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_div(cJ, float64(95.047))
	goto h
i:
	if L == 1 {
		q = a + 1040
		goto F
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bt
	Fn9067(m, a+912, a+528)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = a + 912
F:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cK = *(*float64)(unsafe.Add(b, uint32(q)))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_div(cK, float64(100))
	goto j
k:
	if P == 1 {
		r = a + 1024
		goto G
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bB
	Fn9067(m, a+912, a+480)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = a + 912
G:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cL = *(*float64)(unsafe.Add(b, uint32(r)))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_div(cL, float64(108.883))
	goto l
m:
	U = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = U
	ak = base.F64_mul(aj, float64(7.787))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = ak
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_add(ak, float64(0.13793103448275862))
	goto n
o:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = X
	am = base.F64_mul(al, float64(7.787))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_add(am, float64(0.13793103448275862))
	goto p
q:
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aa
	ao = base.F64_mul(an, float64(7.787))
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_add(ao, float64(0.13793103448275862))
	goto r
s:
	if g == 1 {
		s = a + 1040
		goto H
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b1
	Fn9067(m, a+912, a+336)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = a + 912
H:
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = 1
	cN = *(*float64)(unsafe.Add(b, uint32(s)))
	ap = base.F64_mul(cN, float64(116))
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = ap
	aq = ap
	goto t
c:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b9
	Fn9070(m, a+912, 1, a+256, a+240)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = l
	ca = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ca
	if base.I32_wrap_i64(l) != 4 {
		goto I
	}
	ae = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ae
	af = 4647503709213818880
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ae
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cc
	Fn9070(m, a+1104, 2, a+208, a+192)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto w
I:
	if l == 1 {
		h = a + 1120
		goto d
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ce
	Fn9067(m, a+912, a+224)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	h = a + 912
	goto d
e:
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = co
	Fn9070(m, a+912, 1, a+144, a+128)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = n
	cp = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = cp
	if base.I32_wrap_i64(n) != 4 {
		goto J
	}
	ah = 4641240890982006784
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ah
	ai = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cr
	Fn9070(m, a+912, 2, a+96, a+80)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ct
	goto z
J:
	if n == 1 {
		i = a + 1120
		goto f
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cv
	Fn9067(m, a+912, a+112)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	i = a + 912
	goto f
A:
	a0 = Fn10019(m, y, 72)
	b = m.M
	c = a0
	goto B
C:
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1128))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cH
	goto D
}
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, aA, aB, aC, aD, aE, E, c, F, aF, h, aG, aH, aI, aJ int32
	var aK, G, f, H, t, aL, aM, aN, I, aO, aP, aQ, aR, aS, J, i int32
	var aT, j, u, aU, K, L, N, aV, aW, aX, aY, aZ, O, k, a0, l int32
	var v, a1, P, Q, R, a2, a3, a4, S, n, a5, o, w, a6, T, U int32
	var V, a7, a8, p, q, W, X, a9, Y, r, ba, s, x, bb, Z, aa int32
	var ab, bc, ac, bd int32
	var d, ad, be, bf, ae, bg, bh, bi, y, bj, bk, bl, bm, bn, g, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, af int64
	var ag, bE, ah, bF, bG, bH, z, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var A, B, bR, bS, bT, bU, ai, bV, bW, bX, bY, aj, ak, bZ, b0, b1 int64
	var b2, b3, b4, al, am, an, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, ao, ap, aq int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ar, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, C, cP, cQ, cR, cS, cT int64
	var cU, as, at, au, e, cV, cW, D, cX, cY, av, aw, cZ, c0, ax, ay float64
	var c1, c2, c3, c4, c5, c6, c7 float64
	_ = aG
	az = m.G0
	b = az - 2960
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aA-(b+896)) < 131073 {
		goto f
	}
	Fn8678(m, b+896)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ad != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	cU = *(*float64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+base.I32_trunc_sat_f64_u(cU))))
	as = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = as
	au = as
t:
	if base.F64_eq(au, float64(0)) != 0 {
		goto g
	}
h:
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	F = Fn10106(m, E, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+F))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(F)
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	h = base.I32_wrap_i64(ad)
	aG = base.B2i32(h != 72)
	e = float64(0)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = e
	if h != 72 {
		goto v
	}
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cV))))
	y = 1
	D = base.F64_convert_i32_u(aH)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = D
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bj != 1 {
		goto i
	}
	if y != 1 {
		goto i
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.F64_lt(cX, D) != 0 {
		goto j
	}
x:
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	Y = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cK == 7 {
		goto y
	}
	r = Y
z:
	if r == 0 {
		s = Y
		goto A
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ba
A:
	if s == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[64])))
	if int32(uint32(x)>>16) != s {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	Z = c + bb
	aa = x & 65535
	ab = aa << 3
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	ac = Z + ab + x&65528 + 8
	C = cL
B:
	c7 = *(*float64)(unsafe.Add(a, uint32(ac)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	cP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cQ
	Fn9870(m, l0, b+576, b+560, b+544)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
C:
	m.G0 = b + 2960
	return
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto C
D:
	if base.I32_wrap_i64(ae) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(at) != 0 {
		goto h
	}
	goto g
s:
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	Fn9872(m, b+880, b+656)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+880))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if ae != 1 {
		goto D
	}
	au = at
	goto t
v:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	Fn9872(m, b+2944, b+640)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	y = bi
	D = cW
	goto w
j:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = e
	if h != 72 {
		goto E
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(e)
F:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = base.I32_trunc_sat_f64_u(cY)
	t = c + H
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aL) <= uint32(f) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aN+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = g
d:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bE
	if base.I32_wrap_i64(ag) != 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(H)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bF
	Fn9424(m, b+800, b+432, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
H:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bH
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bI
	if 1 < uint64(z+-1) {
		goto I
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto n
	}
b:
	e = base.F64_add(e, float64(1))
	goto u
i:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bn
	aJ = Fn10149(m, b+624, b+608)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != -1 {
		goto x
	}
	goto j
c:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = af
	goto d
E:
	if h&-129 != 67 {
		goto J
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	Fn9060(m, b+2944, b+496, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	goto e
l:
	if base.F64_gt(e, float64(0)) != 0 {
		goto K
	}
	G = 0
L:
	f = G
	goto F
K:
	G = -1
	goto L
m:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	Fn9878(m, b+816, b+464, b+448)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
G:
	if g&4398046511104 != 0 {
		I = b + 2944
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
J:
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	Fn9878(m, b+2944, b+528, b+512)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bD
	goto e
n:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bM
	J = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto M
	}
	i = J
N:
	if i == 0 {
		j = J
		goto O
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aT
O:
	if j == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+4183656+j<<2&28)))
	if int32(uint32(u)>>16) != j {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aU
	L = u & 65535
	N = L << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bO
	c0 = *(*float64)(unsafe.Add(a, uint32(K+N+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = c0
P:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	Fn9870(m, b+688, b+384, b+368, b+352)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ai+-1) {
		goto Q
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) == 1 {
		goto p
	}
	goto b
I:
	if z == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bK
	aS = Fn10003(m, b+416)
	a = m.M
	if aS == 0 {
		goto b
	}
	goto n
M:
	i = base.I32_trunc_sat_f64_u(cZ)
	goto N
o:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	Fn9162(m, b+2944, b+400, 464992, 4183656)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto P
p:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bY
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+832))
	aY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c1))+12))
	if aY == 0 {
		goto R
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	Fn10157(m, b+784, b+320, 111680, 4183728)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b0
	O = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b1 == 7 {
		goto S
	}
	k = O
T:
	if k == 0 {
		l = O
		goto U
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a0
U:
	if l == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4183800+l<<2&28)))
	if int32(uint32(v)>>16) != l {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + a1
	Q = v & 65535
	R = Q << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b2
	c3 = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = c3
V:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = am
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	cb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	Fn9924(m, b+720, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	Fn9870(m, b+2944, b+192, b+176, b+160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cl
	goto b
Q:
	if ai == 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	aX = Fn10003(m, b+336)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto p
R:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	S = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if co == 7 {
		goto W
	}
	n = S
X:
	if n == 0 {
		o = S
		goto Y
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a5
Y:
	if o == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+4183872+o<<2&28)))
	if int32(uint32(w)>>16) != o {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	T = c + a6
	U = w & 65535
	V = U << 3
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cp
	c5 = *(*float64)(unsafe.Add(a, uint32(T+V+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = c5
Z:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	cy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	Fn9924(m, b+752, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	p = Fn10049(m, aF, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	W = 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + W
	X = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	cB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	Fn10109(m, p, X, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(p)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	cD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	Fn9301(m, b+2944, b+W, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	goto b
S:
	k = base.I32_trunc_sat_f64_u(c2)
	goto T
q:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	Fn9162(m, b+2944, b+304, 465008, 4183800)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto V
W:
	n = base.I32_trunc_sat_f64_u(c4)
	goto X
r:
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cr
	Fn9162(m, b+2944, b+144, 465008, 4183872)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto Z
y:
	r = base.I32_trunc_sat_f64_u(c6)
	goto z
k:
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cN
	Fn9162(m, b+2944, b+592, 465112, 4183944)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	ac = b + 2944
	C = cO
	goto B
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bb, bc, I, j, bd, be, bf, bg, af, ag, ah, ai, aj, u, k int64
	var ak, bh, bi, bj, al, bk, bl, J, K, bm, bn, bo, am, bp, bq, br int64
	var L, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, l, an, bE int64
	var bF, bG, ao, bH, bI, bJ, N, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ, b0, ap, b1, b2, b3, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, aq, cd, ce, cf, cg, ch, ar, ci, cj, ck int64
	var cl, b, O, cm, cn, q, as, co, at, au, cp, cq, cr, h, cs, ct int32
	var cu, av, aw, cv, cw, ax, P, A, cx, cy, v, w, cz, ay, B, Q int32
	var r, cA, cB, cC, cD, cE, x, cF, cG, cH, az, R, S, cI, aA, cJ int32
	var aB, cK, T, aC, U, aD, aE, aF, cL, aG, aH, C, V, aI, cM, W int32
	var cN, cO, cP, cQ, cR, aJ, aK, n, f, D, aL, aM, X, o, aN, s int32
	var cS, cT, cU, aO, cV, E, cW, cX, aP, aQ, aR, cY, cZ, c0, aS, p int32
	var aT, aU, aV, y, g, c1, c2, c3, aW, t, c4, c5, c6, aX, c7, c8 int32
	var c9, aY, F, da, aZ, G, db, a0, Y, dc, dd, de, a1, Z, df, dg int32
	var dh int32
	var di, aa, dj, ab, dk, a2, i, ac, dl, e, a3, H, ad, dm, a4, a5 float64
	var a6, dn, d, ae, a7, do, a8, a9, z, ba float64
	_, _ = cv, cG
	c = 0
	cl = m.G0
	b = cl - 832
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
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bc
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I == c {
		goto k
	}
	if I != 7 {
		goto x
	}
	di = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(di) == 0 {
		goto k
	}
x:
	O = base.I32_wrap_i64(I)
	if uint32(O+-1) < 2 {
		goto l
	}
	if O == 195 {
		goto l
	}
	if O != 67 {
		goto y
	}
l:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = be
	Fn8968(m, b+640, b+544, b+528, b+512)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
z:
	af = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ai
	Fn9145(m, l0, b+496, b+480)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 72 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	co = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(aa))+12))
	n = co
	f = as
b:
	dk = *(*float64)(unsafe.Add(a, uint32(b)+784))
	D = f + base.I32_trunc_sat_f64_u(dk)
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 <= aL {
		goto B
	}
	ba = float64(0)
C:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ba
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9236(m, b+816, b+16, b)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.G0 = b + 832
	return
k:
	Fn10017(m, 42, 4816)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
	goto z
a:
	return
A:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[65]))
	if au == 0 {
		cp = 0
		cq = *(*int32)(unsafe.Add(a, _consts[3]))
		n = cp
		f = cq
		goto b
	}
	cr = 0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&28)+uint32(_consts[66])))
	if int32(uint32(cs)>>(uint(q)%32))&1 == cr {
		n = at
		f = h
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h+au)))
	if ct == 0 {
		n = at
		f = h
		goto b
	}
	cu = 0
	av = *(*int32)(unsafe.Add(a, _consts[67]))
	if av != 0 {
		aB = av
		goto D
	}
	aw = b + 816
	cv = 0
	cw = m.G0
	ax = 16
	P = cw - ax
	m.G0 = P
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = *(*int32)(unsafe.Add(a, _consts[65]))
	cy = *(*int32)(unsafe.Add(a, uint32(A+cx)))
	v = ax
E:
	if v*3 < cy<<3+8 {
		v = v << 1
		goto E
	}
	w = v << 2
	if uint32(w) < 8193 {
		goto F
	}
	cz = Fn10019(m, w, 0)
	a = m.M
	x = cz
d:
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = x
	if w == cF {
		goto G
	}
	base.MemoryFill(m, A+x, int32(0), w)
G:
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = v
	cH = *(*int32)(unsafe.Add(a, _consts[65]))
	az = *(*int32)(unsafe.Add(a, uint32(A+cH)))
	if az < 1 {
		goto H
	}
	R = 0
	S = 8
I:
	cI = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn9038(m, P, S+cI, R)
	a = m.M
	aA = R + 1
	if az != aA {
		R = aA
		S = S + 16
		goto I
	}
H:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aw))) = aj
	m.G0 = P + 16
	cJ = *(*int32)(unsafe.Add(a, _consts[67]))
	aB = cJ
D:
	cK = *(*int32)(unsafe.Add(a, _consts[68]))
	T = base.I32_trunc_sat_f64_u(aa)
	aC = 2147483647
	if uint32(T) < uint32(aC) {
		goto J
	}
	U = aC
K:
	aD = (int32(uint32(U)>>16) ^ U) * 2146121005
	aE = (cK + -1) & (int32(uint32(aD)>>15) ^ q ^ aD)
	aF = *(*int32)(unsafe.Add(a, uint32(h+aB+aE<<2)))
	if aF == 0 {
		n = cu
		f = h
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = aF
	aH = aE
	C = cL
L:
	V = h + C + aG<<4
	u = *(*int64)(unsafe.Add(a, uint32(V+-8)))
	if 18444492273895866367 < uint64(u) {
		goto M
	}
	W = C
	ab = base.F64_reinterpret_i64(u)
m:
	if base.I32_trunc_sat_f64_u(ab) != T {
		goto n
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(V+4))))
	if q != cN {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	n = cO
	f = h
	goto b
F:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>3))+uint32(_consts[69]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<1)+uint32(_consts[8]))))
	Q = ay * 12
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[9])))
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	if uint32(cA) <= uint32(r) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[9]))) = r + B
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[11]))
	cD = 254
	*(*uint8)(unsafe.Add(a, uint32(cC+int32(uint32(r)>>4)))) = uint8(cD)
	if B == cB {
		x = r
		goto d
	}
	base.MemoryFill(m, A+r, int32(0), B)
	x = r
	goto d
N:
	cE = Fn10019(m, B, 0)
	a = m.M
	x = cE
	goto d
J:
	U = T
	goto K
O:
	n = cP
	f = h
	goto b
M:
	if u&4398046511104 != 0 {
		aI = b + 816
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		cM = *(*int32)(unsafe.Add(a, _consts[65]))
		dj = *(*float64)(unsafe.Add(a, uint32(b)+816))
		W = cM
		ab = dj
		goto m
	}
	W = C
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
n:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[67]))
	cR = *(*int32)(unsafe.Add(a, _consts[68]))
	aJ = (cR + -1) & (aH + 1)
	aK = *(*int32)(unsafe.Add(a, uint32(h+cQ+aJ<<2)))
	if aK != 0 {
		aG = aK
		aH = aJ
		C = W
		goto L
	}
	goto O
P:
	Fn10017(m, 42, 47328)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aM = base.B2i32(q != 72) | base.B2i32(n != 0)
	X = base.I32_trunc_sat_f64_u(aa)
	a2 = base.F64_convert_i32_u(X)
	o = -1
	i = float64(0)
Q:
	if o != -1 {
		goto R
	}
	E = b + 768
o:
	J = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	K = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	Fn9144(m, b+816, b+432)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(dl, float64(0)) != 0 {
		goto S
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	Fn9188(m, b+816, b+368)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+816))
	a3 = base.F64_add(i, e)
	if base.F64_gt(a3, float64(9.007199254740991e+15)) != 0 {
		goto T
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aP = base.B2i32(bo&4294967295 != 72)
	if (base.F64_gt(a3, float64(4.294967295e+09))^-1|aP|aM)&1 == 0 {
		goto U
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[70]))
	if ((base.F64_le(e, float64(2.147483647e+09))^-1)&base.B2i32(aR != aQ)|aP|aM)&1 == aQ {
		goto V
	}
	if base.F64_gt(e, float64(0)) == 0 {
		z = i
		goto e
	}
	H = float64(0)
	ad = i
W:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = H
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = am
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	br = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	Fn9189(m, b+816, b+128, b+112)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(dm, float64(0)) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = H
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	Fn9193(m, b+656, b+96, b+80)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	Fn9291(m, b+816, b+64, b+48, b+32)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
X:
	a4 = float64(1)
	a5 = base.F64_add(ad, a4)
	a6 = base.F64_add(H, a4)
	if base.F64_lt(a6, e) != 0 {
		H = a6
		ad = a5
		goto W
	}
	z = a5
e:
	a1 = o + 1
	if a1 < o {
		goto Y
	}
	Z = a1
Z:
	if Z < aL {
		o = Z
		i = z
		goto Q
	}
	ba = z
	goto C
R:
	ac = base.F64_convert_i32_s(o)
	if -1 < o {
		s = o
		goto aa
	}
	if base.F64_gt(ac, float64(0)) != 0 {
		goto ab
	}
	aN = 0
ac:
	s = aN
aa:
	if 2147483646 < uint32(s) {
		goto p
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(s)) != 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(cS) <= uint32(s) {
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cT) <= uint32(s) {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+cU+s<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = k
g:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bl
	E = b + 720
	goto o
ab:
	aN = -1
	goto ac
f:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = al
	goto g
p:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ac
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	Fn9290(m, b+720, b+464, b+448)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	E = b + 720
	goto o
ad:
	if k&4398046511104 != 0 {
		aO = b + 816
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
S:
	if base.F64_ge(i, float64(9.007199254740991e+15)) != 0 {
		goto P
	}
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = i
	cd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	cg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	Fn9291(m, b+816, b+416, b+400, b+384)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	z = base.F64_add(i, float64(1))
	goto e
T:
	Fn10017(m, 42, 47328)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 45, 47376)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 72
	dn = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aS = base.I32_trunc_sat_f64_u(dn)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aS)
	p = f + aS
	if aR != 0 {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.F64_lt(e, base.F64_convert_i32_s(aT)) == 0 {
		y = aT
		goto q
	}
ae:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto r
	}
	y = base.I32_trunc_sat_f64_s(e)
q:
	if y < 1 {
		a9 = i
		goto af
	}
	g = 0
	d = i
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c1) <= uint32(g) {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(c2) <= uint32(g) {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = *(*int64)(unsafe.Add(a, uint32(f+c3+g<<3)))
	if bD == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	ae = base.F64_convert_i32_s(g)
	if -1 < g {
		t = g
		goto ah
	}
	if base.F64_gt(ae, float64(0)) != 0 {
		goto ai
	}
	aW = 0
aj:
	t = aW
ah:
	if 2147483646 < uint32(t) {
		goto s
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(t)) != 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c4) <= uint32(t) {
		goto i
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(c5) <= uint32(t) {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+c6+t<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = l
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b2
al:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	G = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(G) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(G)) != 0 {
		goto u
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	Fn10112(m, X, G, b+272)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b6
c:
	a8 = base.F64_add(d, float64(1))
	a0 = g + 1
	if a0 < g {
		goto an
	}
	Y = a0
ao:
	if Y < y {
		g = Y
		d = a8
		goto ag
	}
	a9 = a8
af:
	z = base.F64_add(base.F64_sub(e, base.F64_convert_i32_s(y)), a9)
	goto e
r:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ap
	}
	aU = 2147483647
aq:
	if base.F64_ne(e, e) != 0 {
		goto ar
	}
	aV = aU
as:
	y = aV
	goto q
ap:
	aU = -2147483648
	goto aq
ar:
	aV = 0
	goto as
i:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	goto j
h:
	a7 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = a7
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	Fn9189(m, b+816, b+256, b+240)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_eq(do, float64(0)) != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = a2
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	bM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = d
	Fn9290(m, b+816, b+224, b+208)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bO
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	F = base.I32_trunc_sat_f64_u(d)
at:
	if 2147483646 < uint32(F) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(F)) != 0 {
		goto w
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	Fn10112(m, X, F, b+144)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bS
	goto c
ai:
	aW = -1
	goto aj
s:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ae
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	bE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	Fn9290(m, b+688, b+352, b+336)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto al
ak:
	if l&4398046511104 != 0 {
		aX = b + 816
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto au
	}
	aY = 0
av:
	F = aY
	goto at
au:
	aY = -1
	goto av
w:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	Fn9292(m, b+816, b+192, b+176, b+160)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b0
	goto c
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aw
	}
	aZ = 0
ax:
	G = aZ
	goto am
aw:
	aZ = -1
	goto ax
u:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cc
	Fn9292(m, b+672, b+320, b+304, b+288)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
an:
	Y = 2147483647
	goto ao
Y:
	Z = 2147483647
	goto Z
}
func Fn9291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b8, b9, aB, ca, cb, cc, cd, ce, cf, cg, ch, U, aC, aD, ci int64
	var cj, ck, h, cl, cm, cn, co, V, aE, cp, cq, W, aF, aG, cr, cs int64
	var ct, i, cu, cv, cw, cx, aH, aI, cy, cz, cA, cB, j, aJ, cC, cD int64
	var cE, cF, cG, aK, aL, cH, cI, cJ, cK, aM, aN, cL, cM, cN, cO, cP int64
	var cQ, cR, cS, cT, cU, cV, cW, aO, cX, cY, aP, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, aQ int64
	var dn, b, do, aR, aS, A, dp, dq, aT, dr, aU, X, aV, e, B, Y int32
	var aW, aX, aY, aZ, Z, k, a0, aa, a1, a2, a3, a4, C, ab, l, a5 int32
	var a6, a7, ac, ad, a8, a9, ba, bb, bc, ds, bd, dt, du, ae, be, D int32
	var bf, dv, bg, af, E, dw, bh, ag, bi, bj, n, bk, bl, o, bm, bn int32
	var ah, dx, dy, p, F, d, ai, bo, dz, dA, dB, dC, dD, dE, bp, dF int32
	var aj, bq, ak, G, H, dG, br, dH, bs, dI, dJ, bt, dK, bu, bv, dL int32
	var bw, bx, dM, dN, dO, by, f, al, dP, am, q, bz, bA, bB, bC, I int32
	var bD, dQ, dR, bE, bF, r, an, dS, bG, dT, bH, bI, dU, bJ, J, dV int32
	var ao, ap, K, bK, bL, dW, L, aq, N, dX, bM, s, bN, bO, dY, bP int32
	var bQ, dZ, bR, ar, d0, d1, bS, as, bT, bU, t, bV, d2, d3, at, au int32
	var av, d4, bW, d5, g, u, bX, bY, O, aw, ax, d6, d7, d8, bZ, P int32
	var d9, b0, ea, eb, ay, ec, ed, ee, b1, Q, ef, eg, eh, b2, b3, R int32
	var ei, ej, ek int32
	var el, em, v, az, en, S, eo, aA, ep, T, b4, w, eq, er, x, es float64
	var c, b5, b6, et, b7, eu, y float64
	_ = dA
	z = 0
	dn = m.G0
	b = dn - 704
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = z
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if do != 72 {
		goto B
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b9
	Fn8778(m, b+640, b+480)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if aB == 0 {
		goto C
	}
	if aB != 7 {
		goto i
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(el) != 0 {
		goto i
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	aR = base.I32_trunc_sat_f64_u(em)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aR)
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto j
	}
	A = base.I32_trunc_sat_f64_u(v)
D:
	if 2147483646 < uint32(A) {
		goto k
	}
	if base.F64_ne(v, base.F64_convert_i32_u(A)) != 0 {
		goto k
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	Fn10112(m, aR, A, b)
	a = m.M
b:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 704
	return
E:
	Fn10017(m, 42, 6160)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn10017(m, 42, 6112)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bm = base.I32_trunc_sat_f64_u(b4)
	if bm == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+616))
	w = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b4
	cC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	bn = b + 688
	ah = b + 416
	dx = 0
	dy = m.G0
	p = dy - 16
	m.G0 = p
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	eq = *(*float64)(unsafe.Add(a, uint32(ah)))
	d = base.I32_trunc_sat_f64_u(eq)
	ai = F + d
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+6)))
	if bo == dx {
		goto d
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if dz&16 == 0 {
		goto G
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = dB + 1
G:
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[72]))
	dE = *(*int32)(unsafe.Add(a, uint32(F+dD+bo*24)+8))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	cD = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cE
	dF = Fn9161(m, p)
	a = m.M
	if bp == dC {
		goto H
	}
	aj = dE
	bq = bp
	ak = dF
I:
	G = F + ak
	H = F + aj
	dG = *(*int32)(unsafe.Add(a, uint32(H+8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	br = 12
	dH = *(*int32)(unsafe.Add(a, uint32(H+br)))
	*(*int32)(unsafe.Add(a, uint32(G+4))) = dH
	bs = 16
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(H+bs))))
	*(*uint8)(unsafe.Add(a, uint32(G+bs))) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(H+17))))
	*(*uint8)(unsafe.Add(a, uint32(G+18))) = uint8(dJ)
	bt = bq + -1
	if bt != 0 {
		aj = aj + br
		bq = bt
		ak = ak + 20
		goto I
	}
H:
	if d == 0 {
		goto d
	}
	dK = 0
	bu = *(*int32)(unsafe.Add(a, _consts[73]))
	if bu == dK {
		goto d
	}
	bv = int32(uint32(d) >> 4)
	if uint32(d) < uint32(bu) {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, _consts[74]))
	bw = int32(uint32(d) >> 5)
	bx = dL + bw&134217472 + bw&224
	cF = *(*int64)(unsafe.Add(a, uint32(bx)))
	cG = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	if cF&(int64(1)<<(uint(base.I64_extend_i32_u(bv))%64))&(cG^-1) == 0 {
		goto K
	}
J:
	dM = *(*int32)(unsafe.Add(a, _consts[75]))
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(dM+int32(uint32(d)>>9)))) = uint8(dN)
K:
	dO = *(*int32)(unsafe.Add(a, _consts[11]))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dO+bv))))
	if by == 7 {
		goto d
	}
	if by == 246 {
		goto d
	}
	Fn10053(m, d, 7)
	a = m.M
d:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(bn))) = aK
	m.G0 = p + 16
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	al = f + bm
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	am = dP * 20
	q = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bz = am + q
	if base.I32_wrap_i64(j) != 5 {
		goto L
	}
	if am < 1 {
		goto c
	}
	bA = base.I32_trunc_sat_f64_u(w)
	bB = 2147483647
	if uint32(bA) < uint32(bB) {
		goto M
	}
	bC = bB
N:
	I = q
O:
	bD = f + I
	dQ = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if dQ != bC {
		goto P
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bD+18))))
	if dR&255 == 5 {
		g = I
		goto e
	}
P:
	bE = I + 20
	if bE < bz {
		I = bE
		goto O
	}
c:
	es = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(es)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	O = base.I32_trunc_sat_f64_s(c)
Q:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = aw + u
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(d6) <= uint32(O) {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(d7) <= uint32(O) {
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cN = *(*int64)(unsafe.Add(a, uint32(aw+d8+O<<3)))
	if cN == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(u)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	P = base.I32_trunc_sat_f64_u(c)
R:
	if 2147483646 < uint32(P) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(P)) != 0 {
		goto n
	}
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cP
	Fn10112(m, u, P, b+176)
	a = m.M
	goto b
f:
	bk = (int32(uint32(n)>>15) ^ n) * -2048144777
	bl = (int32(uint32(bk)>>13) ^ bk) * -1028477379
	o = int32(uint32(bl)>>16) ^ bl
	goto g
S:
	ae = e + Y
	if Y < 4 {
		af = 374761393
		E = e
		goto T
	}
	be = 374761393
	D = e
U:
	bf = D + 4
	dv = *(*int32)(unsafe.Add(a, uint32(B+4+D)))
	bg = base.I32_rotl(dv*-1028477379+be, int32(17)) * 668265263
	if D+8 <= ae {
		be = bg
		D = bf
		goto U
	}
	af = bg
	E = bf
T:
	if ae == E {
		ag = af
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B+E)+4))
	bh = -1
	ag = base.I32_rotl(dw&int32(int64(bh<<(uint((ae-E)<<3)%32))^int64(bh))*-1028477379+af, int32(17)) * 668265263
V:
	bi = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	bj = (int32(uint32(bi)>>13) ^ bi) * -1028477379
	o = int32(uint32(bj)>>16) ^ bj
	goto g
B:
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(W) != 7 {
		i = W
		T = aA
		goto o
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		i = W
		T = aA
		goto o
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	aG = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aG
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aF
	Fn9293(m, b+672, b+576, b+560)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+680))
	i = ct
	T = ep
o:
	bd = base.I32_wrap_i64(i)
	if bd != 5 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = T
p:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aI
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	cA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cB
	Fn9136(m, b+688, b+528, b+512, b+496, 14)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
i:
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(U) != 7 {
		h = U
		S = az
		goto q
	}
	if base.I32_trunc_sat_f64_u(az) == 0 {
		h = U
		S = az
		goto q
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aC
	aD = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aD
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn9293(m, b+672, b+464, b+448)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+680))
	h = ck
	S = en
q:
	aT = base.I32_wrap_i64(h)
	if aT != 5 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = S
r:
	V = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	aE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	cp = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	aU = base.I32_wrap_i64(V)
	if aU == 5 {
		o = 0
		goto g
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+592))
	X = base.I32_trunc_sat_f64_u(eo)
	aV = 2147483647
	if uint32(X) < uint32(aV) {
		goto Y
	}
	e = aV
Z:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = *(*int32)(unsafe.Add(a, uint32(B+X)))
	if aU != 67 {
		goto S
	}
	aW = 1
	aX = Y << (uint(aW) % 32)
	if aW <= aX {
		goto aa
	}
	n = 374761393
	goto f
j:
	if base.F64_gt(v, float64(0)) != 0 {
		goto ab
	}
	aS = 0
ac:
	A = aS
	goto D
ab:
	aS = -1
	goto ac
k:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	Fn9292(m, b+608, b+48, b+32, b+16)
	a = m.M
	dp = m.ExcPending
	if dp == 0 {
		goto b
	}
a:
	return
X:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = S
	if aT&-129 == 67 {
		cl = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = cl
		cm = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = cm
		goto r
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	Fn9072(m, b+672, b+432)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto r
Y:
	e = X
	goto Z
aa:
	aY = aX + e
	aZ = 0
	Z = aZ
	k = e + 2
	a0 = aZ
	aa = 374761393
ad:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(B+k+2))))
	a2 = int32(int64(a1&255<<(uint(Z)%32)) | int64(a0))
	a3 = Z + 8
	if a3 != 32 {
		C = a3
		ab = a2
		l = aa
		goto ae
	}
	a4 = 0
	C = a4
	ab = a4
	l = base.I32_rotl(a2*-1028477379+aa, int32(17)) * 668265263
ae:
	a5 = int32(uint32(a1) >> 8)
	if a5 == 0 {
		ac = C
		ad = ab
		goto af
	}
	a6 = int32(int64(a5<<(uint(C)%32)) | int64(ab))
	a7 = C + 8
	if a7 == 32 {
		goto ag
	}
	ac = a7
	ad = a6
af:
	if aY <= k {
		goto ah
	}
	ba = ac
	bb = ad
	bc = l
ai:
	Z = ba
	k = k + 2
	a0 = bb
	aa = bc
	goto ad
ah:
	if ac == 0 {
		n = l
		goto f
	}
	n = base.I32_rotl(ad*-1028477379+l, int32(17)) * 668265263
	goto f
ag:
	a8 = base.I32_rotl(a6*-1028477379+l, int32(17)) * 668265263
	a9 = 0
	if k < aY {
		ba = a9
		bb = a9
		bc = a8
		goto ai
	}
	n = a8
	goto f
W:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = T
	if bd&-129 == 67 {
		cu = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = cu
		cv = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
		goto p
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cx
	Fn9072(m, b+672, b+544)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto p
aj:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+16)))
	if eg&2 == 0 {
		goto E
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = de
	Fn9300(m, b+688, b+320, b+304)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	b2 = base.I32_trunc_sat_f64_u(eu)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(b2)
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto s
	}
	R = base.I32_trunc_sat_f64_u(y)
ak:
	if 2147483646 < uint32(R) {
		goto t
	}
	if base.F64_ne(y, base.F64_convert_i32_u(R)) != 0 {
		goto t
	}
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	Fn10112(m, b2, R, b+240)
	a = m.M
	goto b
e:
	if g != 0 {
		goto aj
	}
	goto c
L:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if bF&8 != 0 {
		goto al
	}
	if am < 1 {
		goto c
	}
	r = q
am:
	an = f + r
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	if dS != o {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bG == base.I32_trunc_sat_f64_u(w) {
		g = r
		goto e
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(an+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bG)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aL
	cH = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cI
	dT = Fn10130(m, b+352, b+336)
	a = m.M
	if dT != 0 {
		g = r
		goto e
	}
an:
	bH = r + 20
	if bH < bz {
		r = bH
		goto am
	}
	goto c
M:
	bC = bA
	goto N
al:
	if bF&32 == 0 {
		goto ao
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cK
	bI = b + 688
	dU = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	er = *(*float64)(unsafe.Add(a, uint32(b+400)))
	J = bJ + base.I32_trunc_sat_f64_u(er)
	dV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ao = bJ + dV
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	K = ap & 31
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = int32(1) << (uint(ap) % 32)
	if bL < 16 {
		L = dU
		goto u
	}
	if 15 < uint32(K) {
		goto ap
	}
	x = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aq:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto v
	}
	L = base.I32_trunc_sat_f64_s(x)
u:
	aq = int32(int64(ao) + int64(int32(20)<<(uint(ap)%32)))
	if L == 0 {
		goto ar
	}
	base.MemoryFill(m, aq, int32(0), L)
ar:
	if bK < 1 {
		goto as
	}
	N = 0
at:
	dX = *(*int32)(unsafe.Add(a, uint32(ao+N*20)))
	bM = dX
au:
	s = bM & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if bL < 32769 {
		goto av
	}
	bN = 2
	bO = aq + int32(uint32(s)>>(uint(bN)%32))*20 + s<<(uint(bN)%32)&12
	dY = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dY != 0 {
		goto w
	}
	bP = N + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	ar = bP
aw:
	if ar != bK {
		N = ar
		goto at
	}
as:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(bI))) = aM
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = aM
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	d1 = d0 & 223
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(d1)
ao:
	bS = f + q
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+19)))
	bT = int32(int64(bS) + int64(int32(20)<<(uint(as)%32)))
	bU = o
ax:
	t = bU & int32(int64(int32(2)<<(uint(as)%32))+int64(int32(-1)))
	if int32(1)<<(uint(as)%32) < 32769 {
		goto ay
	}
	bV = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(bT+int32(uint32(t)>>(uint(bV)%32))*20+t<<(uint(bV)%32)&12)))
	at = d2
az:
	if at == 0 {
		goto c
	}
	au = q + -20 + at*20
	av = f + au
	d4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if d4 != o {
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bW == base.I32_trunc_sat_f64_u(w) {
		g = au
		goto e
	}
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(bW)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	cL = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cM
	d5 = Fn10130(m, b+384, b+368)
	a = m.M
	if d5 != 0 {
		g = au
		goto e
	}
aA:
	bU = t + 1
	goto ax
v:
	dW = Fn10005(m, x)
	a = m.M
	L = dW
	goto u
ap:
	x = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aq
aB:
	bR = N + 1
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(bR)
	ar = bR
	goto aw
w:
	bM = s + 1
	goto au
av:
	bQ = aq + s>>3*20 + s<<1&14
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	if dZ == 0 {
		goto aB
	}
	goto w
ay:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bT+t>>3*20+t<<1&14))))
	at = d3
	goto az
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aC
	}
	bX = 2147483647
aD:
	if base.F64_ne(c, c) != 0 {
		goto aE
	}
	bY = bX
aF:
	O = bY
	goto Q
aC:
	bX = -2147483648
	goto aD
aE:
	bY = 0
	goto aF
h:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cW
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aO
	b0 = base.I32_wrap_i64(aO)
	if b0 == 7 {
		goto x
	}
	if b0 != 33 {
		goto aG
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cY
	Fn8776(m, b+688, b+160)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aP+-1) {
		goto aH
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	b6 = float64(0)
	ay = base.F64_gt(b5, b6) | base.F64_lt(b5, b6) ^ 1
y:
	b7 = base.F64_convert_i32_u(ay)
aI:
	if base.F64_ne(b7, float64(0)) != 0 {
		goto F
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(u)
	if base.F64_gt(c, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto z
	}
	Q = base.I32_trunc_sat_f64_u(c)
aK:
	if 2147483646 < uint32(Q) {
		goto A
	}
	if base.F64_ne(c, base.F64_convert_i32_u(Q)) != 0 {
		goto A
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	Fn10112(m, u, Q, b+64)
	a = m.M
	goto b
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aL
	}
	bZ = 0
aM:
	P = bZ
	goto R
aL:
	bZ = -1
	goto aM
n:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cV
	Fn9292(m, b+608, b+224, b+208, b+192)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
x:
	et = *(*float64)(unsafe.Add(a, uint32(b)+672))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(et))+4)))
	b7 = base.F64_convert_i32_u(ee & 1)
	goto aI
aG:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
	Fn9295(m, b+672, b+128)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ed != 7 {
		goto aJ
	}
	goto x
aH:
	if base.B2i32(aP == 0) != 0 {
		ay = 1
		goto y
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	eb = Fn10003(m, b+144)
	a = m.M
	ay = base.B2i32(eb == 0)
	goto y
z:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aN
	}
	b1 = 0
aO:
	Q = b1
	goto aK
aN:
	b1 = -1
	goto aO
A:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	Fn9292(m, b+608, b+112, b+96, b+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
s:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aP
	}
	b3 = 0
aQ:
	R = b3
	goto ak
aP:
	b3 = -1
	goto aQ
t:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	Fn9292(m, b+608, b+288, b+272, b+256)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
	goto b
}
