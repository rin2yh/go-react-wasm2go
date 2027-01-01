package p68

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p67"
	"math"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, b, ah, ai, z, c, h, aj, i, s, ak, A, B, C, al, am int32
	var an, ao, ap, aq, ar, D, j, as, k, t, at, E, F, G, au, H int32
	var av, aw, ax, ay, az, I, aA, J, aB, l, K, L, u, n, aC, aD int32
	var aE, o, v, N, O, w, p, aF, aG, aH, f, g, P, aI, aJ, aK int32
	var aL, Q, aM, aN int32
	var e, aO, aP, aQ, aR, x, R, S, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var T, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, U, V, bb, bc int64
	var W, X, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, Y, d, Z int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, y, aa, q int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ab, ac, ad, bL, bM, bN int64
	var bO, bP, bQ, bR, r, bS, bT, bU, bV, ae int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, af float64
	ag = m.G0
	b = ag - 4928
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+720)) < 131073 {
		goto c
	}
	Fn1438(m, b+720)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aO == 7 {
		goto g
	}
	h = z
h:
	if h == 0 {
		i = z
		goto i
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aj
i:
	if i == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[2])))
	if int32(uint32(s)>>16) != i {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	A = c + ak
	B = s & 65535
	C = B << 3
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aP
	bX = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = bX
j:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	R = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = x
	S = x & 4294967295
	if S != 7 {
		goto k
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto b
	}
k:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	Fn905(m, b+2880, l1, b+528, b+512, b+496, b+480)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = T
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(l5))) = a0
	if T != 1 {
		goto l
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(bZ, float64(-1)) != 0 {
		goto b
	}
l:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a4
	Fn2482(m, b+672, b+464, b+448)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	Fn3828(m, b+688, b+432, 148224, 1424600)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l6))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	Fn3828(m, b+2880, b+416, 195920, 1424672)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bc
	Fn3828(m, b+2880, b+400, 148304, 1424744)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	Fn521(m, b+2880, b+384)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = be
	D = 0
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bf == 7 {
		goto m
	}
	j = D
n:
	if j == 0 {
		k = D
		goto o
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = as
o:
	if k == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[3])))
	if int32(uint32(t)>>16) != k {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	E = c + at
	F = t & 65535
	G = F << 3
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bg
	b1 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = b1
p:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bk
	H = c + l1
	b2 = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = b2
	if 33030144 <= uint32(b+2880) {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-(b+2880)) < 131073 {
		goto f
	}
	Fn1438(m, b+2880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bn
	Fn3828(m, b+2864, b+352, 145080, 1301912)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn3696(m, ay, 6)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	J = I + aA
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 198
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(I)
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Y
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	Z = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	br = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = by
	Fn508(m, b+2784, b+336, l1, b+320, b+304, b+288, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if S != 72 {
		goto q
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	u = l * 12
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(aC) <= uint32(n) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = n + L
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(n)>>4)))) = uint8(K)
	o = n
s:
	v = c + o
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	N = 72
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	w = l * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if uint32(aF) <= uint32(p) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = p + O
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(p)>>4)))) = uint8(N)
	f = p
u:
	g = c + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	Fn3790(m, f, P, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	y = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(o)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(f)
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1946(m, b+2880, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bI
v:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if aL == 7 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4607182418800017408
x:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = r
	bS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn2486(m, b+2880, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto y
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
z:
	m.G0 = b + 4928
	return
a:
	return
g:
	h = base.I32_trunc_sat_f64_u(bW)
	goto h
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	Fn1565(m, b+2880, b+544, 148200, 1424528)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
m:
	j = base.I32_trunc_sat_f64_u(b0)
	goto n
e:
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bi
	Fn1565(m, b+2880, b+368, 171672, 1424816)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto p
q:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bK
	Fn3828(m, b+2880, b+192, 229256, 1692440)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b3
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	Fn2480(m, b+2880, b+176, b+160, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	goto v
r:
	aE = Fn3718(m, L, K)
	a = m.M
	o = aE
	goto s
t:
	aH = Fn3718(m, O, N)
	a = m.M
	f = aH
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 2
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Q = base.I32_trunc_sat_f64_u(b4)
	if Q != 0 {
		goto A
	}
	af = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = af
	if Q == 0 {
		goto b
	}
	goto x
A:
	af = float64(1)
	goto B
y:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto z
}
func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aD, b, aE, aF, aG, aH, aI, aJ, D, aK, aL, aM, n, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, E, a1, s, F, G int32
	var a2, H, a3, t, I, J, a4, K, a5, u, L, N, a6, O, a7, v int32
	var P, Q, a8, R, a9, w, S, T, ba, bb int32
	var e, f, bc, bd, be, bf, j, bg, bh, o, U, bi, bj, V, bk, bl int64
	var W, X, Y, bm, bn, bo, bp, bq, h, br, bs, bt, bu, k, Z, aa int64
	var bv, bw, g, bx, by, bz, bA, bB, bC, bD, ab, ac, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ad, ae, af, x, ag, ah int64
	var ai, aj, p, q, ak, al, am, an, y, ao, ap, aq, ar, z, as, at int64
	var au, av, A, bS, bT, bU, bV, bW, bX, bY, bZ, aw int64
	var l, ax, B, b0, ay, az, b1, i, aA, C, r, aB, aC, c, b2, d float64
	aD = m.G0
	b = aD - 2768
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aE-(b+704)) < 131073 {
		goto j
	}
	Fn1438(m, b+704)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = Fn3696(m, aG, 6)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH + 211
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	bc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bf
	Fn66(m, b+2752, b+448, l1, b+432, b+416, b+400)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = l
	if 1 < uint64(j+-1) {
		goto z
	}
	ax = float64(0)
	if base.F64_gt(l, ax)|base.F64_lt(l, ax) != 1 {
		goto b
	}
	B = l
	o = j
k:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = B
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	n = aM + l1
	b0 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	U = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	bj = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	Fn2482(m, b+640, b+368, b+352)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(V+-1) {
		goto A
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+640))
	az = float64(0)
	if base.F64_gt(ay, az)|base.F64_lt(ay, az) != 1 {
		goto c
	}
d:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == 0 {
		goto B
	}
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
C:
	m.G0 = b + 2768
	return
a:
	return
b:
	B = float64(89192)
	o = 195
	goto k
z:
	if j == 0 {
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	aL = Fn3702(m, b+384)
	a = m.M
	if aL != 0 {
		B = l
		o = j
		goto k
	}
	goto b
c:
	b1 = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b1
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = W
	X = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = X
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bm = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	bo = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bo
	Fn2477(m, b+2752, b+320, b+304, b+288)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	Fn3828(m, b+2752, b+272, 84520, 1378592)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = i
	if 1 < uint64(h+-1) {
		goto D
	}
	aA = float64(0)
	if base.F64_gt(i, aA)|base.F64_lt(i, aA) == 1 {
		r = i
		Z = h
		goto E
	}
l:
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	Fn3828(m, b+2752, b+240, 368, 1378664)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = C
	if 1 < uint64(k+-1) {
		goto F
	}
	r = C
	Z = k
E:
	aB = float64(0)
	if base.F64_gt(r, aB)|base.F64_lt(r, aB) != 1 {
		goto e
	}
	c = r
	g = Z
m:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l5))) = c
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	Fn3828(m, b+2752, b+208, 86328, 1378736)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if bz != 1 {
		goto n
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.F64_ne(b2, float64(3)) != 0 {
		goto n
	}
	bA = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	Fn3828(m, b+608, b+192, 84560, 1378808)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	Fn3828(m, b+592, b+176, 84576, 1378880)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = 4685581171273236480
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn2518(m, b+2752, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto d
A:
	if V == 0 {
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	aO = Fn3702(m, b+336)
	a = m.M
	if aO != 0 {
		goto d
	}
	goto c
e:
	c = float64(89192)
	g = 195
	goto m
o:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	aT = Fn3702(m, b+224)
	a = m.M
	if aT != 0 {
		c = aC
		g = aa
		goto m
	}
	goto e
F:
	if k == 0 {
		goto e
	}
	aC = C
	aa = k
	goto o
D:
	if h == 0 {
		goto l
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	aR = Fn3702(m, b+256)
	a = m.M
	if aR == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = i
	aC = i
	aa = h
	goto o
n:
	bO = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	Fn3828(m, b+608, b+64, 84560, 1378952)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	Fn3828(m, b+592, b+48, 84576, 1379024)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = -536561674169944
	ae = g + -1
	if 3 < uint64(ae) {
		goto p
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto G
	}
	af = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(af) {
		goto H
	}
	x = af
I:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	p = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	d = *(*float64)(unsafe.Add(a, uint32(b)+688))
	q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	ak = q + -1
	if 3 < uint64(ak) {
		goto g
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto J
	}
	al = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(al) {
		goto K
	}
	am = al
L:
	y = am
q:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	ao = g + -1
	if 3 < uint64(ao) {
		goto h
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto M
	}
	ap = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ap) {
		goto N
	}
	aq = ap
O:
	z = aq
r:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	as = q + -1
	if 3 < uint64(as) {
		goto i
	}
	switch base.I32_wrap_i64(as) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto P
	}
	at = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(at) {
		goto Q
	}
	au = at
R:
	A = au
s:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = A
	bS = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	Fn2524(m, b+2752, b+32, b+16, b, 6, b+464)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
p:
	aj = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	p = aj
	goto f
G:
	if base.F64_ge(c, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto t
	}
	ag = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2216615441596416
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ag
	p = ag
	goto f
H:
	x = 9221120237041090560
	goto I
t:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	G = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
S:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_extend_i32_u(G) | -2212217395085312
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	J = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
T:
	p = base.I64_extend_i32_u(J) | -2212217395085312
	goto f
u:
	a0 = 0
	E = Fn3696(m, a0, 4)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	s = E + a1
	ah = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(c, float64(0))
	if uint64(ah) < 4294967296 {
		goto U
	}
	F = 2
V:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	G = E
	goto S
U:
	F = 1
	goto V
v:
	a2 = 0
	H = Fn3696(m, a2, 4)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	t = H + a3
	ai = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(t))) = base.F64_lt(c, float64(0))
	if uint64(ai) < 4294967296 {
		goto W
	}
	I = 2
X:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	J = H
	goto T
W:
	I = 1
	goto X
g:
	y = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto q
J:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto g
	}
Y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	N = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
Z:
	y = base.I64_extend_i32_u(N) | -2212217395085312
	goto q
K:
	am = 9221120237041090560
	goto L
w:
	a4 = 0
	K = Fn3696(m, a4, 4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = K + a5
	an = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(u))) = base.F64_lt(d, float64(0))
	if uint64(an) < 4294967296 {
		goto aa
	}
	L = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = L
	N = K
	goto Z
aa:
	L = 1
	goto ab
h:
	z = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto r
M:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto h
	}
ac:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	Q = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
ad:
	z = base.I64_extend_i32_u(Q) | -2212217395085312
	goto r
N:
	aq = 9221120237041090560
	goto O
x:
	a6 = 0
	O = Fn3696(m, a6, 4)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	v = O + a7
	ar = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(v))) = base.F64_lt(c, float64(0))
	if uint64(ar) < 4294967296 {
		goto ae
	}
	P = 2
af:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P
	Q = O
	goto ad
ae:
	P = 1
	goto af
i:
	A = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto s
P:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto i
	}
ag:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	T = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
ah:
	A = base.I64_extend_i32_u(T) | -2212217395085312
	goto s
Q:
	au = 9221120237041090560
	goto R
y:
	a8 = 0
	R = Fn3696(m, a8, 4)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	w = R + a9
	av = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(w))) = base.F64_lt(d, float64(0))
	if uint64(av) < 4294967296 {
		goto ai
	}
	S = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	T = R
	goto ah
ai:
	S = 1
	goto aj
B:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto C
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, g, d, aj, ak, al, i, t, o, am, u, j, h int32
	var an, ao, k, v, ap, aq, ar, as, at, au, av, w, x, y, p, l int32
	var aw, ax, ay, f, n, z, az, aA, aB, aC, aD, aE int32
	var c, A, aF, aG, aH, B, aI, aJ, C, aK, aL, aM, aN, aO, q, r int64
	var D, aP, aQ, E, aR, aS, F, aT, aU, aV, aW, G, H, I, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, J, K, L, N, a6, a7, a8, a9, ba int64
	var bb, e, O, P, bc, bd, be, bf, bg, bh, bi, Q, R, S, bj, bk int64
	var bl, bm, bn, bo, T, U, bp, bq, V, br, bs, bt, W, X, bu, bv int64
	var Y int64
	var bw, Z, aa, bx, s, ab, by, ac, ad, bz, bA, ae, af, bB, bC, bD float64
	var bE, bF, bG float64
	ag = m.G0
	b = ag - 3024
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ah-(b+960)) < 131073 {
		goto e
	}
	Fn1438(m, b+960)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	c = 0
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	aF = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	Fn2494(m, b+800, b+624, b+608)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(B+-1) {
		goto k
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto b
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aE == 0 {
		goto l
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
m:
	m.G0 = b + 3024
	return
a:
	return
b:
	bx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bx
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	aK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aM
	Fn2503(m, b+3008, b+576, b+560)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	t = g + i
	o = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	s = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto n
	}
	ab = float64(0)
	if base.F64_gt(s, ab)|base.F64_lt(s, ab) == 1 {
		j = i
		goto f
	}
	k = i
d:
	v = g + k
	E = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bA = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bA
	if E != 6 {
		goto o
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aS
	Fn1938(m, b+704, b+320)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(F+-1) {
		goto p
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+704))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto g
	}
h:
	be = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = be
	bE = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bE
	w = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	x = 72
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	p = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(aw) <= uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = l + y
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(l)>>4)))) = uint8(x)
	f = l
r:
	n = g + f
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f + 16
	z = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bg
	Fn3790(m, f, z, b+192)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bi
	Fn3790(m, f, 1, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(f)
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	bj = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	Fn1787(m, b+3008, b+160, b+144, b+128)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
i:
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bF
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aA != 32 {
		goto s
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	T = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn1910(m, b+3008, b+32, b+16, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
k:
	if B == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	ak = Fn3702(m, b+592)
	a = m.M
	if ak != 0 {
		goto c
	}
	goto b
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	O = 4685128997116313600
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	Fn1520(m, b+784, b+496, b+480, b+464, b+448)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bd
	Fn3714(m, b+432)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	h = g + j
	q = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	if q != 7 {
		goto t
	}
	by = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto j
	}
t:
	ac = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))))
	if r != 7 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto j
	}
u:
	ad = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ac
	bz = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bz
	D = 37
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	aP = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	Fn251(m, b+3008, j, b+528, b+512)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ao
	goto d
n:
	if o&255 == 0 {
		k = i
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	am = Fn3702(m, b+544)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if am == 0 {
		k = u
		goto d
	}
	j = u
	goto f
o:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a5
	Fn3828(m, b+3008, b+416, 86128, 1684880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bC
	J = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	bD = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = J
	K = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = L
	N = 7
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = J
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	Fn3655(m, b+3008, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto i
g:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aW
	Fn3828(m, b+896, b+288, 86128, 1279520)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bB
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	H = 7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	aX = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a3
	Fn3655(m, b+3008, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
p:
	if F == 0 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	ap = Fn3702(m, b+304)
	a = m.M
	if ap == 0 {
		goto h
	}
	goto g
q:
	ay = Fn3718(m, y, x)
	a = m.M
	f = ay
	goto r
s:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn3828(m, b+3008, b+112, 47120, 1684952)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bG
	V = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	br = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Fn2480(m, b+3008, b+96, b+80, b+64, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
l:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto m
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var ac, b, ad, ae, g, u, v, p, j, af, ag, ah, ai, f, aj, w int32
	var ak, x, al, h, am, an, ao, ap, y, z, q, k, aq, ar, as, at int32
	var i, au, A, l, B, C, av, D, aw, E, F, c, ax, ay, G, az int32
	var aA, H, I, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var d, aZ, a0, J, a1, a2, a3, a4, K, a5, a6, a7, a8, a9, ba, bb int64
	var r, L, bc, bd, be, bf, s, N, bg, bh, bi, n, O, P, bj, bk int64
	var Q, R, bl, bm, o, bn, bo, bp, bq, br, bs, bt, bu, t, S, T int64
	var bv, bw, bx, by, U, V, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, W, e, X, Y, b1, b2 int64
	var Z, aa, b3, ab, b4, b5, b6, b7, b8, b9, ca float64
	ac = m.G0
	b = ac - 2864
	m.G0 = b
	if 33030144 <= uint32(b+800) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ad-(b+800)) < 131073 {
		goto c
	}
	Fn1438(m, b+800)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	d = 0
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
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	p = u * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	af = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(af) <= uint32(j) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = j + v
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = 37
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(j)>>4)))) = uint8(ah)
	f = j
g:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj+f))) = l1
	w = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	x = ak + f + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(w)
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al+f)+4)) = 1
	h = g + f
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a0
	Fn297(m, b+2848, am, b+512)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(J+-1) {
		goto h
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	aa = float64(0)
	if base.F64_gt(Z, aa)|base.F64_lt(Z, aa) != 1 {
		goto b
	}
i:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	X = 4685749946308100096
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	Fn1520(m, b+688, b+480, b+464, b+448, b+432)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	Fn3714(m, b+416)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	ai = Fn3718(m, v, 37)
	a = m.M
	f = ai
	goto g
b:
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	Fn3828(m, b+784, b+400, 100320, 1397744)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = K
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a5
	if base.I32_wrap_i64(K) != 7 {
		goto j
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto d
	}
j:
	a6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a9
	y = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	q = y * 12
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if uint32(aq) <= uint32(k) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = k + z
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = 72
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(k)>>4)))) = uint8(as)
	i = k
l:
	au = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	B = i + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	base.MemoryFill(m, A+B, int32(0), int32(32))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g+i))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 72
	ab = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = ab
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	D = Fn3696(m, C, 6)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	E = D + aw
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 605
	F = 9
	Fn1522(m, b+736, F)
	a = m.M
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	c = g + base.I32_trunc_sat_f64_u(b4)
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = b5
	ba = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ba)
	bb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bb)
	ax = 519
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1208420291
	ay = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(ay)
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = b6
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 4680835953965662208
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = base.F64_convert_i32_u(D)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if G != 0 {
		goto m
	}
	az = Fn3796(m, 189528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(az)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = L
	bc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	Fn2031(m, b+592, b+384, 1072376, b+368)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
n:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	s = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bf
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto o
	}
	Fn3745(m, f)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(H)
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 37
	I = g + H
	b8 = *(*float64)(unsafe.Add(a, uint32(I)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = b8
	N = int64(*(*uint8)(unsafe.Add(a, uint32(I)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	bg = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	Fn3828(m, b+2848, b+352, 85752, 1397960)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if aC != 7 {
		goto p
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.I32_trunc_sat_f64_u(b9) == 0 {
		goto q
	}
p:
	bh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bi
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	P = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	bj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	Fn2475(m, b+592, b+336, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
r:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	bn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	br = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bs
	Fn2475(m, b+592, b+256, b+240, b+224)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn3828(m, b+592, b+208, 88760, 1398032)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = S
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l6))) = S
	T = t & 4294967295
	if T != 7 {
		goto e
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(ca) != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if aH == 0 {
		goto s
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = by
	Fn1570(m, b+592, b+80, 88760, b+64, 1398104, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = V
	bz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1570(m, b+592, b+48, 5336, b+32, 1072520, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	Fn1189(m, b+592, aK, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto t
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
u:
	m.G0 = b + 2864
	return
h:
	if J == 0 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	ao = Fn3702(m, b+496)
	a = m.M
	if ao != 0 {
		goto i
	}
	goto b
v:
	Fn3716(m, 42, 85048)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3716(m, 42, 85048)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3716(m, 42, 85048)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn3716(m, 42, 85048)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	at = Fn3718(m, z, 72)
	a = m.M
	i = at
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(G)
	goto n
q:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	Fn1570(m, b+592, b+288, 189512, b+272, 1072448, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto r
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bI
	Fn3828(m, b+592, b+192, 5336, 1401128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bK
	aN = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aN == 0 {
		goto x
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	Fn1570(m, b+592, b+176, 5336, b+160, 1401200, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bQ
	if T == 0 {
		goto w
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bU
	Fn1570(m, b+720, b+144, 5336, b+128, 1401272, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if aQ == 0 {
		goto v
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	Fn1570(m, b+704, b+112, 88760, b+96, 1401344, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
t:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto u
}
func Fn548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, b, ai, aj, ak, o, c, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK int32
	var B, aL, aM, C, D, aN, aO, E, F, aP, aQ, G, H, aR, aS, I int64
	var J, aT, aU, K, L, aV, aW, N, O, aX, aY, P, Q, aZ, a0, R int64
	var a1, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, e, bi, bj, bk, bl, bm, bn, f, bo, bp, bq, br, j, S int64
	var T, bs, bt, s, bu, bv, k, U, V, bw, bx, t, by, bz, l, W int64
	var X, bA, bB, u int64
	var n, g, Y, bC, h, Z, i, aa, v, p, ab, ac, w, x, q, ad float64
	var ae, y, z, r, af, ag, A float64
	_, _ = al, am
	ah = m.G0
	b = ah - 2720
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ai-(b+656)) < 131073 {
		goto l
	}
	Fn1438(m, b+656)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	aL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	Fn3828(m, b+640, b+496, 86328, 1172240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+640))
	C = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if C != 1 {
		goto u
	}
	if base.F64_eq(n, float64(26)) != 0 {
		goto c
	}
	if base.F64_eq(n, float64(27)) != 0 {
		goto c
	}
	if base.F64_eq(n, float64(5)) != 0 {
		goto c
	}
	if base.F64_ne(n, float64(16)) != 0 {
		goto d
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4684224648802467840
b:
	m.G0 = b + 2720
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	goto b
f:
	A = float64(0)
	u = 7
	goto e
m:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	aK = Fn3702(m, b+256)
	a = m.M
	if aK != 0 {
		A = ag
		u = X
		goto e
	}
	goto f
w:
	if l == 0 {
		goto f
	}
	ag = z
	X = l
	goto m
n:
	af = float64(0)
	if base.F64_gt(r, af)|base.F64_lt(r, af) != 1 {
		goto f
	}
	A = r
	u = W
	goto e
g:
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bz
	Fn3828(m, b+2704, b+272, 368, 1172528)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	l = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = z
	if 1 < uint64(l+-1) {
		goto w
	}
	r = z
	W = l
	goto n
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	goto b
i:
	y = float64(0)
	t = 7
	goto h
o:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	aI = Fn3702(m, b+128)
	a = m.M
	if aI != 0 {
		y = ae
		t = V
		goto h
	}
	goto i
x:
	if k == 0 {
		goto i
	}
	ae = x
	V = k
	goto o
p:
	ad = float64(0)
	if base.F64_gt(q, ad)|base.F64_lt(q, ad) != 1 {
		goto i
	}
	y = q
	t = U
	goto h
j:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	Fn3828(m, b+2704, b+144, 368, 1172816)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	k = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = x
	if 1 < uint64(k+-1) {
		goto x
	}
	q = x
	U = k
	goto p
y:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	Fn3828(m, b+624, b+80, 86568, 1172888)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	Fn3828(m, b+2704, b+64, 84520, 1172960)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = i
	if 1 < uint64(f+-1) {
		goto z
	}
	aa = float64(0)
	if base.F64_gt(i, aa)|base.F64_lt(i, aa) == 1 {
		p = i
		S = f
		goto A
	}
q:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	Fn3828(m, b+2704, b+32, 368, 1173032)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	j = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = v
	if 1 < uint64(j+-1) {
		goto B
	}
	p = v
	S = j
A:
	ab = float64(0)
	if base.F64_gt(p, ab)|base.F64_lt(p, ab) != 1 {
		goto k
	}
	w = p
	s = S
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	goto b
C:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn3828(m, b+624, b+208, 86568, 1172600)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	Fn3828(m, b+2704, b+192, 86520, 1172672)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bf
	*(*float64)(unsafe.Add(a, uint32(l1))) = bC
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	Fn3828(m, b+2704, b+176, 84520, 1172744)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = h
	if 1 < uint64(e+-1) {
		goto D
	}
	Z = float64(0)
	if base.F64_gt(h, Z)|base.F64_lt(h, Z) == 1 {
		q = h
		U = e
		goto p
	}
	goto j
s:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a6
	Fn3828(m, b+624, b+320, 86568, 1172384)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	Fn3828(m, b+2704, b+304, 84520, 1172456)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	if 1 < uint64(d+-1) {
		goto E
	}
	Y = float64(0)
	if base.F64_gt(g, Y)|base.F64_lt(g, Y) == 1 {
		r = g
		W = d
		goto n
	}
	goto g
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680664979907543040
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680663880395915264
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680666079419170816
	goto b
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	Fn3828(m, b+624, b, 86568, 1172312)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto b
d:
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	aN = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aO
	E = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	an = Fn3826(m, b+480, b+464)
	a = m.M
	if an != 0 {
		goto H
	}
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	G = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = F
	ao = Fn3826(m, b+448, b+432)
	a = m.M
	if ao != 0 {
		goto G
	}
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	aR = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	I = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	ap = Fn3826(m, b+416, b+400)
	a = m.M
	if ap != 0 {
		goto F
	}
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aT = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = J
	aq = Fn3826(m, b+384, b+368)
	a = m.M
	if aq != 0 {
		goto s
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	aV = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aW
	N = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	ar = Fn3826(m, b+352, b+336)
	a = m.M
	if ar != 0 {
		goto s
	}
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	aX = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aY
	P = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	as = Fn3826(m, b+240, b+224)
	a = m.M
	if as != 0 {
		goto C
	}
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a0
	R = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	at = Fn3826(m, b+112, b+96)
	a = m.M
	if at != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
u:
	o = base.I32_trunc_sat_f64_u(n)
	c = base.I32_wrap_i64(C)
	al = base.B2i32(c != 1)
	if c != 1 {
		goto I
	}
	if o == 26 {
		goto c
	}
I:
	if c != 1 {
		goto J
	}
	if o == 27 {
		goto c
	}
J:
	am = base.B2i32(c != 1)
	if c != 1 {
		goto K
	}
	if o == 5 {
		goto c
	}
K:
	if c != 1 {
		goto d
	}
	if o == 16 {
		goto v
	}
	goto d
E:
	if d == 0 {
		goto g
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ba
	ax = Fn3702(m, b+288)
	a = m.M
	if ax == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = g
	ag = g
	X = d
	goto m
D:
	if e == 0 {
		goto j
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bj
	aB = Fn3702(m, b+160)
	a = m.M
	if aB == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = h
	ae = h
	V = e
	goto o
k:
	w = float64(0)
	s = 7
	goto r
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	aG = Fn3702(m, b+16)
	a = m.M
	if aG != 0 {
		w = ac
		s = T
		goto r
	}
	goto k
B:
	if j == 0 {
		goto k
	}
	ac = v
	T = j
	goto t
z:
	if f == 0 {
		goto q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	aE = Fn3702(m, b+48)
	a = m.M
	if aE == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = i
	ac = i
	T = f
	goto t
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, at, au, av, aw, ax, e, d, x, y, z int32
	var q, i, ay, az, aA, aB, f, aC, A, j, B, aD, aE, k, r, C int32
	var aF, aG, aH, aI, aJ, aK, aL, D, E, F, s, l, aM, aN, aO, g int32
	var n, G, aP, aQ, aR, aS, H, I, J, t, o, aT, aU, aV, h, p int32
	var K, L, aW, aX, aY int32
	var c, u, aZ, a0, N, a1, O, a2, a3, a4, a5, a6, a7, a8, a9, ba int64
	var bb, bc, bd, be, bf, bg, bh, bi, bj, P, bk, bl, bm, bn, bo, bp int64
	var v, w, Q, R, bq, br, bs, bt, bu, bv, bw, bx, S, T, U, V int64
	var by, bz, bA, bB, bC, bD, bE, bF, W, X, Y, bG, bH, bI, bJ, bK int64
	var Z, aa, ab, ac, bL, bM, bN, bO, bP, bQ, ad, bR, bS, bT, ae, af int64
	var bU, bV, bW, bX, bY, bZ, ag int64
	var b0, b1, ah, b2, ai, aj, ak, al, am, an float64
	ao = m.G0
	b = ao - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ap-(b+832)) < 131073 {
		goto c
	}
	Fn1438(m, b+832)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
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
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u == c {
		goto b
	}
	if u != 7 {
		goto i
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(b0) == 0 {
		goto b
	}
i:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	Fn3828(m, b+656, b+544, 146200, 1486376)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = b1
	N = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = N
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a1
	Fn3828(m, b+656, b+528, 88000, 1486448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = O
	ah = *(*float64)(unsafe.Add(a, uint32(b)+656))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = ah
	if base.I32_wrap_i64(O) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto d
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a5
	Fn3828(m, b+768, b+512, 158616, 1486520)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	Fn561(m, b+752, l1, b+496, b+480)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	Fn571(m, b+736, l1, b+464)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aw == 0 {
		goto j
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	Fn1570(m, b+720, b+448, 88000, b+432, 1486592, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bh
d:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	if x != 7 {
		k = x
		goto e
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if base.I32_trunc_sat_f64_u(b2) == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	ai = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ai
	r = 7
	al = ai
l:
	C = base.I32_trunc_sat_f64_u(al)
	if r&255 != 7 {
		goto m
	}
	if C == 0 {
		goto f
	}
m:
	if base.I32_wrap_i64(u) != 6 {
		goto n
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	Fn1938(m, b+640, b+336)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if 1 < uint64(P+-1) {
		goto o
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+640))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) == 1 {
		goto g
	}
h:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[8]))))
	s = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if uint32(aM) <= uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = l + F
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(l)>>4)))) = uint8(E)
	g = l
q:
	n = e + g
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	bE = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	Fn3790(m, g, G, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(g)
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	bI = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	Fn1787(m, b+752, b+208, b+192, b+176)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
r:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
s:
	if r&255 != 72 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+C)+12))
	if aQ == 0 {
		goto u
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	Fn3828(m, b+704, b+96, 88560, 1486736)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	bL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	Fn2475(m, b+736, b+80, b+64, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2880
	return
a:
	return
f:
	Fn3716(m, 42, 87936)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn3716(m, 42, 85048)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = base.I64_extend_i32_u(k) & 255
	if k&255 == 0 {
		goto f
	}
	r = k
	al = ak
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	y = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	q = y * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if uint32(ay) <= uint32(i) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = i + z
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = 72
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(i)>>4)))) = uint8(aA)
	f = i
w:
	aC = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	j = A + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	B = f + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, A+B, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+f))) = 0
	aj = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = aj
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 72
	aD = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = uint8(aD)
	Fn3745(m, l1)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	k = aE
	goto e
v:
	aB = Fn3718(m, z, 72)
	a = m.M
	f = aB
	goto w
n:
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bx
	Fn3828(m, b+688, b+416, 86128, 1695104)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	U = 7
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = S
	by = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn2480(m, b+656, b+400, b+384, b+368, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bD
	goto s
g:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bp
	Fn3828(m, b+656, b+304, 86128, 1486664)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Q
	R = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	bs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	Fn2480(m, b+752, b+288, b+272, b+256, b+240)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto r
o:
	if P == 0 {
		goto h
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	aF = Fn3702(m, b+320)
	a = m.M
	if aF == 0 {
		goto h
	}
	goto g
p:
	aO = Fn3718(m, F, E)
	a = m.M
	g = aO
	goto q
t:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn3828(m, b+672, b+160, 88560, 1695176)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	Fn2475(m, b+656, b+144, b+128, b+112)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
u:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	I = 72
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[8]))))
	t = H * 12
	o = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	aT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if uint32(aT) <= uint32(o) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = o + J
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(o)>>4)))) = uint8(I)
	h = o
y:
	p = e + h
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	K = 16
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h + K
	L = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	Fn3790(m, h, L, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(h)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bR = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	Fn1785(m, b+736, b+K, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
x:
	aV = Fn3718(m, J, I)
	a = m.M
	h = aV
	goto y
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, c, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, h, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	var d, i, as, at, j, au, av, k, l, n, aw, ax, ay, az, o, aA int64
	var aB, aC, aD, aE, aF, p, aG, e, q, aH, aI, aJ, aK, aL, aM, r int64
	var s, aN, aO, aP, aQ, aR, aS, t, u, aT, aU, v, w, x, y, z int64
	var f, aV, aW, aX, A, B, aY, aZ, a0, a1, a2, a3, C, a4, a5, a6 int64
	var a7, a8, D, a9, E, ba, F, G, H, bb, bc, I, bd, be, bf, bg int64
	var bh, bi, J int64
	var bj, g, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, K, bv, bw float64
	L = m.G0
	b = L - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(N-(b+672)) < 131073 {
		goto c
	}
	Fn1438(m, b+672)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	c = P + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bj = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	as = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	Fn3828(m, b+512, b+432, 92240, 1110320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = base.F64_convert_i32_u(l1)
	at = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if at != 1 {
		goto f
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto g
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = g
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bl = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	au = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = au
	Fn3828(m, b+608, b+416, 92240, 1110392)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if av != 1 {
		goto b
	}
	bm = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.F64_ne(bm, float64(-1)) != 0 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = g
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k
	bn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bn
	if k == 0 {
		goto h
	}
	l = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	aw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	Fn1570(m, b+512, b+400, 92240, b+384, 1110464, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = az
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	bo = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bo
	if o == 0 {
		goto i
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aD
	Fn1570(m, b+512, b+368, 92256, b+352, 1110536, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aF
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	bp = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	aG = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aG
	Fn3828(m, b+512, b+336, 92304, 1110608)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto j
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bq) == 0 {
		goto d
	}
j:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aK
	Fn3828(m, b+624, b+320, 92344, 1110680)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	Fn3828(m, b+512, b+304, 92360, 1110752)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	aN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	Fn2486(m, b+576, b+288, b+272)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if Y == 0 {
		goto k
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	Fn1570(m, b+512, b+256, 92336, b+240, 1110824, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if t == 0 {
		goto l
	}
	if t != 7 {
		goto e
	}
	br = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(br) != 0 {
		goto e
	}
l:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = u
m:
	x = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	y = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = g
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	aV = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	Fn2475(m, b+512, b+208, b+192, b+176)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	Fn3828(m, b+640, b+160, 3152, 1110968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if ad == 0 {
		goto n
	}
	A = 4680832655430778880
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = A
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	aY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Fn1570(m, b+512, b+144, 88696, b+128, 1111040, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a3
	Fn3828(m, b+512, b+112, 3152, 1111112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = C
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	if base.I32_wrap_i64(C) == 0 {
		goto o
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	Fn1570(m, b+512, b+96, 3152, b+80, 1111184, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = g
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	bt = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	Fn3828(m, b+512, b+64, 88696, 1111256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	if base.I32_wrap_i64(E) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 2
	bu = *(*float64)(unsafe.Add(a, uint32(b)+608))
	h = base.I32_trunc_sat_f64_u(bu)
	if h != 0 {
		goto p
	}
	K = float64(1)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = K
	if h != 0 {
		goto b
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = F
	bv = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = bv
	if F == 0 {
		goto r
	}
	G = 4680832655430778880
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = H
	bb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1570(m, b+512, b+48, 88696, b+32, 1111328, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I
	bw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = bw
	if I == 0 {
		goto s
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn1570(m, b+512, b+16, 3152, b, 1111400, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto t
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
u:
	m.G0 = b + 2720
	return
a:
	return
s:
	Fn3716(m, 42, 85048)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn3716(m, 42, 85048)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3716(m, 42, 85048)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3716(m, 42, 85048)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3716(m, 42, 85048)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3716(m, 42, 85048)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3716(m, 42, 85048)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aU
	Fn3828(m, b+512, b+224, 6328, 1110896)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	goto m
p:
	K = float64(0)
	goto q
t:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto u
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, b, au, av, i, x, y, p, k, aw, ax, ay, az, e, aA, z int32
	var aB, A, aC, l, aD, B, q, aE, aF, aG, aH, aI, aJ, C, D, aK int32
	var aL, E, F, G, H, I, f, J, r, aM, aN, aO, K, aP, aQ, aR int32
	var aS, aT, aU, aV, L, N, aW, aX, O, aY, P, aZ, a0, Q, a1, R int32
	var S, T, U, V, a2 int32
	var d, a3, a4, a5, a6, a7, a8, a9, ba, s, bb, bc, W, X, bd, be int64
	var bf, bg, Y, n, bh, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, Z, aa, bF int64
	var ab, bG, bH, bI, o, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, ac, bW, bX, bY, bZ, b0, ad, b1, b2, b3, b4, b5, b6, ae int64
	var b7, b8, af, ag int64
	var t, ah, b9, ca, ai, cb, cc, c, aj, u, ak, cd, ce, al, am, an float64
	var cf, j, h, ao, v, ap, aq, w, ar, as float64
	at = m.G0
	b = at - 2576
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+512)) < 131073 {
		goto f
	}
	Fn1438(m, b+512)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	p = x * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(aw) <= uint32(k) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = k + y
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(k)>>4)))) = uint8(ay)
	e = k
o:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA+e))) = l1
	z = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aB + e + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(z)
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC+e)+4)) = 1
	l = i + e
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	B = i + aD
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1120)))
	t = *(*float64)(unsafe.Add(a, uint32(B)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto p
	}
	ah = float64(0)
	if base.F64_gt(t, ah)|base.F64_lt(t, ah) == 1 {
		goto g
	}
b:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 2576
	return
a:
	return
n:
	az = Fn3718(m, y, 37)
	a = m.M
	e = az
	goto o
g:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a6
	Fn3828(m, b+480, b+368, 159216, 1519640)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ba
	Fn3828(m, b+2560, b+352, 171368, 1519712)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bb
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = b9
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto q
	}
	Fn3745(m, e)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = ca
	W = bc
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = X
	if W != X {
		goto s
	}
	if base.F64_gt(ai, float64(0)) == 0 {
		goto b
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 37
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(C)
	D = i + C
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(D)+1088)))
	cb = *(*float64)(unsafe.Add(a, uint32(D)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cb
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	bh = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	Fn2475(m, b+432, b+304, b+288, b+272)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if bk == 1 {
		E = b + 432
		goto u
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	Fn1534(m, b+2560, b+256)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	E = b + 2560
u:
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = 1
	cc = *(*float64)(unsafe.Add(a, uint32(E)))
	c = base.F64_sub(float64(31), cc)
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = c
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
w:
	H = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if H != 72 {
		goto x
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	f = base.I32_trunc_sat_f64_u(c)
y:
	if 2147483646 < uint32(f) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto i
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+496))
	J = base.I32_trunc_sat_f64_u(cd)
	r = i + J
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aN) <= uint32(f) {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(i+aO+f<<3)))
	if g == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aa
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bF
	if base.I32_wrap_i64(aa) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(J)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	bG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn2168(m, b+448, b+144, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
A:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bI
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bJ
	switch base.I32_wrap_i64(o) + -11 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn3828(m, b+2560, b+96, 90144, 1519784)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bV
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ac
	bW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if bW != ac {
		goto D
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	al = float64(0)
	L = base.F64_gt(ce, al)
	if L != 0 {
		goto E
	}
	am = al
F:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = am
	if L != 0 {
		goto k
	}
l:
	Q = int32(1) << (uint(G) % 32)
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ae
	if ae == 1 {
		R = b + 480
		goto G
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	Fn1534(m, b+2560, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	R = b + 2560
G:
	j = base.F64_convert_i32_s(Q)
	h = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
I:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) != 0 {
		V = Q
		goto J
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		U = 0
		goto K
	}
	aq = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), aq)), j)
	if base.F64_lt(w, float64(0)) != 0 {
		goto L
	}
	ar = w
M:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
K:
	V = U
J:
	af = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = af
	as = base.F64_convert_i32_s(T & (V ^ -1))
	*(*float64)(unsafe.Add(a, uint32(l3))) = as
	ai = as
	W = af
	goto r
p:
	if q&255 == 0 {
		goto b
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	aE = Fn3702(m, b+384)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto g
N:
	Fn3716(m, 42, 87936)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bg
	aI = Fn3822(m, b+336, b+320)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != -1 {
		goto b
	}
	goto t
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		F = 0
		goto O
	}
	aj = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aj)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto P
	}
	ak = u
