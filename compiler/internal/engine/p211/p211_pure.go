package p211

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p210"
	"unsafe"
)

func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aL, b, aM, aN, L, w, d, aO, N, aP, aQ, e, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0 int32
	var h, O, P, q, Q, R, x, S, T, r, a1, a2, y, a3, U, a4 int64
	var a5, a6, a7, a8, V, a9, W, ba, bb, s, X, Y, Z, aa, bc, z int64
	var f, ab, ac, ad, bd, A, ae, af, ag, be, B, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, t, ah, ai, aj, ak, bo, C, al, am, an, bp, D int64
	var ao, ap, aq, bq, E, br, bs, bt, bu, bv, bw, bx, by, bz, u, ar int64
	var as, at, au, bA, F, av, aw, ax, bB, G, ay, az, aA, bC, H, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, v, aB, aC, aD, aE, bM, I, aF int64
	var aG, aH, bN, J, aI, aJ, aK, bO, K, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0 int64
	var b1, g, i, j, b2, b3, b4, b5, b6, k, c, b7, l, n, b8, o float64
	var b9, p float64
	aL = m.G0
	b = aL - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aM-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(O) != 0 {
		q = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(Q) != 0 {
		x = Q
		goto B
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	x = R
B:
	S = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(S) == 0 {
		goto C
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l7)))
	r = S
	g = b1
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = w + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(y)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681537442384183296
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b3
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	if N != 0 {
		goto E
	}
	aP = Fn10115(m, 179904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aP)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn9394(m, b+624, b+320, 2166000, b+304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
F:
	e = w + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10157(m, b+624, b+288, 98968, 2768280)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b5
	W = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn10157(m, b+624, b+272, 111736, 2768352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto G
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto H
	}
	aa = Z
I:
	z = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ab = f + -1
	if 3 < uint64(ab) {
		goto c
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto J
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto K
	}
	ad = ac
L:
	A = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ae = q + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto M
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto N
	}
	ag = af
O:
	B = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn10157(m, b+624, b+208, 145296, 2768424)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aj) {
		goto Q
	}
	ak = aj
R:
	C = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	al = f + -1
	if 3 < uint64(al) {
		goto f
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto S
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto T
	}
	an = am
U:
	D = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674209392
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = x + -1
	if 3 < uint64(ao) {
		goto g
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto W
	}
	aq = ap
X:
	E = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn10157(m, b+624, b+144, 127048, 2768496)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	as = ar + -1
	if 3 < uint64(as) {
		goto h
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Y
	}
	at = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(at) {
		goto Z
	}
	au = at
aa:
	F = au
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	av = f + -1
	if 3 < uint64(av) {
		goto i
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ab
	}
	aw = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aw) {
		goto ac
	}
	ax = aw
ad:
	G = ax
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	ay = y + -1
	if 3 < uint64(ay) {
		goto j
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ae
	}
	az = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(az) {
		goto af
	}
	aA = az
ag:
	H = aA
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b9
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	Fn10157(m, b+624, b+80, 136208, 2768568)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto k
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ah
	}
	aD = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aD) {
		goto ai
	}
	aE = aD
aj:
	I = aE
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aF = f + -1
	if 3 < uint64(aF) {
		goto l
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ak
	}
	aG = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aG) {
		goto al
	}
	aH = aG
am:
	J = aH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aI = r + -1
	if 3 < uint64(aI) {
		goto m
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto an
	}
	aJ = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aJ) {
		goto ao
	}
	aK = aJ
ap:
	K = aK
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto aq
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn10004(m, l0, b+16, b)
	a = m.M
ar:
	m.G0 = b + 2768
	return
a:
	return
C:
	T = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	r = T
	g = float64(0)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto F
b:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
as:
	bc = Fn9997(m, k)
	a = m.M
	z = bc
	goto o
H:
	aa = 9221120237041090560
	goto I
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
at:
	bd = Fn9997(m, c)
	a = m.M
	A = bd
	goto p
K:
	ad = 9221120237041090560
	goto L
d:
	B = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
M:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
au:
	be = Fn9997(m, j)
	a = m.M
	B = be
	goto q
N:
	ag = 9221120237041090560
	goto O
e:
	C = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
av:
	bo = Fn9997(m, l)
	a = m.M
	C = bo
	goto r
Q:
	ak = 9221120237041090560
	goto R
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aw:
	bp = Fn9997(m, c)
	a = m.M
	D = bp
	goto s
T:
	an = 9221120237041090560
	goto U
g:
	E = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
V:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	bq = Fn9997(m, n)
	a = m.M
	E = bq
	goto t
W:
	aq = 9221120237041090560
	goto X
h:
	F = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
Y:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ay:
	bA = Fn9997(m, o)
	a = m.M
	F = bA
	goto u
Z:
	au = 9221120237041090560
	goto aa
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ab:
	if base.F64_ge(c, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
az:
	bB = Fn9997(m, c)
	a = m.M
	G = bB
	goto v
ac:
	ax = 9221120237041090560
	goto ad
j:
	H = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ae:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
aA:
	bC = Fn9997(m, i)
	a = m.M
	H = bC
	goto w
af:
	aA = 9221120237041090560
	goto ag
k:
	I = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ah:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aB:
	bM = Fn9997(m, p)
	a = m.M
	I = bM
	goto x
ai:
	aE = 9221120237041090560
	goto aj
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
ak:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aC:
	bN = Fn9997(m, c)
	a = m.M
	J = bN
	goto y
al:
	aH = 9221120237041090560
	goto am
m:
	K = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
an:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aD:
	bO = Fn9997(m, g)
	a = m.M
	K = bO
	goto z
ao:
	aK = 9221120237041090560
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto ar
}
func Fn2169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aS, b, aT, aU, aV, aW, L, c, g, aX, h, x, aY, N, O, P int32
	var aZ, a0, Q, i, a1, j, y, a2, R, S, T, a3, a4, U, k, a5 int32
	var l, z, a6, V, W, X, a7, a8, a9, Y, n, ba, o, A, bb, Z int32
	var aa, ab, bc, bd, ac, e, p, be, q, B, bf, ad, ae, af, bg, bh int32
	var ag, r, bi, s, C, bj, ah, ai, aj, bk, bl, d, bm, bn, bo, bp int32
	var ak, t, bq, u, D, br, al, am, an, bs, bt, ao, v, bu, w, E int32
	var bv, ap, aq, ar, bw, bx, by, bz int32
	var f, bA, bB, as, bC, bD, bE, bF, bG, bH, bI, bJ, F, G, at, au int64
	var bK, bL, bM, bN, bO, bP, av, aw, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, H, I int64
	var ax, ay, cc, cd, ce, cf, cg, ch, az, aA, aB, aC, ci, cj, ck, cl int64
	var cm, cn, co, cp, J, K, aD, aE, cq, cr, cs, ct, aF, cu, cv, cw int64
	var aG, cx, cy, cz, cA, cB, cC, aH, aI, cD, cE, cF, cG, cH, cI, aJ int64
	var aK, cJ, cK, aL, aM, cL, cM, cN, cO, cP, cQ, cR, cS, aN int64
	var aO, aP, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aQ float64
	var aR, c6, c7, c8, c9 float64
	aS = m.G0
	b = aS - 2848
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aT-(b+800)) < 131073 {
		goto c
	}
	Fn8678(m, b+800)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bB
	Fn10157(m, b+784, b+592, 97168, 3826392)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(as+-1) {
		goto o
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) == 1 {
		goto d
	}
e:
	ac = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ce == 7 {
		goto p
	}
	p = ac
q:
	if p == 0 {
		q = ac
		goto r
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(e+p)+6)))
	q = be
r:
	if q == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+q<<2&28)+uint32(_consts[3])))
	if int32(uint32(B)>>16) != q {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+p)+12))
	ad = e + bf
	ae = B & 65535
	af = ae << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(ad+ae+af&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cf
	c2 = *(*float64)(unsafe.Add(a, uint32(ad+af+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = c2
s:
	az = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aA
	aB = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	Fn9870(m, b+768, b+288, b+272, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cl
	ag = 0
	c3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto t
	}
	r = ag
u:
	if r == 0 {
		s = ag
		goto v
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = bi
v:
	if s == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[4])))
	if int32(uint32(C)>>16) != s {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	ah = e + bj
	ai = C & 65535
	aj = ai << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(ah+ai+aj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cn
	c4 = *(*float64)(unsafe.Add(a, uint32(ah+aj+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c4
w:
	J = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	aD = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aD
	Fn9870(m, b+688, b+224, b+208, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = e
x:
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	Fn10157(m, b+688, b+176, 127032, 3826968)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	cu = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cu
	if base.I32_wrap_i64(aF) != 72 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bn = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(c5))))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bn)
z:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(aG+-1) {
		goto A
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto h
	}
b:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bz == 0 {
		goto B
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cS
C:
	m.G0 = b + 2848
	return
a:
	return
d:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bF
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto D
	}
	g = L
E:
	if g == 0 {
		h = L
		goto F
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aX
F:
	if h == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[5])))
	if int32(uint32(x)>>16) != h {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	N = c + aY
	O = x & 65535
	P = O << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	cU = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cU
G:
	F = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	at = 4683232339558400000
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = G
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = at
	Fn9870(m, b+688, b+544, b+528, b+512)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bM == 7 {
		goto H
	}
	i = Q
I:
	if i == 0 {
		j = Q
		goto J
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a1
J:
	if j == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[6])))
	if int32(uint32(y)>>16) != j {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	R = c + a2
	S = y & 65535
	T = S << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bN
	cW = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cW
K:
	av = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = av
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	Fn9881(m, b+688, b+480, b+464)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	U = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bS == 7 {
		goto L
	}
	k = U
M:
	if k == 0 {
		l = U
		goto N
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a5
N:
	if l == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[7])))
	if int32(uint32(z)>>16) != l {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	V = c + a6
	W = z & 65535
	X = W << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	cY = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cY
O:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	Fn10157(m, b+720, b+432, 97168, 3826680)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b2
	Fn9870(m, b+688, b+416, b+400, b+384)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	Y = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b8 == 7 {
		goto P
	}
	n = Y
Q:
	if n == 0 {
		o = Y
		goto R
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ba
R:
	if o == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[8])))
	if int32(uint32(A)>>16) != o {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	Z = c + bb
	aa = A & 65535
	ab = aa << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b9
	c0 = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c0
S:
	H = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	ax = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = I
	cc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	Fn9870(m, b+688, b+352, b+336, b+320)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = c
	goto x
o:
	if as == 0 {
		goto e
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	aW = Fn10003(m, b+576)
	a = m.M
	if aW == 0 {
		goto e
	}
	goto d
D:
	g = base.I32_trunc_sat_f64_u(cT)
	goto E
i:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bJ
	Fn9162(m, b+688, b+560, 444072, 3826464)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto G
H:
	i = base.I32_trunc_sat_f64_u(cV)
	goto I
j:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	Fn9162(m, b+688, b+496, 444040, 3826536)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto K
L:
	k = base.I32_trunc_sat_f64_u(cX)
	goto M
k:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bV
	Fn9162(m, b+688, b+448, 443768, 3826608)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto O
P:
	n = base.I32_trunc_sat_f64_u(cZ)
	goto Q
l:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cb
	Fn9162(m, b+688, b+368, 444056, 3826752)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto S
p:
	p = base.I32_trunc_sat_f64_u(c1)
	goto q
f:
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	Fn9162(m, b+768, b+304, 444072, 3826824)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto s
t:
	r = base.I32_trunc_sat_f64_u(c3)
	goto u
g:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	Fn9162(m, b+688, b+240, 444056, 3826896)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto w
y:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	Fn9872(m, b+768, b+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto z
h:
	ak = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cz == 7 {
		goto T
	}
	t = ak
U:
	if t == 0 {
		u = ak
		goto V
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d+t)+6)))
	u = bq
