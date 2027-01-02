package p212

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p211"
	"unsafe"
)

func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, K, w, d, aM, aN, L, aO, aP, e, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ int32
	var h, N, O, q, P, Q, r, a0, a1, x, a2, R, a3, a4, a5, a6 int64
	var a7, S, a8, T, a9, ba, s, U, V, W, X, bb, y, f, Y, Z int64
	var aa, bc, z, ab, ac, ad, bd, A, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, t, ae, af, ag, ah, bn, B, ai, aj, ak, bo, C, al, am, an int64
	var ao, bp, D, bq, br, bs, bt, bu, bv, bw, bx, by, u, ap, aq, ar int64
	var as, bz, E, at, au, av, bA, F, aw, ax, ay, bB, G, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, v, az, aA, aB, aC, bL, H, aD, aE, aF int64
	var bM, I, aG, aH, aI, bN, J, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ int64
	var b0, g, i, j, b1, b2, b3, b4, b5, k, c, b6, l, n, b7, o float64
	var b8, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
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
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(N) != 0 {
		q = N
		goto A
	}
	O = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	q = O
A:
	P = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(P) == 0 {
		goto B
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l7)))
	r = P
	g = b0
C:
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	K = 6
	Fn9120(m, b+672, K)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = w + base.I32_trunc_sat_f64_u(b1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(r)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(q)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(x)
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681802974442291200
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b2
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	if L != 0 {
		goto D
	}
	aO = Fn10115(m, 187056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aO)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = R
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9394(m, b+624, b+320, 2173560, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
E:
	e = w + l1
	b3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b3
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	S = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = S
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	Fn10157(m, b+624, b+288, 102832, 2798736)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b4
	T = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = T
	Fn10157(m, b+624, b+272, 111736, 2798808)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = s
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	V = U + -1
	if 3 < uint64(V) {
		goto b
	}
	switch base.I32_wrap_i64(V) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	W = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(W) {
		goto G
	}
	X = W
H:
	y = X
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = y
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Y = f + -1
	if 3 < uint64(Y) {
		goto c
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	Z = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(Z) {
		goto J
	}
	aa = Z
K:
	z = aa
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	ab = q + -1
	if 3 < uint64(ab) {
		goto d
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ac = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ac) {
		goto M
	}
	ad = ac
N:
	A = ad
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn10157(m, b+624, b+208, 130592, 2798880)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+632))
	af = ae + -1
	if 3 < uint64(af) {
		goto e
	}
	switch base.I32_wrap_i64(af) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ag = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ag) {
		goto P
	}
	ah = ag
Q:
	B = ah
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = B
	ai = f + -1
	if 3 < uint64(ai) {
		goto f
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	aj = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aj) {
		goto S
	}
	ak = aj
T:
	C = ak
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto U
	}
	an = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(an) {
		goto V
	}
	ao = an
W:
	D = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn10157(m, b+624, b+144, 3152, 2798952)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	E = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	F = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	aw = x + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	G = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	Fn10157(m, b+624, b+80, 153424, 2799024)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	H = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = H
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	I = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674201264
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = I
	aG = r + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	J = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = J
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto ap
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	r = Q
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	goto E
b:
	y = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	bb = Fn9997(m, k)
	a = m.M
	y = bb
	goto o
G:
	X = 9221120237041090560
	goto H
c:
	z = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bc = Fn9997(m, c)
	a = m.M
	z = bc
	goto p
J:
	aa = 9221120237041090560
	goto K
d:
	A = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bd = Fn9997(m, j)
	a = m.M
	A = bd
	goto q
M:
	ad = 9221120237041090560
	goto N
e:
	B = ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bn = Fn9997(m, l)
	a = m.M
	B = bn
	goto r
P:
	ah = 9221120237041090560
	goto Q
f:
	C = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bo = Fn9997(m, c)
	a = m.M
	C = bo
	goto s
S:
	ak = 9221120237041090560
	goto T
g:
	D = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bp = Fn9997(m, n)
	a = m.M
	D = bp
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	E = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	bz = Fn9997(m, o)
	a = m.M
	E = bz
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	F = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bA = Fn9997(m, c)
	a = m.M
	F = bA
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	G = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(i, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bB = Fn9997(m, i)
	a = m.M
	G = bB
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	H = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bL = Fn9997(m, p)
	a = m.M
	H = bL
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	I = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bM = Fn9997(m, c)
	a = m.M
	I = bM
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	J = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
am:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bN = Fn9997(m, g)
	a = m.M
	J = bN
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto aq
}
func Fn1496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, B, aN, aO, C, aP, c, D, f, aQ, g, t int32
	var aR, E, F, G, aS, aT, H, h, aU, i, u, aV, I, J, K, aW int32
	var aX, aY, L, j, aZ, k, v, a0, N, O, P, a1, a2, a3, Q, l int32
	var a4, n, w, a5, R, S, T, a6, a7, a8, U, o, a9, p, x, ba int32
	var V, W, X, bb, bc, bd, Y, q, be, r, y, bf, Z, aa, ab, bg int32
	var bh, bi, bj, bk, e, ac, bl, bm, bn, bo int32
	var d, ad, ae, bp, bq, af, br, bs, bt, bu, bv, bw, ag, ah, bx, by int64
	var bz, bA, bB, bC, bD, bE, z, A, ai, aj, bF, bG, bH, bI, ak, bJ int64
	var bK, bL, bM, bN, bO, s, al, am, an, bP, bQ, bR, bS, ao, ap, aq int64
	var ar, bT, bU, as, bV, bW, bX, bY, bZ, b0, b1, b2, b3, at, b4, b5 int64
	var au, b6, b7, b8, b9, ca, cb, cc, av, cd, ce, aw, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, ax, cr, cs, ay, ct, cu, cv, az int64
	var aA, cw, cx, cy, cz, cA, cB, cC, cD int64
	var aB, aC, cE, cF, cG, cH, aD, aE, cI, cJ, cK, cL, cM, aF, aG, cN float64
	var cO, cP, cQ, cR, cS, aH, aI, cT float64
	aJ = m.G0
	b = aJ - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aK-(b+1008)) < 131073 {
		goto d
	}
	Fn8678(m, b+1008)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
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
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ad
	ae = 4634274385308418048
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ae
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	Fn9906(m, b+816, b+608, b+592)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(af+-1) {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+816))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		e = B
		goto b
	}
	c = B
p:
	D = 0
	cE = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bt == 7 {
		goto q
	}
	f = D
r:
	if f == 0 {
		g = D
		goto s
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aQ
s:
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[3])))
	if int32(uint32(t)>>16) != g {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	E = c + aR
	F = t & 65535
	G = F << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bu
	cF = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cF
t:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	bx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = by
	Fn9881(m, b+992, b+544, b+528)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bA
	H = 0
	cG = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bB == 7 {
		goto u
	}
	h = H
v:
	if h == 0 {
		i = H
		goto w
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aU
w:
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[4])))
	if int32(uint32(u)>>16) != i {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	I = c + aV
	J = u & 65535
	K = J << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bC
	cH = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cH
x:
	z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	ai = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = z
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	Fn9876(m, b+768, b+496, b+480, b+464, b+448)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(ak+-1) {
		goto y
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) != 1 {
		e = c
		goto b
	}
z:
	L = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL == 7 {
		goto A
	}
	j = L
B:
	if j == 0 {
		k = L
		goto C
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aZ
C:
	if k == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[5])))
	if int32(uint32(v)>>16) != k {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	N = c + a0
	O = v & 65535
	P = O << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bM
	cJ = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cJ
D:
	s = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = s
	al = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = s
	if s == 0 {
		goto h
	}
	if s != 7 {
		goto E
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(cK) == 0 {
		goto h
	}
E:
	am = 4638918722424143872
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = an
	a2 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = an
	Fn1474(m, b+896, a2, b+400)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Q = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto F
	}
	l = Q
G:
	if l == 0 {
		n = Q
		goto H
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a4
H:
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[6])))
	if int32(uint32(w)>>16) != n {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	R = c + a5
	S = w & 65535
	T = S << 3
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bQ
	cM = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cM
I:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	ar = 4688823493624594432
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	Fn9870(m, b+720, b+368, b+352, b+336)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(as+-1) {
		goto J
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+720))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) == 1 {
		goto j
	}
k:
	Y = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b6 == 7 {
		goto K
	}
	q = Y