Q:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ak))
O:
	G = F
	goto w
P:
	ak = base.F64_add(u, aj)
	goto Q
c:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Z
	goto d
x:
	if H&-129 != 67 {
		goto R
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	Fn1690(m, b+2560, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	goto e
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto S
	}
	I = 0
T:
	f = I
	goto y
S:
	I = -1
	goto T
i:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bq
	Fn2482(m, b+2560, b+176, b+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bs
	goto e
z:
	if g&4398046511104 != 0 {
		K = b + 2560
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
R:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	Fn2482(m, b+2560, b+240, b+224)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bE
	goto e
B:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	Fn2216(m, b+2560, b+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bR
	goto j
C:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	Fn2140(m, b+2560, b+112)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bN
	goto j
m:
	goto N
k:
	if o == 0 {
		goto m
	}
	if o != 7 {
		goto U
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(cf) == 0 {
		goto m
	}
U:
	aX = 0
	O = Fn3696(m, aX, 6)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	P = O + aY
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 263
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(O)
	ad = 6
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b3
	Fn2502(m, b+2560, b+48, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b5
	Fn2499(m, b+2560, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto l
D:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	N = Fn3822(m, b+80, b+64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 2
	if N == -1 {
		goto V
	}
	an = float64(0)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = an
	if N != -1 {
		goto l
	}
	goto k
E:
	am = float64(1)
	goto F
V:
	an = float64(1)
	goto W
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		S = 0
		goto X
	}
	ao = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ao)), h)
	if base.F64_lt(v, float64(0)) != 0 {
		goto Y
	}
	ap = v
Z:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ap))
X:
	T = S
	goto I
Y:
	ap = base.F64_add(v, ao)
	goto Z
L:
	ar = base.F64_add(w, aq)
	goto M
}
func Fn809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, N, O, P, d, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, i, ak, al, am, an int32
	var c, e, j, ao, ap, f, aq, ar, as, at, au, av, k, l, aw, ax int64
	var n, o, ay, az, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, aJ, aK int64
	var aL, aM, aN, aO, aP, aQ, aR, p, q, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, r, a2, a3, a4, a5, a6, s, t, a7, a8, a9, ba, bb int64
	var bc, u, bd, be, bf, bg, h, v, bh, bi, bj, bk, bl, bm, w, bn int64
	var bo, x, bp, y, z, A, B, bq, br, bs, bt, bu, bv, bw, bx, C int64
	var D, E, by, F, G, H, bz, I, J, bA float64
	_ = O
	K = m.G0
	b = K - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(L-(b+768)) < 131073 {
		goto e
	}
	Fn1438(m, b+768)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = base.B2i32(e&4294967167 != 67)
	if e&4294967167 != 67 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(j+-1) {
		goto k
	}
	D = *(*float64)(unsafe.Add(a, uint32(l4)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
c:
	a0 = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	Fn3828(m, b+704, b+240, 84560, 1120256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bz
	r = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a2
	Fn3828(m, b+736, b+224, 84576, 1120328)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	Fn807(m, b+704, b+208)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = 4681320838593511424
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	Fn2480(m, b+592, b+192, b+176, b+160, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e&4294967167 != 67 {
		goto l
	}
b:
	u = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(u+-1) {
		goto m
	}
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
n:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	i = aj + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	bA = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	bp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	Fn3828(m, b+592, b+80, 94536, 1120472)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn3828(m, b+592, b+64, 94408, 1120544)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = B
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	Fn2480(m, b+592, b+48, b+32, b+16, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
l:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an == 0 {
		goto o
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
p:
	m.G0 = b + 2816
	return
a:
	return
f:
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
i:
	g = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	aH = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aH
	if 1 < uint64(g+-1) {
		goto r
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+752))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto j
	}
	goto b
k:
	if j == 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	P = Fn3702(m, b+560)
	a = m.M
	if P == 0 {
		goto c
	}
	goto f
q:
	if f != 7 {
		goto s
	}
	by = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto t
	}
s:
	d = base.I32_wrap_i64(f)
	if d != 33 {
		goto u
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	Fn1907(m, b+640, b+544)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = at
	Q = Fn3808(m, b+528, 26712, 6)
	a = m.M
	if Q == 0 {
		goto d
	}
v:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	Fn3828(m, b+736, b+512, 95616, 1119968)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	aG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if aG&4294967167 != 67 {
		goto w
	}
	F = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = F
	goto i
t:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = 0
	goto i
d:
	au = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	av = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = av
	Fn3828(m, b+752, b+496, 84560, 1119824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = k
	Fn3828(m, b+720, b+480, 84576, 1119896)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	Fn808(m, b+688, b+464)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 4681286753733050368
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	Fn2480(m, b+704, b+448, b+432, b+416, b+400)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
u:
	if uint32(d&-5) < 3 {
		goto d
	}
	if d&-129 != 67 {
		goto v
	}
	goto d
w:
	F = float64(1)
	goto x
j:
	aK = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aL
	Fn3828(m, b+720, b+368, 84560, 1120040)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aN
	Fn3828(m, b+688, b+352, 84576, 1120112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	Fn3828(m, b+672, b+336, 95616, 1120184)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	Fn807(m, b+656, b+320)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = 4681308194209792000
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	aS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	Fn2480(m, b+704, b+304, b+288, b+272, b+256)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aZ
	goto b
r:
	if g == 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	W = Fn3702(m, b+384)
	a = m.M
	if W == 0 {
		goto b
	}
	goto j
g:
	bf = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	Fn3828(m, b+592, b+112, 95616, 1120400)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l5))) = v
	if h&4294967167 != 67 {
		goto y
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	ai = Fn3808(m, b+96, 95936, 15)
	a = m.M
	if ai == 0 {
		goto z
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bk
A:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bm
B:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bo
	goto n
m:
	if u == 0 {
		goto h
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	ag = Fn3702(m, b+128)
	a = m.M
	if ag == 0 {
		goto h
	}
	goto g
y:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = w
	goto B
z:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	goto A
o:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto p
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var U, a, V, W, X, Y, k, l, e, Z, aa, ab, n, ac, f, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var o, au, av, aw, ax int32
	var c, g, p, ay, az, q, d, r, h, aA, s, aB, aC, i, aD, aE int64
	var aF, aG, aH, aI, t, u, aJ, aK, aL, aM, j, aN, aO, aP, aQ, aR int64
	var v, w, x, y, aS, aT, z, A, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var B, C, D, E, a2, a3, F, G, a4, a5, a6, a7, a8, a9, ba, bb int64
	var H, bc, bd, be, bf, bg, I, J, bh, bi, bj, bk, bl, bm, K, bn int64
	var L, N, bo, bp, bq, br, bs, bt, bu, bv, O int64
	var P, Q, bw, bx, R, S, T, by, bz float64
	_ = X
	U = m.G0
	a = U - 2832
	m.G0 = a
	if 33030144 <= uint32(a+784) {
		goto f
	}
	V = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(V-(a+784)) < 131073 {
		goto f
	}
	Fn1438(m, a+784)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	g = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	X = base.B2i32(g&4294967167 != 67)
	if g&4294967167 != 67 {
		goto c
	}
	p = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(p+-1) {
		goto i
	}
	P = *(*float64)(unsafe.Add(b, uint32(l4)))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto g
	}
c:
	ba = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ba
	bb = *(*int64)(unsafe.Add(b, _consts[14]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bb
	Fn3828(m, a+656, a+176, 84560, 1120688)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+656))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = by
	H = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	bc = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bc
	Fn3828(m, a+752, a+160, 84576, 1120760)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bg
	Fn807(m, a+720, a+144)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = I
	J = 4681331833709789184
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	bh = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bm
	Fn2480(m, a+656, a+128, a+112, a+96, a+80)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g&4294967167 != 67 {
		goto j
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(l1)
	at = *(*int32)(unsafe.Add(b, _consts[0]))
	o = at + l1
	K = int64(*(*uint8)(unsafe.Add(b, uint32(o)+96)))
	bz = *(*float64)(unsafe.Add(b, uint32(o)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = K
	bn = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bn
	Fn3828(m, a+736, a+64, 94536, 1121120)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn3828(m, a+688, a+48, 94400, 1121192)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bt
	Fn2475(m, a+656, a+32, a+16, a)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ax == 0 {
		goto k
	}
	bu = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = bv
l:
	m.G0 = a + 2832
	return
a:
	return
g:
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	bw = *(*float64)(unsafe.Add(b, uint32(l5)))
	l = base.I32_trunc_sat_f64_u(bw)
	e = k + l
	Z = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(Z) < 2 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if 1 < uint32(aa) {
		goto m
	}
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = q
b:
	h = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = h
	aA = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aA
	if base.I32_wrap_i64(h) != 0 {
		i = h
		goto n
	}
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(l)
	s = 72
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	aB = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aB
	Fn2168(m, a+768, a+528, 1)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+776))
	i = aC
n:
	bx = *(*float64)(unsafe.Add(b, uint32(a)+768))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = i
	f = base.I32_wrap_i64(i)
	if f != 33 {
		goto o
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aE
	Fn1907(m, a+608, a+512)
	b = m.M
	aF = *(*int64)(unsafe.Add(b, uint32(a)+616))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aG
	ad = Fn3808(m, a+496, 26712, 6)
	b = m.M
	R = base.F64_convert_i32_s(ad)
p:
	if base.F64_eq(R, float64(0)) != 0 {
		goto e
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aI
	Fn3828(m, a+720, a+480, 84000, 1671920)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = 4681307094698164224
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = u
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aM
	Fn2475(m, a+656, a+464, a+448, a+432)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = j
	aN = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aN
	if 1 < uint64(j+-1) {
		goto q
	}
	S = *(*float64)(unsafe.Add(b, uint32(a)+768))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto h
	}
e:
	a0 = *(*int64)(unsafe.Add(b, _consts[14]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a0
	a1 = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a1
	Fn3828(m, a+752, a+288, 84560, 1120976)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = B
	Fn3828(m, a+656, a+272, 84576, 1121048)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = D
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a3
	Fn808(m, a+672, a+256)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = 4681372515640016896
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = F
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a9
	Fn2480(m, a+656, a+240, a+224, a+208, a+192)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
i:
	if p == 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = az
	Y = Fn3702(m, a+544)
	b = m.M
	if Y == 0 {
		goto c
	}
	goto g
m:
	ab = *(*int32)(unsafe.Add(b, uint32(e)+4))
	d = *(*int64)(unsafe.Add(b, uint32(k+ab)+8))
	if d == 0 {
		r = 0
		*(*int64)(unsafe.Add(b, uint32(a)+664)) = r
		*(*int64)(unsafe.Add(b, uint32(a)+656)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(b, uint32(a)+664)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+656)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		n = a + 656
		*(*int64)(unsafe.Add(b, uint32(n)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
o:
	R = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto p
h:
	aQ = *(*int64)(unsafe.Add(b, _consts[14]))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aQ
	aR = *(*int64)(unsafe.Add(b, _consts[15]))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aR
	Fn3828(m, a+752, a+400, 84560, 1120832)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = v
	Fn3828(m, a+656, a+384, 84576, 1120904)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = x
	aS = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aT
	Fn808(m, a+672, a+368)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 4681340080046997504
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = A
	aU = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aZ
	Fn2480(m, a+656, a+352, a+336, a+320, a+304)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
q:
	if j == 0 {
		goto e
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aP
	ag = Fn3702(m, a+416)
	b = m.M
	if ag == 0 {
		goto e
	}
	goto h
k:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(b, uint32(l0))) = O
	goto l
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var at, b, au, av, aw, c, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, r, s, aK, t, u, v, aL, aM, aN, aO, w, x, y int32
	var aP, z, A, B, aQ, aR, aS, aT, aU, C, D, E, aV, F, G, H int32
	var aW, aX int32
	var aY, I, aZ, a0, a1, a2, J, a3, a4, a5, a6, a7, a8, K, a9, ba int64
	var bb, bc, L, bd, be, bf, bg, bh, bi, N, bj, bk, bl, bm, O, bn int64
	var bo, bp, bq, br, bs, P, bt, bu, bv, bw, Q, bx, by, bz, bA, bB int64
	var R, bC, bD, j, bE, bF, S, T, bG, bH, bI, bJ, bK, bL, bM, U int64
	var bN, bO, bP, bQ, bR, V, W, X, bS, bT, bU, bV, bW, bX, bY, Y int64
	var bZ, b0, b1, Z int64
	var b2, b3, aa, b4, b5, ab, b6, b7, ac, b8, b9, ad, ae, ca, d, af float64
	var k, ag, e, ah, l, ai, aj, f, ak, n, al, g, am, o, an, ao float64
	var h, ap, p, aq, i, ar, q, as float64
	at = m.G0
	b = at - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(au-(b+656)) < 131073 {
		goto b
	}
	Fn1438(m, b+656)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aw + l1
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aY
	b2 = *(*float64)(unsafe.Add(a, uint32(c)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b2
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = I
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b3
	if I != 1 {
		goto c
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
d:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3152)) = uint8(ay)
	*(*float64)(unsafe.Add(a, uint32(c)+3144)) = base.F64_add(aa, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = aa
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = J
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a7
	Fn2477(m, b+592, b+464, b+448, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a8
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b4
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = K
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b5
	if K != 1 {
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ba
f:
	ab = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3152)) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+3144)) = base.F64_add(ab, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ab
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bh
	Fn2477(m, b+592, b+400, b+384, b+368)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b6
	N = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = N
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b7
	if N != 1 {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bk
h:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3152)) = uint8(aE)
	*(*float64)(unsafe.Add(a, uint32(c)+3144)) = base.F64_add(ac, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ac
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn2477(m, b+592, b+336, b+320, b+304)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3184)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+3176))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b8
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3152)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	b9 = *(*float64)(unsafe.Add(a, uint32(c)+3144))
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = b9
	if P != 1 {
		goto i
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bu
j:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+592))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3152)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(c)+3144)) = base.F64_add(ad, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ad
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bB
	Fn2477(m, b+592, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = R
	ae = *(*float64)(unsafe.Add(a, uint32(c)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ae
	if R == 1 {
		d = ae
		goto k
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn1534(m, b+592, b+224)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+592))
	d = ca
k:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	j = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if j == 1 {
		t = l5
		goto n
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	Fn1534(m, b+576, b+208)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = b + 576
n:
	e = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto o
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
p:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	aj = base.F64_convert_i32_s(v | s)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = aj
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3168)) = uint8(aL)
	*(*float64)(unsafe.Add(a, uint32(c)+3160)) = aj
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aM == 0 {
		goto q
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	T = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = T
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	Fn1788(m, b+640, b+192, b+176, -1595575382)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if bI == 1 {
		w = b + 640
		goto r
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	Fn1534(m, b+576, b+160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = b + 576
r:
	f = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
t:
	if j == 1 {
		z = l5
		goto u
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	Fn1534(m, b+528, b+144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = b + 528
u:
	g = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	B = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
w:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(B | y)
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn1570(m, b+592, b+128, 147208, b+112, 1161944, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	Fn3828(m, b+592, b+96, 146928, 1162016)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+592))
	V = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(l2))) = ao
	switch base.I32_wrap_i64(V) {
	case 0:
		goto x
	default:
	case 7:
		goto y
	}
z:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	X = 4684298041203621888
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	Fn1788(m, b+624, b+80, b+64, -1595575382)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bU == 1 {
		C = b + 624
		goto A
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	Fn1534(m, b+576, b+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = b + 576
A:
	h = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	E = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
C:
	if j == 1 {
		F = l5
		goto D
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	Fn1534(m, b+528, b+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	F = b + 528
D:
	i = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
F:
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(H | E)
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1570(m, b+592, b+16, 147208, b, 1162088, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
G:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2704
	return
a:
	return
c:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	Fn1525(m, b+608, b+480)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
e:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
	Fn1525(m, b+592, b+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
g:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	Fn1525(m, b+592, b+352)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
i:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn1525(m, b+592, b+288)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto j
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto H
	}
	af = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), af)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto I
	}
	ag = k
J:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
H:
	s = r
	goto m
I:
	ag = base.F64_add(k, af)
	goto J
o:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		u = 0
		goto K
	}
	ah = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), ah)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto L
	}
	ai = l
M:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ai))
K:
	v = u
	goto p
L:
	ai = base.F64_add(l, ah)
	goto M
q:
	Fn3716(m, 42, 85048)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		x = 0
		goto N
	}
	ak = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), ak)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto O
	}
	al = n
P:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(al))
N:
	y = x
	goto t
O:
	al = base.F64_add(n, ak)
	goto P
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		A = 0
		goto Q
	}
	am = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), am)), g)
	if base.F64_lt(o, float64(0)) != 0 {
		goto R
	}
	an = o
S:
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
Q:
	B = A
	goto w
R:
	an = base.F64_add(o, am)
	goto S
y:
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto G
	}
	goto z
x:
	Fn3716(m, 42, 85048)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		D = 0
		goto T
	}
	ap = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), ap)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto U
	}
	aq = p
V:
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
T:
	E = D
	goto C
U:
	aq = base.F64_add(p, ap)
	goto V
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		G = 0
		goto W
	}
	ar = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), ar)), i)
	if base.F64_lt(q, float64(0)) != 0 {
		goto X
	}
	as = q
Y:
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(as))
W:
	H = G
	goto F
X:
	as = base.F64_add(q, ar)
	goto Y
}
func Fn1042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, f, s, t, n, j, aq, ar, as, at, c, au, k int32
	var u, v, av, w, aw, x, o, ax, ay, y, az, d, aA, aB, aC, aD int32
	var aE, aF, aG, z, aH, A, aI, aJ, B, aK, aL, aM, aN, i, C, aO int32
	var D, aP, E, aQ, F, G, g, aR, aS, H, aT, aU, aV, aW, l, aX int32
	var I, aY, aZ, a0, a1, J, a2, K, a3, L, a4, N, a5, O, a6, P int32
	var Q, h, a7, a8, R, a9, ba int32
	var e, S, T, U, V, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, W int64
	var bl, bm, bn, bo, bp, p, bq, br, bs, bt, bu, bv, X, bw, bx, by int64
	var bz, bA, bB, bC, Y, bD, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int64
	var r, bN, bO, bP, Z, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, aa, b3, b4, ab, b5, b6, b7, b8, b9, ca, cb, cc, cd, ac int64
	var ce, cf, cg, ch, ci, ad int64
	var cj, ck, cl, cm, ae, af, ag, ah, ai, aj, cn, co, ak, cp, al, cq float64
	var am, cr float64
	an = m.G0
	b = an - 2704
	m.G0 = b
	if 33030144 <= uint32(b+656) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ao-(b+656)) < 131073 {
		goto c
	}
	Fn1438(m, b+656)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[8]))))
	n = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if uint32(aq) <= uint32(j) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = j + t
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = 37
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(j)>>4)))) = uint8(as)
	c = j
e:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(au+c))) = l1
	k = c + 32
	u = 0
f:
	v = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	w = av + k
	*(*uint8)(unsafe.Add(a, uint32(w+-16))) = uint8(v)
	S = 0
	*(*int64)(unsafe.Add(a, uint32(w+-24))) = S
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	x = aw + k
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(x+-8))) = S
	o = u + 2
	if 4 != o {
		k = k + 32
		u = o
		goto f
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ay + c + o<<4
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(ax)
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az+c)+4)) = 5
	d = f + c
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = cj
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < 3 {
		goto g
	}
	Fn3745(m, c)
	a = m.M
g:
	ck = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ck
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(U)
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto h
	}
	Fn3745(m, c)
	a = m.M