V:
	if u == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+u<<2&28)+uint32(_consts[9])))
	if int32(uint32(D)>>16) != u {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+t)+12))
	al = d + br
	am = D & 65535
	an = am << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(al+am+an&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cA
	c7 = *(*float64)(unsafe.Add(a, uint32(al+an+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c7
W:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	Fn9881(m, b+688, b+112, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ao = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cF == 7 {
		goto X
	}
	v = ao
Y:
	if v == 0 {
		w = ao
		goto Z
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = bu
Z:
	if w == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != w {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	ap = d + bv
	aq = E & 65535
	ar = aq << 3
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	c9 = *(*float64)(unsafe.Add(a, uint32(ap+ar+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = c9
aa:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	Fn10157(m, b+704, b+64, 127032, 3827184)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aL
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aM
	cL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cN
	Fn9876(m, b+688, b+48, b+32, b+16, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
A:
	if aG == 0 {
		goto b
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	bp = Fn10003(m, b+144)
	a = m.M
	if bp == 0 {
		goto b
	}
	goto h
T:
	t = base.I32_trunc_sat_f64_u(c6)
	goto U
m:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	Fn9162(m, b+688, b+128, 444216, 3827040)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto W
X:
	v = base.I32_trunc_sat_f64_u(c8)
	goto Y
n:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn9162(m, b+688, b+80, 444672, 3827112)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto aa
B:
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	goto C
}
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aA, b, aB, aC, C, d, e, aD, f, r, aE, D, E, F, aF, aG int32
	var G, g, aH, h, s, aI, H, I, J, aJ, aK, aL, K, i, aM, j int32
	var t, aN, L, N, O, aO, aP, P, aQ, aR, aS, Q, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, R, k, a4, l, u, a5, S, T, U int32
	var a6, a7, a8, a9, ba, v, V, bb, bc, W, n, bd, o, w, be, X int32
	var Y, Z, bf, bg, bh int32
	var c, bi, bj, bk, bl, aa, ab, bm, bn, bo, bp, bq, br, bs, bt, ac int64
	var ad, ae, af, bu, bv, ag, bw, bx, by, bz, bA, bB, bC, bD, x, y int64
	var ah, ai, bE, bF, z, bG, bH, aj, ak, bI, bJ, bK, bL, p, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, al, bU, bV, am, an, bW, bX, bY, bZ, b0 int64
	var b1, ao, ap, aq, ar, b2, b3, b4, b5, q, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, A, B, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, as, at, au, av, cA, cB int64
	var cC, cD int64
	var cE, cF, cG, cH, aw, ax, cI, cJ, cK, ay, az, cL, cM, cN, cO float64
	aA = m.G0
	b = aA - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1056) {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aB-(b+1056)) < 131073 {
		goto c
	}
	Fn8678(m, b+1056)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	c = 0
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
	C = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto p
	}
	e = C
q:
	if e == 0 {
		f = C
		goto r
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = aD
r:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[11])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	D = d + aE
	E = r & 65535
	F = E << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bj
	cF = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cF
s:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bp
	Fn9870(m, b+848, b+704, b+688, b+672)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	G = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bq == 7 {
		goto t
	}
	g = G
u:
	if g == 0 {
		h = G
		goto v
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aH
v:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(s)>>16) != h {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	H = d + aI
	I = s & 65535
	J = I << 3
	br = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = br
	cH = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cH
w:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ae
	af = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ac
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	Fn9870(m, b+832, b+640, b+624, b+608)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if 1 < uint64(ag+-1) {
		goto x
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto f
	}
g:
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cr
	v = 0
	V = Fn10106(m, v, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+V))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(V)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if bb == v {
		goto y
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	Fn9166(m, b+992, b+96, 124488, b+80, 3336432, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
z:
	W = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cw == 7 {
		goto A
	}
	n = W
B:
	if n == 0 {
		o = W
		goto C
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = bd
C:
	if o == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[13])))
	if int32(uint32(w)>>16) != o {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	X = d + be
	Y = w & 65535
	Z = Y << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cx
	cO = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cO
i:
	as = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = au
	av = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = av
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		m.G0 = b + 3104
		return
	}
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(cE)
	goto q
d:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bl
	Fn9162(m, b+848, b+720, 281264, 3336000)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto s
t:
	g = base.I32_trunc_sat_f64_u(cG)
	goto u
e:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	Fn9162(m, b+848, b+656, 264544, 3336072)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto w
y:
	Fn10017(m, 42, 96824)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bz
	K = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto D
	}
	i = K
E:
	if i == 0 {
		j = K
		goto F
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aM
F:
	if j == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[14])))
	if int32(uint32(t)>>16) != j {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	L = d + aN
	N = t & 65535
	O = N << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	cJ = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cJ
G:
	x = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = x
	ah = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	Fn9870(m, b+976, b+560, b+544, b+528)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if z == 0 {
		goto k
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+976))
	P = base.I32_trunc_sat_f64_u(cK)
	if z != 7 {
		goto H
	}
	if P == 0 {
		goto k
	}
H:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	aS = Fn10113(m, aR+1996, aQ)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(aS)
	Q = base.I32_wrap_i64(z)
	if Q == 81 {
		goto I
	}
	if Q != 72 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+P)+12))
	if aT == 0 {
		goto K
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	Fn10157(m, b+912, b+368, 129848, 3336216)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aj
	bI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bL
	Fn9870(m, b+928, b+352, b+336, b+320)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
L:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bR
l:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cd
	R = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ce == 7 {
		goto M
	}
	k = R
N:
	if k == 0 {
		l = R
		goto O
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = a4
O:
	if l == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[16])))
	if int32(uint32(u)>>16) != l {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	S = d + a5
	T = u & 65535
	U = T << 3
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	cM = *(*float64)(unsafe.Add(a, uint32(S+U+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cM
P:
	A = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn9870(m, b+848, b+176, b+160, b+144)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto Q
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	Fn9166(m, b+1024, b+128, 124488, b+112, 3336360, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto z
x:
	if ag == 0 {
		goto g
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	aL = Fn10003(m, b+592)
	a = m.M
	if aL == 0 {
		goto g
	}
	goto f
D:
	i = base.I32_trunc_sat_f64_u(cI)
	goto E
j:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	Fn9162(m, b+848, b+576, 291952, 3336144)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto G
n:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cb
	goto l
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = q
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	Fn9052(m, b+896, b+416, b+400, b+384)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto n
k:
	Fn10017(m, 42, 97192)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	Fn10157(m, b+880, b+256, 129848, 6203904)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b5
	Fn9870(m, b+944, b+240, b+224, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto l
I:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	Fn8778(m, b+768, b+512)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(al+-1) {
		goto R
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+768))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto o
	}
	goto b
K:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = p
	bM = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	Fn8724(m, b+928, b+304, b+288, b+272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
o:
	am = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	Fn10157(m, b+864, b+480, 129848, 6203832)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b1
	Fn9870(m, b+896, b+464, b+448, b+432)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto n
R:
	if al == 0 {
		goto b
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bV
	aX = Fn10003(m, b+496)
	a = m.M
	if aX == 0 {
		goto b
	}
	goto o
M:
	k = base.I32_trunc_sat_f64_u(cL)
	goto N
m:
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ch
	Fn9162(m, b+848, b+192, 269504, 3336288)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto P
Q:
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
	n = base.I32_trunc_sat_f64_u(cN)
	goto B
h:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	Fn9162(m, b+848, b+64, 245008, 3336504)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aA, b, aB, aC, E, c, e, aD, f, s, aE, F, G, H, aF, aG int32
	var aH, aI, I, g, aJ, h, t, aK, J, K, L, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, N, i, aV, j, u, aW, O, P, Q, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, R, k, a5, l, v, a6, S, T, U, a7 int32
	var a8, a9, ba, V, n, bb, o, w, bc, W, X, Y, bd, be, Z, p int32
	var bf, q, x, bg, aa, ab, ac, bh, bi, bj, bk int32
	var d, bl, bm, bn, bo, bp, bq, br, bs, ad, ae, r, af, ag, bt, bu int64
	var bv, bw, bx, by, bz, bA, bB, bC, y, z, bD, bE, bF, bG, ah, ai int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, aj, ak, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, al, am, bX, bY, an, bZ, b0, b1, b2, b3, b4, b5, b6, ao int64
	var ap, b7, b8, b9, ca, cb, cc, cd, ce, aq, ar, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, A, B, as, at, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, cB, cC, au, av, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, C, D, aw, ax, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, ay, az, cT, cU, cV, cW, cX, cY, cZ, c0 float64
	aA = m.G0
	b = aA - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aB-(b+976)) < 131073 {
		goto b
	}
	Fn8678(m, b+976)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bp == 7 {
		goto l
	}
	e = E
m:
	if e == 0 {
		f = E
		goto n
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aD
n:
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[17])))
	if int32(uint32(s)>>16) != f {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	F = c + aE
	G = s & 65535
	H = G << 3
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bq
	cQ = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cQ
o:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ae
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	ag = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bt
	Fn9876(m, b+896, b+656, b+640, b+624, b+608)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aH == 0 {
		goto p
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	Fn9166(m, b+880, b+592, 111736, b+576, 3136704, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	I = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz == 7 {
		goto q
	}
	g = I
r:
	if g == 0 {
		h = I
		goto s
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aJ
s:
	if h == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(t)>>16) != h {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	J = c + aK
	K = t & 65535
	L = K << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	cS = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cS
t:
	y = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	Fn10157(m, b+928, b+544, 261760, 3136848)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bG
	Fn10157(m, b+816, b+528, 111736, 3136920)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	Fn10157(m, b+816, b+512, 368, 3136992)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bK
	Fn10157(m, b+864, b+496, 111736, 3137064)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	Fn10157(m, b+848, b+480, 128032, 3137136)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	Fn10157(m, b+832, b+464, 128016, 3137208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	ak = 4665734161758158848
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	Fn9933(m, b+816, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	am = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = am
	Fn9906(m, b+752, b+368, b+352)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(an+-1) {
		goto u
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+752))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto e
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 == 0 {
		goto v
	}
	aq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ar
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aq
	Fn9166(m, b+960, b+240, 127936, b+224, 3137424, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
w:
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ck
	R = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l1)))
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cl == 7 {
		goto x
	}
	k = R
y:
	if k == 0 {
		l = R
		goto z
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a5
z:
	if l == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[19])))
	if int32(uint32(v)>>16) != l {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	S = c + a6
	T = v & 65535
	U = T << 3
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cm
	cW = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cW
A:
	A = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = A
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	at = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	Fn9870(m, b+816, b+192, b+176, b+160)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cs
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if a9 == 0 {
		goto B
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	Fn9166(m, b+816, b+144, 131176, b+128, 3137568, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cy
	V = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l1)))
	cz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cz == 7 {
		goto C
	}
	n = V
D:
	if n == 0 {
		o = V
		goto E
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bb
E:
	if o == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[20])))
	if int32(uint32(w)>>16) != o {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	W = c + bc
	X = w & 65535
	Y = X << 3
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cA
	cY = *(*float64)(unsafe.Add(a, uint32(W+Y+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cY
F:
	au = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	Fn9881(m, b+816, b+96, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	Z = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cH == 7 {
		goto G
	}
	p = Z
H:
	if p == 0 {
		q = Z
		goto I
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bf
I:
	if q == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[21])))
	if int32(uint32(x)>>16) != q {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aa = c + bg
	ab = x & 65535
	ac = ab << 3
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	c0 = *(*float64)(unsafe.Add(a, uint32(aa+ac+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = c0
j:
	C = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = D
	aw = 4681626502826033152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		m.G0 = b + 3024
		return
	}
a:
	return
l:
	e = base.I32_trunc_sat_f64_u(cP)
	goto m
c:
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bs
	Fn9162(m, b+816, b+672, 277784, 3136632)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto o
B:
	Fn10017(m, 42, 96824)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn10017(m, 42, 96824)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g = base.I32_trunc_sat_f64_u(cR)
	goto r
d:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	Fn9162(m, b+816, b+560, 268120, 3136776)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto t
e:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b2
	N = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 7 {
		goto K
	}
	i = N
L:
	if i == 0 {
		j = N
		goto M
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aV
M:
	if j == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[22])))
	if int32(uint32(u)>>16) != j {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	O = c + aW
	P = u & 65535
	Q = P << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b4
	cU = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cU
N:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	Fn9881(m, b+816, b+304, b+288)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ca
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aZ == 0 {
		goto J
	}
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ce
	Fn9166(m, b+912, b+272, 127936, b+256, 3137352, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
u:
	if an == 0 {
		goto f
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	aU = Fn10003(m, b+336)
	a = m.M
	if aU == 0 {
		goto f
	}
	goto e
K:
	i = base.I32_trunc_sat_f64_u(cT)
	goto L
k:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	Fn9162(m, b+816, b+320, 277256, 3137280)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto N
x:
	k = base.I32_trunc_sat_f64_u(cV)
	goto y
g:
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	Fn9162(m, b+816, b+208, 277016, 3137496)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto A
C:
	n = base.I32_trunc_sat_f64_u(cX)
	goto D
h:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	Fn9162(m, b+816, b+112, 268064, 3137640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto F
G:
	p = base.I32_trunc_sat_f64_u(cZ)
	goto H
i:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	Fn9162(m, b+816, b+64, 245008, 3137712)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn4346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, h, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, i, j, at, au, k, l int32
	var d, av, e, f, n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, g int32
	var aG, aH, aI, aJ int32
	var c, o, aK, aL, aM, aN, aO, p, aP, aQ, aR, aS, aT, aU, q, aV int64
	var aW, aX, aY, aZ, r, s, a0, a1, t, a2, a3, a4, a5, a6, u, v int64
	var a7, a8, w, a9, ba, bb, bc, bd, x, y, be, bf, z, bg, bh, bi int64
	var bj, bk, A, B, bl, bm, bn, bo, bp, bq, br, bs, C, bt, bu, bv int64
	var bw, bx, D, E, by, bz, F, bA, bB, bC, bD, bE, G, bF, bG, bH int64
	var bI, bJ, bK, bL, H, bM, bN, bO, I, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, J, cl, cm, cn, K, co, cp int64
	var L, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, N, cA, cB, cC, cD, cE, cF, cG, O, P, Q, R, S, cH, T float64
	var U, cI float64
	V = m.G0
	b = V - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(W-(b+1088)) < 131073 {
		goto d
	}
	Fn8678(m, b+1088)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4631952216750555136
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = o
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aK != o {
		goto s
	}
	cz = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cz, float64(48)) != 0 {
		goto e
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4633359591634108416
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = q
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aV != q {
		goto u
	}
	cA = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cA, float64(58)) != 0 {
		goto f
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4634274385308418048
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = t
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a2 != t {
		goto w
	}
	cB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cB, float64(65)) != 0 {
		goto g
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4636033603912859648
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = w
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a9 != w {
		goto y
	}
	cC = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cC, float64(90)) != 0 {
		goto h
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4636526185122103296
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = z
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bg != z {
		goto A
	}
	cD = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_lt(cD, float64(97)) != 0 {
		goto i
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4638285403726544896
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = C
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bt != C {
		goto C
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cE, float64(122)) != 0 {
		goto j
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4679239875398991872
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = F
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bA != F {
		goto E
	}
	cF = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_le(cF, float64(65535)) != 0 {
		goto k
	}
F:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	g = aF + l1
	cH = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cH
	J = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = J
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cl
	Fn4344(m, b+1040, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(K+-1) {
		goto G
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) != 1 {
		goto c
	}
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto H
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	Fn10004(m, l0, b+176, b+160)
	a = m.M
b:
	m.G0 = b + 3152
	return
a:
	return
e:
	N = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if p != 1 {
		goto I
	}
	h = base.F64_eq(N, float64(36))
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(h)
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto J
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
s:
	aL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aO
	Y = Fn10149(m, b+832, b+816)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto t
	}
	goto e
I:
	if base.I32_wrap_i64(p) != 1 {
		h = 0
		goto m
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(N) == 36)
	goto m
J:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	goto b
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		goto K
	}
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	Fn10004(m, l0, b+48, b+32)
	a = m.M
	goto b
u:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	ab = Fn10149(m, b+800, b+784)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto v
	}
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto L
	}
	u = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = u
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
w:
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	ae = Fn10149(m, b+768, b+752)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto x
	}
	goto g
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto M
	}
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	Fn10004(m, l0, b+704, b+688)
	a = m.M
	goto b
y:
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bd
	ah = Fn10149(m, b+736, b+720)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto z
	}
	goto h
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = A
	B = 4636385447633747968
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	bl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	am = Fn10154(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_s(am)
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto N
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	Fn10004(m, l0, b+112, b+96)
	a = m.M
	goto b
A:
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bk
	ak = Fn10149(m, b+672, b+656)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto B
	}
	goto i
N:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto O
	}
	D = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	E = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	Fn10004(m, l0, b+608, b+592)
	a = m.M
	goto b
C:
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bx
	ao = Fn10149(m, b+640, b+624)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if 0 < ao {
		goto D
	}
	goto j
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4640185359819341824
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = G
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if bF != G {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	cG = *(*float64)(unsafe.Add(a, uint32(l4)))
	i = base.F64_ge(cG, float64(170))
	if i != 0 {
		goto Q
	}
	O = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = O
	if i != 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto S
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ci
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto b
E:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bE
	ar = Fn10149(m, b+576, b+560)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto F
	}
	goto k
n:
	au = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	Q = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(d)
	if d == au {
		goto p
	}
	if d != 7 {
		goto T
	}
	if base.I32_trunc_sat_f64_u(Q) == 0 {
		goto p
	}
T:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	e = Fn10049(m, av, 72)
	a = m.M
	f = k + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	Fn10109(m, e, n, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(e)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	bM = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	Fn9495(m, b+1024, b+496)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 9 {
		goto U
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	Fn8778(m, b+848, b+416)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(I+-1) {
		goto V
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+848))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto q
	}
r:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ca
	Fn8800(m, b+992, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
W:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cc
X:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	goto o
P:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	j = Fn10149(m, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	if uint32(j) < 2 {
		goto Y
	}
	P = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = P
	if 1 < uint32(j) {
		goto o
	}
	goto n
Q:
	O = float64(1)
	goto R
Y:
	P = float64(1)
	goto Z
p:
	Fn10017(m, 42, 97192)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	Fn10157(m, b+960, b+480, 97168, 6254592)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	Fn9870(m, b+1008, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto X
q:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	Fn10157(m, b+976, b+384, 97168, 4479792)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	Fn9870(m, b+992, b+368, b+352, b+336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto W
V:
	if I == 0 {
		goto r
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	ax = Fn10003(m, b+400)
	a = m.M
	if ax == 0 {
		goto r
	}
	goto q
S:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto b
c:
	L = int64(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	cI = *(*float64)(unsafe.Add(a, uint32(g)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cI
	cq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	Fn4344(m, b+1040, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto l
G:
	if K == 0 {
		goto c
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cp
	aH = Fn10003(m, b+224)
	a = m.M
	if aH != 0 {
		goto l
	}
	goto c
H:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto b
}
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aL, b, aM, aN, L, w, d, aO, N, aP, aQ, e, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0 int32
	var h, O, P, q, Q, R, x, S, T, r, a1, a2, y, a3, U, a4 int64
	var a5, a6, a7, a8, V, a9, W, ba, bb, s, X, Y, Z, aa, bc, z int64
	var f, ab, ac, ad, bd, A, ae, af, ag, be, B, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, t, ah, ai, aj, ak, bo, C, al, am, an, bp, D int64
	var ao, ap, aq, bq, E, br, bs, bt, bu, bv, bw, bx, by, bz, u, ar int64
	var as, at, au, bA, F, av, aw, ax, bB, G, ay, az, aA, bC, H, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, v, aB, aC, aD, aE, bM, I, aF int64
	var aG, aH, bN, J, aI, aJ, aK, bO, K, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0 int64
	var b1, g, i, j, b2, b3, b4, b5, b6, k, c, b7, l, n, b8, o float64
	var b9, p float64
	aL = m.G0
	b = aL - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aM-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(O) != 0 {
		q = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(Q) != 0 {
		x = Q
		goto B
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	x = R
B:
	S = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(S) == 0 {
		goto C
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l7)))
	r = S
	g = b1
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = w + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(y)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681539091651624960
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b3
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	if N != 0 {
		goto E
	}
	aP = Fn10115(m, 179824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aP)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn9394(m, b+624, b+320, 2165928, b+304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
F:
	e = w + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10157(m, b+624, b+288, 98992, 2767848)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b5
	W = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn10157(m, b+624, b+272, 111736, 2767920)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto G
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto H
	}
	aa = Z
I:
	z = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ab = f + -1
	if 3 < uint64(ab) {
		goto c
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto J
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto K
	}
	ad = ac
L:
	A = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ae = q + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto M
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto N
	}
	ag = af
O:
	B = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn10157(m, b+624, b+208, 145296, 2767992)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aj) {
		goto Q
	}
	ak = aj
R:
	C = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	al = f + -1
	if 3 < uint64(al) {
		goto f
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto S
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto T
	}
	an = am
U:
	D = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674209392
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = x + -1
	if 3 < uint64(ao) {
		goto g
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto W
	}
	aq = ap
X:
	E = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn10157(m, b+624, b+144, 127048, 2768064)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	as = ar + -1
	if 3 < uint64(as) {
		goto h
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Y
	}
	at = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(at) {
		goto Z
	}
	au = at
aa:
	F = au
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	av = f + -1
	if 3 < uint64(av) {
		goto i
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ab
	}
	aw = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aw) {
		goto ac
	}
	ax = aw
ad:
	G = ax
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	ay = y + -1
	if 3 < uint64(ay) {
		goto j
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ae
	}
	az = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(az) {
		goto af
	}
	aA = az
ag:
	H = aA
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b9
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	Fn10157(m, b+624, b+80, 136208, 2768136)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto k
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ah
	}
	aD = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aD) {
		goto ai
	}
	aE = aD
aj:
	I = aE
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aF = f + -1
	if 3 < uint64(aF) {
		goto l
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ak
	}
	aG = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aG) {
		goto al
	}
	aH = aG
am:
	J = aH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674218480
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aI = r + -1
	if 3 < uint64(aI) {
		goto m
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto an
	}
	aJ = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aJ) {
		goto ao
	}
	aK = aJ
ap:
	K = aK
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto aq
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn10004(m, l0, b+16, b)
	a = m.M
ar:
	m.G0 = b + 2768
	return
a:
	return
C:
	T = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	r = T
	g = float64(0)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto F
b:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
as:
	bc = Fn9997(m, k)
	a = m.M
	z = bc
	goto o
H:
	aa = 9221120237041090560
	goto I
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
at:
	bd = Fn9997(m, c)
	a = m.M
	A = bd
	goto p
K:
	ad = 9221120237041090560
	goto L
d:
	B = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
M:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
au:
	be = Fn9997(m, j)
	a = m.M
	B = be
	goto q
N:
	ag = 9221120237041090560
	goto O
e:
	C = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
av:
	bo = Fn9997(m, l)
	a = m.M
	C = bo
	goto r
Q:
	ak = 9221120237041090560
	goto R
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aw:
	bp = Fn9997(m, c)
	a = m.M
	D = bp
	goto s
T:
	an = 9221120237041090560
	goto U
g:
	E = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
V:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	bq = Fn9997(m, n)
	a = m.M
	E = bq
	goto t
W:
	aq = 9221120237041090560
	goto X
h:
	F = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
Y:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ay:
	bA = Fn9997(m, o)
	a = m.M
	F = bA
	goto u
Z:
	au = 9221120237041090560
	goto aa
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ab:
	if base.F64_ge(c, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
az:
	bB = Fn9997(m, c)
	a = m.M
	G = bB
	goto v
ac:
	ax = 9221120237041090560
	goto ad
j:
	H = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ae:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
aA:
	bC = Fn9997(m, i)
	a = m.M
	H = bC
	goto w
af:
	aA = 9221120237041090560
	goto ag
k:
	I = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ah:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aB:
	bM = Fn9997(m, p)
	a = m.M
	I = bM
	goto x
ai:
	aE = 9221120237041090560
	goto aj
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
ak:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aC:
	bN = Fn9997(m, c)
	a = m.M
	J = bN
	goto y
al:
	aH = 9221120237041090560
	goto am
m:
	K = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
an:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aD:
	bO = Fn9997(m, g)
	a = m.M
	K = bO
	goto z
ao:
	aK = 9221120237041090560
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto ar
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aW, b, aX, aY, I, c, h, aZ, i, y, a0, J, K, L, a1, N int32
	var a2, a3, a4, a5, a6, O, j, a7, k, z, a8, P, Q, R, a9, ba int32
	var bb, bc, S, l, bd, n, A, be, T, U, V, bf, bg, W, o, bh int32
	var p, B, bi, X, Y, Z, bj, bk, bl, bm, aa, f, bn, q, C, bo int32
	var ab, ac, ad, ae, bp, bq, br, af, r, bs, s, D, bt, ag, ah, ai int32
	var bu, bv, aj, t, bw, u, E, bx, ak, al, am, by, bz, bA, bB int32
	var v, bC, bD, bE, bF, bG, bH, bI, F, an, ao, bJ, bK, bL, bM, bN int64
	var bO, bP, ap, bQ, bR, bS, bT, aq, ar, as, at, bU, bV, bW, bX, bY int64
	var bZ, e, w, au, av, b0, b1, b2, b3, b4, aw, ax, b5, b6, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, ay, az, aA, aB, aC, ch, G, aD int64
	var aE, aF, aG, ci, H, aH, cj, ck, cl, cm, cn, co, cp, aI, cq, cr int64
	var cs, ct, aJ, aK, cu, cv, aL, cw, cx, cy, cz, cA, cB, aM, aN, cC int64
	var cD, cE, cF, cG, cH, aO, aP, cI, cJ, cK, cL, cM, cN, aQ int64
	var cO, cP, cQ, aR, aS, cR, cS, d, x, aT, cT, cU, cV, cW, g, cX float64
	var cY, aU, aV, cZ, c0, c1, c2 float64
	aW = m.G0
	b = aW - 2848
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aX-(b+784)) < 131073 {
		goto e
	}
	Fn8678(m, b+784)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = v
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bD
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = *(*float64)(unsafe.Add(a, uint32(l3)))
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bE == 7 {
		goto s
	}
	h = I
t:
	if h == 0 {
		i = I
		goto u
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aZ
u:
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[25])))
	if int32(uint32(y)>>16) != i {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	J = c + a0
	K = y & 65535
	L = K << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	N = J + L + y&65528 + 8
	F = bF
v:
	cP = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	an = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn9870(m, b+2832, b+528, b+512, b+496)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	Fn10157(m, b+768, b+480, 127048, 3955920)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if a4 != 72 {
		goto w
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))))
	aS = base.F64_convert_i32_u(a5)
x:
	if base.F64_eq(aS, float64(0)) != 0 {
		goto g
	}
h:
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bZ
	Fn4694(m, b+2832, b+448, b+432)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if base.B2i32(e == 0) == 0 {
		goto y
	}
	x = float64(1)
z:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = x
	aT = float64(0)
	if base.F64_gt(x, aT)|base.F64_lt(x, aT) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	au = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	Fn9870(m, b+2832, b+416, b+400, b+384)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
A:
	S = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l3)))
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b1 == 7 {
		goto B
	}
	l = S
C:
	if l == 0 {
		n = S
		goto D
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bd
D:
	if n == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(A)>>16) != n {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	T = c + be
	U = A & 65535
	V = U << 3
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b2
	cU = *(*float64)(unsafe.Add(a, uint32(T+V+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cU
E:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	Fn9881(m, b+720, b+352, b+336)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b8
	W = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 7 {
		goto F
	}
	o = W
G:
	if o == 0 {
		p = W
		goto H
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bh
H:
	if p == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[27])))
	if int32(uint32(B)>>16) != p {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	X = c + bi
	Y = B & 65535
	Z = Y << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ca
	cW = *(*float64)(unsafe.Add(a, uint32(X+Z+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cW
I:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	Fn10157(m, b+2832, b+304, 127048, 3957432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	g = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	az = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	aA = az + -1
	if 3 < uint64(aA) {
		goto b
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto J
	}
	aB = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aB) {
		goto K
	}
	aC = aB
L:
	G = aC
k:
	aD = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	aE = e + -1
	if 3 < uint64(aE) {
		goto c
	}
	switch base.I32_wrap_i64(aE) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto M
	}
	aF = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aF) {
		goto N
	}
	aG = aF
O:
	H = aG
l:
	aH = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	cj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	cn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	Fn9895(m, b+2832, b+288, b+272, b+256, 6, b+592)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm == 0 {
		goto P
	}
	aa = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cp == 7 {
		goto Q
	}
	f = aa
R:
	if f == 0 {
		q = aa
		goto S
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	q = bn
S:
	if q == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[28])))
	if int32(uint32(C)>>16) != q {
		goto m
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	bo = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	ab = c + bo
	ac = C & 65535
	ad = 3
	ae = ac << (uint(ad) % 32)
	cY = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(ab+ae+C&65528)+8)) = cY
	*(*uint8)(unsafe.Add(a, uint32(ab+ac+ae&524224))) = uint8(aI)
	if uint32(base.I32_wrap_i64(aI)) < uint32(ad) {
		goto n
	}
	Fn10056(m, f)
	a = m.M
n:
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aJ
	aK = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aK
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aJ
	Fn9913(m, b+576, b+208, b+192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(aL+-1) {
		goto T
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto d
	}
o:
	aj = 0
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cE == 7 {
		goto U
	}
	t = aj
V:
	if t == 0 {
		u = aj
		goto W
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bw
W:
	if u == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[29])))
	if int32(uint32(E)>>16) != u {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ak = c + bx
	al = E & 65535
	am = al << 3
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cF
	c2 = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = c2
X:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aO
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	Fn9870(m, b+2832, b+96, b+80, b+64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bA == 0 {
		goto Z
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cN
aa:
	m.G0 = b + 2848
	return
a:
	return
s:
	h = base.I32_trunc_sat_f64_u(cO)
	goto t
f:
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	Fn9162(m, b+2832, b+544, 444056, 3955848)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	N = b + 2832
	F = bI
	goto v
P:
	Fn10017(m, 42, 96824)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	O = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ == 7 {
		goto ab
	}
	j = O
ac:
	if j == 0 {
		k = O
		goto ad
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = a7
ad:
	if k == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[30])))
	if int32(uint32(z)>>16) != k {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	P = c + a8
	Q = z & 65535
	R = Q << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bR
	cS = *(*float64)(unsafe.Add(a, uint32(P+R+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = cS
ae:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ar
	as = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	Fn9870(m, b+2832, b+32, b+16, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto Y
af:
	if base.I32_wrap_i64(ap) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(aR) != 0 {
		goto h
	}
	goto g
w:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	Fn9872(m, b+2832, b+464)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if ap != 1 {
		goto af
	}
	aS = aR
	goto x
ab:
	j = base.I32_trunc_sat_f64_u(cR)
	goto ac
q:
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	Fn9162(m, b+2832, b+48, 444056, 3955992)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto ae
y:
	x = base.F64_convert_i32_u(base.B2i32(e == 7) & base.B2i32(base.I32_trunc_sat_f64_u(d) == 0))
	goto z
B:
	l = base.I32_trunc_sat_f64_u(cT)
	goto C
i:
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	Fn9162(m, b+2832, b+368, 444096, 3957288)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto E
F:
	o = base.I32_trunc_sat_f64_u(cV)
	goto G
j:
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cc
	Fn9162(m, b+2832, b+320, 444960, 3957360)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto I
b:
	G = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
J:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
ag:
	ch = Fn9997(m, g)
	a = m.M
	G = ch
	goto k
K:
	aC = 9221120237041090560
	goto L
c:
	H = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto l
M:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
ah:
	ci = Fn9997(m, d)
	a = m.M
	H = ci
	goto l
N:
	aG = 9221120237041090560
	goto O
Q:
	f = base.I32_trunc_sat_f64_u(cX)
	goto R
m:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	Fn9166(m, b+2832, b+240, 444168, b+224, 3957504, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto n
d:
	af = 0
	cZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cy == 7 {
		goto ai
	}
	r = af
aj:
	if r == 0 {
		s = af
		goto ak
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bs
ak:
	if s == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[31])))
	if int32(uint32(D)>>16) != s {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ag = c + bt
	ah = D & 65535
	ai = ah << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cz
	c0 = *(*float64)(unsafe.Add(a, uint32(ag+ai+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = c0
al:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aM
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	Fn9881(m, b+2832, b+144, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto o
T:
	if aL == 0 {
		goto d
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	br = Fn10003(m, b+176)
	a = m.M
	if br != 0 {
		goto o
	}
	goto d
ai:
	r = base.I32_trunc_sat_f64_u(cZ)
	goto aj
r:
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn9162(m, b+2832, b+160, 444216, 3957576)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto al
U:
	t = base.I32_trunc_sat_f64_u(c1)
	goto V
p:
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cH
	Fn9162(m, b+2832, b+112, 444336, 3957648)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto X
Z:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto aa
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aw, a, ax, ay, az, d, aA, c, aB, aC, aD, g, h, aE, aF, aG int32
	var aH, aI, i, aJ, aK, aL, j, k, aM, aN, aO, aP, aQ, l, n, aR int32
	var aS, aT, aU, aV, o, p, aW, aX, aY, aZ, q, r, a0, a1, a2, a3 int32
	var a4, s, a5, a6, a7, t, u, a8, a9, ba, bb, v, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl int32
	var e, bm, bn, w, bo, bp, x, y, bq, br, z, A, bs, bt, B, C int64
	var bu, bv, D, E, bw, bx, F, G, by, bz, H, I, bA, bB, J, K int64
	var bC, bD, L, N, bE, bF, O, P, bG, bH, Q, R, bI, bJ, S, T int64
	var bK, bL, U, V, bM, bN, W, X, bO, bP, Y, Z, bQ, bR, aa, ab int64
	var bS, bT, ac, ad, bU, bV, ae, af, bW, bX, ag, ah, bY, bZ, ai, aj int64
	var b0, b1, ak, al, b2, b3, am, b4, b5, an, b6, b7, ao, b8, b9, ca int64
	var cb, cc, cd, ce, ap, aq, ar, f, as, at, au, cf, cg, ch, ci, cj int64
	var ck int64
	var cl, av float64
	aw = m.G0
	a = aw - 3440
	m.G0 = a
	if 33030144 <= uint32(a+1328) {
		goto e
	}
	ax = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(ax-(a+1328)) < 131073 {
		goto e
	}
	Fn8678(m, a+1328)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
e:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = e
	bm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bn
	Fn10157(m, a+1312, a+848, 139696, 4646328)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+1320))
	if d|128 != 195 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, _consts[0]))
	cl = *(*float64)(unsafe.Add(b, uint32(a)+1312))
	c = aA + base.I32_trunc_sat_f64_u(cl)
	aB = *(*int32)(unsafe.Add(b, uint32(c)))
	switch aB + -2 {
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
	default:
	case 9:
		goto o
	case 10:
		goto p
	}
a:
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b9
	Fn10157(m, a+1296, a+96, 139696, 4646544)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	if ca&4294967167 != 67 {
		goto q
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cc
f:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = 4693594068419084288
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4681425292198150144
	Fn10143(m, a+1264, 3, a+864)
	b = m.M
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = f
	as = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = at
	au = 7
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = au
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	Fn9118(m, a+3424, a+64, a+48, a+32, a+16)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a))) = ci
	Fn10015(m, a)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = av
	m.G0 = a + 3440
	return
d:
	cj = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ck
	Fn10157(m, a+3424, a+112, 598376, 4646400)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	av = float64(0)
	goto g
r:
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = an
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b7
	ao = 4663002425118949376
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = an
	bg = Fn10130(m, a+272, a+256)
	b = m.M
	if bg != 0 {
		goto d
	}
	goto a
b:
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b5
	Fn10157(m, a+3424, a+288, 598376, 4646472)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	av = float64(1)
	goto g
s:
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = al
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = b3
	am = 4693387085355155456
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = al
	be = Fn10130(m, a+320, a+304)
	b = m.M
	if be == 0 {
		goto a
	}
	goto b
t:
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aj
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = b1
	ak = 4683240585895608320
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aj
	bd = Fn10130(m, a+448, a+432)
	b = m.M
	if bd == 0 {
		goto a
	}
	goto d
p:
	if d != 195 {
		goto u
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	v = ba
v:
	if v != 112 {
		goto a
	}
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ah
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bZ
	ai = 4693593930980130816
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ah
	bc = Fn10130(m, a+832, a+816)
	b = m.M
	if bc != 0 {
		goto b
	}
	goto a
m:
	if d != 195 {
		goto w
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	t = a6
x:
	u = t & 65535
	if u == 116 {
		goto y
	}
	if u != 108 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ad
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bV
	ae = 4693418558875500544
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ad
	a8 = Fn10130(m, a+768, a+752)
	b = m.M
	if a8 != 0 {
		goto b
	}
	goto a
h:
	if d != 195 {
		goto z
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	s = a3
A:
	if s != 105 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ab
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bT
	ac = 4683238936628166656
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ab
	a5 = Fn10130(m, a+736, a+720)
	b = m.M
	if a5 != 0 {
		goto b
	}
	goto a
n:
	if d != 195 {
		goto B
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	q = aY
C:
	r = q & 65535
	switch r + -111 {
	case 0:
		goto D
	case 1, 2, 3:
		goto a
	case 4:
		goto E
	default:
	}
	if r != 100 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = V
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bN
	W = 4693550294112403456
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	a0 = Fn10130(m, a+640, a+624)
	b = m.M
	if a0 != 0 {
		goto b
	}
	goto a
i:
	if d != 195 {
		goto F
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	o = aU
G:
	p = o & 65535
	if p == 102 {
		goto H
	}
	if p != 116 {
		goto a
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = R
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bJ
	S = 4683241685407236096
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = R
	aW = Fn10130(m, a+576, a+560)
	b = m.M
	if aW != 0 {
		goto b
	}
	goto a
k:
	if d != 195 {
		goto I
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	l = aP
J:
	n = l & 65535
	switch n + -115 {
	case 0:
		goto K
	case 1:
		goto t
	case 2, 3:
		goto a
	case 4:
		goto L
	default:
	}
	if n != 108 {
		goto a
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = K
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bD
	L = 4683786218540892160
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = K
	aR = Fn10130(m, a+480, a+464)
	b = m.M
	if aR != 0 {
		goto b
	}
	goto a
l:
	if d != 195 {
		goto M
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	j = aK
N:
	k = j & 65535
	switch k + -98 {
	case 0:
		goto s
	case 1, 2, 3:
		goto a
	case 4:
		goto O
	default:
	}
	switch k + -114 {
	case 0:
		goto r
	case 1:
		goto P
	default:
		goto a
	}
j:
	if d != 195 {
		goto Q
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	i = aH
R:
	if i != 103 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = C
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bv
	D = 4686656218767294464
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = C
	aJ = Fn10130(m, a+240, a+224)
	b = m.M
	if aJ != 0 {
		goto d
	}
	goto a
o:
	if d != 195 {
		goto S
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	g = aC
T:
	h = g & 65535
	if h == 117 {
		goto U
	}
	if h != 109 {
		goto a
	}
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = w
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bp
	x = 4693591525798445056
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	aE = Fn10130(m, a+144, a+128)
	b = m.M
	if aE != 0 {
		goto d
	}
	goto a
S:
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	g = aD
	goto T
U:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = y
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = br
	z = 4693593793541177344
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = y
	aF = Fn10130(m, a+208, a+192)
	b = m.M
	if aF != 0 {
		goto d
	}
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = A
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bt
	B = 4693533182962696192
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = A
	aG = Fn10130(m, a+176, a+160)
	b = m.M
	if aG != 0 {
		goto d
	}
	goto a
Q:
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	i = aI
	goto R
M:
	aL = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	j = aL
	goto N
P:
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = I
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bB
	J = 4683239486383980544
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = I
	aO = Fn10130(m, a+416, a+400)
	b = m.M
	if aO != 0 {
		goto b
	}
	goto a
O:
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = E
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bx
	F = 4687011086145159168
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = E
	aM = Fn10130(m, a+384, a+368)
	b = m.M
	if aM != 0 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = G
	by = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bz
	H = 4687010536389345280
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = G
	aN = Fn10130(m, a+352, a+336)
	b = m.M
	if aN != 0 {
		goto b
	}
	goto a
I:
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	l = aQ
	goto J
K:
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = P
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bH
	Q = 4688349878990929920
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = P
	aT = Fn10130(m, a+544, a+528)
	b = m.M
	if aT != 0 {
		goto b
	}
	goto a
L:
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = N
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bF
	O = 4683243884430491648
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = N
	aS = Fn10130(m, a+512, a+496)
	b = m.M
	if aS != 0 {
		goto b
	}
	goto a
F:
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	o = aV
	goto G
H:
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = T
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bL
	U = 4683238386872352768
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = T
	aX = Fn10130(m, a+608, a+592)
	b = m.M
	if aX != 0 {
		goto b
	}
	goto a
B:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	q = aZ
	goto C
E:
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = Z
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bR
	aa = 4693408869429280768
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	a2 = Fn10130(m, a+704, a+688)
	b = m.M
	if a2 != 0 {
		goto b
	}
	goto a
D:
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = X
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bP
	Y = 4683538553546735616
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = X
	a1 = Fn10130(m, a+672, a+656)
	b = m.M
	if a1 != 0 {
		goto b
	}
	goto a
z:
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	s = a4
	goto A
w:
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	t = a7
	goto x
y:
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = af
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bX
	ag = 4693414504426373120
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = af
	a9 = Fn10130(m, a+800, a+784)
	b = m.M
	if a9 != 0 {
		goto b
	}
	goto a
u:
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	v = bb
	goto v
q:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1304))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ce
	Fn9072(m, a+3424, a+80)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, aq, t, d, e, ar, f, l, as, u, v, w, at, au int32
	var av, x, g, aw, h, n, ax, y, z, A, ay, az, aA, aB, aC, aD int32
	var aE, aF, B, i, aG, j, o, aH, C, D, E, aI, aJ, k, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var c, aZ, a0, a1, a2, a3, a4, F, G, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, H, I, J, bh, bi, bj, bk, bl, bm, p, bn int64
	var bo, bp, K, L, bq, br, bs, bt, q, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, r, s, bD, bE, bF, bG, N, bH, O, bI, bJ, bK, P, bL int64
	var bM, Q, R, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, S, T, b9, ca, cb, cc, cd int64
	var ce, cf, cg, U, ch, V, ci, cj, ck, W, cl, cm, X, Y, Z, aa int64
	var cn, co, cp, cq, cr, cs, ct, cu, ab, ac, cv, cw, cx, cy, cz, cA int64
	var ad, ae, cB, cC, cD, cE, cF, cG, af int64
	var cH, cI, cJ, cK, ag, ah, cL, cM, ai, aj, cN, cO, cP, ak, al, cQ float64
	var am, an float64
	ao = m.G0
	b = ao - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ap-(b+976)) < 131073 {
		goto e
	}
	Fn8678(m, b+976)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	c = 0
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
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 7 {
		goto p
	}
	e = t
q:
	if e == 0 {
		f = t
		goto r
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = ar
r:
	if f == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[32])))
	if int32(uint32(l)>>16) != f {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	u = d + as
	v = l & 65535
	w = v << 3
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	cI = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cI
s:
	F = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a6
	Fn10157(m, b+912, b+752, 136208, 3960528)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(l3)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a9
	Fn9870(m, b+816, b+736, b+720, b+704)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	x = 0
	cJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bd == 7 {
		goto t
	}
	g = x
u:
	if g == 0 {
		h = x
		goto v
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = aw
v:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[33])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	y = d + ax
	z = n & 65535
	A = z << 3
	be = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = be
	cK = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cK
w:
	H = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	Fn10157(m, b+944, b+672, 445024, 3960672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(J+-1) {
		goto x
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto c
	}
b:
	k = d + l1
	N = int64(*(*uint8)(unsafe.Add(a, uint32(k)+80)))
	cP = *(*float64)(unsafe.Add(a, uint32(k)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	Fn10157(m, b+816, b+496, 445456, 3961104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = O
	bI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bI
	if base.I32_wrap_i64(O) != 6 {
		goto y
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	Fn8778(m, b+800, b+400)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(P+-1) {
		goto z
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+800))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto h
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	Fn9870(m, b+816, b+288, b+272, b+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ce
A:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cg
B:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(k)+128)))
	cQ = *(*float64)(unsafe.Add(a, uint32(k)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	ch = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	Fn10157(m, b+816, b+240, 445096, 3961248)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = V
	ci = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ci
	if base.I32_wrap_i64(V) != 6 {
		goto C
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	Fn8778(m, b+784, b+144)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(W+-1) {
		goto D
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+784))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto j
	}
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE
	Fn9870(m, b+816, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto E
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
F:
	m.G0 = b + 3024
	return
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(cH)
	goto q
f:
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a4
	Fn9162(m, b+816, b+768, 444960, 3960456)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto s
t:
	g = base.I32_trunc_sat_f64_u(cJ)
	goto u
g:
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	Fn9162(m, b+816, b+688, 444352, 3960600)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto w
c:
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	Fn10157(m, b+928, b+640, 130592, 3960744)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bm
	Fn10157(m, b+816, b+624, 128032, 3960816)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	bn = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bn
	if p == 0 {
		goto d
	}
	if p != 7 {
		goto G
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cL) == 0 {
		goto d
	}
G:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bp
	Fn10157(m, b+880, b+608, 128040, 3960888)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if K == 0 {
		goto d
	}
	if K != 7 {
		goto m
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.I32_trunc_sat_f64_u(cM) != 0 {
		goto m
	}
d:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = L
H:
	q = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	if 1 < uint64(q+-1) {
		goto I
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto n
	}
	goto b
x:
	if J == 0 {
		goto c
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	aA = Fn10003(m, b+656)
	a = m.M
	if aA != 0 {
		goto b
	}
	goto c
m:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	Fn10157(m, b+864, b+592, 222232, 3960960)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bt
	goto H
n:
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = by
	B = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l3)))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bz == 7 {
		goto J
	}
	i = B
K:
	if i == 0 {
		j = B
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aG
L:
	if j == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(o)>>16) != j {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	C = d + aH
	D = o & 65535
	E = D << 3
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bA
	cO = *(*float64)(unsafe.Add(a, uint32(C+E+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cO
M:
	r = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	Fn9870(m, b+816, b+544, b+528, b+512)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
I:
	if q == 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bw
	aF = Fn10003(m, b+576)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto n
J:
	i = base.I32_trunc_sat_f64_u(cN)
	goto K
o:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	Fn9162(m, b+816, b+560, 448272, 3961032)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto M
y:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bY
	Fn10157(m, b+832, b+480, 96720, 6225000)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b6
	Fn9876(m, b+816, b+464, b+448, b+432, b+416)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b8
	goto B
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	Fn10157(m, b+848, b+368, 96720, 3961176)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bU
	Fn9876(m, b+816, b+352, b+336, b+320, b+304)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bW
	goto A
z:
	if P == 0 {
		goto i
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bM
	aL = Fn10003(m, b+384)
	a = m.M
	if aL == 0 {
		goto i
	}
	goto h
C:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	Fn10157(m, b+816, b+224, 96720, 6225072)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ac
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	Fn9876(m, b+816, b+208, b+192, b+176, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto l
j:
	X = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn10157(m, b+816, b+112, 96720, 3961320)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aa
	cn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	Fn9876(m, b+816, b+96, b+80, b+64, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto l
D:
	if W == 0 {
		goto k
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	aS = Fn10003(m, b+128)
	a = m.M
	if aS == 0 {
		goto k
	}
	goto j
E:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto F
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aL, b, aM, aN, L, w, d, aO, N, aP, aQ, e, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0 int32
	var h, O, P, q, Q, R, x, S, T, r, a1, a2, y, a3, U, a4 int64
	var a5, a6, a7, a8, V, a9, W, ba, bb, s, X, Y, Z, aa, bc, z int64
	var f, ab, ac, ad, bd, A, ae, af, ag, be, B, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, t, ah, ai, aj, ak, bo, C, al, am, an, bp, D int64
	var ao, ap, aq, bq, E, br, bs, bt, bu, bv, bw, bx, by, bz, u, ar int64
	var as, at, au, bA, F, av, aw, ax, bB, G, ay, az, aA, bC, H, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, v, aB, aC, aD, aE, bM, I, aF int64
	var aG, aH, bN, J, aI, aJ, aK, bO, K, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0 int64
	var b1, g, i, j, b2, b3, b4, b5, b6, k, c, b7, l, n, b8, o float64
	var b9, p float64
	aL = m.G0
	b = aL - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aM-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(O) != 0 {
		q = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(Q) != 0 {
		x = Q
		goto B
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	x = R
B:
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(S) == 0 {
		goto C
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l6)))
	r = S
	g = b1
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = w + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(r)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681505006791163904
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b3
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	if N != 0 {
		goto E
	}
	aP = Fn10115(m, 183080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aP)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn9394(m, b+624, b+320, 2169456, b+304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
F:
	e = w + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10157(m, b+624, b+288, 98496, 2782248)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b5
	W = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn10157(m, b+624, b+272, 127168, 2782320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto G
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto H
	}
	aa = Z
I:
	z = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ab = f + -1
	if 3 < uint64(ab) {
		goto c
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto J
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto K
	}
	ad = ac
L:
	A = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674227520
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ae = q + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto M
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto N
	}
	ag = af
O:
	B = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn10157(m, b+624, b+208, 97168, 2782392)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aj) {
		goto Q
	}
	ak = aj
R:
	C = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	al = f + -1
	if 3 < uint64(al) {
		goto f
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto S
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto T
	}
	an = am
U:
	D = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674257520
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = x + -1
	if 3 < uint64(ao) {
		goto g
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto W
	}
	aq = ap
X:
	E = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn10157(m, b+624, b+144, 134776, 2782464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	as = ar + -1
	if 3 < uint64(as) {
		goto h
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Y
	}
	at = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(at) {
		goto Z
	}
	au = at
aa:
	F = au
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	av = f + -1
	if 3 < uint64(av) {
		goto i
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ab
	}
	aw = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aw) {
		goto ac
	}
	ax = aw
ad:
	G = ax
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674219912
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	ay = r + -1
	if 3 < uint64(ay) {
		goto j
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ae
	}
	az = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(az) {
		goto af
	}
	aA = az
ag:
	H = aA
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b9
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	Fn10157(m, b+624, b+80, 127048, 2782536)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto k
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ah
	}
	aD = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aD) {
		goto ai
	}
	aE = aD
aj:
	I = aE
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aF = f + -1
	if 3 < uint64(aF) {
		goto l
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ak
	}
	aG = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aG) {
		goto al
	}
	aH = aG
am:
	J = aH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aI = y + -1
	if 3 < uint64(aI) {
		goto m
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto an
	}
	aJ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aJ) {
		goto ao
	}
	aK = aJ
ap:
	K = aK
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto aq
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn10004(m, l0, b+16, b)
	a = m.M
ar:
	m.G0 = b + 2768
	return
a:
	return
C:
	T = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	r = T
	g = float64(0)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto F
b:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
as:
	bc = Fn9997(m, k)
	a = m.M
	z = bc
	goto o
H:
	aa = 9221120237041090560
	goto I
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
at:
	bd = Fn9997(m, c)
	a = m.M
	A = bd
	goto p
K:
	ad = 9221120237041090560
	goto L
d:
	B = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
M:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
au:
	be = Fn9997(m, j)
	a = m.M
	B = be
	goto q
N:
	ag = 9221120237041090560
	goto O
e:
	C = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
av:
	bo = Fn9997(m, l)
	a = m.M
	C = bo
	goto r
Q:
	ak = 9221120237041090560
	goto R
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aw:
	bp = Fn9997(m, c)
	a = m.M
	D = bp
	goto s
T:
	an = 9221120237041090560
	goto U
g:
	E = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
V:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	bq = Fn9997(m, n)
	a = m.M
	E = bq
	goto t
W:
	aq = 9221120237041090560
	goto X
h:
	F = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
Y:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ay:
	bA = Fn9997(m, o)
	a = m.M
	F = bA
	goto u
Z:
	au = 9221120237041090560
	goto aa
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ab:
	if base.F64_ge(c, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
az:
	bB = Fn9997(m, c)
	a = m.M
	G = bB
	goto v
ac:
	ax = 9221120237041090560
	goto ad
j:
	H = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ae:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
aA:
	bC = Fn9997(m, g)
	a = m.M
	H = bC
	goto w
af:
	aA = 9221120237041090560
	goto ag
k:
	I = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ah:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aB:
	bM = Fn9997(m, p)
	a = m.M
	I = bM
	goto x
ai:
	aE = 9221120237041090560
	goto aj
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
ak:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aC:
	bN = Fn9997(m, c)
	a = m.M
	J = bN
	goto y
al:
	aH = 9221120237041090560
	goto am
m:
	K = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
an:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aD:
	bO = Fn9997(m, i)
	a = m.M
	K = bO
	goto z
ao:
	aK = 9221120237041090560
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto ar
}
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, z, i, l, aP, n, r, aQ, A, B, C, aR, D int32
	var aS, aT, aU, aV, E, e, F, G, s, t, H, d, I, aW, aX, J int32
	var aY, u, aZ, a0, a1, K, L, a2, a3, a4, j, k, a5, a6, a7, o int32
	var v, a8, N, O, P, a9, ba, bb, f, Q, p, bc, q, w, bd, R int32
	var S, T, be, bf, bg int32
	var c, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, U, br, bs, bt, bu int64
	var V, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, W, X, Y, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, x, Z, aa, ab, bR, bS int64
	var bT, bU, bV, g, bW, bX, h, ac, ad, bY, bZ, b0, b1, b2, ae, af int64
	var b3, ag, b4, b5, y, b6, ah, ai, b7, b8, b9, ca, cb, cc, cd, aj int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ak int64
	var al, ct, cu, am, cv, cw, cx, cy, an, cz, cA, cB, cC, cD int64
	var cE, ao, ap, aq, cF, cG, cH, cI, cJ, cK, cL, cM, ar, as, cN, cO float64
	var cP, cQ, cR, cS, at, au, av float64
	aw = m.G0
	b = aw - 2896
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ax-(b+832)) < 131073 {
		goto l
	}
	Fn8678(m, b+832)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bi
	Fn10157(m, b+816, b+560, 129200, 3306984)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bk
	Fn10157(m, b+800, b+544, 97528, 3307056)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	aB = Fn10129(m, b+528, 102504, 6)
	a = m.M
	if aB != 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	f = aC
c:
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = co
	Q = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cp == 7 {
		goto s
	}
	p = Q
t:
	if p == 0 {
		q = Q
		goto u
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f+p)+6)))
	q = bc
u:
	if q == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+q<<2&28)+uint32(_consts[36])))
	if int32(uint32(w)>>16) != q {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+p)+12))
	R = f + bd
	S = w & 65535
	T = S << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cq
	cS = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cS
v:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ak
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cu
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(am+-1) {
		goto w
	}
	at = *(*float64)(unsafe.Add(a, uint32(l4)))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) != 1 {
		goto b
	}
x:
	av = float64(102520)
y:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = av
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		m.G0 = b + 2896
		return
	}
a:
	return
r:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	Fn10157(m, b+784, b+512, 124488, 3307128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aE != 72 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+base.I32_trunc_sat_f64_u(cE))))
	ao = base.F64_convert_i32_u(aG)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ao
	aq = ao
A:
	if base.F64_ne(aq, float64(0)) != 0 {
		goto d
	}
e:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto B
	}
	l = z
C:
	if l == 0 {
		n = z
		goto D
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(i+l)+6)))
	n = aP
D:
	if n == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(i+n<<2&28)+uint32(_consts[37])))
	if int32(uint32(r)>>16) != n {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+l)+12))
	A = i + aQ
	B = r & 65535
	C = B << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bD
	cI = *(*float64)(unsafe.Add(a, uint32(A+C+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cI
E:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	D = i + l1
	cJ = *(*float64)(unsafe.Add(a, uint32(D)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cJ
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(D)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	bG = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	Fn10157(m, b+688, b+160, 235216, 3307344)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	Fn9876(m, b+2880, b+144, b+128, b+112, b+96)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = i
	goto c
o:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	Fn10157(m, b+2880, b+416, 124488, 3307416)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Z
	ab = x & 4294967295
	if ab == 72 {
		goto F
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	Fn9115(m, b+720, b+400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	Fn10116(m, b+384)
	a = m.M
F:
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	F = e + l1
	cK = *(*float64)(unsafe.Add(a, uint32(b)+736))
	G = base.I32_trunc_sat_f64_u(cK)
	s = e + G
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bV == 7 {
		goto G
	}
	t = E
H:
	H = e + t
	d = E
p:
	if ab != 72 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I <= d {
		goto f
	}
	if uint32(I) <= uint32(d) {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aW) <= uint32(d) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aX+d<<3)))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = g
h:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b3
	if base.I32_wrap_i64(af) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(G)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	Fn9424(m, b+688, b+320, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
K:
	j = b + 688
	k = d + 1
i:
	b5 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b5
	cO = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cO
	y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	Fn10157(m, b+2880, b+304, 97528, 3307488)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	a6 = Fn10129(m, b+288, 107128, 13)
	a = m.M
	if a6 == 0 {
		d = k
		goto p
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b8
	if t != 0 {
		goto L
	}
	o = 0
M:
	if o == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+3307560+o<<2&28)))
	if int32(uint32(v)>>16) != o {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	N = e + a8
	O = v & 65535
	P = O << 3
	b9 = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b9
	cP = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = cP
N:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cd
	cQ = *(*float64)(unsafe.Add(a, uint32(F)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cQ
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(F)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ce = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	Fn10157(m, b+608, b+256, 235272, 3307632)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	Fn9876(m, b+2880, b+240, b+224, b+208, b+192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = k
	goto p
d:
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	Fn10157(m, b+752, b+480, 124488, 3307200)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aJ != 72 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(cF))))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aL)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4611686018427387904
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = V
	bv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if bv != V {
		goto Q
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.F64_gt(cG, float64(2)) != 0 {
		goto e
	}
	goto o
R:
	if base.I32_wrap_i64(U) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto e
	}
	goto d
z:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bq
	Fn9872(m, b+768, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+768))
	U = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if U != 1 {
		goto R
	}
	aq = ap
	goto A
O:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
	Fn9872(m, b+736, b+464)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto P
Q:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	aN = Fn10149(m, b+448, b+432)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 1 {
		goto o
	}
	goto e
B:
	l = base.I32_trunc_sat_f64_u(cH)
	goto C
n:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	Fn9162(m, b+2880, b+176, 245448, 3307272)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto E
G:
	t = base.I32_trunc_sat_f64_u(cL)
	goto H
g:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ae
	goto h
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if b0 != 0 {
		goto S
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(cN) == 0 {
		f = e
		goto c
	}
S:
	Fn10117(m)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b2
	Fn9116(m, b+2880, b+336)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = e
	goto c
I:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	Fn9207(m, b+656, b+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+720))
	u = e + base.I32_trunc_sat_f64_u(cM)
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aZ) < 3 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(a0) <= 2 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+a1)+16))
	if h == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
k:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(ad+-1) {
		goto U
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+576))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		j = b + 656
		k = d
		goto i
	}
	goto f
J:
	if g&4398046511104 != 0 {
		J = b + 2880
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
j:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	goto k
T:
	if h&4398046511104 != 0 {
		K = b + 576
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto k
U:
	L = b + 656
	if ad == 0 {
		j = L
		k = d
		goto i
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	a2 = Fn10003(m, b+352)
	a = m.M
	if a2 == 0 {
		j = L
		k = d
		goto i
	}
	goto f
L:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	o = a7
	goto M
q:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	Fn9162(m, b+2880, b+272, 245448, 3307560)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto N
s:
	p = base.I32_trunc_sat_f64_u(cR)
	goto t
m:
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	Fn9162(m, b+2880, b+80, 245008, 3307704)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto v
b:
	av = float64(98904)
	goto y
w:
	if am == 0 {
		goto b
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	bf = Fn10003(m, b+64)
	a = m.M
	if bf != 0 {
		goto x
	}
	goto b
	goto b
}
func Fn6729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var E, b, F, G, H, I, J, k, l, K, L, N, e, n, g, O int32
	var o, f, P, p, Q, R, S, T, U, q, d, V, r, W, X int32
	var c, s, t, u, v, w, Y, Z, aa, ab, ac, ad, j, ae, af, ag int64
	var ah, x, y, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, h int64
	var au, av, aw, ax, ay, az, z, aA, aB, aC, i, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, A, B, aT, aU, aV int64
	var aW, C, aX, aY, aZ int64
	var a0, a1, a2, a3, D, a4, a5, a6, a7, a8, a9, ba float64
	E = m.G0
	b = E - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+592)) < 131073 {
		goto b
	}
	Fn8678(m, b+592)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(s) != 0 {
		u = s
		goto d
	}
	t = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	u = t
d:
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if v != 0 {
		w = v
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	w = 2
e:
	if u != 7 {
		goto f
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto g
	}
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn10157(m, b+432, b+336, 624512, 5863488)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j
	ae = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ae
	if j == 0 {
		goto c
	}
	if j != 7 {
		goto i
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto c
	}
i:
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	Fn10157(m, b+528, b+320, 624512, 5867088)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	a2 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a2
	x = 4695508249443565568
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	ai = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	Fn6730(m, b+544, l1, b+304, b+288, b+272)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	e = k
	n = L
	D = a3
j:
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	g = e + l1
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1600)))
	a4 = *(*float64)(unsafe.Add(a, uint32(g)+1592))
	*(*float64)(unsafe.Add(a, uint32(l0))) = a4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	a5 = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a5
	Fn9120(m, b+496, 2)
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	au = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	Fn9876(m, b+480, b+256, b+240, b+224, b+208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 2
	Fn9120(m, b+464, o)
	a = m.M
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+464))
	f = e + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(n)
	P = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = D
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	if p != 0 {
		goto k
	}
	Q = Fn10115(m, 845312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(Q)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aC
	Fn9394(m, b+432, b+192, 2541912, b+176)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	aF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	Fn9876(m, b+448, b+160, b+144, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	Fn6731(m, b+432, l1, b+96, b+80, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	Fn10157(m, b+432, b+32, 127960, 5867160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = A
	aT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	a7 = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = 4
	Fn9120(m, l0, q)
	a = m.M
	a8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(a8)
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+544))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = a9
	V = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4683902491895529472
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(aV)
	ba = *(*float64)(unsafe.Add(a, uint32(b)+528))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = ba
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(q)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = a7
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if r != 0 {
		goto m
	}
	W = Fn10115(m, 845344)
	a = m.M
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(W)
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn9394(m, b+432, b+16, 2541984, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	m.G0 = b + 2640
	return
a:
	return
g:
	Fn6728(m, b+560, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
c:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	e = N
	n = 7
	D = float64(0)
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(p)
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	goto n
}
func Fn7051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, aw, ax, ay, g, h, az, aA, u, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, v, aZ, j, k, w, l, c, x, a0, a1, y, a2, a3, a4 int32
	var a5, z, a6, a7, i, a8, a9, ba, n, bb int32
	var d, bc, bd, be, bf, bg, bh, A, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, B, br, bs, bt, bu, bv, bw, bx, by, C, bz, bA, bB, bC, D int64
	var E, bD, bE, F, bF, bG, G, H, bH, bI, I, J, bJ, bK, bL, bM int64
	var K, bN, bO, bP, bQ, L, N, bR, bS, O, bT, bU, bV, bW, P, Q int64
	var bX, bY, bZ, b0, R, S, b1, b2, T, b3, b4, b5, b6, b7, b8, U int64
	var V, o, W, X, Y, b9, ca, Z, aa, e, cb, cc, cd, ce, f, ab int64
	var ac, cf, cg, ad, ae, ch, af, ci, p, q, ag, ah, cj, ck, r, cl int64
	var cm, cn int64
	var co, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, cp, cq, s float64
	var au, t float64
	av = m.G0
	b = av - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aw-(b+976)) < 131073 {
		goto i
	}
	Fn8678(m, b+976)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bf
	Fn10157(m, b+944, b+656, 106808, 4149816)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bh
	Fn9120(m, b+912, 2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(b)+912))
	h = g + base.I32_trunc_sat_f64_u(co)
	az = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(az)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4684027286465282048
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aA)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	if u != 0 {
		goto w
	}
	aB = Fn10115(m, 462032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aB)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	bi = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	Fn9394(m, b+816, b+640, 2276736, b+624)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
x:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	Fn9870(m, b+800, b+608, b+592, b+576)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(B+-1) {
		goto y
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto j
	}
k:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	Fn10157(m, b+960, b+544, 98952, 4149888)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	Fn9881(m, b+784, b+528, b+512)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(C+-1) {
		goto z
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+784))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto l
	}
m:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	Fn10157(m, b+816, b+480, 97816, 4149960)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bE
	Fn9881(m, b+768, b+464, b+448)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(F+-1) {
		goto A
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+768))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto n
	}
c:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	Fn10157(m, b+816, b+320, 103912, 4150104)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	Fn9881(m, b+720, b+304, b+288)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(O+-1) {
		goto B
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) == 1 {
		goto o
	}
p:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	Fn10157(m, b+816, b+224, 106808, 4150320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	Fn9881(m, b+704, b+208, b+192)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(T+-1) {
		goto C
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+704))
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 1 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 3024
	return
a:
	return
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(u)
	goto x
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
y:
	if B == 0 {
		goto k
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	aE = Fn10003(m, b+560)
	a = m.M
	if aE == 0 {
		goto k
	}
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
z:
	if C == 0 {
		goto m
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	aH = Fn10003(m, b+496)
	a = m.M
	if aH == 0 {
		goto m
	}
	goto l
n:
	G = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	Fn9900(m, b+816, b+416, b+400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = I
	Fn10157(m, b+928, b+384, 98624, 4150032)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bM
	Fn9881(m, b+736, b+368, b+352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(K+-1) {
		goto D
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+736))
	ap = float64(0)
	if base.F64_gt(ao, ap)|base.F64_lt(ao, ap) == 1 {
		goto c
	}
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	if F == 0 {
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bG
	aK = Fn10003(m, b+432)
	a = m.M
	if aK == 0 {
		goto c
	}
	goto n
D:
	if K == 0 {
		goto s
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	aO = Fn10003(m, b+336)
	a = m.M
	if aO != 0 {
		goto c
	}
	goto s
t:
	U = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn10157(m, b+816, b+144, 132024, 4150464)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = o
	W = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W
	v = 0
	Y = o & 4294967295
	if Y == 72 {
		j = v
		goto E
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ca
	Fn9115(m, b+816, b+128)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn10116(m, b+112)
	a = m.M
	cp = *(*float64)(unsafe.Add(a, uint32(b)+928))
	j = base.I32_trunc_sat_f64_u(cp)
E:
	k = g + j
	cq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	w = base.I32_trunc_sat_f64_u(cq)
	l = g + w
	c = v
F:
	if Y != 72 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x <= c {
		goto u
	}
	if uint32(x) <= uint32(c) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(a0) <= uint32(c) {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(g+a1+c<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ch
	if base.I32_wrap_i64(ae) != 0 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(w)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ci = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	Fn9424(m, b+864, b+64, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
I:
	i = c + 1
f:
	p = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn10157(m, b+816, b+48, 3152, 4150536)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn10157(m, b+848, b+32, 3152, 4150608)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	ba = Fn10129(m, b+16, 294856, 10)
	a = m.M
	if ba == 0 {
		c = i
		goto F
	}
	n = 1
	r = 2
	t = float64(1)
v:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if cl != 0 {
		goto J
	}
	if j == 0 {
		goto K
	}
J:
	Fn10117(m)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	Fn9116(m, b+816, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
K:
	if n == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	goto b
o:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	Fn10157(m, b+816, b+256, 214592, 4150176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Fn10157(m, b+816, b+240, 127048, 4150248)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	goto t
B:
	if O == 0 {
		goto p
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	aR = Fn10003(m, b+272)
	a = m.M
	if aR == 0 {
		goto p
	}
	goto o
q:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b6
	Fn10157(m, b+816, b+160, 214592, 4150392)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b8
	goto t
C:
	if T == 0 {
		goto r
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b4
	aW = Fn10003(m, b+176)
	a = m.M
	if aW == 0 {
		goto r
	}
	goto q
u:
	n = 0
	r = 0
	t = float64(0)
	goto v
d:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
	goto e
G:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn9207(m, b+816, b+96)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ce
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(a3) < 3 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(a4) <= 2 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int64)(unsafe.Add(a, uint32(g+a5)+16))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
h:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(ac+-1) {
		goto N
	}
	s = float64(0)
	au = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(au, s)|base.F64_lt(au, s) != 1 {
		i = c
		goto f
	}
	n = 0
	r = 0
	t = s
	goto v
H:
	if e&4398046511104 != 0 {
		y = b + 816
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
g:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ab
	goto h
M:
	if f&4398046511104 != 0 {
		z = b + 672
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
N:
	if ac == 0 {
		i = c
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	a6 = Fn10003(m, b+80)
	a = m.M
	if a6 != 0 {
		goto u
	}
	i = c
	goto f
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn7082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aL, b, aM, aN, L, w, d, aO, N, aP, aQ, e, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0 int32
	var h, O, P, q, Q, R, x, S, T, r, a1, a2, y, a3, U, a4 int64
	var a5, a6, a7, a8, V, a9, W, ba, bb, s, X, Y, Z, aa, bc, z int64
	var f, ab, ac, ad, bd, A, ae, af, ag, be, B, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, t, ah, ai, aj, ak, bo, C, al, am, an, bp, D int64
	var ao, ap, aq, bq, E, br, bs, bt, bu, bv, bw, bx, by, bz, u, ar int64
	var as, at, au, bA, F, av, aw, ax, bB, G, ay, az, aA, bC, H, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, v, aB, aC, aD, aE, bM, I, aF int64
	var aG, aH, bN, J, aI, aJ, aK, bO, K, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0 int64
	var b1, g, i, j, b2, b3, b4, b5, b6, k, c, b7, l, n, b8, o float64
	var b9, p float64
	aL = m.G0
	b = aL - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aM-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(O) != 0 {
		q = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(Q) != 0 {
		x = Q
		goto B
	}
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	x = R
B:
	S = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(S) == 0 {
		goto C
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l7)))
	r = S
	g = b1
D:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a2
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = w + base.I32_trunc_sat_f64_u(b2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(y)
	aO = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681612209174872064
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b3
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	if N != 0 {
		goto E
	}
	aP = Fn10115(m, 190296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aP)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	Fn9394(m, b+624, b+320, 2176944, b+304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
F:
	e = w + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	V = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	Fn10157(m, b+624, b+288, 100056, 2811480)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b5
	W = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ba
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	Fn10157(m, b+624, b+272, 111736, 2811552)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	X = *(*int64)(unsafe.Add(a, uint32(b)+632))
	Y = X + -1
	if 3 < uint64(Y) {
		goto b
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto G
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto H
	}
	aa = Z
I:
	z = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ab = f + -1
	if 3 < uint64(ab) {
		goto c
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto J
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto K
	}
	ad = ac
L:
	A = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ae = q + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto M
	}
	af = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(af) {
		goto N
	}
	ag = af
O:
	B = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bl
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bm = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn10157(m, b+624, b+208, 127936, 2811624)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aj = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(aj) {
		goto Q
	}
	ak = aj
R:
	C = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	al = f + -1
	if 3 < uint64(al) {
		goto f
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto S
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto T
	}
	an = am
U:
	D = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	ao = x + -1
	if 3 < uint64(ao) {
		goto g
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto V
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto W
	}
	aq = ap
X:
	E = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	br = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	by = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bz
	Fn10157(m, b+624, b+144, 135176, 2811696)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+632))
	as = ar + -1
	if 3 < uint64(as) {
		goto h
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto Y
	}
	at = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(at) {
		goto Z
	}
	au = at
aa:
	F = au
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	av = f + -1
	if 3 < uint64(av) {
		goto i
	}
	switch base.I32_wrap_i64(av) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto ab
	}
	aw = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aw) {
		goto ac
	}
	ax = aw
ad:
	G = ax
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674219512
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	ay = y + -1
	if 3 < uint64(ay) {
		goto j
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ae
	}
	az = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(az) {
		goto af
	}
	aA = az
ag:
	H = aA
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bJ
	b9 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b9
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	Fn10157(m, b+624, b+80, 127960, 2811768)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto k
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ah
	}
	aD = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aD) {
		goto ai
	}
	aE = aD
aj:
	I = aE
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aF = f + -1
	if 3 < uint64(aF) {
		goto l
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ak
	}
	aG = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aG) {
		goto al
	}
	aH = aG
am:
	J = aH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674226728
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aI = r + -1
	if 3 < uint64(aI) {
		goto m
	}
	switch base.I32_wrap_i64(aI) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto an
	}
	aJ = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aJ) {
		goto ao
	}
	aK = aJ
ap:
	K = aK
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto aq
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	Fn10004(m, l0, b+16, b)
	a = m.M
ar:
	m.G0 = b + 2768
	return
a:
	return
C:
	T = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	r = T
	g = float64(0)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto F
b:
	z = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
G:
	if base.F64_ge(k, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
as:
	bc = Fn9997(m, k)
	a = m.M
	z = bc
	goto o
H:
	aa = 9221120237041090560
	goto I
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
J:
	if base.F64_ge(c, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
at:
	bd = Fn9997(m, c)
	a = m.M
	A = bd
	goto p
K:
	ad = 9221120237041090560
	goto L
d:
	B = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
M:
	if base.F64_ge(j, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
au:
	be = Fn9997(m, j)
	a = m.M
	B = be
	goto q
N:
	ag = 9221120237041090560
	goto O
e:
	C = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
P:
	if base.F64_ge(l, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
av:
	bo = Fn9997(m, l)
	a = m.M
	C = bo
	goto r
Q:
	ak = 9221120237041090560
	goto R
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
S:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
aw:
	bp = Fn9997(m, c)
	a = m.M
	D = bp
	goto s
T:
	an = 9221120237041090560
	goto U
g:
	E = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
V:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
ax:
	bq = Fn9997(m, n)
	a = m.M
	E = bq
	goto t
W:
	aq = 9221120237041090560
	goto X
h:
	F = ar<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
Y:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ay:
	bA = Fn9997(m, o)
	a = m.M
	F = bA
	goto u
Z:
	au = 9221120237041090560
	goto aa
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
ab:
	if base.F64_ge(c, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
az:
	bB = Fn9997(m, c)
	a = m.M
	G = bB
	goto v
ac:
	ax = 9221120237041090560
	goto ad
j:
	H = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ae:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
aA:
	bC = Fn9997(m, i)
	a = m.M
	H = bC
	goto w
af:
	aA = 9221120237041090560
	goto ag
k:
	I = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ah:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aB:
	bM = Fn9997(m, p)
	a = m.M
	I = bM
	goto x
ai:
	aE = 9221120237041090560
	goto aj
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
ak:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aC:
	bN = Fn9997(m, c)
	a = m.M
	J = bN
	goto y
al:
	aH = 9221120237041090560
	goto am
m:
	K = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
an:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aD:
	bO = Fn9997(m, g)
	a = m.M
	K = bO
	goto z
ao:
	aK = 9221120237041090560
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto ar
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ao, b, ap, aq, v, c, k, ar, l, p, as, w, x, y, at, au int32
	var av, aw, z, ax, q, A, h, ay, az, B, aA, aB, C, i, D, aC int32
	var aD, aE, E, n, aF, o, r, aG, F, G, H, aH, aI, aJ, aK, aL int32
	var I, aM, aN, aO, s, J, f, aP, aQ, K, aR, aS, L, j, aT, aU int32
	var N, aV, aW, aX, aY, aZ, O, e, a0, P, a1, a2, Q, g, a3, a4 int32
	var R, a5, a6 int32
	var d, a7, a8, a9, ba, t, u, bb, bc, bd, be, bf, bg, S, bh, bi int64
	var bj, T, U, bk, bl, bm, bn, bo, V, W, bp, bq, br, X, Y, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, Z, aa, bC, bD, ab, ac, bE int64
	var bF, ad, bG, bH, ae, bI, bJ, bK, bL, bM, bN, bO, af, bP, bQ, bR int64
	var bS, bT, ag, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, ah, ai, b9, ca, cb, aj, cc, cd, ce, cf, cg, ak, ch, ci int64
	var cj, ck, cl, cm, al, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, am, an, cA, cB, cC, cD, cE, cF float64
	var cG, cH, cI, cJ, cK, cL float64
	ao = m.G0
	b = ao - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ap-(b+928)) < 131073 {
		goto b
	}
	Fn8678(m, b+928)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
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
	v = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 7 {
		goto h
	}
	k = v
i:
	if k == 0 {
		l = v
		goto j
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = ar
j:
	if l == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[44])))
	if int32(uint32(p)>>16) != l {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	w = c + as
	x = p & 65535
	y = x << 3
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a8
	ct = *(*float64)(unsafe.Add(a, uint32(w+y+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = ct
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	Fn10157(m, b+864, b+592, 881328, 5996400)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bg
	Fn9870(m, b+912, b+576, b+560, b+544)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aw != 7 {
		goto d
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cu) != 0 {
		goto d
	}
	z = c + l1
	S = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1120)))
	cv = *(*float64)(unsafe.Add(a, uint32(z)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = S
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	Fn10157(m, b+752, b+528, 487464, 5996472)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bj
	q = Fn10106(m, 0, 2)
	a = m.M
	A = 3
	Fn9120(m, b+848, A)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+848))
	h = c + base.I32_trunc_sat_f64_u(cw)
	ay = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ay)
	az = 1799
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = T
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	if B != 0 {
		goto l
	}
	aA = Fn10115(m, 881384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aA)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	Fn9394(m, b+752, b+512, 2595552, b+496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
m:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
	Fn10112(m, q, 0, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+q))) = 1
	C = 4
	Fn9120(m, b+832, C)
	a = m.M
	cx = *(*float64)(unsafe.Add(a, uint32(b)+832))
	i = c + base.I32_trunc_sat_f64_u(cx)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 122161091
	V = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4695817968125214720
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = V
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	if D != 0 {
		goto n
	}
	aC = Fn10115(m, 881424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aC)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = br
	Fn9394(m, b+752, b+464, 2595624, b+448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
o:
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bx
	Fn9876(m, b+752, b+432, b+416, b+400, b+384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
d:
	E = 0
	cy = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto p
	}
	n = E
q:
	if n == 0 {
		o = E
		goto r
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aF
r:
	if o == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[47])))
	if int32(uint32(r)>>16) != o {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	F = c + aG
	G = r & 65535
	H = G << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bz
	cz = *(*float64)(unsafe.Add(a, uint32(F+H+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = cz
s:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	Fn10157(m, b+880, b+352, 878728, 5996616)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bD
	Fn10157(m, b+752, b+336, 142488, 5996688)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ac
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	Fn9886(m, b+688, b+320, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(ad+-1) {
		goto t
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+688))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto f
	}
g:
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn10157(m, b+752, b+80, 142488, 5996904)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	cF = *(*float64)(unsafe.Add(a, uint32(l4)))
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	Fn10157(m, b+752, b+64, 97528, 5996976)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cc
	cG = *(*float64)(unsafe.Add(a, uint32(b)+848))
	O = 5
	Fn9120(m, b+752, O)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ce
	cH = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = c + base.I32_trunc_sat_f64_u(cH)
	cI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cI
	a0 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683231240046772224
	cf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cf)
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cJ
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = cG
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(O)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cF
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if P != 0 {
		goto u
	}
	a1 = Fn10115(m, 881616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(a1)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	ch = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cj
	Fn9394(m, b+752, b+48, 2595840, b+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
v:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cl
	Q = 3
	Fn9120(m, b+800, Q)
	a = m.M
	cK = *(*float64)(unsafe.Add(a, uint32(b)+800))
	g = c + base.I32_trunc_sat_f64_u(cK)
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693591388359491584
	cL = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cL
	cm = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(cm)
	a4 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if R != 0 {
		goto w
	}
	a5 = Fn10115(m, 881672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(a5)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = cp
	Fn9394(m, b+752, b+16, 2595912, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
x:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
y:
	m.G0 = b + 2976
	return
a:
	return
h:
	k = base.I32_trunc_sat_f64_u(cs)
	goto i
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	Fn9162(m, b+752, b+608, 873328, 5996328)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(B)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(D)
	goto o
p:
	n = base.I32_trunc_sat_f64_u(cy)
	goto q
e:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	Fn9162(m, b+752, b+368, 873328, 5996544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto s
f:
	I = c + l1
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1120)))
	cA = *(*float64)(unsafe.Add(a, uint32(I)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	bI = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bI
	Fn10157(m, b+752, b+272, 487464, 5996760)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bJ
	cB = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cB
	bK = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	Fn10157(m, b+816, b+256, 97528, 5996832)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	aO = Fn10129(m, b+240, 700752, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(aO)
	s = Fn10106(m, 0, 2)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(l5)))
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	J = 3
	Fn9120(m, b+784, J)
	a = m.M
	cD = *(*float64)(unsafe.Add(a, uint32(b)+784))
	f = c + base.I32_trunc_sat_f64_u(cD)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bO)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aP)
	aQ = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aQ)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cC
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if K != 0 {
		goto z
	}
	aR = Fn10115(m, 881536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(aR)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	bP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	Fn9394(m, b+752, b+224, 2595696, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
A:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	Fn10112(m, s, 0, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+s))) = 1
	L = 3
	Fn9120(m, b+768, L)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+768))
	j = c + base.I32_trunc_sat_f64_u(cE)
	aT = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aT)
	aU = 18439
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695818998917365760
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = base.F64_convert_i32_u(s)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if N != 0 {
		goto B
	}
	aV = Fn10115(m, 881576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aV)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ag
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	Fn9394(m, b+752, b+176, 2595768, b+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
C:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	Fn9876(m, b+752, b+144, b+128, b+112, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto y
t:
	if ad == 0 {
		goto g
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	aL = Fn10003(m, b+288)
	a = m.M
	if aL == 0 {
		goto g
	}
	goto f
z:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(K)
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(N)
	goto C
u:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(P)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(R)
	goto x
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, L, c, i, a1, j, z, a2, N, O, P, a3 int32
	var a4, A, a5, a6, a7, a8, Q, k, a9, l, B, ba, R, S, T, bb int32
	var bc, bd, be, bf, U, n, bg, o, C, bh, V, W, X, bi, bj, Y int32
	var p, bk, q, D, bl, Z, aa, ab, bm, bn, ac, bo, bp, ad, r, bq int32
	var s, E, br, ae, af, ag, bs, bt, bu, ah, t, bv, u, F, bw, ai int32
	var aj, ak, bx, by, bz, al, v, bA, w, G, bB, am, an, ao, bC, bD int32
	var bE int32
	var d, bF, bG, bH, bI, x, ap, e, bJ, bK, bL, bM, bN, aq, bO, bP int64
	var bQ, bR, bS, bT, bU, ar, as, bV, bW, at, bX, bY, bZ, b0, b1, b2 int64
	var au, av, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aw, ax, ay, az int64
	var cd, H, aA, aB, aC, ce, I, aD, aE, aF, aG, aH, cf, J, cg, ch int64
	var ci, cj, ck, cl, y, cm, cn, co, cp, cq, cr, cs, aI, ct, cu, cv int64
	var cw, cx, cy, aJ, aK, cz, cA, aL, cB, cC, cD, cE, cF, cG, aM, aN int64
	var cH, cI, aO int64
	var cJ, cK, f, g, aP, aQ, cL, aR, aS, cM, cN, cO, cP, h, K, cQ float64
	var aT, aU, cR, cS, aV, aW, cT, cU float64
	_ = bo
	aX = m.G0
	b = aX - 2656
	m.G0 = b
	if 33030144 <= uint32(b+560) {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aY-(b+560)) < 131073 {
		goto j
	}
	Fn8678(m, b+560)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
j:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4607182418800017408
z:
	L = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto A
	}
	i = L
B:
	if i == 0 {
		j = L
		goto C
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = a1
C:
	if j == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[52])))
	if int32(uint32(z)>>16) != j {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	N = c + a2
	O = z & 65535
	P = O << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bG
	cK = *(*float64)(unsafe.Add(a, uint32(N+P+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cK
D:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = x
	f = *(*float64)(unsafe.Add(a, uint32(b)+544))
	Fn10157(m, b+2640, b+384, 127256, 4020432)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bJ
	if e == 0 {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+544))
	A = base.I32_trunc_sat_f64_u(g)
	if e != 7 {
		goto E
	}
	if A == 0 {
		goto c
	}
E:
	if base.I32_wrap_i64(e) != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(c+A)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(a5)
G:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(aq+-1) {
		goto H
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto c
	}
I:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	as = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	Fn9913(m, b+528, b+336, b+320)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(at+-1) {
		goto J
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto l
	}
e:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b6
	Y = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b7 == 7 {
		goto K
	}
	p = Y
L:
	if p == 0 {
		q = Y
		goto M
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bk
M:
	if q == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[53])))
	if int32(uint32(D)>>16) != q {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	Z = c + bl
	aa = D & 65535
	ab = aa << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b8
	cP = *(*float64)(unsafe.Add(a, uint32(Z+ab+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cP
N:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cc
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 4607182418800017408
	ax = e + -1
	if 3 < uint64(ax) {
		goto f
	}
	switch base.I32_wrap_i64(ax) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto O
	}
	ay = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ay) {
		goto P
	}
	az = ay
Q:
	H = az
n:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = H
	aA = x + -1
	if 3 < uint64(aA) {
		goto g
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto R
	}
	aB = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aB) {
		goto S
	}
	aC = aB
T:
	I = aC
o:
	aD = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	h = *(*float64)(unsafe.Add(a, uint32(l3)))
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aF = aE + -1
	if 3 < uint64(aF) {
		goto h
	}
	switch base.I32_wrap_i64(aF) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto U
	}
	aG = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aG) {
		goto V
	}
	aH = aG
W:
	J = aH
p:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	ch = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	Fn9895(m, b+2640, b+224, b+208, b+192, 6, b+416)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if y != 1 {
		goto X
	}
	if base.F64_eq(K, float64(2)) != 0 {
		goto q
	}
	if base.F64_eq(K, float64(1)) != 0 {
		goto i
	}
b:
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aL+-1) {
		goto Y
	}
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto r
	}
d:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	m.G0 = b + 2656
	return
a:
	return
A:
	i = base.I32_trunc_sat_f64_u(cJ)
	goto B
k:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bI
	Fn9162(m, b+2640, b+400, 450648, 4020360)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto D
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4611686018427387904
	Q = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bQ == 7 {
		goto ab
	}
	k = Q
ac:
	if k == 0 {
		l = Q
		goto ad
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a9
ad:
	if l == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[54])))
	if int32(uint32(B)>>16) != l {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	R = c + ba
	S = B & 65535
	T = S << 3
	*(*int64)(unsafe.Add(a, uint32(R+T+B&65528)+8)) = 4611686018427387904
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))) = uint8(bb)
	goto d
F:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bL
	Fn9872(m, b+2640, b+368)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
	goto G
H:
	if aq == 0 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bP
	a7 = Fn10003(m, b+352)
	a = m.M
	if a7 != 0 {
		goto I
	}
	goto c
aa:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	k = base.I32_trunc_sat_f64_u(cL)
	goto ac
s:
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn9166(m, b+2640, b+16, 445048, b, 4020504, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
l:
	U = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 7 {
		goto ae
	}
	n = U
af:
	if n == 0 {
		o = U
		goto ag
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = bg
ag:
	if o == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[55])))
	if int32(uint32(C)>>16) != o {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	V = c + bh
	W = C & 65535
	X = W << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b0
	cN = *(*float64)(unsafe.Add(a, uint32(V+X+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cN
ah:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = au
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	Fn9881(m, b+2640, b+272, b+256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
J:
	if at == 0 {
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bf = Fn10003(m, b+304)
	a = m.M
	if bf == 0 {
		goto e
	}
	goto l
ae:
	n = base.I32_trunc_sat_f64_u(cM)
	goto af
t:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b2
	Fn9162(m, b+2640, b+288, 444304, 4020576)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto ah
K:
	p = base.I32_trunc_sat_f64_u(cO)
	goto L
m:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn9162(m, b+2640, b+240, 451456, 4020648)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto N
f:
	H = e<<43 | base.I64_extend_i32_u(A) | -2251799813685248
	goto n
O:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	cd = Fn9997(m, g)
	a = m.M
	H = cd
	goto n
P:
	az = 9221120237041090560
	goto Q
g:
	I = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
R:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	ce = Fn9997(m, f)
	a = m.M
	I = ce
	goto o
S:
	aC = 9221120237041090560
	goto T
h:
	J = aE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto p
U:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	cf = Fn9997(m, h)
	a = m.M
	J = cf
	goto p
V:
	aH = 9221120237041090560
	goto W
i:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(aI+-1) {
		goto al
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto u
	}
	goto b
q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bp == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = 4611686018427387904
	ad = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cm == 7 {
		goto am
	}
	r = ad
an:
	if r == 0 {
		s = ad
		goto ao
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bq
ao:
	if s == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[56])))
	if int32(uint32(E)>>16) != s {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ae = c + br
	af = E & 65535
	ag = af << 3
	*(*int64)(unsafe.Add(a, uint32(ae+ag+E&65528)+8)) = 4611686018427387904
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))) = uint8(bs)
ap:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cs
	goto i
X:
	ac = base.I32_trunc_sat_f64_u(K)
	bo = base.B2i32(base.I32_wrap_i64(y) != 1)
	if base.I32_wrap_i64(y) != 1 {
		goto aq
	}
	if ac == 2 {
		goto q
	}
aq:
	if base.I32_wrap_i64(y) != 1 {
		goto b
	}
	if ac == 1 {
		goto i
	}
	goto b
am:
	r = base.I32_trunc_sat_f64_u(cQ)
	goto an
v:
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	Fn9166(m, b+2640, b+176, 445048, b+160, 4020720, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto ap
u:
	ah = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cv == 7 {
		goto ar
	}
	t = ah
as:
	if t == 0 {
		u = ah
		goto at
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = bv
at:
	if u == 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[57])))
	if int32(uint32(F)>>16) != u {
		goto w
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	ai = c + bw
	aj = F & 65535
	ak = aj << 3
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cw
	cS = *(*float64)(unsafe.Add(a, uint32(ai+ak+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cS
au:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aJ
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	Fn9881(m, b+2640, b+112, b+96)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
al:
	if aI == 0 {
		goto b
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	bu = Fn10003(m, b+144)
	a = m.M
	if bu == 0 {
		goto b
	}
	goto u
ar:
	t = base.I32_trunc_sat_f64_u(cR)
	goto as
w:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cy
	Fn9162(m, b+2640, b+128, 444040, 4020792)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto au
r:
	al = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cD == 7 {
		goto av
	}
	v = al
aw:
	if v == 0 {
		w = al
		goto ax
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = bA
ax:
	if w == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[58])))
	if int32(uint32(G)>>16) != w {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	am = c + bB
	an = G & 65535
	ao = an << 3
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cE
	cU = *(*float64)(unsafe.Add(a, uint32(am+ao+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = cU
y:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cI
	Fn9881(m, b+2640, b+48, b+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
Y:
	if aL == 0 {
		goto d
	}
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	bz = Fn10003(m, b+80)
	a = m.M
	if bz == 0 {
		goto d
	}
	goto r
av:
	v = base.I32_trunc_sat_f64_u(cT)
	goto aw
x:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	Fn9162(m, b+2640, b+64, 444320, 4020864)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto y
	goto y
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, az, f, cW, cX, cY, cZ, bi, bj, bk, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, bl, da, db, bm, dc, dd, de, df, bn, dg, dh, bo int64
	var bp, bq, di, br, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, bs, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, bt, dD, dE, dF, dG, bu, dH int64
	var dI, bv, k, bw, dJ, dK, dL, dM, dN, bx, dO, dP, dQ, dR, by, dS int64
	var dT, dU, dV, bz, dW, dX, bA, l, bB, dY, dZ, d0, d1, d2, bC, d3 int64
	var d4, d5, d6, H int64
	var d7, b, aA, d8, d9, ea, eb, c, bD, aB, bE, bF, ec, bG, Y, ed int32
	var Z, aa, bH, I, bI, bJ, J, aC, ee, aD, aE, ef, bK, g, bL, bM int32
	var aF, bN, bO, bP, bQ, ab, bR, bS, ac, eg, r, K, eh, ei, ej, aG int32
	var ek, ad, aH, s, el, em, en, eo, ep, aI, eq, er, es, et, bT, ae int32
	var aJ, t, eu, ev, ew, ex, ey, u, L, ez, eA, eB, aK, eC, af, aL int32
	var v, eD, eE, eF, eG, eH, aM, eI, eJ, eK, eL, N, bU, ag, aN, aO int32
	var bV, w, eM, aP, bW, eN, bX, bY, ah, eO, bZ, b0, eP, b1, ai, eQ int32
	var aj, ak, b2, O, b3, b4, P, aQ, eR, aR, aS, eS, b5, aT, eT, b6 int32
	var aU, x, b7, b8, eU, y, Q, eV, eW, eX, aV, eY, b9, aW, al, eZ int32
	var e0, ca, e1, e2, e3, e4, cb, cc, aX, am, e5, e6, e7, cd, e8, z int32
	var R, e9, fa, fb, aY, fc, ce, aZ, an, fd, fe, cf, ff, fg, fh, fi int32
	var A, cg, ch, a0, n, S, ci, o, T, fj, fk, fl, cj, fm, ck, a1 int32
	var ao, cl, cm, fn, fo, cn, co, cp, fp, B, U, fq, fr, fs, a2, ft int32
	var cq, a3, ap, fu, fv, cr, fw, fx, fy, fz, cs, ct, a4, aq, fA, fB int32
	var fC, cu, fD, C, V, fE, fF, fG, a5, fH, cv, a6, ar, fI, fJ, cw int32
	var fK, fL, fM, fN, D, cx, cy, a7, a8, cz, as, p, E, a9, ba, cA int32
	var fO, cB, cC, q, F, fP, fQ, fR, cD, fS, cE, bb, W, fT, bc, bd int32
	var cF, fU, cG, cH, cI, cJ int32
	var fV, d, cK, fW, at, fX, au, h, i, G, be, bf, cL, cM, bg, fY float64
	var av, fZ, aw, j, cN, bh, cO, cP, cQ, cR, ax, f0, cS, cT, cU, ay float64
	var f1, f2, cV, X float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ei, eq, et, eA, eI, eL, eW, e1, e4, fa, ff, fi, fr, fw, fz, fF
	_, _ = fK, fN
	e = 0
	d7 = m.G0
	b = d7 - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if az == e {
		goto r
	}
	if az != 7 {
		goto S
	}
	fV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fV) == 0 {
		goto r
	}
S:
	aA = base.I32_wrap_i64(az)
	if uint32(aA+-1) < 2 {
		goto s
	}
	if aA == 195 {
		goto s
	}
	if aA != 67 {
		goto T
	}
s:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cX
	Fn8968(m, b+336, b+272, b+256, b+240)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
U:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn9188(m, b+448, b+224)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = 4676504427908038656
	d = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ea == 0 {
		goto V
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if c0&4294967167 != 67 {
		goto W
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c2
X:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c6
V:
	cK = float64(0)
	if base.F64_eq(d, cK) != 0 {
		H = bk
		X = cK
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto Y
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = *(*float64)(unsafe.Add(a, uint32(b)+432))
	bD = base.I32_trunc_sat_f64_u(fW)
	aB = c + bD
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bE != -1 {
		g = bE
		goto Z
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	bF = b + 192
	at = float64(0)
	ec = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	fX = *(*float64)(unsafe.Add(a, uint32(bF)))
	Y = bG + base.I32_trunc_sat_f64_u(fX)
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(bG+(ed-Z)+-4)))
	if aa < ec {
		h = at
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if -1 < bH {
		aE = bH
		goto t
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	I = base.I32_wrap_i64(c9)
	if 83 <= I {
		goto aa
	}
	J = 1
f:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if -1 < aC {
		goto ab
	}
	if aa < Z {
		h = at
		goto c
	}
	au = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aa-Z), base.F64_convert_i32_u(J)))
	if base.F64_gt(au, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(au, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aD = base.I32_trunc_sat_f64_s(au)
ac:
	if aD < 0 {
		h = at
		goto c
	}
	aE = aD
t:
	h = base.F64_convert_i32_u(aE)
c:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto v
	}
	bK = base.I32_trunc_sat_f64_s(h)
ad:
	g = bK
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	if base.F64_gt(d, float64(1)) != 0 {
		goto ae
	}
	i = float64(0)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = i
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aF = base.I32_trunc_sat_f64_s(i)
ag:
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+440)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bP = base.I32_trunc_sat_f64_s(d)
ah:
	bQ = 0
	ab = Fn10106(m, bQ, bP)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(ab)
	G = base.F64_mul(d, float64(4))
	if base.F64_gt(G, float64(-2.147483649e+09)) == bQ {
		goto y
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ac = base.I32_trunc_sat_f64_s(G)
ai:
	if uint32(ac) < 8193 {
		goto aj
	}
	eg = m.G0
	r = eg - 32
	m.G0 = r
	K = ac
z:
	eh = *(*int32)(unsafe.Add(a, _consts[59]))
	if eh != 0 {
		goto ak
	}
	Fn10023(m)
	a = m.M
	goto z
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(l0))) = X
	m.G0 = b + 464
	return
al:
	cn = x << 1
	co = cn + 6
	if uint32(co) < 8193 {
		goto am
	}
	cp = 67
	fp = m.G0
	B = fp - 32
	m.G0 = B
	U = co
A:
	fq = *(*int32)(unsafe.Add(a, _consts[59]))
	if fq != 0 {
		goto an
	}
	Fn10023(m)
	a = m.M
	goto A
r:
	Fn10017(m, 42, 4816)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	goto U
a:
	return
W:
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c4
	Fn9072(m, b+448, b+208)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto X
Y:
	Fn10017(m, 45, 45640)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if !(85 <= uint32(I)) {
		J = 2
		goto f
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto f
	}
	if I == 90 {
		goto ao
	}
	bI = 8
ap:
	if I == 89 {
		goto aq
	}
	bJ = bI
ar:
	J = bJ
	goto f
ao:
	bI = 4
	goto ap
aq:
	bJ = 2
	goto ar
u:
	ee = Fn10005(m, au)
	a = m.M
	aD = ee
	goto ac
ab:
	if aC*J+Z <= aa {
		aE = aC
		goto t
	}
	h = at
	goto c
v:
	ef = Fn10005(m, h)
	a = m.M
	bK = ef
	goto ad
ae:
	i = base.F64_mul(base.F64_add(d, float64(-1)), base.F64_convert_i32_s(g))
	goto af
w:
	if base.F64_lt(i, float64(0)) != 0 {
		goto as
	}
	bL = 2147483647
at:
	if base.F64_ne(i, i) != 0 {
		goto au
	}
	bM = bL
av:
	aF = bM
	goto ag
as:
	bL = -2147483648
	goto at
au:
	bM = 0
	goto av
x:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aw
	}
	bN = 2147483647
ax:
	if base.F64_ne(d, d) != 0 {
		goto ay
	}
	bO = bN
az:
	bP = bO
	goto ah
aw:
	bN = -2147483648
	goto ax
ay:
	bO = 0
	goto az
y:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aA
	}
	bR = 2147483647
aB:
	if base.F64_ne(G, G) != 0 {
		goto aC
	}
	bS = bR
aD:
	ac = bS
	goto ai
aA:
	bR = -2147483648
	goto aB
aC:
	bS = 0
	goto aD
d:
	if bl == 195 {
		goto aE
	}
	be = float64(0)
aF:
	bU = 2147483647
	if uint32(N) < uint32(bU) {
		goto aG
	}
	ag = bU
aH:
	if base.F64_gt(d, float64(0)) == 0 {
		x = aF
		cP = be
		goto aI
	}
	aN = 0
	aO = aF
	bf = be
	cL = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = cL
	bo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	di = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	bV = aN + 1
	if bV < aN {
		goto aK
	}
	w = bV
aL:
	Fn9193(m, b+448, b+176, b+160)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+456))
	aP = base.I32_wrap_i64(br)
	if aP == 0 {
		goto B
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bW = 0
	if base.B2i32(base.I32_trunc_sat_f64_u(cM) != bW)|base.B2i32(aP != 7) == bW {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cM
	if aP&-129 != 67 {
		goto aM
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
aN:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = do
	bX = w + -1
	bg = base.F64_convert_i32_s(bX)
	if 0 < w {
		ah = bX
		goto aO
	}
	if base.F64_gt(bg, float64(0)) != 0 {
		goto aP
	}
	bY = 0
aQ:
	ah = bY
aO:
	if 2147483646 < uint32(ah) {
		goto C
	}
	if base.F64_ne(bg, base.F64_convert_i32_u(ah)) != 0 {
		goto C
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	Fn10112(m, ab, ah, b+80)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ds
aR:
	fY = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fY))))
	if bZ != -1 {
		aT = bZ
		goto aS
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dz
	b0 = b + 64
	av = float64(0)
	eP = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	fZ = *(*float64)(unsafe.Add(a, uint32(b0)))
	ai = b1 + base.I32_trunc_sat_f64_u(fZ)
	eQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(b1+(eQ-aj)+-4)))
	if ak < eP {
		j = av
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if -1 < b2 {
		aS = b2
		goto D
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	O = base.I32_wrap_i64(dA)
	if 83 <= O {
		goto aT
	}
	P = 1
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < aQ {
		goto aU
	}
	if ak < aj {
		j = av
		goto e
	}
	aw = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(P)))
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto E
	}
	aR = base.I32_trunc_sat_f64_s(aw)
aV:
	if aR < 0 {
		j = av
		goto e
	}
	aS = aR
D:
	j = base.F64_convert_i32_u(aS)
e:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto F
	}
	b5 = base.I32_trunc_sat_f64_s(j)
aW:
	aT = b5
aS:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if eT == 195 {
		goto aX
	}
	cN = float64(0)
aY:
	b6 = aT
	aU = aT + aO
	bh = cN
aZ:
	*(*int32)(unsafe.Add(a, uint32(c+ag+w<<2+-4))) = b6
	cO = base.F64_convert_i32_s(w)
	if base.F64_gt(d, cO) != 0 {
		aN = w
		aO = aU
		bf = bh
		cL = cO
		goto aJ
	}
	x = aU
	cP = bh
aI:
	if base.F64_eq(cP, float64(0)) != 0 {
		goto al
	}
	b7 = x + 6
	if uint32(b7) < 8193 {
		goto a0
	}
	b8 = 195
	eU = m.G0
	y = eU - 32
	m.G0 = y
	Q = b7
G:
	eV = *(*int32)(unsafe.Add(a, _consts[59]))
	if eV != 0 {
		goto a1
	}
	Fn10023(m)
	a = m.M
	goto G
aj:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[60]))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<1)+uint32(_consts[61]))))
	aJ = bT * 12
	t = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62])))
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63])))
	if uint32(eu) <= uint32(t) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[62]))) = t + ae
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[64]))
	ex = 254
	*(*uint8)(unsafe.Add(a, uint32(ew+int32(uint32(t)>>4)))) = uint8(ex)
	if ae == ev {
		N = t
		goto d
	}
	base.MemoryFill(m, c+t, int32(0), ae)
	N = t
	goto d