L:
	if q == 0 {
		r = Y
		goto M
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = be
M:
	if r == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[7])))
	if int32(uint32(y)>>16) != r {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	Z = c + bf
	aa = y & 65535
	ab = aa << 3
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(Z+aa+ab&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b7
	cR = *(*float64)(unsafe.Add(a, uint32(Z+ab+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cR
N:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if cc != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	cS = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(cS, float64(4))
c:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ch
	Fn9870(m, b+864, b+208, b+192, b+176)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	Fn9909(m, b+656, b+160, b+144, b+128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(ax+-1) {
		goto P
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+656))
	aI = float64(0)
	if base.F64_gt(aH, aI)|base.F64_lt(aH, aI) != 1 {
		e = c
		goto b
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
Q:
	m.G0 = b + 3056
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(l1)
	ac = e + l1
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	cT = *(*float64)(unsafe.Add(a, uint32(ac)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	Fn10157(m, b+944, b+96, 376, 3642648)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	Fn8763(m, b+640, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = az
	aA = 4681712814488813568
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	cw = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	Fn9218(m, b+928, b+64, b+48, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cD
	Fn9881(m, l0, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto Q
o:
	if af == 0 {
		aN = *(*int32)(unsafe.Add(a, _consts[0]))
		e = aN
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bs
	aO = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = Fn10003(m, b+576)
	a = m.M
	if aP == aO {
		e = C
		goto b
	}
	c = C
	goto p
q:
	f = base.I32_trunc_sat_f64_u(cE)
	goto r
e:
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bw
	Fn9162(m, b+784, b+560, 264744, 3642216)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
u:
	h = base.I32_trunc_sat_f64_u(cG)
	goto v
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bE
	Fn9162(m, b+784, b+512, 267848, 3642288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto x
y:
	if ak == 0 {
		e = c
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	aY = Fn10003(m, b+432)
	a = m.M
	if aY == 0 {
		e = c
		goto b
	}
	goto z
A:
	j = base.I32_trunc_sat_f64_u(cI)
	goto B
g:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	Fn9162(m, b+784, b+416, 45304, 3642360)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto D
h:
	Fn10017(m, 42, 97192)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	l = base.I32_trunc_sat_f64_u(cL)
	goto G
i:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	Fn9162(m, b+784, b+384, 245184, 3642432)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto I
j:
	U = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bX == 7 {
		goto R
	}
	o = U
S:
	if o == 0 {
		p = U
		goto T
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a9
T:
	if p == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[8])))
	if int32(uint32(x)>>16) != p {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	V = c + ba
	W = x & 65535
	X = W << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bY
	cO = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cO
U:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if b3 != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	cP = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(cP, float64(4))
	goto c
J:
	if as == 0 {
		goto k
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bW
	a8 = Fn10003(m, b+320)
	a = m.M
	if a8 == 0 {
		goto k
	}
	goto j
R:
	o = base.I32_trunc_sat_f64_u(cN)
	goto S
n:
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	Fn9162(m, b+784, b+304, 264768, 3642504)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto U
V:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	au = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn9558(m, b+832, b+288, b+272)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
K:
	q = base.I32_trunc_sat_f64_u(cQ)
	goto L
l:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b9
	Fn9162(m, b+784, b+256, 264872, 3642576)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto N
O:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ce
	aw = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = av
	Fn9558(m, b+832, b+240, b+224)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
P:
	if ax == 0 {
		e = c
		goto b
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	bk = Fn10003(m, b+112)
	a = m.M
	if bk == 0 {
		e = c
		goto b
	}
	goto m
	goto m
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, b, af, ag, c, f, e, ah, ai, aj, ak, al, w, g, am, h int32
	var s, an, x, y, z, ao, ap, aq, ar, A, i, as, j, t, at, B int32
	var C, D, au, E, k, av, l, u, aw, F, G, H, ax, ay, az, aA int32
	var aB, aC, aD, I, aE, aF, J, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, K, n, aR, o, v, aS, L, N, O, aT, aU, aV, aW, aX int32
	var d, P, Q, aY, aZ, a0, a1, R, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, S, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, T, U, bO, bP, p, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, q, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var V, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, W, X, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, r, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, Y, Z, cR, cS, aa, ab, cT, cU, cV, cW, cX, ac, ad, cY float64
	var cZ float64
	ae = m.G0
	b = ae - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(af-(b+1008)) < 131073 {
		goto e
	}
	Fn8678(m, b+1008)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 2)
	a = m.M
	e = c + f
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = cP
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto r
	}
	Fn10056(m, f)
	a = m.M
r:
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = cQ
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Q)
	if uint32(base.I32_wrap_i64(Q)) < 3 {
		goto s
	}
	Fn10056(m, f)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a1
	Fn1814(m, b+3056, ah, b+784, b+768)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	if 1 < uint64(R+-1) {
		goto t
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto f
	}
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a5
	Fn10157(m, b+992, b+736, 139696, 6159192)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	al = Fn10129(m, b+720, 608024, 4)
	a = m.M
	if al == 0 {
		goto c
	}
	w = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 7 {
		goto u
	}
	g = w
v:
	if g == 0 {
		h = w
		goto w
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = am
w:
	if h == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(s)>>16) != h {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	x = c + an
	y = s & 65535
	z = y << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a9
	cS = *(*float64)(unsafe.Add(a, uint32(x+z+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cS
x:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bf
	Fn10157(m, b+960, b+688, 111736, 6159336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bj
	Fn9886(m, b+848, b+672, b+656)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(S+-1) {
		goto y
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto i
	}
c:
	bM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bN
	Fn10157(m, b+3056, b+480, 139696, 6159624)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	aC = Fn10129(m, b+464, 285544, 3)
	a = m.M
	if aC == 0 {
		goto z
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bP
	Fn10157(m, b+976, b+448, 623672, 6159696)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bQ
	if p == 0 {
		goto j
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+960))
	I = base.I32_trunc_sat_f64_u(cX)
	if p != 7 {
		goto A
	}
	if I == 0 {
		goto j
	}
A:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = Fn10113(m, aE+8335, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(aF)
	J = base.I32_wrap_i64(p)
	if J == 81 {
		goto B
	}
	if J != 72 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	if aG == 0 {
		goto D
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bS
	Fn10157(m, b+880, b+288, 266656, 6159840)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	Fn9870(m, b+912, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
E:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b4
k:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
b:
	m.G0 = b + 3072
	return
a:
	return
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
t:
	if R == 0 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a3
	aj = Fn10003(m, b+752)
	a = m.M
	if aj == 0 {
		goto g
	}
	goto f
u:
	g = base.I32_trunc_sat_f64_u(cR)
	goto v
h:
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	Fn9162(m, b+3056, b+704, 897736, 6159264)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto x
i:
	A = 0
	cT = *(*float64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bm == 7 {
		goto F
	}
	i = A
G:
	if i == 0 {
		j = A
		goto H
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = as
H:
	if j == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[11])))
	if int32(uint32(t)>>16) != j {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	B = c + at
	C = t & 65535
	D = C << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bn
	cU = *(*float64)(unsafe.Add(a, uint32(B+D+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cU
I:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = br
	E = 0
	cV = *(*float64)(unsafe.Add(a, uint32(l2)))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bs == 7 {
		goto J
	}
	k = E
K:
	if k == 0 {
		l = E
		goto L
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = av
L:
	if l == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[12])))
	if int32(uint32(u)>>16) != l {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + aw
	G = u & 65535
	H = G << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bt
	cW = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cW
M:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	Fn10157(m, b+896, b+592, 111736, 6159552)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	Fn9900(m, b+880, b+576, b+560)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	Fn9876(m, l0, b+544, b+528, b+512, b+496)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
y:
	if S == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bl
	ar = Fn10003(m, b+640)
	a = m.M
	if ar == 0 {
		goto c
	}
	goto i
F:
	i = base.I32_trunc_sat_f64_u(cT)
	goto G
l:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	Fn9162(m, b+3056, b+624, 897976, 6159408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto I
J:
	k = base.I32_trunc_sat_f64_u(cV)
	goto K
m:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bv
	Fn9162(m, b+3056, b+608, 897736, 6159480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto M
n:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cM
	goto k
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = r
	cH = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	Fn9629(m, b+912, b+336, b+320, b+304)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto n
j:
	Fn10017(m, 42, 97192)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	Fn10157(m, b+3056, b+112, 139696, 6159984)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	aQ = Fn10129(m, b+96, 135696, 8)
	a = m.M
	if aQ == 0 {
		goto N
	}
	K = 0
	cY = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cr == 7 {
		goto O
	}
	n = K
P:
	if n == 0 {
		o = K
		goto Q
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aR
Q:
	if o == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[13])))
	if int32(uint32(v)>>16) != o {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aS
	N = v & 65535
	O = N << 3
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cs
	cZ = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cZ
p:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	Fn10157(m, b+912, b+64, 5712, 6160128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
C:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	Fn10157(m, b+864, b+176, 266656, 6327816)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	Fn9870(m, b+928, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
B:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b6
	Fn8778(m, b+816, b+432)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if 1 < uint64(V+-1) {
		goto R
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+816))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto q
	}
	goto d
D:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = q
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	Fn9195(m, b+912, b+224, b+208, b+192)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto E
q:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ca
	Fn10157(m, b+880, b+400, 266656, 6159912)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	Fn9870(m, b+912, b+384, b+368, b+352)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto n
R:
	if V == 0 {
		goto d
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b8
	aK = Fn10003(m, b+416)
	a = m.M
	if aK == 0 {
		goto d
	}
	goto q
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
O:
	n = base.I32_trunc_sat_f64_u(cY)
	goto P
o:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	Fn9162(m, b+3056, b+80, 897976, 6160056)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var c, y, z, o, A, bc, bd, be, bf, B, bg, bh, p, bi, bj, C int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, D, bw, bx, by int64
	var bz, bA, E, F, G, H, e, I, J, bB, bC, bD, bE, K, bF, bG int64
	var L, bH, bI, bJ, bK, bL, N, O, bM, bN, P, bO, bP, bQ, bR, Q int64
	var R, bS, S, T, bT, bU, bV, bW, U, bX, bY, bZ, n, b0, q, V int64
	var W, X, Y, Z, aa, b1, r, ab, ac, ad, b2, s, ae, af, ag, b3 int64
	var t, ah, ai, aj, b4, u, ak, al, am, b5, v, an, ao, ap, aq, b6 int64
	var w, b7, b8, b9, ca, cb, cc, cd, ce, ar, as, f, at, au, av, aw int64
	var cf, cg int64
	var ch, ax, ay, x, az, aA, aB, aC, aD, aE, aF, ci, aG, aH, cj, ck float64
	var g, h, i, j, k, l float64
	aI = m.G0
	b = aI - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aJ-(b+912)) < 131073 {
		goto o
	}
	Fn8678(m, b+912)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(y) != 0 {
		o = y
		goto x
	}
	Fn9120(m, b+2960, 2)
	a = m.M
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l5))) = ch
	o = z
x:
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(A+-1) {
		goto y
	}
	ax = *(*float64)(unsafe.Add(a, uint32(l4)))
	ay = float64(0)
	if base.F64_gt(ax, ay)|base.F64_lt(ax, ay) != 1 {
		goto e
	}
z:
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bh
	Fn10157(m, b+2960, b+520, 429352, 4200504)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	p = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = x
	if 1 < uint64(p+-1) {
		goto A
	}
	az = float64(0)
	if base.F64_gt(x, az)|base.F64_lt(x, az) != 1 {
		goto f
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if 1 < uint64(K+-1) {
		goto B
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l8)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto g
	}
d:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	d = a0 + l1
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bJ
	ci = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ci
	bK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bL
	Fn10157(m, b+2960, b+296, 97528, 4200792)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = O
	bM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	Fn9878(m, b+640, b+280, b+264)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(P+-1) {
		goto C
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto h
	}
D:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cj = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	bS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bS
	Fn10157(m, b+2960, b+232, 429912, 4200864)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	bT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bW
	Fn9870(m, b+2960, b+216, b+200, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	ck = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	bX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	Fn10157(m, b+2960, b+168, 430616, 4200936)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bZ
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b0
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = *(*float64)(unsafe.Add(a, uint32(l6)))
	V = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	W = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l8)))
	X = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = n
	k = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Y = q + -1
	if 3 < uint64(Y) {
		goto i
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto E
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto F
	}
	aa = Z
G:
	r = aa
p:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	ab = o + -1
	if 3 < uint64(ab) {
		goto j
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto H
	}
	ac = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ac) {
		goto I
	}
	ad = ac
J:
	s = ad
q:
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = s
	ae = V + -1
	if 3 < uint64(ae) {
		goto k
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto K
	}
	af = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(af) {
		goto L
	}
	ag = af
M:
	t = ag
r:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = t
	ah = W + -1
	if 3 < uint64(ah) {
		goto l
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto N
	}
	ai = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ai) {
		goto O
	}
	aj = ai
P:
	u = aj
s:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	ak = X + -1
	if 3 < uint64(ak) {
		goto m
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto Q
	}
	al = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(al) {
		goto R
	}
	am = al
S:
	v = am
t:
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	l = *(*float64)(unsafe.Add(a, uint32(l9)))
	an = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto n
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto T
	}
	ap = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ap) {
		goto U
	}
	aq = ap
V:
	w = aq
u:
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cc
	Fn9895(m, b+2960, b+152, b+136, b+120, 7, b+552)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 0 {
		goto W
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ce
c:
	m.G0 = b + 2976
	return
a:
	return
v:
	as = 6
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = as
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = at
	au = 4691750668455641088
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	aw = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	Fn9118(m, b+720, b+376, b+360, b+344, b+328)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	Fn10015(m, b+312)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto X
	}
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	goto c
y:
	if A == 0 {
		goto e
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bd
	aL = Fn10003(m, b+536)
	a = m.M
	if aL != 0 {
		goto z
	}
	goto e
X:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto c
f:
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(C+-1) {
		goto Y
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l6)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto b
	}
w:
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	Fn10157(m, b+896, b+472, 97528, 4200576)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bp
	aR = Fn10129(m, b+456, 98256, 7)
	a = m.M
	if aR != 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	Fn10157(m, b+880, b+440, 97528, 4200648)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	aT = Fn10129(m, b+424, 102760, 4)
	a = m.M
	if aT != 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	Fn10157(m, b+2960, b+104, 97528, 4200720)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bw
	if D&4294967167 != 67 {
		goto Z
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = by
aa:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = F
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4691747782237618176
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4691749843821920256
	Fn10143(m, b+848, 3, b+800)
	a = m.M
	H = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	J = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	Fn9118(m, b+784, b+72, b+56, b+40, b+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn10015(m, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if p == 0 {
		goto f
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	aO = Fn10003(m, b+504)
	a = m.M
	if aO != 0 {
		goto b
	}
	goto f
Y:
	if C == 0 {
		goto w
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bl
	aP = Fn10003(m, b+488)
	a = m.M
	if aP != 0 {
		goto b
	}
	goto w
Z:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	Fn9072(m, b+2960, b+88)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto aa
g:
	L = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(L+-1) {
		goto ab
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l9)))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) != 1 {
		goto d
	}
	goto v
B:
	if K == 0 {
		goto g
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	aY = Fn10003(m, b+408)
	a = m.M
	if aY != 0 {
		goto d
	}
	goto g
ab:
	if L == 0 {
		goto d
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bI
	aZ = Fn10003(m, b+392)
	a = m.M
	if aZ != 0 {
		goto v
	}
	goto d
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a4 == 0 {
		goto ac
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	goto c
C:
	if P == 0 {
		goto h
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	a3 = Fn10003(m, b+248)
	a = m.M
	if a3 != 0 {
		goto D
	}
	goto h
ac:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto c
i:
	r = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto p
E:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto i
	}
ad:
	b1 = Fn9997(m, k)
	a = m.M
	r = b1
	goto p
F:
	aa = 9221120237041090560
	goto G
j:
	s = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto q
H:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
ae:
	b2 = Fn9997(m, g)
	a = m.M
	s = b2
	goto q
I:
	ad = 9221120237041090560
	goto J
k:
	t = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto r
K:
	if base.F64_ge(h, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto k
	}
af:
	b3 = Fn9997(m, h)
	a = m.M
	t = b3
	goto r
L:
	ag = 9221120237041090560
	goto M
l:
	u = W<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto s
N:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto l
	}
ag:
	b4 = Fn9997(m, i)
	a = m.M
	u = b4
	goto s
O:
	aj = 9221120237041090560
	goto P
m:
	v = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto t
Q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto m
	}
ah:
	b5 = Fn9997(m, j)
	a = m.M
	v = b5
	goto t
R:
	am = 9221120237041090560
	goto S
n:
	w = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
T:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto n
	}
ai:
	b6 = Fn9997(m, l)
	a = m.M
	w = b6
	goto u
U:
	aq = 9221120237041090560
	goto V
W:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto c
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, w, f, g, aP, h, r, aQ, x, y, z int32
	var aR, aS, aT, aU, A, d, i, aV, j, s, aW, B, C, D, aX, aY int32
	var aZ, a0, a1, c, a2, E, k, a3, l, t, a4, F, G, H, a5, a6 int32
	var a7, a8, a9, I, n, ba, o, u, bb, J, K, L, bc, bd, be, bf int32
	var N, p, bg, q, v, bh, O, P, Q, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu int32
	var e, R, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, S, T, U, V int64
	var bF, bG, bH, bI, W, X, bJ, bK, bL, bM, bN, bO, Y, Z, aa, ab int64
	var bP, bQ, ac, bR, bS, ad, ae, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, af, ag, ah, ai, b3, b4, b5, b6, aj, ak, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, al, am, an, ao, ch, ci, cj, ck, ap, aq, cl int64
	var cm, cn, co, cp, cq, ar, as, at, au, cr, cs, av, ct, cu, cv, cw int64
	var cx, cy, aw, ax, cz, cA, cB, cC, ay, cD, cE, az, aA, cF, cG, aB int64
	var aC, aD, cH, cI, cJ, cK, aE, aF, cL, cM, cN, cO, cP, cQ, aG, aH float64
	var aI, aJ float64
	aK = m.G0
	b = aK - 3056
	m.G0 = b
	if 33030144 <= uint32(b+1008) {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aL-(b+1008)) < 131073 {
		goto g
	}
	Fn8678(m, b+1008)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(R+-1) {
		goto n
	}
	aC = *(*float64)(unsafe.Add(a, uint32(l3)))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto e
	}
b:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
	m.G0 = b + 3056
	return
a:
	return
o:
	Fn10017(m, 42, 96824)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96824)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 96824)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn10017(m, 42, 96824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	aO = Fn10129(m, b+672, 139328, 6)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bA
	if aO == 0 {
		goto t
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 7 {
		goto u
	}
	g = w
v:
	if g == 0 {
		h = w
		goto w
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = aP
w:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[14])))
	if int32(uint32(r)>>16) != h {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	x = f + aQ
	y = r & 65535
	z = y << 3
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bC
	cI = *(*float64)(unsafe.Add(a, uint32(x+z+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cI
x:
	S = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = T
	U = 4688831052767035392
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = T
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bF
	bH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	Fn9876(m, b+928, b+640, b+624, b+608, b+592)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT == 0 {
		goto s
	}
	W = 2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = X
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = W
	Fn9166(m, b+992, b+576, 139328, b+560, 3470064, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = f
c:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bW
	a2 = Fn10129(m, b+432, 46288, 6)
	a = m.M
	if a2 == 0 {
		goto y
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bY
	E = 0
	cL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bZ == 7 {
		goto z
	}
	k = E
A:
	if k == 0 {
		l = E
		goto B
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = a3
B:
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[15])))
	if int32(uint32(t)>>16) != l {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	F = c + a4
	G = t & 65535
	H = G << 3
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	cM = *(*float64)(unsafe.Add(a, uint32(F+H+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cM
C:
	af = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ag
	ah = 4688756285976346624
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ag
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b3
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b6
	Fn9876(m, b+928, b+400, b+384, b+368, b+352)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 0 {
		goto q
	}
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aj
	ak = 4676594587861516288
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ak
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b7
	Fn9166(m, b+928, b+336, 148520, b+320, 3470352, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
n:
	if R == 0 {
		goto e
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bw
	aN = Fn10003(m, b+688)
	a = m.M
	if aN != 0 {
		goto b
	}
	goto e
t:
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto D
	}
	i = A
E:
	if i == 0 {
		j = A
		goto F
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aV
F:
	if j == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[16])))
	if int32(uint32(s)>>16) != j {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	B = d + aW
	C = s & 65535
	D = C << 3
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bM
	cK = *(*float64)(unsafe.Add(a, uint32(B+D+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cK
G:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	ab = 4688831052767035392
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bP
	Fn9870(m, b+880, b+528, b+512, b+496)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(ac+-1) {
		goto H
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aF = float64(0)
	if base.F64_gt(aE, aF)|base.F64_lt(aE, aF) == 1 {
		goto k
	}
	c = d
	goto c
u:
	g = base.I32_trunc_sat_f64_u(cH)
	goto v
h:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	Fn9162(m, b+928, b+656, 265360, 3469992)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto x
D:
	i = base.I32_trunc_sat_f64_u(cJ)
	goto E
j:
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bO
	Fn9162(m, b+928, b+544, 245184, 3470136)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto G
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a0 == 0 {
		goto r
	}
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ae
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ad
	Fn9166(m, b+960, b+464, 139328, b+448, 3470208, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = d
	goto c
H:
	if ac == 0 {
		c = d
		goto c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bS
	aZ = Fn10003(m, b+480)
	a = m.M
	if aZ == 0 {
		c = d
		goto c
	}
	goto k
y:
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ca
	a9 = Fn10129(m, b+304, 148416, 5)
	a = m.M
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cc
	if a9 == 0 {
		goto I
	}
	I = 0
	cN = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto J
	}
	n = I
K:
	if n == 0 {
		o = I
		goto L
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ba
L:
	if o == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[17])))
	if int32(uint32(u)>>16) != o {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	J = c + bb
	K = u & 65535
	L = K << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ce
	cO = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cO
M:
	al = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = am
	an = 4688756698293207040
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = am
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ck
	Fn9876(m, b+928, b+272, b+256, b+240, b+224)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be == 0 {
		goto p
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	aq = 4684339547767570432
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aq
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cl
	Fn9166(m, b+928, b+208, 148520, b+192, 3470496, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
z:
	k = base.I32_trunc_sat_f64_u(cL)
	goto A
i:
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	Fn9162(m, b+928, b+416, 265360, 3470280)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto C
I:
	N = 0
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cn == 7 {
		goto N
	}
	p = N
O:
	if p == 0 {
		q = N
		goto P
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = bg
P:
	if q == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[18])))
	if int32(uint32(v)>>16) != q {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	O = c + bh
	P = v & 65535
	Q = P << 3
	co = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = co
	cQ = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cQ
Q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	au = 4688756285976346624
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ar
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	Fn9870(m, b+768, b+160, b+144, b+128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(av+-1) {
		goto R
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aH = float64(0)
	if base.F64_gt(aG, aH)|base.F64_lt(aG, aH) != 1 {
		goto f
	}
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bo == 0 {
		goto o
	}
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aA
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	Fn9166(m, b+928, b+16, 148520, b, 3470712, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
J:
	n = base.I32_trunc_sat_f64_u(cN)
	goto K
l:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cg
	Fn9162(m, b+928, b+288, 265360, 3470424)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto M
N:
	p = base.I32_trunc_sat_f64_u(cP)
	goto O
m:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cq
	Fn9162(m, b+928, b+176, 245184, 3470568)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto Q
f:
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	Fn10155(m, b+944, b+96, 245184, 3470640, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	ax = 4688756698293207040
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ax
	cz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	Fn9870(m, b+736, b+80, b+64, b+48)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if 1 < uint64(ay+-1) {
		goto S
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+736))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) == 1 {
		goto d
	}
	goto b
R:
	if av == 0 {
		goto f
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cu
	bk = Fn10003(m, b+112)
	a = m.M
	if bk != 0 {
		goto d
	}
	goto f
S:
	if ay == 0 {
		goto b
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	bn = Fn10003(m, b+32)
	a = m.M
	if bn == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, L, v, d, aM, N, aN, aO, e, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY int32
	var h, O, P, w, Q, R, q, aZ, a0, x, y, a1, S, a2, a3, a4 int64
	var a5, a6, T, a7, U, a8, a9, r, V, W, X, Y, ba, z, f, Z int64
	var aa, ab, bb, A, ac, ad, ae, bc, B, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, s, af, ag, ah, ai, bm, C, aj, ak, al, bn, D, am, an int64
	var ao, bo, E, bp, bq, br, bs, bt, bu, bv, bw, bx, t, ap, aq, ar int64
	var as, by, F, at, au, av, bz, G, aw, ax, ay, bA, H, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, u, az, aA, aB, aC, bK, I, aD, aE, aF int64
	var bL, J, aG, aH, aI, bM, K, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY int64
	var bZ, g, i, j, b0, b1, b2, b3, b4, k, c, b5, l, n, b6, o float64
	var b7, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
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
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(O) != 0 {
		w = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	w = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = Q
	g = bZ
C:
	aZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a0
	i = *(*float64)(unsafe.Add(a, uint32(l7)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = 5
	Fn9120(m, b+672, L)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = v + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(q)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681615507709755392
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b1
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if N != 0 {
		goto D
	}
	aN = Fn10115(m, 180648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aN)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn9394(m, b+624, b+320, 2166720, b+304)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
E:
	e = v + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b2
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a6
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	Fn10157(m, b+624, b+288, 100104, 2772096)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b4
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+624, b+272, 111736, 2772168)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	W = V + -1
	if 3 < uint64(W) {
		goto b
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	z = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Z = f + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ac = y + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	B = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	bd = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bi
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bl
	Fn10157(m, b+624, b+208, 127936, 2772240)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aj = f + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = w + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto U
	}
	an = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(an) {
		goto V
	}
	ao = an
W:
	E = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bp = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bv
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bx
	Fn10157(m, b+624, b+144, 123848, 2772312)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	F = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	G = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674230840
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aw = q + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bI = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bJ
	Fn10157(m, b+624, b+80, 127048, 2772384)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	I = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	J = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aG = x + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	K = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto ap
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l6))) = 0
	q = R
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto E
b:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	ba = Fn9997(m, k)
	a = m.M
	z = ba
	goto o
G:
	Y = 9221120237041090560
	goto H
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bb = Fn9997(m, c)
	a = m.M
	A = bb
	goto p
J:
	ab = 9221120237041090560
	goto K
d:
	B = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bc = Fn9997(m, j)
	a = m.M
	B = bc
	goto q
M:
	ae = 9221120237041090560
	goto N
e:
	C = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bm = Fn9997(m, l)
	a = m.M
	C = bm
	goto r
P:
	ai = 9221120237041090560
	goto Q
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bn = Fn9997(m, c)
	a = m.M
	D = bn
	goto s
S:
	al = 9221120237041090560
	goto T
g:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bo = Fn9997(m, n)
	a = m.M
	E = bo
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	F = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	by = Fn9997(m, o)
	a = m.M
	F = by
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bz = Fn9997(m, c)
	a = m.M
	G = bz
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	H = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bA = Fn9997(m, g)
	a = m.M
	H = bA
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	I = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bK = Fn9997(m, p)
	a = m.M
	I = bK
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bL = Fn9997(m, c)
	a = m.M
	J = bL
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	K = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto z
am:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bM = Fn9997(m, i)
	a = m.M
	K = bM
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto aq
}
func Fn3919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, az, aA, c, s, e, aB, f, aC, g, t, aD, A, B int32
	var C, aE, aF, aG, aH, D, h, aI, i, u, aJ, E, F, G, aK, aL int32
	var aM, aN, aO, H, I, aP, J, K, aQ, j, k, L, aR, aS, aT, N int32
	var aU, O, l, aV, n, v, aW, P, Q, R, aX, aY, aZ, a0, a1, a2 int32
	var a3, o, a4, p, w, a5, S, T, U, a6, a7, a8, a9, ba, bb, bc int32
	var bd, V, q, be, r, x, bf, W, X, Y, bg, bh, bi, bj int32
	var d, Z, bk, bl, bm, bn, bo, bp, bq, br, aa, ab, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, ac, ad, ae, af, ag, ah, ai, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, aj, bK, bL, bM, bN, bO, bP, bQ, ak, al, am int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, an int64
	var ao, ap, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, aq, ar, as, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, cA, cB, at, au, cC, cD, cE, cF, cG, cH, cI, cJ, y int64
	var z, av, aw, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 float64
	ax = m.G0
	b = ax - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ay-(b+832)) < 131073 {
		goto b
	}
	Fn8678(m, b+832)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	aA = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Fn10114(m, l1, 1)
	a = m.M
	e = c + s
	cO = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = cO
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto i
	}
	Fn10056(m, s)
	a = m.M
i:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	Fn9907(m, b+656, b+608)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bn
	cP = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bo == 7 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		g = aA
		goto l
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aC
l:
	if g == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[20])))
	if int32(uint32(t)>>16) != g {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + aD
	B = t & 65535
	C = B << 3
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bp
	cQ = *(*float64)(unsafe.Add(a, uint32(A+C+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cQ
m:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bt
	Fn9881(m, b+784, b+576, b+560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if aG == 0 {
		goto n
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bx
	Fn9166(m, b+768, b+544, 97168, b+528, 3410376, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	D = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l2)))
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if by == 7 {
		goto o
	}
	h = D
p:
	if h == 0 {
		i = D
		goto q
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aI
q:
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[21])))
	if int32(uint32(u)>>16) != i {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + aJ
	F = u & 65535
	G = F << 3
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bz
	cS = *(*float64)(unsafe.Add(a, uint32(E+G+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cS
r:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ac
	Fn10157(m, b+800, b+496, 263216, 3410520)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if aM != 72 {
		goto s
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aN = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cT))+12))
	if aN == 0 {
		goto t
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ae
	Fn10157(m, b+736, b+416, 111680, 3410592)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ah
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	I = c + H
	cU = *(*float64)(unsafe.Add(a, uint32(I)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = cU
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(I)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ag
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ai
	bE = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bE
	Fn9870(m, b+656, b+400, b+384, b+368)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
u:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bQ
v:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b1
	O = 0
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b2 == 7 {
		goto w
	}
	l = O
x:
	if l == 0 {
		n = O
		goto y
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aV
y:
	if n == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[22])))
	if int32(uint32(v)>>16) != n {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	P = c + aW
	Q = v & 65535
	R = Q << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	cY = *(*float64)(unsafe.Add(a, uint32(P+R+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cY
z:
	an = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = an
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	a0 = Fn10113(m, aZ+2100, s)
	a = m.M
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(a0)
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	Fn9870(m, b+656, b+288, b+272, b+256)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if a2 == 0 {
		goto A
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	Fn9166(m, b+720, b+240, 127048, b+224, 3410808, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ch == 7 {
		goto B
	}
	o = 0
C:
	if o == 0 {
		p = aY
		goto D
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a4
D:
	if p == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[23])))
	if int32(uint32(w)>>16) != p {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	S = c + a5
	T = w & 65535
	U = T << 3
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ci
	c0 = *(*float64)(unsafe.Add(a, uint32(S+U+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c0
E:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aq
	Fn10157(m, b+656, b+192, 263216, 3410952)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	cl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	if base.I32_wrap_i64(as) != 72 {
		goto F
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	a8 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(c1))+12))
	if a8 == 0 {
		goto G
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	Fn10157(m, b+752, b+128, 212544, 3411024)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	Fn9881(m, b+656, b+112, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ct
H:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cz
I:
	V = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cG == 7 {
		goto J
	}
	q = V
K:
	if q == 0 {
		r = V
		goto L
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = be
L:
	if r == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[24])))
	if int32(uint32(x)>>16) != r {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	W = c + bf
	X = x & 65535
	Y = X << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cH
	c3 = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c3
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = z
	av = 4681496760453955584
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cN
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		m.G0 = b + 2880
		return
	}
a:
	return
j:
	f = base.I32_trunc_sat_f64_u(cP)
	goto k
c:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	Fn9162(m, b+656, b+592, 294576, 3410304)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
A:
	Fn10017(m, 42, 96824)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96824)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = base.I32_trunc_sat_f64_u(cR)
	goto p
d:
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bB
	Fn9162(m, b+656, b+512, 245536, 3410448)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto r
s:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	Fn10157(m, b+704, b+480, 111680, 6204984)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	N = c + aT
	cW = *(*float64)(unsafe.Add(a, uint32(N)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = cW
	am = int64(*(*uint8)(unsafe.Add(a, uint32(N)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	bR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = am
	bV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bV
	Fn9870(m, b+656, b+464, b+448, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bX
	goto v
t:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(J)
	K = c + J
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(K)+1168)))
	cV = *(*float64)(unsafe.Add(a, uint32(K)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	j = Fn10049(m, aQ, 72)
	a = m.M
	k = c + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	L = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	Fn10109(m, j, L, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(j)
	aj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aj
	bK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bM
	Fn9301(m, b+656, b+336, b+320)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bO
	goto u
w:
	l = base.I32_trunc_sat_f64_u(cX)
	goto x
e:
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	Fn9162(m, b+656, b+304, 292560, 3410664)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto z
B:
	o = base.I32_trunc_sat_f64_u(cZ)
	goto C
f:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ck
	Fn9162(m, b+656, b+208, 245536, 3410880)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto E
F:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	Fn10157(m, b+656, b+176, 212544, 6205056)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	cC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	Fn9881(m, b+656, b+160, b+144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cF
	goto I
G:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	Fn8734(m, b+656, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
	goto H
J:
	q = base.I32_trunc_sat_f64_u(c2)
	goto K
g:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	Fn9162(m, b+656, b+64, 245008, 3411096)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, aI, aJ, aK, E, e, f, aL, g, u, aM int32
	var F, G, H, aN, aO, aP, I, h, aQ, i, v, aR, J, K, L, aS int32
	var aT, c, N, j, aU, k, w, aV, O, P, Q, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, R, l, a5, n, x, a6, S, T, U, a7, a8, V int32
	var o, a9, p, y, ba, W, X, Y, bb, bc, Z, q, bd, r, z, be int32
	var aa, ab, ac, bf, bg, ad, s, bh, t, A, bi, ae, af, ag, bj, bk int32
	var bl, bm int32
	var d, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, ah int64
	var ai, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, aj, ak, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, b6, B, b7, b8, b9, ca, cb, cc, cd, ce, cf, al, am, cg int64
	var ch, ci, cj, ck, cl, cm, cn, co, cp, an, cq, cr, cs, ct, cu, cv int64
	var ao, ap, cw, cx, cy, cz, cA, cB, cC, cD, C, D, aq, ar, cE, cF int64
	var cG, cH, cI, cJ, as, at, cK, cL, cM, cN, cO, cP, cQ, cR, au, av int64
	var cS, cT, aw, ax, cU, cV, cW, cX, cY, cZ, ay int64
	var c0, c1, c2, c3, c4, c5, az, aA, aB, aC, c6, c7, c8, c9, da, db float64
	var dc, dd float64
	aD = m.G0
	b = aD - 2832
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+768)) < 131073 {
		goto c
	}
	Fn8678(m, b+768)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bo
	Fn10157(m, b+752, b+640, 148536, 3899688)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	aH = Fn10129(m, b+624, 97528, 4)
	a = m.M
	if aH != 0 {
		goto d
	}
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	Fn10157(m, b+736, b+608, 148536, 3899760)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
	aJ = Fn10129(m, b+592, 123920, 6)
	a = m.M
	if aJ != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aK
n:
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bQ
	N = 0
	c4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bR == 7 {
		goto o
	}
	j = N
p:
	if j == 0 {
		k = N
		goto q
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aU
q:
	if k == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[26])))
	if int32(uint32(w)>>16) != k {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	O = c + aV
	P = w & 65535
	Q = P << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bS
	c5 = *(*float64)(unsafe.Add(a, uint32(O+Q+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c5
r:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bY
	Fn10157(m, b+704, b+432, 136616, 3900120)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	Fn9870(m, b+2816, b+416, b+400, b+384)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	Fn10157(m, b+2816, b+368, 147544, 3900192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b7
	if 1 < uint64(B+-1) {
		goto s
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) == 1 {
		goto f
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		goto t
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
u:
	m.G0 = b + 2832
	return
a:
	return
d:
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bw
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bx == 7 {
		goto v
	}
	f = E
w:
	if f == 0 {
		g = E
		goto x
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = aL
x:
	if g == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[27])))
	if int32(uint32(u)>>16) != g {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	F = e + aM
	G = u & 65535
	H = G << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = by
	c1 = *(*float64)(unsafe.Add(a, uint32(F+H+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c1
y:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ah
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	Fn10157(m, b+688, b+560, 148536, 3899904)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bF
	Fn9870(m, b+2816, b+544, b+528, b+512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	I = 0
	c2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bJ == 7 {
		goto z
	}
	h = I
A:
	if h == 0 {
		i = I
		goto B
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = aQ
B:
	if i == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[28])))
	if int32(uint32(v)>>16) != i {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	J = e + aR
	K = v & 65535
	L = K << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bK
	c3 = *(*float64)(unsafe.Add(a, uint32(J+L+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c3
C:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aj
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bO
	Fn9881(m, b+2816, b+480, b+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = e
	goto n
v:
	f = base.I32_trunc_sat_f64_u(c0)
	goto w
g:
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
	Fn9162(m, b+2816, b+576, 444072, 3899832)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto y
z:
	h = base.I32_trunc_sat_f64_u(c2)
	goto A
h:
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	Fn9162(m, b+2816, b+496, 444040, 3899976)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto C
o:
	j = base.I32_trunc_sat_f64_u(c4)
	goto p
e:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	Fn9162(m, b+2816, b+448, 443768, 3900048)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto r
f:
	ca = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cf
	Fn10157(m, b+2816, b+336, 136616, 3900264)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = al
	cg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ch
	Fn10157(m, b+672, b+320, 147544, 3900336)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cp
	Fn4032(m, b+2816, b, b+304, b+288, b+272, b+256)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if 1 < uint64(an+-1) {
		goto D
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto i
	}
	goto b
s:
	if B == 0 {
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b9
	a0 = Fn10003(m, b+352)
	a = m.M
	if a0 == 0 {
		goto b
	}
	goto f
i:
	R = 0
	c6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cs == 7 {
		goto E
	}
	l = R
F:
	if l == 0 {
		n = R
		goto G
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = a5
G:
	if n == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[29])))
	if int32(uint32(x)>>16) != n {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	S = c + a6
	T = x & 65535
	U = T << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ct
	c7 = *(*float64)(unsafe.Add(a, uint32(S+U+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c7
H:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cx
	Fn9881(m, b+2816, b+208, b+192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cz
	V = 0
	c8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cA == 7 {
		goto I
	}
	o = V
J:
	if o == 0 {
		p = V
		goto K
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = a9
K:
	if p == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[30])))
	if int32(uint32(y)>>16) != p {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	W = c + ba
	X = y & 65535
	Y = X << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cB
	c9 = *(*float64)(unsafe.Add(a, uint32(W+Y+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c9
L:
	C = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = C
	aq = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	Fn9870(m, b+2816, b+160, b+144, b+128)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Z = 0
	da = *(*float64)(unsafe.Add(a, uint32(l3)))
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cG == 7 {
		goto M
	}
	q = Z
N:
	if q == 0 {
		r = Z
		goto O
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = bd
O:
	if r == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[31])))
	if int32(uint32(z)>>16) != r {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aa = c + be
	ab = z & 65535
	ac = ab << 3
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cH
	db = *(*float64)(unsafe.Add(a, uint32(aa+ac+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = db
P:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cL
	Fn9881(m, b+2816, b+96, b+80)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cN
	ad = 0
	dc = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cO == 7 {
		goto Q
	}
	s = ad
R:
	if s == 0 {
		t = ad
		goto S
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bh
S:
	if t == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[32])))
	if int32(uint32(A)>>16) != t {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ae = c + bi
	af = A & 65535
	ag = af << 3
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cP
	dd = *(*float64)(unsafe.Add(a, uint32(ae+ag+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = dd
T:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	Fn10157(m, b+2816, b+48, 147544, 3900696)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ax
	cU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	Fn9870(m, b+2816, b+32, b+16, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
D:
	if an == 0 {
		goto b
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	a4 = Fn10003(m, b+240)
	a = m.M
	if a4 == 0 {
		goto b
	}
	goto i
E:
	l = base.I32_trunc_sat_f64_u(c6)
	goto F
j:
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cv
	Fn9162(m, b+2816, b+224, 444040, 3900408)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto H
I:
	o = base.I32_trunc_sat_f64_u(c8)
	goto J
k:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cD
	Fn9162(m, b+2816, b+176, 444072, 3900480)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto L
M:
	q = base.I32_trunc_sat_f64_u(da)
	goto N
l:
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	Fn9162(m, b+2816, b+112, 444040, 3900552)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto P
Q:
	s = base.I32_trunc_sat_f64_u(dc)
	goto R
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	Fn9162(m, b+2816, b+64, 443768, 3900624)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto T
t:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto u
}
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, au, C, av, aw, ax, ay, az, aA, f int32
	var l, aB, aC, aD, aE, D, o, E, n, F, t, aF, aG, G, aH, aI int32
	var aJ, aK, H, I, g, J, u, aL, aM, aN, K, aO, aP, aQ, aR, aS int32
	var aT, L, e, aU, N, aV, aW, aX, O, P, aY int32
	var c, aZ, a0, a1, a2, a3, a4, Q, a5, p, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, R, bf, h, S, T, U, bg, bh, bi, bj, bk, bl, V int64
	var W, X, bm, q, Y, bn, bo, bp, bq, br, Z, bs, bt, bu, bv, bw int64
	var bx, i, by, v, aa, bz, bA, j, ab, bB, bC, bD, ac, bE, r, bF int64
	var bG, bH, bI, bJ, bK, k, bL, w, ad, bM, bN, x, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, s, b4, b5, b6 int64
	var b7, b8, b9, ae, af, ag, ca, cb, cc, cd, ce, cf, cg, ah, ch, ci int64
	var cj, ck, cl, cm, cn, y, co, cp, cq, cr, cs, ct int64
	var cu, cv, z, cw, cx, ai, aj, cy, cz, ak, cA, d, cB, cC, cD, cE float64
	var al, cF, A, am, an, cG, cH, B float64
	ao = m.G0
	b = ao - 3232
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ap-(b+1184)) < 131073 {
		goto g
	}
	Fn8678(m, b+1184)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
g:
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
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a0
	Fn10157(m, b+1168, b+720, 317016, 4397784)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
	Fn10157(m, b+1152, b+704, 97528, 4397856)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a4
	at = Fn10129(m, b+688, 316048, 3)
	a = m.M
	if at == 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	C = au + l1
	cu = *(*float64)(unsafe.Add(a, uint32(C)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cu
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(C)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Q
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a5
	Fn10157(m, b+1120, b+672, 509464, 4397928)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = p
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a9
	Fn9870(m, b+1088, b+656, b+640, b+624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if ba&4294967167 != 67 {
		goto p
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bc
q:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4692531046833455104
	bf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	cv = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	Fn10143(m, b+1072, 3, b+896)
	a = m.M
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h
	U = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bh
	Fn9118(m, b+880, b+592, b+576, b+560, b+544)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bj
	Fn10015(m, b+528)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
o:
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bl
	Fn10157(m, b+944, b+512, 317016, 4398000)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = z
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	l = f + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l)+64)))
	cw = *(*float64)(unsafe.Add(a, uint32(l)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	Fn10157(m, b+944, b+496, 508632, 4398072)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cx
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = br
	Fn9876(m, b+1040, b+480, b+464, b+448, b+432)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(Z+-1) {
		goto r
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto h
	}
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aY == 0 {
		goto s
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn10004(m, l0, b+16, b)
	a = m.M
t:
	m.G0 = b + 3232
	return
p:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = be
	Fn9072(m, b+944, b+608)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto q
h:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	Fn9551(m, b+944, b+400)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bx
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	D = base.I32_trunc_sat_f64_u(cy)
	o = f + D
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if E < 1 {
		goto b
	}
	n = 0
	F = E
	t = f
u:
	if uint32(F) <= uint32(n) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(aF) <= uint32(n) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(t+aG)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto v
	}
	j = 1
	d = base.F64_reinterpret_i64(i)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = d
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l)+64)))
	cB = *(*float64)(unsafe.Add(a, uint32(l)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ab
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	Fn10157(m, b+1104, b+368, 508632, 4398144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bD
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l)+64)))
	cC = *(*float64)(unsafe.Add(a, uint32(l)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ac
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bE
	Fn10157(m, b+1008, b+352, 150128, 4398216)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	Fn9876(m, b+992, b+336, b+320, b+304, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if H != 72 {
		goto w
	}
	if j != 1 {
		goto e
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto j
	}
	g = base.I32_trunc_sat_f64_u(d)
x:
	if 2147483646 < uint32(g) {
		goto k
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto k
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	J = base.I32_trunc_sat_f64_u(cD)
	u = f + J
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aL) <= uint32(g) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aM) <= uint32(g) {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+aN+g<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto y
	}
	x = 1
	A = base.F64_reinterpret_i64(k)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = A
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b9
	Fn9876(m, b+1024, b+160, b+144, b+128, b+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(ae+-1) {
		goto z
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto m
	}
	ag = 37
A:
	y = ag
	B = z
n:
	O = n + 1
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if O < P {
		n = O
		F = P
		t = t + 8
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = B
	goto b
r:
	if Z == 0 {
		goto b
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bt
	aD = Fn10003(m, b+416)
	a = m.M
	if aD == 0 {
		goto b
	}
	goto h
c:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(D)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	Fn9424(m, b+944, b+384, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cA = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = bA
	d = cA
	goto i
v:
	if i&4398046511104 == 0 {
		goto B
	}
	G = b + 944
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	by = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cz = *(*float64)(unsafe.Add(a, uint32(b)+944))
	v = by
	ak = cz
C:
	if base.I32_wrap_i64(v) != 0 {
		j = v
		d = ak
		goto i
	}
	goto c
B:
	v = int64(uint64(i)>>43) & 255
	ak = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto C
e:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b1
	Fn9878(m, b+944, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b3
	goto f
w:
	if H&-129 != 67 {
		goto e
	}
	if j != 1 {
		goto e
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	Fn9060(m, b+944, b+272, b+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bX
	goto f
j:
	if base.F64_gt(d, float64(0)) != 0 {
		goto D
	}
	I = 0
E:
	g = I
	goto x
D:
	I = -1
	goto E
k:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	Fn9878(m, b+976, b+208, b+192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(J)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	Fn9424(m, b+944, b+176, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cF = *(*float64)(unsafe.Add(a, uint32(b)+944))
	x = bN
	A = cF
	goto l
y:
	if k&4398046511104 == 0 {
		goto F
	}
	K = b + 944
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	cE = *(*float64)(unsafe.Add(a, uint32(b)+944))
	w = bL
	al = cE
G:
	if base.I32_wrap_i64(w) != 0 {
		x = w
		A = al
		goto l
	}
	goto d
F:
	w = int64(uint64(k)>>43) & 255
	al = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto G
m:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cd
	L = 3
	Fn9120(m, b+944, L)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cf
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	e = f + base.I32_trunc_sat_f64_u(cG)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = d
	aU = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4689173275761180672
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(j)
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cH
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(cg)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if N != 0 {
		goto H
	}
	aV = Fn10115(m, 511544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aV)
	ah = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn9394(m, b+944, b+80, 2310144, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
I:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	Fn4090(m, b+944, l1, b+48, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = j
	B = d
	goto n
J:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	aT = Fn10003(m, b+96)
	a = m.M
	if aT == 0 {
		y = af
		B = z
		goto n
	}
	goto m
z:
	af = 37
	if base.B2i32(ae == 0) == 0 {
		goto J
	}
	ag = af
	goto A
H:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(N)
	goto I
s:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto t
}
func Fn4322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, aC, aD, G, c, e, aE, f, u, aF, H, I, J, aG, aH int32
	var K, g, aI, h, v, aJ, L, N, O, aK, aL, P, i, aM, j, w int32
	var aN, Q, R, S, aO, aP, x, y, aQ, aR, k, l, aS, aT, n, z int32
	var aU, T, U, V, aV, aW, aX, aY, W, aZ, o, A, a0, X, Y, Z int32
	var a1, a2, a3, a4, a5, p, q, aa, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, ab, r, bf, s, B, bg, ac, ad, ae, bh, bi int32
	var d, bj, bk, bl, bm, af, ag, bn, bo, bp, bq, br, bs, bt, bu, C int64
	var D, ah, ai, bv, bw, bx, by, bz, bA, aj, ak, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, E, F, al, am, bR int64
	var bS, an, bT, bU, bV, bW, t, bX, bY, bZ, b0, ao, ap, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, ar, cs, ct, cu, cv, cw, cx int64
	var cy, cz, as, at, au, av, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, aw, ax, cO, cP, cQ, ay, az, aA float64
	var cR, cS float64
	aB = m.G0
	b = aB - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aC-(b+896)) < 131073 {
		goto c
	}
	Fn8678(m, b+896)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bj == 7 {
		goto p
	}
	e = G
q:
	if e == 0 {
		f = G
		goto r
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aE
r:
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[34])))
	if int32(uint32(u)>>16) != f {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aF
	I = u & 65535
	J = I << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bk
	cH = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cH
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	Fn9881(m, b+880, b+608, b+592)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bq
	K = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br == 7 {
		goto t
	}
	g = K
u:
	if g == 0 {
		h = K
		goto v
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aI
v:
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[35])))
	if int32(uint32(v)>>16) != h {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + aJ
	N = v & 65535
	O = N << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	cJ = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cJ
w:
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	ah = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	Fn9870(m, b+720, b+560, b+544, b+528)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto x
	}
	i = P
y:
	if i == 0 {
		j = P
		goto z
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aM
z:
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[36])))
	if int32(uint32(w)>>16) != j {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + aN
	R = w & 65535
	S = R << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	cL = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cL
A:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	Fn9881(m, b+832, b+496, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	x = 0
	y = Fn10106(m, x, 2)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	Fn10109(m, y, x, b+464)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+y))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(y)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aQ == x {
		goto B
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	Fn9166(m, l0, b+448, 128816, b+432, 3177168, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto C
	}
	k = 0
D:
	l = c + k
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
b:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	if k != 0 {
		goto E
	}
	n = 0
F:
	if n == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3177240+n<<2&28)))
	if int32(uint32(z)>>16) != n {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = c + aU
	U = z & 65535
	V = U << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	cN = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cN
G:
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	al = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	Fn9870(m, b+688, b+400, b+384, b+368)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(an+-1) {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto h
	}
i:
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	Fn10157(m, b+864, b+96, 128816, 3177528)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bc != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))))
	ay = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ay
	aA = ay
J:
	if base.F64_eq(aA, float64(1)) != 0 {
		goto j
	}
k:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	ab = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cw == 7 {
		goto K
	}
	r = ab
L:
	if r == 0 {
		s = ab
		goto M
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bf
M:
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[37])))
	if int32(uint32(B)>>16) != s {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ac = c + bg
	ad = B & 65535
	ae = ad << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cx
	cS = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cS
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	av = 4681851352953913344
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	cC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	Fn9876(m, b+720, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
N:
	m.G0 = b + 2944
	return
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(cG)
	goto q
d:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	Fn9162(m, b+720, b+624, 244960, 3176952)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
t:
	g = base.I32_trunc_sat_f64_u(cI)
	goto u
e:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	Fn9162(m, b+720, b+576, 264544, 3177024)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto w
x:
	i = base.I32_trunc_sat_f64_u(cK)
	goto y
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	Fn9162(m, b+720, b+512, 279392, 3177096)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto A
n:
	Fn10017(m, 42, 97192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = base.I32_trunc_sat_f64_u(cM)
	goto D
E:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	n = aT
	goto F
g:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	Fn9162(m, b+720, b+416, 264544, 3177240)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto G
h:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	Fn10157(m, b+816, b+336, 128816, 3177312)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
	if t == 0 {
		goto n
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+800))
	W = base.I32_trunc_sat_f64_u(cO)
	if t != 7 {
		goto O
	}
	if W == 0 {
		goto n
	}
O:
	if k != 0 {
		goto P
	}
	o = 0
Q:
	if o == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3177384+o<<2&28)))
	if int32(uint32(A)>>16) != o {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	X = c + a0
	Y = A & 65535
	Z = Y << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	cP = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cP
R:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	Fn9881(m, b+768, b+304, b+288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if base.I32_wrap_i64(t) != 72 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	if a3 == 0 {
		goto T
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	Fn10157(m, b+752, b+208, 111680, 3177456)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	Fn9870(m, b+720, b+192, b+176, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
H:
	if an == 0 {
		goto i
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	aX = Fn10003(m, b+352)
	a = m.M
	if aX == 0 {
		goto i
	}
	goto h
P:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	o = aZ
	goto Q
o:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	Fn9162(m, b+720, b+320, 279392, 3177384)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto R
S:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	Fn10157(m, b+736, b+272, 111680, 6201816)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn9870(m, b+720, b+256, b+240, b+224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
T:
	p = Fn10049(m, aS, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	cb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	Fn10109(m, p, aa, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(p)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	Fn9301(m, b+720, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
j:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto N
U:
	if base.I32_wrap_i64(ar) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(az) != 1 {
		goto k
	}
	goto j
I:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	Fn9872(m, b+848, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if ar != 1 {
		goto U
	}
	aA = az
	goto J
K:
	r = base.I32_trunc_sat_f64_u(cR)
	goto L
l:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	Fn9162(m, b+720, b+64, 245008, 3177600)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, b, a4, a5, a6, O, c, h, a7, i, w, a8, P, Q, R, a9 int32
	var ba, bb, S, j, bc, k, x, bd, T, U, V, be, bf, bg, W, l int32
	var bh, n, y, bi, X, Y, Z, bj, bk, bl, aa, o, bm, p, z, bn int32
	var ab, ac, ad, bo, bp, bq, ae, q, br, r, A, bs, af, ag, ah, bt int32
	var bu, bv, ai, s, bw, t, B, bx, aj, ak, al, by, bz, bA, am, u int32
	var bB, v, C, bC, an, ao, ap, bD, bE int32
	var d, aq, ar, D, bF, bG, bH, bI, as, at, bJ, bK, au, bL, bM, bN int64
	var bO, bP, bQ, av, aw, bR, bS, bT, bU, bV, bW, bX, bY, E, F, ax int64
	var ay, bZ, b0, az, b1, b2, b3, b4, b5, b6, G, H, aA, aB, b7, b8 int64
	var b9, ca, cb, cc, cd, ce, cf, cg, aC, aD, aE, aF, aG, aH, aI, ch int64
	var I, aJ, aK, aL, ci, J, aM, aN, aO, aP, cj, K, ck, cl, cm, cn int64
	var co, cp, aQ, cq, cr, cs, ct, cu, cv, aR, aS, aT, aU, cw, cx, cy int64
	var cz, cA, cB, L, N, aV, aW, cC, cD, cE, cF int64
	var cG, cH, aX, aY, cI, cJ, cK, cL, aZ, a0, cM, cN, cO, cP, e, f float64
	var g, a1, a2, cQ, cR, cS, cT float64
	a3 = m.G0
	b = a3 - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(a4-(b+688)) < 131073 {
		goto h
	}
	Fn8678(m, b+688)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aq) != 0 {
		D = aq
		goto w
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	D = ar
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4607182418800017408
x:
	O = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto y
	}
	h = O
z:
	if h == 0 {
		i = O
		goto A
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = a7
A:
	if i == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(w)>>16) != i {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	P = c + a8
	Q = w & 65535
	R = Q << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	cH = *(*float64)(unsafe.Add(a, uint32(P+R+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cH
B:
	as = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = as
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bK
	Fn9881(m, b+672, b+472, b+456)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(au+-1) {
		goto C
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l2)))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto j
	}
b:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bU
	W = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bV == 7 {
		goto D
	}
	l = W
E:
	if l == 0 {
		n = W
		goto F
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bh
F:
	if n == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[39])))
	if int32(uint32(y)>>16) != n {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	X = c + bi
	Y = y & 65535
	Z = Y << 3
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bW
	cL = *(*float64)(unsafe.Add(a, uint32(X+Z+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cL
G:
	E = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	ax = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ax
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ax
	Fn9870(m, b+608, b+360, b+344, b+328)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(az+-1) {
		goto H
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto l
	}
c:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	ae = 0
	cO = *(*float64)(unsafe.Add(a, uint32(l1)))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 7 {
		goto I
	}
	q = ae
J:
	if q == 0 {
		r = ae
		goto K
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = br
K:
	if r == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[40])))
	if int32(uint32(A)>>16) != r {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	af = c + bs
	ag = A & 65535
	ah = ag << 3
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ce
	cP = *(*float64)(unsafe.Add(a, uint32(af+ah+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cP
L:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	e = *(*float64)(unsafe.Add(a, uint32(b)+672))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto d
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto M
	}
	aH = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(aH) {
		goto N
	}
	aI = aH
O:
	I = aI
n:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = I
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	aJ = D + -1
	if 3 < uint64(aJ) {
		goto e
	}
	switch base.I32_wrap_i64(aJ) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto P
	}
	aK = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(aK) {
		goto Q
	}
	aL = aK
R:
	J = aL
o:
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = J
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto f
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto S
	}
	aO = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aO) {
		goto T
	}
	aP = aO
U:
	K = aP
p:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	ck = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	co = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cm
	Fn9895(m, b+608, b+200, b+184, b+168, 5, b+520)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aQ+-1) {
		goto V
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto q
	}
g:
	am = 0
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cy == 7 {
		goto W
	}
	u = am
X:
	if u == 0 {
		v = am
		goto Y
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = bB
Y:
	if v == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[41])))
	if int32(uint32(C)>>16) != v {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	an = c + bC
	ao = C & 65535
	ap = ao << 3
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cz
	cT = *(*float64)(unsafe.Add(a, uint32(an+ap+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cT
s:
	L = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = N
	aV = 4681486864849305600
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		m.G0 = b + 2736
		return
	}
a:
	return
y:
	h = base.I32_trunc_sat_f64_u(cG)
	goto z
i:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	Fn9162(m, b+608, b+488, 244960, 3414624)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto B
j:
	S = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bN == 7 {
		goto Z
	}
	j = S
aa:
	if j == 0 {
		k = S
		goto ab
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bc
ab:
	if k == 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[42])))
	if int32(uint32(x)>>16) != k {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	T = c + bd
	U = x & 65535
	V = U << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	cJ = *(*float64)(unsafe.Add(a, uint32(T+V+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cJ
ac:
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = av
	Fn10157(m, b+640, b+408, 263288, 3414768)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bS
	Fn9908(m, b+608, b+392)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
C:
	if au == 0 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bM
	bb = Fn10003(m, b+440)
	a = m.M
	if bb == 0 {
		goto b
	}
	goto j
Z:
	j = base.I32_trunc_sat_f64_u(cI)
	goto aa
t:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	Fn9162(m, b+608, b+424, 245536, 3414696)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto ac
D:
	l = base.I32_trunc_sat_f64_u(cK)
	goto E
k:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bY
	Fn9162(m, b+608, b+376, 268080, 3414840)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto G
l:
	aa = 0
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b3 == 7 {
		goto ad
	}
	o = aa
ae:
	if o == 0 {
		p = aa
		goto af
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = bm
af:
	if p == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[43])))
	if int32(uint32(z)>>16) != p {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ab = c + bn
	ac = z & 65535
	ad = ac << 3
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b4
	cN = *(*float64)(unsafe.Add(a, uint32(ab+ad+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cN
ag:
	G = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = G
	Fn10157(m, b+624, b+280, 214544, 3414984)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aA
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ca
	Fn9870(m, b+608, b+264, b+248, b+232)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
H:
	if az == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	bl = Fn10003(m, b+312)
	a = m.M
	if bl == 0 {
		goto c
	}
	goto l
ad:
	o = base.I32_trunc_sat_f64_u(cM)
	goto ae
u:
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	Fn9162(m, b+608, b+296, 268120, 3414912)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto ag
I:
	q = base.I32_trunc_sat_f64_u(cO)
	goto J
m:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cg
	Fn9162(m, b+608, b+216, 244712, 3415056)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto L
d:
	I = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto n
M:
	if base.F64_ge(e, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
ah:
	ch = Fn9997(m, e)
	a = m.M
	I = ch
	goto n
N:
	aI = 9221120237041090560
	goto O
e:
	J = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto o
P:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ai:
	ci = Fn9997(m, f)
	a = m.M
	J = ci
	goto o
Q:
	aL = 9221120237041090560
	goto R
f:
	K = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto p
S:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
aj:
	cj = Fn9997(m, g)
	a = m.M
	K = cj
	goto p
T:
	aP = 9221120237041090560
	goto U
q:
	ai = 0
	cQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cs == 7 {
		goto ak
	}
	s = ai
al:
	if s == 0 {
		t = ai
		goto am
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = bw
am:
	if t == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[44])))
	if int32(uint32(B)>>16) != t {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aj = c + bx
	ak = B & 65535
	al = ak << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ct
	cR = *(*float64)(unsafe.Add(a, uint32(aj+al+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = cR
an:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	Fn10157(m, b+608, b+120, 214584, 3415200)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	cw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cx
	Fn9881(m, b+608, b+104, b+88)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto g
V:
	if aQ == 0 {
		goto g
	}
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	bv = Fn10003(m, b+152)
	a = m.M
	if bv == 0 {
		goto g
	}
	goto q
ak:
	s = base.I32_trunc_sat_f64_u(cQ)
	goto al
v:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cv
	Fn9162(m, b+608, b+136, 268120, 3415128)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto an
W:
	u = base.I32_trunc_sat_f64_u(cS)
	goto X
r:
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	Fn9162(m, b+608, b+72, 245008, 3415272)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn4921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, aC, aD, G, c, e, aE, f, u, aF, H, I, J, aG, aH int32
	var K, g, aI, h, v, aJ, L, N, O, aK, aL, P, i, aM, j, w int32
	var aN, Q, R, S, aO, aP, x, y, aQ, aR, k, l, aS, aT, n, z int32
	var aU, T, U, V, aV, aW, aX, aY, W, aZ, o, A, a0, X, Y, Z int32
	var a1, a2, a3, a4, a5, p, q, aa, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, ab, r, bf, s, B, bg, ac, ad, ae, bh, bi int32
	var d, bj, bk, bl, bm, af, ag, bn, bo, bp, bq, br, bs, bt, bu, C int64
	var D, ah, ai, bv, bw, bx, by, bz, bA, aj, ak, bB, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, E, F, al, am, bR int64
	var bS, an, bT, bU, bV, bW, t, bX, bY, bZ, b0, ao, ap, b1, b2, b3 int64
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, cd, ce, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, ar, cs, ct, cu, cv, cw, cx int64
	var cy, cz, as, at, au, av, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, aw, ax, cO, cP, cQ, ay, az, aA float64
	var cR, cS float64
	aB = m.G0
	b = aB - 2944
	m.G0 = b
	if 33030144 <= uint32(b+896) {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aC-(b+896)) < 131073 {
		goto c
	}
	Fn8678(m, b+896)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	G = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bj == 7 {
		goto p
	}
	e = G
q:
	if e == 0 {
		f = G
		goto r
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = aE
r:
	if f == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[45])))
	if int32(uint32(u)>>16) != f {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	H = c + aF
	I = u & 65535
	J = I << 3
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bk
	cH = *(*float64)(unsafe.Add(a, uint32(H+J+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cH
s:
	af = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bo
	Fn9881(m, b+880, b+608, b+592)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bq
	K = 0
	cI = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if br == 7 {
		goto t
	}
	g = K
u:
	if g == 0 {
		h = K
		goto v
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = aI
v:
	if h == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[46])))
	if int32(uint32(v)>>16) != h {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	L = c + aJ
	N = v & 65535
	O = N << 3
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bs
	cJ = *(*float64)(unsafe.Add(a, uint32(L+O+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cJ
w:
	C = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	ah = 4631248529308778496
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bv
	Fn9870(m, b+720, b+560, b+544, b+528)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bx == 7 {
		goto x
	}
	i = P
y:
	if i == 0 {
		j = P
		goto z
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aM
z:
	if j == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[47])))
	if int32(uint32(w)>>16) != j {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	Q = c + aN
	R = w & 65535
	S = R << 3
	by = int64(*(*uint8)(unsafe.Add(a, uint32(Q+R+S&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = by
	cL = *(*float64)(unsafe.Add(a, uint32(Q+S+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cL
A:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bC
	Fn9881(m, b+832, b+496, b+480)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bE
	x = 0
	y = Fn10106(m, x, 2)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bG
	Fn10109(m, y, x, b+464)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+y))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(y)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if aQ == x {
		goto B
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	Fn9166(m, l0, b+448, 128816, b+432, 3177888, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bL == 7 {
		goto C
	}
	k = 0
D:
	l = c + k
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
b:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	if k != 0 {
		goto E
	}
	n = 0
F:
	if n == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3177960+n<<2&28)))
	if int32(uint32(z)>>16) != n {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = c + aU
	U = z & 65535
	V = U << 3
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bO
	cN = *(*float64)(unsafe.Add(a, uint32(T+V+z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cN
G:
	E = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	al = 4631248529308778496
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = al
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = E
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bR
	Fn9870(m, b+688, b+400, b+384, b+368)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(an+-1) {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) == 1 {
		goto h
	}
i:
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	Fn10157(m, b+864, b+96, 128816, 3178248)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+872))
	if bc != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	bd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cQ))))
	ay = base.F64_convert_i32_u(bd)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ay
	aA = ay
J:
	if base.F64_eq(aA, float64(1)) != 0 {
		goto j
	}
k:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	ab = 0
	cR = *(*float64)(unsafe.Add(a, uint32(l1)))
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cw == 7 {
		goto K
	}
	r = ab
L:
	if r == 0 {
		s = ab
		goto M
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = bf
M:
	if s == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[48])))
	if int32(uint32(B)>>16) != s {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	ac = c + bg
	ad = B & 65535
	ae = ad << 3
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cx
	cS = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cS
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	av = 4681809571512057856
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	cC = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	Fn9876(m, b+720, b+48, b+32, b+16, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
N:
	m.G0 = b + 2944
	return
a:
	return
p:
	e = base.I32_trunc_sat_f64_u(cG)
	goto q
d:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bm
	Fn9162(m, b+720, b+624, 244960, 3177672)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto s
t:
	g = base.I32_trunc_sat_f64_u(cI)
	goto u
e:
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	Fn9162(m, b+720, b+576, 264544, 3177744)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto w
x:
	i = base.I32_trunc_sat_f64_u(cK)
	goto y
f:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	Fn9162(m, b+720, b+512, 279432, 3177816)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto A
n:
	Fn10017(m, 42, 97192)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k = base.I32_trunc_sat_f64_u(cM)
	goto D
E:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	n = aT
	goto F
g:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	Fn9162(m, b+720, b+416, 264544, 3177960)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto G
h:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bW
	Fn10157(m, b+816, b+336, 128816, 3178032)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = t
	bX = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
	if t == 0 {
		goto n
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+800))
	W = base.I32_trunc_sat_f64_u(cO)
	if t != 7 {
		goto O
	}
	if W == 0 {
		goto n
	}
O:
	if k != 0 {
		goto P
	}
	o = 0
Q:
	if o == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+3178104+o<<2&28)))
	if int32(uint32(A)>>16) != o {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	X = c + a0
	Y = A & 65535
	Z = Y << 3
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	cP = *(*float64)(unsafe.Add(a, uint32(X+Z+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = cP
R:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b2
	Fn9881(m, b+768, b+304, b+288)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if base.I32_wrap_i64(t) != 72 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	if a3 == 0 {
		goto T
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b4
	Fn10157(m, b+752, b+208, 111680, 3178176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ca
	Fn9870(m, b+720, b+192, b+176, b+160)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
H:
	if an == 0 {
		goto i
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	aX = Fn10003(m, b+352)
	a = m.M
	if aX == 0 {
		goto i
	}
	goto h
P:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	o = aZ
	goto Q
o:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b0
	Fn9162(m, b+720, b+320, 279432, 3178104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto R
S:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	Fn10157(m, b+736, b+272, 111680, 6201888)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	Fn9870(m, b+720, b+256, b+240, b+224)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
T:
	p = Fn10049(m, aS, 72)
	a = m.M
	q = c + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	cb = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cc
	Fn10109(m, p, aa, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(p)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	cd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	Fn9301(m, b+720, b+128, b+112)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
j:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	goto N
U:
	if base.I32_wrap_i64(ar) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(az) != 1 {
		goto k
	}
	goto j
I:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	Fn9872(m, b+848, b+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+848))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if ar != 1 {
		goto U
	}
	aA = az
	goto J
K:
	r = base.I32_trunc_sat_f64_u(cR)
	goto L
l:
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	Fn9162(m, b+720, b+64, 245008, 3178320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aJ, b, aK, aL, L, v, d, aM, aN, N, aO, aP, e, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ int32
	var h, O, P, w, Q, R, q, a0, a1, x, y, a2, S, a3, a4, a5 int64
	var a6, a7, T, a8, U, a9, ba, r, V, W, X, Y, bb, z, f, Z int64
	var aa, ab, bc, A, ac, ad, ae, bd, B, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, s, af, ag, ah, ai, bn, C, aj, ak, al, bo, D, am, an int64
	var ao, bp, E, bq, br, bs, bt, bu, bv, bw, bx, by, t, ap, aq, ar int64
	var as, bz, F, at, au, av, bA, G, aw, ax, ay, bB, H, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, u, az, aA, aB, aC, bL, I, aD, aE, aF int64
	var bM, J, aG, aH, aI, bN, K, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ int64
	var b0, g, i, j, b1, b2, b3, b4, b5, k, c, b6, l, n, b7, o float64
	var b8, p float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aK-(b+720)) < 131073 {
		goto n
	}
	Fn8678(m, b+720)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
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
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(O) != 0 {
		w = O
		goto A
	}
	P = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	w = P
A:
	Q = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.I32_wrap_i64(Q) == 0 {
		goto B
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l7)))
	q = Q
	g = b0
C:
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a1
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = 6
	Fn9120(m, b+672, L)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	d = v + base.I32_trunc_sat_f64_u(b1)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(q)
	aM = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(y)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(x)
	aN = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(aN)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682248276651540480
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = b2
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	if N != 0 {
		goto D
	}
	aO = Fn10115(m, 192176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(aO)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a5
	Fn9394(m, b+624, b+320, 2178456, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
E:
	e = v + l1
	b3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b3
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a7
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = T
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	Fn10157(m, b+624, b+288, 109312, 2819040)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b4
	U = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a9
	b5 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	Fn10157(m, b+624, b+272, 130592, 2819112)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	k = *(*float64)(unsafe.Add(a, uint32(b)+624))
	V = *(*int64)(unsafe.Add(a, uint32(b)+632))
	W = V + -1
	if 3 < uint64(W) {
		goto b
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto F
	}
	X = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(X) {
		goto G
	}
	Y = X
H:
	z = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	c = *(*float64)(unsafe.Add(a, uint32(b)+704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+712))
	Z = f + -1
	if 3 < uint64(Z) {
		goto c
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto I
	}
	aa = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aa) {
		goto J
	}
	ab = aa
K:
	A = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = A
	ac = y + -1
	if 3 < uint64(ac) {
		goto d
	}
	switch base.I32_wrap_i64(ac) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto L
	}
	ad = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ad) {
		goto M
	}
	ae = ad
N:
	B = ae
q:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = B
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bj
	Fn9895(m, b+624, b+256, b+240, b+224, 5, b+552)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b6
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	Fn10157(m, b+624, b+208, 127936, 2819184)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	l = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = *(*int64)(unsafe.Add(a, uint32(b)+632))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto O
	}
	ah = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ah) {
		goto P
	}
	ai = ah
Q:
	C = ai
r:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	aj = f + -1
	if 3 < uint64(aj) {
		goto f
	}
	switch base.I32_wrap_i64(aj) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto R
	}
	ak = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ak) {
		goto S
	}
	al = ak
T:
	D = al
s:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	am = w + -1
	if 3 < uint64(am) {
		goto g
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto U
	}
	an = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(an) {
		goto V
	}
	ao = an
W:
	E = ao
t:
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	bq = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	Fn9895(m, b+624, b+192, b+176, b+160, 5, b+480)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bw
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b7
	bx = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn10157(m, b+624, b+144, 170264, 2819256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	o = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aq = ap + -1
	if 3 < uint64(aq) {
		goto h
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto X
	}
	ar = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ar) {
		goto Y
	}
	as = ar
Z:
	F = as
u:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	at = f + -1
	if 3 < uint64(at) {
		goto i
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aa
	}
	au = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(au) {
		goto ab
	}
	av = au
ac:
	G = av
v:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = -536561674184424
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	aw = x + -1
	if 3 < uint64(aw) {
		goto j
	}
	switch base.I32_wrap_i64(aw) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto ad
	}
	ax = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ax) {
		goto ae
	}
	ay = ax
af:
	H = ay
w:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = H
	bC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	Fn9895(m, b+624, b+128, b+112, b+96, 5, b+408)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b8
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	Fn10157(m, b+624, b+80, 127912, 2819328)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = u
	p = *(*float64)(unsafe.Add(a, uint32(b)+624))
	az = *(*int64)(unsafe.Add(a, uint32(b)+632))
	aA = az + -1
	if 3 < uint64(aA) {
		goto k
	}
	switch base.I32_wrap_i64(aA) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ag
	}
	aB = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(aB) {
		goto ah
	}
	aC = aB
ai:
	I = aC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = I
	aD = f + -1
	if 3 < uint64(aD) {
		goto l
	}
	switch base.I32_wrap_i64(aD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aj
	}
	aE = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(aE) {
		goto ak
	}
	aF = aE
al:
	J = aF
y:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aG = q + -1
	if 3 < uint64(aG) {
		goto m
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto am
	}
	aH = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aH) {
		goto an
	}
	aI = aH
ao:
	K = aI
z:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	bO = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	Fn9895(m, b+624, b+64, b+48, b+32, 5, b+336)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 0 {
		goto ap
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn10004(m, l0, b+16, b)
	a = m.M
aq:
	m.G0 = b + 2768
	return
a:
	return
B:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	q = R
	g = float64(0)
	goto C
D:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(N)
	goto E
b:
	z = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
F:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ar
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ar:
	bb = Fn9997(m, k)
	a = m.M
	z = bb
	goto o
G:
	Y = 9221120237041090560
	goto H
c:
	A = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
I:
	if base.F64_ge(c, float64(0)) == 0 {
		goto as
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
as:
	bc = Fn9997(m, c)
	a = m.M
	A = bc
	goto p
J:
	ab = 9221120237041090560
	goto K
d:
	B = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto q
L:
	if base.F64_ge(j, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto d
	}
at:
	bd = Fn9997(m, j)
	a = m.M
	B = bd
	goto q
M:
	ae = 9221120237041090560
	goto N
e:
	C = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
O:
	if base.F64_ge(l, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
au:
	bn = Fn9997(m, l)
	a = m.M
	C = bn
	goto r
P:
	ai = 9221120237041090560
	goto Q
f:
	D = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
R:
	if base.F64_ge(c, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
av:
	bo = Fn9997(m, c)
	a = m.M
	D = bo
	goto s
S:
	al = 9221120237041090560
	goto T
g:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto t
U:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
aw:
	bp = Fn9997(m, n)
	a = m.M
	E = bp
	goto t
V:
	ao = 9221120237041090560
	goto W
h:
	F = ap<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto u
X:
	if base.F64_ge(o, float64(0)) == 0 {
		goto ax
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
ax:
	bz = Fn9997(m, o)
	a = m.M
	F = bz
	goto u
Y:
	as = 9221120237041090560
	goto Z
i:
	G = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto v
aa:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ay
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
ay:
	bA = Fn9997(m, c)
	a = m.M
	G = bA
	goto v
ab:
	av = 9221120237041090560
	goto ac
j:
	H = x<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
ad:
	if base.F64_ge(i, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto j
	}
az:
	bB = Fn9997(m, i)
	a = m.M
	H = bB
	goto w
ae:
	ay = 9221120237041090560
	goto af
k:
	I = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
ag:
	if base.F64_ge(p, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
aA:
	bL = Fn9997(m, p)
	a = m.M
	I = bL
	goto x
ah:
	aC = 9221120237041090560
	goto ai
l:
	J = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto y
aj:
	if base.F64_ge(c, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto l
	}
aB:
	bM = Fn9997(m, c)
	a = m.M
	J = bM
	goto y
ak:
	aF = 9221120237041090560
	goto al
m:
	K = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto z
am:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aC:
	bN = Fn9997(m, g)
	a = m.M
	K = bN
	goto z
an:
	aI = 9221120237041090560
	goto ao
ap:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto aq
}
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, b, s, t, aD, aE, aF, aG, u, v, aH, aI, w, j, k, d int32
	var x, aJ, aK, y, aL, z, aM, A, B, C, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, l, a0, D, a1, a2, a3, E, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, F, G, n, H, I, bE, o, bF, bG, bH, bI, bJ int32
	var c, J, K, bK, bL, bM, bN, L, N, O, bO, bP, P, Q, bQ, bR int64
	var bS, e, R, bT, bU, S, T, f, bV, bW, g, U, V, bX, bY, bZ int64
	var b0, W, b1, b2, b3, b4, X, b5, b6, Y, Z, b7, b8, b9, ca, p int64
	var q, h, cb, cc, i, cd, ce, aa, ab, cf, cg, ac, ad, ch, ci, ae int64
	var af, cj, ck, ag, ah, cl, cm, cn, co, r, cp, cq, cr, ai, aj, cs int64
	var ct, ak, cu, cv, al, am, cw, cx, cy, cz, an, ao, cA, cB, ap, aq int64
	var cC, cD, ar, as, cE, cF, cG int64
	var cH, at, au, av, cI, aw, ax, cJ, cK, ay, az, aA, aB, cL float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aI, aJ, aT, aV, a7, a9, bi, bk, bp, br, by, bA, bG, bI
	aC = m.G0
	b = aC - 3200
	m.G0 = b
	s = -1
	t = 0
o:
	if s == 1 {
		C = t
		goto h
	}
	if 33030144 <= uint32(b+1152) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aD-(b+1152)) < 131073 {
		goto i
	}
	Fn8678(m, b+1152)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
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
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aF != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
p:
	aG = 0
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	v = u + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = v
	aH = *(*int32)(unsafe.Add(a, _consts[51]))
	if u < aH {
		z = v
		goto j
	}
	aI = 0
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if w <= j {
		x = j
		goto q
	}
	k = j
r:
	if k != 0 {
		goto s
	}
	d = 8
t:
	if d < w {
		k = d
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = d
	x = d
q:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	y = Fn8674(m, aK, x*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = y
	if y != 0 {
		goto u
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 3200
	return
v:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bJ + -1
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bH + -1
	goto b
a:
	bD = int32(m.ExcTag)
	cG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bD == 0 {
		goto x
	}
	m.ExcPending = 1
y:
	return
h:
	if C != 0 {
		goto z
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	K = 4682408805349195776
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = K
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = J
	Fn9888(m, b+1136, b+632, b+616)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if aO != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+base.I32_trunc_sat_f64_u(cH))))
	at = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = at
	av = at
B:
	if base.F64_ne(av, float64(3)) != 0 {
		goto d
	}
C:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bS
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = e
	R = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	l = base.I32_wrap_i64(R)
	if uint32(l+-80) < 12 {
		g = e
		goto c
	}
	if l == 72 {
		g = e
		goto c
	}
	if l == 195 {
		g = e
		goto c
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bU
	Fn9115(m, b+992, b+552)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	Fn10116(m, b+536)
	a = m.M
	cI = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	D = base.I32_trunc_sat_f64_u(cI)
	f = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	a1 = base.B2i32(f&4294967295 != 0)
	if f&4294967295 != 0 {
		goto D
	}
	if D == 0 {
		g = f
		goto c
	}
D:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	Fn9207(m, b+1072, b+520)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	E = a1&base.B2i32(D == 0) ^ 1
	W = f
E:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b2
	if W != 0 {
		goto F
	}
	if E == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	Fn9116(m, b+944, b+472)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
G:
	X = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(X+-1) {
		goto H
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ax = float64(0)
	if base.F64_gt(aw, ax)|base.F64_lt(aw, ax) != 1 {
		goto e
	}
I:
	b9 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	Fn10157(m, b+912, b+440, 521448, 5508816)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = p
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cc
	Fn9870(m, b+1040, b+424, b+408, b+392)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i
	Fn8889(m, b+1056, b+376, b+360)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	ab = 4694547963475656704
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ab
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	Fn8774(m, b+864, b+344, b+328)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_eq(cJ, float64(0)) != 0 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if ac == 0 {
		goto J
	}
	if ac != 7 {
		goto l
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.I32_trunc_sat_f64_u(cK) != 0 {
		goto l
	}
J:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ad
K:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ck
	bg = Fn10129(m, b+296, 733512, 3)
	a = m.M
	if bg != 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bh == 0 {
		goto L
	}
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	Fn10004(m, l0, b+56, b+40)
	a = m.M
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bj + -1
	goto b
j:
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	A = aM + z*164 + -164
	B = b + 684
	if B == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = 0
	goto h
u:
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	z = aL
	goto j
s:
	d = k << 1
	goto t
M:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aY + -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ == aX {
		goto N
	}
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Q
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bR
	Fn10004(m, l0, b+664, b+648)
	a = m.M
	goto b
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS == 0 {
		goto O
	}
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	Fn10004(m, l0, b+584, b+568)
	a = m.M
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aU + -1
	goto b
P:
	if base.I32_wrap_i64(L) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(au) == 3 {
		goto C
	}
	goto d
A:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	Fn9872(m, b+1120, b+600)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if L != 1 {
		goto P
	}
	av = au
	goto B
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aW + -1
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
c:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	Fn9878(m, b+976, b+504, b+488)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b0
	E = 0
	W = g
	goto E
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 0 {
		goto Q
	}
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b8
	Fn10004(m, l0, b+24, b+8)
	a = m.M
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = a8 + -1
	goto b
H:
	if X == 0 {
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b6
	a5 = Fn10003(m, b+456)
	a = m.M
	if a5 != 0 {
		goto I
	}
	goto e
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ba + -1
	goto b
k:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	Fn10157(m, b+800, b+280, 733520, 5508960)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = r
	cp = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cp
	if 1 < uint64(r+-1) {
		goto R
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto f
	}
S:
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(ak+-1) {
		goto T
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l4)))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) == 1 {
		goto m
	}
g:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bC == 0 {
		goto w
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	Fn10004(m, l0, b+120, b+104)
	a = m.M
	goto v
l:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ci
	Fn10157(m, b+832, b+312, 733504, 5508888)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ae
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bl + -1
	goto b
f:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bo == 0 {
		goto U
	}
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn10004(m, l0, b+88, b+72)
	a = m.M
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bq + -1
	goto b
R:
	if r == 0 {
		goto f
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	bn = Fn10003(m, b+264)
	a = m.M
	if bn != 0 {
		goto S
	}
	goto f
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bs + -1
	goto b
m:
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	am = 4694548100914610176
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = am
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = al
	Fn8774(m, b+768, b+232, b+216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto V
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cz
	Fn10157(m, b+736, b+200, 733520, 5509032)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ao
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cB
	bw = Fn10154(m, b+184, b+168)
	a = m.M
	if bw != 0 {
		goto g
	}
V:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bx == 0 {
		goto W
	}
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cD
	Fn10004(m, l0, b+152, b+136)
	a = m.M
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bz + -1
	goto b
T:
	if ak == 0 {
		goto g
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	bt = Fn10003(m, b+248)
	a = m.M
	if bt == 0 {
		goto g
	}
	goto m
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bB + -1
	goto b
x:
	F = int32(cG)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 684
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if I == 0 {
		goto n
	}
	if H == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if bE == H {
		goto X
	}
	o = 0
Y:
	if o != 0 {
		goto Z
	}
	Fn66(m, n, G)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	s = o
	t = G
	goto o
n:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	o = I
	goto Y
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, aD, b, E, k, l, n, F, aE, aF, G, g, o, h, aG, H int32
	var I, aH, aI, J, s, t, i, K, aJ, aK, L, aL, N, aM, O, P int32
	var d, c, e, Q, aN, R, aO, aP, aQ, aR, aS, S, u, aT, aU, T int32
	var aV, U, aW, aX, V, v, aY, W, p, aZ, a0, a1, X, w, a2, a3 int32
	var a4, a5, a6, Y, a7, a8, a9, ba, Z, bb, bc, bd, be, bf, bg, bh int32
	var bi, aa, bj, bk, bl, bm, bn, bo, bp, bq, ab, ac, x, ad, ae, br int32
	var y, bs, bt, bu, bv int32
	var f, af, ag, bw, ah, ai, bx, by, bz, bA, bB, bC, z, bD, bE, bF int64
	var aj, bG, bH, bI, A, ak, al, bJ, bK, B, am, an, bL, bM, ao, bN int64
	var bO, bP, ap, aq, bQ, bR, ar, bS, bT, bU, bV, bW, as, bX, bY, at int64
	var bZ, au, av, q, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aw int64
	var ax, r, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, ay, az, cq, C, D, aA, cr, aB, aC, cs, ct, cu float64
	_, _, _, _, _, _, _, _ = aG, aI, aJ, a8, be, bg, bl, bn
	j = 0
	aD = m.G0
	b = aD - 2944
	m.G0 = b
	E = -1
	k = j
	l = j
	n = j
	F = j
l:
	if E == 1 {
		d = k
		c = l
		e = n
		Q = F
		goto f
	}
	if 33030144 <= uint32(b+880) {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aE-(b+880)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = n
	Fn8678(m, b+880)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = n
	G = 3
	g = Fn10114(m, l2, G)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	h = o + g
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(af)
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = cn
	if uint32(base.I32_wrap_i64(af)) < uint32(G) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = g
	Fn10056(m, g)
	a = m.M
m:
	aG = 0
	H = *(*int32)(unsafe.Add(a, _consts[50]))
	I = H + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = I
	aH = *(*int32)(unsafe.Add(a, _consts[51]))
	if H < aH {
		N = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = g
	aI = 0
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	if J <= s {
		K = s
		goto n
	}
	t = s
o:
	if t != 0 {
		goto p
	}
	i = 8
q:
	if i < J {
		t = i
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = i
	K = i
n:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
	L = Fn8674(m, aK, K*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = L
	if L != 0 {
		goto r
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto s
i:
	goto t
a:
	bq = int32(m.ExcTag)
	cm = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bq == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
f:
	if Q != 0 {
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	R = d + aN
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	co = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	bw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bw
	Fn9907(m, b+848, b+376)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if ah == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = ah
x:
	if ai != 7 {
		goto y
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(cp) == 0 {
		goto c
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	Fn10157(m, b+816, b+360, 3152, 4336296)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn10157(m, b+704, b+344, 5512, 4336368)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	bD = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bD
	if 1 < uint64(z+-1) {
		goto z
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+816))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto d
	}
A:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = d + bi
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(aa)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	cu = *(*float64)(unsafe.Add(a, uint32(aa)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cu
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	cb = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	cc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn9870(m, b+512, b+312, b+296, b+280)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cf
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	Fn10004(m, l0, b+264, b+248)
	a = m.M
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bm + -1
b:
	m.G0 = b + 2944
	return
h:
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	O = aM + N*164 + -164
	P = b + 476
	if P == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	d = o
	c = h
	e = g
	Q = 0
	goto f
r:
	aL = *(*int32)(unsafe.Add(a, _consts[50]))
	N = aL
	goto h
p:
	i = t << 1
	goto q
C:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	Fn10017(m, 42, 96968)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto i
e:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd == 0 {
		goto D
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bf + -1
	goto b
w:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = a9 + -1
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = d + ba
	av = int64(*(*uint8)(unsafe.Add(a, uint32(Z)+48)))
	ct = *(*float64)(unsafe.Add(a, uint32(Z)+40))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = av
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = q
	b1 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b2
	Fn9870(m, b+816, b+456, b+440, b+424)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	Fn10004(m, l0, b+408, b+392)
	a = m.M
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(S)
	u = d + S
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	cq = *(*float64)(unsafe.Add(a, uint32(u)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aj
	Fn7980(m, b+688, aT, b+232, b+216)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	Fn9120(m, b+672, 2)
	a = m.M
	C = *(*float64)(unsafe.Add(a, uint32(b)+672))
	A = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = C
	T = base.I32_wrap_i64(A)
	if uint32(T) < 3 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	Fn10056(m, e)
	a = m.M
F:
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ak
	al = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	Fn9166(m, b+640, b+200, 265936, b+184, 2295096, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	Fn9120(m, b+624, 2)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+624))
	B = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = D
	U = base.I32_wrap_i64(B)
	if uint32(U) < 3 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	Fn10056(m, e)
	a = m.M
G:
	am = 2
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	Fn9166(m, b+592, b+168, 265936, b+152, 2295168, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	V = d + aX
	v = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	aA = *(*float64)(unsafe.Add(a, uint32(V)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = base.I64_extend_i32_u(v)
	if v == 0 {
		goto H
	}
	if v != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(aA) != 0 {
		goto j
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	Fn10017(m, 42, 97192)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
z:
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bF
	aS = Fn10003(m, b+328)
	a = m.M
	if aS != 0 {
		goto A
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	W = Fn10114(m, e, 2)
	a = m.M
	p = d + W
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	aZ = Fn10113(m, aP+4099, W)
	a = m.M
	ao = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(aZ)
	bN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	Fn9930(m, b+736, b+136, b+120)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ap = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	Fn9166(m, b+560, b+104, 265936, b+88, 2295240, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 37
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(X)
	w = d + X
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	cr = *(*float64)(unsafe.Add(a, uint32(w)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ar
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	bS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	Fn7990(m, b+544, a2, b+72, b+56)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	Fn10157(m, b+528, b+40, 265936, 2295312)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(as+-1) {
		goto I
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+528))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) != 1 {
		goto e
	}
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = d + a6
	at = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	cs = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	Fn9907(m, b+848, b+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if base.B2i32(au == 0) == 0 {
		ai = au
		goto x
	}
	goto c
I:
	if as == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2932)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+2940)) = e
	bX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	a5 = Fn10003(m, b+24)
	a = m.M
	if a5 == 0 {
		goto e
	}
	goto J
E:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	goto b
D:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bh + -1
	goto b
B:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bo + -1
	goto b
u:
	ab = int32(cm)
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = b + 476
	ae = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ae == 0 {
		goto k
	}
	if ad == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if br == ad {
		goto K
	}
	y = 0
L:
	if y != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(b)+2940))
		bt = *(*int32)(unsafe.Add(a, uint32(b)+2936))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+2932))
		E = y
		k = bt
		l = bu
		n = bs
		F = ac
		goto l
	}
	Fn66(m, x, ac)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	y = ae
	goto L
}
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, b, W, X, Y, Z, aa, ab, g, ac, ad, ae, n, af, o, d int32
	var ag, p, ah, ai, aj, ak, q, r, s, e, al, t, am, an, ao, i int32
	var j, u, v, ap, aq, ar, k, w, as, x, f, at, y, au, av, aw int32
	var ax, h, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT int32
	var c, aU, aV, z, aW, aX, A, B, aY, aZ, a0, a1, a2, C, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, D, bh, bi, bj int64
	var bk, bl, E, bm, bn, bo, F, G, bp, bq, br, H, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, I, bB, bC, bD, l, bE, bF, bG, J, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, K, bS, bT, bU, bV, L, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	var N, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct int64
	var O, cu, cv, cw, cx, P, cy, cz, cA, cB, cC, Q, cD, R, S, cE float64
	var T, U, cF, cG float64
	V = m.G0
	b = V - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1040) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(W-(b+1040)) < 131073 {
		goto d
	}
	Fn8678(m, b+1040)
	a = m.M
	X = m.ExcPending
	if X != 0 {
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
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	Fn10157(m, b+1024, b+720, 3152, 5645760)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 2
	z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1032)))
	if z != 6 {
		goto h
	}
	O = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = O
	if z == 6 {
		goto j
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	Fn10157(m, b+992, b+320, 710344, 5645832)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if aa != 72 {
		goto k
	}
	ab = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ac = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(cu))+12))
	if ac == ab {
		goto l
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn10157(m, b+928, b+192, 111680, 5645904)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn10157(m, b+896, b+176, 3152, 5645976)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	n = g + l1
	cv = *(*float64)(unsafe.Add(a, uint32(n)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = 4
	Fn9120(m, b+832, o)
	a = m.M
	cw = *(*float64)(unsafe.Add(a, uint32(b)+832))
	d = g + base.I32_trunc_sat_f64_u(cw)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4694676056580292608
	ag = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ag)
	cx = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cx
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = cv
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	if p != 0 {
		goto m
	}
	ah = Fn10115(m, 758264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(ah)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	Fn9394(m, b+784, b+160, 2504328, b+144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn9870(m, b+960, b+128, b+112, b+96)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	m.G0 = b + 3088
	return
a:
	return
h:
	O = float64(1)
	goto i
o:
	Fn10017(m, 42, 96824)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	h = ax + l1
	cD = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cD
	I = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bB
	Fn10157(m, b+992, b+704, 758112, 5646192)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bD
	Fn10157(m, b+976, b+688, 513560, 5646264)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	bE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bE
	if 1 < uint64(l+-1) {
		goto p
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+976))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto e
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(K+-1) {
		goto q
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+960))
	U = float64(0)
	if base.F64_gt(T, U)|base.F64_lt(T, U) == 1 {
		goto f
	}
g:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cc
	N = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	cG = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = N
	cd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	Fn10157(m, b+784, b+432, 758120, 5646912)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	Fn10157(m, b+944, b+416, 3152, 5646984)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cn
	Fn9870(m, b+928, b+400, b+384, b+368)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if aR == 0 {
		goto o
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cr
	Fn9166(m, b+784, b+352, 3152, b+336, 5647056, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
k:
	F = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	Fn10157(m, b+864, b+304, 111680, 6311112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	Fn10157(m, b+832, b+288, 3152, 6311184)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	w = k + l1
	cA = *(*float64)(unsafe.Add(a, uint32(w)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	cB = *(*float64)(unsafe.Add(a, uint32(b)+832))
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	x = 4
	Fn9120(m, b+816, x)
	a = m.M
	cC = *(*float64)(unsafe.Add(a, uint32(b)+816))
	f = k + base.I32_trunc_sat_f64_u(cC)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(br)
	at = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694676056580292608
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cB
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cA
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	if y != 0 {
		goto r
	}
	au = Fn10115(m, 909136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(au)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	bs = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bu
	Fn9394(m, b+784, b+272, 5646120, b+256)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
s:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bA
	Fn9870(m, b+976, b+240, b+224, b+208)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
l:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bd
	Fn10157(m, b+944, b+80, 3152, 5646048)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bf
	q = g + l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	P = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(r) & 255
	s = 4
	Fn9120(m, b+880, s)
	a = m.M
	cy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = g + base.I32_trunc_sat_f64_u(cy)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694676056580292608
	al = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(al)
	cz = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = cz
	bg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = P
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	if t != 0 {
		goto t
	}
	am = Fn10115(m, 758312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(am)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	bh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	Fn9394(m, b+784, b+64, 2504400, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
u:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	i = Fn10049(m, ao, 72)
	a = m.M
	j = g + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	u = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i + u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	bk = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bl
	Fn10109(m, i, v, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(i)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	bm = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn9301(m, b+960, b+u, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
m:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(p)
	goto n
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(t)
	goto u
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(y)
	goto s
e:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = Q
	J = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	cE = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	bH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	Fn10157(m, b+912, b+656, 758112, 5646336)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	Fn10157(m, b+896, b+640, 513560, 5646408)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	Fn10157(m, b+880, b+624, 721928, 5646480)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	Fn10157(m, b+864, b+608, 722080, 5646552)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bP
	Fn10157(m, b+848, b+592, 97528, 5646624)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bR
	aG = Fn10129(m, b+576, 485920, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(aG)
	goto c
p:
	if l == 0 {
		goto c
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bG
	aA = Fn10003(m, b+672)
	a = m.M
	if aA == 0 {
		goto c
	}
	goto e
f:
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bV
	L = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	cF = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	bW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bW
	Fn10157(m, b+784, b+544, 758184, 5646696)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	Fn10157(m, b+944, b+528, 3152, 5646768)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b6
	Fn9870(m, b+928, b+512, b+496, b+480)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if aL == 0 {
		goto v
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ca
	Fn9166(m, b+784, b+464, 3152, b+448, 5646840, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	if K == 0 {
		goto g
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bT
	aH = Fn10003(m, b+560)
	a = m.M
	if aH == 0 {
		goto g
	}
	goto f
v:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var av, a, aw, ax, t, d, f, ay, g, o, az, u, v, w, aA, x int32
	var aB, aC, aD, y, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, z int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, A, e, a1, h int32
	var p, a2, B, C, D, E, a3, F, i, a4, j, q, a5, G, H, I int32
	var a6, a7, a8 int32
	var c, a9, ba, bb, bc, bd, be, k, bf, J, K, L, N, bg, bh, bi int64
	var bj, l, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, O, bu, bv, P int64
	var Q, r, s, bw, bx, by, bz, bA, bB, R, S, T, U, bC, bD, bE int64
	var bF, n, bG, bH, bI, bJ, bK, bL, bM, bN, V, W, X, Y, Z, aa int64
	var bO, bP, ab, bQ, bR, ac, bS, bT, bU, bV, ad, bW, bX, ae, af, ag int64
	var ah, ai, aj, bY, bZ, ak, al, am, an, b0, b1, b2, b3, b4, b5, ao int64
	var b6, b7, ap, b8, b9, ca, cb, cc, cd, ce, aq, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var cx, cy, cz, ar, as, cA, at, au, cB, cC, cD, cE float64
	av = m.G0
	a = av - 3088
	m.G0 = a
	if 33030144 <= uint32(a+1024) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(aw-(a+1024)) < 131073 {
		goto d
	}
	Fn8678(m, a+1024)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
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
	a9 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ba
	t = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	cx = *(*float64)(unsafe.Add(b, uint32(l2)))
	bb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if bb == 7 {
		goto p
	}
	f = t
q:
	if f == 0 {
		g = t
		goto r
	}
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(d+f)+6)))
	g = ay
r:
	if g == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d+g<<2&28)+uint32(_consts[60])))
	if int32(uint32(o)>>16) != g {
		goto e
	}
	az = *(*int32)(unsafe.Add(b, uint32(d+f)+12))
	u = d + az
	v = o & 65535
	w = v << 3
	bc = int64(*(*uint8)(unsafe.Add(b, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bc
	cy = *(*float64)(unsafe.Add(b, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = cy
s:
	k = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = k
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bf
	if k == 0 {
		goto f
	}
	cz = *(*float64)(unsafe.Add(b, uint32(a)+992))
	x = base.I32_trunc_sat_f64_u(cz)
	if k != 7 {
		goto t
	}
	if x == 0 {
		goto f
	}
t:
	aB = 0
	aC = *(*int32)(unsafe.Add(b, _consts[10]))
	aD = Fn10113(m, aC+3795, aB)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_convert_i32_u(aD)
	y = base.I32_wrap_i64(k)
	if y == 81 {
		goto u
	}
	if y != 72 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(b, uint32(d+x)+12))
	if aE == 0 {
		goto w
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = J
	Fn10157(m, a+912, a+544, 97256, 4226712)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = L
	bg = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bj
	Fn9870(m, a+944, a+528, a+512, a+496)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
x:
	bq = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = br
g:
	z = *(*int32)(unsafe.Add(b, uint32(a)+968))
	if z == 81 {
		goto y
	}
	if z != 72 {
		goto z
	}
	cA = *(*float64)(unsafe.Add(b, uint32(a)+960))
	aP = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(cA))+12))
	if aP == 0 {
		goto A
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = V
	Fn10157(m, a+896, a+240, 97264, 4226856)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = 4683485776988602368
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Z
	bO = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bP
	Fn9870(m, a+928, a+224, a+208, a+192)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
B:
	bS = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bT
h:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cb
	Fn9918(m, a+3072, a+80)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cd
	a0 = *(*int32)(unsafe.Add(b, uint32(a)+1016))
	if a0 == 0 {
		goto C
	}
	A = 0
	cB = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if ce == 7 {
		goto D
	}
	e = A
E:
	if e == 0 {
		h = A
		goto F
	}
	a1 = int32(*(*uint16)(unsafe.Add(b, uint32(d+e)+6)))
	h = a1
F:
	if h == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(d+h<<2&28)+uint32(_consts[61])))
	if int32(uint32(p)>>16) != h {
		goto i
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+936))
	a2 = *(*int32)(unsafe.Add(b, uint32(d+e)+12))
	B = d + a2
	C = p & 65535
	D = 3
	E = C << (uint(D) % 32)
	cC = *(*float64)(unsafe.Add(b, uint32(a)+928))
	*(*float64)(unsafe.Add(b, uint32(B+E+p&65528)+8)) = cC
	*(*uint8)(unsafe.Add(b, uint32(B+C+E&524224))) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < uint32(D) {
		goto j
	}
	Fn10056(m, e)
	b = m.M
j:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ck
	F = 0
	cD = *(*float64)(unsafe.Add(b, uint32(l2)))
	cl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if cl == 7 {
		goto G
	}
	i = F
H:
	if i == 0 {
		j = F
		goto I
	}
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(d+i)+6)))
	j = a4
I:
	if j == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(b, uint32(d+j<<2&28)+uint32(_consts[62])))
	if int32(uint32(q)>>16) != j {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(d+i)+12))
	G = d + a5
	H = q & 65535
	I = H << 3
	cm = int64(*(*uint8)(unsafe.Add(b, uint32(G+H+I&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cm
	cE = *(*float64)(unsafe.Add(b, uint32(G+I+q&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = cE
J:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cq
	a7 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if a7 == 0 {
		goto K
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cu
	Fn10004(m, l0, a+16, a)
	b = m.M
L:
	m.G0 = a + 3088
	return
a:
	return
p:
	f = base.I32_trunc_sat_f64_u(cx)
	goto q
e:
	bd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = be
	Fn9162(m, a+3072, a+704, 3128, 4226496)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto s
l:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bN
	goto g
b:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	bG = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = n
	Fn9106(m, a+3072, a+592, a+576, a+560)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bL
	goto l
f:
	Fn10017(m, 42, 97192)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = R
	Fn10157(m, a+880, a+432, 97256, 6239184)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = T
	bC = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bF
	Fn9870(m, a+960, a+416, a+400, a+384)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
u:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bt
	Fn8778(m, a+832, a+688)
	b = m.M
	O = *(*int64)(unsafe.Add(b, uint32(a)+840))
	if 1 < uint64(O+-1) {
		goto M
	}
	ar = *(*float64)(unsafe.Add(b, uint32(a)+832))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) == 1 {
		goto m
	}
	goto b
w:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = l
	bk = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = l
	Fn8733(m, a+3072, a+480, a+464, a+448)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bp
	goto x
m:
	P = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = P
	Fn10157(m, a+3072, a+656, 97256, 4226784)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = r
	bw = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+984))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bz
	Fn9870(m, a+3072, a+640, a+624, a+608)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bB
	goto l
M:
	if O == 0 {
		goto b
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bv
	aI = Fn10003(m, a+672)
	b = m.M
	if aI == 0 {
		goto b
	}
	goto m
n:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b9
	goto h
c:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ao
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b7
	ap = 4683485776988602368
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ao
	Fn9179(m, a+928, a+272, a+256)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto n
z:
	ak = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ak
	Fn10157(m, a+864, a+144, 97264, 6239256)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	am = 4683485776988602368
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = an
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = b3
	Fn9870(m, a+3072, a+128, a+112, a+96)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b5
	goto h
y:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bV
	Fn8778(m, a+768, a+368)
	b = m.M
	ad = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if 1 < uint64(ad+-1) {
		goto N
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+768))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto o
	}
	goto c
A:
	ab = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ab
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bR
	ac = 4683485776988602368
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ab
	Fn9192(m, a+928, a+176, a+160)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto B
o:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ae
	Fn10157(m, a+896, a+336, 97264, 4226928)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = 4683485776988602368
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ai
	bY = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bZ
	Fn9870(m, a+928, a+320, a+304, a+288)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto n
N:
	if ad == 0 {
		goto c
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bX
	aT = Fn10003(m, a+352)
	b = m.M
	if aT == 0 {
		goto c
	}
	goto o
C:
	Fn10017(m, 42, 96824)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	e = base.I32_trunc_sat_f64_u(cB)
	goto E
i:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ci
	Fn9166(m, a+3072, a+64, 244576, a+48, 4227000, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
G:
	i = base.I32_trunc_sat_f64_u(cD)
	goto H
k:
	cn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = co
	Fn9162(m, a+3072, a+32, 244576, 4227072)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto J
K:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(l0))) = cw
	goto L
}
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, aL, b, h, P, Q, d, c, e, l, R, aM, n, S, aN, aO int32
	var T, aP, aQ, aR, i, U, y, aS, aT, o, V, aU, W, z, aV, aW int32
	var aX, X, Y, aY, aZ, Z, A, B, p, aa, a0, a1, ab, a2, ac, a3 int32
	var ad, ae, f, g, af, a4, C, a5, D, u, E, a6, a7, a8, F, v int32
	var G, ag, ah, ai, H, a9, ba, q, aj, ak, bb, bc, bd, al, am, an int32
	var I, ao, ap, be, aq, ar, bf, bg, bh, bi, bj, bk, bl, bm, bn, as int32
	var at, J, au, av, bo, K, bp, bq, br, bs, bt, bu int32
	var w, bv, bw, L, aw, ax, bx, by, bz, r, bA, bB, bC, bD, ay, az int64
	var bE, bF, bG, bH, bI, bJ, aA, aB, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, bU, bV, aC, aD, bW, bX, bY, bZ, b0, b1, b2, b3, aE, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, N, cN, x, aF, aG, cO, aH, aI, cP, s, cQ, cR, j, t, cS float64
	var cT, aJ, O, aK float64
	_, _, _, _, _ = aX, aZ, a0, bi, bk
	k = 0
	aL = m.G0
	b = aL - 688
	m.G0 = b
	h = l1 + 8
	P = -1
	Q = k
	d = k
	c = k
	e = k
	l = k
	R = k
s:
	if P == 1 {
		f = Q
		g = l
		af = R
		goto g
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aM != 0 {
		goto t
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bw
t:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n&-129 == 67 {
		goto h
	}
	if n < 6 {
		goto h
	}
	cM = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = 0
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cM) == S) == S {
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	Fn10017(m, 42, 58328)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = b + 688
	return
c:
	goto v
a:
	bn = int32(m.ExcTag)
	cL = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bn == 0 {
		goto w
	}
	m.ExcPending = 1
x:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	cD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cK
	Fn9220(m, l0, b+352, b+336, b+320, b+304)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
g:
	if af != 0 {
		goto y
	}
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a4 != 1 {
		goto z
	}
	C = base.I32_wrap_i64(aE)
	if C == 72 {
		goto A
	}
	if C == 81 {
		goto B
	}
	if C != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	Fn10017(m, 42, 66928)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
u:
	if n != 33 {
		goto D
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(L) != 7 {
		x = N
		r = L
		goto j
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		x = N
		r = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	ax = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	Fn9293(m, b+616, b+288, b+272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+616))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+624))
	x = cN
	r = bz
j:
	T = base.I32_wrap_i64(r)
	if T != 5 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+568)) = x
k:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bE
	bG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn9298(m, l0, b+240, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
D:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = l2 + 8
	aF = *(*float64)(unsafe.Add(a, uint32(l4)))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aB != 1 {
		goto F
	}
	o = base.B2i32(aA != 1) | base.F64_ne(aF, aG)
d:
	V = 1
	if base.B2i32(uint32(n+-80) < 12)&base.B2i32(aR == V)&o != V {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bV
	Fn9227(m, b+552, b+448, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+552))
	if base.F64_ne(cO, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+632)) = x
	if T&-129 == 67 {
		bA = *(*int64)(unsafe.Add(a, uint32(b)+640))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = bA
		bB = *(*int64)(unsafe.Add(a, uint32(b)+632))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = bB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	bC = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	Fn9072(m, b+568, b+256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
F:
	U = base.I32_wrap_i64(aA)
	y = base.I32_wrap_i64(aB)
	if y&-129 != 67 {
		goto G
	}
	if U&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
		bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
		bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
		aS = Fn10130(m, b+480, b+464)
		a = m.M
		o = base.B2i32(aS == 0)
		goto d
	}
G:
	if y != U {
		o = 1
		goto d
	}
	if y == 4 {
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
		bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
		bP = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
		bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = bQ
		bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
		aT = Fn10146(m, b+512, b+496)
		a = m.M
		o = base.B2i32(aT != 0)
		goto d
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aG))
	goto d
l:
	aH = *(*float64)(unsafe.Add(a, uint32(l4)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if aD != 1 {
		goto H
	}
	if aC != 1 {
		goto b
	}
	if base.F64_ne(aH, aI) != 0 {
		goto b
	}
f:
	aX = 0
	X = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = X + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = Y
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	if X < aY {
		ac = Y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	aZ = 0
	Z = *(*int32)(unsafe.Add(a, _consts[50]))
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	if Z <= A {
		aa = A
		goto I
	}
	B = A
J:
	if B != 0 {
		goto K
	}
	p = 8
L:
	if p < Z {
		B = p
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = p
	aa = p
I:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[52]))
	ab = Fn8674(m, a1, aa*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = ab
	if ab != 0 {
		goto M
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	W = base.I32_wrap_i64(aC)
	z = base.I32_wrap_i64(aD)
	if z&-129 != 67 {
		goto N
	}
	if W&-129 == 67 {
		goto O
	}
N:
	if z != W {
		goto b
	}
	if z != 4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bZ
	aV = Fn10146(m, b+416, b+400)
	a = m.M
	if aV != 0 {
		goto b
	}
	goto f
P:
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(aI) {
		goto b
	}
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h
	b0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	aW = Fn10130(m, b+384, b+368)
	a = m.M
	if aW != 0 {
		goto f
	}
	goto b
m:
	a3 = *(*int32)(unsafe.Add(a, _consts[52]))
	ad = a3 + ac*164 + -164
	ae = b + 532
	if ae == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	f = h
	g = i
	af = 0
	goto g
M:
	a2 = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = a2
	goto m
K:
	p = B << 1
	goto L
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bl + -1
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bj + -1
	goto c
z:
	if aE != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	Fn10017(m, 42, 66928)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cw
	Fn9292(m, b+600, b+32, b+16, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
B:
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cg != 1 {
		goto S
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = cQ
T:
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(t, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_u(t)
	G = d
U:
	if base.F64_ne(t, base.F64_convert_i32_u(v)) != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	ah = ag + base.I32_trunc_sat_f64_u(cS)
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != -1 {
		ao = c
		ap = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	H = b + 112
	a9 = 0
	ba = m.G0
	q = ba - 16
	m.G0 = q
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = *(*float64)(unsafe.Add(a, uint32(H)))
	ak = aj + base.I32_trunc_sat_f64_u(cT)
	bb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bb-bc+aj)))
	if bd&2147483647 == 2147483646 {
		I = a9
		goto W
	}
	cn = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q))) = co
	al = Fn9061(m, q)
	a = m.M
	am = 0
	if am < al {
		goto X
	}
	an = am
Y:
	I = an
W:
	m.G0 = q + 16
	ao = I
	ap = I
V:
	if uint32(ap) <= uint32(v) {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	ar = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
aa:
	*(*uint8)(unsafe.Add(a, uint32(ag+be+v)+4)) = uint8(ar)
o:
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cq
	goto e
A:
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(s, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto p
	}
	u = base.I32_trunc_sat_f64_u(s)
	E = e
ab:
	if 2147483646 < uint32(u) {
		goto q
	}
	if base.F64_ne(s, base.F64_convert_i32_u(u)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	Fn10112(m, base.I32_trunc_sat_f64_u(cP), u, b+48)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b7
ac:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	if base.F64_gt(s, float64(0)) != 0 {
		goto ad
	}
	D = 0
ae:
	u = D
	E = D
	goto ab
ad:
	D = -1
	goto ae
q:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn9292(m, b+584, b+96, b+80, b+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto ac
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 != 1 {
		goto af
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ci
ag:
	cR = *(*float64)(unsafe.Add(a, uint32(b)+536))
	j = cR
	goto T
af:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	Fn9062(m, b+536, b+128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto ag
n:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	if base.F64_gt(t, float64(0)) != 0 {
		goto ah
	}
	F = 0
ai:
	v = F
	G = F
	goto U
ah:
	F = -1
	goto ai
X:
	an = al
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aq = 0
		goto aj
	}
	aJ = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aJ)), j)
	if base.F64_lt(O, float64(0)) != 0 {
		goto ak
	}
	aK = O
al:
	aq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aK))
aj:
	ar = aq
	goto aa
ak:
	aK = base.F64_add(O, aJ)
	goto al
R:
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	Fn9292(m, b+600, b+176, b+160, b+144)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto e
w:
	as = int32(cL)
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(as+4)))
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	au = b + 532
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if av == 0 {
		goto r
	}
	if au == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if bo == au {
		goto am
	}
	K = 0
an:
	if K != 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(b)+684))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+680))
		br = *(*int32)(unsafe.Add(a, uint32(b)+676))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+672))
		bt = *(*int32)(unsafe.Add(a, uint32(b)+668))
		P = K
		Q = bp
		d = bs
		c = bt
		e = br
		l = bq
		R = at
		goto s
	}
	Fn66(m, J, at)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	K = av
	goto an
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, T, i, k, r, e, s, U, V, t, u, W, X, l, v int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, n, ar, as, at, au, av, aw, w, x, ax, ay, y, z int64
	var az, aA, A, B, aB, aC, C, D, aD, aE, E, aF, aG, F, aH, aI int64
	var aJ, aK, G, H, aL, aM int64
	var aN, b, o, f, aO, aP, aQ, I, aR, aS, aT, J, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, K, L, N, a5, O, P, Q, a6, a7 int32
	var a8, a9, ba, bb, bc, bd int32
	var be, bf, j, p, R, q, S, bg, bh, g, h, bi, bj, bk float64
	c = 0
	aN = m.G0
	b = aN - 688
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	be = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = o + base.I32_trunc_sat_f64_u(be)
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aO) < 2 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aP) < 2 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(o+aQ)+8))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto l
	}
	p = base.F64_reinterpret_i64(d)
	k = 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = p
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS != 0 {
		goto n
	}
m:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	t = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	W = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = u
	Fn9224(m, b+672, b+448, b+432)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+672))
	l = *(*int64)(unsafe.Add(a, uint32(b)+680))
	v = l & 4294967295
	if v != 0 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9220(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	m.G0 = b + 688
	return
o:
	Fn10017(m, 42, 71856)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aw
	Fn9305(m, b+560, b+304, b+288)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if a1 != 0 {
		goto p
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto b
	}
p:
	w = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = x
	ax = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	Fn9303(m, b+672, b+272, b+256, 378559351)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a3 != 2 {
		goto b
	}
	bh = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bh) != 0 {
		goto b
	}
	y = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = z
	az = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	Fn8774(m, b+672, b+240, b+224)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	N = base.I32_trunc_sat_f64_s(g)
q:
	A = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	aB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	Fn8774(m, b+640, b+208, b+192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	Q = base.I32_trunc_sat_f64_s(h)
r:
	if Q|N == 0 {
		goto s
	}
	C = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = D
	aD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn9303(m, b+672, b+176, b+160, 1217607948)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if a7 != 2 {
		goto b
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		goto b
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aG
	F = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn9303(m, b+544, b+144, b+128, 344506837)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	Fn8764(m, b+672, b+112, b+96)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto b
	}
	Fn10017(m, 42, 71768)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 71696)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 25856)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if d&4398046511104 == 0 {
		goto u
	}
	I = b + 672
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	T = *(*int64)(unsafe.Add(a, uint32(b)+680))
	bf = *(*float64)(unsafe.Add(a, uint32(b)+672))
	j = bf
	i = T
v:
	if i == 0 {
		goto c
	}
	if i != 7 {
		p = j
		k = i
		goto e
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto c
	}
	p = j
	k = i
	goto e
u:
	j = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	i = int64(uint64(d)>>43) & 255
	goto v
n:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(o+aT)))
	if e == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = s
		goto d
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
		goto d
	}
	if e&4398046511104 != 0 {
		J = b + 672
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto d
a:
	return
f:
	if v != 6 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	ai = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	Fn9924(m, b+672, b+416, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+672))
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = q
	if 1 < uint64(n+-1) {
		goto w
	}
	S = float64(0)
	if base.F64_gt(q, S)|base.F64_lt(q, S) == 1 {
		goto h
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
w:
	if n == 0 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	aX = Fn10003(m, b+320)
	a = m.M
	if aX != 0 {
		goto h
	}
	goto k
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto g
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto x
	}
	K = 2147483647
y:
	if base.F64_ne(g, g) != 0 {
		goto z
	}
	L = K
A:
	N = L
	goto q
x:
	K = -2147483648
	goto y
z:
	L = 0
	goto A
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto B
	}
	O = 2147483647
C:
	if base.F64_ne(h, h) != 0 {
		goto D
	}
	P = O
E:
	Q = P
	goto r
B:
	O = -2147483648
	goto C
D:
	P = 0
	goto E
s:
	G = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9303(m, b+672, b+80, b+64, 1512546099)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bc != 0 {
		goto b
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.I32_trunc_sat_f64_u(bk) == 0 {
		goto o
	}
	goto b
	goto b
}