h:
	cl = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = cl
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto i
	}
	Fn3745(m, c)
	a = m.M
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bc
	Fn3828(m, b+624, b+464, 80, 1258424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = be
	Fn3828(m, b+608, b+448, 376, 1258496)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	Fn1790(m, b+640, b+432, b+416)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bk
	Fn3828(m, b+560, b+400, 84000, 1682432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = cm
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W
	bl = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bp
	Fn2475(m, b+560, b+384, b+368, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = p
	bq = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bq
	if 1 < uint64(p+-1) {
		goto j
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+624))
	af = float64(0)
	z = base.F64_gt(ae, af) | base.F64_lt(ae, af) ^ 1
k:
	if z == 0 {
		goto b
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	if bt == 0 {
		goto b
	}
l:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	Fn3828(m, b+560, b+320, 3120, 1258568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = X
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	A = base.I32_wrap_i64(X)
	if A != 33 {
		goto m
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn1907(m, b+544, b+304)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	aI = Fn3808(m, b+288, 26696, 8)
	a = m.M
	ah = base.F64_convert_i32_s(aI)
n:
	if base.F64_eq(ah, float64(0)) != 0 {
		goto b
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn3828(m, b+560, b+272, 3128, 1258640)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Y
	bD = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bD
	B = base.I32_wrap_i64(Y)
	if B != 33 {
		goto o
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	Fn1907(m, b+528, b+256)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bH
	aK = Fn3808(m, b+240, 26696, 8)
	a = m.M
	aj = base.F64_convert_i32_s(aK)
p:
	if base.F64_eq(aj, float64(0)) != 0 {
		goto b
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bJ
	Fn3828(m, b+560, b+224, 3120, 1258712)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q
	bK = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	cn = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = cn
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto q
	}
	Fn3745(m, c)
	a = m.M
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn3828(m, b+560, b+208, 3128, 1258784)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = r
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	co = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = co
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto r
	}
	Fn3745(m, c)
	a = m.M
r:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	aN = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	C = Fn3696(m, aN, 6)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + aO
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = i + 286
	aP = 0
	E = Fn3696(m, aP, 6)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = i + 287
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 6
	ak = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ak
	G = 3
	Fn1522(m, b+576, G)
	a = m.M
	cp = *(*float64)(unsafe.Add(a, uint32(b)+576))
	g = f + base.I32_trunc_sat_f64_u(cp)
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aR)
	aS = 1542
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = ak
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if H != 0 {
		goto s
	}
	aT = Fn3796(m, 168136)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aT)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bS
	Fn2031(m, b+560, b+192, 1067768, b+176)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
t:
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bY
	Fn1789(m, b+560, b+160, b+144, b+128)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	Fn3828(m, b+560, b+112, 3104, 1259000)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aa
	al = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = al
	Fn1522(m, b+560, 2)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b4
	cq = *(*float64)(unsafe.Add(a, uint32(b)+576))
	l = f + base.I32_trunc_sat_f64_u(cq)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = al
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aX)
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if I != 0 {
		goto u
	}
	aY = Fn3796(m, 168176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(aY)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	Fn2031(m, b+560, b+96, 1067840, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
v:
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cd
	Fn1789(m, b+560, b+64, b+48, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	J = Fn3696(m, a1, 6)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + a2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = i + 288
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 6
	am = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = am
	a3 = 0
	L = Fn3696(m, a3, 6)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L + a4
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(N))) = i + 289
	a5 = 0
	O = Fn3696(m, a5, 6)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = O + a6
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(P))) = i + 290
	Q = 3
	Fn1522(m, b+592, Q)
	a = m.M
	cr = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = f + base.I32_trunc_sat_f64_u(cr)
	a7 = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a7)
	a8 = 1542
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(a8)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = am
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(O)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	if R != 0 {
		goto w
	}
	a9 = Fn3796(m, 168216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(a9)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ce = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	Fn2031(m, b+560, b+16, 1067912, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
x:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
y:
	m.G0 = b + 2704
	return
a:
	return
d:
	at = Fn3718(m, t, 37)
	a = m.M
	c = at
	goto e
b:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto y
j:
	if p != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aF != 0 {
		goto l
	}
	goto b
z:
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	aG = Fn3702(m, b+336)
	a = m.M
	z = base.B2i32(aG == 0)
	goto k
m:
	if A == 6 {
		goto A
	}
	ag = float64(0)
B:
	ah = ag
	goto n
A:
	ag = float64(1)
	goto B
o:
	if B == 6 {
		goto C
	}
	ai = float64(0)
D:
	aj = ai
	goto p
C:
	ai = float64(1)
	goto D
s:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(H)
	goto t
u:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(I)
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(R)
	goto x
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, d int32
	var al, e, am int32
	var c, an, ao, ap, aq, ar, as, at, au, f, g, h, i, av, aw, ax int64
	var ay, az, aA, j, k, aB, aC, l, n, o, p, q, r, s, t, aD int64
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, u, aN, aO, v, w, aP, aQ int64
	var aR, aS, aT, aU, aV, aW, aX, aY, x, y, aZ, a0, a1, a2, a3, a4 int64
	var z, A, a5, a6, a7, a8, a9, ba, B, C, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, D int64
	var br, bs, E, F, bt, bu, bv, bw, bx, by float64
	G = m.G0
	a = G - 3024
	m.G0 = a
	if 33030144 <= uint32(a+976) {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(H-(a+976)) < 131073 {
		goto b
	}
	Fn1438(m, a+976)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	c = 0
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
	an = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ao
	Fn3828(m, a+944, a+608, 155784, 1437992)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aq
	Fn3828(m, a+928, a+592, 171920, 1438064)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = at
	au = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = au
	Fn2486(m, a+960, a+576, a+560)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = f
	Fn3828(m, a+912, a+544, 196472, 1438136)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = h
	av = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ay
	Fn2475(m, a+912, a+528, a+512, a+496)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aA
	Fn3828(m, a+912, a+480, 196968, 1438208)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = j
	aB = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aC
	Fn2486(m, l1, a+464, a+448)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	Fn1989(m, a+912, a+432, -199021106)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = o
	p = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o
	Fn3828(m, a+896, a+416, 197000, 1438280)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = r
	s = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = q
	Fn1989(m, a+896, a+400, -199021106)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aE
	Fn3828(m, a+880, a+384, 197016, 1438352)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aG
	br = *(*float64)(unsafe.Add(b, uint32(a)+880))
	aH = *(*int64)(unsafe.Add(b, uint32(a)+888))
	Fn3828(m, a+864, a+368, 106536, 1438424)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if aH != 1 {
		goto c
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+872))
	if aI != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 1
	bs = *(*float64)(unsafe.Add(b, uint32(a)+864))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_add(br, bs)
j:
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(u+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(b, uint32(l2)))
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) == 1 {
		goto d
	}
e:
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = x
	y = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	Fn1989(m, a+816, a+224, -199021106)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a0
	Fn3828(m, a+800, a+208, 197032, 1438640)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a2
	bv = *(*float64)(unsafe.Add(b, uint32(a)+800))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	Fn3828(m, a+784, a+192, 106520, 1438712)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if a3 != 1 {
		goto f
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if a4 != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	z = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	bw = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_add(bv, bw)
	Fn1989(m, a+752, a+96, -199021106)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a6
	Fn3828(m, a+736, a+80, 197048, 1438784)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = a + 768
g:
	bx = *(*float64)(unsafe.Add(b, uint32(d)))
	bg = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if bg == 1 {
		e = a + 736
		goto l
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bi
	Fn1534(m, a+624, a+64)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = a + 624
l:
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	by = *(*float64)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_sub(bx, by)
h:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bq
	Fn2480(m, a+640, a+48, a+32, a+16, a)
	b = m.M
	am = m.ExcPending
	if am == 0 {
		D = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
		*(*int64)(unsafe.Add(b, uint32(l0))) = D
		m.G0 = a + 3024
		return
	}
a:
	return
c:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aM
	Fn1985(m, a+848, a+352, a+336)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
d:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = v
	w = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = v
	Fn1989(m, a+816, a+304, -199021106)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aQ
	Fn3828(m, a+800, a+288, 197032, 1438496)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aS
	bt = *(*float64)(unsafe.Add(b, uint32(a)+800))
	aT = *(*int64)(unsafe.Add(b, uint32(a)+808))
	Fn3828(m, a+784, a+272, 106560, 1438568)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if aT != 1 {
		goto i
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if aU != 1 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = 1
	bu = *(*float64)(unsafe.Add(b, uint32(a)+784))
	*(*float64)(unsafe.Add(b, uint32(a)+832)) = base.F64_add(bt, bu)
	goto h
k:
	if u == 0 {
		goto e
	}
	aN = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aO
	X = Fn3702(m, a+320)
	b = m.M
	if X == 0 {
		goto e
	}
	goto d
i:
	aV = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aY
	Fn1985(m, a+832, a+256, a+240)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
f:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ba
	Fn1985(m, a+768, a+176, a+160)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 4680691917942423552
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	bb = *(*int64)(unsafe.Add(b, uint32(a)+776))
	Fn1989(m, a+752, a+144, -199021106)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bd
	Fn3828(m, a+736, a+128, 197048, 1438784)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if bb == 1 {
		d = a + 768
		goto g
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bf
	Fn1534(m, a+640, a+112)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = a + 640
	goto g
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, g, h, d, J, K, L, N, O int32
	var P, Q, R, e, S, c, T, U, V, i, W, X, Y, j, Z, aa int32
	var ab, k, ac, ad, ae, l, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, n, o, aq, ar, as, at, au, av int64
	var aw, ax, f, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN, p, q, aO, aP, aQ, aR, r, s, aS, aT, aU, aV, aW int64
	var aX, t, aY, aZ, u, v, a0, a1, w, x, a2, a3, y, z, a4, a5 int64
	var A, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, B int64
	var bg, bh, bi, bj, bk float64
	C = m.G0
	b = C - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+704)) < 131073 {
		goto h
	}
	Fn1438(m, b+704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	Fn2509(m, b+688, b+512, b+496)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ap
	Fn3828(m, b+672, b+480, 156944, 1650824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	Fn2475(m, b+640, b+464, b+448, b+432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I != 7 {
		goto i
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bg) != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	switch g {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 33:
		goto r
	case 67:
		goto j
	default:
	}
	if g == 195 {
		goto j
	}
o:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4673071752606121984
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if e|128 != 195 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+688))
	c = S + base.I32_trunc_sat_f64_u(bj)
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	switch T + -6 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
b:
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	Fn2024(m, b+640, b+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	bk = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(bk, float64(0)) != 0 {
		goto f
	}
d:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	Fn1285(m, b+640, l1, b+48, b+32, b+16, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2752
	return
a:
	return
j:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4658498825491578880
	goto c
i:
	f = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if f == 0 {
		goto d
	}
	bh = *(*float64)(unsafe.Add(a, uint32(l5)))
	h = base.I32_trunc_sat_f64_u(bh)
	if f != 7 {
		goto w
	}
	if h == 0 {
		goto d
	}
w:
	d = base.I32_wrap_i64(f)
	switch d {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 33:
		goto D
	case 67:
		goto k
	default:
	}
	if d == 195 {
		goto k
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4673071752606121984
e:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aB
	J = Fn3808(m, b+400, 26696, 8)
	a = m.M
	if J != 0 {
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	K = Fn3808(m, b+384, 84144, 6)
	a = m.M
	if K != 0 {
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aF
	L = Fn3808(m, b+368, 84128, 7)
	a = m.M
	if L != 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aH
	Fn2024(m, b+640, b+352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_ne(bi, float64(0)) != 0 {
		goto d
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aL
	Fn428(m, b+640, l1, b+336, b+320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aN
	if d < 6 {
		goto g
	}
	if h != 0 {
		goto E
	}
	if d == 7 {
		goto g
	}
E:
	if d|128 == 195 {
		goto g
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	q = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q
	aO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	Fn1776(m, b+656, b+304, b+288)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
F:
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	aS = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	Fn1721(m, b+544, b+272, b+256)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	R = Fn3826(m, b+240, b+224)
	a = m.M
	if R != 0 {
		goto f
	}
	goto d
r:
	aw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	Fn1907(m, b+688, b+208)
	a = m.M
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4680518744861048832
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4673067354559610880
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4647925921678884864
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4680517645349421056
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4641803840935428096
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4658498825491578880
	goto e
D:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	Fn1907(m, b+688, b+416)
	a = m.M
	goto e
B:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4680518744861048832
	goto e
C:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4673067354559610880
	goto e
x:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4647925921678884864
	goto e
z:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4680517645349421056
	goto e
y:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = 4641803840935428096
	goto e
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	goto F
t:
	if e != 195 {
		goto G
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ad
H:
	if l != 98 {
		goto b
	}
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = z
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	A = 4680517645349421056
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	af = Fn3809(m, b+192, b+176)
	a = m.M
	if af != 0 {
		goto f
	}
	goto b
s:
	if e != 195 {
		goto I
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	k = aa
J:
	if k != 115 {
		goto b
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = x
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	y = 4680518744861048832
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	ac = Fn3809(m, b+160, b+144)
	a = m.M
	if ac == 0 {
		goto b
	}
	goto f
u:
	if e != 195 {
		goto K
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	j = X
L:
	if j != 102 {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a1
	w = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Z = Fn3809(m, b+128, b+112)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto f
v:
	if e != 195 {
		goto M
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = U
N:
	if i != 117 {
		goto b
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	u = 4647925921678884864
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	W = Fn3809(m, b+96, b+80)
	a = m.M
	if W == 0 {
		goto b
	}
	goto f
M:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i = V
	goto N
K:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	j = Y
	goto L
I:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	k = ab
	goto J
G:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = ae
	goto H
}
func Fn1404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, N, d, O, P, Q, R, S, T, U, V, W, f int32
	var X, Y, g, Z, aa, ab, ac, ad, ae, af, ag, h, ah, ai, aj, ak int32
	var al, am, an, ao int32
	var c, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH, aI, aJ, i, j, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, e, aU, aV, aW, k, aX, aY, aZ, a0, a1, a2, a3, l, a4 int64
	var n, o, p, q, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var r, s, bh, bi, bj, bk, bl, bm, t, bn, bo, u, bp, v, w, x int64
	var y, bq, br, bs, bt, bu, bv, bw, bx, by, bz, z int64
	var bA, bB, bC, bD, A, B, C, D, E, F, G, bE, H, I, bF float64
	J = m.G0
	b = J - 2912
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-(b+864)) < 131073 {
		goto f
	}
	Fn1438(m, b+864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	d = N + l1
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	Fn3828(m, b+768, b+640, 86328, 1154240)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if ar != 1 {
		goto i
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(bA, float64(3)) != 0 {
		goto j
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q != 7 {
		goto e
	}
	bB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		goto g
	}
e:
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = at
	Fn3828(m, b+768, b+576, 86328, 1350152)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if au != 1 {
		goto h
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(bC, float64(3)) != 0 {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aA
	Fn1403(m, b+768, l1, b+560, b+544, b+528)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2912
	return
a:
	return
j:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	Fn1403(m, b+768, l1, b+624, b+608, b+592)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
g:
	bn = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn3828(m, b+768, b+80, 84560, 1352240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+768))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bF
	u = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	Fn3828(m, b+768, b+64, 84576, 1352312)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = w
	x = 4685323885552336896
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = x
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	bq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	Fn2480(m, b+768, b+48, b+32, b+16, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aC
	Fn3828(m, b+768, b+512, 86328, 1350224)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if aD != 1 {
		goto d
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(bD, float64(1)) != 0 {
		goto d
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aF
	Fn3828(m, b+832, b+496, 146200, 1350296)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aJ
	Fn3828(m, b+768, b+480, 86568, 1350368)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	Fn3828(m, b+816, b+464, 176776, 1350440)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if f != 33 {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aL
	Fn1907(m, b+752, b+448)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aN
	X = Fn3808(m, b+432, 26696, 8)
	a = m.M
	B = base.F64_convert_i32_s(X)
l:
	if base.F64_ne(B, float64(0)) != 0 {
		goto b
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aP
	Fn3828(m, b+800, b+416, 176808, 1350512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if g != 33 {
		goto m
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	Fn1907(m, b+736, b+400)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aT
	Z = Fn3808(m, b+384, 26696, 8)
	a = m.M
	D = base.F64_convert_i32_s(Z)
n:
	if base.F64_eq(D, float64(0)) != 0 {
		goto d
	}
	E = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	if e != 7 {
		goto o
	}
	if base.I32_trunc_sat_f64_u(E) == 0 {
		goto b
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	aU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aW
	Fn2494(m, b+720, b+368, b+352)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(k+-1) {
		goto p
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+720))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto b
	}
d:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	Fn3828(m, b+768, b+96, 5712, 1352168)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+768))
	t = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(l3))) = I
	if base.I32_wrap_i64(t) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(I) != 0 {
		goto e
	}
	goto g
k:
	if f == 6 {
		goto q
	}
	A = float64(0)
r:
	B = A
	goto l
q:
	A = float64(1)
	goto r
b:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a2
	Fn235(m, b+768, l1, b+320, b+304)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a3
	l = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(l2))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a4
	Fn1047(m, b+768, l1, b+288)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	Fn1398(m, l4, l1, b+272)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	q = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Fn294(m, b+848, l1, b+256, b+240, b+224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if ag == 7 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4607182418800017408
t:
	a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	Fn1095(m, b+768, l1, b+208, b+192, b+176, b+160)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	bh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	Fn284(m, b+768, b+144, b+128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bk
	Fn302(m, b+768, l1, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
m:
	if g == 6 {
		goto u
	}
	C = float64(0)
v:
	D = C
	goto n
u:
	C = float64(1)
	goto v
p:
	if k == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aY
	ab = Fn3702(m, b+336)
	a = m.M
	if ab != 0 {
		goto d
	}
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	bE = *(*float64)(unsafe.Add(a, uint32(b)+848))
	h = base.I32_trunc_sat_f64_u(bE)
	if h != 0 {
		goto w
	}
	H = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = H
	if h == 0 {
		goto c
	}
	goto t
w:
	H = float64(1)
	goto x
}
func Fn1480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aM, b, aN, aO, e, aP, C, aQ, aR, D, aS, E, k, aT, aU, F int32
	var G, aV, H, I, l, aW, aX, aY, aZ, J, n, a0, a1, K, L, a2 int32
	var N, O, o, a3, a4, a5, a6, a7, P, p, a8, a9, Q, R, ba, S int32
	var T, q, bb, bc, U, V, W, r, bd, be, X, Y, bf, Z, aa, s int32
	var bg, bh, bi, bj, ab, t, bk, bl, ac, ad, bm, ae, af, u, bn, bo int32
	var bp, bq, br, bs, bt, ag, bu, bv, v, bw, ah, w, bx, by, ai, aj int32
	var bz, ak, al, x, bA, bB, bC, bD, am, f, d, an, y, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, ao, z, bP, bQ, ap, aq, bR, ar int32
	var as, A, bS, bT int32
	var h, at, bU, bV, bW, bX, bY, bZ, b0, b1, au, b2, b3, av, aw, b4 int64
	var b5, b6, b7, b8, b9, ax, ca, cb, ay, cc, B, az, cd, ce, cf, cg int64
	var aA, g, aB, aC, aD, ch, ci, aE, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aF, aG, cD, cE int64
	var cF, cG, cH, cI, aH int64
	var cJ, cK, aI, aJ, i, aK, cL, aL, cM, j, c, cN, cO, cP float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aU, aW, a1, a3, a9, bb, be, bg, bl, bn, by, bA, bQ, bS
	aM = m.G0
	b = aM - 2544
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+464)) < 131073 {
		goto h
	}
	Fn1438(m, b+464)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(at)
	switch e {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 33:
		goto u
	case 67:
		goto i
	default:
	}
	if e == 195 {
		goto i
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4673071752606121984
c:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bX
	aP = Fn3808(m, b+352, 2856, 6)
	a = m.M
	if aP == 0 {
		goto v
	}
	if e == 195 {
		goto w
	}
	C = 5
x:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = aR + base.I32_trunc_sat_f64_u(cJ)
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	if k != aT {
		H = E
		I = k
		goto y
	}
	aU = 0
	F = k<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = F
	G = Fn1434(m, E, F<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = G
	aV = *(*int32)(unsafe.Add(a, _consts[36]))
	H = G
	I = aV
y:
	l = H + I<<4
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_convert_i32_u(D + 4)
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = aX + 1
b:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
	m.G0 = b + 2544
	return
a:
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4658498825491578880
	goto c
u:
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bV
	Fn1907(m, b+448, b+368)
	a = m.M
	goto c
s:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4680320283012235264
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4680319183500607488
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4647925921678884864
	goto c
q:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4680318083988979712
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4641803840935428096
	goto c
v:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bZ
	aY = Fn3808(m, b+336, 216, 6)
	a = m.M
	if aY == 0 {
		goto z
	}
	aZ = 0
	cK = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if n != a0 {
		N = J
		O = n
		goto A
	}
	a1 = 0
	K = n<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = K
	L = Fn1434(m, J, K<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = L
	a2 = *(*int32)(unsafe.Add(a, _consts[36]))
	N = L
	O = a2
A:
	o = N + O<<4
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(o))) = 3
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = cK
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = a4 + 1
	goto b
w:
	C = 4
	goto x
z:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	a5 = Fn3808(m, b+320, 81224, 7)
	a = m.M
	if a5 == 0 {
		goto B
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(au+-1) {
		goto C
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto e
	}
	i = float64(1)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = i
	a7 = 0
	P = *(*int32)(unsafe.Add(a, _consts[35]))
	p = *(*int32)(unsafe.Add(a, _consts[36]))
	a8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if p != a8 {
		S = P
		T = p
		goto D
	}
	a9 = 0
	Q = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = Q
	R = Fn1434(m, P, Q<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = R
	ba = *(*int32)(unsafe.Add(a, _consts[36]))
	S = R
	T = ba
D:
	q = S + T<<4
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = i
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bc + 1
	goto b
B:
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(aK)
	if at&4294967295 != 0 {
		goto k
	}
	if U != 0 {
		goto k
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[35]))
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	bd = *(*int32)(unsafe.Add(a, _consts[37]))
	if r != bd {
		Z = W
		aa = r
		goto E
	}
	be = 0
	X = r<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = X
	Y = Fn1434(m, W, X<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = Y
	bf = *(*int32)(unsafe.Add(a, _consts[36]))
	Z = Y
	aa = bf
E:
	s = Z + aa<<4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = float64(0)
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bh + 1
	goto b
e:
	i = float64(0)
	goto j
C:
	if au == 0 {
		goto e
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b3
	a6 = Fn3702(m, b+304)
	a = m.M
	if a6 == 0 {
		goto e
	}
	i = float64(1)
	goto j
k:
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aw
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = av
	bi = Fn3826(m, b+288, b+272)
	a = m.M
	if bi == 0 {
		goto F
	}
	bj = 0
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	bk = *(*int32)(unsafe.Add(a, _consts[37]))
	if t != bk {
		ae = ab
		af = t
		goto G
	}
	bl = 0
	ac = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = ac
	ad = Fn1434(m, ab, ac<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = ad
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = ad
	af = bm
G:
	u = ae + af<<4
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = float64(0)
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bo + 1
	goto b
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[38]))
	br = Fn3808(m, b+256, 26712, 6)
	a = m.M
	if br == bp {
		goto f
	}
	if bq == e {
		goto f
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	Fn1718(m, b+2528, b+240)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(cL, float64(0)) != 0 {
		goto H
	}
	if e != 72 {
		goto I
	}
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = base.I32_trunc_sat_f64_u(aK)
	bu = *(*int32)(unsafe.Add(a, uint32(bt+ag)))
	aL = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = aL
	B = ax
	v = ag
	j = aL
J:
	bw = 0
	ah = *(*int32)(unsafe.Add(a, _consts[35]))
	w = *(*int32)(unsafe.Add(a, _consts[36]))
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
	if w != bx {
		ak = ah
		al = w
		goto K
	}
	by = 0
	ai = w<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = ai
	aj = Fn1434(m, ah, ai<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = aj
	bz = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = aj
	al = bz
K:
	x = ak + al<<4
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(x))) = 12
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = j
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bB + 1
	c = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = j
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = B
	if B != az {
		goto M
	}
	if base.F64_lt(c, j) != 0 {
		goto l
	}
	goto b
f:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
	Fn3849(m, b)
	a = m.M
	goto b
H:
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cC
	aF = 4692299599635808256
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aF
	aG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	Fn1567(m, b+2528, b+224, b+208)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.F64_eq(cO, float64(0)) != 0 {
		goto f
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cG
	Fn3828(m, b+432, b+192, 81952, 1051272)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	cP = *(*float64)(unsafe.Add(a, uint32(b)+432))
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	bP = *(*int32)(unsafe.Add(a, _consts[37]))
	if z != bP {
		ar = ao
		as = z
		goto N
	}
	bQ = 0
	ap = z<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[37])) = ap
	aq = Fn1434(m, ao, ap<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[35])) = aq
	bR = *(*int32)(unsafe.Add(a, _consts[36]))
	ar = aq
	as = bR
N:
	A = ar + as<<4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(A))) = 16
	*(*float64)(unsafe.Add(a, uint32(A)+8)) = cP
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bT + 1
	goto b
I:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cb
	Fn2476(m, b+2528, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	cM = *(*float64)(unsafe.Add(a, uint32(b)+448))
	B = ay
	v = U
	j = cM
	goto J
l:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = c
	if e != 72 {
		goto O
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_u(c)
P:
	if 2147483646 < uint32(f) {
		goto n
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto n
	}
	d = b + 2528
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	y = an + v
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bE) <= uint32(f) {
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(f) < uint32(bF) {
		goto R
	}
Q:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
d:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	if base.I32_wrap_i64(aC) != 0 {
		aE = aC
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	ch = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ch
	Fn2168(m, b+2528, b+32, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	aE = ci
S:
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cN
g:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA
	Fn1480(m, b+2528, b+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c = base.F64_add(c, float64(1))
	goto L
M:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	bC = Fn3822(m, b+160, b+144)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != -1 {
		goto b
	}
	goto l
O:
	if e&-129 != 67 {
		goto T
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	Fn1690(m, b+2528, b+96, b+80)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cs
	goto g
m:
	if base.F64_gt(c, float64(0)) != 0 {
		goto U
	}
	am = 0
V:
	f = am
	goto P
U:
	am = -1
	goto V
n:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	Fn2482(m, b+432, b+64, b+48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto g
R:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = *(*int64)(unsafe.Add(a, uint32(an+bG+f<<3)))
	if g == 0 {
		aB = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
		*(*int64)(unsafe.Add(a, uint32(d))) = aB
		goto d
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = g
		goto d
	}
	if g&4398046511104 != 0 {
		Fn3697(m, d, g)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto d
T:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	Fn2482(m, b+2528, b+128, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cy
	goto g
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bK, bL, b, q, bM, bN, aq, bO, bP, J, ar, bQ, bR, as, at, au int32
	var av, bS, aw, r, bT, s, t, ax, l, ay, az, n, K, bU, L, N int32
	var bV, aA, aB, bW, bX, O, aC, bY, u, aD, d, e, aE, aF, bZ, aG int32
	var aH, P, v, b0, b1, b2, b3, f, aI, aJ, Q, R, w, x, y, b4 int32
	var aK, b5, aL, b6, b7, S, T, aM, U, V, aN, b8, aO, b9, ca, W int32
	var aP, cb, aQ, aR, g, aS, cc, h, o, cd, ce, cf, X, cg, aT, Y int32
	var z, ch, ci, aU, cj, ck, cl, cm, aV, aW, Z, A, cn, co, cp, aX int32
	var cq, i, p, cr, cs, ct, aa, cu, aY, ab, B, cv, cw, aZ, cx, cy int32
	var cz, cA, C, cB, cC, ac, a0, cD int32
	var ad, D, cE, ae, af, a1, j, a2, cF, E, a3, cG, cH, a4, cI, cJ int64
	var cK, ag, a5, cL, cM, a6, a7, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, ah, cZ, c0, c1, a8, c2, c3, a9, ba, c4, c5, c6, c7 int64
	var c8, c9, da, db, bb, dc, dd, bc, bd, de, df, dg, dh, di, dj, dk int64
	var dl, be, ai, dm, dn, bf, bg, aj, bh, ak, bi, bj, F, bk, bl, bm int64
	var do, dp, dq, bn, al, dr, ds, bo, bp, am, bq, an, br, bs, G, bt int64
	var bu, bv, dt, bw, du, dv, bx, by, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, ao, bz, bA, dG, dH, dI, dJ, ap, H, dK, I, c float64
	var bB, k, bC, bD, dL, dM, dN, bE, bF, bG, dO, dP, bH, bI, bJ, dQ float64
	var dR float64
	_, _, _, _, _, _ = ce, cj, cm, cs, cx, cA
	bK = 0
	ad = 0
	bL = m.G0
	b = bL - 576
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = *(*float64)(unsafe.Add(a, uint32(l4)))
	bM = *(*int32)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(dC))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bM)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ad
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	cE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cE
	bN = Fn3821(m, b+432, b+416)
	a = m.M
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if bN != 1 {
		goto D
	}
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae != 0 {
		goto k
	}
	if af&4294967295 != 5 {
		goto k
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	j = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(dD))))
	if 18444492273895866367 < uint64(j) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a2
	cF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cF
	if base.I32_wrap_i64(a2) != 0 {
		goto m
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.I32_trunc_sat_f64_u(dE) != 0 {
		goto m
	}
	ag = 195
	ao = float64(5000)
F:
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a5+-1) {
		goto G
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto n
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l0))) = ao
g:
	m.G0 = b + 576
	return
o:
	if uint32(g) < 8193 {
		goto H
	}
	aS = 67
	cc = m.G0
	h = cc - 32
	m.G0 = h
	o = g
p:
	cd = *(*int32)(unsafe.Add(a, _consts[39]))
	if cd != 0 {
		goto I
	}
	Fn3720(m)
	a = m.M
	goto p
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto J
	}
	aQ = 2147483647
K:
	if base.F64_ne(k, k) != 0 {
		goto L
	}
	aR = aQ
M:
	g = aR
	goto o
r:
	aD = b + 560
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(d+u)))
	aE = e << 1
	aF = aE + 6
	if uint32(aF) < 8193 {
		goto N
	}
	bZ = Fn3718(m, aF, 67)
	a = m.M
	f = bZ
s:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto t
	}
	aI = e & 3
	if uint32(e) < 4 {
		T = 0
		goto O
	}
	aJ = 0
	Q = f
	R = u
P:
	w = d + Q
	x = 4
	y = d + R
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+x))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(b4)
	aK = 6
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*uint16)(unsafe.Add(a, uint32(w+aK))) = uint16(b5)
	aL = 8
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+aK))))
	*(*uint16)(unsafe.Add(a, uint32(w+aL))) = uint16(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*uint16)(unsafe.Add(a, uint32(w+10))) = uint16(b7)
	S = aJ + x
	if e&-4 != S {
		aJ = S
		Q = Q + aL
		R = R + x
		goto P
	}
	if aI == 0 {
		goto t
	}
	T = S
O:
	aM = 4
	U = T + u + d + aM
	V = f + T<<1 + d + aM
	aN = aI
Q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(b8)
	aO = aN + -1
	if aO != 0 {
		U = U + 1
		V = V + 2
		aN = aO
		goto Q
	}
t:
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_convert_i32_u(f)
	dN = *(*float64)(unsafe.Add(a, uint32(b)+560))
	bE = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dN))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bb+-1) {
		goto R
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto u
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bE
	goto g
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(a8+-1) {
		goto S
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto w
	}
d:
	da = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0))) = db
	goto g
D:
	if ae != 0 {
		u = bK
		goto r
	}
	goto v
k:
	if af&4294967167 != 67 {
		goto T
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l3)))
	ah = af
	ap = dI
U:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = ap
	if ae == 0 {
		goto v
	}
	as = base.I32_trunc_sat_f64_u(ap)
	if base.I32_wrap_i64(ah) == 195 {
		u = as
		goto r
	}
	at = q + as
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != -1 {
		aB = au
		goto V
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c0
	av = b + 384
	H = float64(0)
	bS = 0
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = *(*float64)(unsafe.Add(a, uint32(av)))
	r = aw + base.I32_trunc_sat_f64_u(dK)
	bT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(aw+(bT-s)+-4)))
	if t < bS {
		c = H
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ax {
		N = ax
		goto x
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	l = base.I32_wrap_i64(c1)
	if 83 <= l {
		goto W
	}
	n = 1
h:
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < K {
		goto X
	}
	if t < s {
		c = H
		goto f
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(n)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto y
	}
	L = base.I32_trunc_sat_f64_s(I)
Y:
	if L < 0 {
		c = H
		goto f
	}
	N = L
x:
	c = base.F64_convert_i32_u(N)
f:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aA = base.I32_trunc_sat_f64_s(c)
Z:
	aB = aA
V:
	bB = base.F64_convert_i32_s(aB)
	k = base.F64_add(base.F64_add(bB, bB), float64(4))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	g = base.I32_trunc_sat_f64_s(k)
	goto o
E:
	if j&4398046511104 != 0 {
		aq = b + 528
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
m:
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	a3 = 4662237165026017280
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	cG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cH
	Fn1720(m, b+544, b+128, b+112)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = E
	a4 = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	cI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cJ
	Fn1720(m, b+448, b+96, b+80)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ag = cK
	ao = dF
	goto F
n:
	dG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dG) == 73816 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ao
	a6 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a7
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	Fn1788(m, b+560, b+48, b+32, 132808088)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if J&-129 == 67 {
		goto b
	}
	if J < 6 {
		goto b
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ar = 0
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dH) != ar) == ar {
		goto b
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	Fn1797(m, b+528, b+16, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
G:
	if a5 == 0 {
		goto b
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cM
	bO = Fn3702(m, b+64)
	a = m.M
	if bO == 0 {
		goto b
	}
	goto n
a:
	return
T:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT&4294967167 != 67 {
		goto aa
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
ab:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+568))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+560))
	ah = cY
	ap = dJ
	goto U
aa:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	Fn1517(m, b+560, b+400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ab
W:
	if !(85 <= uint32(l)) {
		n = 2
		goto h
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto h
	}
	if l == 90 {
		goto ac
	}
	ay = 8
ad:
	if l == 89 {
		goto ae
	}
	az = ay
af:
	n = az
	goto h
ac:
	ay = 4
	goto ad
ae:
	az = 2
	goto af
y:
	bU = Fn3705(m, I)
	a = m.M
	L = bU
	goto Y
X:
	if K*n+s <= t {
		N = K
		goto x
	}
	c = H
	goto f
z:
	bV = Fn3705(m, c)
	a = m.M
	aA = bV
	goto Z
w:
	dL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dL) == 73816 {
		goto d
	}
	a9 = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ba
	Fn1788(m, b+560, b+192, b+176, 132808088)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if O&-129 == 67 {
		goto d
	}
	if O < 6 {
		goto d
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aC = 0
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dM) != aC) == aC {
		goto d
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	Fn1797(m, b+528, b+160, b+144)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
S:
	if a8 == 0 {
		goto d
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c3
	bW = Fn3702(m, b+208)
	a = m.M
	if bW == 0 {
		goto d
	}
	goto w
N:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE+13)>>3))+uint32(_consts[40]))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[8]))))
	P = aG * 12
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	if !(uint32(b0) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))) = v + aH
		b1 = *(*int32)(unsafe.Add(a, _consts[11]))
		b2 = 67
		*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(v)>>4)))) = uint8(b2)
		f = v
		goto s
	}
	b3 = Fn3718(m, aH, 67)
	a = m.M
	f = b3
	goto s