a3:
	N = aI
	goto d
a4:
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = er
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	dd = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(dd) >> 20)
	es = *(*int32)(unsafe.Add(a, _consts[67]))
	et = Fn9991(m, es, 33555012, r)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = r + 32
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[62]))) = s + ad
	em = *(*int32)(unsafe.Add(a, _consts[64]))
	en = -2
	*(*uint8)(unsafe.Add(a, uint32(em+int32(uint32(s)>>4)))) = uint8(en)
	if ad == 0 {
		aI = s
		goto h
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ep+s, eo, ad)
	aI = s
	goto h
ak:
	ei = 0
	da = *(*int64)(unsafe.Add(a, _consts[68]))
	db = *(*int64)(unsafe.Add(a, _consts[69]))
	bm = da + db
	dc = Fn10050(m)
	a = m.M
	if bm < dc {
		goto a6
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bm)
	a = m.M
a6:
	if !(uint32(K) < 8193) {
		ej = Fn10052(m, K, 0)
		a = m.M
		aI = ej
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[60]))))
	ek = Fn10048(m, aG)
	a = m.M
	if ek == 0 {
		goto a4
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[61]))))
	aH = aG * 12
	s = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[62])))
	el = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[63])))
	if uint32(el) <= uint32(s) {
		K = ad
		goto z
	}
	goto a5
