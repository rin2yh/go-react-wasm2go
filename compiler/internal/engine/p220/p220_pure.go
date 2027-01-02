package p220

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p219"
	"unsafe"
)

func Fn213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var az, b, aA, aB, H, I, s, d, aC, J, aD, aE, e, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO int32
	var f, K, L, t, N, aP, aQ, aR, aS, u, aT, aU, O, aV, aW, aX int64
	var aY, aZ, P, a0, Q, R, a1, v, a2, o, S, T, U, a3, w, g int64
	var V, W, X, a4, x, Y, Z, aa, a5, y, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, z, bf, p, ab, ac, ad, bg, A, ae, af, ag, bh, B int64
	var ah, ai, aj, bi, C, bj, bk, bl, bm, bn, bo, bp, bq, br, D, bs int64
	var q, ak, al, am, bt, E, an, ao, ap, bu, F, aq, ar, as, at, bv int64
	var G, bw, bx, by, bz, bA, bB, bC, bD, bE, au, av, r, aw, ax, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int64
	var bR, ay, h, bS, bT, bU, bV, bW, i, c, bX, j, k, bY, l, n float64
	var bZ float64
	az = m.G0
	b = az - 2800
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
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
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(K) != 0 {
		t = K
		goto u
	}
	L = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	t = L
u:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if N == 0 {
		goto v
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l7)))
	H = base.I32_wrap_i64(N)
	ay = bR
w:
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aS
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = 5
	Fn9120(m, b+688, I)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+688))
	d = s + base.I32_trunc_sat_f64_u(bS)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bT
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = h
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681761193000435712
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	aT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aT)
	bU = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bU
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(H)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ay
	J = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if J != 0 {
		goto x
	}
	aD = Fn10115(m, 184768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(aD)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	Fn9394(m, b+640, b+376, 2171256, b+360)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
y:
	e = s + l1
	bV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bV
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn10157(m, b+704, b+344, 102224, 2789592)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	bW = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	Fn10157(m, b+640, b+328, 164672, 2789664)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o
	i = *(*float64)(unsafe.Add(a, uint32(b)+704))
	S = v + -1
	if 3 < uint64(S) {
		goto b
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto z
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto A
	}
	U = T
B:
	w = U
l:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	c = *(*float64)(unsafe.Add(a, uint32(b)+736))
	g = *(*int64)(unsafe.Add(a, uint32(b)+744))
	V = g + -1
	if 3 < uint64(V) {
		goto c
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto C
	}
	W = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(W) {
		goto D
	}
	X = W
E:
	x = X
m:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = -536561674190016
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = x
	Y = u + -1
	if 3 < uint64(Y) {
		goto d
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto F
	}
	Z = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(Z) {
		goto G
	}
	aa = Z
H:
	y = aa
n:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	Fn9895(m, b+640, b+312, b+296, b+280, 5, b+568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bX = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bX
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	Fn10157(m, b+640, b+264, 164696, 2789736)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bf
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ab = z + -1
	if 3 < uint64(ab) {
		goto e
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto I
	}
	ac = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ac) {
		goto J
	}
	ad = ac
K:
	A = ad
o:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	ae = g + -1
	if 3 < uint64(ae) {
		goto f
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto L
	}
	af = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(af) {
		goto M
	}
	ag = af
N:
	B = ag
p:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -536561674189992
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	k = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = t + -1
	if 3 < uint64(ah) {
		goto g
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto O
	}
	ai = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(ai) {
		goto P
	}
	aj = ai
Q:
	C = aj
q:
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	Fn9895(m, b+640, b+248, b+232, b+216, 5, b+496)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bp
	bY = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bY
	bq = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	Fn10157(m, b+640, b+200, 164720, 2789808)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = D
	bs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bs
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	l = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ak = D + -1
	if 3 < uint64(ak) {
		goto h
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto R
	}
	al = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(al) {
		goto S
	}
	am = al
T:
	E = am
r:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	an = g + -1
	if 3 < uint64(an) {
		goto i
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto U
	}
	ao = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ao) {
		goto V
	}
	ap = ao
W:
	F = ap
s:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674189968
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = F
	n = *(*float64)(unsafe.Add(a, uint32(l6)))
	aq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ar = aq + -1
	if 3 < uint64(ar) {
		goto j
	}
	switch base.I32_wrap_i64(ar) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto X
	}
	as = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(as) {
		goto Y
	}
	at = as
Z:
	G = at
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bB
	Fn9895(m, b+640, b+184, b+168, b+152, 5, b+424)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bC
	bZ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bZ
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bE
	Fn10157(m, b+640, b+136, 164736, 2789880)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = 4684900298697736192
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	bF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	bH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	bJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	Fn9924(m, b+640, b+120, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto aa
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ab:
	m.G0 = b + 2800
	return
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	H = 7
	ay = float64(0)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(J)
	goto y
b:
	w = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto l
z:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto b
	}
ac:
	a3 = Fn9997(m, i)
	a = m.M
	w = a3
	goto l
A:
	U = 9221120237041090560
	goto B
c:
	x = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
C:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
ad:
	a4 = Fn9997(m, c)
	a = m.M
	x = a4
	goto m
D:
	X = 9221120237041090560
	goto E
d:
	y = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto n
F:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
ae:
	a5 = Fn9997(m, h)
	a = m.M
	y = a5
	goto n
G:
	aa = 9221120237041090560
	goto H
e:
	A = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
I:
	if base.F64_ge(j, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto e
	}
af:
	bg = Fn9997(m, j)
	a = m.M
	A = bg
	goto o
J:
	ad = 9221120237041090560
	goto K
f:
	B = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
L:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ag:
	bh = Fn9997(m, c)
	a = m.M
	B = bh
	goto p
M:
	ag = 9221120237041090560
	goto N
g:
	C = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto q
O:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
ah:
	bi = Fn9997(m, k)
	a = m.M
	C = bi
	goto q
P:
	aj = 9221120237041090560
	goto Q
h:
	E = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
R:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
ai:
	bt = Fn9997(m, l)
	a = m.M
	E = bt
	goto r
S:
	am = 9221120237041090560
	goto T
i:
	F = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
U:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
aj:
	bu = Fn9997(m, c)
	a = m.M
	F = bu
	goto s
V:
	ap = 9221120237041090560
	goto W
j:
	G = aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
X:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
ak:
	bv = Fn9997(m, n)
	a = m.M
	G = bv
	goto t
Y:
	at = 9221120237041090560
	goto Z
aa:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	goto ab
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, J, aN, aO, aP, K, aQ, aR, aS, L int32
	var aT, aU, aV, d, e, n, f, N, aW, o, g, O, aX, p, h, P int32
	var aY, q, i, Q, aZ, r, j, R, a0, s, k, S, a1, a2, T, U int32
	var A, t, a3, a4, a5, a6, l, V, a7, u, v, a8 int32
	var c, W, a9, ba, X, Y, Z, bb, bc, bd, be, aa, ab, bf, bg, B int64
	var bh, ac, ad, bi, bj, bk, bl, ae, af, bm, bn, C, bo, ag, ah, bp int64
	var bq, br, bs, w, ai, aj, bt, bu, ak, bv, al, am, bw, bx, an, by int64
	var ao, ap, bz, bA, aq, bB, bC, bD, ar, bE, bF, bG, bH, bI, as, bJ int64
	var bK, bL, at, bM, bN, bO, bP, bQ, au, bR, bS, bT, av, bU, bV, bW int64
	var bX, bY, aw, bZ, ax, D, ay, az, E, aA, aB, F, aC, b0, b1, b2 int64
	var b3, b4, b5 int64
	var b6, b7, x, b8, b9, y, ca, cb, z, G, H, aD, I, cc, aE, cd float64
	var aF, ce, aG, cf, cg, ch float64
	aH = m.G0
	b = aH - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aI-(b+880)) < 131073 {
		goto b
	}
	Fn8678(m, b+880)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	Fn9878(m, b+864, b+544, b+528)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if base.I32_wrap_i64(X) != 4 {
		goto c
	}
	Y = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	Fn9070(m, b+784, 3, b+496, b+480)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	x = b6
d:
	aa = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aa
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ab
	Fn9878(m, b+784, b+464, b+448)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = B
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bh
	if base.I32_wrap_i64(B) != 4 {
		goto e
	}
	ac = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	bi = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	Fn9070(m, b+784, 3, b+416, b+400)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	y = b8
f:
	ae = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	Fn9878(m, b+784, b+384, b+368)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bo
	if base.I32_wrap_i64(C) != 4 {
		goto g
	}
	ag = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ah
	Fn9070(m, b+784, 3, b+336, b+320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+784))
	z = ca
h:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	G = base.F64_add(base.F64_mul(z, float64(-0.4986)), base.F64_add(base.F64_mul(y, float64(-1.5372)), base.F64_mul(x, float64(3.2406))))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = G
	H = base.F64_add(base.F64_mul(z, float64(0.0415)), base.F64_add(base.F64_mul(y, float64(1.8758)), base.F64_mul(x, float64(-0.9689))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = H
	aD = base.F64_mul(x, float64(0.0557))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aD
	I = base.F64_add(base.F64_mul(z, float64(1.057)), base.F64_add(base.F64_mul(y, float64(-0.204)), aD))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = I
	if base.F64_gt(G, float64(0.0031308)) == 0 {
		goto i
	}
	ai = 4601177619296856747
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aj
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aj
	Fn9473(m, b+784, b+304, b+288)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aE = base.F64_add(base.F64_mul(cc, float64(1.055)), float64(-0.055))
j:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aE
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ak
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	if base.F64_gt(H, float64(0.0031308)) == 0 {
		goto k
	}
	al = 4601177619296856747
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn9473(m, b+784, b+272, b+256)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aF = base.F64_add(base.F64_mul(cd, float64(1.055)), float64(-0.055))
l:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aF
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	by = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	if base.F64_gt(I, float64(0.0031308)) == 0 {
		goto m
	}
	ao = 4601177619296856747
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	Fn9473(m, b+784, b+240, b+224)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aG = base.F64_add(base.F64_mul(ce, float64(1.055)), float64(-0.055))
n:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aG
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bB
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	n = Fn10049(m, e, 72)
	a = m.M
	f = d + n
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + 16
	N = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn10109(m, n, N, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(n)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	Fn8761(m, b+784, b+192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bG
	o = Fn10049(m, e, 72)
	a = m.M
	g = d + o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o + 16
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	bH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	Fn10109(m, o, O, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(o)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	Fn8762(m, b+848, b+160)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	p = Fn10049(m, e, 72)
	a = m.M
	h = d + p
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p + 16
	P = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	Fn10109(m, p, P, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(p)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	bM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	Fn8761(m, b+784, b+128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	q = Fn10049(m, e, 72)
	a = m.M
	i = d + q
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q + 16
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	bP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	Fn10109(m, q, Q, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(q)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	bR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	Fn8762(m, b+832, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	r = Fn10049(m, e, 72)
	a = m.M
	j = d + r
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2243003720663040
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r + 16
	R = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	bS = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	Fn10109(m, r, R, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(r)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	bU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	Fn8761(m, b+784, b+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bW
	s = Fn10049(m, e, 72)
	a = m.M
	k = d + s
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s + 16
	S = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	bX = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bY
	Fn10109(m, s, S, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(s)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	Fn8762(m, b+816, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 3
	T = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[5]))))
	A = T * 12
	t = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if uint32(a3) <= uint32(t) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = t + U
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = 72
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(t)>>4)))) = uint8(a5)
	l = t
p:
	V = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = a7 + l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	v = d + l
	cf = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ax = base.I64_reinterpret_f64(base.F64_mul(cf, float64(255)))
	if 18444492273895866367 < uint64(ax) {
		goto q
	}
	D = ax
r:
	if D == 0 {
		goto s
	}
	ay = D
t:
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ay
	cg = *(*float64)(unsafe.Add(a, uint32(b)+832))
	az = base.I64_reinterpret_f64(base.F64_mul(cg, float64(255)))
	if 18444492273895866367 < uint64(az) {
		goto u
	}
	E = az
v:
	if E == 0 {
		goto w
	}
	aA = E
x:
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = aA
	ch = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aB = base.I64_reinterpret_f64(base.F64_mul(ch, float64(255)))
	if 18444492273895866367 < uint64(aB) {
		goto y
	}
	F = aB
z:
	if F == 0 {
		goto A
	}
	aC = F
B:
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 72
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 0 {
		goto C
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	Fn10004(m, l0, b+16, b)
	a = m.M
D:
	m.G0 = b + 2928
	return
a:
	return
c:
	if X == 1 {
		J = b + 864
		goto E
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	Fn9067(m, b+784, b+512)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	J = b + 784
E:
	b7 = *(*float64)(unsafe.Add(a, uint32(J)))
	x = base.F64_div(b7, float64(100))
	goto d
e:
	if B == 1 {
		K = b + 864
		goto F
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	Fn9067(m, b+784, b+432)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = b + 784
F:
	b9 = *(*float64)(unsafe.Add(a, uint32(K)))
	y = base.F64_div(b9, float64(100))
	goto f
g:
	if C == 1 {
		L = b + 864
		goto G
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	Fn9067(m, b+784, b+352)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = b + 784
G:
	cb = *(*float64)(unsafe.Add(a, uint32(L)))
	z = base.F64_div(cb, float64(100))
	goto h
i:
	aE = base.F64_mul(G, float64(12.92))
	goto j
k:
	aF = base.F64_mul(H, float64(12.92))
	goto l
m:
	aG = base.F64_mul(I, float64(12.92))
	goto n
o:
	a6 = Fn10019(m, U, 72)
	a = m.M
	l = a6
	goto p
q:
	D = 9221120237041090560
	goto r
s:
	ay = -2243003720663040
	goto t
u:
	E = 9221120237041090560
	goto v
w:
	aA = -2243003720663040
	goto x
y:
	F = 9221120237041090560
	goto z
A:
	aC = -2243003720663040
	goto B
C:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b5
	goto D
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aD, b, aE, aF, aG, F, c, h, aH, i, s, aI, G, H, I, aJ int32
	var aK, aL, aM, aN, J, j, aO, k, t, aP, K, L, N, aQ, aR, aS int32
	var O, aT, u, v, P, w, x, Q, e, R, aU, aV, S, aW, aX, aY int32
	var aZ, T, a0, a1, U, l, a2, n, y, a3, V, W, X, a4, a5, Y int32
	var o, a6, p, z, a7, Z, aa, ab, a8, a9, ba, bb, bc, q, bd, r int32
	var A, be, ac, ad, ae, bf, bg int32
	var d, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, B, C, br, bs, bt int64
	var bu, bv, bw, D, bx, by, bz, bA, bB, af, bC, bD, bE, bF, ag, ah int64
	var bG, bH, bI, bJ, E, ai, aj, ak, bK, bL, bM, bN, bO, f, bP, bQ int64
	var bR, bS, g, al, am, bT, bU, bV, bW, bX, bY, bZ, b0, b1, an, ao int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ap, aq, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ar, as, at, ck, au, cl, av, aw, cm, cn, co, cp int64
	var cq, ax, ay, cr, cs, ct, cu int64
	var cv, cw, az, aA, cx, cy, cz, cA, cB, aB, aC, cC, cD, cE, cF, cG float64
	aD = m.G0
	b = aD - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+640)) < 131073 {
		goto i
	}
	Fn8678(m, b+640)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bi
	Fn10157(m, b+608, b+448, 164672, 3972696)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bn == 7 {
		goto r
	}
	h = F
s:
	if h == 0 {
		i = F
		goto t
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aH
t:
	if i == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[9])))
	if int32(uint32(s)>>16) != i {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	G = c + aI
	H = s & 65535
	I = H << 3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bo
	cw = *(*float64)(unsafe.Add(a, uint32(G+I+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cw
u:
	B = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bu
	Fn9870(m, b+496, b+416, b+400, b+384)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	Fn10157(m, b+496, b+368, 164736, 3972840)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	bx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bx
	if 1 < uint64(D+-1) {
		goto v
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto k
	}
l:
	J = 0
	cx = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC == 7 {
		goto w
	}
	j = J
x:
	if j == 0 {
		k = J
		goto y
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aO
y:
	if k == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[10])))
	if int32(uint32(t)>>16) != k {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	K = c + aP
	L = t & 65535
	N = L << 3
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	cy = *(*float64)(unsafe.Add(a, uint32(K+N+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cy
z:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ag
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	Fn9881(m, b+496, b+320, b+304)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn10157(m, b+496, b+288, 164720, 3972984)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	ai = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ai
	O = 0
	ak = E & 4294967295
	if ak == 72 {
		u = O
		goto A
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	Fn9115(m, b+576, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bN
	Fn10116(m, b+256)
	a = m.M
	cz = *(*float64)(unsafe.Add(a, uint32(b)+576))
	u = base.I32_trunc_sat_f64_u(cz)
A:
	v = c + u
	cA = *(*float64)(unsafe.Add(a, uint32(b)+592))
	P = base.I32_trunc_sat_f64_u(cA)
	w = c + P
	cB = *(*float64)(unsafe.Add(a, uint32(l2)))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bO == 7 {
		goto B
	}
	x = 0
C:
	Q = c + x
	e = O
D:
	if ak != 72 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if R <= e {
		goto c
	}
	if uint32(R) <= uint32(e) {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(aU) <= uint32(e) {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(c+aV+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
e:
	at = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = at
	ck = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ck
	if base.I32_wrap_i64(at) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(P)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	cl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	Fn9424(m, b+528, b+64, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
G:
	q = e + 1
f:
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	if x != 0 {
		goto H
	}
	r = 0
I:
	if r == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3973056+r<<2&28)))
	if int32(uint32(A)>>16) != r {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ac = c + be
	ad = A & 65535
	ae = ad << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = co
	cG = *(*float64)(unsafe.Add(a, uint32(ac+ae+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cG
o:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cr
	Fn9870(m, b+496, b+32, b+16, b)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		e = q
		goto D
	}
a:
	return
r:
	h = base.I32_trunc_sat_f64_u(cv)
	goto s
j:
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	Fn9162(m, b+496, b+432, 443768, 3972768)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto u
b:
	m.G0 = b + 2688
	return
k:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN == 0 {
		goto J
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	goto b
v:
	if D == 0 {
		goto l
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bz
	aM = Fn10003(m, b+352)
	a = m.M
	if aM == 0 {
		goto l
	}
	goto k
J:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto b
w:
	j = base.I32_trunc_sat_f64_u(cx)
	goto x
m:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bF
	Fn9162(m, b+496, b+336, 444304, 3972912)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto z
B:
	x = base.I32_trunc_sat_f64_u(cB)
	goto C
d:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	goto e
c:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bV != 0 {
		goto K
	}
	if u == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bX
	Fn9116(m, b+496, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
L:
	U = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bY == 7 {
		goto M
	}
	l = U
N:
	if l == 0 {
		n = U
		goto O
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a2
O:
	if n == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[11])))
	if int32(uint32(y)>>16) != n {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + a3
	W = y & 65535
	X = W << 3
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bZ
	cD = *(*float64)(unsafe.Add(a, uint32(V+X+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cD
P:
	an = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = an
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b3
	Fn9881(m, b+496, b+176, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b5
	Y = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto Q
	}
	o = Y
R:
	if o == 0 {
		p = Y
		goto S
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a6
S:
	if p == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[12])))
	if int32(uint32(z)>>16) != p {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + a7
	aa = z & 65535
	ab = aa << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	cF = *(*float64)(unsafe.Add(a, uint32(Z+ab+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cF
T:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cb
	Fn10157(m, b+560, b+128, 164696, 3973272)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ce
	Fn9870(m, b+496, b+112, b+96, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == 0 {
		goto U
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto b
E:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	Fn9207(m, b+496, b+240)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aX) < 3 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aY) <= 2 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = *(*int64)(unsafe.Add(a, uint32(c+aZ)+16))
	if g == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(g) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if 1 < uint64(am+-1) {
		goto W
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		q = e
		goto f
	}
	goto c
F:
	if f&4398046511104 != 0 {
		S = b + 496
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(S))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
g:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	goto h
V:
	if g&4398046511104 != 0 {
		T = b + 464
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto h
W:
	if am == 0 {
		q = e
		goto f
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bU
	a0 = Fn10003(m, b+224)
	a = m.M
	if a0 == 0 {
		q = e
		goto f
	}
	goto c
M:
	l = base.I32_trunc_sat_f64_u(cC)
	goto N
p:
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	Fn9162(m, b+496, b+192, 444320, 3973128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto P
Q:
	o = base.I32_trunc_sat_f64_u(cE)
	goto R
q:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b9
	Fn9162(m, b+496, b+144, 443768, 3973200)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto T
U:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
H:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	r = bd
	goto I
n:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cq
	Fn9162(m, b+496, b+48, 443768, 3973056)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, b, aF, aG, aH, d, e, aI, J, aJ, aK, aL, aM, x, n, K int32
	var r, aN, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, aZ, L int32
	var y, t, z, a0, N, A, j, B, f, a1, a2, a3, O, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, u, bf, bg, k, bh, c, P, Q int32
	var bi, C, bj, R, S, T, g, U, D, bk, bl, bm, V, bn, bo, bp int32
	var bq, br, bs, bt, W, bu, X, bv int32
	var Y, bw, Z, bx, by, bz, bA, bB, v, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, h, aa, ab, bM, bN, bO, bP, bQ, bR, ac, bS, bT, ad int64
	var bU, bV, bW, ae, af, bX, bY, bZ, b0, b1, b2, b3, ag, ah, ai, aj int64
	var ak, al, am, l, an, b4, b5, E, b6, b7, o, ao, b8, b9, ca, cb int64
	var i, cc, F, ap, cd, ce, G, cf, cg, ch, ci, cj, ck, cl, cm, cn int64
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, aq, cA, cB, cC int64
	var cD, cE, cF, cG, cH, ar, w, as, at, cI, cJ, cK, cL, cM int64
	var au, cN, H, av, aw, ax, ay, az, cO, cP, p, cQ, aA, cR, q, cS float64
	var aB, cT, I, aC, aD, cU float64
	_, _ = aP, aW
	aE = m.G0
	b = aE - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aF-(b+976)) < 131073 {
		goto l
	}
	Fn8678(m, b+976)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Y
	aH = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	J = d + aI
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(J)+1616)))
	au = *(*float64)(unsafe.Add(a, uint32(J)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	Fn9120(m, b+928, 2)
	a = m.M
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	H = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Z
	bx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bx
	Fn10157(m, b+880, b+592, 721928, 5514072)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	Fn10157(m, b+864, b+576, 722080, 5514144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	Fn10157(m, b+848, b+560, 710072, 5514216)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = v
	bC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	Fn9876(m, l0, b+544, b+528, b+512, b+496)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	av = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = av
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = base.I64_extend_i32_u(x)
	if x != 7 {
		s = 0
		goto g
	}
	n = base.I32_trunc_sat_f64_u(av)
	K = d + n
	r = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if r == 0 {
		s = n
		goto g
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	aN = Fn9094(m, b+480)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		s = n
		goto g
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+r*24)+22)))
	if aS == 0 {
		goto q
	}
	s = n
g:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	Fn8826(m, b+944, b+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aU = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aw))))
	L = aH
	ax = aw
	y = s
	t = 65536
	z = aU
r:
	a0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if z == 0 {
		goto s
	}
	N = d + y
	A = d + base.I32_trunc_sat_f64_u(ax)
	j = L + d + 9
	B = d
	f = 0
t:
	if t != 65536 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(a1) <= uint32(f) {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(a2) <= uint32(f) {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h = *(*int64)(unsafe.Add(a, uint32(B+a3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
i:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bN
w:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if t == a6 {
		goto c
	}
	if x != 7 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a7 == a0 {
		goto c
	}
x:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	Fn9434(m, b+784, b+448, b+432)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(ac+-1) {
		goto y
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+784))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) == 1 {
		goto c
	}
b:
	W = f + 1
	if z != W {
		j = j + 12
		B = B + 8
		f = W
		goto t
	}
s:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	X = d + bu
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[15]))))
	cU = *(*float64)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cU
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	as = 4694346684128296960
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	cI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cJ
	cL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn9933(m, b+800, b+64, b+48, b+32, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		m.G0 = b + 3024
		return
	}
a:
	return
q:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, _consts[13]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+aY+r*24)+8))
	L = aZ + 8
	ax = au
	y = n
	t = r
	z = aV
	goto r
h:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	goto i
u:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if a4&4 == 0 {
		goto b
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aa == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(a5)
	goto w
v:
	if h&4398046511104 != 0 {
		O = b + 800
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
c:
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	cO = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cO
	bU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	bW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bW
	Fn10157(m, b+800, b+400, 710072, 5514288)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	Fn8774(m, b+800, b+384, b+368)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cP = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_ne(cP, float64(0)) != 0 {
		goto z
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if bZ&4294967167 != 67 {
		goto A
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b1
B:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = 4694607337103556608
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4683926956029247488
	Fn10143(m, b+800, 3, b+736)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ak
	al = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = al
	am = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = am
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = l
	an = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn9118(m, b+720, b+144, b+128, b+112, b+96)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	Fn10015(m, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if ac == 0 {
		goto b
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bT
	a9 = Fn10003(m, b+416)
	a = m.M
	if a9 == 0 {
		goto b
	}
	goto c
z:
	p = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = p
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	E = base.I64_extend_i32_u(u)
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	if u != 7 {
		goto C
	}
	if y != base.I32_trunc_sat_f64_u(p) {
		goto j
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if t != bf {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if bg&1 != 0 {
		goto j
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	k = b + 896
	bh = m.G0
	c = bh - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(b+240)))
	Q = P + base.I32_trunc_sat_f64_u(cQ)
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	C = P + bi
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+6)))
	if bj != 0 {
		goto D
	}
	R = C + f*20
	aA = *(*float64)(unsafe.Add(a, uint32(R)+8))
	o = int64(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if o != 58 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	Fn10127(m, c+32, c)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k))) = b9
m:
	m.G0 = c + 48
F:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aq+-1) {
		goto G
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) == 1 {
		goto k
	}
	goto b
A:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b3
	Fn9072(m, b+800, b+160)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto B
d:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	goto F
e:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cv
	Fn9878(m, b+800, b+272, b+256)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cx
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = p
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = p
	if u != 72 {
		goto H
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cb != 1 {
		goto e
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_gt(q, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(q, float64(4.294967296e+09)) == 0 {
		goto n
	}
	g = base.I32_trunc_sat_f64_u(q)
I:
	if 2147483646 < uint32(g) {
		goto o
	}
	if base.F64_ne(q, base.F64_convert_i32_u(g)) != 0 {
		goto o
	}
	U = base.I32_trunc_sat_f64_u(p)
	D = d + U
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bk) <= uint32(g) {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bl) <= uint32(g) {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bm+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto J
	}
	G = 1
	I = base.F64_reinterpret_i64(i)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = I
	goto d
D:
	S = f << 3
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(C+f+S&-64))))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ca
	cR = *(*float64)(unsafe.Add(a, uint32(C+S+f&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(k))) = cR
	goto m
E:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(k))) = aA
	goto m
H:
	if u&127 != 67 {
		goto e
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if cl != 1 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cp
	Fn9060(m, b+800, b+352, b+336)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cr
	goto d
n:
	if base.F64_gt(q, float64(0)) != 0 {
		goto K
	}
	T = 0
L:
	g = T
	goto I
K:
	T = -1
	goto L
o:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ci
	Fn9878(m, b+800, b+320, b+304)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ck
	goto d
f:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(U)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	cd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn9424(m, b+800, b+288, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+808))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+800))
	G = ce
	I = cT
	goto p
J:
	if i&4398046511104 == 0 {
		goto M
	}
	V = b + 800
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	cS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	F = cc
	aB = cS
N:
	if base.I32_wrap_i64(F) != 0 {
		G = F
		I = aB
		goto p
	}
	goto f
M:
	F = int64(uint64(i)>>43) & 255
	aB = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto N
k:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	Fn9074(m, b+640, b+208)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cH
	Fn8736(m, b+800, b+192, b+176)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
G:
	if aq == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cB
	br = Fn10003(m, b+224)
	a = m.M
	if br == 0 {
		goto b
	}
	goto k
	goto k
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, b, aP, aQ, H, c, f, aR, g, w, aS, I, J, K, aT, aU int32
	var L, h, aV, i, x, aW, N, O, P, aX, Q, j, aY, k, y, aZ int32
	var R, S, T, a0, a1, a2, a3, U, l, a4, n, z, a5, V, W, X int32
	var a6, a7, Y, o, a8, p, A, a9, Z, aa, ab, ba, bb, bc, bd, be int32
	var ac, ad, ae, bf, af, q, bg, r, B, bh, ag, ah, ai, bi, aj, s int32
	var bj, t, C, bk, ak, al, am, bl, bm, bn, an, u, bo, v, D, bp int32
	var ao, ap, aq, bq, br, bs, bt int32
	var d, bu, bv, bw, bx, ar, as, by, bz, bA, bB, bC, bD, at, au, bE int64
	var bF, bG, bH, av, aw, bI, bJ, bK, bL, bM, bN, bO, bP, E, F, bQ int64
	var bR, bS, bT, bU, bV, ax, ay, bW, bX, bY, bZ, az, aA, b0, b1, aB int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aC, aD int64
	var cg, ch, ci, cj, aE, aF, ck, cl, aG, aH, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, aI, aJ, aK, aL, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, e, aM, G, aN, cK, cL float64
	var cM, cN, cO, cP float64
	aO = m.G0
	b = aO - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aP-(b+688)) < 131073 {
		goto b
	}
	Fn8678(m, b+688)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	H = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = *(*float64)(unsafe.Add(a, uint32(l1)))
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bu == 7 {
		goto l
	}
	f = H
m:
	if f == 0 {
		g = H
		goto n
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aR
n:
	if g == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[17])))
	if int32(uint32(w)>>16) != g {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	I = c + aS
	J = w & 65535
	K = J << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bv
	cB = *(*float64)(unsafe.Add(a, uint32(I+K+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cB
o:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	Fn10157(m, b+640, b+480, 262944, 3371280)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bz
	L = 0
	cC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 7 {
		goto p
	}
	h = L
q:
	if h == 0 {
		i = L
		goto r
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aV
r:
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[18])))
	if int32(uint32(x)>>16) != i {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	N = c + aW
	O = x & 65535
	P = O << 3
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bB
	cD = *(*float64)(unsafe.Add(a, uint32(N+P+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cD
s:
	at = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	Q = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE == 7 {
		goto t
	}
	j = Q
u:
	if j == 0 {
		k = Q
		goto v
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aY
v:
	if k == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[19])))
	if int32(uint32(y)>>16) != k {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	R = c + aZ
	S = y & 65535
	T = S << 3
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bF
	cF = *(*float64)(unsafe.Add(a, uint32(R+T+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cF
w:
	av = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	Fn10157(m, b+608, b+432, 128016, 3371496)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if a2 == 0 {
		goto x
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bL
	Fn9166(m, b+592, b+416, 262992, b+400, 3371568, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bM == 7 {
		goto y
	}
	l = U
z:
	if l == 0 {
		n = U
		goto A
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a4
A:
	if n == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[20])))
	if int32(uint32(z)>>16) != n {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	V = c + a5
	W = z & 65535
	X = W << 3
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	cH = *(*float64)(unsafe.Add(a, uint32(V+X+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cH
B:
	E = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	Fn10157(m, b+624, b+368, 214544, 3371712)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	Y = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bS == 7 {
		goto C
	}
	o = Y
D:
	if o == 0 {
		p = Y
		goto E
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a8
E:
	if p == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[21])))
	if int32(uint32(A)>>16) != p {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Z = c + a9
	aa = A & 65535
	ab = aa << 3
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	cJ = *(*float64)(unsafe.Add(a, uint32(Z+ab+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cJ
F:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ax
	Fn10157(m, b+576, b+336, 267608, 3371856)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	Fn9881(m, b+560, b+320, b+304)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(az) != 4 {
		goto G
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aA
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b1
	aB = -4597893744568565760
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn9070(m, b+544, 6, b+272, b+256)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
H:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b9
	Fn9870(m, b+528, b+240, b+224, b+208)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	af = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cc == 7 {
		goto I
	}
	q = af
J:
	if q == 0 {
		r = af
		goto K
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bg
K:
	if r == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[22])))
	if int32(uint32(B)>>16) != r {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ag = c + bh
	ah = B & 65535
	ai = ah << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	cL = *(*float64)(unsafe.Add(a, uint32(ag+ai+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cL
L:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	aj = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cg == 7 {
		goto M
	}
	s = aj
N:
	if s == 0 {
		t = aj
		goto O
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bj
O:
	if t == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[23])))
	if int32(uint32(C)>>16) != t {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ak = c + bk
	al = C & 65535
	am = al << 3
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ch
	cN = *(*float64)(unsafe.Add(a, uint32(ak+am+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cN
P:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aE
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	Fn9881(m, b+528, b+160, b+144)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aH
	cm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	Fn9933(m, l0, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	an = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cu == 7 {
		goto Q
	}
	u = an
R:
	if u == 0 {
		v = an
		goto S
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bo
S:
	if v == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[24])))
	if int32(uint32(D)>>16) != v {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ao = c + bp
	ap = D & 65535
	aq = ap << 3
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cv
	cP = *(*float64)(unsafe.Add(a, uint32(ao+aq+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = cP
k:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	Fn10157(m, b+528, b+32, 214584, 3372144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	cy = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	Fn9881(m, b+528, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(cA)
	goto m
c:
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	Fn9162(m, b+528, b+496, 245536, 3371208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(cC)
	goto q
d:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bD
	Fn9162(m, b+528, b+464, 245536, 3371352)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(cE)
	goto u
e:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bH
	Fn9162(m, b+528, b+448, 245536, 3371424)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto w
x:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = base.I32_trunc_sat_f64_u(cG)
	goto z
f:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bP
	Fn9162(m, b+528, b+384, 268136, 3371640)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto B
C:
	o = base.I32_trunc_sat_f64_u(cI)
	goto D
g:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bV
	Fn9162(m, b+528, b+352, 268136, 3371784)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto F
G:
	if az == 1 {
		ac = b + 560
		goto T
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b3
	Fn9067(m, b+528, b+288)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = b + 528
T:
	e = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
V:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(ae & -17)
	goto H
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		ad = 0
		goto W
	}
	aM = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aM)), e)
	if base.F64_lt(G, float64(0)) != 0 {
		goto X
	}
	aN = G
Y:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
W:
	ae = ad
	goto V
X:
	aN = base.F64_add(G, aM)
	goto Y
I:
	q = base.I32_trunc_sat_f64_u(cK)
	goto J
h:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cf
	Fn9162(m, b+528, b+192, 290064, 3371928)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto L
M:
	s = base.I32_trunc_sat_f64_u(cM)
	goto N
i:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	Fn9162(m, b+528, b+176, 290008, 3372000)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto P
Q:
	u = base.I32_trunc_sat_f64_u(cO)
	goto R
j:
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	Fn9162(m, b+528, b+48, 268136, 3372072)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, g, i, au, av, aw, ax, q, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, r, aK, aL, s, aM, aN int32
	var aO, t, d, aP, u, aQ, aR, v, w, x, o, j, aS, aT, aU, h int32
	var k, y, aV, aW int32
	var c, aX, aY, aZ, a0, a1, a2, z, a3, A, B, l, a4, a5, C, a6 int64
	var a7, a8, a9, ba, bb, D, bc, E, F, G, H, bd, be, bf, bg, I int64
	var bh, bi, J, bj, bk, bl, bm, K, bn, bo, L, N, O, P, bp, bq int64
	var br, bs, bt, bu, Q, R, bv, bw, bx, by, S, e, T, U, V, W int64
	var bz, bA, bB, bC, X, bD, n, bE, bF, bG, bH, bI, Y, Z, aa, bJ int64
	var bK, ab, bL, bM, bN, bO, bP, bQ, bR, ac, ad, p, ae, af, f, ag int64
	var bS, bT, bU, bV, bW, bX, bY, ah, bZ, b0, b1, b2, b3, ai, b4, b5 int64
	var b6, b7, b8 int64
	var b9, aj, ca, cb, cc, ak, al, cd, am, ce, an, cf, cg float64
	ao = m.G0
	b = ao - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ap-(b+1280)) < 131073 {
		goto d
	}
	Fn8678(m, b+1280)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	c = 0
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
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aY
	ar = Fn10129(m, b+736, 481304, 4)
	a = m.M
	if ar != 0 {
		goto h
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	as = Fn10129(m, b+720, 508920, 15)
	a = m.M
	if as != 0 {
		goto i
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	at = Fn10129(m, b+640, 508904, 6)
	a = m.M
	if at == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = g + l1
	b9 = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = b9
	z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a3
	Fn10157(m, b+1248, b+624, 482144, 4426152)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = B
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = A
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	Fn9870(m, b+1136, b+608, b+592, b+576)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	C = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(C) != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto l
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(l0))) = aj
e:
	m.G0 = b + 3328
	return
a:
	return
b:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if bN&4294967167 != 67 {
		goto m
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bP
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ad
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4692628491051466752
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4692626704345071616
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4686025373970857984
	Fn10143(m, b+1184, 5, b+928)
	a = m.M
	ae = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ae
	af = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = af
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = f
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	Fn9118(m, b+1136, b+224, b+208, b+192, b+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bV
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = 2
	Fn9120(m, b+1136, t)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bY
	cg = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	d = g + base.I32_trunc_sat_f64_u(cg)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4692629865441001472
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if u != 0 {
		goto o
	}
	aQ = Fn10115(m, 517272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(aQ)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b1
	Fn9394(m, b+1136, b+160, 2313816, b+144)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
p:
	v = 72
	w = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[5]))))
	o = w * 12
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if uint32(aS) <= uint32(j) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6]))) = j + x
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(j)>>4)))) = uint8(v)
	h = j
r:
	k = g + h
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h + 16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	Fn10109(m, h, y, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(h)
	ai = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	Fn9309(m, b+848, b+112, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	Fn10015(m, b+80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bM
	goto b
c:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aa
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	ab = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	Fn9179(m, b+1200, b+432, b+416)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aJ + l1
	cd = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cd
	X = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bD
	Fn10157(m, b+1248, b+704, 482144, 4426080)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	Fn9870(m, b+1136, b+688, b+672, b+656)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	am = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	s = base.B2i32(base.I32_wrap_i64(Y) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(am) == 0)
	if s != 0 {
		goto s
	}
	Z = Y
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	ce = *(*float64)(unsafe.Add(a, uint32(l2)))
	if s != 0 {
		goto u
	}
	an = am
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = an
	goto e
h:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
	goto e
j:
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	U = 4692630827513675776
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	W = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Fn9118(m, b+816, b+64, b+48, b+32, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bA
	Fn10015(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a6&4294967167 != 67 {
		goto w
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a8
x:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	cb = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = D
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	Fn10157(m, b+1232, b+544, 482112, 4426224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if q == 81 {
		goto y
	}
	if q != 72 {
		goto z
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	ay = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cc))+12))
	if ay == 0 {
		goto A
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	Fn10157(m, b+1168, b+400, 97264, 4426296)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = G
	H = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn9870(m, b+1200, b+384, b+368, b+352)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
B:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bk
	goto b
w:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	Fn9072(m, b+1136, b+560)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
z:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	Fn10157(m, b+1152, b+304, 97264, 6250200)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	R = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	Fn9870(m, b+1216, b+288, b+272, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
y:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bm
	Fn8778(m, b+1056, b+528)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(K+-1) {
		goto C
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto g
	}
	goto c
A:
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = I
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	J = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = I
	Fn9192(m, b+1200, b+336, b+320)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto B
g:
	L = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	Fn10157(m, b+1168, b+496, 97264, 4426368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	P = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn9870(m, b+1200, b+480, b+464, b+448)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
C:
	if K == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	aC = Fn10003(m, b+512)
	a = m.M
	if aC == 0 {
		goto c
	}
	goto g
s:
	Z = bI
	goto t
u:
	an = ce
	goto v
m:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bR
	Fn9072(m, b+1136, b+240)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto n
o:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(u)
	goto p
q:
	aU = Fn10019(m, x, v)
	a = m.M
	h = aU
	goto r
}
func Fn3260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a5, b, a6, a7, E, c, d, F, f, a8, g, w, a9, G, H, I int32
	var ba, J, K, h, bb, i, x, bc, L, N, O, bd, be, bf, P, j int32
	var bg, k, y, bh, Q, R, S, bi, bj, T, l, bk, n, z, bl, U int32
	var V, W, bm, bn, bo, X, o, bp, p, A, bq, Y, Z, aa, br, bs int32
	var ab, q, bt, r, B, bu, ac, ad, ae, bv, bw, bx, af, s, by, t int32
	var C, bz, ag, ah, ai, bA, bB, bC, aj, u, bD, v, D, bE, ak, al int32
	var am, bF, bG int32
	var e, an, bH, bI, bJ, bK, ao, ap, bL, bM, bN, aq, ar, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, as, bW, bX, bY, at, au, av, aw, bZ, b0, ax int64
	var b1, b2, b3, ay, az, aA, aB, b4, b5, aC, b6, b7, aD, b8, b9, ca int64
	var aE, aF, cb, cc, aG, aH, cd, ce, cf, aI, aJ, cg, ch, aK, ci, aL int64
	var cj, ck, cl, aM, aN, aO, aP, cm, cn, co, cp, aQ, cq, cr, cs, aR int64
	var aS, ct, cu int64
	var cv, aT, aU, cw, aV, cx, aW, cy, aX, cz, aY, aZ, a0, cA, a1, a2 float64
	var cB, cC, a3, cD, a4, cE float64
	a5 = m.G0
	b = a5 - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(a6-(b+736)) < 131073 {
		goto c
	}
	Fn8678(m, b+736)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	cv = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(F) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	aT = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aT
	aU = *(*float64)(unsafe.Add(a, uint32(d)+24))
	an = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aU
	if an == 7 {
		goto o
	}
	f = E
p:
	if f == 0 {
		g = E
		goto q
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = a8
q:
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(w)>>16) != g {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	G = c + a9
	H = w & 65535
	I = H << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	J = G + I + w&65528 + 8
	ao = bH
r:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aT
	cw = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cw
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ap
	aV = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = aV
	K = 0
	if ap == 7 {
		goto s
	}
	h = K
t:
	if h == 0 {
		i = K
		goto u
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bb
u:
	if i == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[27])))
	if int32(uint32(x)>>16) != i {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	L = c + bc
	N = x & 65535
	O = N << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	cx = *(*float64)(unsafe.Add(a, uint32(L+O+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cx
v:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aq
	Fn9870(m, b+608, b+448, b+432, b+416)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if F&255 == 0 {
		goto w
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bV
	Fn9166(m, b+576, b+400, 127936, b+384, 3535512, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	as = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = as
	aW = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aW
	P = 0
	if as == 7 {
		goto x
	}
	j = P
y:
	if j == 0 {
		k = P
		goto z
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bg
z:
	if k == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[28])))
	if int32(uint32(y)>>16) != k {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	Q = c + bh
	R = y & 65535
	S = R << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bW
	cy = *(*float64)(unsafe.Add(a, uint32(Q+S+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cy
A:
	at = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = au
	av = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = av
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = at
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	Fn9870(m, b+576, b+352, b+336, b+320)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ax
	aX = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = aX
	T = 0
	if ax == 7 {
		goto B
	}
	l = T
C:
	if l == 0 {
		n = T
		goto D
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bk
D:
	if n == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[29])))
	if int32(uint32(z)>>16) != n {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	U = c + bl
	V = z & 65535
	W = V << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b1
	cz = *(*float64)(unsafe.Add(a, uint32(U+W+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cz
E:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
	aA = 4637792822517301248
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aB
	Fn9870(m, b+544, b+288, b+272, b+256)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(aC+-1) {
		goto F
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+544))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto h
	}
b:
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aQ
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = a4
	aj = 0
	if aQ == 7 {
		goto G
	}
	u = aj
H:
	if u == 0 {
		v = aj
		goto I
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bD
I:
	if v == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[30])))
	if int32(uint32(D)>>16) != v {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ak = c + bE
	al = D & 65535
	am = al << 3
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cq
	cE = *(*float64)(unsafe.Add(a, uint32(ak+am+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cE
j:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	ct = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	Fn9881(m, l0, b+16, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
J:
	m.G0 = b + 2784
	return
a:
	return
o:
	f = base.I32_trunc_sat_f64_u(aU)
	goto p
d:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	Fn9162(m, b+640, b+480, 305904, 3535368)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+648))
	J = b + 640
	ao = bK
	goto r
s:
	h = base.I32_trunc_sat_f64_u(aV)
	goto t
e:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	Fn9162(m, b+576, b+464, 303848, 3535440)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto v
w:
	Fn10017(m, 42, 96824)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	j = base.I32_trunc_sat_f64_u(aW)
	goto y
f:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	Fn9162(m, b+576, b+368, 268080, 3535584)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto A
B:
	l = base.I32_trunc_sat_f64_u(aX)
	goto C
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	Fn9162(m, b+576, b+304, 267832, 3535656)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto E
h:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aD
	a0 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a0
	X = 0
	if aD == 7 {
		goto K
	}
	o = X
L:
	if o == 0 {
		p = X
		goto M
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bp
M:
	if p == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[31])))
	if int32(uint32(A)>>16) != p {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	Y = c + bq
	Z = A & 65535
	aa = Z << 3
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(Y+Z+aa&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b8
	cA = *(*float64)(unsafe.Add(a, uint32(Y+aa+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cA
N:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aE
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	Fn9881(m, b+512, b+208, b+192)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if aG != 1 {
		goto O
	}
	if base.F64_eq(a1, float64(46)) != 0 {
		goto b
	}
l:
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aH
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
	ab = 0
	if aH == 7 {
		goto P
	}
	q = ab
Q:
	if q == 0 {
		r = ab
		goto R
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bt
R:
	if r == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[32])))
	if int32(uint32(B)>>16) != r {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ac = c + bu
	ad = B & 65535
	ae = ad << 3
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cd
	cB = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cB
S:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	cg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ch
	Fn9881(m, b+592, b+160, b+144)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cC = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cC
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	ci = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	Fn9907(m, b+576, b+128)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aL
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	af = 0
	if aL == 7 {
		goto T
	}
	s = af
U:
	if s == 0 {
		t = af
		goto V
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = by
V:
	if t == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[33])))
	if int32(uint32(C)>>16) != t {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ag = c + bz
	ah = C & 65535
	ai = ah << 3
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cj
	cD = *(*float64)(unsafe.Add(a, uint32(ag+ai+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cD
W:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	aO = 4682152069384110080
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aM
	cm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto J
F:
	if aC == 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b7
	bo = Fn10003(m, b+240)
	a = m.M
	if bo == 0 {
		goto b
	}
	goto h
K:
	o = base.I32_trunc_sat_f64_u(a0)
	goto L
k:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ca
	Fn9162(m, b+576, b+224, 264792, 3535728)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto N
O:
	if base.I32_wrap_i64(aG) != 1 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(a1) == 46 {
		goto b
	}
	goto l
P:
	q = base.I32_trunc_sat_f64_u(a2)
	goto Q
m:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	Fn9162(m, b+576, b+176, 244960, 3535800)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto S
T:
	s = base.I32_trunc_sat_f64_u(a3)
	goto U
n:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	Fn9162(m, b+576, b+112, 245008, 3535872)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto W
G:
	u = base.I32_trunc_sat_f64_u(a4)
	goto H
i:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn9162(m, b+576, b+32, 306640, 3535944)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, b, al, am, g, d, an, ao, ap, aq, ar, C, as, at, D, h int32
	var au, av, E, aw, ax, ay, az, aA, aB, k, l, F, aC, aD, aE, aF int32
	var aG, aH, aI, G, H, I, i, aJ, J, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, K, L, N, e, O, P, aW, aX, j int32
	var c, Q, R, S, aY, aZ, a0, a1, a2, a3, a4, T, a5, a6, U, a7 int64
	var n, V, a8, a9, ba, o, s, W, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, X, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, Y, Z, bz, bA, t, bB, bC, p, bD, u, bE, bF, bG, aa, bH int64
	var bI, bJ, bK, ab, f, bL, bM, bN, bO, bP, ac, bQ, ad, ae, bR, bS int64
	var bT, bU, bV, bW, q, bX, v, af, bY, bZ, b0, b1, b2 int64
	var r, b3, ag, ah, b4, ai, b5, w, x, b6, aj, y, b7, z, b8, b9 float64
	var ca, cb, cc, cd, A, ce, B, cf float64
	ak = m.G0
	b = ak - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(al-(b+1024)) < 131073 {
		goto e
	}
	Fn8678(m, b+1024)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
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
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	b3 = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	R = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = R
	aY = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aY
	Fn9900(m, b+992, b+608, b+592)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	Fn10157(m, b+976, b+576, 111328, 4618824)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	Fn9881(m, b+784, b+560, b+544)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(T+-1) {
		goto k
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto b
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = r
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bK
	ca = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ca
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	aO = Fn10113(m, aN+7452, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(aO)
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ab
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	bL = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	Fn7140(m, b+768, b+512, aP, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	cb = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cb
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ac
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	Fn10157(m, b+944, b+416, 111736, 4619328)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	bR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+944))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	Fn3492(m, b+768, aS, b+400)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn10157(m, b+912, b+384, 214592, 4619400)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bW
	Fn10157(m, b+896, b+368, 128032, 4619472)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if q == 0 {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if q != 7 {
		B = A
		v = q
		goto f
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		B = A
		v = q
		goto f
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(K)
	L = g + K
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[35]))))
	ce = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	B = ce
	v = bX
f:
	N = 5
	Fn9120(m, b+880, N)
	a = m.M
	cf = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = g + base.I32_trunc_sat_f64_u(cf)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(bU)
	O = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bR)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cc
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = cd
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = B
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(N)
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if P != 0 {
		goto n
	}
	aW = Fn10115(m, 615424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aW)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	Fn9394(m, b+768, b+352, 2371920, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	j = b + 880
c:
	b1 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b2
	m.G0 = b + 3072
	return
a:
	return
b:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	b4 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = U
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	Fn10157(m, b+768, b+320, 262976, 4618896)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n
	ai = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ai
	if n == 0 {
		goto g
	}
	C = base.I32_trunc_sat_f64_u(ai)
	if n != 7 {
		goto o
	}
	if C == 0 {
		goto g
	}
o:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a8
	Fn10157(m, b+896, b+304, 214592, 4618968)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ba
	Fn10157(m, b+768, b+288, 128032, 4619040)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if o == 0 {
		goto p
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if o != 7 {
		x = w
		s = o
		goto h
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		x = w
		s = o
		goto h
	}
p:
	x = float64(0)
	s = 7
h:
	D = 4
	Fn9120(m, b+864, D)
	a = m.M
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = g + base.I32_trunc_sat_f64_u(b6)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(s)
	au = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(au)
	av = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4693368118779576320
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693532014731591680
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	if E != 0 {
		goto q
	}
	aw = Fn10115(m, 615320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aw)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	Fn9394(m, b+768, b+272, 2371776, b+256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
r:
	if base.I32_wrap_i64(n) != 72 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+C)+12))
	if ay == 0 {
		goto t
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	Fn10157(m, b+848, b+176, 111680, 4619112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	Fn9870(m, b+768, b+160, b+144, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Y
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn3492(m, b+944, aF, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	Fn10157(m, b+768, b+48, 214592, 4619184)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	aj = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aj
	if t == 0 {
		goto d
	}
	if t != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(aj) == 0 {
		goto d
	}
u:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	Fn10157(m, b+768, b+32, 128032, 4619256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if p == 0 {
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if p != 7 {
		z = y
		u = p
		goto j
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		z = y
		u = p
		goto j
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(G)
	H = g + G
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[35]))))
	b7 = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	z = b7
	u = bD
j:
	I = 3
	Fn9120(m, b+768, I)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bF
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	i = g + base.I32_trunc_sat_f64_u(b8)
	aJ = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693533182962696192
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = b9
	bG = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = z
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	if J != 0 {
		goto v
	}
	aK = Fn10115(m, 615384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aK)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	Fn9394(m, b+768, b+16, 2371848, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = b + 896
	goto c
k:
	if T == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	aq = Fn10003(m, b+528)
	a = m.M
	if aq != 0 {
		goto l
	}
	goto b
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
q:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(E)
	goto r
s:
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	Fn10157(m, b+816, b+240, 111680, 6265536)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = by
	Fn9870(m, b+768, b+224, b+208, b+192)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto i
t:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	k = Fn10049(m, aB, 72)
	a = m.M
	l = g + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	bm = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	Fn10109(m, k, F, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(k)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	bo = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	Fn9301(m, b+768, b+96, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
v:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(J)
	j = b + 896
	goto c
n:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(P)
	j = b + 880
	goto c
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, f, q, i, am, an, r, s, x, y, ao, ap, g int32
	var j, aq, d, z, ar, as, at, au, av, aw, k, ax, ay, A, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, a2, C, h, l int32
	var a3, e, D, a4, a5, a6, a7, a8, a9, ba, bb, bc, n, bd, be, bf int32
	var c, t, bg, bh, bi, bj, E, bk, F, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, G, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, H, I, J int64
	var K, bE, u, L, N, bF, bG, bH, bI, O, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, v, bY, bZ, b0, P, b1, b2 int64
	var b3, b4, b5, b6, b7, Q, b8, b9, ca, w, o, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, ck, cl, cm, R, cn, co, cp, cq, cr, S, cs, ct int64
	var cu, cv, cw, T, cx, cy, cz, cA, U, V, cB, cC, W, X, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM int64
	var cN, Y, cO, cP, cQ, Z, aa, p, cR, ab, cS, ac, ad, ae, cT, af float64
	var cU, ag, cV, cW, cX, ah, ai float64
	aj = m.G0
	b = aj - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ak-(b+1120)) < 131073 {
		goto d
	}
	Fn8678(m, b+1120)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn10114(m, l1, 1)
	a = m.M
	i = f + q
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = cN
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto p
	}
	Fn10056(m, q)
	a = m.M
p:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bh
	Fn10157(m, b+1104, b+752, 743256, 5619480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	an = Fn10129(m, b+736, 683032, 8)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = base.F64_convert_i32_u(r)
	if an == 0 {
		goto q
	}
	E = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = E
	s = f + r
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(x)
	y = f + x
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[40]))))
	cO = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bk
	cP = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cP
	F = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = F
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bl
	Fn10157(m, b+1008, b+720, 80, 5619552)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bn
	Fn10157(m, b+992, b+704, 368, 5619624)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bp
	g = b + 912
	j = b + 688
	aq = m.G0
	d = aq - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if z == 6 {
		goto r
	}
	if z != 33 {
		goto s
	}
	bq = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	Fn8721(m, d+32, d+16)
	a = m.M
	bs = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bt
	Fn8779(m, g, d)
	a = m.M
e:
	m.G0 = d + 48
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(G+-1) {
		goto t
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) == 1 {
		goto f
	}
g:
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
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = Y
	A = f + r
	O = int64(*(*uint8)(unsafe.Add(a, uint32(A)+32)))
	cS = *(*float64)(unsafe.Add(a, uint32(A)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bJ
	Fn10157(m, b+1072, b+528, 523112, 5619768)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn10157(m, b+1040, b+512, 3152, 5619840)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	Fn9876(m, b+944, b+496, b+480, b+464, b+448)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bX
	Fn10157(m, b+896, b+432, 135208, 5619912)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = v
	bY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bY
	if 1 < uint64(v+-1) {
		goto u
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto h
	}
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if aV != 33 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, _consts[42]))
	if aW != 0 {
		ag = float64(87832)
		goto w
	}
	aX = Fn9365(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = base.F64_convert_i32_u(aX)
w:
	*(*float64)(unsafe.Add(a, uint32(b)+808)) = ag
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	Fn9164(m, b+896, b+192, b+176)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
x:
	cV = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(cV, float64(0)) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(B)
	a2 = *(*int32)(unsafe.Add(a, uint32(f+B)))
	C = f + a2
	S = int64(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[43]))))
	cW = *(*float64)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = S
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cs
	h = b + 792
	l = b + 128
	a3 = m.G0
	e = a3 - 48
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if D == 6 {
		goto z
	}
	if D != 33 {
		goto A
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cu
	Fn8721(m, e+32, e+16)
	a = m.M
	cv = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cw
	Fn8779(m, h, e)
	a = m.M
j:
	m.G0 = e + 48
	T = *(*int64)(unsafe.Add(a, uint32(b)+800))
	if 1 < uint64(T+-1) {
		goto B
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+792))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto b
	}
k:
	Fn10017(m, 42, 243456)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = *(*float64)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+base.I32_trunc_sat_f64_u(cQ))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[45]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(at)>>4) & 1)
	goto e
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto e
f:
	Fn9120(m, b+976, 2)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bx
	Fn10157(m, b+960, b+656, 376, 5619696)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bB
	Fn9306(m, b+896, b+640, b+624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bD
	k = b + 608
	H = *(*int64)(unsafe.Add(a, uint32(k)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto l
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto C
	}
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(J) {
		goto D
	}
	K = J
E:
	u = K
m:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = u
	L = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = N
	bF = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	Fn9895(m, b+880, b+592, b+576, b+560, 1, b+872)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
	Fn10015(m, b+544)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if G == 0 {
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bv
	au = Fn10003(m, b+672)
	a = m.M
	if au == 0 {
		goto g
	}
	goto f
n:
	u = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto m
l:
	cR = *(*float64)(unsafe.Add(a, uint32(k)))
	ab = cR
	goto n
C:
	p = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_ge(p, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		ab = p
		goto n
	}
F:
	bE = Fn9997(m, p)
	a = m.M
	u = bE
	goto m
D:
	K = 9221120237041090560
	goto E
G:
	Fn10017(m, 42, 96824)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cL = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 3168
	return
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+952))
	if aE != 33 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, _consts[42]))
	if aF != 0 {
		ae = float64(87832)
		goto I
	}
	aG = Fn9365(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ae = base.F64_convert_i32_u(aG)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+856)) = ae
	P = 6
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = P
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = P
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b3
	Fn9164(m, b+896, b+384, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
J:
	cT = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(cT, float64(0)) != 0 {
		goto K
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b7
L:
	w = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if w == 0 {
		goto o
	}
	if w != 7 {
		goto M
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.I32_trunc_sat_f64_u(cU) == 0 {
		goto o
	}
M:
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	aQ = Fn10113(m, aP+6330, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(aQ)
	if base.I32_wrap_i64(w) != 32 {
		goto N
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = o
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	Fn8768(m, b+1056, b+256, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	n = b + 1056
	goto c
u:
	if v == 0 {
		goto i
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b0
	aD = Fn10003(m, b+416)
	a = m.M
	if aD == 0 {
		goto i
	}
	goto h
H:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b5
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn9034(m, b+896, b+400, 32, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto J
K:
	aL = *(*int32)(unsafe.Add(a, _consts[42]))
	if aL != 0 {
		af = float64(87832)
		goto O
	}
	aM = Fn9365(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	af = base.F64_convert_i32_u(aM)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+840)) = af
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Q
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ca
	Fn9043(m, b+1088, b+352, b+336)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto L
o:
	Fn10017(m, 42, 97192)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	Fn10157(m, b+928, b+320, 54560, 6309384)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cm
	Fn9870(m, b+1056, b+304, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = b + 1056
	goto c
v:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	a0 = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn9034(m, b+896, b+208, 32, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto x
y:
	if t&4294967295 == 0 {
		goto G
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	Fn9166(m, b+896, b+160, 3152, b+144, 5620128, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = l2
	goto c
z:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	cX = *(*float64)(unsafe.Add(a, uint32(l)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+base.I32_trunc_sat_f64_u(cX))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[45]))))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(int32(uint32(a6)>>4) & 1)
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto j
b:
	Fn9120(m, b+1056, 2)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	Fn10157(m, b+896, b+96, 376, 5620056)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = V
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9306(m, b+896, b+80, b+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = -2251799813685248
	W = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Fn9895(m, b+776, b+48, b+32, b+16, 0, b+768)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	Fn10015(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if T == 0 {
		goto k
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cy
	a7 = Fn10003(m, b+112)
	a = m.M
	if a7 == 0 {
		goto k
	}
	goto b
	goto b
}
func Fn4275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t int32
	var c, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai int64
	e = m.G0
	b = e - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	u = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = u
	v = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = v
	Fn10157(m, b+352, b+240, 436496, 3748992)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	Fn10157(m, b+336, b+224, 248384, 3749064)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d != 81 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn9177(m, b+320, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	Fn9104(m, b+288, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn9103(m, b+256, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn9933(m, b+368, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn9896(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+320, b+208, 436512, 3749136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn10157(m, b+288, b+192, 436528, 3749208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	switch d + -13 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	Fn10157(m, b+256, b+144, 436544, 3749280)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	Fn9494(m, b+256, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn9514(m, b+256, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ap, b, aq, ar, as, at, h, u, c, au, i, k, av, e, y, aw int32
	var ax, ay, az, aA, aB, j, z, v, aC, aD, aE, A, aF, B, w, aG int32
	var aH, aI, aJ, C, l, aK, D, n, aL, aM, E, o, aN, aO, aP, aQ int32
	var aR, F, p, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var d, G, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, H, bc, bd, be int64
	var bf, bg, bh, bi, bj, I, J, K, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, L, N, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, O, q, P, bL, bM, bN, bO, bP, bQ, Q, R int64
	var S, f, T, bR, r, bS, bT, bU, bV, bW, bX, bY, bZ, b0, U, b1 int64
	var V, W, g, X, Y, Z, s, b2, b3, b4, b5, b6, b7, x, b8, aa int64
	var b9, ca, cb, cc, ab, t, ac, cd, ce, cf, cg, ch, ci, cj, ad int64
	var ae, af, ck, ag, ah, ai, aj, ak, al, am, cl, cm, cn, an, co, cp float64
	var cq, ao, cr, cs, ct, cu, cv, cw, cx, cy float64
	ap = m.G0
	b = ap - 3120
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aq-(b+1072)) < 131073 {
		goto e
	}
	Fn8678(m, b+1072)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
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
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(G+-1) {
		goto l
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto f
	}
g:
	Fn10017(m, 42, 885480)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	at = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn10114(m, l2, 1)
	a = m.M
	c = h + u
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a5
	Fn8752(m, l0, b+728)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a7
	i = b + 976
	k = b + 712
	av = m.G0
	e = av - 48
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if y == 6 {
		goto m
	}
	if y != 33 {
		goto n
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a9
	Fn8721(m, e+32, e+16)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
	Fn8779(m, i, e)
	a = m.M
h:
	m.G0 = e + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(H+-1) {
		goto o
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto i
	}
j:
	Fn10017(m, 42, 243880)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if G == 0 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a3
	as = Fn10003(m, b+744)
	a = m.M
	if as == 0 {
		goto g
	}
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = *(*float64)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+base.I32_trunc_sat_f64_u(ck))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[45]))))
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(int32(uint32(ay)>>4) & 1)
	goto h
n:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = -2251799813685248
	be = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bj
	Fn9895(m, b+1056, b+680, b+664, b+648, 0, b+968)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aB != 0 {
		goto p
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ai
	I = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = base.I32_wrap_i64(I)
	if uint32(j) < 3 {
		goto b
	}
	Fn10056(m, u)
	a = m.M
	if j < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(ai) == 0)&base.B2i32(j == 7) != 0 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if K != 1 {
		goto q
	}
	if J != 1 {
		goto c
	}
	if base.F64_ne(ak, aj) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
	l = h + C
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bK
	cl = *(*float64)(unsafe.Add(a, uint32(l)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cl
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = O
	if O == 0 {
		goto r
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = q
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = P
	cn = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cn
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = P
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bP
	Fn9876(m, b+920, b+424, b+408, b+392, b+376)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.F64_convert_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(l0))) = an
	n = h + D
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(n)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bQ
	co = *(*float64)(unsafe.Add(a, uint32(n)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = co
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Q
	if Q == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = an
	R = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = S
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	cq = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bR
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cq
	Fn8869(m, b+992, b+360, b+344, b+328)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bZ
	Fn9933(m, b+920, b+312, b+296, b+280, b+264, b+248)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
	o = h + E
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b0
	cr = *(*float64)(unsafe.Add(a, uint32(o)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cr
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	if U == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ao
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b1
	ct = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ct
	V = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = W
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	Fn8869(m, b+920, b+232, b+216, b+200)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Z
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	Fn9933(m, b+920, b+184, b+168, b+152, b+136, b+120)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	b8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	if x == 0 {
		goto k
	}
	if x != 7 {
		goto u
	}
	cu = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(cu) == 0 {
		goto k
	}
u:
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	aQ = Fn10113(m, aP+7954, u)
	a = m.M
	aa = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(aQ)
	b9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9892(m, b+920, b+104, b+88)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	p = h + F
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(p)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cc
	cv = *(*float64)(unsafe.Add(a, uint32(p)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cv
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cw = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ab
	if ab == 0 {
		goto v
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = t
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ac
	cx = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cx
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn9933(m, b+920, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	cy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cy
	if ad == 0 {
		goto w
	}
	m.G0 = b + 3120
	return
o:
	if H == 0 {
		goto j
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	az = Fn10003(m, b+696)
	a = m.M
	if az == 0 {
		goto j
	}
	goto i
w:
	Fn10017(m, 43, 262008)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 43, 262008)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 97192)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 43, 262008)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 43, 262008)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 43, 262008)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 43, 261960)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	Fn10157(m, b+1040, b+568, 376, 6033480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = j + -6
	if 27 < uint32(A) {
		goto d
	}
	if int32(1)<<(uint(A)%32)&134217731 == 0 {
		goto d
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	Fn8763(m, b+952, b+552)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+952))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	am = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	N = *(*int64)(unsafe.Add(a, uint32(b)+960))
	if N != 1 {
		goto x
	}
	if L != 1 {
		goto b
	}
	if base.F64_eq(al, am) != 0 {
		goto d
	}
	goto b
q:
	z = base.I32_wrap_i64(J)
	v = base.I32_wrap_i64(K)
	if v&-129 != 67 {
		goto y
	}
	if z&-129 == 67 {
		goto z
	}
y:
	if v != z {
		goto c
	}
	if v != 4 {
		goto A
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bn
	aC = Fn10146(m, b+632, b+616)
	a = m.M
	if aC != 0 {
		goto c
	}
	goto b
z:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	aD = Fn10130(m, b+600, b+584)
	a = m.M
	if aD != 0 {
		goto b
	}
	goto c
A:
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(aj) {
		goto c
	}
	goto b
d:
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bF
	Fn8763(m, b+936, b+472)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bJ
	Fn9299(m, b+920, b+456, b+440)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
x:
	B = base.I32_wrap_i64(L)
	w = base.I32_wrap_i64(N)
	if w&-129 != 67 {
		goto B
	}
	if B&-129 == 67 {
		goto C
	}
B:
	if w != B {
		goto b
	}
	if w != 4 {
		goto D
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bz
	aG = Fn10146(m, b+536, b+520)
	a = m.M
	if aG == 0 {
		goto d
	}
	goto b
C:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bD
	aH = Fn10130(m, b+504, b+488)
	a = m.M
	if aH == 0 {
		goto b
	}
	goto d
D:
	if base.I32_trunc_sat_f64_u(al) == base.I32_trunc_sat_f64_u(am) {
		goto d
	}
	goto b
	goto b
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var ai, a, aj, ak, x, h, y, z, e, al, am, an, ao, ap, aq, ar int32
	var as, A, B, f, C, p, at, au, av, D, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, i, j, E int32
	var F, aP, aQ int32
	var c, aR, aS, aT, aU, G, H, aV, aW, aX, aY, aZ, a0, g, a1, a2 int64
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, I, J int64
	var bh, K, bi, bj, bk, bl, bm, L, bn, q, r, k, bo, bp, N, bq int64
	var br, O, bs, l, bt, bu, bv, bw, bx, by, P, bz, s, t, n, bA int64
	var bB, Q, bC, bD, bE, bF, bG, R, bH, u, v, o, bI, bJ, S, bK int64
	var bL, T, U, V, W, X, Y, bM, bN, bO, bP, bQ, bR, bS, bT, Z int64
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var w, d, b5, aa, ab, b6, b7, ac, ad, b8, b9, ae, af, ca, cb, ag float64
	var ah float64
	ai = m.G0
	a = ai - 3072
	m.G0 = a
	if 33030144 <= uint32(a+992) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(aj-(a+992)) < 131073 {
		goto h
	}
	Fn8678(m, a+992)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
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
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	x = 0
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	y = Fn10106(m, x, 2)
	b = m.M
	z = h + y
	*(*int32)(unsafe.Add(b, uint32(z))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(y)
	e = h + l1
	al = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	w = base.F64_convert_i32_u(l1)
	d = float64(0)
o:
	aR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aS
	Fn10157(m, a+960, a+672, 164720, 2872896)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if an != 72 {
		goto p
	}
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+960))
	ao = *(*int32)(unsafe.Add(b, uint32(h+base.I32_trunc_sat_f64_u(b5))))
	ab = base.F64_convert_i32_u(ao)
q:
	if base.F64_lt(d, ab) != 0 {
		goto i
	}
r:
	aQ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if aQ == 0 {
		goto s
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = b2
	Fn10004(m, l0, a+608, a+592)
	b = m.M
t:
	m.G0 = a + 3072
	return
a:
	return
i:
	aZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a0
	Fn10157(m, a+928, a+576, 164720, 2872968)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = d
	A = *(*int32)(unsafe.Add(b, uint32(a)+936))
	if A != 72 {
		goto u
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto j
	}
	f = base.I32_trunc_sat_f64_u(d)
v:
	if 2147483646 < uint32(f) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto k
	}
	b6 = *(*float64)(unsafe.Add(b, uint32(a)+928))
	C = base.I32_trunc_sat_f64_u(b6)
	p = h + C
	at = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(at) <= uint32(f) {
		goto c
	}
	au = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(au) <= uint32(f) {
		goto c
	}
	av = *(*int32)(unsafe.Add(b, uint32(p)+4))
	g = *(*int64)(unsafe.Add(b, uint32(h+av+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = g
d:
	J = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bh
	if base.I32_wrap_i64(J) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_convert_i32_u(C)
	K = 72
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = K
	bi = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bi
	Fn9424(m, a+880, a+464, f)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
x:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bk
e:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 37
	b7 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = b7
	bl = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bm
	L = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = L
	bn = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bn
	Fn10157(m, a+3056, a+448, 105440, 2873040)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = r
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	bo = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bp
	Fn9870(m, a+816, a+432, a+416, a+400)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+824))
	if 1 < uint64(N+-1) {
		goto y
	}
	ac = *(*float64)(unsafe.Add(b, uint32(a)+816))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto l
	}
m:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 37
	b9 = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = b9
	P = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = P
	bz = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bz
	Fn10157(m, a+3056, a+288, 105208, 2873184)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = t
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = s
	bA = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bB
	Fn9870(m, a+768, a+272, a+256, a+240)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if 1 < uint64(Q+-1) {
		goto z
	}
	ae = *(*float64)(unsafe.Add(b, uint32(a)+768))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto n
	}
f:
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 37
	cb = *(*float64)(unsafe.Add(b, uint32(e)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = cb
	R = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = R
	bH = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bH
	Fn10157(m, a+3056, a+192, 105184, 2873328)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = v
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = u
	bI = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bJ
	Fn9870(m, a+736, a+176, a+160, a+144)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(S+-1) {
		goto A
	}
	ag = *(*float64)(unsafe.Add(b, uint32(a)+736))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto g
	}
b:
	d = base.F64_add(d, float64(1))
	goto o
B:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	aq = Fn10149(m, a+640, a+624)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto r
	}
	goto i
p:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aU
	Fn9872(m, a+3056, a+656)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	G = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = G
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = aa
	H = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = H
	if G != H {
		goto B
	}
	ab = aa
	goto q
c:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = I
	goto d
u:
	if A&-129 != 67 {
		goto C
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	Fn9060(m, a+3056, a+528, a+512)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ba
	goto e
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	B = 0
E:
	f = B
	goto v
D:
	B = -1
	goto E
k:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = a4
	Fn9878(m, a+896, a+496, a+480)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
w:
	if g&4398046511104 != 0 {
		D = a + 3056
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
C:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = be
	Fn9878(m, a+3056, a+560, a+544)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bg
	goto e
l:
	b8 = *(*float64)(unsafe.Add(b, uint32(e)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+864)) = b8
	O = int64(*(*uint8)(unsafe.Add(b, uint32(e)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = O
	bs = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bs
	Fn10157(m, a+848, a+368, 6328, 2873112)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	bt = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = by
	Fn9876(m, a+3056, a+352, a+336, a+320, a+304)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
y:
	if N == 0 {
		goto m
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = br
	aC = Fn10003(m, a+384)
	b = m.M
	if aC == 0 {
		goto m
	}
	goto l
n:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bF
	Fn10157(m, a+3056, a+208, 133880, 2873256)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bG
	ca = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	*(*float64)(unsafe.Add(b, uint32(a)+944)) = ca
	goto f
z:
	if Q == 0 {
		goto f
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bD
	aH = Fn10003(m, a+224)
	b = m.M
	if aH == 0 {
		goto f
	}
	goto n
g:
	aM = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if aM == 0 {
		goto F
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = U
	V = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = V
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	Fn9303(m, a+3056, a+112, a+96, -378767545)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	bM = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bP
	Fn9870(m, a+3056, a+80, a+64, a+48)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bR
	goto b
A:
	if S == 0 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bL
	aL = Fn10003(m, a+128)
	b = m.M
	if aL != 0 {
		goto b
	}
	goto g
F:
	i = Fn10049(m, al, 72)
	b = m.M
	j = h + i
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 2
	E = 16
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = i + E
	F = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = F
	bS = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bT
	Fn10109(m, i, F, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(j))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(i)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	bU = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a))) = bW
	Fn9301(m, a+3056, a+E, a)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bY
	goto b
s:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b4
	goto t
}
func Fn5556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, av, aw, ax, ay, az, aA, p, w, x, y, aB, aC, z, A int64
	var aD, aE, B, C, aF, aG, D, E, aH, aI, F, aJ, aK, aL, aM, aN int64
	var f, G, H, I, aO, aP, J, K, aQ, aR, L, aS, aT, aU, aV, N int64
	var O, aW, q, aX, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, a7, a8 int64
	var P, a9, ba, bb, Q, bc, bd, R, be, bf, bg, bh, bi, bj, S, e int64
	var T, U, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, V, W int64
	var bu, b, X, r, bv, bw, Y, bx, o, by, bz, Z, bA, bB, bC, bD int32
	var bE, bF, g, aa, d, bG, bH, bI, ab, bJ, bK, bL, ac, ad, bM, bN int32
	var bO, ae, bP, bQ, bR, af, bS, ag, bT, bU, bV, bW, bX, ah, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, s, ai, b6, aj, ak, al, b7, t, b8, b9 int32
	var ca, cb, u, cc, am, v, cd, ce, cf, an, ao, ap, cg, j, h, k int32
	var ch, aq, ci, ar, as, cj, ck int32
	var cl, cm, l, cn, co, at, au float64
	_ = bz
	c = 0
	bu = m.G0
	b = bu - 896
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	X = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if X != 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= bv {
		goto q
	}
	p = -2251799813685248
r:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
j:
	w = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	Fn10157(m, b+864, b+472, 139696, 4706952)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if g|128 != 195 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = aa + base.I32_trunc_sat_f64_u(cl)
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bG + -10 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
a:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
k:
	m.G0 = b + 896
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = j
	bo = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = br
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if k == 0 {
		goto f
	}
	ch = 0
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	if aq == ch {
		goto f
	}
	if uint32(k) < uint32(aq) {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, _consts[57]))
	ar = int32(uint32(k) >> 5)
	as = ci + ar&134217472 + ar&224
	bs = *(*int64)(unsafe.Add(a, uint32(as)))
	bt = *(*int64)(unsafe.Add(a, uint32(as)+16))
	if bs&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(bt^-1) == 0 {
		goto f
	}
x:
	cj = *(*int32)(unsafe.Add(a, _consts[58]))
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(cj+int32(uint32(k)>>9)))) = uint8(ck)
f:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto k
l:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	Fn9150(m, b+752, b+248, b+232, u)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*float64)(unsafe.Add(a, uint32(b)+784))
	v = am + base.I32_trunc_sat_f64_u(co)
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cd) < 3 {
		goto y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 2 < uint32(ce) {
		goto z
	}
y:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = S
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+528))
	if 1 < uint64(U+-1) {
		goto A
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+520))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto g
	}
	j = 2
	h = b + 752
	goto c
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	Fn10157(m, b+848, b+136, 594632, 4708320)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	j = 3
	h = b + 848
	goto c
B:
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	R = 4693483086464155648
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	ca = Fn10130(m, b+168, b+152)
	a = m.M
	if ca == 0 {
		goto a
	}
	goto m
n:
	s = l1 + 64
C:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ai
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if b6 == ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if a9 == 38 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
F:
	t = s
G:
	ba = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bb
	b8 = *(*int32)(unsafe.Add(a, _consts[55]))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b9 == 2 {
		goto C
	}
	u = b8
	goto l
p:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aw
	switch X + -1 {
	case 0:
		goto H
	case 1:
		goto n
	case 2:
		goto I
	default:
	}
	bx = m.G0
	o = bx - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(o))) = 33554836
	by = *(*int32)(unsafe.Add(a, _consts[59]))
	bz = Fn9991(m, by, 33554854, o)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	i = *(*int64)(unsafe.Add(a, uint32(l1+bw)+168))
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
		goto j
	}
	if i&4398046511104 == 0 {
		p = i
		goto r
	}
	Y = b + 736
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	az = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aA
	Fn10015(m, b+504)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = bD
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bC != 0 {
		goto J
	}
	goto o
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = Z
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bA == Z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	Fn10015(m, b+488)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	aX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a2
	Fn9927(m, b+800, 2, bV+7355, b+360, r, b+344, b+328, 1, b+568)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	Fn9870(m, b+552, b+312, b+296, b+280)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn9115(m, b+784, b+264)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b5 != 2 {
		u = 0
		goto l
	}
	goto n
i:
	q = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto h
K:
	if base.F64_ge(l, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto i
	}
L:
	aW = Fn9997(m, l)
	a = m.M
	q = aW
	goto h
M:
	N = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(N) {
		goto N
	}
	O = N
O:
	q = O
	goto h
e:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	Fn10157(m, b+848, b+24, 594632, 4707024)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn10157(m, b+832, b+8, 594416, 4707096)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	j = 1
	h = b + 832
	goto c
P:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	L = 4693359460125507584
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	bZ = Fn10130(m, b+88, b+72)
	a = m.M
	if bZ == 0 {
		goto a
	}
	goto e
v:
	if g != 195 {
		goto Q
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ah = bW
R:
	if ah != 80 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	J = 4693483842378399744
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = I
	bY = Fn10130(m, b+456, b+440)
	a = m.M
	if bY != 0 {
		goto m
	}
	goto a
t:
	if g != 195 {
		goto S
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	af = bQ
T:
	if af != 68 {
		goto a
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	aH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	F = 4693421032776663040
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	bS = Fn10130(m, b+424, b+408)
	a = m.M
	if bS == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(r)
	ag = aa + r
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aJ
	cm = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cm
	aK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	Fn10157(m, b+816, b+392, 594632, 4708176)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aN
	Fn10157(m, b+736, b+376, 137896, 4708248)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	bV = *(*int32)(unsafe.Add(a, _consts[34]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+736))
	G = *(*int64)(unsafe.Add(a, uint32(b)+744))
	H = G + -1
	if 3 < uint64(H) {
		goto i
	}
	switch base.I32_wrap_i64(H) {
	default:
		goto M
	case 1, 2:
		goto i
	case 3:
		goto K
	}
s:
	if g != 195 {
		goto U
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ae = bN
V:
	if ae != 83 {
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = C
	aF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aG
	D = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = C
	bP = Fn10130(m, b+200, b+184)
	a = m.M
	if bP != 0 {
		goto e
	}
	goto a
u:
	if g != 195 {
		goto W
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ac = bK
X:
	ad = ac & 65535
	switch ad + -80 {
	case 0:
		goto B
	case 1, 2:
		goto a
	case 3:
		goto P
	default:
	}
	if ad != 68 {
		goto a
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	B = 4693547751491764224
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	bM = Fn10130(m, b+120, b+104)
	a = m.M
	if bM != 0 {
		goto e
	}
	goto a
w:
	if g != 195 {
		goto Y
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ab = bH
Z:
	if ab != 68 {
		goto a
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	aB = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	z = 4693529472110952448
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	bJ = Fn10130(m, b+56, b+40)
	a = m.M
	if bJ != 0 {
		goto e
	}
	goto a
Y:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ab = bI
	goto Z
W:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ac = bL
	goto X
U:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ae = bO
	goto V
S:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	af = bR
	goto T
Q:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ah = bX
	goto R
N:
	O = 9221120237041090560
	goto O
D:
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = b7
	goto F
E:
	cn = *(*float64)(unsafe.Add(a, uint32(s)))
	aj = base.I32_trunc_sat_f64_u(cn)
	if aj != 0 {
		goto aa
	}
	ak = 2
ab:
	*(*int32)(unsafe.Add(a, _consts[55])) = ak
	if aj != 0 {
		goto ac
	}
	al = l1 + 48
ad:
	t = al
	goto G
aa:
	ak = 1
	goto ab
ac:
	al = s
	goto ad
z:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = *(*int64)(unsafe.Add(a, uint32(am+cf)+16))
	if e == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = T
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		an = b + 520
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
g:
	if u != 2 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto k
A:
	ao = 2
	ap = b + 752
	if U == 0 {
		j = ao
		h = ap
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	cg = Fn10003(m, b+216)
	a = m.M
	if cg == 0 {
		j = ao
		h = ap
		goto c
	}
	goto g
	goto g
}
func Fn5715(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var ap, a, aq, ar, r, g, s, t, as, at, au, av, aw, ax, ay, u int32
	var p, az, d, v, aA, aB, w, aC, q, aD, aE, aF, x, aG, aH, j int32
	var aI, k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, n, o, y, z, a5, h, a6 int32
	var c, a7, a8, a9, ba, bb, bc, A, B, bd, be, bf, bg, C, bh, D int64
	var E, bi, bj, bk, bl, e, bm, bn, bo, bp, f, F, G, bq, br, H int64
	var I, bs, J, bt, K, L, N, O, l, bu, bv, bw, bx, by, bz, P int64
	var Q, bA, bB, bC, bD, R, S, T, U, bE, bF, V, W, X, Y, Z int64
	var aa, bG, bH, ab, ac, ad, ae, bI, bJ, bK, bL, af, ag, ah, ai, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, aj, ak, bU, bV, bW, bX, al, bY, bZ int64
	var b0, b1, b2, am, i, b3, b4, b5, b6, b7 int64
	var b8, b9, an, ao, ca, cb float64
	ap = m.G0
	a = ap - 2912
	m.G0 = a
	if 33030144 <= uint32(a+864) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(aq-(a+864)) < 131073 {
		goto j
	}
	Fn8678(m, a+864)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = c
	r = 0
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	s = Fn10106(m, r, 2)
	b = m.M
	t = g + s
	*(*int32)(unsafe.Add(b, uint32(t))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(s)
	a7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a8
	Fn10157(m, a+832, a+608, 594632, 4845552)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ba
	Fn10157(m, a+816, a+592, 137896, 4845624)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bc
	Fn10157(m, a+688, a+576, 139696, 4845696)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = A
	av = Fn10129(m, a+560, 97744, 12)
	b = m.M
	if av != 0 {
		goto l
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = be
	aw = Fn10129(m, a+544, 104040, 13)
	b = m.M
	if aw == 0 {
		goto m
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bg
	Fn10157(m, a+688, a+528, 130624, 4845768)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = C
	bh = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bh
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = D
	b8 = *(*float64)(unsafe.Add(b, uint32(a)+816))
	E = C & 4294967295
	if E == 72 {
		goto n
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bj
	Fn9115(m, a+800, a+512)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bl
	Fn10116(m, a+496)
	b = m.M
n:
	u = base.I32_trunc_sat_f64_u(b8)
	p = g + u
	az = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	d = 0
k:
	if E != 72 {
		goto o
	}
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	if v <= d {
		goto d
	}
	if uint32(v) <= uint32(d) {
		goto e
	}
	aA = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if uint32(aA) <= uint32(d) {
		goto e
	}
	aB = *(*int32)(unsafe.Add(b, uint32(p)+4))
	e = *(*int64)(unsafe.Add(b, uint32(g+aB+d<<3)))
	if e == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(e) {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = e
f:
	I = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = I
	bs = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bs
	if base.I32_wrap_i64(I) != 0 {
		goto q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = base.F64_convert_i32_u(u)
	J = 72
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = J
	bt = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bt
	Fn9424(m, a+768, a+448, d)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
q:
	j = d + 1
g:
	K = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = K
	Fn10157(m, a+688, a+432, 139696, 4845840)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = N
	k = 1
	l = 7
	aJ = Fn10129(m, a+416, 106168, 14)
	b = m.M
	if aJ == 0 {
		h = k
		i = l
		goto b
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bv
	Fn10157(m, a+752, a+400, 97528, 4845912)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bx
	aL = Fn10129(m, a+384, 111688, 8)
	b = m.M
	if aL == 0 {
		h = k
		i = l
		goto b
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	Fn10157(m, a+688, a+368, 130592, 4845984)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = P
	Fn10157(m, a+736, a+352, 139696, 4846056)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bB
	aO = Fn10129(m, a+336, 183536, 10)
	b = m.M
	if aO == 0 {
		h = k
		i = l
		goto b
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bD
	Fn10157(m, a+688, a+320, 594416, 4846128)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = R
	Fn10157(m, a+688, a+304, 183536, 4846200)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = T
	Fn10157(m, a+720, a+288, 368, 4846272)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(b, uint32(a)+728))
	if aS != 7 {
		goto r
	}
	ca = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.I32_trunc_sat_f64_u(ca) == 0 {
		h = k
		i = l
		goto b
	}
r:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bF
	Fn10157(m, a+688, a+272, 594416, 4846344)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = V
	Fn10157(m, a+688, a+256, 183536, 4846416)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = X
	Fn10157(m, a+688, a+240, 368, 4846488)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Z
	Fn10157(m, a+704, a+224, 139696, 4846560)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bH
	aX = Fn10129(m, a+208, 469880, 5)
	b = m.M
	if aX == 0 {
		h = k
		i = l
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if aY == 0 {
		goto s
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ac
	ad = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ad
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ae
	Fn9303(m, a+688, a+192, a+176, -378767545)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bL
	Fn10157(m, a+688, a+160, 130592, 4846632)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = af
	Fn10157(m, a+688, a+144, 368, 4846704)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ai
	bM = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ah
	Fn9870(m, a+688, a+128, a+112, a+96)
	b = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		bQ = *(*int64)(unsafe.Add(b, uint32(a)+696))
		*(*int64)(unsafe.Add(b, uint32(a)+776)) = bQ
		bR = *(*int64)(unsafe.Add(b, uint32(a)+688))
		*(*int64)(unsafe.Add(b, uint32(a)+768)) = bR
		d = j
		goto k
	}
a:
	return
c:
	m.G0 = a + 2912
	return
b:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	if b3 != 0 {
		goto t
	}
	cb = *(*float64)(unsafe.Add(b, uint32(a)+800))
	if base.I32_trunc_sat_f64_u(cb) == 0 {
		goto u
	}
t:
	Fn10117(m)
	b = m.M
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = b5
	Fn9116(m, a+688, a)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
u:
	if h == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
d:
	h = 0
	i = 0
	goto b
m:
	am = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = am
	*(*int64)(unsafe.Add(b, uint32(l0))) = am
	goto c
l:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto c
e:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	goto f
o:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bn
	Fn9207(m, a+688, a+480)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bp
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+800))
	q = g + base.I32_trunc_sat_f64_u(b9)
	aD = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aD) < 3 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aE) <= 2 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(b, uint32(q)+4))
	f = *(*int64)(unsafe.Add(b, uint32(g+aF)+16))
	if f == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(f) {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = f
i:
	G = *(*int64)(unsafe.Add(b, uint32(a)+664))
	if 1 < uint64(G+-1) {
		goto x
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+656))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto d
	}
	j = d
	goto g
p:
	if e&4398046511104 != 0 {
		w = a + 688
		*(*int64)(unsafe.Add(b, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto f
h:
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = F
	goto i
w:
	if f&4398046511104 != 0 {
		x = a + 656
		*(*int64)(unsafe.Add(b, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto i
x:
	if G == 0 {
		j = d
		goto g
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = br
	aG = Fn10003(m, a+464)
	b = m.M
	if aG != 0 {
		goto d
	}
	j = d
	goto g
s:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bT
	Fn10157(m, a+688, a+80, 130592, 4846776)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aj
	Fn10157(m, a+688, a+64, 368, 4846848)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bV
	n = Fn10049(m, az, 72)
	b = m.M
	o = g + n
	*(*int64)(unsafe.Add(b, uint32(o)+8)) = 2
	y = 16
	*(*int32)(unsafe.Add(b, uint32(o)+4)) = n + y
	z = 0
	*(*int32)(unsafe.Add(b, uint32(o))) = z
	bW = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bX
	Fn10109(m, n, z, a+48)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(o))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(n)
	al = 72
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = al
	bY = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b0
	Fn9301(m, a+688, a+32, a+y)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = b2
	d = j
	goto k
v:
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(l0))) = b7
	goto c
}
func Fn5722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var as, b, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, D, aO, aP, E, aQ, n, aR, aS, i int32
	var F, o, p, d, G, H, aT, aU, I, aV, aW, aX, aY, aZ, J, a0 int32
	var j, a1, a2, a3, a4 int32
	var c, a5, a6, K, a7, a8, a9, ba, L, bb, bc, bd, be, bf, bg, bh int64
	var bi, bj, N, bk, bl, bm, bn, bo, O, P, q, Q, bp, bq, br, bs int64
	var R, bt, bu, bv, bw, bx, by, bz, bA, bB, S, T, U, V, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, h, bO, bP, bQ, W, X int64
	var r, s, Y, t, bR, bS, bT, bU, u, bV, Z, bW, bX, aa, ab, ac int64
	var bY, bZ, ad, ae, af, f, b0, v, ag, b1, b2, w, b3, b4, x, g int64
	var ah, ai, b5, b6, k, e, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int64
	var ch, aj int64
	var ci, cj, ck, y, ak, z, al, am, cl, an, cm, A, cn, ao, co, B float64
	var C, ap, aq, l, ar float64
	as = m.G0
	b = as - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(at-(b+832)) < 131073 {
		goto h
	}
	Fn8678(m, b+832)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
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
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a6
	Fn10157(m, b+720, b+480, 675816, 5122248)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if K == 0 {
		goto b
	}
	if K != 7 {
		goto k
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(ci) == 0 {
		goto b
	}
k:
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	Fn10157(m, b+816, b+464, 667232, 5122320)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ba
	Fn10157(m, b+800, b+448, 470784, 5122392)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if L == 0 {
		goto l
	}
	if L != 7 {
		goto b
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(cj) != 0 {
		goto b
	}
l:
	bb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bb&4294967167 != 67 {
		goto m
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bd
n:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	Fn10157(m, b+720, b+416, 675816, 5122464)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = N
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bk
	if N&4294967167 != 67 {
		goto o
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bm
p:
	O = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = q
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Q
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = q
	Fn10143(m, b+784, 5, b+640)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn10157(m, b+720, b+384, 667232, 5122536)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
	if base.I32_wrap_i64(R) == 0 {
		goto q
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bx
	Fn9166(m, b+720, b+368, 470784, b+352, 5122608, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bB
	Fn10157(m, b+720, b+336, 667232, 5122680)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn10157(m, b+720, b+320, 597000, 5122752)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	Fn10157(m, b+768, b+304, 596928, 5122824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aG == 0 {
		goto r
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bF
	Fn9166(m, b+720, b+288, 470784, b+272, 5122896, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	bG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bG&4294967167 != 67 {
		goto s
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bI
t:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+720))
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	Fn10157(m, b+720, b+240, 675816, 5122968)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h
	bO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bO
	if h == 0 {
		goto i
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if h != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto i
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = y
	s = h
	z = y
v:
	D = base.B2i32(s != 7) | base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	if D != 0 {
		goto w
	}
	Y = 195
x:
	if D != 0 {
		goto y
	}
	al = float64(675920)
z:
	t = Y
	am = al
A:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = t
	if t&4294967167 != 67 {
		goto B
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
C:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = 4694053458121064448
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bV
	cl = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = u
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	Fn10143(m, b+752, 5, b+560)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	Fn10157(m, b+720, b+176, 675840, 5123184)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ab
	an = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = an
	E = 0
	ac = ab & 4294967295
	if ac == 72 {
		n = E
		goto D
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	Fn9115(m, b+720, b+160)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	Fn10116(m, b+144)
	a = m.M
	cm = *(*float64)(unsafe.Add(a, uint32(b)+800))
	n = base.I32_trunc_sat_f64_u(cm)
D:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	F = base.I32_trunc_sat_f64_u(an)
	o = i + F
	p = i + n
	d = E
	G = aR
	A = float64(0)
	af = 0
E:
	if ac != 72 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H <= d {
		goto d
	}
	if uint32(H) <= uint32(d) {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aT) <= uint32(d) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = *(*int64)(unsafe.Add(a, uint32(i+aU+d<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto G
	}
	w = 1
	B = base.F64_reinterpret_i64(f)
j:
	j = d + 1
	k = w
	l = B
e:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = l
	if G&1 != 0 {
		ar = A
		goto H
	}
	a1 = Fn10113(m, aS+8494, l2)
	a = m.M
	ar = base.F64_convert_i32_u(a1)
H:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = cc
	Fn5722(m, b+720, b+64, l2, b+48, b+32, b+16, b)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		d = j
		G = 1
		A = ar
		af = 6
		goto E
	}
a:
	return
r:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	Fn9072(m, b+720, b+432)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
o:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bo
	Fn9072(m, b+720, b+400)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto p
s:
	bJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	Fn9072(m, b+720, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto t
i:
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bQ
	Fn10157(m, b+720, b+224, 667232, 5123040)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn10157(m, b+720, b+208, 368, 5123112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	ak = *(*float64)(unsafe.Add(a, uint32(b)+720))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ak
	if base.B2i32(r == 0) == 0 {
		s = r
		z = ak
		goto v
	}
	t = 195
	am = float64(675920)
	goto A
w:
	Y = s
	goto x
y:
	al = z
	goto z
B:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	Fn9072(m, b+720, b+192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto C
d:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	cd = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if cd != 0 {
		goto I
	}
	if n == 0 {
		goto J
	}
I:
	Fn10117(m)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	Fn9116(m, b+720, b+96)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto K
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
L:
	m.G0 = b + 2880
	return
F:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b4
	Fn9207(m, b+720, b+128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+728))
	C = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(aX) < 3 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aY) <= 2 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+aZ)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(ai+-1) {
		goto N
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		j = d
		k = x
		l = C
		goto e
	}
	goto d
c:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(F)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	Fn9424(m, b+720, b+80, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	co = *(*float64)(unsafe.Add(a, uint32(b)+720))
	w = b2
	B = co
	goto j
G:
	if f&4398046511104 == 0 {
		goto O
	}
	I = b + 720
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+720))
	v = b0
	ao = cn
P:
	if base.I32_wrap_i64(v) != 0 {
		w = v
		B = ao
		goto j
	}
	goto c
O:
	v = int64(uint64(f)>>43) & 255
	ao = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto P
f:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	goto g
M:
	if g&4398046511104 != 0 {
		J = b + 528
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
N:
	if ai == 0 {
		j = d
		k = x
		l = C
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b6
	a0 = Fn10003(m, b+112)
	a = m.M
	if a0 != 0 {
		goto d
	}
	j = d
	k = x
	l = C
	goto e
K:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto L
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, ag, ah, ai, aj, ak, e, t, al, am, an, u, p, d, v int32
	var ao, ap, w, aq, q, ar, as, at, x, au, av, aw, l, ax, ay, az int32
	var aA, y, f, aB, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, A, g, aQ, B, aR, aS, aT int32
	var c, aU, aV, aW, aX, C, aY, aZ, D, a0, a1, a2, a3, a4, E, F int64
	var a5, G, a6, a7, a8, a9, h, ba, bb, bc, bd, i, H, I, be, bf int64
	var bg, bh, bi, J, K, bj, L, bk, bl, N, bm, bn, O, P, bo, bp int64
	var bq, br, bs, bt, Q, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, R, bH, bI, bJ, bK, bL, n, bM, bN, bO, S, T, bP, bQ int64
	var o, j, bR, bS, U, V, W, X, bT, bU, bV, bW, bX, bY, Y, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, Z int64
	var aa, ab, ca, cb, cc, cd, ac, ad, ce, cf, cg, ch, ci, ae, cj, r float64
	var ck, cl, s, k, cm, cn, co float64
	af = m.G0
	b = af - 2928
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ag-(b+880)) < 131073 {
		goto j
	}
	Fn8678(m, b+880)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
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
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	Fn10157(m, b+864, b+576, 455032, 5382888)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	Fn10157(m, b+848, b+560, 592976, 5382960)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(C+-1) {
		goto n
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto k
	}
b:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2928
	return
a:
	return
k:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	t = e + l1
	ca = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ca
	D = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	Fn9164(m, b+688, b+528, b+512)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cb, float64(0)) != 0 {
		goto o
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	Fn10157(m, b+832, b+256, 243488, 5383032)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = F
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a5
	G = F & 4294967295
	if G == 72 {
		goto p
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	Fn9115(m, b+800, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	Fn10116(m, b+224)
	a = m.M
p:
	cc = *(*float64)(unsafe.Add(a, uint32(b)+816))
	u = base.I32_trunc_sat_f64_u(cc)
	p = e + u
	d = 0
q:
	if G != 72 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v <= d {
		goto d
	}
	if uint32(v) <= uint32(d) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ao) <= uint32(d) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+ap+d<<3)))
	if h == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(h) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h
f:
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = K
	bj = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bj
	if base.I32_wrap_i64(K) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(u)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	Fn9424(m, b+768, b+160, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
t:
	l = d + 1
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	cf = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	Fn10157(m, b+688, b+144, 455032, 5383104)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	Fn10157(m, b+752, b+128, 592976, 5383176)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn10157(m, b+688, b+112, 686680, 5383248)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bq
	cg = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cg
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	Fn10157(m, b+720, b+96, 222304, 5383320)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ch = *(*float64)(unsafe.Add(a, uint32(l4)))
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	y = 3
	Fn9120(m, b+704, y)
	a = m.M
	ci = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = e + base.I32_trunc_sat_f64_u(ci)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bt)
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694291983424815104
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ch
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cf
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	if z != 0 {
		goto u
	}
	aC = Fn10115(m, 703720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(aC)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn9394(m, b+688, b+80, 2464224, b+64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
v:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn9876(m, b+688, b+48, b+32, b+16, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = l
	goto q
n:
	if C == 0 {
		goto b
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	ak = Fn10003(m, b+544)
	a = m.M
	if ak == 0 {
		goto b
	}
	goto k
o:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bG
	aF = *(*int32)(unsafe.Add(a, _consts[63]))
	if aF != 0 {
		ae = float64(87784)
		goto w
	}
	aG = Fn9337(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ae = base.F64_convert_i32_u(aG)
w:
	R = 6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ae
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = R
	Fn9164(m, b+688, b+496, b+480)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_eq(cj, float64(0)) != 0 {
		goto x
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	Fn10157(m, b+816, b+448, 97064, 5383392)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if n == 0 {
		goto y
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if n != 7 {
		j = n
		k = r
		goto c
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		j = n
		k = r
		goto c
	}
y:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bN
	Fn10157(m, b+688, b+432, 392, 5383464)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+688))
	j = bO
	k = ck
c:
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	Fn10157(m, b+688, b+416, 455032, 5383536)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	Fn10157(m, b+688, b+400, 592976, 5383608)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	Fn10157(m, b+688, b+384, 686680, 5383680)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	cm = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cm
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	Fn10157(m, b+688, b+368, 222304, 5383752)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bX
	cn = *(*float64)(unsafe.Add(a, uint32(l4)))
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	A = 3
	Fn9120(m, b+736, A)
	a = m.M
	co = *(*float64)(unsafe.Add(a, uint32(b)+736))
	g = e + base.I32_trunc_sat_f64_u(co)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(bY)
	aQ = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694292601900105728
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = cn
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = k
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	if B != 0 {
		goto z
	}
	aR = Fn10115(m, 703800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aR)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b1
	Fn9394(m, b+688, b+352, 2464296, b+336)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
A:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b9
	Fn9876(m, b+688, b+320, b+304, b+288, b+272)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
e:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = J
	goto f
d:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bg != 0 {
		goto B
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		goto b
	}
B:
	Fn10117(m)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn9116(m, b+688, b+176)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
r:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	Fn9207(m, b+688, b+208)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bd
	cd = *(*float64)(unsafe.Add(a, uint32(b)+800))
	q = e + base.I32_trunc_sat_f64_u(cd)
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ar) < 3 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(as) <= 2 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+at)+16))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(I+-1) {
		goto D
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+640))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) != 1 {
		l = d
		goto g
	}
	goto d
s:
	if h&4398046511104 != 0 {
		w = b + 688
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
h:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	goto i
C:
	if i&4398046511104 != 0 {
		x = b + 640
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
D:
	if I == 0 {
		l = d
		goto g
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	au = Fn10003(m, b+192)
	a = m.M
	if au == 0 {
		l = d
		goto g
	}
	goto d
u:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(z)
	goto v
x:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == 0 {
		goto E
	}
	if S != 7 {
		goto l
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cl) != 0 {
		goto l
	}
E:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
m:
	j = 195
	k = float64(703760)
	goto c
l:
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	Fn9896(m, b+816, b+464)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if o == 0 {
		goto m
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if o != 7 {
		j = o
		k = s
		goto c
	}
	if base.I32_trunc_sat_f64_u(s) != 0 {
		j = o
		k = s
		goto c
	}
	goto m
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(B)
	goto A
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, q, ae, x, af, ag, ah, ai, y, aj, r, i, d int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, j, ax, z int32
	var ay, az, A, aA, aB, aC, B, e, aD, C, aE, aF, aG, aH, D, E int32
	var s, k, aI, aJ, aK, aL, g, F, aM, l int32
	var c, aN, aO, aP, aQ, aR, t, G, n, H, I, aS, aT, aU, aV, J int64
	var K, aW, aX, aY, aZ, a0, a1, L, N, a2, a3, O, a4, a5, P, a6 int64
	var a7, a8, a9, Q, f, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, o, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var R, bA, bB, u, S, bC, bD, v, T, U, bE, V, W, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, h, bT, bU, bV, X int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, w, ca, cb, cc, cd, p, ce, cf, cg, Y, ch, ci, cj, ck, Z float64
	var aa, cl, cm, cn float64
	ab = m.G0
	b = ab - 3104
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ac-(b+1040)) < 131073 {
		goto f
	}
	Fn8678(m, b+1040)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	q = base.I32_wrap_i64(aN)
	if uint32(q+-80) < 12 {
		n = c
		goto b
	}
	if q == 72 {
		n = 0
		goto b
	}
	if q == 195 {
		n = 0
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	Fn9115(m, b+1024, b+576)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aR
	Fn10116(m, b+560)
	a = m.M
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	x = base.I32_trunc_sat_f64_u(b9)
	t = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	G = t & 4294967295
	if G != 0 {
		goto g
	}
	if x != 0 {
		goto g
	}
	n = t
b:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = I
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	Fn9878(m, b+992, b+512, b+496)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aV
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	K = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = K
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aW
	Fn9878(m, b+3088, b+480, b+464)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aZ
	y = 0
	O = n
j:
	if O != 0 {
		goto k
	}
	if y == 0 {
		goto l
	}
k:
	Fn10117(m)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a5
	Fn9116(m, b+3088, b+448)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	w = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = w
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a6
	ca = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ca
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = w
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a7
	cb = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cb
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	cc = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = cc
	cd = *(*float64)(unsafe.Add(a, uint32(d)+56))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cd
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
	al = Fn10113(m, ak+7576, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(al)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	Fn6734(m, b+944, b+432, am, b+416, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn5854(m, b+3088, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	o = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	p = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	Fn10157(m, b+928, b+288, 139696, 5908200)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	aq = Fn10129(m, b+272, 135696, 8)
	a = m.M
	if aq == 0 {
		j = r
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	Fn10157(m, b+3088, b+256, 607976, 5908272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if as != 7 {
		goto m
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		j = r
		goto c
	}
m:
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bt
	cf = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cf
	bu = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	Fn10157(m, b+896, b+240, 607976, 5908344)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bz
	Fn9900(m, b+816, b+224, b+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if R == 0 {
		goto d
	}
	if R != 7 {
		goto n
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.I32_trunc_sat_f64_u(cg) == 0 {
		goto d
	}
n:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn10157(m, b+912, b+192, 843928, 5908416)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = u
	Y = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = Y
	if u == 0 {
		goto d
	}
	if u != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		goto h
	}
d:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = S
i:
	j = 1
c:
	if base.I32_wrap_i64(o) != 2 {
		goto o
	}
	if j == base.I32_trunc_sat_f64_u(p) {
		goto p
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = w
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	z = i + ax
	U = int64(*(*uint8)(unsafe.Add(a, uint32(z)+1120)))
	ci = *(*float64)(unsafe.Add(a, uint32(z)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	bE = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	Fn10157(m, b+3088, b+160, 710904, 5908560)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bF&4294967167 != 67 {
		goto q
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bH
r:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ck = *(*float64)(unsafe.Add(a, uint32(d)+40))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ck
	if A&127 != 67 {
		goto s
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
t:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = o
	if 1 < uint64(o+-1) {
		goto u
	}
	Z = float64(0)
	if base.F64_gt(p, Z)|base.F64_lt(p, Z) != 1 {
		goto e
	}
v:
	aa = float64(868232)
w:
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = 4695724647075807232
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 4695724303478423552
	bT = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4695724921953714176
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 4695724853234237440
	Fn10143(m, b+3088, 7, b+608)
	a = m.M
	cl = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	cm = *(*float64)(unsafe.Add(a, uint32(d)+56))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	B = 3
	Fn9120(m, b+800, B)
	a = m.M
	cn = *(*float64)(unsafe.Add(a, uint32(b)+800))
	e = i + base.I32_trunc_sat_f64_u(cn)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bV)
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4695498903594729472
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cl
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cm
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	if C != 0 {
		goto x
	}
	aE = Fn10115(m, 870552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(aE)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	Fn9394(m, b+3088, b+96, 2583168, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
y:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	Fn9870(m, b+3088, b+64, b+48, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
p:
	aH = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[5]))))
	s = D * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if uint32(aI) <= uint32(k) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6]))) = k + E
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	aK = 72
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(k)>>4)))) = uint8(aK)
	g = k
A:
	F = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	l = aM + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b6
	Fn10109(m, g, 0, b+16)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	Fn10109(m, g, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	m.G0 = b + 3104
	return
a:
	return
g:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	Fn9207(m, b+3088, b+544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a3
	Fn9207(m, b+976, b+528)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = base.B2i32(G == 0) | base.B2i32(x != 0)
	O = t
	goto j
h:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	Fn10157(m, b+3088, b+176, 633520, 5908488)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = v
	if base.I32_wrap_i64(v) != 7 {
		goto i
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(ch) == 0 {
		j = r
		goto c
	}
	goto i
q:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	Fn9072(m, b+3088, b+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
s:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	Fn9072(m, b+720, b+128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto t
e:
	aa = float64(868248)
	goto w
u:
	if o == 0 {
		goto e
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	aB = Fn10003(m, b+112)
	a = m.M
	if aB != 0 {
		goto v
	}
	goto e
x:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(C)
	goto y
z:
	aL = Fn10019(m, E, 72)
	a = m.M
	g = aL
	goto A
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, ay, az, A, c, e, aA, f, p, aB, B, C, D, aC, aD int32
	var aE, aF, E, aG, aH, aI, F, g, aJ, h, q, aK, G, H, I, aL int32
	var aM, aN, J, i, aO, j, r, aP, K, L, N, aQ, aR, aS, aT, O int32
	var k, aU, l, s, aV, P, Q, R, aW, aX, aY, S, aZ, a0, a1, a2 int32
	var a3, a4, T, n, a5, o, t, a6, U, V, W, a7, a8, a9, ba int32
	var d, bb, bc, bd, be, X, Y, bf, bg, Z, aa, bh, bi, bj, bk, ab int64
	var bl, bm, ac, bn, bo, bp, ad, ae, bq, br, bs, bt, bu, bv, bw, bx int64
	var af, ag, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, u, v int64
	var ah, ai, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, w, x, aj, ak int64
	var bU, bV, al, bW, bX, am, bY, bZ, b0, b1, b2, an, ao, b3, b4, b5 int64
	var b6, ap, aq, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, y, z, ar int64
	var as, ch, ci, cj, ck int64
	var cl, cm, at, au, cn, co, cp, cq, cr, cs, ct, av, aw, cu, cv, cw float64
	ax = m.G0
	b = ax - 3040
	m.G0 = b
	if 33030144 <= uint32(b+992) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ay-(b+992)) < 131073 {
		goto c
	}
	Fn8678(m, b+992)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bb == 7 {
		goto m
	}
	e = A
n:
	if e == 0 {
		f = A
		goto o
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aA
o:
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[66])))
	if int32(uint32(p)>>16) != f {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + aB
	C = p & 65535
	D = C << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	cm = *(*float64)(unsafe.Add(a, uint32(B+D+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cm
p:
	X = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	Fn9881(m, b+976, b+624, b+608)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Z
	aa = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aa
	bh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	Fn9906(m, b+800, b+592, b+576)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(ab+-1) {
		goto q
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+800))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto e
	}
f:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bF
	J = 0
	cq = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto r
	}
	i = J
s:
	if i == 0 {
		j = J
		goto t
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aO
t:
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[67])))
	if int32(uint32(r)>>16) != j {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	K = c + aP
	L = r & 65535
	N = L << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(K+L+N&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	cr = *(*float64)(unsafe.Add(a, uint32(K+N+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cr
u:
	u = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ah
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	Fn9870(m, b+944, b+368, b+352, b+336)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
v:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if aS == 0 {
		goto w
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bP
	Fn9166(m, b+928, b+320, 111736, b+304, 3538896, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	O = 0
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 7 {
		goto x
	}
	k = O
y:
	if k == 0 {
		l = O
		goto z
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aU
z:
	if l == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[68])))
	if int32(uint32(s)>>16) != l {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	P = c + aV
	Q = s & 65535
	R = Q << 3
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bR
	ct = *(*float64)(unsafe.Add(a, uint32(P+R+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = ct
A:
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	aj = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aj
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bU
	Fn9870(m, b+720, b+272, b+256, b+240)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(al+-1) {
		goto B
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) == 1 {
		goto i
	}
b:
	T = 0
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cd == 7 {
		goto C
	}
	n = T
D:
	if n == 0 {
		o = T
		goto E
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = a5
E:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[69])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	U = c + a6
	V = t & 65535
	W = V << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	cw = *(*float64)(unsafe.Add(a, uint32(U+W+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cw
k:
	y = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = z
	ar = 4682198798628290560
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ar
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	ch = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		m.G0 = b + 3040
		return
	}
a:
	return
m:
	e = base.I32_trunc_sat_f64_u(cl)
	goto n
d:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = be
	Fn9162(m, b+816, b+640, 244960, 3538536)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto p
e:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	E = c + l1
	cn = *(*float64)(unsafe.Add(a, uint32(E)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cn
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	bn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bn
	Fn10157(m, b+896, b+544, 376, 3538608)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bp
	Fn8763(m, b+768, b+528)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	ae = 4687632310214852608
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bt
	Fn9218(m, b+880, b+512, b+496, b+480)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = 0
	co = *(*float64)(unsafe.Add(a, uint32(l2)))
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bu == 7 {
		goto F
	}
	g = F
G:
	if g == 0 {
		h = F
		goto H
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aJ
H:
	if h == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[70])))
	if int32(uint32(q)>>16) != h {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	G = c + aK
	H = q & 65535
	I = H << 3
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bv
	cp = *(*float64)(unsafe.Add(a, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cp
I:
	af = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	Fn10157(m, b+848, b+448, 3152, 3538752)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	Fn9870(m, b+944, b+432, b+416, b+400)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto v
q:
	if ab == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bm
	aF = Fn10003(m, b+560)
	a = m.M
	if aF == 0 {
		goto f
	}
	goto e
F:
	g = base.I32_trunc_sat_f64_u(co)
	goto G
l:
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bx
	Fn9162(m, b+816, b+464, 245536, 3538680)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto I
r:
	i = base.I32_trunc_sat_f64_u(cq)
	goto s
g:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bJ
	Fn9162(m, b+816, b+384, 269720, 3538824)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
J:
	Fn10017(m, 42, 96824)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	k = base.I32_trunc_sat_f64_u(cs)
	goto y
h:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	Fn9162(m, b+816, b+288, 264544, 3538968)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto A
i:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	S = c + l1
	am = int64(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	cu = *(*float64)(unsafe.Add(a, uint32(S)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = cu
	bY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = am
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b0
	Fn10157(m, b+864, b+208, 376, 3539040)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	Fn8763(m, b+688, b+192)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = an
	ao = 4688374755441508352
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b6
	Fn9218(m, b+816, b+176, b+160, b+144)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	Fn9881(m, b+832, b+128, b+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if a3 == 0 {
		goto J
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cc
	Fn9166(m, b+816, b+96, 175344, b+80, 3539112, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
B:
	if al == 0 {
		goto b
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bX
	aY = Fn10003(m, b+224)
	a = m.M
	if aY == 0 {
		goto b
	}
	goto i
C:
	n = base.I32_trunc_sat_f64_u(cv)
	goto D
j:
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cg
	Fn9162(m, b+816, b+64, 245008, 3539184)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Z, b, aa, ab, ac, j, ad, ae, af, ag, ah, ai, aj, k, ak, al int32
	var am, an, l, ao, ap, aq, ar, n, as, at, au, av, aw, ax, ay, az int32
	var aA, e, aB, aC, o, aD, aE, aF, aG, aH, aI, aJ int32
	var c, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, p, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, q, r, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, s, t int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, g, by, bz, bA, bB, bC int64
	var u, v, bD, bE, bF, bG, bH, bI, bJ, bK, h, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, bT, w, bU, bV, i, bW, bX, bY, bZ, b0, x, y, b1 int64
	var b2, z, A, b3, b4, b5, b6, b7, b8, B, b9, ca, cb, cc, C, D int64
	var cd, ce, E, F, cf, cg, ch, ci, G int64
	var H, I, cj, J, K, L, N, O, P, Q, R, S, ck, T, U, V float64
	var W, X, Y float64
	Z = m.G0
	b = Z - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aa-(b+864)) < 131073 {
		goto i
	}
	Fn8678(m, b+864)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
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
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	Fn10157(m, b+848, b+672, 130592, 4052184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	j = Fn10129(m, b+656, 97168, 4)
	a = m.M
	if j != 0 {
		goto s
	}
	J = base.F64_convert_i32_u(j)
	d = 2
t:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	if 1 < uint64(d+-1) {
		goto u
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+832))
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) != 1 {
		goto b
	}
j:
	f = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	bj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bj
	if 1 < uint64(f+-1) {
		goto v
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+832))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto c
	}
k:
	g = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	if 1 < uint64(g+-1) {
		goto w
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+816))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) != 1 {
		goto d
	}
l:
	i = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bW
	if 1 < uint64(i+-1) {
		goto x
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+800))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) != 1 {
		goto e
	}
m:
	B = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(B+-1) {
		goto y
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto n
	}
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aJ == 0 {
		goto z
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
f:
	m.G0 = b + 2912
	return
a:
	return
s:
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	Fn10157(m, b+832, b+640, 111448, 4052256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	Fn9881(m, b+816, b+624, b+608)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(p+-1) {
		goto A
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+816))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) != 1 {
		goto g
	}
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+816))
	J = cj
	d = a4
	goto t
g:
	aW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	Fn10157(m, b+800, b+576, 107552, 4052328)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	Fn9881(m, b+704, b+560, b+544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
	goto p
A:
	if p == 0 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aV
	af = Fn10003(m, b+592)
	a = m.M
	if af != 0 {
		goto p
	}
	goto g
b:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a8
	Fn10157(m, b+704, b+512, 130592, 4052400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	k = Fn10129(m, b+496, 146776, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(k)
	if k == 0 {
		goto B
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ba
	Fn10157(m, b+784, b+480, 101464, 4052472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	Fn9881(m, b+704, b+464, b+448)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bg
B:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bi
	goto j
u:
	if d == 0 {
		goto b
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a6
	ai = Fn10003(m, b+528)
	a = m.M
	if ai != 0 {
		goto j
	}
	goto b
c:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bn
	Fn10157(m, b+704, b+416, 130592, 4052544)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	l = Fn10129(m, b+400, 127048, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(l)
	if l == 0 {
		goto C
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bp
	Fn10157(m, b+768, b+384, 105512, 4052616)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bt
	Fn9881(m, b+704, b+368, b+352)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bv
C:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bx
	goto k
v:
	if f == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bl
	am = Fn10003(m, b+432)
	a = m.M
	if am != 0 {
		goto k
	}
	goto c
d:
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	Fn10157(m, b+704, b+320, 430920, 4052688)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	n = Fn10129(m, b+304, 143416, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(n)
	if n == 0 {
		goto D
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bE
	Fn10157(m, b+752, b+288, 111328, 4052760)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bI
	Fn9881(m, b+704, b+272, b+256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
D:
	h = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bL
	if 1 < uint64(h+-1) {
		goto E
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+768))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto q
	}
h:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	goto l
w:
	if g == 0 {
		goto d
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	aq = Fn10003(m, b+336)
	a = m.M
	if aq != 0 {
		goto l
	}
	goto d
q:
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	Fn10157(m, b+736, b+224, 214592, 4052832)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	Fn10157(m, b+720, b+208, 143416, 4052904)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if ax != 72 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+720))
	az = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_trunc_sat_f64_u(ck))))
	U = base.F64_convert_i32_u(az)
G:
	e = base.F64_eq(U, float64(1))
r:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(e)
	goto h
E:
	if h == 0 {
		goto h
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	au = Fn10003(m, b+240)
	a = m.M
	if au == 0 {
		goto h
	}
	goto q
H:
	if base.I32_wrap_i64(w) != 1 {
		e = 0
		goto r
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(T) == 1)
	goto r
F:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	Fn9872(m, b+704, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+704))
	w = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if w != 1 {
		goto H
	}
	U = T
	goto G
e:
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	Fn10157(m, b+704, b+160, 130592, 4052976)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	o = Fn10129(m, b+144, 133880, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(o)
	if o == 0 {
		goto I
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b2
	Fn10157(m, b+704, b+128, 102664, 4053048)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	Fn9881(m, b+704, b+112, b+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b6
I:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b8
	goto m
x:
	if i == 0 {
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	aB = Fn10003(m, b+176)
	a = m.M
	if aB != 0 {
		goto m
	}
	goto e
n:
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	Fn10157(m, b+704, b+64, 435272, 4053120)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	Fn9881(m, b+704, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto J
	}
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = E
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto f
y:
	if B == 0 {
		goto o
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	aF = Fn10003(m, b+80)
	a = m.M
	if aF == 0 {
		goto o
	}
	goto n
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto f
z:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto f
}
func Fn7349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var an, a, ao, ap, l, aq, u, ar, as, at, au, v, av, w, d, h int32
	var i, aw, j, n, ax, x, y, z, ay, az, aA, aB, aC, aD, aE, o int32
	var p, A, f, B, q, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU int32
	var c, aV, aW, aX, aY, aZ, r, D, k, E, F, a0, a1, a2, a3, G int64
	var H, a4, a5, a6, a7, a8, a9, I, J, ba, bb, K, bc, bd, be, bf int64
	var L, bg, bh, bi, s, t, bj, bk, bl, bm, bn, bo, bp, bq, N, br int64
	var bs, O, P, bt, bu, Q, bv, bw, g, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, R, S, bP, T, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, U, b1, b2, V, W, X int64
	var Y, b3, b4, Z, aa, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ab int64
	var cf, cg, ac int64
	var ch, ad, ae, ci, af, cj, ck, ag, ah, e, ai, aj, ak, al, am float64
	an = m.G0
	a = an - 2944
	m.G0 = a
	if 33030144 <= uint32(a+896) {
		goto g
	}
	ao = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(ao-(a+896)) < 131073 {
		goto g
	}
	Fn8678(m, a+896)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
g:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c
	aV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	l = base.I32_wrap_i64(aV)
	if uint32(l+-80) < 12 {
		k = c
		goto c
	}
	if l == 72 {
		k = 0
		goto c
	}
	if l == 195 {
		k = 0
		goto c
	}
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aX
	Fn9115(m, a+880, a+608)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aZ
	Fn10116(m, a+592)
	b = m.M
	ch = *(*float64)(unsafe.Add(b, uint32(a)+880))
	u = base.I32_trunc_sat_f64_u(ch)
	r = *(*int64)(unsafe.Add(b, uint32(a)+888))
	D = r & 4294967295
	if D != 0 {
		goto h
	}
	if u != 0 {
		goto h
	}
	k = r
c:
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = E
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = F
	a0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = E
	Fn9878(m, a+848, a+544, a+528)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = a3
	G = 1
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = G
	H = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = H
	a4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a4
	Fn9878(m, a+720, a+512, a+496)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a7
	v = 0
	K = k
p:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bd
	if K != 0 {
		goto q
	}
	if v == 0 {
		goto r
	}
q:
	Fn10117(m)
	b = m.M
	be = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bf
	Fn9116(m, a+720, a+480)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
r:
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 37
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = ad
	w = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	h = d + l1
	L = int64(*(*uint8)(unsafe.Add(b, uint32(h)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = L
	ae = *(*float64)(unsafe.Add(b, uint32(h)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = ae
	if L == 7 {
		goto s
	}
	i = w
t:
	if i == 0 {
		j = w
		goto u
	}
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(d+i)+6)))
	j = aw
u:
	if j == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(b, uint32(d+j<<2&28)+uint32(_consts[71])))
	if int32(uint32(n)>>16) != j {
		goto i
	}
	ax = *(*int32)(unsafe.Add(b, uint32(d+i)+12))
	x = d + ax
	y = n & 65535
	z = y << 3
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bg
	ci = *(*float64)(unsafe.Add(b, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = ci
v:
	s = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = s
	Fn10157(m, a+736, a+448, 245448, 3078312)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bq
	Fn9876(m, a+720, a+432, a+416, a+400, a+384)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = int64(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	af = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = af
	if N != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	aB = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(af))))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(aB)
	o = a + 768
j:
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = 1
	ck = *(*float64)(unsafe.Add(b, uint32(o)))
	ag = base.F64_add(ck, float64(-2))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = ag
	ah = ag
x:
	e = ah
y:
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = ad
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	ai = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = base.I64_extend_i32_u(p)
	if p != 72 {
		goto z
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(e)
A:
	if 2147483646 < uint32(f) {
		goto l
	}
	if base.F64_ne(e, base.F64_convert_i32_u(f)) != 0 {
		goto l
	}
	B = base.I32_trunc_sat_f64_u(ai)
	q = d + B
	aF = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(aF) <= uint32(f) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(aG) <= uint32(f) {
		goto d
	}
	aH = *(*int32)(unsafe.Add(b, uint32(q)+4))
	g = *(*int64)(unsafe.Add(b, uint32(d+aH+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = g
e:
	S = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = S
	bP = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bP
	if base.I32_wrap_i64(S) != 0 {
		goto C
	}
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(B)
	T = 72
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bQ
	Fn9424(m, a+720, a+208, f)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bS
C:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bU
f:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bW
	Fn10157(m, a+800, a+192, 267024, 3078384)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = b0
	Fn9881(m, a+640, a+176, a+160)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+648))
	if 1 < uint64(U+-1) {
		goto D
	}
	aj = *(*float64)(unsafe.Add(b, uint32(a)+640))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) == 1 {
		goto m
	}
n:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ca
	Fn10157(m, a+784, a+48, 267104, 3078600)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ce
	Fn9881(m, a+624, a+32, a+16)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if 1 < uint64(ab+-1) {
		goto E
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+624))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto b
	}
o:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
	m.G0 = a + 2944
	return
a:
	return
h:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a9
	Fn9207(m, a+720, a+576)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = I
	ba = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bb
	Fn9207(m, a+816, a+560)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	v = base.B2i32(D == 0) | base.B2i32(u != 0)
	K = r
	goto p
s:
	i = base.I32_trunc_sat_f64_u(ae)
	goto t
i:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bi
	Fn9162(m, a+720, a+464, 221424, 3078240)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto v
w:
	br = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bs
	Fn9872(m, a+768, a+368)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if base.I32_wrap_i64(O) != 4 {
		goto F
	}
	P = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = P
	bt = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bu
	Q = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = P
	Fn9070(m, a+752, 1, a+336, a+320)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+752))
	ah = cj
	goto x
F:
	if O == 1 {
		o = a + 768
		goto j
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bw
	Fn9067(m, a+720, a+352)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	o = a + 720
	goto j
d:
	R = 0
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = R
	goto e
z:
	if p&127 != 67 {
		goto G
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bG
	Fn9060(m, a+720, a+272, a+256)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bI
	goto f
k:
	if base.F64_gt(e, float64(0)) != 0 {
		goto H
	}
	A = 0
I:
	f = A
	goto A
H:
	A = -1
	goto I
l:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bA
	Fn9878(m, a+720, a+240, a+224)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bC
	goto f
B:
	if g&4398046511104 != 0 {
		C = a + 720
		*(*int64)(unsafe.Add(b, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
G:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bM
	Fn9878(m, a+720, a+304, a+288)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bO
	goto f
b:
	e = base.F64_add(e, float64(-1))
	goto y
m:
	V = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn10157(m, a+720, a+128, 267240, 3078456)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = X
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b4
	Fn10157(m, a+720, a+112, 45288, 3078528)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aa
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	Fn9870(m, a+720, a+96, a+80, a+64)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
D:
	if U == 0 {
		goto n
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b2
	aO = Fn10003(m, a+144)
	b = m.M
	if aO == 0 {
		goto n
	}
	goto m
E:
	if ab == 0 {
		goto o
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a))) = cg
	aU = Fn10003(m, a)
	b = m.M
	if aU == 0 {
		goto o
	}
	goto b
	goto b
}
func Fn9341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, c6, b, aV, c7, c8, c9, aW, J, ag, aX, o, K, ah, aY, aZ int32
	var a0, a1, ai, a2, aj, y, a3, a4, a5, a6, L, ak, z, a7, a8, a9 int32
	var al, am, ba, bb, bc, bd, be, da, an, N, bf, bg, db, bh, O, ao int32
	var dc, bi, ap, bj, bk, A, bl, bm, f, c, d, p, P, dd, aq, B int32
	var bn, bo, bp, bq, Q, br, de, df, bs, bt, C, ar, dg, bu, dh, bv int32
	var bw, di, bx, R, dj, as, at, S, by, bz, dk, T, au, U, dl, bA int32
	var D, bB, bC, dm, bD, bE, dn, bF, av, do, dp, bG, aw, bH, bI, E int32
	var bJ, dq, dr, ax, ay, az, ds, bK, dt, q, du, bL, bM, bN, dv, dw int32
	var dx, V, aA, dy, dz, bO, bP, bQ, bR, bS, bT, r, dA, aB, aC, dB int32
	var bU, s, aD, bV, bW, W, X, aE, dC, bX, Y, aF, t, dD, dE, dF int32
	var dG, dH, F, bY, Z, aG, dI, bZ, b0, b1, b2, dJ, aH, b3, b4, b5 int32
	var b6, b7, b8, b9, dK, ca, cb, cc, aI, dL, aa, cd, dM, ce, cf, dN int32
	var cg, e, ch, ci, ab, cj, ck, ac, dO, dP, dQ, dR, dS, g, dT, G int32
	var u, cl, dU, j, cm, aJ, cn, co, cp, dV, dW, dX, dY, dZ, cq, aK int32
	var d0, d1, H, ad, k, aL, cr, d2, d3, d4, d5, d6, d7, cs, d8, aM int32
	var ct, aN, ae, af, d9, cu, ea, cv, eb, ec, cw, ed, cx, cy, ee, cz int32
	var cA, ef, eg, eh, cB, ei, ej, ek, el, h, l, v, em, en, eo, cC int32
	var ep, cD, cE, cF, cG, eq, er, cH, es, et, eu, cI, cJ, cK, cL, cM int32
	var ev, ew, ex, cN, cO, ey, cP, cQ, ez, eA, eB, cR, eC, eD, aO, eE int32
	var eF, eG, aP, eH, eI, cS, eJ, eK, eL, eM, eN, cT, cU, eO, cV, cW int32
	var eP, eQ, eR, cX, eS, eT, aQ, eU, eV, eW, aR, eX, eY, cY, eZ, e0 int32
	var e1, e2, e3 int32
	var cZ, e4, e5, e6, e7, e8, e9, aS, fa, aT, n, c0, fb, fc, fd, fe int64
	var c1, c2, ff, fg, c3, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, c4, fv, fw, fx, fy, c5 int64
	var fz, i, aU, fA, I, w, fB, fC, fD, fE float64
	_, _, _, _ = dS, d3, ej, en
	x = l5
	c6 = m.G0
	b = c6 - 288
	m.G0 = b
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aV = base.I32_wrap_i64(cZ)
	if aV == 7 {
		aT = cZ
		goto x
	}
	if aV != 36 {
		goto y
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e7
	Fn9343(m, b+224, b+208, b+192)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c8 != 0 {
		goto k
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(fz) != 0 {
		goto k
	}
y:
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e9
	Fn9295(m, b+272, b+176)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto e
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aS
	fa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fa
	if base.I32_wrap_i64(aS) != 7 {
		goto a
	}
	aT = aS
x:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	aW = 0
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = base.I32_wrap_i64(n)
	if J == 5 {
		f = aW
		goto l
	}
	ag = base.I32_trunc_sat_f64_u(i)
	aX = 2147483647
	if uint32(ag) < uint32(aX) {
		goto z
	}
	o = aX
A:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(K+ag)))
	if J != 67 {
		goto B
	}
	aY = 1
	aZ = ah << (uint(aY) % 32)
	if aY <= aZ {
		goto C
	}
	A = 374761393
i:
	bl = (int32(uint32(A)>>15) ^ A) * -2048144777
	bm = (int32(uint32(bl)>>13) ^ bl) * -1028477379
	f = int32(uint32(bm)>>16) ^ bm
l:
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aU)
	if c == 0 {
		e = aW
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	p = d + c
	P = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	if P != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aU
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = dd * 20
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = aq + B
	if J != 5 {
		goto E
	}
	if aq < 1 {
		goto b
	}
	bo = base.I32_trunc_sat_f64_u(i)
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto F
	}
	bq = bp
G:
	Q = B
H:
	br = d + Q
	de = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if de != bq {
		goto I
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(br+18))))
	if df&255 == 5 {
		q = Q
		goto f
	}
I:
	bs = Q + 20
	if bs < bn {
		Q = bs
		goto H
	}
b:
	e = 0
c:
	fB = *(*float64)(unsafe.Add(a, uint32(l4)))
	ch = base.I32_trunc_sat_f64_u(fB)
	ci = 2147483647
	if uint32(ch) < uint32(ci) {
		goto J
	}
	ab = ci
K:
	fC = *(*float64)(unsafe.Add(a, uint32(l3)))
	cj = base.I32_trunc_sat_f64_u(fC)
	ck = 2147483647
	if uint32(cj) < uint32(ck) {
		goto L
	}
	ac = ck
M:
	if e != 0 {
		goto N
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fk
	Fn9344(m, b+272, b+32)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto e
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.F64_ne(fD, float64(0)) != 0 {
		goto O
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fo
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	dQ = Fn9137(m, b+16, b, f, x)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto e
	}
	h = dP
	l = dQ
m:
	v = h + c
	em = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if em&16 == 0 {
		goto P
	}
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = eo + 1
P:
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	if ep != 0 {
		goto Q
	}
	cD = h + l*20 + cC
	*(*int32)(unsafe.Add(a, uint32(cD+12))) = ab
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = ac
R:
	es = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cI = h + es
	cJ = 20
S:
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ*l)))
	cL = 3
	cM = int32(uint32(cK)>>(uint(cL)%32)) & 252
	ev = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73]))) = int32(int64(int32(1)<<(uint(cK)%32)) | int64(ev))
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(ew) < uint32(cL) {
		goto d
	}
	if c == 0 {
		goto d
	}
	ex = 0
	cN = *(*int32)(unsafe.Add(a, _consts[56]))
	if cN == ex {
		goto d
	}
	cO = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cN) {
		goto T
	}
	ey = *(*int32)(unsafe.Add(a, _consts[57]))
	cP = int32(uint32(c) >> 5)
	cQ = ey + cP&134217472 + cP&224
	fv = *(*int64)(unsafe.Add(a, uint32(cQ)))
	fw = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if fv&(int64(1)<<(uint(base.I64_extend_i32_u(cO))%64))&(fw^-1) == 0 {
		goto U
	}
T:
	ez = *(*int32)(unsafe.Add(a, _consts[58]))
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(ez+int32(uint32(c)>>9)))) = uint8(eA)
U:
	eB = *(*int32)(unsafe.Add(a, _consts[8]))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(eB+cO))))
	if cR == 7 {
		goto d
	}
	if cR == 246 {
		goto d
	}
	eC = 7
	eD = *(*int32)(unsafe.Add(a, _consts[74]))
	aO = int32(uint32(c) >> 13)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD+aO))))
	switch eE + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
d:
	eM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(eM) < 3 {
		goto a
	}
	if c == 0 {
		goto a
	}
	eN = 0
	cT = *(*int32)(unsafe.Add(a, _consts[56]))
	if cT == eN {
		goto a
	}
	cU = int32(uint32(c) >> 4)
	if uint32(c) < uint32(cT) {
		goto X
	}
	eO = *(*int32)(unsafe.Add(a, _consts[57]))
	cV = int32(uint32(c) >> 5)
	cW = eO + cV&134217472 + cV&224
	fx = *(*int64)(unsafe.Add(a, uint32(cW)))
	fy = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	if fx&(int64(1)<<(uint(base.I64_extend_i32_u(cU))%64))&(fy^-1) == 0 {
		goto Y
	}
X:
	eP = *(*int32)(unsafe.Add(a, _consts[58]))
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(c)>>9)))) = uint8(eQ)
Y:
	eR = *(*int32)(unsafe.Add(a, _consts[8]))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(eR+cU))))
	if cX == 7 {
		goto a
	}
	if cX == 246 {
		goto a
	}
	eS = 7
	eT = *(*int32)(unsafe.Add(a, _consts[74]))
	aQ = int32(uint32(c) >> 13)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+aQ))))
	switch eU + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
a:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	m.G0 = b + 288
	return
h:
	Fn10017(m, 42, 4560)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn10017(m, 42, 4592)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	an = ah + o
	if ah < 4 {
		O = o
		ao = 374761393
		goto ab
	}
	N = o
	bf = 374761393
ac:
	bg = N + 4
	db = *(*int32)(unsafe.Add(a, uint32(K+4+N)))
	bh = base.I32_rotl(db*-1028477379+bf, int32(17)) * 668265263
	if N+8 <= an {
		N = bg
		bf = bh
		goto ac
	}
	O = bg
	ao = bh
ab:
	if an == O {
		ap = ao
		goto ad
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K+O)+4))
	bi = -1
	ap = base.I32_rotl(dc&int32(int64(bi<<(uint((an-O)<<3)%32))^int64(bi))*-1028477379+ao, int32(17)) * 668265263
ad:
	bj = (int32(uint32(ap)>>15) ^ ap) * -2048144777
	bk = (int32(uint32(bj)>>13) ^ bj) * -1028477379
	f = int32(uint32(bk)>>16) ^ bk
	goto l
k:
	Fn10017(m, 42, 4560)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
z:
	o = ag
	goto A
C:
	a0 = aZ + o
	a1 = 0
	ai = a1
	a2 = a1
	aj = 374761393
	y = o + 2
ae:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(K+y+2))))
	a4 = int32(int64(a3&255<<(uint(ai)%32)) | int64(a2))
	a5 = ai + 8
	if a5 != 32 {
		L = a5
		ak = a4
		z = aj
		goto af
	}
	a6 = 0
	L = a6
	ak = a6
	z = base.I32_rotl(a4*-1028477379+aj, int32(17)) * 668265263
af:
	a7 = int32(uint32(a3) >> 8)
	if a7 == 0 {
		al = L
		am = ak
		goto ag
	}
	a8 = int32(int64(a7<<(uint(L)%32)) | int64(ak))
	a9 = L + 8
	if a9 == 32 {
		goto ah
	}
	al = a9
	am = a8
ag:
	if a0 <= y {
		goto ai
	}
	bc = al
	bd = am
	be = z
aj:
	ai = bc
	a2 = bd
	aj = be
	y = y + 2
	goto ae
ai:
	if al == 0 {
		A = z
		goto i
	}
	A = base.I32_rotl(am*-1028477379+z, int32(17)) * 668265263
	goto i
ah:
	ba = base.I32_rotl(a8*-1028477379+z, int32(17)) * 668265263
	bb = 0
	if y < a0 {
		bc = bb
		bd = bb
		be = ba
		goto aj
	}
	A = ba
	goto i
D:
	if J != 5 {
		goto ak
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bN == 0 {
		goto b
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[13]))
	dx = *(*int32)(unsafe.Add(a, uint32(d+dw+P*24)+8))
	V = dx + d + 17
	aA = dv
al:
	dy = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if dy != base.I32_trunc_sat_f64_u(i) {
		goto am
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dz&255 == 5 {
		goto an
	}
am:
	bO = aA + 1
	if bN == bO {
		goto b
	}
	V = V + 12
	aA = bO
	goto al
f:
	if q == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = base.F64_add(base.F64_div(base.F64_convert_i32_s(q-du), float64(20)), float64(1))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto n
	}
	e = base.I32_trunc_sat_f64_s(w)
	goto c
E:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bt&8 != 0 {
		goto ao
	}
	if aq < 1 {
		goto b
	}
	C = B
ap:
	ar = d + C
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dg != f {
		goto aq
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if bu == base.I32_trunc_sat_f64_u(i) {
		q = C
		goto f
	}
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(ar+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(bu)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	dh = Fn10130(m, b+80, b+64)
	a = m.M
	if dh != 0 {
		q = C
		goto f
	}
aq:
	bv = C + 20
	if bv < bn {
		C = bv
		goto ap
	}
	goto b
F:
	bq = bo
	goto G
ao:
	if bt&32 == 0 {
		goto ar
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fe
	bw = b + 272
	di = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = *(*float64)(unsafe.Add(a, uint32(b+128)))
	R = bx + base.I32_trunc_sat_f64_u(fA)
	dj = *(*int32)(unsafe.Add(a, uint32(R)+12))
	as = bx + dj
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+19)))
	S = at & 31
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	bz = int32(1) << (uint(at) % 32)
	if bz < 16 {
		T = di
		goto o
	}
	if 15 < uint32(S) {
		goto as
	}
	I = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
at:
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto p
	}
	T = base.I32_trunc_sat_f64_s(I)
o:
	au = int32(int64(as) + int64(int32(20)<<(uint(at)%32)))
	if T == 0 {
		goto au
	}
	base.MemoryFill(m, au, int32(0), T)
au:
	if by < 1 {
		goto av
	}
	U = 0
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(as+U*20)))
	bA = dl
ax:
	D = bA & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if bz < 32769 {
		goto ay
	}
	bB = 2
	bC = au + int32(uint32(D)>>(uint(bB)%32))*20 + D<<(uint(bB)%32)&12
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dm != 0 {
		goto q
	}
	bD = U + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	av = bD
az:
	if av != by {
		U = av
		goto aw
	}
av:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(bw))) = c1
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = c1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	dp = do & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(dp)
ar:
	bG = d + B
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	bH = int32(int64(bG) + int64(int32(20)<<(uint(aw)%32)))
	bI = f
aA:
	E = bI & int32(int64(int32(2)<<(uint(aw)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aw)%32) < 32769 {
		goto aB
	}
	bJ = 2
	dq = *(*int32)(unsafe.Add(a, uint32(bH+int32(uint32(E)>>(uint(bJ)%32))*20+E<<(uint(bJ)%32)&12)))
	ax = dq
aC:
	if ax == 0 {
		goto b
	}
	ay = B + -20 + ax*20
	az = d + ay
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if ds != f {
		goto aD
	}
	bK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if bK == base.I32_trunc_sat_f64_u(i) {
		q = ay
		goto f
	}
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(az)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(bK)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c2
	ff = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fg
	dt = Fn10130(m, b+112, b+96)
	a = m.M
	if dt != 0 {
		q = ay
		goto f
	}
aD:
	bI = E + 1
	goto aA
p:
	dk = Fn10005(m, I)
	a = m.M
	T = dk
	goto o
as:
	I = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto at
aE:
	bF = U + 1
	*(*uint16)(unsafe.Add(a, uint32(bE))) = uint16(bF)
	av = bF
	goto az
q:
	bA = D + 1
	goto ax
ay:
	bE = au + D>>3*20 + D<<1&14
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if dn == 0 {
		goto aE
	}
	goto q
aB:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bH+E>>3*20+E<<1&14))))
	ax = dr
	goto aC
n:
	if base.F64_lt(w, float64(0)) != 0 {
		goto aF
	}
	bL = 2147483647
aG:
	if base.F64_ne(w, w) != 0 {
		goto aH
	}
	bM = bL
aI:
	e = bM
	goto c
aF:
	bL = -2147483648
	goto aG
aH:
	bM = 0
	goto aI
an:
	e = aA + 1
	goto c
ak:
	if P == 1 {
		goto b
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[13]))
	bR = P * 24
	bS = bQ + bR
	bT = d + bS
	r = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+6)))
	if 11 < uint32(r) {
		goto aJ
	}
	if r == 0 {
		e = bP
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aB = d + dA + 8
	aC = 0
aK:
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dB == f {
		goto aL
	}
	bU = aC + 1
	if r == bU {
		goto b
	}
	aB = aB + 12
	aC = bU
	goto aK
r:
	dM = *(*int32)(unsafe.Add(a, uint32(d+cd+bR)+8))
	ce = d + dM + aa*12
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if cf != base.I32_trunc_sat_f64_u(i) {
		goto aM
	}
	e = aa
	goto c
aL:
	aa = aC + 1
	cd = bQ
	goto r
aJ:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = s + bS
	bV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	W = 32
aN:
	X = W << 1
	if W < r<<1 {
		W = X
		goto aN
	}
	aE = W + -1
	if bV != 0 {
		b3 = bV
		goto aO
	}
	if uint32(X) < 8193 {
		goto aP
	}
	dC = Fn10019(m, X, 0)
	a = m.M
	F = dC
j:
	bY = 2147483647
	if uint32(F) < uint32(bY) {
		goto aQ
	}
	Z = bY
aR:
	if r < 1 {
		goto aS
	}
	aG = 0
aT:
	dI = *(*int32)(unsafe.Add(a, uint32(s+bW+8+aG*12)))
	bZ = dI
aU:
	b0 = bZ & aE
	b1 = 1
	b2 = s + Z + b0<<(uint(b1)%32)
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	if dJ != 0 {
		bZ = b0 + b1
		goto aU
	}
	aH = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(b2))) = uint16(aH)
	if aH < r {
		aG = aH
		goto aT
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = Z
	b3 = Z
aO:
	b4 = s + b3
	b5 = f & aE
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+b5<<1))))
	if b6 == 0 {
		goto s
	}
	b7 = b6
	b8 = b5
aV:
	b9 = b7 & 65535
	dK = *(*int32)(unsafe.Add(a, uint32(s+bW+-4+b9*12)))
	if dK == f {
		goto aW
	}
	ca = 1
	cb = (b8 + ca) & aE
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b4+cb<<(uint(ca)%32)))))
	if cc == 0 {
		goto s
	}
	b7 = cc
	b8 = cb
	goto aV
t:
	if aI == 0 {
		e = bP
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = aI
	cd = dL
	goto r
aP:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X)>>3))+uint32(_consts[75]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bX<<1)+uint32(_consts[5]))))
	aF = bX * 12
	t = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	dD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	if uint32(dD) <= uint32(t) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))) = t + Y
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[8]))
	dG = 254
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(t)>>4)))) = uint8(dG)
	if Y == dE {
		F = t
		goto j
	}
	base.MemoryFill(m, s+t, int32(0), Y)
	F = t
	goto j
aX:
	dH = Fn10019(m, Y, 0)
	a = m.M
	F = dH
	goto j
aQ:
	Z = F
	goto aR
s:
	aI = 0
	goto t
aW:
	aI = b9
	goto t
aM:
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(ce+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(cf)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c3
	fh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fi
	dN = Fn10130(m, b+160, b+144)
	a = m.M
	if dN != 0 {
		goto aY
	}
	cg = 0
aZ:
	e = cg
	goto c
aY:
	cg = aa
	goto aZ
J:
	ab = ch
	goto K
L:
	ac = cj
	goto M
N:
	dS = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	dT = *(*int32)(unsafe.Add(a, _consts[13]))
	G = g + c
	u = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if u != 0 {
		goto a0
	}
	cl = G + 12
a1:
	dU = *(*int32)(unsafe.Add(a, uint32(cl)))
	j = e + -1
	if u != 0 {
		goto a2
	}
	cm = 20
a3:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+dU+j*cm+16))))
	if aJ&2 != 0 {
		goto u
	}
	if aJ&5 != x&7 {
		goto h
	}
	if aJ&8 != 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if u != 0 {
		goto a4
	}
	co = j*20 + 8
a5:
	cp = co + g
	dV = *(*int32)(unsafe.Add(a, uint32(cp+cn)+4))
	if dV != ab {
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(cp+cn)))
	if dW != ac {
		goto h
	}
	if x&8 != 0 {
		goto h
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aU
	if u == 0 {
		goto a6
	}
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	dY = *(*int32)(unsafe.Add(a, uint32(g+dX+u*24)+8))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+dY+j*12+16))))
	if x == dZ {
		h = g
		l = j
		goto m
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fq
	cq = b + 272
	aK = b + 48
	d0 = 0
	d1 = m.G0
	H = d1 - 16
	m.G0 = H
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = *(*float64)(unsafe.Add(a, uint32(aK)))
	k = base.I32_trunc_sat_f64_u(fE)
	aL = ad + k
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+6)))
	if cr == d0 {
		goto g
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if d2&16 == 0 {
		goto a7
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = d4 + 1
a7:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[13]))
	d7 = *(*int32)(unsafe.Add(a, uint32(ad+d6+cr*24)+8))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	fr = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(H))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = fs
	d8 = Fn9161(m, H)
	a = m.M
	if cs == d5 {
		goto a8
	}
	aM = d7
	ct = cs
	aN = d8
a9:
	ae = ad + aN
	af = ad + aM
	d9 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = d9
	cu = 12
	ea = *(*int32)(unsafe.Add(a, uint32(af+cu)))
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = ea
	cv = 16
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(af+cv))))
	*(*uint8)(unsafe.Add(a, uint32(ae+cv))) = uint8(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(af+17))))
	*(*uint8)(unsafe.Add(a, uint32(ae+18))) = uint8(ec)
	cw = ct + -1
	if cw != 0 {
		aM = aM + cu
		ct = cw
		aN = aN + 20
		goto a9
	}
a8:
	if k == 0 {
		goto g
	}
	ed = 0
	cx = *(*int32)(unsafe.Add(a, _consts[56]))
	if cx == ed {
		goto g
	}
	cy = int32(uint32(k) >> 4)
	if uint32(k) < uint32(cx) {
		goto ba
	}
	ee = *(*int32)(unsafe.Add(a, _consts[57]))
	cz = int32(uint32(k) >> 5)
	cA = ee + cz&134217472 + cz&224
	ft = *(*int64)(unsafe.Add(a, uint32(cA)))
	fu = *(*int64)(unsafe.Add(a, uint32(cA)+16))
	if ft&(int64(1)<<(uint(base.I64_extend_i32_u(cy))%64))&(fu^-1) == 0 {
		goto bb
	}
ba:
	ef = *(*int32)(unsafe.Add(a, _consts[58]))
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(ef+int32(uint32(k)>>9)))) = uint8(eg)
bb:
	eh = *(*int32)(unsafe.Add(a, _consts[8]))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(eh+cy))))
	if cB == 7 {
		goto g
	}
	if cB == 246 {
		goto g
	}
	Fn10053(m, k, 7)
	a = m.M
g:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(cq))) = c4
	m.G0 = H + 16
a6:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ei&16 == 0 {
		goto bc
	}
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = ek + 1
bc:
	el = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint8)(unsafe.Add(a, uint32(g+el+j*20)+16)) = uint8(x)
	h = g
	l = j
	goto m
a0:
	cl = g + dT + u*24 + 8
	goto a1
a2:
	cm = 12
	goto a3
a4:
	co = j<<3 + j&-8 + 8
	goto a5
bd:
	et = *(*int32)(unsafe.Add(a, _consts[13]))
	eu = *(*int32)(unsafe.Add(a, uint32(h+et+cH*24)+8))
	cI = h + eu + 8
	cJ = cE
	goto S
Q:
	cE = 12
	cF = l << 3
	cG = h + cF + l&-8 + cC
	*(*int32)(unsafe.Add(a, uint32(cG+cE))) = ab
	*(*int32)(unsafe.Add(a, uint32(cG+8))) = ac
	eq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	er = 255
	*(*uint8)(unsafe.Add(a, uint32(h+eq+l+cF&-64))) = uint8(er)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	if cH != 0 {
		goto bd
	}
	goto R
v:
	eL = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(eL+int32(uint32(c)>>4)))) = uint8(eC)
	goto d
W:
	if c&8191 != 0 {
		goto d
	}
	goto v
V:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[76]))
	aP = eG + aO*12
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	if eH&8 == eF {
		cS = aO
		goto be
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	cS = eI
be:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	eK = base.I32_rem_u_s(c-cS<<13, eJ)
	if eK == 0 {
		goto v
	}
	goto d
w:
	e1 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(c)>>4)))) = uint8(eS)
	goto a
aa:
	if c&8191 != 0 {
		goto a
	}
	goto w
Z:
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[76]))
	aR = eW + aQ*12
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	if eX&8 == eV {
		cY = aQ
		goto bf
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	cY = eY
bf:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	e0 = base.I32_rem_u_s(c-cY<<13, eZ)
	if e0 == 0 {
		goto w
	}
	goto a
	goto a
}