u:
	dO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dO) == 73816 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bE
	bc = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	Fn1788(m, b+560, b+272, b+256, 132808088)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if W&-129 == 67 {
		goto c
	}
	if W < 6 {
		goto c
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aP = 0
	if base.B2i32(W != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dP) != aP) == aP {
		goto c
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dj
	Fn1797(m, b+528, b+240, b+224)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
R:
	if bb == 0 {
		goto c
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dd
	b9 = Fn3702(m, b+288)
	a = m.M
	if b9 == 0 {
		goto c
	}
	goto u
J:
	aQ = -2147483648
	goto K
L:
	aR = 0
	goto M
i:
	if g == 0 {
		goto ag
	}
	base.MemoryCopy(m, q+C, at, g)
ag:
	bH = base.F64_convert_i32_u(C)
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(bw+-1) {
		goto ah
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto j
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 36
	*(*float64)(unsafe.Add(a, uint32(l0))) = bH
	goto g
H:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[40]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[8]))))
	Z = aV * 12
	A = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	if uint32(cn) <= uint32(A) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9]))) = A + aW
	co = *(*int32)(unsafe.Add(a, _consts[11]))
	cp = 67
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(A)>>4)))) = uint8(cp)
	C = A
	goto i
aj:
	C = aU
	goto i
ak:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ck
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	do = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(do) >> 20)
	cl = *(*int32)(unsafe.Add(a, _consts[43]))
	cm = Fn3690(m, cl, 33562026, h)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = h + 32
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9]))) = z + aT
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(z)>>4)))) = uint8(aS)
	aU = z
	goto A
I:
	ce = 0
	dk = *(*int64)(unsafe.Add(a, _consts[44]))
	dl = *(*int64)(unsafe.Add(a, _consts[45]))
	be = dk + dl
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	dm = *(*int64)(unsafe.Add(a, _consts[47]))
	if dm < 51 {
		ak = ai
		goto am
	}
	dn = *(*int64)(unsafe.Add(a, _consts[48]))
	bf = dn << 1
	bg = 134217728
	if bf < bg {
		goto an
	}
	aj = bg
ao:
	if ai < aj {
		goto ap
	}
	bh = ai
aq:
	ak = bh
am:
	bi = 134217728
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	F = 0
as:
	bk = 1048576
	if uint64(bk) < uint64(F) {
		goto at
	}
	bl = bk
au:
	if uint64(F) < uint64(ak) {
		goto av
	}
	bm = ak
aw:
	if be < bm {
		goto ax
	}
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	Fn3739(m, be)
	a = m.M
ax:
	if uint32(o) < 8193 {
		goto ay
	}
	cf = Fn3740(m, o, aS)
	a = m.M
	aU = cf
	goto A
an:
	aj = bf
	goto ao
ap:
	bh = aj
	goto aq
ar:
	F = int64(uint64(bi-bj) >> 2)
	goto as
at:
	bl = F
	goto au
av:
	bm = bl
	goto aw
ay:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[40]))))
	cg = Fn3738(m, X)
	a = m.M
	if cg == 0 {
		goto ak
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[8]))))
	Y = X * 12
	z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	if uint32(ch) <= uint32(z) {
		o = aT
		goto p
	}
	goto al
ai:
	aX = 67
	cq = m.G0
	i = cq - 32
	m.G0 = i
	p = aW
B:
	cr = *(*int32)(unsafe.Add(a, _consts[39]))
	if cr != 0 {
		goto az
	}
	Fn3720(m)
	a = m.M
	goto B
aA:
	C = aZ
	goto i
aB:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cy
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	dt = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(dt) >> 20)
	cz = *(*int32)(unsafe.Add(a, _consts[43]))
	cA = Fn3690(m, cz, 33562026, i)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = i + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9]))) = B + aY
	cw = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cw+int32(uint32(B)>>4)))) = uint8(aX)
	aZ = B
	goto C
az:
	cs = 0
	dp = *(*int64)(unsafe.Add(a, _consts[44]))
	dq = *(*int64)(unsafe.Add(a, _consts[45]))
	bn = dp + dq
	al = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	dr = *(*int64)(unsafe.Add(a, _consts[47]))
	if dr < 51 {
		an = al
		goto aD
	}
	ds = *(*int64)(unsafe.Add(a, _consts[48]))
	bo = ds << 1
	bp = 134217728
	if bo < bp {
		goto aE
	}
	am = bp
aF:
	if al < am {
		goto aG
	}
	bq = al
aH:
	an = bq
aD:
	br = 134217728
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if uint64(bs) < uint64(br) {
		goto aI
	}
	G = 0
aJ:
	bt = 1048576
	if uint64(bt) < uint64(G) {
		goto aK
	}
	bu = bt
aL:
	if uint64(G) < uint64(an) {
		goto aM
	}
	bv = an
aN:
	if bn < bv {
		goto aO
	}
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	Fn3739(m, bn)
	a = m.M
aO:
	if uint32(p) < 8193 {
		goto aP
	}
	ct = Fn3740(m, p, aX)
	a = m.M
	aZ = ct
	goto C
aE:
	am = bo
	goto aF
aG:
	bq = am
	goto aH
aI:
	G = int64(uint64(br-bs) >> 2)
	goto aJ
aK:
	bu = G
	goto aL
aM:
	bv = bu
	goto aN
aP:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[40]))))
	cu = Fn3738(m, aa)
	a = m.M
	if cu == 0 {
		goto aB
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[8]))))
	ab = aa * 12
	B = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	if uint32(cv) <= uint32(B) {
		p = aY
		goto B
	}
	goto aC
j:
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dQ) == 73816 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 36
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = bH
	bx = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = by
	Fn1788(m, b+560, b+352, b+336, 132808088)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ac&-129 == 67 {
		goto e
	}
	if ac < 6 {
		goto e
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+560))
	a0 = 0
	if base.B2i32(ac != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dR) != a0) == a0 {
		goto e
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dB
	Fn1797(m, b+528, b+320, b+304)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto e
ah:
	if bw == 0 {
		goto e
	}
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dv
	cB = Fn3702(m, b+368)
	a = m.M
	if cB == 0 {
		goto e
	}
	goto j
	goto j
}
func Fn1737(m *base.Module, l0 int32) int32 {
	a := m.M
	var jF, b, c, c2, c3, jG, jH, c4, bp, jI, c5, h, jJ, c6, aM, bq int32
	var C, jK, jL, jM, jN, jO, jP, jQ, Z, c7, br, jR, jS, c8, c9, jT int32
	var jU, aN, jV, bs, da, db, dc, jW, jX, bt, dd, de, df, dg, aO, bu int32
	var jY, aP, jZ, dh, aQ, bv, bw, di, dj, dk, j0, j1, dl, dm, dn, do int32
	var dp, j2, j3, dq, bx, dr, ds, by, j4, j5, j6, dt, du, dv, dw, j7 int32
	var j8, dx, dy, bz, dz, dA, dB, j9, ka, dC, bA, kb, dD, i, kc, dE int32
	var aR, bB, D, kd, ke, kf, kg, kh, ki, kj, aa, dF, bC, kk, kl, dG int32
	var dH, km, kn, j, ko, dI, dJ, dK, kp, dL, dM, dN, bD, kq, dO, k int32
	var kr, dP, aS, bE, E, ks, kt, ku, kv, kw, kx, ky, ab, dQ, bF, kz int32
	var kA, dR, dS, kB, kC, kD, dT, dU, dV, kE, dW, dX, dY, bG, kF, dZ int32
	var l, kG, d0, aT, bH, F, kH, kI, kJ, kK, kL, kM, kN, ac, d1, bI int32
	var kO, kP, d2, d3, kQ, kR, kS, d4, d5, d6, kT, d7, d8, d9, bJ, kU int32
	var ea, n, kV, eb, aU, bK, G, kW, kX, kY, kZ, k0, k1, k2, ad, ec int32
	var bL, k3, k4, ed, ee, k5, k6, k7, ef, eg, eh, k8, k9, ei, ej, ek int32
	var la, lb, el, bM, lc, em, o, ld, en, aV, bN, H, le, lf, lg, lh int32
	var li, lj, lk, ae, eo, bO, ll, lm, ep, eq, ln, lo, lp, er, es, et int32
	var lq, eu, ev, ew, bP, lr, ex, p, ls, ey, aW, bQ, I, lt, lu, lv int32
	var lw, lx, ly, lz, af, ez, bR, lA, lB, eA, eB, lC, lD, lE, eC, eD int32
	var eE, lF, lG, J, eF, lH, bS, bT, eG, K, bU, eH, lI, eI, ag, eJ int32
	var eK, eL, eM, eN, eO, eP, lJ, eQ, eR, bV, eS, eT, eU, eV, eW, bW int32
	var lK, aX, aY, eX, aZ, L, eY, bX, bY, eZ, e0, e1, lL, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, a0, fa, bZ, b0, b1, lM, lN, a1, b2, lO, fb int32
	var a2, b3, b4, fc, fd, fe, lP, lQ, ff, fg, fh, fi, fj, lR, lS, fk int32
	var a3, fl, fm, b5, a4, b6, lT, lU, lV, fn, fo, fp, fq, lW, lX, fr int32
	var fs, b7, ft, fu, fv, fw, lY, lZ, fx, b8, l1, fy, q, l2, fz, a5 int32
	var b9, N, l3, l4, l5, l6, l7, l8, l9, ah, fA, ca, ma, mb, fB, fC int32
	var mc, md, d, me, fD, fE, fF, mf, fG, fH, fI, cb, mg, fJ, r, mh int32
	var fK, a6, cc, O, mi, mj, mk, ml, mm, mn, mo, ai, fL, cd, mp, mq int32
	var fM, fN, mr, ms, mt, fO, fP, fQ, mu, fR, fS, fT, ce, mv, fU, s int32
	var mw, fV, a7, cf, P, mx, my, mz, mA, mB, mC, mD, aj, fW, cg, mE int32
	var mF, fX, fY, mG, mH, mI, fZ, f0, f1, mJ, f2, f3, f4, ch, mK, f5 int32
	var t, mL, f6, a8, ci, Q, mM, mN, mO, mP, mQ, mR, mS, ak, f7, cj int32
	var mT, mU, f8, f9, mV, mW, mX, ga, gb, gc, mY, gd, ge, gf, ck, mZ int32
	var gg, u, m0, gh, a9, cl, R, m1, m2, m3, m4, m5, m6, m7, al, gi int32
	var cm, m8, m9, gj, gk, na, nb, nc, gl, gm, gn, nd, gp, gq, gr, cn int32
	var ne, gs, v, nf, gt, ba, co, S, ng, nh, ni, nj, nk, nl, nm, am int32
	var gu, cp, nn, no, gv, gw, np, nq, nr, gx, gy, gz, ns, gA, gB, gC int32
	var cq, nt, gD, w, nu, gE, bb, cr, T, nv, nw, nx, ny, nz, nA, nB int32
	var an, gF, cs, nC, nD, gG, gH, nE, nF, nG, gI, gJ, gK, nH, gL, gM int32
	var gN, ct, nI, gO, x, nJ, gP, bc, cu, U, nK, nL, nM, nN, nO, nP int32
	var nQ, ao, gQ, cv, nR, nS, gR, gS, nT, nU, nV, gT, gU, gV, nW, gW int32
	var gX, gY, cw, nX, gZ, y, nY, g0, bd, cx, V, nZ, n0, n1, n2, n3 int32
	var n4, n5, ap, g1, cy, n6, n7, g2, g3, n8, n9, oa, g4, g5, g6, ob int32
	var g7, g8, g9, cz, oc, ha, z, od, hb, be, cA, W, oe, of, og, oh int32
	var oi, oj, ok, aq, hc, cB, ol, om, hd, he, on, oo, op, hf, hg, hh int32
	var oq, or, hi, os, cC, cD, hj, X, cE, hk, ot, hl, ar, hm, hn, ho int32
	var hp, hq, hr, hs, ou, ht, hu, cF, hv, hw, hx, hy, hz, cG, ov, bf int32
	var bg, hA, bh, Y, hB, cH, cI, hC, hD, hE, ow, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, as, hN, cJ, cK, ox, oy, bi, cL, oz, hO, bj, cM, cN int32
	var hP, hQ, hR, oA, oB, hS, hT, hU, hV, hW, oC, oD, hX, bk, hY, hZ int32
	var cO, bl, cP, oE, oF, oG, h0, h1, h2, h3, oH, oI, h4, h5, cQ, h6 int32
	var h7, h8, h9, oJ, oK, oL, at, oM, oN, oO, oP, oQ, oR, oS, oT, ia int32
	var ib, ic, oU, oV, au, oW, oX, oY, oZ, o0, o1, o2, o3, id, ie, ig int32
	var A, ih, B, o4, f, ii, ij, ik, il, cR, im, in, o5, o6, o7, g int32
	var o8, o9, bm, io, ip, bn, iq, pa, bo, cS, cT, ir, is, it, pb, pc int32
	var iu, iv, iw, ix, iy, pd, pe, iz, cU, iA, cV, iB, iC, pf, pg, iD int32
	var iE, iF, iG, iH, ph, pi, iI, iJ, iK, cW, iL, iM, iN, e, pj, pk int32
	var pl int32
	var av, iO, pm, pn, cX, iP, iQ, po, pp, aw, iR, pq, ax, iS, pr, ay float64
	var iT, ps, az, iU, pt, aA, iV, pu, aB, iW, pv, pw, px, py, cY, iX float64
	var iY, pz, pA, aC, iZ, pB, aD, i0, pC, aE, i1, pD, aF, i2, pE, aG float64
	var i3, pF, aH, i4, pG, aI, i5, pH, aJ, i6, pI, aK, i7, pJ, aL, i8 float64
	var pK, pL, pM, pN, cZ, i9, ja, pO, pP, pQ, pR, pS, pT, pU, pV, pW float64
	var pX, pY, pZ, p0, p1, p2, c0, jb, c1, p3 float64
	var jc, p4, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq int64
	var jr, js, jt, ju, p5, p6, p7, p8, p9, qa, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jG, jT, jU, jW, j0, j2, j4, j7, j9, km, kn, kp, kB, kC, kE, kQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kR, kT, k5, k6, la, ln, lo, lq, lC, lD, lF, lH, lK, lP, lR, lT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lW, lY, mc, md, mf, mr, ms, mu, mG, mH, mJ, mV, mW, mY, na, nb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nd, np, nq, ns, nE, nF, nH, nT, nU, nW, n8, n9, ob, on, oo, oq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ov, oA, oC, oE, oH, oL, oO, oR, oV, oY, o1, pb, pd, pf, ph
	jF = m.G0
	b = jF - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	if l0|32 != 100 {
		goto as
	}
	c2 = 1
	c3 = b + 144
	jG = 0
	jH = *(*int32)(unsafe.Add(a, _consts[49]))
	c4 = (jH + c2) << 3
	bp = *(*int32)(unsafe.Add(a, _consts[50]))
	if c4 <= bp {
		goto at
	}
	if bp != 0 {
		goto au
	}
	av = float64(4096)
av:
	if base.F64_gt(av, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(av, float64(2.147483648e+09)) == 0 {
		goto u
	}
	c5 = base.I32_trunc_sat_f64_s(av)
aw:
	h = c5
ax:
	if h < c4 {
		h = h << 1
		goto ax
	}
	if uint32(h) < 8193 {
		goto ay
	}
	jJ = Fn3718(m, h, 0)
	a = m.M
	Z = jJ
d:
	c7 = 2147483647
	if uint32(Z) < uint32(c7) {
		goto az
	}
	br = c7
aA:
	iO = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto v
	}
	jR = 0
	jS = *(*int32)(unsafe.Add(a, _consts[49]))
	c8 = jS << 3
	if c8 == jR {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, c9+br, c9+base.I32_trunc_sat_f64_u(iO), c8)
v:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	jT = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(br)
	*(*int32)(unsafe.Add(a, _consts[50])) = h
at:
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(c3)+8)) = jc
	*(*int64)(unsafe.Add(a, uint32(c3))) = jc
	jU = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*int32)(unsafe.Add(a, _consts[49]))
	pm = *(*float64)(unsafe.Add(a, _consts[51]))
	bs = base.I32_trunc_sat_f64_u(pm)
	da = jV<<3 + bs
	db = 2147483647
	if uint32(da) < uint32(db) {
		goto aB
	}
	dc = db
aC:
	*(*int64)(unsafe.Add(a, uint32(aN+dc))) = 244813135920
	jW = 0
	jX = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = jX + 1
	if l0 != 68 {
		e = c2
		goto a
	}
	bt = c << 3
	dd = bt + bs
	de = 2147483647
	if uint32(dd) < uint32(de) {
		goto aD
	}
	df = de
aE:
	p4 = *(*int64)(unsafe.Add(a, uint32(aN+bs+bt)))
	*(*int64)(unsafe.Add(a, uint32(aN+df))) = p4
	dg = 1
	aO = c + dg
	*(*int32)(unsafe.Add(a, _consts[49])) = aO
	bu = 1114111
	jY = m.G0
	aP = jY - 16
	m.G0 = aP
	jZ = 0
	dh = *(*int32)(unsafe.Add(a, _consts[0]))
	pn = *(*float64)(unsafe.Add(a, _consts[51]))
	aQ = dh + c<<3
	bv = c + 1
	bw = jZ
	di = aO
	cX = pn
aF:
	dj = base.I32_trunc_sat_f64_u(cX)
	dk = *(*int32)(unsafe.Add(a, uint32(aQ+dj)))
	if dk <= bw {
		bx = di
		iQ = cX
		dr = dj
		goto aG
	}
	Fn1620(m, aP, 1)
	a = m.M
	j0 = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[49]))
	iP = *(*float64)(unsafe.Add(a, _consts[51]))
	dl = base.I32_trunc_sat_f64_u(iP)
	dm = j1<<3 + dl
	dn = 2147483647
	if uint32(dm) < uint32(dn) {
		goto aH
	}
	do = dn
aI:
	dp = dh + do
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = bw
	j2 = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[49]))
	dq = j3 + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = dq
	bx = dq
	iQ = iP
	dr = dl
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(aQ+dr+4)))
	by = ds + 1
	if bu <= ds {
		goto aJ
	}
	if bv < dg+c {
		aQ = aQ + 8
		bv = bv + 1
		bw = by
		di = bx
		cX = iQ
		goto aF
	}
aJ:
	if bu < by {
		dy = bx
		goto aK
	}
	Fn1620(m, aP, 1)
	a = m.M
	j4 = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[0]))
	j6 = *(*int32)(unsafe.Add(a, _consts[49]))
	po = *(*float64)(unsafe.Add(a, _consts[51]))
	dt = j6<<3 + base.I32_trunc_sat_f64_u(po)
	du = 2147483647
	if uint32(dt) < uint32(du) {
		goto aL
	}
	dv = du
aM:
	dw = j5 + dv
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	j7 = 0
	j8 = *(*int32)(unsafe.Add(a, _consts[49]))
	dx = j8 + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = dx
	dy = dx
aK:
	m.G0 = aP + 16
	bz = dy - aO
	dz = bz << 3
	if dz == 0 {
		goto aN
	}
	pp = *(*float64)(unsafe.Add(a, _consts[51]))
	dA = aN + base.I32_trunc_sat_f64_u(pp)
	base.MemoryCopy(m, dA+bt, dA+aO<<3, dz)
aN:
	*(*int32)(unsafe.Add(a, _consts[49])) = bz + c
	e = bz
a:
	m.G0 = b + 160
	return e
aO:
	jD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jD
	jE = 4676364789931311104
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jE
	*(*int64)(unsafe.Add(a, uint32(b))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jD
	Fn1729(m, b, b)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jB
	jC = 4676359292373172224
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jB
	Fn1729(m, b, b+48)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jz
	jA = 4673172907675877376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jz
	Fn1729(m, b, b+64)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	switch base.I32_rotl(l0+-83, int32(30)) {
	case 0, 8:
		goto aP
	case 1, 9:
		goto aQ
	default:
	}
	h9 = -1
	if l0|32 != 112 {
		e = h9
		goto a
	}
	oJ = 0
	oK = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if oK&144 == oJ {
		e = h9
		goto a
	}
	oL = 0
	at = *(*int32)(unsafe.Add(a, _consts[54]))
	oM = *(*int32)(unsafe.Add(a, _consts[55]))
	if oM <= at {
		goto x
	}
	oN = *(*int32)(unsafe.Add(a, _consts[55]))
	if oN <= at {
		ia = -1
		goto y
	}
	pQ = *(*float64)(unsafe.Add(a, _consts[56]))
	if base.F64_eq(pQ, float64(0)) != 0 {
		goto aR
	}
	oO = 0
	oP = *(*int32)(unsafe.Add(a, _consts[0]))
	pR = *(*float64)(unsafe.Add(a, _consts[57]))
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(oP+base.I32_trunc_sat_f64_u(pR)+at<<1)+4)))
	ib = oQ
aS:
	if ib != 123 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = at + 1
	ic = Fn1739(m)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto c
	}
	oV = 0
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	oW = *(*int32)(unsafe.Add(a, _consts[55]))
	if oW <= au {
		goto w
	}
	oX = *(*int32)(unsafe.Add(a, _consts[55]))
	if oX <= au {
		id = -1
		goto z
	}
	pT = *(*float64)(unsafe.Add(a, _consts[56]))
	if base.F64_eq(pT, float64(0)) != 0 {
		goto aT
	}
	oY = 0
	oZ = *(*int32)(unsafe.Add(a, _consts[0]))
	pU = *(*float64)(unsafe.Add(a, _consts[57]))
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(oZ+base.I32_trunc_sat_f64_u(pU)+au<<1)+4)))
	ie = o0
aU:
	if ie != 125 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = au + 1
	if l0 != 80 {
		e = ic
		goto a
	}
	jt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jt
	p5 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p5
	p6 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p6
	ig = 32
	A = b + ig
	ih = 16
	B = b + ih
	o4 = m.G0
	f = o4 - ig
	m.G0 = f
	p7 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = qa
	ii = Fn3823(m, f+ih, f)
	a = m.M
	if ii != 2 {
		g = ii
		goto b
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	if jv != 2 {
		jw = jv
		goto aV
	}
	pW = *(*float64)(unsafe.Add(a, uint32(A)))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pW))
	jw = 1
aV:
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	if jx != 2 {
		jy = jx
		goto aW
	}
	pX = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pX))
	jy = 1
aW:
	ij = base.I32_wrap_i64(jy)
	ik = base.I32_wrap_i64(jw)
	if ik&-129 != 67 {
		goto A
	}
	if ij != 1 {
		goto A
	}
	pY = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_eq(pY, float64(0)) != 0 {
		goto aX
	}
	g = 0
b:
	m.G0 = f + 32
	if g == 0 {
		goto aO
	}
	o8 = 0
	o9 = m.G0
	bm = o9 - 16
	m.G0 = bm
	io = Fn1734(m, c, ic)
	a = m.M
	ip = io + c
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	iq = *(*int32)(unsafe.Add(a, _consts[49]))
	if io < 1 {
		iC = o8
		goto B
	}
	pa = 0
	p2 = *(*float64)(unsafe.Add(a, _consts[51]))
	bo = bn + c<<3
	cS = pa
	cT = c + 1
	c0 = p2
	ir = iq
aY:
	is = base.I32_trunc_sat_f64_u(c0)
	it = *(*int32)(unsafe.Add(a, uint32(bo+is)))
	if it <= cS {
		c1 = c0
		cU = ir
		iA = is
		goto aZ
	}
	Fn1620(m, bm, 1)
	a = m.M
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[49]))
	jb = *(*float64)(unsafe.Add(a, _consts[51]))
	iu = base.I32_trunc_sat_f64_u(jb)
	iv = pc<<3 + iu
	iw = 2147483647
	if uint32(iv) < uint32(iw) {
		goto a0
	}
	ix = iw
a1:
	iy = bn + ix
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = it + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = cS
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[49]))
	iz = pe + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = iz
	c1 = jb
	cU = iz
	iA = iu
aZ:
	cV = *(*int32)(unsafe.Add(a, uint32(bo+iA+4)))
	iB = cV + 1
	if 1114110 < cV {
		goto a2
	}
	if cT < ip {
		bo = bo + 8
		cS = iB
		cT = cT + 1
		c0 = c1
		ir = cU
		goto aY
	}
a2:
	if cV < 1114111 {
		iC = iB
		goto B
	}
	iJ = base.I32_trunc_sat_f64_u(c1)
	iK = cU
a3:
	cW = iK - iq
	iL = cW << 3
	if iL == 0 {
		goto a4
	}
	iM = bn + iJ
	iN = 3
	base.MemoryCopy(m, iM+c<<(uint(iN)%32), iM+ip<<(uint(iN)%32), iL)
a4:
	*(*int32)(unsafe.Add(a, _consts[49])) = cW + c
	m.G0 = bm + 16
	e = cW
	goto a
u:
	jI = Fn3705(m, av)
	a = m.M
	c5 = jI
	goto aw
au:
	av = base.F64_convert_i32_s(bp)
	goto av
ay:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[40]))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[8]))))
	bq = c6 * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[9])))
	jK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[10])))
	if uint32(jK) <= uint32(C) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[9]))) = C + aM
	jL = 0
	jM = *(*int32)(unsafe.Add(a, _consts[11]))
	jN = 254
	*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(C)>>4)))) = uint8(jN)
	if aM == jL {
		Z = C
		goto d
	}
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, jP+C, jO, aM)
	Z = C
	goto d
a5:
	jQ = Fn3718(m, aM, 0)
	a = m.M
	Z = jQ
	goto d
az:
	br = Z
	goto aA
aB:
	dc = da
	goto aC
aD:
	df = dd
	goto aE
aH:
	do = dm
	goto aI
aL:
	dv = dt
	goto aM
aP:
	fw = b + 144
	lY = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[49]))
	fx = (lZ + 1) << 3
	b8 = *(*int32)(unsafe.Add(a, _consts[50]))
	if fx <= b8 {
		goto a6
	}
	if b8 != 0 {
		goto a7
	}
	aC = float64(4096)
a8:
	if base.F64_gt(aC, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(aC, float64(2.147483648e+09)) == 0 {
		goto C
	}
	fy = base.I32_trunc_sat_f64_s(aC)
a9:
	q = fy
ba:
	if q < fx {
		q = q << 1
		goto ba
	}
	if uint32(q) < 8193 {
		goto bb
	}
	l2 = Fn3718(m, q, 0)
	a = m.M
	ah = l2
e:
	fA = 2147483647
	if uint32(ah) < uint32(fA) {
		goto bc
	}
	ca = fA
bd:
	iZ = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iZ, float64(0)) != 0 {
		goto D
	}
	ma = 0
	mb = *(*int32)(unsafe.Add(a, _consts[49]))
	fB = mb << 3
	if fB == ma {
		goto D
	}
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fC+ca, fC+base.I32_trunc_sat_f64_u(iZ), fB)
D:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	mc = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(ca)
	*(*int32)(unsafe.Add(a, _consts[50])) = q
a6:
	jj = 0
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = jj
	*(*int64)(unsafe.Add(a, uint32(fw))) = jj
	md = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	me = *(*int32)(unsafe.Add(a, _consts[49]))
	pB = *(*float64)(unsafe.Add(a, _consts[51]))
	fD = me<<3 + base.I32_trunc_sat_f64_u(pB)
	fE = 2147483647
	if uint32(fD) < uint32(fE) {
		goto be
	}
	fF = fE
bf:
	*(*int64)(unsafe.Add(a, uint32(d+fF))) = 55834574857
	mf = 0
	fG = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = fG + 1
	fH = b + 144
	fI = (fG + 2) << 3
	cb = *(*int32)(unsafe.Add(a, _consts[50]))
	if fI <= cb {
		goto bg
	}
	if cb != 0 {
		goto bh
	}
	aD = float64(4096)
bi:
	if base.F64_gt(aD, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aD, float64(2.147483648e+09)) == 0 {
		goto E
	}
	fJ = base.I32_trunc_sat_f64_s(aD)
bj:
	r = fJ
bk:
	if r < fI {
		r = r << 1
		goto bk
	}
	if uint32(r) < 8193 {
		goto bl
	}
	mh = Fn3718(m, r, 0)
	a = m.M
	ai = mh
f:
	fL = 2147483647
	if uint32(ai) < uint32(fL) {
		goto bm
	}
	cd = fL
bn:
	i0 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i0, float64(0)) != 0 {
		goto F
	}
	mp = 0
	mq = *(*int32)(unsafe.Add(a, _consts[49]))
	fM = mq << 3
	if fM == mp {
		goto F
	}
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fN+cd, fN+base.I32_trunc_sat_f64_u(i0), fM)
F:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	mr = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cd)
	*(*int32)(unsafe.Add(a, _consts[50])) = r
bg:
	jk = 0
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = jk
	*(*int64)(unsafe.Add(a, uint32(fH))) = jk
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[49]))
	pC = *(*float64)(unsafe.Add(a, _consts[51]))
	fO = mt<<3 + base.I32_trunc_sat_f64_u(pC)
	fP = 2147483647
	if uint32(fO) < uint32(fP) {
		goto bo
	}
	fQ = fP
bp:
	*(*int64)(unsafe.Add(a, uint32(d+fQ))) = 137438953504
	mu = 0
	fR = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = fR + 1
	fS = b + 144
	fT = (fR + 2) << 3
	ce = *(*int32)(unsafe.Add(a, _consts[50]))
	if fT <= ce {
		goto bq
	}
	if ce != 0 {
		goto br
	}
	aE = float64(4096)
bs:
	if base.F64_gt(aE, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aE, float64(2.147483648e+09)) == 0 {
		goto G
	}
	fU = base.I32_trunc_sat_f64_s(aE)
bt:
	s = fU
bu:
	if s < fT {
		s = s << 1
		goto bu
	}
	if uint32(s) < 8193 {
		goto bv
	}
	mw = Fn3718(m, s, 0)
	a = m.M
	aj = mw
g:
	fW = 2147483647
	if uint32(aj) < uint32(fW) {
		goto bw
	}
	cg = fW
bx:
	i1 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto H
	}
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[49]))
	fX = mF << 3
	if fX == mE {
		goto H
	}
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, fY+cg, fY+base.I32_trunc_sat_f64_u(i1), fX)
H:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	mG = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cg)
	*(*int32)(unsafe.Add(a, _consts[50])) = s
bq:
	jl = 0
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = jl
	*(*int64)(unsafe.Add(a, uint32(fS))) = jl
	mH = 0
	mI = *(*int32)(unsafe.Add(a, _consts[49]))
	pD = *(*float64)(unsafe.Add(a, _consts[51]))
	fZ = mI<<3 + base.I32_trunc_sat_f64_u(pD)
	f0 = 2147483647
	if uint32(fZ) < uint32(f0) {
		goto by
	}
	f1 = f0