a2:
	ey = m.G0
	u = ey - 32
	m.G0 = u
	L = ae
H:
	ez = *(*int32)(unsafe.Add(a, _consts[59]))
	if ez != 0 {
		goto a7
	}
	Fn10023(m)
	a = m.M
	goto H
a8:
	N = aM
	goto d
a9:
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = eJ
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	dh = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(dh) >> 20)
	eK = *(*int32)(unsafe.Add(a, _consts[67]))
	eL = Fn9991(m, eK, 33555012, u)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = u + 32
	goto a8
ba:
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[62]))) = v + af
	eE = *(*int32)(unsafe.Add(a, _consts[64]))
	eF = -2
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(v)>>4)))) = uint8(eF)
	if af == 0 {
		aM = v
		goto i
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eH+v, eG, af)
	aM = v
	goto i
a7:
	eA = 0
	de = *(*int64)(unsafe.Add(a, _consts[68]))
	df = *(*int64)(unsafe.Add(a, _consts[69]))
	bn = de + df
	dg = Fn10050(m)
	a = m.M
	if bn < dg {
		goto bb
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bn)
	a = m.M
bb:
	if !(uint32(L) < 8193) {
		eB = Fn10052(m, L, 0)
		a = m.M
		aM = eB
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[60]))))
	eC = Fn10048(m, aK)
	a = m.M
	if eC == 0 {
		goto a9
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[61]))))
	aL = aK * 12
	v = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[62])))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[63])))
	if uint32(eD) <= uint32(v) {
		L = af
		goto H
	}
	goto ba
aE:
	be = float64(1)
	goto aF
aG:
	ag = N
	goto aH
aK:
	w = 2147483647
	goto aL
B:
	b6 = 0
	aU = aO
	bh = bf
	goto aZ
aM:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	Fn9072(m, b+336, b+144)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto aN
aP:
	bY = -1
	goto aQ
C:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bg
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bs
	dt = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	dv = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dx
	Fn9292(m, b+400, b+128, b+112, b+96)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aR
aT:
	if !(85 <= uint32(O)) {
		P = 2
		goto g
	}
	if !(87 <= uint32(O)) {
		P = 4
		goto g
	}
	if O == 90 {
		goto bc
	}
	b3 = 8
bd:
	if O == 89 {
		goto be
	}
	b4 = b3
bf:
	P = b4
	goto g
bc:
	b3 = 4
	goto bd
be:
	b4 = 2
	goto bf
E:
	eR = Fn10005(m, aw)
	a = m.M
	aR = eR
	goto aV
aU:
	if aQ*P+aj <= ak {
		aS = aQ
		goto D
	}
	j = av
	goto e
F:
	eS = Fn10005(m, j)
	a = m.M
	b5 = eS
	goto aW
aX:
	cN = bf
	goto aY
j:
	*(*int32)(unsafe.Add(a, uint32(c+A))) = x
	cQ = float64(0)
	cR = base.F64_convert_i32_u(A)
	bv = 195
	if base.F64_gt(d, cQ) == 0 {
		H = bv
		X = cR
		goto b
	}
	cg = 2147483647
	if uint32(A) < uint32(cg) {
		goto bg
	}
	ch = cg
bh:
	a0 = c + ab
	n = 0
	S = ch
	ax = cQ
bi:
	if n < 1 {
		goto bj
	}
	if g == 0 {
		goto bk
	}
	base.MemoryCopy(m, c+S+4, aB+4, g)
bk:
	o = n
	T = S + g
I:
	if 2147483646 < uint32(o) {
		goto J
	}
	if base.F64_ne(ax, base.F64_convert_i32_u(o)) != 0 {
		goto J
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(fj) <= uint32(o) {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(fk) <= uint32(o) {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+fl+o<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
l:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
bm:
	ck = n + 1
	if ck < n {
		goto bn
	}
	a1 = ck
bo:
	ao = *(*int32)(unsafe.Add(a, uint32(c+ag+n<<2)))
	if ao == 0 {
		cm = T
		goto bp
	}
	if ao == 0 {
		goto bq
	}
	cl = 4
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	base.MemoryCopy(m, c+T+cl, c+base.I32_trunc_sat_f64_u(f0)+cl, ao)
bq:
	cm = ao + T
bp:
	cS = base.F64_convert_i32_s(a1)
	if base.F64_gt(d, cS) != 0 {
		n = a1
		S = cm
		ax = cS
		goto bi
	}
	H = bv
	X = cR
	goto b
a0:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[60]))))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb<<1)+uint32(_consts[61]))))
	aX = cb * 12
	am = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[62])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[63])))
	if uint32(e5) <= uint32(am) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[62]))) = am + cc
	e6 = *(*int32)(unsafe.Add(a, _consts[64]))
	e7 = 195
	*(*uint8)(unsafe.Add(a, uint32(e6+int32(uint32(am)>>4)))) = uint8(e7)
	A = am
	goto j
bs:
	A = ca
	goto j
bt:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = e2
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	dE = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(dE) >> 20)
	e3 = *(*int32)(unsafe.Add(a, _consts[67]))
	e4 = Fn9991(m, e3, 33555012, y)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = y + 32
	goto bs
bu:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62]))) = al + b9
	e0 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(e0+int32(uint32(al)>>4)))) = uint8(b8)
	ca = al
	goto K
a1:
	eW = 0
	dB = *(*int64)(unsafe.Add(a, _consts[68]))
	dC = *(*int64)(unsafe.Add(a, _consts[69]))
	bt = dB + dC
	dD = Fn10050(m)
	a = m.M
	if bt < dD {
		goto bv
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bt)
	a = m.M
bv:
	if !(uint32(Q) < 8193) {
		eX = Fn10052(m, Q, b8)
		a = m.M
		ca = eX
		goto K
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[60]))))
	eY = Fn10048(m, aV)
	a = m.M
	if eY == 0 {
		goto bt
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[61]))))
	aW = aV * 12
	al = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[63])))
	if uint32(eZ) <= uint32(al) {
		Q = b9
		goto G
	}
	goto bu
br:
	cd = 195
	e8 = m.G0
	z = e8 - 32
	m.G0 = z
	R = cc
L:
	e9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if e9 != 0 {
		goto bw
	}
	Fn10023(m)
	a = m.M
	goto L
bx:
	A = cf
	goto j
by:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = fg
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	dI = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(dI) >> 20)
	fh = *(*int32)(unsafe.Add(a, _consts[67]))
	fi = Fn9991(m, fh, 33555012, z)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.G0 = z + 32
	goto bx
bz:
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[62]))) = an + ce
	fe = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(fe+int32(uint32(an)>>4)))) = uint8(cd)
	cf = an
	goto M
bw:
	fa = 0
	dF = *(*int64)(unsafe.Add(a, _consts[68]))
	dG = *(*int64)(unsafe.Add(a, _consts[69]))
	bu = dF + dG
	dH = Fn10050(m)
	a = m.M
	if bu < dH {
		goto bA
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bu)
	a = m.M
bA:
	if !(uint32(R) < 8193) {
		fb = Fn10052(m, R, cd)
		a = m.M
		cf = fb
		goto M
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[60]))))
	fc = Fn10048(m, aY)
	a = m.M
	if fc == 0 {
		goto by
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[61]))))
	aZ = aY * 12
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[62])))
	fd = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[63])))
	if uint32(fd) <= uint32(an) {
		R = ce
		goto L
	}
	goto bz
bg:
	ch = A
	goto bh
bj:
	if -1 < n {
		o = 0
		T = S
		goto I
	}
	if base.F64_gt(ax, float64(0)) != 0 {
		goto bB
	}
	ci = 0
bC:
	o = ci
	T = S
	goto I
bB:
	ci = -1
	goto bC
k:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bx
	goto l
J:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ax
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bw
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	dL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = dL
	Fn9290(m, b+448, b+16, b)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	goto bm
bl:
	if k&4398046511104 != 0 {
		cj = b + 448
		*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
bn:
	a1 = 2147483647
	goto bo
m:
	*(*int32)(unsafe.Add(a, uint32(c+D))) = x
	cT = float64(0)
	cU = base.F64_convert_i32_u(D)
	bA = 67
	if base.F64_gt(d, cT) == 0 {
		H = bA
		X = cU
		goto b
	}
	cx = 2147483647
	if uint32(D) < uint32(cx) {
		goto bD
	}
	cy = cx
bE:
	a7 = c + ab
	a8 = g << 1
	cz = 4
	as = c + cz
	ay = cT
	p = 0
	E = cy
bF:
	if p < 1 {
		goto bG
	}
	if bl != 195 {
		goto bH
	}
	if g < 1 {
		goto n
	}
	a9 = as + E
	ba = as + bD
	cA = g
bI:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(fO)
	cB = cA + -1
	if cB != 0 {
		a9 = a9 + 2
		ba = ba + 1
		cA = cB
		goto bI
	}
n:
	q = p
	F = E + a8
N:
	if 2147483646 < uint32(q) {
		goto O
	}
	if base.F64_ne(ay, base.F64_convert_i32_u(q)) != 0 {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(fP) <= uint32(q) {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(fQ) <= uint32(q) {
		goto o
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+fR+q<<3)))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = l
p:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d4
bK:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d6
	cE = p + 1
	if cE < p {
		goto bL
	}
	bb = cE
bM:
	W = *(*int32)(unsafe.Add(a, uint32(c+ag+p<<2)))
	if W == 0 {
		cJ = F
		goto bN
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if fT != 195 {
		goto bO
	}
	if W < 1 {
		goto q
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bc = as + F
	bd = as + base.I32_trunc_sat_f64_u(f1)
	cF = W
bP:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(fU)
	cG = cF + -1
	if cG != 0 {
		bc = bc + 2
		bd = bd + 1
		cF = cG
		goto bP
	}
q:
	cJ = W<<1 + F
bN:
	cV = base.F64_convert_i32_s(bb)
	if base.F64_gt(d, cV) != 0 {
		ay = cV
		p = bb
		E = cJ
		goto bF
	}
	H = bA
	X = cU
	goto b
am:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cn+13)>>3))+uint32(_consts[60]))))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1)+uint32(_consts[61]))))
	a4 = cs * 12
	aq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[62])))
	fA = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[63])))
	if uint32(fA) <= uint32(aq) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[62]))) = aq + ct
	fB = *(*int32)(unsafe.Add(a, _consts[64]))
	fC = 67
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(aq)>>4)))) = uint8(fC)
	D = aq
	goto m