bz:
	*(*int64)(unsafe.Add(a, uint32(d+f1))) = 687194767520
	mJ = 0
	f2 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = f2 + 1
	f3 = b + 144
	f4 = (f2 + 2) << 3
	ch = *(*int32)(unsafe.Add(a, _consts[50]))
	if f4 <= ch {
		goto bA
	}
	if ch != 0 {
		goto bB
	}
	aF = float64(4096)
bC:
	if base.F64_gt(aF, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(aF, float64(2.147483648e+09)) == 0 {
		goto I
	}
	f5 = base.I32_trunc_sat_f64_s(aF)
bD:
	t = f5
bE:
	if t < f4 {
		t = t << 1
		goto bE
	}
	if uint32(t) < 8193 {
		goto bF
	}
	mL = Fn3718(m, t, 0)
	a = m.M
	ak = mL
h:
	f7 = 2147483647
	if uint32(ak) < uint32(f7) {
		goto bG
	}
	cj = f7
bH:
	i2 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i2, float64(0)) != 0 {
		goto J
	}
	mT = 0
	mU = *(*int32)(unsafe.Add(a, _consts[49]))
	f8 = mU << 3
	if f8 == mT {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, f9+cj, f9+base.I32_trunc_sat_f64_u(i2), f8)
J:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	mV = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cj)
	*(*int32)(unsafe.Add(a, _consts[50])) = t
bA:
	jm = 0
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = jm
	*(*int64)(unsafe.Add(a, uint32(f3))) = jm
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[49]))
	pE = *(*float64)(unsafe.Add(a, _consts[51]))
	ga = mX<<3 + base.I32_trunc_sat_f64_u(pE)
	gb = 2147483647
	if uint32(ga) < uint32(gb) {
		goto bI
	}
	gc = gb
bJ:
	*(*int64)(unsafe.Add(a, uint32(d+gc))) = 24739011630720
	mY = 0
	gd = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = gd + 1
	ge = b + 144
	gf = (gd + 2) << 3
	ck = *(*int32)(unsafe.Add(a, _consts[50]))
	if gf <= ck {
		goto bK
	}
	if ck != 0 {
		goto bL
	}
	aG = float64(4096)
bM:
	if base.F64_gt(aG, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(aG, float64(2.147483648e+09)) == 0 {
		goto K
	}
	gg = base.I32_trunc_sat_f64_s(aG)
bN:
	u = gg
bO:
	if u < gf {
		u = u << 1
		goto bO
	}
	if uint32(u) < 8193 {
		goto bP
	}
	m0 = Fn3718(m, u, 0)
	a = m.M
	al = m0
i:
	gi = 2147483647
	if uint32(al) < uint32(gi) {
		goto bQ
	}
	cm = gi
bR:
	i3 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i3, float64(0)) != 0 {
		goto L
	}
	m8 = 0
	m9 = *(*int32)(unsafe.Add(a, _consts[49]))
	gj = m9 << 3
	if gj == m8 {
		goto L
	}
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gk+cm, gk+base.I32_trunc_sat_f64_u(i3), gj)
L:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	na = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cm)
	*(*int32)(unsafe.Add(a, _consts[50])) = u
bK:
	jn = 0
	*(*int64)(unsafe.Add(a, uint32(ge)+8)) = jn
	*(*int64)(unsafe.Add(a, uint32(ge))) = jn
	nb = 0
	nc = *(*int32)(unsafe.Add(a, _consts[49]))
	pF = *(*float64)(unsafe.Add(a, _consts[51]))
	gl = nc<<3 + base.I32_trunc_sat_f64_u(pF)
	gm = 2147483647
	if uint32(gl) < uint32(gm) {
		goto bS
	}
	gn = gm
bT:
	*(*int64)(unsafe.Add(a, uint32(d+gn))) = 35227321769984
	nd = 0
	gp = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = gp + 1
	gq = b + 144
	gr = (gp + 2) << 3
	cn = *(*int32)(unsafe.Add(a, _consts[50]))
	if gr <= cn {
		goto bU
	}
	if cn != 0 {
		goto bV
	}
	aH = float64(4096)
bW:
	if base.F64_gt(aH, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(aH, float64(2.147483648e+09)) == 0 {
		goto M
	}
	gs = base.I32_trunc_sat_f64_s(aH)
bX:
	v = gs
bY:
	if v < gr {
		v = v << 1
		goto bY
	}
	if uint32(v) < 8193 {
		goto bZ
	}
	nf = Fn3718(m, v, 0)
	a = m.M
	am = nf
j:
	gu = 2147483647
	if uint32(am) < uint32(gu) {
		goto b0
	}
	cp = gu
b1:
	i4 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i4, float64(0)) != 0 {
		goto N
	}
	nn = 0
	no = *(*int32)(unsafe.Add(a, _consts[49]))
	gv = no << 3
	if gv == nn {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gw+cp, gw+base.I32_trunc_sat_f64_u(i4), gv)
N:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	np = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cp)
	*(*int32)(unsafe.Add(a, _consts[50])) = v
bU:
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(gq)+8)) = jo
	*(*int64)(unsafe.Add(a, uint32(gq))) = jo
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[49]))
	pG = *(*float64)(unsafe.Add(a, _consts[51]))
	gx = nr<<3 + base.I32_trunc_sat_f64_u(pG)
	gy = 2147483647
	if uint32(gx) < uint32(gy) {
		goto b2
	}
	gz = gy
b3:
	*(*int64)(unsafe.Add(a, uint32(d+gz))) = 35360465756200
	ns = 0
	gA = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = gA + 1
	gB = b + 144
	gC = (gA + 2) << 3
	cq = *(*int32)(unsafe.Add(a, _consts[50]))
	if gC <= cq {
		goto b4
	}
	if cq != 0 {
		goto b5
	}
	aI = float64(4096)
b6:
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto O
	}
	gD = base.I32_trunc_sat_f64_s(aI)
b7:
	w = gD
b8:
	if w < gC {
		w = w << 1
		goto b8
	}
	if uint32(w) < 8193 {
		goto b9
	}
	nu = Fn3718(m, w, 0)
	a = m.M
	an = nu
k:
	gF = 2147483647
	if uint32(an) < uint32(gF) {
		goto ca
	}
	cs = gF
cb:
	i5 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i5, float64(0)) != 0 {
		goto P
	}
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[49]))
	gG = nD << 3
	if gG == nC {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gH+cs, gH+base.I32_trunc_sat_f64_u(i5), gG)
P:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	nE = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cs)
	*(*int32)(unsafe.Add(a, _consts[50])) = w
b4:
	jp = 0
	*(*int64)(unsafe.Add(a, uint32(gB)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(gB))) = jp
	nF = 0
	nG = *(*int32)(unsafe.Add(a, _consts[49]))
	pH = *(*float64)(unsafe.Add(a, _consts[51]))
	gI = nG<<3 + base.I32_trunc_sat_f64_u(pH)
	gJ = 2147483647
	if uint32(gI) < uint32(gJ) {
		goto cc
	}
	gK = gJ
cd:
	*(*int64)(unsafe.Add(a, uint32(d+gK))) = 35386235559983
	nH = 0
	gL = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = gL + 1
	gM = b + 144
	gN = (gL + 2) << 3
	ct = *(*int32)(unsafe.Add(a, _consts[50]))
	if gN <= ct {
		goto ce
	}
	if ct != 0 {
		goto cf
	}
	aJ = float64(4096)
cg:
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	gO = base.I32_trunc_sat_f64_s(aJ)
ch:
	x = gO
ci:
	if x < gN {
		x = x << 1
		goto ci
	}
	if uint32(x) < 8193 {
		goto cj
	}
	nJ = Fn3718(m, x, 0)
	a = m.M
	ao = nJ
l:
	gQ = 2147483647
	if uint32(ao) < uint32(gQ) {
		goto ck
	}
	cv = gQ
cl:
	i6 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i6, float64(0)) != 0 {
		goto R
	}
	nR = 0
	nS = *(*int32)(unsafe.Add(a, _consts[49]))
	gR = nS << 3
	if gR == nR {
		goto R
	}
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, gS+cv, gS+base.I32_trunc_sat_f64_u(i6), gR)
R:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	nT = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cv)
	*(*int32)(unsafe.Add(a, _consts[50])) = x
ce:
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(gM)+8)) = jq
	*(*int64)(unsafe.Add(a, uint32(gM))) = jq
	nU = 0
	nV = *(*int32)(unsafe.Add(a, _consts[49]))
	pI = *(*float64)(unsafe.Add(a, _consts[51]))
	gT = nV<<3 + base.I32_trunc_sat_f64_u(pI)
	gU = 2147483647
	if uint32(gT) < uint32(gU) {
		goto cm
	}
	gV = gU
cn:
	*(*int64)(unsafe.Add(a, uint32(d+gV))) = 35592393990239
	nW = 0
	gW = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = gW + 1
	gX = b + 144
	gY = (gW + 2) << 3
	cw = *(*int32)(unsafe.Add(a, _consts[50]))
	if gY <= cw {
		goto co
	}
	if cw != 0 {
		goto cp
	}
	aK = float64(4096)
cq:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto S
	}
	gZ = base.I32_trunc_sat_f64_s(aK)
cr:
	y = gZ
cs:
	if y < gY {
		y = y << 1
		goto cs
	}
	if uint32(y) < 8193 {
		goto ct
	}
	nY = Fn3718(m, y, 0)
	a = m.M
	ap = nY
m:
	g1 = 2147483647
	if uint32(ap) < uint32(g1) {
		goto cu
	}
	cy = g1
cv:
	i7 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i7, float64(0)) != 0 {
		goto T
	}
	n6 = 0
	n7 = *(*int32)(unsafe.Add(a, _consts[49]))
	g2 = n7 << 3
	if g2 == n6 {
		goto T
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, g3+cy, g3+base.I32_trunc_sat_f64_u(i7), g2)
T:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	n8 = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cy)
	*(*int32)(unsafe.Add(a, _consts[50])) = y
co:
	jr = 0
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = jr
	*(*int64)(unsafe.Add(a, uint32(gX))) = jr
	n9 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[49]))
	pJ = *(*float64)(unsafe.Add(a, _consts[51]))
	g4 = oa<<3 + base.I32_trunc_sat_f64_u(pJ)
	g5 = 2147483647
	if uint32(g4) < uint32(g5) {
		goto cw
	}
	g6 = g5
cx:
	*(*int64)(unsafe.Add(a, uint32(d+g6))) = 52776558145536
	ob = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = g7 + 1
	g8 = b + 144
	g9 = (g7 + 2) << 3
	cz = *(*int32)(unsafe.Add(a, _consts[50]))
	if g9 <= cz {
		goto cy
	}
	if cz != 0 {
		goto cz
	}
	aL = float64(4096)
cA:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto U
	}
	ha = base.I32_trunc_sat_f64_s(aL)
cB:
	z = ha
cC:
	if z < g9 {
		z = z << 1
		goto cC
	}
	if uint32(z) < 8193 {
		goto cD
	}
	od = Fn3718(m, z, 0)
	a = m.M
	aq = od
n:
	hc = 2147483647
	if uint32(aq) < uint32(hc) {
		goto cE
	}
	cB = hc
cF:
	i8 = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(i8, float64(0)) != 0 {
		goto V
	}
	ol = 0
	om = *(*int32)(unsafe.Add(a, _consts[49]))
	hd = om << 3
	if hd == ol {
		goto V
	}
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, he+cB, he+base.I32_trunc_sat_f64_u(i8), hd)
V:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	on = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(cB)
	*(*int32)(unsafe.Add(a, _consts[50])) = z
cy:
	js = 0
	*(*int64)(unsafe.Add(a, uint32(g8)+8)) = js
	*(*int64)(unsafe.Add(a, uint32(g8))) = js
	oo = 0
	op = *(*int32)(unsafe.Add(a, _consts[49]))
	pK = *(*float64)(unsafe.Add(a, _consts[51]))
	hf = op<<3 + base.I32_trunc_sat_f64_u(pK)
	hg = 2147483647
	if uint32(hf) < uint32(hg) {
		goto cG
	}
	hh = hg
cH:
	*(*int64)(unsafe.Add(a, uint32(d+hh))) = 280371170180863
	oq = 0
	or = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = or + 1
	if l0 != 83 {
		e = 10
		goto a
	}
	hi = 10 + c
	os = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	pL = *(*float64)(unsafe.Add(a, _consts[51]))
	cD = base.I32_trunc_sat_f64_u(pL)
	hj = cC + cD
	X = c + 1
cI:
	cE = X << 3
	hk = hj + cE
	ot = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	if X <= c {
		cF = cE
		goto W
	}
	ar = cE
	hm = X + -1
cJ:
	hn = hj + ar
	ho = *(*int32)(unsafe.Add(a, uint32(hn+-8)))
	if ho <= hl {
		cF = ar
		goto W
	}
	hp = cD + ar
	hq = 2147483647
	if uint32(hp) < uint32(hq) {
		goto cK
	}
	hr = hq
cL:
	hs = cC + hr
	ou = *(*int32)(unsafe.Add(a, uint32(hn+-4)))
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = ou
	*(*int32)(unsafe.Add(a, uint32(hs))) = ho
	ht = ar + -8
	hu = hm + -1
	if c <= hu {
		ar = ht
		hm = hu
		goto cJ
	}
	cF = ht
W:
	hv = cF + cD
	hw = 2147483647
	if uint32(hv) < uint32(hw) {
		goto cM
	}
	hx = hw
cN:
	hy = cC + hx
	*(*int32)(unsafe.Add(a, uint32(hy)+4)) = ot
	*(*int32)(unsafe.Add(a, uint32(hy))) = hl
	hz = X + 1
	if hz < X {
		goto cO
	}
	cG = hz
cP:
	if cG < hi {
		X = cG
		goto cI
	}
	ov = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	pM = *(*float64)(unsafe.Add(a, _consts[51]))
	bg = base.I32_trunc_sat_f64_u(pM)
	hA = bf + bg
	bh = bf + (bg + c<<3)
	Y = c
	hB = c
cQ:
	cH = Y << 3
	cI = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if Y <= c {
		goto X
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hA+cH+-4)))
	if hD+1 < hC {
		goto X
	}
	if cI <= hD {
		as = Y
		goto Y
	}
	hE = cH + -8
	ow = *(*int32)(unsafe.Add(a, uint32(hA+hE)))
	hF = hE + bg
	hG = 2147483647
	if uint32(hF) < uint32(hG) {
		goto cR
	}
	hH = hG
cS:
	hI = bf + hH
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hI))) = ow
	as = Y
Y:
	hN = hB + 1
	if hN < hi {
		bh = bh + 8
		Y = as
		hB = hN
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = as
	cJ = as - c
	cK = 1114111
	ox = 0
	oy = m.G0
	bi = oy - 16
	m.G0 = bi
	cL = *(*int32)(unsafe.Add(a, _consts[49]))
	if cJ < 1 {
		bl = ox
		cP = cL
		goto Z
	}
	oz = 0
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	pN = *(*float64)(unsafe.Add(a, _consts[51]))
	bj = hO + c<<3
	cM = c + 1
	cN = oz
	hP = cL
	cZ = pN
cT:
	hQ = base.I32_trunc_sat_f64_u(cZ)
	hR = *(*int32)(unsafe.Add(a, uint32(bj+hQ)))
	if hR <= cN {
		bk = hP
		ja = cZ
		hY = hQ
		goto cU
	}
	Fn1620(m, bi, 1)
	a = m.M
	oA = 0
	oB = *(*int32)(unsafe.Add(a, _consts[49]))
	i9 = *(*float64)(unsafe.Add(a, _consts[51]))
	hS = base.I32_trunc_sat_f64_u(i9)
	hT = oB<<3 + hS
	hU = 2147483647
	if uint32(hT) < uint32(hU) {
		goto cV
	}
	hV = hU
cW:
	hW = hO + hV
	*(*int32)(unsafe.Add(a, uint32(hW)+4)) = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = cN
	oC = 0
	oD = *(*int32)(unsafe.Add(a, _consts[49]))
	hX = oD + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = hX
	bk = hX
	ja = i9
	hY = hS
cU:
	hZ = *(*int32)(unsafe.Add(a, uint32(bj+hY+4)))
	cO = hZ + 1
	if cK <= hZ {
		bl = cO
		cP = bk
		goto Z
	}
	if cM < cJ+c {
		bj = bj + 8
		cM = cM + 1
		cN = cO
		hP = bk
		cZ = ja
		goto cT
	}
	bl = cO
	cP = bk
Z:
	if cK < bl {
		h5 = cP
		goto cX
	}
	Fn1620(m, bi, 1)
	a = m.M
	oE = 0
	oF = *(*int32)(unsafe.Add(a, _consts[0]))
	oG = *(*int32)(unsafe.Add(a, _consts[49]))
	pO = *(*float64)(unsafe.Add(a, _consts[51]))
	h0 = oG<<3 + base.I32_trunc_sat_f64_u(pO)
	h1 = 2147483647
	if uint32(h0) < uint32(h1) {
		goto cY
	}
	h2 = h1
cZ:
	h3 = oF + h2
	*(*int32)(unsafe.Add(a, uint32(h3)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(h3))) = bl
	oH = 0
	oI = *(*int32)(unsafe.Add(a, _consts[49]))
	h4 = oI + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = h4
	h5 = h4
cX:
	m.G0 = bi + 16
	cQ = h5 - cL
	h6 = cQ << 3
	if h6 == 0 {
		goto c0
	}
	pP = *(*float64)(unsafe.Add(a, _consts[51]))
	h7 = d + base.I32_trunc_sat_f64_u(pP)
	h8 = 3
	base.MemoryCopy(m, h7+c<<(uint(h8)%32), h7+(cJ+c)<<(uint(h8)%32), h6)
c0:
	*(*int32)(unsafe.Add(a, _consts[49])) = cQ + c
	e = cQ
	goto a
aQ:
	dB = b + 144
	j9 = 0
	ka = *(*int32)(unsafe.Add(a, _consts[49]))
	dC = (ka + 1) << 3
	bA = *(*int32)(unsafe.Add(a, _consts[50]))
	if dC <= bA {
		goto c1
	}
	if bA != 0 {
		goto c2
	}
	aw = float64(4096)
c3:
	if base.F64_gt(aw, float64(-2.147483649e+09)) == 0 {
		goto aa
	}
	if base.F64_lt(aw, float64(2.147483648e+09)) == 0 {
		goto aa
	}
	dD = base.I32_trunc_sat_f64_s(aw)
c4:
	i = dD
c5:
	if i < dC {
		i = i << 1
		goto c5
	}
	if uint32(i) < 8193 {
		goto c6
	}
	kc = Fn3718(m, i, 0)
	a = m.M
	aa = kc
o:
	dF = 2147483647
	if uint32(aa) < uint32(dF) {
		goto c7
	}
	bC = dF
c8:
	iR = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[49]))
	dG = kl << 3
	if dG == kk {
		goto ab
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dH+bC, dH+base.I32_trunc_sat_f64_u(iR), dG)
ab:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	km = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bC)
	*(*int32)(unsafe.Add(a, _consts[50])) = i
c1:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = jd
	*(*int64)(unsafe.Add(a, uint32(dB))) = jd
	kn = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ko = *(*int32)(unsafe.Add(a, _consts[49]))
	pq = *(*float64)(unsafe.Add(a, _consts[51]))
	dI = ko<<3 + base.I32_trunc_sat_f64_u(pq)
	dJ = 2147483647
	if uint32(dI) < uint32(dJ) {
		goto c9
	}
	dK = dJ
da:
	*(*int64)(unsafe.Add(a, uint32(j+dK))) = 244813135920
	kp = 0
	dL = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = dL + 1
	dM = b + 144
	dN = (dL + 2) << 3
	bD = *(*int32)(unsafe.Add(a, _consts[50]))
	if dN <= bD {
		goto db
	}
	if bD != 0 {
		goto dc
	}
	ax = float64(4096)
dd:
	if base.F64_gt(ax, float64(-2.147483649e+09)) == 0 {
		goto ac
	}
	if base.F64_lt(ax, float64(2.147483648e+09)) == 0 {
		goto ac
	}
	dO = base.I32_trunc_sat_f64_s(ax)
de:
	k = dO
df:
	if k < dN {
		k = k << 1
		goto df
	}
	if uint32(k) < 8193 {
		goto dg
	}
	kr = Fn3718(m, k, 0)
	a = m.M
	ab = kr
p:
	dQ = 2147483647
	if uint32(ab) < uint32(dQ) {
		goto dh
	}
	bF = dQ
di:
	iS = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iS, float64(0)) != 0 {
		goto ad
	}
	kz = 0
	kA = *(*int32)(unsafe.Add(a, _consts[49]))
	dR = kA << 3
	if dR == kz {
		goto ad
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, dS+bF, dS+base.I32_trunc_sat_f64_u(iS), dR)
ad:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	kB = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bF)
	*(*int32)(unsafe.Add(a, _consts[50])) = k
db:
	je = 0
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = je
	*(*int64)(unsafe.Add(a, uint32(dM))) = je
	kC = 0
	kD = *(*int32)(unsafe.Add(a, _consts[49]))
	pr = *(*float64)(unsafe.Add(a, _consts[51]))
	dT = kD<<3 + base.I32_trunc_sat_f64_u(pr)
	dU = 2147483647
	if uint32(dT) < uint32(dU) {
		goto dj
	}
	dV = dU
dk:
	*(*int64)(unsafe.Add(a, uint32(j+dV))) = 386547056705
	kE = 0
	dW = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = dW + 1
	dX = b + 144
	dY = (dW + 2) << 3
	bG = *(*int32)(unsafe.Add(a, _consts[50]))
	if dY <= bG {
		goto dl
	}
	if bG != 0 {
		goto dm
	}
	ay = float64(4096)
dn:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	dZ = base.I32_trunc_sat_f64_s(ay)
do:
	l = dZ
dp:
	if l < dY {
		l = l << 1
		goto dp
	}
	if uint32(l) < 8193 {
		goto dq
	}
	kG = Fn3718(m, l, 0)
	a = m.M
	ac = kG
q:
	d1 = 2147483647
	if uint32(ac) < uint32(d1) {
		goto dr
	}
	bI = d1
ds:
	iT = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iT, float64(0)) != 0 {
		goto af
	}
	kO = 0
	kP = *(*int32)(unsafe.Add(a, _consts[49]))
	d2 = kP << 3
	if d2 == kO {
		goto af
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, d3+bI, d3+base.I32_trunc_sat_f64_u(iT), d2)
af:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	kQ = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bI)
	*(*int32)(unsafe.Add(a, _consts[50])) = l
dl:
	jf = 0
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = jf
	*(*int64)(unsafe.Add(a, uint32(dX))) = jf
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[49]))
	ps = *(*float64)(unsafe.Add(a, _consts[51]))
	d4 = kS<<3 + base.I32_trunc_sat_f64_u(ps)
	d5 = 2147483647
	if uint32(d4) < uint32(d5) {
		goto dt
	}
	d6 = d5
du:
	*(*int64)(unsafe.Add(a, uint32(j+d6))) = 408021893215
	kT = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = d7 + 1
	d8 = b + 144
	d9 = (d7 + 2) << 3
	bJ = *(*int32)(unsafe.Add(a, _consts[50]))
	if d9 <= bJ {
		goto dv
	}
	if bJ != 0 {
		goto dw
	}
	az = float64(4096)
dx:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	ea = base.I32_trunc_sat_f64_s(az)
dy:
	n = ea
dz:
	if n < d9 {
		n = n << 1
		goto dz
	}
	if uint32(n) < 8193 {
		goto dA
	}
	kV = Fn3718(m, n, 0)
	a = m.M
	ad = kV
r:
	ec = 2147483647
	if uint32(ad) < uint32(ec) {
		goto dB
	}
	bL = ec
dC:
	iU = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iU, float64(0)) != 0 {
		goto ah
	}
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[49]))
	ed = k4 << 3
	if ed == k3 {
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, ee+bL, ee+base.I32_trunc_sat_f64_u(iU), ed)
ah:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	k5 = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bL)
	*(*int32)(unsafe.Add(a, _consts[50])) = n
dv:
	jg = 0
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = jg
	*(*int64)(unsafe.Add(a, uint32(d8))) = jg
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[49]))
	pt = *(*float64)(unsafe.Add(a, _consts[51]))
	ef = k7<<3 + base.I32_trunc_sat_f64_u(pt)
	eg = 2147483647
	if uint32(ef) < uint32(eg) {
		goto dD
	}
	eh = eg
dE:
	*(*int64)(unsafe.Add(a, uint32(j+eh))) = 523986010209
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = k9 + 1
	ei = 4
	ej = *(*int32)(unsafe.Add(a, _consts[53]))
	if ej&144 == k8 {
		J = ei
		goto ai
	}
	if ej&2 == 0 {
		J = ei
		goto ai
	}
	ek = b + 144
	la = 0
	lb = *(*int32)(unsafe.Add(a, _consts[49]))
	el = (lb + 1) << 3
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	if el <= bM {
		goto dF
	}
	if bM != 0 {
		goto dG
	}
	aA = float64(4096)
dH:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	em = base.I32_trunc_sat_f64_s(aA)
dI:
	o = em
dJ:
	if o < el {
		o = o << 1
		goto dJ
	}
	if uint32(o) < 8193 {
		goto dK
	}
	ld = Fn3718(m, o, 0)
	a = m.M
	ae = ld
s:
	eo = 2147483647
	if uint32(ae) < uint32(eo) {
		goto dL
	}
	bO = eo
dM:
	iV = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iV, float64(0)) != 0 {
		goto ak
	}
	ll = 0
	lm = *(*int32)(unsafe.Add(a, _consts[49]))
	ep = lm << 3
	if ep == ll {
		goto ak
	}
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eq+bO, eq+base.I32_trunc_sat_f64_u(iV), ep)
ak:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	ln = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bO)
	*(*int32)(unsafe.Add(a, _consts[50])) = o
dF:
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = jh
	*(*int64)(unsafe.Add(a, uint32(ek))) = jh
	lo = 0
	lp = *(*int32)(unsafe.Add(a, _consts[49]))
	pu = *(*float64)(unsafe.Add(a, _consts[51]))
	er = lp<<3 + base.I32_trunc_sat_f64_u(pu)
	es = 2147483647
	if uint32(er) < uint32(es) {
		goto dN
	}
	et = es
dO:
	*(*int64)(unsafe.Add(a, uint32(j+et))) = 1644972474751
	lq = 0
	eu = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = eu + 1
	ev = b + 144
	ew = (eu + 2) << 3
	bP = *(*int32)(unsafe.Add(a, _consts[50]))
	if ew <= bP {
		goto dP
	}
	if bP != 0 {
		goto dQ
	}
	aB = float64(4096)
dR:
	if base.F64_gt(aB, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(aB, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ex = base.I32_trunc_sat_f64_s(aB)
dS:
	p = ex
dT:
	if p < ew {
		p = p << 1
		goto dT
	}
	if uint32(p) < 8193 {
		goto dU
	}
	ls = Fn3718(m, p, 0)
	a = m.M
	af = ls
t:
	ez = 2147483647
	if uint32(af) < uint32(ez) {
		goto dV
	}
	bR = ez
dW:
	iW = *(*float64)(unsafe.Add(a, _consts[51]))
	if base.F64_eq(iW, float64(0)) != 0 {
		goto am
	}
	lA = 0
	lB = *(*int32)(unsafe.Add(a, _consts[49]))
	eA = lB << 3
	if eA == lA {
		goto am
	}
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, eB+bR, eB+base.I32_trunc_sat_f64_u(iW), eA)
am:
	*(*int64)(unsafe.Add(a, _consts[52])) = 195
	lC = 0
	*(*float64)(unsafe.Add(a, _consts[51])) = base.F64_convert_i32_u(bR)
	*(*int32)(unsafe.Add(a, _consts[50])) = p
dP:
	ji = 0
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = ji
	*(*int64)(unsafe.Add(a, uint32(ev))) = ji
	lD = 0
	lE = *(*int32)(unsafe.Add(a, _consts[49]))
	pv = *(*float64)(unsafe.Add(a, _consts[51]))
	eC = lE<<3 + base.I32_trunc_sat_f64_u(pv)
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto dX
	}
	eE = eD
dY:
	*(*int64)(unsafe.Add(a, uint32(j+eE))) = 36464272351530
	lF = 0
	lG = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = lG + 1
	J = 6
ai:
	if l0 != 87 {
		e = J
		goto a
	}
	eF = J + c
	if J < 2 {
		goto dZ
	}
	lH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	pw = *(*float64)(unsafe.Add(a, _consts[51]))
	bT = base.I32_trunc_sat_f64_u(pw)
	eG = bS + bT
	K = c + 1
d0:
	bU = K << 3
	eH = eG + bU
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if K <= c {
		bV = bU
		goto an
	}
	ag = bU
	eJ = K + -1
d1:
	eK = eG + ag
	eL = *(*int32)(unsafe.Add(a, uint32(eK+-8)))
	if eL <= eI {
		bV = ag
		goto an
	}
	eM = bT + ag
	eN = 2147483647
	if uint32(eM) < uint32(eN) {
		goto d2
	}
	eO = eN
d3:
	eP = bS + eO
	lJ = *(*int32)(unsafe.Add(a, uint32(eK+-4)))
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = lJ
	*(*int32)(unsafe.Add(a, uint32(eP))) = eL
	eQ = ag + -8
	eR = eJ + -1
	if c <= eR {
		ag = eQ
		eJ = eR
		goto d1
	}
	bV = eQ
an:
	eS = bV + bT
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto d4
	}
	eU = eT
d5:
	eV = bS + eU
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = lI
	*(*int32)(unsafe.Add(a, uint32(eV))) = eI
	eW = K + 1
	if eW < K {
		goto d6
	}
	bW = eW
d7:
	if bW < eF {
		K = bW
		goto d0
	}
dZ:
	if J < 1 {
		bZ = c
		goto d8
	}
	lK = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	px = *(*float64)(unsafe.Add(a, _consts[51]))
	aY = base.I32_trunc_sat_f64_u(px)
	eX = aX + aY
	aZ = aX + (aY + c<<3)
	L = c
	eY = c
d9:
	bX = L << 3
	bY = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if L <= c {
		goto ao
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(eX+bX+-4)))
	if e0+1 < eZ {
		goto ao
	}
	if bY <= e0 {
		a0 = L
		goto ap
	}
	e1 = bX + -8
	lL = *(*int32)(unsafe.Add(a, uint32(eX+e1)))
	e2 = e1 + aY
	e3 = 2147483647
	if uint32(e2) < uint32(e3) {
		goto ea
	}
	e4 = e3
eb:
	e5 = aX + e4
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e5))) = lL
	a0 = L
ap:
	fa = eY + 1
	if fa < eF {
		aZ = aZ + 8
		L = a0
		eY = fa
		goto d9
	}
	bZ = a0
d8:
	*(*int32)(unsafe.Add(a, _consts[49])) = bZ
	b0 = bZ - c
	b1 = 1114111
	lM = 0
	lN = m.G0
	a1 = lN - 16
	m.G0 = a1
	b2 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b0 < 1 {
		a4 = lM
		b6 = b2
		goto aq
	}
	lO = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	py = *(*float64)(unsafe.Add(a, _consts[51]))
	a2 = fb + c<<3
	b3 = c + 1
	b4 = lO
	fc = b2
	cY = py
ec:
	fd = base.I32_trunc_sat_f64_u(cY)
	fe = *(*int32)(unsafe.Add(a, uint32(a2+fd)))
	if fe <= b4 {
		a3 = fc
		iY = cY
		fl = fd
		goto ed
	}
	Fn1620(m, a1, 1)
	a = m.M
	lP = 0
	lQ = *(*int32)(unsafe.Add(a, _consts[49]))
	iX = *(*float64)(unsafe.Add(a, _consts[51]))
	ff = base.I32_trunc_sat_f64_u(iX)
	fg = lQ<<3 + ff
	fh = 2147483647
	if uint32(fg) < uint32(fh) {
		goto ee
	}
	fi = fh
ef:
	fj = fb + fi
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fe + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = b4
	lR = 0
	lS = *(*int32)(unsafe.Add(a, _consts[49]))
	fk = lS + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = fk
	a3 = fk
	iY = iX
	fl = ff
ed:
	fm = *(*int32)(unsafe.Add(a, uint32(a2+fl+4)))
	b5 = fm + 1
	if b1 <= fm {
		a4 = b5
		b6 = a3
		goto aq
	}
	if b3 < b0+c {
		a2 = a2 + 8
		b3 = b3 + 1
		b4 = b5
		fc = a3
		cY = iY
		goto ec
	}
	a4 = b5
	b6 = a3
aq:
	if b1 < a4 {
		fs = b6
		goto eg
	}
	Fn1620(m, a1, 1)
	a = m.M
	lT = 0
	lU = *(*int32)(unsafe.Add(a, _consts[0]))
	lV = *(*int32)(unsafe.Add(a, _consts[49]))
	pz = *(*float64)(unsafe.Add(a, _consts[51]))
	fn = lV<<3 + base.I32_trunc_sat_f64_u(pz)
	fo = 2147483647
	if uint32(fn) < uint32(fo) {
		goto eh
	}
	fp = fo
ei:
	fq = lU + fp
	*(*int32)(unsafe.Add(a, uint32(fq)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(fq))) = a4
	lW = 0
	lX = *(*int32)(unsafe.Add(a, _consts[49]))
	fr = lX + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = fr
	fs = fr
eg:
	m.G0 = a1 + 16
	b7 = fs - b2
	ft = b7 << 3
	if ft == 0 {
		goto ej
	}
	pA = *(*float64)(unsafe.Add(a, _consts[51]))
	fu = j + base.I32_trunc_sat_f64_u(pA)
	fv = 3
	base.MemoryCopy(m, fu+c<<(uint(fv)%32), fu+(b0+c)<<(uint(fv)%32), ft)
ej:
	*(*int32)(unsafe.Add(a, _consts[49])) = b7 + c
	e = b7
	goto a
aa:
	kb = Fn3705(m, aw)
	a = m.M
	dD = kb
	goto c4
c2:
	aw = base.F64_convert_i32_s(bA)
	goto c3
c6:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[40]))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[8]))))
	bB = dE * 12
	D = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[9])))
	kd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[10])))
	if uint32(kd) <= uint32(D) {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[9]))) = D + aR
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[11]))
	kg = 254
	*(*uint8)(unsafe.Add(a, uint32(kf+int32(uint32(D)>>4)))) = uint8(kg)
	if aR == ke {
		aa = D
		goto o
	}
	kh = 0
	ki = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ki+D, kh, aR)
	aa = D
	goto o
ek:
	kj = Fn3718(m, aR, 0)
	a = m.M
	aa = kj
	goto o
c7:
	bC = aa
	goto c8
c9:
	dK = dI
	goto da
ac:
	kq = Fn3705(m, ax)
	a = m.M
	dO = kq
	goto de
dc:
	ax = base.F64_convert_i32_s(bD)
	goto dd
dg:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[40]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[8]))))
	bE = dP * 12
	E = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[9])))
	ks = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[10])))
	if uint32(ks) <= uint32(E) {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[9]))) = E + aS
	kt = 0
	ku = *(*int32)(unsafe.Add(a, _consts[11]))
	kv = 254
	*(*uint8)(unsafe.Add(a, uint32(ku+int32(uint32(E)>>4)))) = uint8(kv)
	if aS == kt {
		ab = E
		goto p
	}
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kx+E, kw, aS)
	ab = E
	goto p
el:
	ky = Fn3718(m, aS, 0)
	a = m.M
	ab = ky
	goto p
dh:
	bF = ab
	goto di
dj:
	dV = dT
	goto dk
ae:
	kF = Fn3705(m, ay)
	a = m.M
	dZ = kF
	goto do
dm:
	ay = base.F64_convert_i32_s(bG)
	goto dn
dq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[40]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1)+uint32(_consts[8]))))
	bH = d0 * 12
	F = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[9])))
	kH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[10])))
	if uint32(kH) <= uint32(F) {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[9]))) = F + aT
	kI = 0
	kJ = *(*int32)(unsafe.Add(a, _consts[11]))
	kK = 254
	*(*uint8)(unsafe.Add(a, uint32(kJ+int32(uint32(F)>>4)))) = uint8(kK)
	if aT == kI {
		ac = F
		goto q
	}
	kL = 0
	kM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kM+F, kL, aT)
	ac = F
	goto q
em:
	kN = Fn3718(m, aT, 0)
	a = m.M
	ac = kN
	goto q
dr:
	bI = ac
	goto ds
dt:
	d6 = d4
	goto du
ag:
	kU = Fn3705(m, az)
	a = m.M
	ea = kU
	goto dy
dw:
	az = base.F64_convert_i32_s(bJ)
	goto dx
dA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[40]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(eb<<1)+uint32(_consts[8]))))
	bK = eb * 12
	G = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[9])))
	kW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[10])))
	if uint32(kW) <= uint32(G) {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[9]))) = G + aU
	kX = 0
	kY = *(*int32)(unsafe.Add(a, _consts[11]))
	kZ = 254
	*(*uint8)(unsafe.Add(a, uint32(kY+int32(uint32(G)>>4)))) = uint8(kZ)
	if aU == kX {
		ad = G
		goto r
	}
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, k1+G, k0, aU)
	ad = G
	goto r
en:
	k2 = Fn3718(m, aU, 0)
	a = m.M
	ad = k2
	goto r
dB:
	bL = ad
	goto dC
dD:
	eh = ef
	goto dE
aj:
	lc = Fn3705(m, aA)
	a = m.M
	em = lc
	goto dI
dG:
	aA = base.F64_convert_i32_s(bM)
	goto dH
dK:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[40]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(en<<1)+uint32(_consts[8]))))
	bN = en * 12
	H = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[9])))
	le = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[10])))
	if uint32(le) <= uint32(H) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[9]))) = H + aV
	lf = 0
	lg = *(*int32)(unsafe.Add(a, _consts[11]))
	lh = 254
	*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(H)>>4)))) = uint8(lh)
	if aV == lf {
		ae = H
		goto s
	}
	li = 0
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, lj+H, li, aV)
	ae = H
	goto s
eo:
	lk = Fn3718(m, aV, 0)
	a = m.M
	ae = lk
	goto s
dL:
	bO = ae
	goto dM
dN:
	et = er
	goto dO
al:
	lr = Fn3705(m, aB)
	a = m.M
	ex = lr
	goto dS
dQ:
	aB = base.F64_convert_i32_s(bP)
	goto dR
dU:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[40]))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[8]))))
	bQ = ey * 12
	I = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[9])))
	lt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10])))
	if uint32(lt) <= uint32(I) {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[9]))) = I + aW
	lu = 0
	lv = *(*int32)(unsafe.Add(a, _consts[11]))
	lw = 254
	*(*uint8)(unsafe.Add(a, uint32(lv+int32(uint32(I)>>4)))) = uint8(lw)
	if aW == lu {
		af = I
		goto t
	}
	lx = 0
	ly = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ly+I, lx, aW)
	af = I
	goto t
ep:
	lz = Fn3718(m, aW, 0)
	a = m.M
	af = lz
	goto t
dV:
	bR = af
	goto dW
dX:
	eE = eC
	goto dY
d2:
	eO = eM
	goto d3
d4:
	eU = eS
	goto d5
d6:
	bW = 2147483647
	goto d7
ao:
	e6 = bX + aY
	e7 = 2147483647
	if uint32(e6) < uint32(e7) {
		goto eq
	}
	e8 = e7
er:
	e9 = aX + e8
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e9))) = eZ
	a0 = L + 1
	goto ap
ea:
	e4 = e2
	goto eb
eq:
	e8 = e6
	goto er
ee:
	fi = fg
	goto ef
eh:
	fp = fn
	goto ei
C:
	l1 = Fn3705(m, aC)
	a = m.M
	fy = l1
	goto a9
a7:
	aC = base.F64_convert_i32_s(b8)
	goto a8
bb:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[40]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(fz<<1)+uint32(_consts[8]))))
	b9 = fz * 12
	N = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[9])))
	l3 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[10])))
	if uint32(l3) <= uint32(N) {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[9]))) = N + a5
	l4 = 0
	l5 = *(*int32)(unsafe.Add(a, _consts[11]))
	l6 = 254
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(N)>>4)))) = uint8(l6)
	if a5 == l4 {
		ah = N
		goto e
	}
	l7 = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, l8+N, l7, a5)
	ah = N
	goto e
es:
	l9 = Fn3718(m, a5, 0)
	a = m.M
	ah = l9
	goto e
bc:
	ca = ah
	goto bd
be:
	fF = fD
	goto bf
E:
	mg = Fn3705(m, aD)
	a = m.M
	fJ = mg
	goto bj
bh:
	aD = base.F64_convert_i32_s(cb)
	goto bi
bl:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[40]))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(fK<<1)+uint32(_consts[8]))))
	cc = fK * 12
	O = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[9])))
	mi = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[10])))
	if uint32(mi) <= uint32(O) {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[9]))) = O + a6
	mj = 0
	mk = *(*int32)(unsafe.Add(a, _consts[11]))
	ml = 254
	*(*uint8)(unsafe.Add(a, uint32(mk+int32(uint32(O)>>4)))) = uint8(ml)
	if a6 == mj {
		ai = O
		goto f
	}
	mm = 0
	mn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mn+O, mm, a6)
	ai = O
	goto f
et:
	mo = Fn3718(m, a6, 0)
	a = m.M
	ai = mo
	goto f
bm:
	cd = ai
	goto bn
bo:
	fQ = fO
	goto bp
G:
	mv = Fn3705(m, aE)
	a = m.M
	fU = mv
	goto bt
br:
	aE = base.F64_convert_i32_s(ce)
	goto bs
bv:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[40]))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fV<<1)+uint32(_consts[8]))))
	cf = fV * 12
	P = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[9])))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[10])))
	if uint32(mx) <= uint32(P) {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[9]))) = P + a7
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[11]))
	mA = 254
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(P)>>4)))) = uint8(mA)
	if a7 == my {
		aj = P
		goto g
	}
	mB = 0
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mC+P, mB, a7)
	aj = P
	goto g
eu:
	mD = Fn3718(m, a7, 0)
	a = m.M
	aj = mD
	goto g
bw:
	cg = aj
	goto bx
by:
	f1 = fZ
	goto bz
I:
	mK = Fn3705(m, aF)
	a = m.M
	f5 = mK
	goto bD
bB:
	aF = base.F64_convert_i32_s(ch)
	goto bC
bF:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[40]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f6<<1)+uint32(_consts[8]))))
	ci = f6 * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[9])))
	mM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[10])))
	if uint32(mM) <= uint32(Q) {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[9]))) = Q + a8
	mN = 0
	mO = *(*int32)(unsafe.Add(a, _consts[11]))
	mP = 254
	*(*uint8)(unsafe.Add(a, uint32(mO+int32(uint32(Q)>>4)))) = uint8(mP)
	if a8 == mN {
		ak = Q
		goto h
	}
	mQ = 0
	mR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, mR+Q, mQ, a8)
	ak = Q
	goto h
ev:
	mS = Fn3718(m, a8, 0)
	a = m.M
	ak = mS
	goto h
bG:
	cj = ak
	goto bH
bI:
	gc = ga
	goto bJ
K:
	mZ = Fn3705(m, aG)
	a = m.M
	gg = mZ
	goto bN
bL:
	aG = base.F64_convert_i32_s(ck)
	goto bM
bP:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[40]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(gh<<1)+uint32(_consts[8]))))
	cl = gh * 12
	R = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[9])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[10])))
	if uint32(m1) <= uint32(R) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[9]))) = R + a9
	m2 = 0
	m3 = *(*int32)(unsafe.Add(a, _consts[11]))
	m4 = 254
	*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(R)>>4)))) = uint8(m4)
	if a9 == m2 {
		al = R
		goto i
	}
	m5 = 0
	m6 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, m6+R, m5, a9)
	al = R
	goto i
ew:
	m7 = Fn3718(m, a9, 0)
	a = m.M
	al = m7
	goto i
bQ:
	cm = al
	goto bR
bS:
	gn = gl
	goto bT
M:
	ne = Fn3705(m, aH)
	a = m.M
	gs = ne
	goto bX
bV:
	aH = base.F64_convert_i32_s(cn)
	goto bW
bZ:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[40]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(gt<<1)+uint32(_consts[8]))))
	co = gt * 12
	S = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[9])))
	ng = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[10])))
	if uint32(ng) <= uint32(S) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[9]))) = S + ba
	nh = 0
	ni = *(*int32)(unsafe.Add(a, _consts[11]))
	nj = 254
	*(*uint8)(unsafe.Add(a, uint32(ni+int32(uint32(S)>>4)))) = uint8(nj)
	if ba == nh {
		am = S
		goto j
	}
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nl+S, nk, ba)
	am = S
	goto j
ex:
	nm = Fn3718(m, ba, 0)
	a = m.M
	am = nm
	goto j
b0:
	cp = am
	goto b1
b2:
	gz = gx
	goto b3
O:
	nt = Fn3705(m, aI)
	a = m.M
	gD = nt
	goto b7
b5:
	aI = base.F64_convert_i32_s(cq)
	goto b6
b9:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[40]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[8]))))
	cr = gE * 12
	T = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[9])))
	nv = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[10])))
	if uint32(nv) <= uint32(T) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[9]))) = T + bb
	nw = 0
	nx = *(*int32)(unsafe.Add(a, _consts[11]))
	ny = 254
	*(*uint8)(unsafe.Add(a, uint32(nx+int32(uint32(T)>>4)))) = uint8(ny)
	if bb == nw {
		an = T
		goto k
	}
	nz = 0
	nA = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nA+T, nz, bb)
	an = T
	goto k
ey:
	nB = Fn3718(m, bb, 0)
	a = m.M
	an = nB
	goto k
ca:
	cs = an
	goto cb
cc:
	gK = gI
	goto cd
Q:
	nI = Fn3705(m, aJ)
	a = m.M
	gO = nI
	goto ch
cf:
	aJ = base.F64_convert_i32_s(ct)
	goto cg
cj:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[40]))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(gP<<1)+uint32(_consts[8]))))
	cu = gP * 12
	U = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[9])))
	nK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[10])))
	if uint32(nK) <= uint32(U) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[9]))) = U + bc
	nL = 0
	nM = *(*int32)(unsafe.Add(a, _consts[11]))
	nN = 254
	*(*uint8)(unsafe.Add(a, uint32(nM+int32(uint32(U)>>4)))) = uint8(nN)
	if bc == nL {
		ao = U
		goto l
	}
	nO = 0
	nP = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, nP+U, nO, bc)
	ao = U
	goto l
ez:
	nQ = Fn3718(m, bc, 0)
	a = m.M
	ao = nQ
	goto l
ck:
	cv = ao
	goto cl
cm:
	gV = gT
	goto cn
S:
	nX = Fn3705(m, aK)
	a = m.M
	gZ = nX
	goto cr
cp:
	aK = base.F64_convert_i32_s(cw)
	goto cq
ct:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[40]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1)+uint32(_consts[8]))))
	cx = g0 * 12
	V = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[9])))
	nZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	if uint32(nZ) <= uint32(V) {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[9]))) = V + bd
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[11]))
	n2 = 254
	*(*uint8)(unsafe.Add(a, uint32(n1+int32(uint32(V)>>4)))) = uint8(n2)
	if bd == n0 {
		ap = V
		goto m
	}
	n3 = 0
	n4 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, n4+V, n3, bd)
	ap = V
	goto m
eA:
	n5 = Fn3718(m, bd, 0)
	a = m.M
	ap = n5
	goto m
cu:
	cy = ap
	goto cv
cw:
	g6 = g4
	goto cx
U:
	oc = Fn3705(m, aL)
	a = m.M
	ha = oc
	goto cB
cz:
	aL = base.F64_convert_i32_s(cz)
	goto cA
cD:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[40]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(hb<<1)+uint32(_consts[8]))))
	cA = hb * 12
	W = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	oe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[10])))
	if uint32(oe) <= uint32(W) {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9]))) = W + be
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[11]))
	oh = 254
	*(*uint8)(unsafe.Add(a, uint32(og+int32(uint32(W)>>4)))) = uint8(oh)
	if be == of {
		aq = W
		goto n
	}
	oi = 0
	oj = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, oj+W, oi, be)
	aq = W
	goto n
eB:
	ok = Fn3718(m, be, 0)
	a = m.M
	aq = ok
	goto n
cE:
	cB = aq
	goto cF
cG:
	hh = hf
	goto cH
cK:
	hr = hp
	goto cL
cM:
	hx = hv
	goto cN
cO:
	cG = 2147483647
	goto cP
X:
	hJ = cH + bg
	hK = 2147483647
	if uint32(hJ) < uint32(hK) {
		goto eC
	}
	hL = hK
eD:
	hM = bf + hL
	*(*int32)(unsafe.Add(a, uint32(hM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(hM))) = hC
	as = Y + 1
	goto Y
cR:
	hH = hF
	goto cS
eC:
	hL = hJ
	goto eD
cV:
	hV = hT
	goto cW
cY:
	h2 = h0
	goto cZ
y:
	ib = ia
	goto aS
aR:
	oR = 0
	oS = *(*int32)(unsafe.Add(a, _consts[0]))
	pS = *(*float64)(unsafe.Add(a, _consts[57]))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(oS+base.I32_trunc_sat_f64_u(pS)+at)+4)))
	ia = oT
	goto y
c:
	return 0
z:
	ie = id
	goto aU
aT:
	o1 = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[0]))
	pV = *(*float64)(unsafe.Add(a, _consts[57]))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2+base.I32_trunc_sat_f64_u(pV)+au)+4)))
	id = o3
	goto z
ar:
	o5 = 0
	o6 = *(*int32)(unsafe.Add(a, _consts[0]))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6+in)))
	g = base.B2i32(o7 == o5)
	goto b
A:
	cR = 0
	if ik != 1 {
		g = cR
		goto b
	}
	if ij&-129 != 67 {
		g = cR
		goto b
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_ne(p0, float64(0)) != 0 {
		g = cR
		goto b
	}
	p1 = *(*float64)(unsafe.Add(a, uint32(B)))
	im = base.I32_trunc_sat_f64_u(p1)
	if im != 0 {
		in = im
		goto ar
	}
	g = 1
	goto b
aX:
	pZ = *(*float64)(unsafe.Add(a, uint32(A)))
	il = base.I32_trunc_sat_f64_u(pZ)
	if il != 0 {
		in = il
		goto ar
	}
	g = 1
	goto b
B:
	Fn1620(m, bm, 1)
	a = m.M
	pf = 0
	pg = *(*int32)(unsafe.Add(a, _consts[49]))
	p3 = *(*float64)(unsafe.Add(a, _consts[51]))
	iD = base.I32_trunc_sat_f64_u(p3)
	iE = pg<<3 + iD
	iF = 2147483647
	if uint32(iE) < uint32(iF) {
		goto eE
	}
	iG = iF
eF:
	iH = bn + iG
	*(*int32)(unsafe.Add(a, uint32(iH)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(iH))) = iC
	ph = 0
	pi = *(*int32)(unsafe.Add(a, _consts[49]))
	iI = pi + 1
	*(*int32)(unsafe.Add(a, _consts[49])) = iI
	iJ = iD
	iK = iI
	goto a3
a0:
	ix = iv
	goto a1
eE:
	iG = iE
	goto eF
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, bE, bF, f, bG, bH, bI, bJ, bK, am, bL, bM, bN, bO, an, ao int64
	var bP, bQ, ap, bR, bS, bT, bU, bV, bW, l, aq, bX, bY, ar, as, bZ int64
	var b0, b1, b2, b3 int64
	var b4, b, b5, b6, v, K, at, i, w, L, au, av, aw, ax, N, ay int32
	var O, n, az, aA, aB, aC, x, P, o, aD, aE, aF, Q, R, aG, aH int32
	var aI, aJ, aK, b7, S, y, aL, aM, b8, aN, z, T, b9, aO, U, aP int32
	var aQ, p, aR, aS, g, aT, c, d, A, ca, V, q, aU, aV, aW, aX int32
	var B, aY, cb, cc, aZ, a0, r, W, cd, a1, ce, a2, a3, cf, a4, C int32
	var cg, X, Y, D, a5, a6, ch, E, Z, F, ci, a7, s, a8, a9, cj int32
	var ba, bb, ck, bc, aa, cl, cm, bd, ab, be, bf, t, bg, cn, co, ac int32
	var ad, ae, cp, bh, cq, j, cr, bi, cs, ct, cu, G, af, cv, cw, bj int32
	var bk, bl, bm, bn, H, cx, ag, ah, cy, bo, bp, cz, I, bq, cA, br int32
	var bs, cB, bt, bu, ai, cC, J, h, bv, bw, bx, aj, cD, cE, cF, cG int32
	var cH, cI, by, bz, ak, cJ, cK, bA, bB int32
	var cL, e, bC, cM, u, k, bD, cN float64
	al = 0
	b4 = m.G0
	b = b4 - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = al
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != 9 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bF
	Fn1938(m, b+288, b+224)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(cL) != 0 {
		goto g
	}
	Fn1891(m, b+240, 9)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	bC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = base.I32_wrap_i64(f)
	if v == 5 {
		g = 0
		goto h
	}
	K = base.I32_trunc_sat_f64_u(e)
	at = 2147483647
	if uint32(K) < uint32(at) {
		goto p
	}
	i = at
q:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(w+K)))
	if v != 67 {
		goto r
	}
	au = 1
	av = L << (uint(au) % 32)
	if au <= av {
		goto s
	}
	p = 374761393
f:
	aR = (int32(uint32(p)>>15) ^ p) * -2048144777
	aS = (int32(uint32(aR)>>13) ^ aR) * -1028477379
	g = int32(uint32(aS)>>16) ^ aS
h:
	aT = base.I32_trunc_sat_f64_u(bC)
	if aT == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + aT
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if A != 0 {
		goto t
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = bC
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	V = ca * 20
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = V + q
	if v != 5 {
		goto u
	}
	if V < 1 {
		goto a
	}
	aV = base.I32_trunc_sat_f64_u(e)
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto v
	}
	aX = aW
w:
	B = q
x:
	aY = c + B
	cb = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cb != aX {
		goto y
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY+18))))
	if cc&255 == 5 {
		j = B
		goto c
	}
y:
	aZ = B + 20
	if aZ < aU {
		B = aZ
		goto x
	}
a:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn1770(m, l0, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
b:
	m.G0 = b + 304
	return
r:
	S = L + i
	if L < 4 {
		z = i
		T = 374761393
		goto z
	}
	y = i
	aL = 374761393
A:
	aM = y + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(w+4+y)))
	aN = base.I32_rotl(b8*-1028477379+aL, int32(17)) * 668265263
	if y+8 <= S {
		y = aM
		aL = aN
		goto A
	}
	z = aM
	T = aN
z:
	if S == z {
		U = T
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w+z)+4))
	aO = -1
	U = base.I32_rotl(b9&int32(int64(aO<<(uint((S-z)<<3)%32))^int64(aO))*-1028477379+T, int32(17)) * 668265263
B:
	aP = (int32(uint32(U)>>15) ^ U) * -2048144777
	aQ = (int32(uint32(aP)>>13) ^ aP) * -1028477379
	g = int32(uint32(aQ)>>16) ^ aQ
	goto h
g:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn1770(m, l0, b+208, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		goto b
	}
e:
	return
p:
	i = K
	goto q
s:
	aw = av + i
	ax = 0
	N = ax
	ay = ax
	O = 374761393
	n = i + 2
C:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(w+n+2))))
	aA = int32(int64(az&255<<(uint(N)%32)) | int64(ay))
	aB = N + 8
	if aB != 32 {
		x = aB
		P = aA
		o = O
		goto D
	}
	aC = 0
	x = aC
	P = aC
	o = base.I32_rotl(aA*-1028477379+O, int32(17)) * 668265263
D:
	aD = int32(uint32(az) >> 8)
	if aD == 0 {
		Q = x
		R = P
		goto E
	}
	aE = int32(int64(aD<<(uint(x)%32)) | int64(P))
	aF = x + 8
	if aF == 32 {
		goto F
	}
	Q = aF
	R = aE
E:
	if aw <= n {
		goto G
	}
	aI = Q
	aJ = R
	aK = o
H:
	N = aI
	ay = aJ
	O = aK
	n = n + 2
	goto C
G:
	if Q == 0 {
		p = o
		goto f
	}
	p = base.I32_rotl(R*-1028477379+o, int32(17)) * 668265263
	goto f
F:
	aG = base.I32_rotl(aE*-1028477379+o, int32(17)) * 668265263
	aH = 0
	if n < aw {
		aI = aH
		aJ = aH
		aK = aG
		goto H
	}
	p = aG
	goto f
d:
	h = J + -1
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if bv != 0 {
		goto I
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = h * 20
	aj = c + bw + bx
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if cD&1 != 0 {
		goto J
	}
	bD = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if l != 58 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn3806(m, b+288, b+32)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	goto b
L:
	J = af + 1
	goto d
i:
	if ai != 0 {
		J = ai
		goto d
	}
	goto a
j:
	if base.F64_lt(k, float64(0)) != 0 {
		goto M
	}
	bt = 2147483647
N:
	if base.F64_ne(k, k) != 0 {
		goto O
	}
	bu = bt
P:
	ai = bu
	goto i
t:
	if v != 5 {
		goto Q
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bi == 0 {
		goto a
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[60]))
	cu = *(*int32)(unsafe.Add(a, uint32(c+ct+A*24)+8))
	G = cu + c + 17
	af = cs
R:
	cv = *(*int32)(unsafe.Add(a, uint32(G+-5)))
	if cv != base.I32_trunc_sat_f64_u(e) {
		goto S
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cw&255 == 5 {
		goto L
	}
S:
	bj = af + 1
	if bi != bj {
		G = G + 12
		af = bj
		goto R
	}
	goto a
c:
	if j == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = base.F64_add(base.F64_div(base.F64_convert_i32_s(j-cr), float64(20)), float64(1))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ai = base.I32_trunc_sat_f64_s(k)
	goto i
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a0&8 != 0 {
		goto T
	}
	if V < 1 {
		goto a
	}
	r = q
U:
	W = c + r
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if cd != g {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if a1 == base.I32_trunc_sat_f64_u(e) {
		j = r
		goto c
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(W+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	bL = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	ce = Fn3809(m, b+96, b+80)
	a = m.M
	if ce != 0 {
		j = r
		goto c
	}
V:
	a2 = r + 20
	if a2 < aU {
		r = a2
		goto U
	}
	goto a
v:
	aX = aV
	goto w
T:
	if a0&32 == 0 {
		goto W
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	a3 = b + 288
	cf = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	cM = *(*float64)(unsafe.Add(a, uint32(b+144)))
	C = a4 + base.I32_trunc_sat_f64_u(cM)
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = a4 + cg
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+19)))
	D = Y & 31
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	a6 = int32(1) << (uint(Y) % 32)
	if a6 < 16 {
		E = cf
		goto k
	}
	if 15 < uint32(D) {
		goto X
	}
	u = base.F64_convert_i32_u(int32(5) << (uint(D) % 32))
Y:
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto l
	}
	E = base.I32_trunc_sat_f64_s(u)
k:
	Z = int32(int64(X) + int64(int32(20)<<(uint(Y)%32)))
	if E == 0 {
		goto Z
	}
	base.MemoryFill(m, Z, int32(0), E)
Z:
	if a5 < 1 {
		goto aa
	}
	F = 0
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(X+F*20)))
	a7 = ci
ac:
	s = a7 & int32(int64(int32(2)<<(uint(D)%32))+int64(int32(-1)))
	if a6 < 32769 {
		goto ad
	}
	a8 = 2
	a9 = Z + int32(uint32(s)>>(uint(a8)%32))*20 + s<<(uint(a8)%32)&12
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cj != 0 {
		goto m
	}
	ba = F + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	aa = ba
ae:
	if aa != a5 {
		F = aa
		goto ab
	}
aa:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(a3))) = an
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = an
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	cm = cl & 223
	*(*uint8)(unsafe.Add(a, uint32(C)+4)) = uint8(cm)
W:
	bd = c + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+19)))
	be = int32(int64(bd) + int64(int32(20)<<(uint(ab)%32)))
	bf = g
af:
	t = bf & int32(int64(int32(2)<<(uint(ab)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ab)%32) < 32769 {
		goto ag
	}
	bg = 2
	cn = *(*int32)(unsafe.Add(a, uint32(be+int32(uint32(t)>>(uint(bg)%32))*20+t<<(uint(bg)%32)&12)))
	ac = cn
ah:
	if ac == 0 {
		goto a
	}
	ad = q + -20 + ac*20
	ae = c + ad
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cp != g {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh == base.I32_trunc_sat_f64_u(e) {
		j = ad
		goto c
	}
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bh)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ao
	bP = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	cq = Fn3809(m, b+128, b+112)
	a = m.M
	if cq != 0 {
		j = ad
		goto c
	}
ai:
	bf = t + 1
	goto af
l:
	ch = Fn3705(m, u)
	a = m.M
	E = ch
	goto k
X:
	u = base.F64_convert_i32_s(int32(10) << (uint(D) % 32))
	goto Y
aj:
	bc = F + 1
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(bc)
	aa = bc
	goto ae
m:
	a7 = s + 1
	goto ac
ad:
	bb = Z + s>>3*20 + s<<1&14
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if ck == 0 {
		goto aj
	}
	goto m
ag:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(be+t>>3*20+t<<1&14))))
	ac = co
	goto ah
Q:
	if A == 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[60]))
	bl = A * 24
	bm = bk + bl
	bn = c + bm
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if 11 < uint32(H) {
		goto ak
	}
	if H == 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	ag = c + cx + 8
	ah = 0
al:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cy == g {
		goto am
	}
	bo = ah + 1
	if H != bo {
		ag = ag + 12
		ah = bo
		goto al
	}
	goto a
n:
	cA = *(*int32)(unsafe.Add(a, uint32(c+bq+bl)+8))
	br = c + cA + I*12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == base.I32_trunc_sat_f64_u(e) {
		J = I
		goto d
	}
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(bs)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	cB = Fn3809(m, b+176, b+160)
	a = m.M
	if cB == 0 {
		goto a
	}
	J = I
	goto d
am:
	I = ah + 1
	bq = bk
	goto n
ak:
	bp = Fn2061(m, bm, H, g)
	a = m.M
	if bp == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[60]))
	I = bp
	bq = cz
	goto n
M:
	bt = -2147483648
	goto N
O:
	bu = 0
	goto P
an:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = c + cK
	bB = h << 3
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+h+bB&-64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	cN = *(*float64)(unsafe.Add(a, uint32(bA+bB+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = cN
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c+by+bz)))
	if ak != 0 {
		goto ao
	}
	ar = 0
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_s(ak)
	if ak != 0 {
		goto aq
	}
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
I:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[60]))
	cG = *(*int32)(unsafe.Add(a, uint32(c+cF+bv*24)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c+cG+h*12+16))))
	if cH&1 == cE {
		goto an
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = h<<3 + h&-8 + 8
	bz = cI
	goto o
J:
	by = bx + 8
	bz = bw
	goto o
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto b
ao:
	ar = 6
	goto ap
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	Fn2486(m, l0, b+64, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, aN, aO, aP, aQ, S, aR, aS, aT, aU, aV, T, aW, aX, aY, U int64
	var aZ, a0, a1, a2, a3, a4, a5, V, a6, a7, a8, a9, ba, bb, bc, W int64
	var bd, be, X, bf, bg, bh, bi, bj, bk, Y, bl, bm, bn, bo, bp, Z int64
	var bq, br, bs, bt, bu, aa, bv, bw, bx, ab, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, ac, bH, bI, bJ, n, ad, ae, bK, bL, bM, bN int64
	var bO, b, bP, o, e, F, af, ag, ah, G, p, bQ, bR, bS, f, q int32
	var ai, bT, bU, aj, ak, al, H, r, bV, bW, bX, g, s, am, bY, h int32
	var d, t, an, bZ, ao, ap, aq, I, u, b0, b1, b2, v, J, ar, as int32
	var at, w, au, b3, b4, b5, K, av, aw, ax, L, x, b6, b7, b8, i int32
	var y, ay, b9, ca, az, aA, aB, N, z, cb, cc, cd, j, A, aC, ce int32
	var aD, aE, aF, O, B, cf, cg, ch, k, C, aG, ci, cj, aH, aI, aJ int32
	var P, D, ck, cl, cm, l, E, aK, cn, co int32
	var cp, cq, Q, aL, cr, R, aM, cs, ct, cu, cv, cw float64
	c = 0
	bO = m.G0
	b = bO - 848
	m.G0 = b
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
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aO
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP != 0 {
		goto f
	}
	cp = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(cp) != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	e = o + l1
	cq = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cq
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(F)
	switch F + -67 {
	case 0:
		goto j
	case 1, 2, 3, 4:
		goto k
	case 5:
		goto l
	default:
	}
	if F == 195 {
		goto m
	}
k:
	Fn3716(m, 42, 47592)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = b + 848
	return
d:
	cv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = cv
	cw = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = cw
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ad
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	bK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	Fn3661(m, l0, b+48, b+32, b+16, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto g
m:
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aI = 72
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[8]))))
	P = aH * 12
	D = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	ck = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	if uint32(ck) <= uint32(D) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))) = D + aJ
	cl = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(D)>>4)))) = uint8(aI)
	l = D
o:
	E = o + l
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	bF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bG
	Fn3790(m, l, aK, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(l)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	Fn1719(m, b+768, b+176, b+160)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto d
f:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	Q = *(*float64)(unsafe.Add(a, uint32(d)+56))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Q
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if U != 1 {
		goto p
	}
	if t != 1 {
		goto b
	}
	if base.F64_ne(aL, Q) != 0 {
		goto b
	}
h:
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a3
	cr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cr
q:
	ao = 7
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[8]))))
	I = ap * 12
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	if uint32(b0) <= uint32(u) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9]))) = u + aq
	b1 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(u)>>4)))) = uint8(ao)
	v = u
s:
	J = h + v
	*(*int64)(unsafe.Add(a, uint32(J))) = 281474976972800
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	ar = v + 16
	as = 2147483647
	if uint32(ar) < uint32(as) {
		goto t
	}
	at = as
u:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(v)
	R = *(*float64)(unsafe.Add(a, uint32(d)+56))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = R
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V != 1 {
		goto v
	}
	if w != 1 {
		goto c
	}
	if base.F64_ne(aM, R) != 0 {
		goto c
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(l1)
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ba
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cs
w:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = W
	bd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = be
	X = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	Fn1788(m, b+752, b+464, b+448, 132808088)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bi
	Fn1797(m, b+832, b+432, b+416)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ct
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(K)
	switch K + -67 {
	case 0:
		goto x
	case 1, 2, 3, 4:
		goto y
	case 5:
		goto z
	default:
	}
	if K == 195 {
		goto A
	}
y:
	Fn3716(m, 42, 47592)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[8]))))
	H = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	if uint32(bV) <= uint32(r) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))) = r + al
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(r)>>4)))) = uint8(ak)
	g = r
C:
	s = o + g
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	Fn3790(m, g, am, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(g)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	aW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	Fn1711(m, b+768, b+80, b+64)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
l:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ag = 72
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[8]))))
	G = af * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9])))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	if uint32(bQ) <= uint32(p) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[9]))) = p + ah
	bR = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(p)>>4)))) = uint8(ag)
	f = p
E:
	q = o + f
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	Fn3790(m, f, ai, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(f)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aT
	Fn1769(m, b+768, b+128, b+112)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
D:
	bS = Fn3718(m, ah, ag)
	a = m.M
	f = bS
	goto E
a:
	return
B:
	bX = Fn3718(m, al, ak)
	a = m.M
	g = bX
	goto C
b:
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	goto q
p:
	an = base.I32_wrap_i64(U)
	if an&-129 != 67 {
		goto F
	}
	if t&127 == 67 {
		goto G
	}
F:
	if an != t {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aL) == base.I32_trunc_sat_f64_u(Q) {
		goto h
	}
	goto b
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a2
	bZ = Fn3809(m, b+528, b+512)
	a = m.M
	if bZ == 0 {
		goto b
	}
	goto h
r:
	b2 = Fn3718(m, aq, ao)
	a = m.M
	v = b2
	goto s
t:
	at = ar
	goto u
c:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	goto w
v:
	au = base.I32_wrap_i64(V)
	if au&-129 != 67 {
		goto H
	}
	if w&127 == 67 {
		goto I
	}
H:
	if au != w {
		goto c
	}
	if base.I32_trunc_sat_f64_u(aM) == base.I32_trunc_sat_f64_u(R) {
		goto i
	}
	goto c
I:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a9
	b3 = Fn3809(m, b+496, b+480)
	a = m.M
	if b3 == 0 {
		goto c
	}
	goto i
e:
	cu = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cu
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn3661(m, l0, b+256, b+240, b+224, b+208)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto g
A:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aE = 72
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[8]))))
	O = aD * 12
	B = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9])))
	cf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	if uint32(cf) <= uint32(B) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9]))) = B + aF
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(B)>>4)))) = uint8(aE)
	k = B
K:
	C = h + k
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k + 16
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	bt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	Fn3790(m, k, aG, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(k)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	bv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	Fn1719(m, b+720, b+384, b+368)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto e
x:
	az = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aA = 72
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[8]))))
	N = az * 12
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if uint32(cb) <= uint32(z) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9]))) = z + aB
	cc = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(cc+int32(uint32(z)>>4)))) = uint8(aA)
	j = z
M:
	A = h + j
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j + 16
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	bo = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bp
	Fn3790(m, j, aC, b+304)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(j)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	bq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	Fn1711(m, b+720, b+288, b+272)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto e
z:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	aw = 72
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[8]))))
	L = av * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	if uint32(b6) <= uint32(x) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9]))) = x + ax
	b7 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(x)>>4)))) = uint8(aw)
	i = x
O:
	y = h + i
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i + 16
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	bj = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	Fn3790(m, i, ay, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(i)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	bl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	Fn1769(m, b+720, b+336, b+320)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto e
N:
	b8 = Fn3718(m, ax, aw)
	a = m.M
	i = b8
	goto O
L:
	cd = Fn3718(m, aB, aA)
	a = m.M
	j = cd
	goto M
J:
	ch = Fn3718(m, aF, aE)
	a = m.M
	k = ch
	goto K
n:
	cm = Fn3718(m, aJ, aI)
	a = m.M
	l = cm
	goto o
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aF, cf, cg, ch, ci, cj, ck, cl, cm, cn, aG, W, co, cp, aH, aI int64
	var X, aJ, Y, aK, aL, C, aM, aN, aO, cq, cr, cs, aP, Z, ct, cu int64
	var aQ, aR, aa, aS, ab, aT, aU, D, aV, aW, aX, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, aY, ac, cF, cG, aZ, a0, ad, a1, ae, a2, a3 int64
	var E, a4, a5, a6, cH, cI, cJ, a7, af, cK, cL, a8, a9, ag, ba, ah int64
	var bb, bc, F, bd, be, bf, cM, bg, cN, cO, cP, bh, q, cQ, bi, cR int64
	var cS, cT, cU, cV, cW, cX, cY, bj, cZ, c0, c1, c2, c3, c4, c5, c6 int64
	var c7, c8, c9, da, db, bk, dc, dd, de, df, dg, dh, di int64
	var dj, b, bl, dk, dl, dm, dn, e, ai, f, bm, bn, bo, do, g, r int32
	var dp, dq, dr, aj, ds, bp, ak, G, dt, du, bq, dv, dw, dx, dy, br int32
	var bs, al, H, dz, dA, dB, bt, dC, h, s, dD, dE, dF, am, dG, bu int32
	var an, I, dH, dI, bv, dJ, dK, dL, dM, i, bw, bx, ao, ap, J, K int32
	var L, dN, by, dO, bz, dP, dQ, aq, ar, bA, as, at, bB, dR, bC, dS int32
	var d, j, bD, dT, N, O, t, bE, bF, u, au, bG, bH, av, bI, bJ int32
	var bK, v, bL, bM, bN, bO, dU, k, w, dV, dW, dX, aw, dY, bP, ax int32
	var P, dZ, d0, bQ, d1, d2, d3, d4, bR, bS, ay, Q, d5, d6, d7, bT int32
	var d8, l, x, d9, ea, eb, az, ec, bU, aA, R, ed, ee, bV, ef, eg int32
	var eh, ei, y, S, bW, T, ej, ek, el, bX, bY, aB, z, bZ, b0, A int32
	var b1, b2, aC, n, U, b3, em, b4, b5, en, b6, aD, b7, b8, b9, eo int32
	var ca, cb, cc, cd, ce, ep, eq, er, es, et int32
	var eu, ev, ew, V, o, c, aE, ex, p, B, ey, ez float64
	_, _, _, _, _, _, _, _, _, _, _, _ = dq, dv, dy, dE, dJ, dM, dW, d1, d4, ea, ef, ei
	aF = 0
	dj = m.G0
	b = dj - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch bl {
	case 0:
		goto v
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto w
	default:
	}
	if bl == 67 {
		goto c
	}
h:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cf&4294967167 != 67 {
		goto x
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ch
y:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cl
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dn != 195 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = base.I32_trunc_sat_f64_u(ev)
	f = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	bm = f << 1
	bn = bm + 6
	if uint32(bn) < 8193 {
		goto z
	}
	bo = 67
	do = m.G0
	g = do - 32
	m.G0 = g
	r = bn
i:
	dp = *(*int32)(unsafe.Add(a, _consts[39]))
	if dp != 0 {
		goto A
	}
	Fn3720(m)
	a = m.M
	goto i
c:
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cw&4294967167 != 67 {
		goto B
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cy
C:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cC
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ew = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = d + base.I32_trunc_sat_f64_u(ew)
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if bD != -1 {
		v = bD
		goto j
	}
	V = float64(0)
	dT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d+(dT-N)+-4)))
	if O < 0 {
		c = V
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= t {
		goto D
	}
	u = 1
d:
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if -1 < au {
		goto E
	}
	if O < N {
		c = V
		goto b
	}
	o = base.F64_floor(base.F64_div(base.F64_convert_i32_s(O-N), base.F64_convert_i32_u(u)))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	av = base.I32_trunc_sat_f64_s(o)
F:
	if av < 0 {
		c = V
		goto b
	}
	bI = av
G:
	c = base.F64_convert_i32_u(bI)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto l
	}
	v = base.I32_trunc_sat_f64_s(c)
j:
	bL = 6
	bM = v * bL
	bN = bM + bL
	if uint32(bN) < 8193 {
		goto H
	}
	bO = 195
	dU = m.G0
	k = dU - 32
	m.G0 = k
	w = bN
m:
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	if dV != 0 {
		goto I
	}
	Fn3720(m)
	a = m.M
	goto m
w:
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eu) != 0 {
		goto h
	}
	Fn3716(m, 42, 54144)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3716(m, 42, 54144)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	ci = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cj
	Fn1517(m, b+320, b+240)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto y
e:
	*(*int32)(unsafe.Add(a, uint32(e+i))) = f
	if f == 0 {
		goto n
	}
	bw = f & 3
	if uint32(f) < 4 {
		ar = 0
		goto J
	}
	bx = 0
	ao = i
	ap = ai
K:
	J = e + ao
	K = 4
	L = e + ap
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	*(*uint16)(unsafe.Add(a, uint32(J+K))) = uint16(dN)
	by = 6
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(L+5))))
	*(*uint16)(unsafe.Add(a, uint32(J+by))) = uint16(dO)
	bz = 8
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(L+by))))
	*(*uint16)(unsafe.Add(a, uint32(J+bz))) = uint16(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+7))))
	*(*uint16)(unsafe.Add(a, uint32(J+10))) = uint16(dQ)
	aq = bx + K
	if f&-4 != aq {
		bx = aq
		ao = ao + bz
		ap = ap + K
		goto K
	}
	if bw == 0 {
		goto n
	}
	ar = aq
J:
	bA = 4
	as = ar + ai + e + bA
	at = i + ar<<1 + e + bA
	bB = bw
L:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(dR)
	bC = bB + -1
	if bC != 0 {
		as = as + 1
		at = at + 2
		bB = bC
		goto L
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(i)
	goto c
z:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm+13)>>3))+uint32(_consts[40]))))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[8]))))
	al = br * 12
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	if uint32(dz) <= uint32(H) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9]))) = H + bs
	dA = *(*int32)(unsafe.Add(a, _consts[11]))
	dB = 67
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(H)>>4)))) = uint8(dB)
	i = H
	goto e
N:
	i = bq
	goto e
O:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = dw
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	cq = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cq) >> 20)
	dx = *(*int32)(unsafe.Add(a, _consts[43]))
	dy = Fn3690(m, dx, 33562026, g)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9]))) = G + bp
	du = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(G)>>4)))) = uint8(bo)
	bq = G
	goto o
A:
	dq = 0
	cm = *(*int64)(unsafe.Add(a, _consts[44]))
	cn = *(*int64)(unsafe.Add(a, _consts[45]))
	aG = cm + cn
	W = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	co = *(*int64)(unsafe.Add(a, _consts[47]))
	if co < 51 {
		Y = W
		goto Q
	}
	cp = *(*int64)(unsafe.Add(a, _consts[48]))
	aH = cp << 1
	aI = 134217728
	if aH < aI {
		goto R
	}
	X = aI
S:
	if W < X {
		goto T
	}
	aJ = W
U:
	Y = aJ
Q:
	aK = 134217728
	aL = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if uint64(aL) < uint64(aK) {
		goto V
	}
	C = 0
W:
	aM = 1048576
	if uint64(aM) < uint64(C) {
		goto X
	}
	aN = aM
Y:
	if uint64(C) < uint64(Y) {
		goto Z
	}
	aO = Y
aa:
	if aG < aO {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	Fn3739(m, aG)
	a = m.M
ab:
	if uint32(r) < 8193 {
		goto ac
	}
	dr = Fn3740(m, r, bo)
	a = m.M
	bq = dr
	goto o
R:
	X = aH
	goto S
T:
	aJ = X
	goto U
V:
	C = int64(uint64(aK-aL) >> 2)
	goto W
X:
	aN = C
	goto Y
Z:
	aO = aN
	goto aa
ac:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[40]))))
	ds = Fn3738(m, aj)
	a = m.M
	if ds == 0 {
		goto O
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[8]))))
	ak = aj * 12
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	if uint32(dt) <= uint32(G) {
		r = bp
		goto i
	}
	goto P
M:
	bt = 67
	dC = m.G0
	h = dC - 32
	m.G0 = h
	s = bs
p:
	dD = *(*int32)(unsafe.Add(a, _consts[39]))
	if dD != 0 {
		goto ad
	}
	Fn3720(m)
	a = m.M
	goto p
ae:
	i = bv
	goto e
af:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = dK
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	cv = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cv) >> 20)
	dL = *(*int32)(unsafe.Add(a, _consts[43]))
	dM = Fn3690(m, dL, 33562026, h)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9]))) = I + bu
	dI = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(I)>>4)))) = uint8(bt)
	bv = I
	goto q
ad:
	dE = 0
	cr = *(*int64)(unsafe.Add(a, _consts[44]))
	cs = *(*int64)(unsafe.Add(a, _consts[45]))
	aP = cr + cs
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	ct = *(*int64)(unsafe.Add(a, _consts[47]))
	if ct < 51 {
		ab = Z
		goto ah
	}
	cu = *(*int64)(unsafe.Add(a, _consts[48]))
	aQ = cu << 1
	aR = 134217728
	if aQ < aR {
		goto ai
	}
	aa = aR
aj:
	if Z < aa {
		goto ak
	}
	aS = Z
al:
	ab = aS
ah:
	aT = 134217728
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if uint64(aU) < uint64(aT) {
		goto am
	}
	D = 0
an:
	aV = 1048576
	if uint64(aV) < uint64(D) {
		goto ao
	}
	aW = aV
ap:
	if uint64(D) < uint64(ab) {
		goto aq
	}
	aX = ab
ar:
	if aP < aX {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	Fn3739(m, aP)
	a = m.M
as:
	if uint32(s) < 8193 {
		goto at
	}
	dF = Fn3740(m, s, bt)
	a = m.M
	bv = dF
	goto q
ai:
	aa = aQ
	goto aj
ak:
	aS = aa
	goto al
am:
	D = int64(uint64(aT-aU) >> 2)
	goto an
ao:
	aW = D
	goto ap
aq:
	aX = aW
	goto ar
at:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[40]))))
	dG = Fn3738(m, am)
	a = m.M
	if dG == 0 {
		goto af
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[8]))))
	an = am * 12
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	dH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	if uint32(dH) <= uint32(I) {
		s = bu
		goto p
	}
	goto ag
B:
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn1517(m, b+320, b+224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto C
D:
	if !(85 <= uint32(t)) {
		u = 2
		goto d
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto d
	}
	if t == 90 {
		goto au
	}
	bE = 8
av:
	if t == 89 {
		goto aw
	}
	bF = bE
ax:
	u = bF
	goto d
au:
	bE = 4
	goto av
aw:
	bF = 2
	goto ax
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ay
	}
	bG = 2147483647
az:
	if base.F64_ne(o, o) != 0 {
		goto aA
	}
	bH = bG
aB:
	av = bH
	goto F
E:
	if au*u+N <= O {
		bI = au
		goto G
	}
	c = V
	goto b
ay:
	bG = -2147483648
	goto az
aA:
	bH = 0
	goto aB
l:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aC
	}
	bJ = 2147483647
aD:
	if base.F64_ne(c, c) != 0 {
		goto aE
	}
	bK = bJ
aF:
	v = bK
	goto j
aC:
	bJ = -2147483648
	goto aD
aE:
	bK = 0
	goto aF
f:
	S = d + y
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if v < 1 {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW|128 != 195 {
		goto aH
	}
	T = 0
	aE = float64(0)
aI:
	if bW != 195 {
		goto aJ
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if ej <= T {
		B = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(j+T)+4)))
	p = base.F64_convert_i32_u(ek)
aK:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		B = p
		goto g
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		B = p
		goto g
	}
	aB = base.I32_trunc_sat_f64_s(p)
aL:
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB == 34 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(S+z)+4)) = uint8(aB)
	bZ = -1
	if bZ < z {
		goto aN
	}
	b0 = bZ
aO:
	cd = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	ce = T + 1
	if ce != v {
		T = ce
		aE = base.F64_add(aE, float64(1))
		goto aI
	}
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(y)
	bh = 4677695199000920064
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cQ
	Fn1720(m, b+288, b+176, b+160)
	a = m.M
	ey = *(*float64)(unsafe.Add(a, uint32(b)+288))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4677697398024175616
	if bi&4294967167 == 67 {
		goto aQ
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	Fn1517(m, b+320, b+144)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cU
aQ:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	Fn1720(m, b+320, b+128, b+112)
	a = m.M
	ez = *(*float64)(unsafe.Add(a, uint32(b)+320))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ez
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	if bj&4294967167 == 67 {
		goto aR
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn1517(m, b+320, b+96)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
aR:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if c5&4294967167 == 67 {
		goto aS
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	Fn1517(m, b+304, b+80)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
aS:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	Fn1720(m, b+272, b+64, b+48)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bk
	dc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 4677698497535803392
	if bk&4294967167 == 67 {
		goto aT
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	Fn1517(m, b+304, b+32)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
aT:
	df = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = di
	Fn1720(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 336
	return
H:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bM+13)>>3))+uint32(_consts[40]))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[8]))))
	ay = bR * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[9])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[10])))
	if uint32(d5) <= uint32(Q) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[9]))) = Q + bS
	d6 = *(*int32)(unsafe.Add(a, _consts[11]))
	d7 = 195
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(Q)>>4)))) = uint8(d7)
	y = Q
	goto f
aV:
	y = bQ
	goto f
aW:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = d2
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	cH = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cH) >> 20)
	d3 = *(*int32)(unsafe.Add(a, _consts[43]))
	d4 = Fn3690(m, d3, 33562026, k)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9]))) = P + bP
	d0 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(P)>>4)))) = uint8(bO)
	bQ = P
	goto r
I:
	dW = 0
	cD = *(*int64)(unsafe.Add(a, _consts[44]))
	cE = *(*int64)(unsafe.Add(a, _consts[45]))
	aY = cD + cE
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	cF = *(*int64)(unsafe.Add(a, _consts[47]))
	if cF < 51 {
		ae = ac
		goto aY
	}
	cG = *(*int64)(unsafe.Add(a, _consts[48]))
	aZ = cG << 1
	a0 = 134217728
	if aZ < a0 {
		goto aZ
	}
	ad = a0
a0:
	if ac < ad {
		goto a1
	}
	a1 = ac
a2:
	ae = a1
aY:
	a2 = 134217728
	a3 = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if uint64(a3) < uint64(a2) {
		goto a3
	}
	E = 0
a4:
	a4 = 1048576
	if uint64(a4) < uint64(E) {
		goto a5
	}
	a5 = a4
a6:
	if uint64(E) < uint64(ae) {
		goto a7
	}
	a6 = ae
a8:
	if aY < a6 {
		goto a9
	}
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	Fn3739(m, aY)
	a = m.M
a9:
	if uint32(w) < 8193 {
		goto ba
	}
	dX = Fn3740(m, w, bO)
	a = m.M
	bQ = dX
	goto r
aZ:
	ad = aZ
	goto a0
a1:
	a1 = ad
	goto a2
a3:
	E = int64(uint64(a2-a3) >> 2)
	goto a4
a5:
	a5 = E
	goto a6
a7:
	a6 = a5
	goto a8
ba:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[40]))))
	dY = Fn3738(m, aw)
	a = m.M
	if dY == 0 {
		goto aW
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[8]))))
	ax = aw * 12
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	if uint32(dZ) <= uint32(P) {
		w = bP
		goto m
	}
	goto aX
aU:
	bT = 195
	d8 = m.G0
	l = d8 - 32
	m.G0 = l
	x = bS
s:
	d9 = *(*int32)(unsafe.Add(a, _consts[39]))
	if d9 != 0 {
		goto bb
	}
	Fn3720(m)
	a = m.M
	goto s
bc:
	y = bV
	goto f
bd:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = eg
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	cM = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cM) >> 20)
	eh = *(*int32)(unsafe.Add(a, _consts[43]))
	ei = Fn3690(m, eh, 33562026, l)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9]))) = R + bU
	ee = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(R)>>4)))) = uint8(bT)
	bV = R
	goto t
bb:
	ea = 0
	cI = *(*int64)(unsafe.Add(a, _consts[44]))
	cJ = *(*int64)(unsafe.Add(a, _consts[45]))
	a7 = cI + cJ
	af = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	cK = *(*int64)(unsafe.Add(a, _consts[47]))
	if cK < 51 {
		ah = af
		goto bf
	}
	cL = *(*int64)(unsafe.Add(a, _consts[48]))
	a8 = cL << 1
	a9 = 134217728
	if a8 < a9 {
		goto bg
	}
	ag = a9
bh:
	if af < ag {
		goto bi
	}
	ba = af
bj:
	ah = ba
bf:
	bb = 134217728
	bc = int64(*(*uint32)(unsafe.Add(a, _consts[41])))
	if uint64(bc) < uint64(bb) {
		goto bk
	}
	F = 0
bl:
	bd = 1048576
	if uint64(bd) < uint64(F) {
		goto bm
	}
	be = bd
bn:
	if uint64(F) < uint64(ah) {
		goto bo
	}
	bf = ah
bp:
	if a7 < bf {
		goto bq
	}
	*(*int64)(unsafe.Add(a, _consts[44])) = 0
	Fn3739(m, a7)
	a = m.M
bq:
	if uint32(x) < 8193 {
		goto br
	}
	eb = Fn3740(m, x, bT)
	a = m.M
	bV = eb
	goto t
bg:
	ag = a8
	goto bh
bi:
	ba = ag
	goto bj
bk:
	F = int64(uint64(bb-bc) >> 2)
	goto bl
bm:
	be = F
	goto bn
bo:
	bf = be
	goto bp
br:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[40]))))
	ec = Fn3738(m, az)
	a = m.M
	if ec == 0 {
		goto bd
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[8]))))
	aA = az * 12
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	if uint32(ed) <= uint32(R) {
		x = bU
		goto s
	}
	goto be
aH:
	Fn3716(m, 42, 54208)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bs
	}
	bX = 2147483647
bt:
	if base.F64_ne(B, B) != 0 {
		goto bu
	}
	bY = bX
bv:
	aB = bY
	goto aL
aJ:
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aE
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	Fn1665(m, b+320, b+208, b+192)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+320))
	p = ex
	goto aK
bs:
	bX = -2147483648
	goto bt
bu:
	bY = 0
	goto bv
aM:
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if A < 1 {
		goto u
	}
	b1 = z + y
	b2 = 2147483647
	if uint32(b1) < uint32(b2) {
		goto bw
	}
	aC = b2
bx:
	if A == 1 {
		b8 = aC
		b9 = 54280
		goto by
	}
	n = aC
	U = 0
bz:
	b3 = d + U
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(em)
	b4 = n + 1
	if b4 < n {
		goto bA
	}
	b5 = b4
bB:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(d+b5)+4)) = uint8(en)
	b6 = n + 2
	if b6 < n {
		goto bC
	}
	aD = b6
bD:
	b7 = U + 2
	if A&2147483646 != b7 {
		n = aD
		U = b7
		goto bz
	}
	if A&1 == 0 {
		goto u
	}
	b8 = aD
	b9 = U + 54282
by:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d+b9)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d+b8)+4)) = uint8(eo)
u:
	ca = A + z
	cb = 0
	if cb < ca {
		goto bE
	}
	cc = cb
bF:
	cd = cc
	goto aP
aN:
	b0 = z
	goto aO
bw:
	aC = b1
	goto bx
bA:
	b5 = 2147483647
	goto bB
bC:
	aD = 2147483647
	goto bD
bE:
	cc = ca
	goto bF
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, am, b, d, A, B, g, c, C, an, i, D, ao, ap, E, aq int32
	var ar, as, h, F, G, at, o, H, au, I, J, av, aw, ax, K, L int32
	var ay, az, N, s, t, j, O, aA, aB, P, aC, Q, aD, R, S, e int32
	var f, T, aE, U, aF, u, p, v, aG, aH, aI, aJ, aK, V, W, w int32
	var X, Y, aL, x, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var q, aU, aV, y, Z, aa, aW, aX, aY, k, aZ, a0, a1, a2, ab, ac int64
	var a3, a4, a5, a6, a7, a8, ad, ae, a9, ba, bb, bc, bd, be, bf, bg int64
	var af, ag, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ah, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, z, bT, r, ai, aj, bU, ak, al, bV, l float64
	_, _, _, _, _ = ax, az, aA, aQ, aS
	n = 0
	am = m.G0
	b = am - 576
	m.G0 = b
	d = l1 + 8
	A = -1
	B = n
	g = n
	c = n
	C = n
q:
	if A == 1 {
		e = B
		f = g
		T = C
		goto g
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	an = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if an != 0 {
		goto r
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aV
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i&-129 == 67 {
		goto h
	}
	if i < 6 {
		goto h
	}
	bS = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = 0
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bS) == D) == D {
		goto s
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Fn3716(m, 42, 51072)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 576
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = aT + -1
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = aR + -1
	goto b
a:
	aK = int32(m.ExcTag)
	bR = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aK == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return
g:
	if T != 0 {
		goto t
	}
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE != 1 {
		goto w
	}
	U = base.I32_wrap_i64(ah)
	if U == 72 {
		goto x
	}
	if U != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn3716(m, 42, 59136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
s:
	if i != 33 {
		goto z
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(y) != 7 {
		r = z
		k = y
		goto j
	}
	if base.I32_trunc_sat_f64_u(z) == 0 {
		r = z
		k = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	aa = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	Fn1776(m, b+512, b+264, b+248)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	r = bT
	k = aY
j:
	E = base.I32_wrap_i64(k)
	if E != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = r
k:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a3
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a8
	Fn1781(m, l0, b+216, b+200, b+184, b+168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = l2 + 8
	ai = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ae != 1 {
		goto B
	}
	o = base.B2i32(ad != 1) | base.F64_ne(ai, aj)
e:
	H = 1
	if base.B2i32(uint32(i+-80) < 12)&base.B2i32(as == H)&o != H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bg
	Fn1703(m, b+448, b+392, b+376)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(bU, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = r
	if E&-129 == 67 {
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(b)+472)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a2
	Fn1517(m, b+464, b+232)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto k
B:
	F = base.I32_wrap_i64(ad)
	G = base.I32_wrap_i64(ae)
	if G&-129 != 67 {
		goto C
	}
	if F&-129 == 67 {
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
		a9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+408)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+416)) = bc
		at = Fn3809(m, b+424, b+408)
		a = m.M
		o = base.B2i32(at == 0)
		goto e
	}
C:
	if G != F {
		o = 1
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ai) != base.I32_trunc_sat_f64_u(aj))
	goto e
l:
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ag != 1 {
		goto D
	}
	if af != 1 {
		goto c
	}
	if base.F64_eq(ak, al) != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	Fn1569(m, l0, b+328, b+312, b+296, b+280)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
f:
	ax = 0
	K = *(*int32)(unsafe.Add(a, _consts[65]))
	L = K + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = L
	ay = *(*int32)(unsafe.Add(a, _consts[66]))
	if K < ay {
		Q = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	az = 0
	N = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	if N <= s {
		O = s
		goto E
	}
	t = s
F:
	if t != 0 {
		goto G
	}
	j = 8
H:
	if j < N {
		t = j
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = j
	O = j
E:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[67]))
	P = Fn1434(m, aB, O*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[67])) = P
	if P != 0 {
		goto I
	}
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	I = base.I32_wrap_i64(af)
	J = base.I32_wrap_i64(ag)
	if J&-129 != 67 {
		goto J
	}
	if I&-129 == 67 {
		goto K
	}
J:
	if J != I {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ak) != base.I32_trunc_sat_f64_u(al) {
		goto c
	}
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d
	bh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bk
	av = Fn3809(m, b+360, b+344)
	a = m.M
	if av != 0 {
		goto f
	}
	goto c
m:
	aD = *(*int32)(unsafe.Add(a, _consts[67]))
	R = aD + Q*164 + -164
	S = b + 444
	if S == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	e = d
	f = h
	T = 0
	goto g
I:
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = aC
	goto m
G:
	j = t << 1
	goto H
L:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if ah != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	Fn3716(m, 42, 59136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn1775(m, b+496, b+40, b+24, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
x:
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto n
	}
	p = base.I32_trunc_sat_f64_u(l)
	v = c
N:
	if 2147483646 < uint32(p) {
		goto o
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	Fn3793(m, base.I32_trunc_sat_f64_u(bV), p, b+56)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
O:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	if base.F64_gt(l, float64(0)) != 0 {
		goto P
	}
	u = 0
Q:
	p = u
	v = u
	goto N
P:
	u = -1
	goto Q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	Fn1775(m, b+480, b+104, b+88, b+72)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = e
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	Fn1775(m, b+496, b+152, b+136, b+120)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
u:
	V = int32(bR)
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b + 444
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 0 {
		goto p
	}
	if X == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == X {
		goto R
	}
	x = 0
S:
	if x != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(b)+572))
		aN = *(*int32)(unsafe.Add(a, uint32(b)+568))
		aO = *(*int32)(unsafe.Add(a, uint32(b)+564))
		A = x
		B = aM
		g = aN
		c = aO
		C = W
		goto q
	}
	Fn21(m, w, W)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	x = Y
	goto S
}
func Fn2352(m *base.Module, l0 int32) {
	b := m.M
	var W, a, X, Y, Z, aa, h, j, ab, ac, ad, ae, af, t, e, u int32
	var l, ag, ah, ai, v, aj, ak, al, am, an, w, x, n, ao, ap, aq int32
	var y, ar, as, at, au, z, av, A, k, aw, ax, ay, az int32
	var c, B, aA, aB, C, D, E, F, aC, aD, aE, o, aF, aG, aH, aI int64
	var f, aJ, p, G, aK, aL, q, aM, aN, aO, aP, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, H, a2, a3, I, J, g, K, a4, a5 int64
	var L, N, O, a6, a7, a8, a9, P, Q, ba, R, bb, bc, bd, be, bf int64
	var S, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	var bv, bw, bx, by, bz, bA, T int64
	var d, bB, bC, r, bD, bE, U, bF, s, bG, bH, i, bI, bJ, V float64
	_ = ab
	W = m.G0
	a = W - 2800
	m.G0 = a
	if 33030144 <= uint32(a+736) {
		goto g
	}
	X = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(X-(a+736)) < 131073 {
		goto g
	}
	Fn1438(m, a+736)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c
	B = 7
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = B
	aA = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aA
	aB = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	Fn2475(m, l0, a+496, a+480, a+464)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 67
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = C
	D = 4689991999607013376
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = E
	F = 4690676583034257408
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = E
	Fn2251(m, a+704, a+448, a+432)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	j = *(*int32)(unsafe.Add(b, uint32(a)+712))
	ab = base.B2i32(j != 72)
	d = float64(0)
p:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = d
	if j != 72 {
		goto q
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+704))
	ac = *(*int32)(unsafe.Add(b, uint32(h+base.I32_trunc_sat_f64_u(bB))))
	r = base.F64_convert_i32_u(ac)
	o = 1