bR:
	D = cr
	goto m
bS:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = fx
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	dT = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(dT) >> 20)
	fy = *(*int32)(unsafe.Add(a, _consts[67]))
	fz = Fn9991(m, fy, 33555012, B)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = B + 32
	goto bR
bT:
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[62]))) = ap + cq
	fv = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(ap)>>4)))) = uint8(cp)
	cr = ap
	goto P
an:
	fr = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[68]))
	dR = *(*int64)(unsafe.Add(a, _consts[69]))
	by = dQ + dR
	dS = Fn10050(m)
	a = m.M
	if by < dS {
		goto bU
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, by)
	a = m.M
bU:
	if !(uint32(U) < 8193) {
		fs = Fn10052(m, U, cp)
		a = m.M
		cr = fs
		goto P
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[60]))))
	ft = Fn10048(m, a2)
	a = m.M
	if ft == 0 {
		goto bS
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(a2<<1)+uint32(_consts[61]))))
	a3 = a2 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[62])))
	fu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[63])))
	if uint32(fu) <= uint32(ap) {
		U = cq
		goto A
	}
	goto bT
bQ:
	cu = 67
	fD = m.G0
	C = fD - 32
	m.G0 = C
	V = ct
Q:
	fE = *(*int32)(unsafe.Add(a, _consts[59]))
	if fE != 0 {
		goto bV
	}
	Fn10023(m)
	a = m.M
	goto Q
bW:
	D = cw
	goto m
bX:
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = fL
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	dX = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(dX) >> 20)
	fM = *(*int32)(unsafe.Add(a, _consts[67]))
	fN = Fn9991(m, fM, 33555012, C)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = C + 32
	goto bW
bY:
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62]))) = ar + cv
	fJ = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*uint8)(unsafe.Add(a, uint32(fJ+int32(uint32(ar)>>4)))) = uint8(cu)
	cw = ar
	goto R
bV:
	fF = 0
	dU = *(*int64)(unsafe.Add(a, _consts[68]))
	dV = *(*int64)(unsafe.Add(a, _consts[69]))
	bz = dU + dV
	dW = Fn10050(m)
	a = m.M
	if bz < dW {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	Fn10051(m, bz)
	a = m.M
bZ:
	if !(uint32(V) < 8193) {
		fG = Fn10052(m, V, cu)
		a = m.M
		cw = fG
		goto R
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[60]))))
	fH = Fn10048(m, a5)
	a = m.M
	if fH == 0 {
		goto bX
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[61]))))
	a6 = a5 * 12
	ar = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[62])))
	fI = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[63])))
	if uint32(fI) <= uint32(ar) {
		V = cv
		goto Q
	}
	goto bY
bD:
	cy = D
	goto bE
bG:
	if -1 < p {
		q = 0
		F = E
		goto N
	}
	if base.F64_gt(ay, float64(0)) != 0 {
		goto b0
	}
	cC = 0
b1:
	q = cC
	F = E
	goto N
bH:
	if a8 == 0 {
		goto n
	}
	base.MemoryCopy(m, c+E+4, aB+cz, a8)
	goto n
b0:
	cC = -1
	goto b1
o:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	goto p
O:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ay
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	dY = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d0
	Fn9290(m, b+448, b+48, b+32)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	goto bK
bJ:
	if l&4398046511104 != 0 {
		cD = b + 448
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
bL:
	bb = 2147483647
	goto bM
bO:
	cH = W << 1
	if cH == 0 {
		goto q
	}
	cI = 4
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	base.MemoryCopy(m, c+F+cI, c+base.I32_trunc_sat_f64_u(f2)+cI, cH)
	goto q
}
func Fn9726(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ap, a, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, i, a4, a5, j, a6 int32
	var c, k, a7, a8, a9, ba, bb, bc, bd, l, be, bf, bg, bh, n, o int64
	var bi, bj, p, h, bk, bl, q, bm, bn, r, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, s, by, bz, t, bA, bB, u, d, v, bC, bD, w int64
	var bE, bF, bG, bH, bI, bJ, x, y, bK, bL, z, bM, bN, bO, bP, bQ int64
	var bR, A, B, bS, bT, C, bU, bV, e, D, bW, bX, E, bY, bZ, F int64
	var b0, b1, G, H, b2, b3, I, J, K, b4, b5, L, f, N, b6, b7 int64
	var O, b8, b9, ca, cb, cc, cd, ce, P, Q, cf, cg, R, ch, ci, cj int64
	var ck, cl, S, cm, cn, co, cp, cq, T, U, V, W, cr, cs, ct, cu int64
	var cv, cw, X int64
	var cx, Y, Z, aa, ab, cy, ac, ad, ae, af, cz, cA, cB, cC, ag, ah float64
	var ai, aj, ak, al, cD, g, cE, cF, cG, am, an, ao float64
	ap = m.G0
	a = ap - 3136
	m.G0 = a
	if 33030144 <= uint32(a+1072) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(aq-(a+1072)) < 131073 {
		goto j
	}
	Fn8678(m, a+1072)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	a7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	Fn9878(m, a+1056, a+752, a+736)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ba
	at = Fn10129(m, a+720, 6352, 1)
	b = m.M
	if at != 0 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bc
	au = Fn10129(m, a+704, 1110520, 1)
	b = m.M
	if au != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4697866839324098560
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	l = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = l
	if bd&4294967167 != l {
		goto n
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bh
	av = Fn10130(m, a+688, a+672)
	b = m.M
	if av != 0 {
		goto c
	}
n:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
d:
	m.G0 = a + 3136
	return
a:
	return
c:
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = o
	bi = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = n
	Fn9877(m, a+1040, a+656, a+640)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = p
	h = int64(*(*uint32)(unsafe.Add(b, uint32(a)+1048)))
	if h != 72 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(b, _consts[0]))
	cx = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	ay = *(*int32)(unsafe.Add(b, uint32(ax+base.I32_trunc_sat_f64_u(cx))))
	Z = base.F64_convert_i32_u(ay)
p:
	if base.F64_eq(Z, float64(2)) != 0 {
		goto k
	}
e:
	if h != 72 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(b, _consts[0]))
	cy = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	aF = *(*int32)(unsafe.Add(b, uint32(aE+base.I32_trunc_sat_f64_u(cy))))
	ad = base.F64_convert_i32_u(aF)
q:
	if base.F64_eq(ad, float64(4)) != 0 {
		goto l
	}
g:
	if h != 72 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(b, _consts[0]))
	cC = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	aO = *(*int32)(unsafe.Add(b, uint32(aN+base.I32_trunc_sat_f64_u(cC))))
	ah = base.F64_convert_i32_u(aO)
r:
	if base.F64_eq(ah, float64(5)) != 0 {
		goto m
	}
b:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(b, uint32(l0))) = X
	goto d
i:
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4627167142146473984
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = S
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if cm != S {
		goto s
	}
	cE = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	i = base.F64_gt(cE, float64(23))
t:
	if i != 0 {
		goto u
	}
	if base.F64_gt(g, float64(59)) == 0 {
		goto v
	}
u:
	T = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(b, uint32(l0))) = T
	goto d
m:
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = B
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bT
	C = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = B
	Fn9878(m, a+896, a+384, a+368)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bV
	aR = Fn10129(m, a+352, 1103040, 1)
	b = m.M
	if aR == 0 {
		goto b
	}
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	D = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = e
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bX
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	Fn9874(m, a+1008, a+336, a+320, a+304)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bZ
	Fn9687(m, a+3120, a+288)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(F+-1) {
		goto w
	}
	ai = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) != 1 {
		goto b
	}
x:
	G = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = G
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = H
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	Fn9877(m, a+3120, a+256, a+240)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = I
	Fn9687(m, a+3120, a+224)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(K+-1) {
		goto y
	}
	ak = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto b
	}
z:
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = L
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f
	N = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = f
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn9874(m, a+3120, a+192, a+176, a+160)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = O
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = b8
	if base.I32_wrap_i64(O) != 1 {
		goto A
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = ca
B:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ce
	P = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = P
	Q = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Q
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Q
	Fn9877(m, a+3120, a+128, a+112)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = R
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ch
	if base.I32_wrap_i64(R) != 1 {
		goto C
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = cj
D:
	cD = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	g = cD
	goto i
E:
	if base.I32_wrap_i64(A) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ag) != 5 {
		goto b
	}
	goto m
h:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bR
	Fn9872(m, a+3120, a+400)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	A = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if A != 1 {
		goto E
	}
	ah = ag
	goto r
l:
	by = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bz
	Fn9687(m, a+3120, a+544)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(t+-1) {
		goto F
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto g
	}
G:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = u
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = d
	v = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = d
	Fn9874(m, a+3120, a+512, a+496, a+480)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	cz = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	w = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = w
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = cz
	if base.I32_wrap_i64(w) != 1 {
		goto H
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bF
I:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bJ
	x = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = y
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = y
	Fn9877(m, a+3120, a+448, a+432)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cA = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	z = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = z
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = cA
	if base.I32_wrap_i64(z) != 1 {
		goto J
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bN
K:
	cB = *(*float64)(unsafe.Add(b, uint32(a)+928))
	g = cB
	goto i
L:
	if base.I32_wrap_i64(s) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(ac) != 4 {
		goto h
	}
	goto l
f:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bx
	Fn9872(m, a+3120, a+560)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	s = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if s != 1 {
		goto L
	}
	ad = ac
	goto q
k:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bn
	Fn9687(m, a+3120, a+608)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(r+-1) {
		goto M
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) != 1 {
		goto e
	}
N:
	aC = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	if aC != 1 {
		goto O
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = br
P:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bv
	g = float64(0)
	goto i
Q:
	if base.I32_wrap_i64(q) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(Y) != 2 {
		goto f
	}
	goto k
o:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bl
	Fn9872(m, a+3120, a+624)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	q = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if q != 1 {
		goto Q
	}
	Z = Y
	goto p
M:
	if r == 0 {
		goto e
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bp
	aB = Fn10003(m, a+592)
	b = m.M
	if aB == 0 {
		goto e
	}
	goto N
O:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bt
	Fn9062(m, a+3120, a+576)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto P
F:
	if t == 0 {
		goto g
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bB
	aI = Fn10003(m, a+528)
	b = m.M
	if aI == 0 {
		goto g
	}
	goto G
H:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bH
	Fn9062(m, a+928, a+464)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto I
J:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bP
	Fn9062(m, a+928, a+416)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto K
w:
	if F == 0 {
		goto b
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b1
	aU = Fn10003(m, a+272)
	b = m.M
	if aU == 0 {
		goto b
	}
	goto x
y:
	if K == 0 {
		goto b
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b5
	aX = Fn10003(m, a+208)
	b = m.M
	if aX == 0 {
		goto b
	}
	goto z
A:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cc
	Fn9062(m, a+3120, a+144)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto B
C:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cl
	Fn9062(m, a+3120, a+96)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto D
s:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cq
	a2 = Fn10149(m, a+80, a+64)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	i = base.B2i32(a2 == 1)
	goto t
v:
	U = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if base.I32_wrap_i64(U) != 4 {
		goto R
	}
	V = 4633641066610819072
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = W
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = W
	Fn9070(m, a+3120, 2, a+32, a+16)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	am = cF
S:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a))) = cw
	a6 = Fn10129(m, a, 6352, 1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	an = base.F64_add(g, am)
	if a6 != 0 {
		goto T
	}
	ao = base.F64_neg(an)
U:
	*(*float64)(unsafe.Add(b, uint32(l0))) = ao
	goto d
R:
	if U == 1 {
		j = a + 1024
		goto V
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cu
	Fn9067(m, a+3120, a+48)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = a + 3120
V:
	cG = *(*float64)(unsafe.Add(b, uint32(j)))
	am = base.F64_mul(cG, float64(60))
	goto S
T:
	ao = an
	goto U
}
func Fn9896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, d, h, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA int32
	var c, aB, aC, aD, aE, e, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN int64
	var aO, i, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, j, aZ, a0, a1 int64
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, k, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, l, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, n, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var o, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, p, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, g, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO int64
	var q, r, s, t, u, v, w, x, y, z, A, B, cP, cQ, C, D float64
	E = m.G0
	b = E - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1232) {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+1232)) < 131073 {
		goto j
	}
	Fn8678(m, b+1232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 66 < d {
		goto y
	}
	switch d + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 29:
		goto I
	case 30:
		goto J
	case 31:
		goto K
	case 33:
		goto L
	case 34:
		goto M
	}
k:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	Fn10157(m, b+1184, b+32, 2904, 6359432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	Fn9881(m, l0, b+16, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = b + 3280
	return
a:
	return
l:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cI
	goto b
c:
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	Fn9308(m, b+1216, b+144)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto l
m:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto b
d:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cC
	Fn9285(m, b+1216, b+240)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto m
n:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	goto b
e:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cy
	Fn9049(m, b+1216, b+352)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
o:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cw
	goto b
f:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cu
	Fn9468(m, b+1216, b+448)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto o
p:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
	goto b
g:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cq
	Fn8970(m, b+1216, b+592)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
q:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = co
	goto b
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g
	Fn9422(m, b+1216, b+704, b+688)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
N:
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b8
	Fn8778(m, b+992, b+976)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(p+-1) {
		goto O
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+992))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto i
	}
r:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ci
	Fn9447(m, b+1184, b+896)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
P:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto b
Q:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(cQ))+12))
	if al == aj {
		goto R
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bY
	Fn10157(m, b+1200, b+864, 2904, 6353672)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b2
	Fn9881(m, b+1216, b+848, b+832)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
S:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto b
T:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah != 36 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 67
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cP))
V:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bW
	goto b
M:
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bK
	Fn8778(m, b+1040, b+784)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(o+-1) {
		goto W
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto s
	}
	goto h
L:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bA
	Fn8778(m, b+1056, b+672)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(n+-1) {
		goto X
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	z = float64(0)
	if base.F64_gt(y, z)|base.F64_lt(y, z) == 1 {
		goto t
	}
	goto g
K:
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678436269838041088
	goto b
J:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	Fn9632(m, l0, b+560)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
I:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	Fn9448(m, l0, b+544)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
H:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bk
	Fn8778(m, b+1072, b+528)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(l+-1) {
		goto Y
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) == 1 {
		goto u
	}
	goto f
G:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	Fn8778(m, b+1088, b+432)
	a = m.M
	k = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(k+-1) {
		goto Z
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto v
	}
	goto e
F:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	Fn8748(m, l0, b+336)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
E:
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aY
	Fn8778(m, b+1104, b+320)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(j+-1) {
		goto aa
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto w
	}
	goto d
D:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	Fn8778(m, b+1120, b+224)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(i+-1) {
		goto ab
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto x
	}
	goto c
C:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	Fn9288(m, l0, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
B:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	Fn9521(m, l0, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
A:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aI
	Fn8970(m, l0, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
z:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	Fn9422(m, l0, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
y:
	if 80 < d {
		goto ac
	}
	if d == 67 {
		goto T
	}
	if d == 72 {
		goto Q
	}
	goto k
ac:
	if d == 81 {
		goto N
	}
	if d != 195 {
		goto k
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aC
	h = b + 880
	aD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto b
x:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	Fn10157(m, b+1200, b+192, 2904, 6353240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aW
	Fn9881(m, b+1216, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
ab:
	if i == 0 {
		goto c
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aQ
	L = Fn10003(m, b+208)
	a = m.M
	if L == 0 {
		goto c
	}
	goto x
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a2
	Fn10157(m, b+1200, b+288, 2904, 6353312)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	Fn9881(m, b+1216, b+272, b+256)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
aa:
	if j == 0 {
		goto d
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	P = Fn10003(m, b+304)
	a = m.M
	if P == 0 {
		goto d
	}
	goto w
v:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	Fn10157(m, b+1200, b+400, 2904, 6353384)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	Fn9881(m, b+1216, b+384, b+368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
Z:
	if k == 0 {
		goto e
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	T = Fn10003(m, b+416)
	a = m.M
	if T == 0 {
		goto e
	}
	goto v
u:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bo
	Fn10157(m, b+1200, b+496, 2904, 6353456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn9881(m, b+1216, b+480, b+464)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto o
Y:
	if l == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bm
	W = Fn10003(m, b+512)
	a = m.M
	if W == 0 {
		goto f
	}
	goto u
t:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bE
	Fn10157(m, b+1200, b+640, 2904, 6353528)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bI
	Fn9881(m, b+1216, b+624, b+608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
X:
	if n == 0 {
		goto g
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bC
	ab = Fn10003(m, b+656)
	a = m.M
	if ab == 0 {
		goto g
	}
	goto t
s:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bO
	Fn10157(m, b+1200, b+752, 2904, 6353600)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bS
	Fn9881(m, b+1216, b+736, b+720)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
W:
	if o == 0 {
		goto h
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bM
	ae = Fn10003(m, b+768)
	a = m.M
	if ae == 0 {
		goto h
	}
	goto s
U:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bU
	Fn8955(m, b+1008, b+800)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto V
R:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
	Fn8741(m, b+1216, b+816)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto S
i:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cc
	Fn10157(m, b+1168, b+944, 2904, 6359360)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cg
	Fn9881(m, b+1184, b+928, b+912)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto P
O:
	if p == 0 {
		goto r
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ca
	ap = Fn10003(m, b+960)
	a = m.M
	if ap == 0 {
		goto r
	}
	goto i
	goto i
}