r:
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = o
	if o != 1 {
		goto s
	}
	if base.F64_lt(d, r) != 0 {
		goto h
	}
t:
	m.G0 = a + 2800
	return
a:
	return
u:
	Fn3716(m, 42, 363720)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aD
	Fn2476(m, a+2784, a+416)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	bC = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	r = bC
	o = aE
	goto r
h:
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+672)) = d
	if j != 72 {
		goto v
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	e = base.I32_trunc_sat_f64_u(d)
w:
	if 2147483646 < uint32(e) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto j
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+704))
	u = base.I32_trunc_sat_f64_u(bD)
	l = h + u
	ag = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(ag) <= uint32(e) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(ah) <= uint32(e) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l)+4))
	f = *(*int64)(unsafe.Add(b, uint32(h+ai+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	s = base.F64_reinterpret_i64(f)
	q = 1
k:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = q
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = s
d:
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = H
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = a3
	I = 4689991862168059904
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = H
	Fn2251(m, a+688, a+256, a+240)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+696))
	w = base.I32_wrap_i64(J)
	if w != 72 {
		goto y
	}
	bG = *(*float64)(unsafe.Add(b, uint32(a)+688))
	x = base.I32_trunc_sat_f64_u(bG)
	n = h + x
	ao = *(*int32)(unsafe.Add(b, uint32(n)))
	if ao == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if ap == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(b, uint32(n)+4))
	g = *(*int64)(unsafe.Add(b, uint32(h+aq)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = g
f:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = Q
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ba
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = base.F64_convert_i32_u(x)
	R = 72
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = R
	bb = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bb
	Fn2168(m, a+2784, a+160, 0)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bd
A:
	be = *(*int64)(unsafe.Add(b, uint32(a)+664))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+656))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bf
l:
	S = int64(*(*uint32)(unsafe.Add(b, uint32(l0)+8)))
	au = *(*int32)(unsafe.Add(b, uint32(a)+680))
	if au != 1 {
		goto B
	}
	z = base.I32_wrap_i64(S)
	if z == 72 {
		goto C
	}
	if z != 0 {
		goto D
	}
	Fn3716(m, 42, 363720)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aI
	ae = Fn3822(m, a+400, a+384)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto t
	}
	goto h
v:
	if j&-129 != 67 {
		goto E
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aT
	Fn1690(m, a+2784, a+336, a+320)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	goto d
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto F
	}
	t = 0
G:
	e = t
	goto w
F:
	t = -1
	goto G
j:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aP
	Fn2482(m, a+656, a+304, a+288)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
b:
	*(*float64)(unsafe.Add(b, uint32(a)+576)) = base.F64_convert_i32_u(u)
	G = 72
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = G
	aK = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aK
	Fn2168(m, a+2784, a+272, e)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	s = bF
	q = aL
	goto k
x:
	if f&4398046511104 == 0 {
		goto H
	}
	v = a + 2784
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	bE = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	U = bE
	p = aJ
I:
	if base.I32_wrap_i64(p) != 0 {
		s = U
		q = p
		goto k
	}
	goto b
H:
	U = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	p = int64(uint64(f)>>43) & 255
	goto I
E:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aZ
	Fn2482(m, a+2784, a+368, a+352)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a1
	goto d
e:
	P = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = P
	goto f
y:
	if w&-129 != 67 {
		goto J
	}
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = K
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a5
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	Fn1690(m, a+672, a+192, a+176)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
z:
	if g&4398046511104 != 0 {
		y = a + 2784
		*(*int64)(unsafe.Add(b, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
J:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = O
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = O
	Fn2482(m, a+2784, a+224, a+208)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = a9
	goto l
m:
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+656)) = V
	d = base.F64_add(d, float64(1))
	goto p
c:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	V = bJ
	T = bA
	goto m
B:
	if S == 0 {
		goto u
	}
	bu = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bz
	Fn1775(m, a+2784, a+144, a+128, a+112)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
D:
	bo = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a))) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bt
	Fn1775(m, a+2784, a+32, a+16, a)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
C:
	bH = *(*float64)(unsafe.Add(b, uint32(l0)))
	i = *(*float64)(unsafe.Add(b, uint32(a)+672))
	if base.F64_gt(i, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(i, float64(4.294967296e+09)) == 0 {
		goto n
	}
	k = base.I32_trunc_sat_f64_u(i)
K:
	if 2147483646 < uint32(k) {
		goto o
	}
	if base.F64_ne(i, base.F64_convert_i32_u(k)) != 0 {
		goto o
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bh
	Fn3793(m, base.I32_trunc_sat_f64_u(bH), k, a+48)
	b = m.M
	bI = *(*float64)(unsafe.Add(b, uint32(a)+688))
	V = bI
	T = J
	goto m
n:
	if base.F64_gt(i, float64(0)) != 0 {
		goto L
	}
	A = 0
M:
	k = A
	goto K
L:
	A = -1
	goto M
o:
	bi = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bn
	Fn1775(m, a+2784, a+96, a+80, a+64)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2383(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var V, a, W, X, Y, Z, aa, ab, ac, ad, j, r, g, h, ae, af int32
	var ag, ah, ai, s, e, aj, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var at, au, k, av, aw int32
	var c, u, v, ax, ay, l, az, aA, aB, w, x, aC, aD, aE, aF, y int64
	var aG, aH, z, n, aI, aJ, A, aK, aL, B, aM, aN, aO, aP, C, D int64
	var E, F, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f, a0, o, G int64
	var a1, a2, p, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, bk, H, i, I, bl, bm, bn, J, K, L, N, O int64
	var P, bo, bp, bq, br, bs, bt, Q, R, bu, bv int64
	var bw, bx, by, bz, d, bA, bB, bC, S, bD, q, bE, T, U, bF float64
	_ = ae
	V = m.G0
	a = V - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto f
	}
	W = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(W-(a+816)) < 131073 {
		goto f
	}
	Fn1438(m, a+816)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	c = 0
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
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = u
	v = 4690129301121531904
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = v
	ax = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	Fn2483(m, a+800, a+512, a+496)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = l
	az = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = az
	if l == 1 {
		goto o
	}
	if base.I32_wrap_i64(l) == 1 {
		goto g
	}
p:
	w = 1
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = w
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = x
	aC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	aE = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aF
	Fn2478(m, a+768, a+480, a+464, a+448)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
q:
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = y
	aG = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aH
	z = 4690156514034319360
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = y
	Fn2483(m, a+752, a+432, a+416)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = n
	aI = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aI
	if n == 1 {
		goto r
	}
	if base.I32_wrap_i64(n) == 1 {
		goto h
	}
s:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+760))
	if aJ != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	by = *(*float64)(unsafe.Add(b, uint32(a)+752))
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = base.F64_add(by, float64(1))
u:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aP
	Fn2481(m, a+624, a+368, a+352)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	Fn2251(m, a+736, a+336, a+320)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	bz = *(*float64)(unsafe.Add(b, uint32(a)+736))
	r = base.I32_trunc_sat_f64_u(bz)
	g = j + r
	h = *(*int32)(unsafe.Add(b, uint32(a)+744))
	ae = base.B2i32(h != 72)
	d = float64(1)
v:
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = d
	if h != 72 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	af = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(af)
x:
	aU = *(*int64)(unsafe.Add(b, uint32(a)+792))
	if aU != 1 {
		goto i
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if aV != 1 {
		goto i
	}
	bA = *(*float64)(unsafe.Add(b, uint32(a)+784))
	bB = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if base.F64_lt(bA, bB) != 0 {
		goto j
	}
c:
	*(*float64)(unsafe.Add(b, uint32(a)+784)) = d
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = i
	bl = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	bn = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bn
	Fn2478(m, a+624, a+128, a+112, a+96)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = K
	L = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	Fn2280(m, a+720, a+80, a+64)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+728))
	if k < 6 {
		goto d
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bF) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	O = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = P
	bo = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = P
	Fn1776(m, a+624, a+48, a+32)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = br
y:
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Q
	R = 4690120642467463168
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	bu = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bv
	Fn1721(m, l0, a+16, a)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
z:
	m.G0 = a + 2864
	return
a:
	return
g:
	aA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aB
	goto q
o:
	bw = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.F64_ne(bw, float64(-1)) != 0 {
		goto p
	}
	goto g
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto z
r:
	bx = *(*float64)(unsafe.Add(b, uint32(a)+784))
	if base.F64_ne(bx, float64(-1)) != 0 {
		goto s
	}
	goto h
t:
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = A
	aK = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aL
	B = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = A
	Fn1985(m, a+784, a+400, a+384)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto u
w:
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aR
	Fn2476(m, a+624, a+304)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aT
	goto x
j:
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+720)) = d
	if h != 72 {
		goto A
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_u(d)
B:
	if 2147483646 < uint32(e) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(aj) <= uint32(e) {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if uint32(ak) <= uint32(e) {
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(g)+4))
	f = *(*int64)(unsafe.Add(b, uint32(j+al+e<<3)))
	if f == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(f) {
		goto C
	}
	p = 1
	q = base.F64_reinterpret_i64(f)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = q
e:
	aq = *(*int32)(unsafe.Add(b, uint32(a)+712))
	if aq != 72 {
		goto D
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+704))
	ar = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(bE))))
	U = base.F64_convert_i32_u(ar)
E:
	if base.F64_eq(U, float64(1)) != 0 {
		goto c
	}
n:
	d = base.F64_add(d, float64(1))
	goto v
i:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aZ
	ah = Fn3822(m, a+288, a+272)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
	goto j
A:
	if h&-129 != 67 {
		goto F
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ba
	Fn1690(m, a+624, a+224, a+208)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bc
	goto e
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto G
	}
	s = 0
H:
	e = s
	goto B
G:
	s = -1
	goto H
l:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = a6
	Fn2482(m, a+704, a+192, a+176)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
b:
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = base.F64_convert_i32_u(r)
	G = 72
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a1
	Fn2168(m, a+624, a+160, e)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	bD = *(*float64)(unsafe.Add(b, uint32(a)+624))
	p = a2
	q = bD
	goto m
C:
	if f&4398046511104 == 0 {
		goto I
	}
	t = a + 624
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+632))
	bC = *(*float64)(unsafe.Add(b, uint32(a)+624))
	o = a0
	S = bC
J:
	if base.I32_wrap_i64(o) != 0 {
		p = o
		q = S
		goto m
	}
	goto b
I:
	o = int64(uint64(f)>>43) & 255
	S = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto J
F:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bg
	Fn2482(m, a+624, a+256, a+240)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bi
	goto e
K:
	if base.I32_wrap_i64(H) != 1 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(T) == 1 {
		goto c
	}
	goto n
D:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bk
	Fn2476(m, a+624, a+144)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *(*float64)(unsafe.Add(b, uint32(a)+624))
	H = *(*int64)(unsafe.Add(b, uint32(a)+632))
	if H != 1 {
		goto K
	}
	U = T
	goto E
d:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bt
	goto y
}
func Fn2402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, af, ag, ah, j, ai, aj, ak, al, am int32
	var r, s, d, t, an, ao, ap, aq, ar, as, at, k, au, av, aw, ax int32
	var u, v, e, ay, w, az, aA, h int32
	var c, aB, aC, x, aD, aE, aF, aG, y, z, aH, aI, aJ, A, aK, aL int64
	var aM, aN, B, C, aO, aP, aQ, aR, D, E, aS, aT, F, f, G, H int64
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, I, a4, a5, a6, a7, a8 int64
	var l, i, a9, ba, bb, bc, bd, be, bf, bg, n, J, K, L, bh, bi int64
	var bj, bk, bl, bm, N, O, bn, bo, P, Q, R, S, g, T, bp, bq int64
	var o, br, bs, U, bt, bu, bv, bw, bx int64
	var V, W, X, by, bz, bA, bB, bC, Y, p, bD, q, bE float64
	Z = m.G0
	b = Z - 2992
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aa-(b+928)) < 131073 {
		goto e
	}
	Fn1438(m, b+928)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	c = 0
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
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aC
	Fn2399(m, b+2976, b+560)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(x+-1) {
		goto m
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	W = float64(0)
	if base.F64_gt(V, W)|base.F64_lt(V, W) == 1 {
		goto f
	}
g:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	Fn2381(m, b+848, b+256)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if aq != 7 {
		goto h
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(bC) != 0 {
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
	J = l
	p = float64(0)
n:
	if base.I32_trunc_sat_f64_u(p) != 0 {
		o = J
		q = p
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k < 6 {
		goto c
	}
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bD) == 0) != 0 {
		goto c
	}
	if k|128 == 195 {
		goto c
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = K
	L = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	Fn1776(m, b+2976, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
o:
	N = 4691648001557397504
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = N
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	Fn1721(m, b+2976, b+96, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	R = 4679806811082063872
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = R
	S = 6
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = S
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	T = 7
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	Fn1526(m, b+640, b+64, b+48, b+32, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	Fn3714(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	bw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 2992
	return
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aG
	Fn2330(m, b+912, b+528)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+912))
	af = *(*int32)(unsafe.Add(a, uint32(b)+920))
	switch af {
	case 0:
		goto p
	default:
	case 7:
		goto q
	}
j:
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = y
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = z
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	Fn2482(m, b+832, b+512, b+496)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 4691505202484740096
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	A = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = A
	if aJ&4294967167 != A {
		goto k
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	ah = Fn3809(m, b+480, b+464)
	a = m.M
	if ah == 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j < 6 {
		goto d
	}
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(by) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	C = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = C
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = B
	Fn1776(m, b+896, b+448, b+432)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
r:
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = D
	E = 4691648001557397504
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	aS = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aT
	Fn1721(m, b+880, b+416, b+400)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = f
	G = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = f
	H = 4679806811082063872
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	aU = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aV
	Fn1526(m, b+768, b+384, b+368, b+352, b+336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	Fn3714(m, b+320)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if x == 0 {
		goto g
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aE
	ad = Fn3702(m, b+544)
	a = m.M
	if ad == 0 {
		goto g
	}
	goto f
k:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	Fn2401(m, b+896, b+304)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a1
	r = 2
	Fn1522(m, b+864, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+864))
	d = s + base.I32_trunc_sat_f64_u(bz)
	bA = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bA
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a2)
	bB = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bB
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a3)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
	if t != 0 {
		goto s
	}
	an = Fn3796(m, 460160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(an)
	I = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a6
	Fn2031(m, b+2976, b+288, 1703456, b+272)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = b + 864
	goto b
p:
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto l
	}
	goto j
q:
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto j
	}
	goto l
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aR
	goto r
s:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(t)
	h = b + 864
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = q
	u = 2
	Fn1522(m, b+2976, u)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bs
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	e = v + base.I32_trunc_sat_f64_u(bE)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	ay = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = q
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	if w != 0 {
		goto t
	}
	az = Fn3796(m, 460192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(az)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	bt = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	Fn2031(m, b+2976, b+160, 1703528, b+144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = b + 880
	goto b
h:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ba
	Fn2486(m, b+880, b+240, b+224)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bc
	Fn3828(m, b+864, b+208, 401328, 1719520)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bg
	Fn2482(m, b+896, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+896))
	n = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if base.I32_wrap_i64(n) != 0 {
		o = n
		q = Y
		goto i
	}
	J = n
	p = Y
	goto n
c:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bm
	goto o
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(w)
	h = b + 880
	goto b
}
func Fn3858(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bx, c, aq, d, A, B, C, D, ar, as, at, E, F, G, H, au int32
	var I, av, b int32
	var e int64
	var f, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, aF, aG, aH, g float64
	var aI, aJ, aK, L, h, aL, aM, aN, N, aO, aP, aQ, aR, aS, aT, O float64
	var aU, aV, aW, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, by, a6, bz float64
	var bA, i, a7, a8, a9, Q, R, j, k, w, S, ba, s, bb, T, bc float64
	var U, bd, be, V, W, X, l, n, x, Y, bf, t, bg, Z, bh, aa float64
	var bi, bj, ab, ac, ad, o, p, y, ae, bk, u, bl, af, bm, ag, bn float64
	var bo, ah, ai, aj, bp, bq, br, q, r, z, ak, bs, v, bt, al, bu float64
	var am, bv, bw, an, ao, ap float64
	bx = m.G0
	c = bx - 48
	m.G0 = c
	e = base.I64_reinterpret_f64(l0)
	aq = base.I32_wrap_i64(int64(uint64(e) >> 32))
	d = aq & 2147483647
	if 1074752122 < uint32(d) {
		if uint32(d) < 1075594812 {
			if uint32(d) < 1075183037 {
				if d == 1074977148 {
					i = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					E = base.I32_trunc_sat_f64_s(i)
					a7 = base.F64_add(l0, base.F64_mul(i, float64(-1.5707963267341256)))
					a8 = base.F64_mul(i, float64(6.077100506506192e-11))
					a9 = base.F64_sub(a7, a8)
					if base.F64_lt(a9, float64(-0.7853981633974483)) != 0 {
						R = base.F64_add(i, float64(-1))
						F = E + -1
						j = R
						k = base.F64_add(l0, base.F64_mul(R, float64(-1.5707963267341256)))
						w = base.F64_mul(R, float64(6.077100506506192e-11))
					} else {
						if base.F64_gt(a9, float64(0.7853981633974483)) == 0 {
							F = E
							j = i
							k = a7
							w = a8
						} else {
							Q = base.F64_add(i, float64(1))
							F = E + 1
							j = Q
							k = base.F64_add(l0, base.F64_mul(Q, float64(-1.5707963267341256)))
							w = base.F64_mul(Q, float64(6.077100506506192e-11))
						}
					}
					S = base.F64_sub(k, w)
					*(*float64)(unsafe.Add(a, uint32(l1))) = S
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(S)&9218868437227405312) {
						V = S
						W = k
						X = w
					} else {
						ba = base.F64_mul(j, float64(6.077100506303966e-11))
						s = base.F64_sub(k, ba)
						bb = base.F64_sub(base.F64_mul(j, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(k, s), ba))
						T = base.F64_sub(s, bb)
						*(*float64)(unsafe.Add(a, uint32(l1))) = T
						if uint64(base.I64_reinterpret_f64(T)&9151314442816847872) <= 4395513236313604095 {
							bc = base.F64_mul(j, float64(2.0222662487111665e-21))
							U = base.F64_sub(s, bc)
							bd = base.F64_sub(base.F64_mul(j, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(s, U), bc))
							be = base.F64_sub(U, bd)
							*(*float64)(unsafe.Add(a, uint32(l1))) = be
							V = be
							W = U
							X = bd
						} else {
							V = T
							W = s
							X = bb
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(W, V), X)
					b = F
				} else {
					if e < 0 {
						aR = base.F64_add(l0, float64(4.712388980202377))
						aS = float64(1.8231301519518578e-10)
						aT = base.F64_add(aR, aS)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aT
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aR, aT), aS)
						b = -3
					} else {
						aO = base.F64_add(l0, float64(-4.712388980202377))
						aP = float64(-1.8231301519518578e-10)
						aQ = base.F64_add(aO, aP)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aQ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aO, aQ), aP)
						b = 3
					}
				}
			} else {
				if d != 1075388923 {
					if e < 0 {
						aX = base.F64_add(l0, float64(6.2831853069365025))
						aY = float64(2.430840202602477e-10)
						aZ = base.F64_add(aX, aY)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aZ
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aX, aZ), aY)
						b = -4
					} else {
						aU = base.F64_add(l0, float64(-6.2831853069365025))
						aV = float64(-2.430840202602477e-10)
						aW = base.F64_add(aU, aV)
						*(*float64)(unsafe.Add(a, uint32(l1))) = aW
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aU, aW), aV)
						b = 4
					}
				} else {
					h = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
					C = base.I32_trunc_sat_f64_s(h)
					aL = base.F64_add(l0, base.F64_mul(h, float64(-1.5707963267341256)))
					aM = base.F64_mul(h, float64(6.077100506506192e-11))
					aN = base.F64_sub(aL, aM)
					if base.F64_lt(aN, float64(-0.7853981633974483)) == 0 {
						if base.F64_gt(aN, float64(0.7853981633974483)) == 0 {
							G = C
							l = h
							n = aL
							x = aM
						} else {
							O = base.F64_add(h, float64(1))
							G = C + 1
							l = O
							n = base.F64_add(l0, base.F64_mul(O, float64(-1.5707963267341256)))
							x = base.F64_mul(O, float64(6.077100506506192e-11))
						}
					} else {
						N = base.F64_add(h, float64(-1))
						G = C + -1
						l = N
						n = base.F64_add(l0, base.F64_mul(N, float64(-1.5707963267341256)))
						x = base.F64_mul(N, float64(6.077100506506192e-11))
					}
					Y = base.F64_sub(n, x)
					*(*float64)(unsafe.Add(a, uint32(l1))) = Y
					if 4544132024016830464 <= uint64(base.I64_reinterpret_f64(Y)&9218868437227405312) {
						ab = Y
						ac = n
						ad = x
					} else {
						bf = base.F64_mul(l, float64(6.077100506303966e-11))
						t = base.F64_sub(n, bf)
						bg = base.F64_sub(base.F64_mul(l, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(n, t), bf))
						Z = base.F64_sub(t, bg)
						*(*float64)(unsafe.Add(a, uint32(l1))) = Z
						if uint64(base.I64_reinterpret_f64(Z)&9151314442816847872) <= 4395513236313604095 {
							bh = base.F64_mul(l, float64(2.0222662487111665e-21))
							aa = base.F64_sub(t, bh)
							bi = base.F64_sub(base.F64_mul(l, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(t, aa), bh))
							bj = base.F64_sub(aa, bi)
							*(*float64)(unsafe.Add(a, uint32(l1))) = bj
							ab = bj
							ac = aa
							ad = bi
						} else {
							ab = Z
							ac = t
							ad = bg
						}
					}
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ac, ab), ad)
					b = G
				}
			}
		} else {
			if 1094263291 <= uint32(d) {
				if uint32(d) < 2146435072 {
					a1 = base.F64_reinterpret_i64(e&4503599627370495 | 4710765210229538816)
					a2 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a1))
					*(*float64)(unsafe.Add(a, uint32(c)+8)) = a2
					a3 = float64(1.6777216e+07)
					a4 = base.F64_mul(base.F64_sub(a1, a2), a3)
					a5 = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(a4))
					*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
					*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(base.F64_sub(a4, a5), a3)
					D = c + 24
					ar = 4
					for {
						as = ar + -1
						by = *(*float64)(unsafe.Add(a, uint32(D)))
						if base.F64_eq(by, float64(0)) != 0 {
							D = D + -8
							ar = as
							continue
						}
						break
						break
					}
					at = Fn3855(m, c+8, c+32, int32(uint32(d)>>20)+-1046, as, 1)
					a = m.M
					a6 = *(*float64)(unsafe.Add(a, uint32(c)+32))
					if -1 < e {
						*(*float64)(unsafe.Add(a, uint32(l1))) = a6
						bA = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = bA
						b = at
					} else {
						*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(a6)
						bz = *(*float64)(unsafe.Add(a, uint32(c)+40))
						*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(bz)
						b = 0 - at
					}
				} else {
					a0 = base.F64_sub(l0, l0)
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = a0
					*(*float64)(unsafe.Add(a, uint32(l1))) = a0
					b = 0
				}
			} else {
				g = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
				B = base.I32_trunc_sat_f64_s(g)
				aI = base.F64_add(l0, base.F64_mul(g, float64(-1.5707963267341256)))
				aJ = base.F64_mul(g, float64(6.077100506506192e-11))
				aK = base.F64_sub(aI, aJ)
				if base.F64_lt(aK, float64(-0.7853981633974483)) == 0 {
					if base.F64_gt(aK, float64(0.7853981633974483)) == 0 {
						H = B
						o = g
						p = aI
						y = aJ
					} else {
						P = base.F64_add(g, float64(1))
						H = B + 1
						o = P
						p = base.F64_add(l0, base.F64_mul(P, float64(-1.5707963267341256)))
						y = base.F64_mul(P, float64(6.077100506506192e-11))
					}
				} else {
					L = base.F64_add(g, float64(-1))
					H = B + -1
					o = L
					p = base.F64_add(l0, base.F64_mul(L, float64(-1.5707963267341256)))
					y = base.F64_mul(L, float64(6.077100506506192e-11))
				}
				ae = base.F64_sub(p, y)
				*(*float64)(unsafe.Add(a, uint32(l1))) = ae
				au = int32(uint32(d) >> 20)
				if au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ae))>>52))&2047 <= 16 {
					ah = ae
					ai = p
					aj = y
				} else {
					bk = base.F64_mul(o, float64(6.077100506303966e-11))
					u = base.F64_sub(p, bk)
					bl = base.F64_sub(base.F64_mul(o, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(p, u), bk))
					af = base.F64_sub(u, bl)
					*(*float64)(unsafe.Add(a, uint32(l1))) = af
					if 50 <= au-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(af))>>52))&2047 {
						bm = base.F64_mul(o, float64(2.0222662487111665e-21))
						ag = base.F64_sub(u, bm)
						bn = base.F64_sub(base.F64_mul(o, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(u, ag), bm))
						bo = base.F64_sub(ag, bn)
						*(*float64)(unsafe.Add(a, uint32(l1))) = bo
						ah = bo
						ai = ag
						aj = bn
					} else {
						ah = af
						ai = u
						aj = bl
					}
				}
				*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ai, ah), aj)
				b = H
			}
		}
	} else {
		if aq&1048575 != 598523 {
			if 1073928572 < uint32(d) {
				if -1 < e {
					bp = base.F64_add(l0, float64(-3.1415926534682512))
					bq = float64(-1.2154201013012384e-10)
					br = base.F64_add(bp, bq)
					*(*float64)(unsafe.Add(a, uint32(l1))) = br
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(bp, br), bq)
					b = 2
				} else {
					aF = base.F64_add(l0, float64(3.1415926534682512))
					aG = float64(1.2154201013012384e-10)
					aH = base.F64_add(aF, aG)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aH
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aF, aH), aG)
					b = -2
				}
			} else {
				if e <= -1 {
					aC = base.F64_add(l0, float64(1.5707963267341256))
					aD = float64(6.077100506506192e-11)
					aE = base.F64_add(aC, aD)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aE
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(aC, aE), aD)
					b = -1
				} else {
					az = base.F64_add(l0, float64(-1.5707963267341256))
					aA = float64(-6.077100506506192e-11)
					aB = base.F64_add(az, aA)
					*(*float64)(unsafe.Add(a, uint32(l1))) = aB
					*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(az, aB), aA)
					b = 1
				}
			}
		} else {
			f = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
			A = base.I32_trunc_sat_f64_s(f)
			aw = base.F64_add(l0, base.F64_mul(f, float64(-1.5707963267341256)))
			ax = base.F64_mul(f, float64(6.077100506506192e-11))
			ay = base.F64_sub(aw, ax)
			if base.F64_lt(ay, float64(-0.7853981633974483)) == 0 {
				if base.F64_gt(ay, float64(0.7853981633974483)) == 0 {
					I = A
					q = f
					r = aw
					z = ax
				} else {
					K = base.F64_add(f, float64(1))
					I = A + 1
					q = K
					r = base.F64_add(l0, base.F64_mul(K, float64(-1.5707963267341256)))
					z = base.F64_mul(K, float64(6.077100506506192e-11))
				}
			} else {
				J = base.F64_add(f, float64(-1))
				I = A + -1
				q = J
				r = base.F64_add(l0, base.F64_mul(J, float64(-1.5707963267341256)))
				z = base.F64_mul(J, float64(6.077100506506192e-11))
			}
			ak = base.F64_sub(r, z)
			*(*float64)(unsafe.Add(a, uint32(l1))) = ak
			av = int32(uint32(d) >> 20)
			if av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(ak))>>52))&2047 <= 16 {
				an = ak
				ao = r
				ap = z
			} else {
				bs = base.F64_mul(q, float64(6.077100506303966e-11))
				v = base.F64_sub(r, bs)
				bt = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(r, v), bs))
				al = base.F64_sub(v, bt)
				*(*float64)(unsafe.Add(a, uint32(l1))) = al
				if 50 <= av-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(al))>>52))&2047 {
					bu = base.F64_mul(q, float64(2.0222662487111665e-21))
					am = base.F64_sub(v, bu)
					bv = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(v, am), bu))
					bw = base.F64_sub(am, bv)
					*(*float64)(unsafe.Add(a, uint32(l1))) = bw
					an = bw
					ao = am
					ap = bv
				} else {
					an = al
					ao = v
					ap = bt
				}
			}
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(ao, an), ap)
			b = I
		}
	}
	m.G0 = c + 48
	return b
}
