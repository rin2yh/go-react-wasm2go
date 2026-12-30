package p67

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p66"
	"math"
	"unsafe"
)

func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, ao, ap, B, e, f, aq, C, ar, as, D, i, at int32
	var au, av, aw, u, E, g, F, v, ax, ay, az, G, aA, aB, aC, aD int32
	var aE, aF, aG, H, I, J, w, p, aH, aI, aJ, l, q, K, L, N int32
	var O, P, x, r, aK, aL, aM, j, k, Q, R, S, aN, aO, aP, aQ int32
	var aR int32
	var c, T, aS, aT, n, aU, U, aV, aW, aX, aY, aZ, V, a0, a1, W int64
	var a2, a3, a4, a5, a6, h, a7, y, X, a8, a9, z, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, Y, bs int64
	var bt, bu, bv, Z, bw, bx, by, bz, bA, bB, aa, s, ab, bC, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, t, ac, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, ad int64
	var ae, af, o, bZ, b0, ag, d, ah, b1, ai, b2, aj, b3, A, ak, b4 float64
	al = m.G0
	b = al - 2800
	m.G0 = b
	if 33030144 <= uint32(b+720) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+720)) < 131073 {
		goto f
	}
	Fn1427(m, b+720)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(T+-1) {
		goto m
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto g
	}
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aR == 0 {
		goto n
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
o:
	m.G0 = b + 2800
	return
a:
	return
g:
	Fn289(m, b+2784, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	o = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = o
	bZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = 3
	Fn1511(m, b+688, B)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	f = e + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aU)
	aq = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = bZ
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = o
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if C != 0 {
		goto p
	}
	ar = Fn3774(m, 201008)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ar)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	aV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	Fn2020(m, b+2784, b+464, 1077992, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
q:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aZ
	ag = float64(0)
	D = base.B2i32(n == 1) & base.F64_eq(o, ag)
	i = e + l1
	d = ag
r:
	V = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	ah = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = ah
	if V != 72 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	at = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ah))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(at)
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = W
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if a2 != W {
		goto u
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if (base.F64_lt(d, b1)^-1|D)&1 == 0 {
		goto h
	}
d:
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	b4 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = b4
	if Z != 72 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = d
	H = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	I = 72
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[6]))))
	w = H * 12
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if uint32(aH) <= uint32(p) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))) = p + J
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(p)>>4)))) = uint8(I)
	l = p
x:
	q = e + l
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	Fn3768(m, l, K, b+128)
	a = m.M
	L = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	N = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	O = 72
	P = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(L)%32))+uint32(_consts[6]))))
	x = N * 12
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	if uint32(aK) <= uint32(r) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))) = r + P
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(r)>>4)))) = uint8(O)
	j = r
z:
	k = e + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 3
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	Fn3768(m, j, R, b+112)
	a = m.M
	S = 2
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = -2243003720663040
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	Fn3768(m, j, S, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 3
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(l)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = s
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(j)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	bC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	bG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	Fn1935(m, b+2784, b+80, b+64, b+48, b+32, b+Q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bJ
A:
	if base.F64_ne(d, float64(0)) != 0 {
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn392(m, b+2784, l1, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	if T == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aT
	ao = Fn3680(m, b+480)
	a = m.M
	if ao == 0 {
		goto b
	}
	goto g
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(C)
	goto q
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	Fn2465(m, b+672, b+432)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto t
h:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	ai = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = ai
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(u)
	if u != 72 {
		goto B
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto i
	}
	g = base.I32_trunc_sat_f64_u(d)
C:
	if 2147483646 < uint32(g) {
		goto j
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto j
	}
	F = base.I32_trunc_sat_f64_u(ai)
	v = e + F
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ax) <= uint32(g) {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ay) <= uint32(g) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+az+g<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto D
	}
	z = 1
	A = base.F64_reinterpret_i64(h)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = A
e:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn3806(m, b+2784, b+272, 161912, 1455704)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = n
	if n != 1 {
		goto l
	}
	if Y != 1 {
		goto l
	}
	if base.F64_lt(o, ak) == 0 {
		goto d
	}
E:
	d = base.F64_add(d, float64(1))
	goto r
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	av = Fn3800(m, b+416, b+400)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if (base.B2i32(av != -1)|D)&1 != 0 {
		goto d
	}
	goto h
B:
	if u&127 != 67 {
		goto F
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	Fn1679(m, b+2784, b+352, b+336)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bj
	goto e
i:
	if base.F64_gt(d, float64(0)) != 0 {
		goto G
	}
	E = 0
H:
	g = E
	goto C
G:
	E = -1
	goto H
j:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	Fn2471(m, b+624, b+320, b+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(F)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	Fn2157(m, b+2784, b+288, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	z = a9
	A = b3
	goto k
D:
	if h&4398046511104 == 0 {
		goto I
	}
	G = b + 2784
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	y = a7
	aj = b2
J:
	if base.I32_wrap_i64(y) != 0 {
		z = y
		A = aj
		goto k
	}
	goto c
I:
	y = int64(uint64(h)>>43) & 255
	aj = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto J
F:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bn
	Fn2471(m, b+2784, b+384, b+368)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bp
	goto e
l:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	aF = Fn3800(m, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != -1 {
		goto d
	}
	goto E
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	Fn3806(m, b+608, b+224, 229192, 1692224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = d
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	bM = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	Fn3633(m, b+2784, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bU
	goto A
w:
	aJ = Fn3696(m, J, I)
	a = m.M
	l = aJ
	goto x
y:
	aM = Fn3696(m, P, O)
	a = m.M
	j = aM
	goto z
n:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto o
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, aH, z, aI, aJ, aK, d, P, Q, A, k, aL, aM, aN int32
	var aO, g, aP, R, l, S, T, n, aQ, aR, aS, B, U, aT, aU, aV int32
	var V, e, W, aW, aX, X, Y, C, o, aY, aZ, a0, h, p, Z, a1 int32
	var a2, aa, a3, a4, ab, f, ac, a5, a6, a7, a8, a9, ad, ae, D, q int32
	var ba, bb, bc, i, r, af, bd, be, bf, ag, ah, E, s, bg, bh, bi int32
	var bj, j, bk, ai, t, aj int32
	var c, ak, al, bl, bm, bn, bo, am, bp, bq, an, ao, u, br, bs, bt int64
	var bu, ap, bv, bw, bx, F, aq, G, by, bz, bA, bB, H, ar, bC, bD int64
	var bE, bF, bG, bH, bI, as, bJ, bK, bL, bM, bN, bO, bP, v, bQ, at int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, au int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, av, cf, cg, ch, ci, cj, I int64
	var aw, J int64
	var ck, ax, w, K, L, ay, az, x, aA, y, aB, N, aC, aD, cl, aE float64
	var cm, cn, O float64
	_ = aQ
	aF = m.G0
	b = aF - 4752
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+624)) < 131073 {
		goto d
	}
	Fn1427(m, b+624)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	c = 0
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
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 6 {
		goto b
	}
	ck = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ck) == 0) != 0 {
		goto b
	}
	if z|128 == 195 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	al = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	bl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	Fn1765(m, b+592, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
k:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = am
	bp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bq
	an = 4684611402017538048
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	Fn1710(m, b+608, b+368, b+352)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[6]))))
	A = P * 12
	k = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(aL) <= uint32(k) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = k + Q
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = 72
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
m:
	aP = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	l = R + g
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	S = g + 16
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	base.MemoryFill(m, R+S, int32(0), int32(32))
	T = d + g
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(g)
	ax = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ao != 7 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(ax) == 0 {
		goto e
	}
n:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aQ = base.B2i32(33030144 <= uint32(b+2704))
	w = ax
	u = ao
f:
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bu
	Fn3806(m, b+2704, b+336, 147208, 1206512)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ap
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bv
	K = *(*float64)(unsafe.Add(a, uint32(b)+592))
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bx
	Fn3806(m, b+2704, b+320, 86328, 1206584)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 2
	B = base.B2i32(F != 1)
	L = *(*float64)(unsafe.Add(a, uint32(b)+560))
	U = B | base.F64_ne(L, float64(5))
	ay = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ay
	if U != 1 {
		x = ay
		goto o
	}
	az = base.F64_convert_i32_u(B | base.F64_ne(L, float64(26)))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = az
	x = az
o:
	G = ap & 4294967295
	aA = float64(0)
	if base.F64_gt(x, aA)|base.F64_lt(x, aA) != 0 {
		goto p
	}
	y = x
q:
	aB = float64(0)
	if base.F64_gt(y, aB)|base.F64_lt(y, aB) != 0 {
		N = y
		goto r
	}
	N = base.F64_convert_i32_u(base.B2i32(G == 7) & base.B2i32(base.I32_trunc_sat_f64_u(K) == 0))
r:
	aC = float64(0)
	if base.F64_gt(N, aC)|base.F64_lt(N, aC) != 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bB
	Fn788(m, b+560, l1, b+304, b+288)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if H == 0 {
		goto g
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if H != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		goto g
	}
s:
	if 33030144 <= uint32(b+2704) {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+2704)) < 131073 {
		goto h
	}
	Fn1427(m, b+2704)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	V = 3
	Fn1511(m, b+448, V)
	a = m.M
	cl = *(*float64)(unsafe.Add(a, uint32(b)+448))
	e = d + base.I32_trunc_sat_f64_u(cl)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if W != 0 {
		goto t
	}
	aW = Fn3774(m, 156664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(aW)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	bC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bE
	Fn2020(m, b+2672, b+272, 1065320, b+256)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
u:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	X = 72
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[6]))))
	C = n * 12
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	aY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	if uint32(aY) <= uint32(o) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = o + Y
	aZ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(o)>>4)))) = uint8(X)
	h = o
w:
	p = d + h
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	bH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bI
	Fn3768(m, h, Z, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(h)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	Fn1937(m, b+528, b+224, b+208)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
g:
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	Fn788(m, b+2704, l1, b+192, b+176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = v
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	if v != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = 0
c:
	cd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	Fn3806(m, b+2704, b+16, 86328, 1206728)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = av
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cf
	if av != 1 {
		goto i
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(cn, float64(3)) != 0 {
		goto i
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ch
y:
	m.G0 = b + 4752
	return
a:
	return
b:
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	goto k
l:
	aO = Fn3696(m, Q, 72)
	a = m.M
	g = aO
	goto m
e:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[6]))))
	E = ag * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if uint32(bg) <= uint32(s) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = s + ah
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = 72
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(s)>>4)))) = uint8(bi)
	j = s
A:
	bk = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	t = ai + j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	aj = j + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(d+j))) = 0
	goto y
p:
	y = base.F64_convert_i32_u(B | base.F64_ne(L, float64(27)))
	goto q
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(W)
	goto u
v:
	a0 = Fn3696(m, Y, X)
	a = m.M
	h = a0
	goto w
x:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 2
	aa = base.B2i32(v != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(aa)
	if aa != 1 {
		goto c
	}
	if 33030144 <= uint32(b+2704) {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a3-(b+2704)) < 131073 {
		goto j
	}
	Fn1427(m, b+2704)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	ab = 3
	Fn1511(m, b+448, ab)
	a = m.M
	cm = *(*float64)(unsafe.Add(a, uint32(b)+448))
	f = d + base.I32_trunc_sat_f64_u(cm)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = aE
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = K
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if ac != 0 {
		goto B
	}
	a5 = Fn3774(m, 156664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(a5)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	bR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	Fn2020(m, b+2672, b+160, 1065320, b+144)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
C:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if a7 == 0 {
		goto D
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bX
	Fn3806(m, b+496, b+128, 88560, 1206656)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	Fn2464(m, b+512, b+112, b+96, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
E:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cc
	goto c
B:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ac)
	goto C
D:
	ad = 72
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[6]))))
	D = n * 12
	q = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	if uint32(ba) <= uint32(q) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7]))) = q + ae
	bb = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(q)>>4)))) = uint8(ad)
	i = q
G:
	r = d + i
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	Fn3768(m, i, af, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(i)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn1774(m, b+2704, b+48, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	goto E
F:
	bc = Fn3696(m, ae, ad)
	a = m.M
	i = bc
	goto G
i:
	ci = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cj
	Fn3806(m, b+2704, b, 5712, 1206800)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aw
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = I
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = I & 4294967295
	if J != 7 {
		w = O
		u = J
		goto f
	}
	if base.I32_trunc_sat_f64_u(O) != 0 {
		w = O
		u = J
		goto f
	}
	goto e
z:
	bj = Fn3696(m, ah, 72)
	a = m.M
	j = bj
	goto A
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, s, k, B, n, t, u, o, C, D, ae, af, ag int32
	var ah, ai, aj, E, f, ak, al, am, F, an, ao, G, g, ap, aq, ar int32
	var H, as, at, au, av, I, aw, v, ax, ay, az, aA int32
	var d, p, aB, aC, e, aD, aE, J, K, aF, aG, aH, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY, L, N int64
	var aZ, O, a0, a1, a2, P, i, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, Q, R, bl, S, bm, bn, bo int64
	var w, bp, bq, br, bs, T, U, bt, bu, bv, bw, V, W, bx, by, X int64
	var bz, bA, bB, bC, bD, bE, x, q, bF, bG, bH, y int64
	var bI, Y, Z, c, j, aa, l, bJ, bK, bL, z, r, bM, A float64
	ab = m.G0
	b = ab - 2624
	m.G0 = b
	if 33030144 <= uint32(b+544) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+544)) < 131073 {
		goto l
	}
	Fn1427(m, b+544)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p == d {
		goto m
	}
	if p&4294967167 == 67 {
		goto m
	}
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = base.I32_trunc_sat_f64_u(bI)
	if base.B2i32(p != 7)|base.B2i32(s != 0) != 0 {
		goto x
	}
m:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
n:
	m.G0 = b + 2624
	return
a:
	return
x:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	B = k + l1
	Y = *(*float64)(unsafe.Add(a, uint32(B)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = Y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2800)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = base.I64_extend_i32_u(n)
	t = base.I32_trunc_sat_f64_u(Y)
	if n != 7 {
		goto o
	}
	if t != 0 {
		goto o
	}
	q = 7
	r = float64(0)
y:
	if q != 7 {
		y = q
		A = r
		goto p
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		y = q
		A = r
		goto p
	}
z:
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	Fn3806(m, b+2608, b, 6328, 1291832)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	y = bH
	A = bM
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	goto n
o:
	u = k + s
	o = k + t
	Z = float64(0)
	C = base.I32_wrap_i64(p)
	D = 67
	c = Z
	e = 7
	j = Z
A:
	if n == 72 {
		goto B
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	Fn2465(m, b+2608, b+384)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = aa
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = K
	if J != K {
		goto C
	}
	if base.F64_lt(c, aa) != 0 {
		goto q
	}
r:
	if e == 0 {
		goto z
	}
	q = e
	r = j
	goto y
b:
	P = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if C != 72 {
		goto D
	}
	if P != 1 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto s
	}
	g = base.I32_trunc_sat_f64_u(l)
E:
	if 2147483646 < uint32(g) {
		goto t
	}
	if base.F64_ne(l, base.F64_convert_i32_u(g)) != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ap) <= uint32(g) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aq) <= uint32(g) {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = *(*int64)(unsafe.Add(a, uint32(k+ar+g<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = i
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bl
	if base.I32_wrap_i64(R) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(s)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	bm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn2157(m, b+464, b+128, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
G:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bo
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if w == 0 {
		x = e
		z = j
		goto g
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	I = base.I32_trunc_sat_f64_u(bJ)
	if w != 7 {
		goto H
	}
	if I == 0 {
		x = e
		z = j
		goto g
	}
H:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	aw = Fn3786(m, b+112, 172576, 4)
	a = m.M
	if aw == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4685169679046541312
	goto n
J:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto u
	}
	f = base.I32_trunc_sat_f64_u(c)
K:
	if 2147483646 < uint32(f) {
		goto v
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ak) <= uint32(f) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(al) <= uint32(f) {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = *(*int64)(unsafe.Add(a, uint32(k+am+f<<3)))
	if h == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = h
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	if base.I32_wrap_i64(N) != 0 {
		goto M
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(t)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	Fn2157(m, b+480, b+240, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
M:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	goto b
B:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(c, base.F64_convert_i32_u(aj)) != 0 {
		goto J
	}
	goto r
q:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = c
	if n&127 != D {
		goto N
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aM
	Fn1679(m, b+2608, b+304, b+288)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	goto b
C:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aI
	af = Fn3800(m, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != -1 {
		goto r
	}
	goto q
N:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	Fn2471(m, b+2608, b+336, b+320)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	goto b
u:
	if base.F64_gt(c, float64(0)) != 0 {
		goto O
	}
	E = 0
P:
	f = E
	goto K
O:
	E = -1
	goto P
h:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = L
	goto i
v:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn2471(m, b+496, b+272, b+256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
L:
	if h&4398046511104 != 0 {
		F = b + 2608
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
d:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Q
	goto e
c:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bi
	Fn2471(m, b+2608, b+192, b+176)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	goto f
D:
	if C&-129 != D {
		goto c
	}
	if P != 1 {
		goto c
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bc
	Fn1679(m, b+2608, b+224, b+208)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = be
	goto f
s:
	if base.F64_gt(l, float64(0)) != 0 {
		goto Q
	}
	G = 0
R:
	g = G
	goto E
Q:
	G = -1
	goto R
t:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	Fn2471(m, b+2608, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a8
	goto f
F:
	if i&4398046511104 != 0 {
		H = b + 2608
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
g:
	c = base.F64_add(c, float64(1))
	e = x
	j = z
	goto A
I:
	if e == 0 {
		goto S
	}
	if e != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto w
	}
S:
	br = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
j:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bL = *(*float64)(unsafe.Add(a, uint32(b)+512))
	x = bE
	z = bL
	goto g
w:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = j
	v = base.I32_wrap_i64(w)
	if v < 6 {
		goto k
	}
	if base.B2i32(I == 0)&base.B2i32(v == 7) != 0 {
		goto k
	}
	if v|128 == 195 {
		goto k
	}
	T = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	bt = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn1765(m, b+2608, b+96, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bw
k:
	V = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	Fn1710(m, b+2608, b+64, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bz
	if e != 1 {
		goto T
	}
	if X == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
		bK = *(*float64)(unsafe.Add(a, uint32(b)+464))
		*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_add(j, bK)
		goto j
	}
T:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	Fn1974(m, b+512, b+32, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, f, d, am, an, ao, t, u, v, q, i, ap, aq int32
	var ar, as, e, at, w, j, x, y, au, av, aw, ax, ay, az, z, A int32
	var B, r, k, aA, aB, aC, g, l, C, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, D, E, F, s, n, aQ, aR, aS, h, o int32
	var G, aT, aU, aV int32
	var c, H, aW, aX, aY, I, J, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, K, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, L, bx, N, by, bz, bA int64
	var O, P, Q, R, S, T, bB, bC, U, bD, V, bE, bF, W, bG, bH int64
	var bI, bJ, X, Y, bK, bL, bM, bN, bO, bP, bQ, bR, Z, aa, bS, bT int64
	var bU, bV, bW, bX, bY, bZ, ab, ac, ad, b0, b1, b2, b3, b4, p, b5 int64
	var b6, b7, b8, b9, ca, ae int64
	var cb, cc, af, cd, ag, ce, cf, cg, ch, ah, ai float64
	aj = m.G0
	b = aj - 3072
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+1024)) < 131073 {
		goto d
	}
	Fn1427(m, b+1024)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = f + l2
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	cb = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aW
	Fn3806(m, b+992, b+672, 85752, 1102184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if an != 7 {
		goto j
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(cc) == 0 {
		goto k
	}
j:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aY
	Fn3806(m, b+832, b+656, 89968, 1102256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	af = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = af
	t = base.I32_trunc_sat_f64_u(af)
	J = I & 4294967295
	if J != 7 {
		goto e
	}
	if t != 0 {
		goto e
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = a0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[6]))))
	q = u * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	ap = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(ap) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = i + v
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = 72
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(i)>>4)))) = uint8(ar)
	e = i
m:
	at = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	j = w + e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	x = e + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, w+x, int32(0), int32(32))
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	y = 0
	Fn3768(m, e, y, b+432)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+e))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(e)
	au = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if au == y {
		goto n
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	Fn1559(m, b+832, b+416, 89968, b+400, 1102328, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV == 0 {
		goto o
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
p:
	m.G0 = b + 3072
	return
a:
	return
f:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	Fn2464(m, b+832, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
g:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b4
	goto f
c:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[6]))))
	s = D * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	if uint32(aQ) <= uint32(n) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))) = n + F
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(n)>>4)))) = uint8(E)
	h = n
r:
	o = f + h
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	bY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	Fn3768(m, h, G, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(h)
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ac
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	Fn1776(m, b+880, b+80, b+64, b+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto g
n:
	Fn3694(m, 42, 85048)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = base.F64_convert_i32_u(l2)
	ce = *(*float64)(unsafe.Add(a, uint32(d)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ce
	L = int64(*(*uint8)(unsafe.Add(a, uint32(d)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = L
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	Fn3806(m, b+832, b+384, 85784, 1102472)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	by = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = by
	if N != 1 {
		goto h
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_ne(cf, float64(0)) != 0 {
		goto h
	}
	bz = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	Fn3806(m, b+960, b+368, 84560, 1102544)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	Fn3806(m, b+928, b+352, 84576, 1102616)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = R
	S = 4680920066605187072
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Q
	bB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	Fn2464(m, b+832, b+336, b+320, b+304)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	U = 37
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = ag
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bD
	cg = *(*float64)(unsafe.Add(a, uint32(d)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ag
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+576)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = V
	ch = *(*float64)(unsafe.Add(a, uint32(d)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = ch
	if V != 6 {
		goto s
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	Fn1927(m, b+768, b+208)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(W+-1) {
		goto t
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto i
	}
	goto c
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ba
	Fn2472(m, b+816, b+640, b+624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	if bb != 1 {
		goto b
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.F64_ne(cd, float64(-1)) != 0 {
		goto b
	}
	if J != 72 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+t)+12))
	if ax == 0 {
		goto v
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bd
	Fn3806(m, b+944, b+544, 88560, 1102400)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	Fn2464(m, b+832, b+528, b+512, b+496)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
l:
	as = Fn3696(m, v, 72)
	a = m.M
	e = as
	goto m
u:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	Fn3806(m, b+912, b+608, 88560, 1669976)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	Fn2464(m, b+832, b+592, b+576, b+560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
v:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	A = 72
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[6]))))
	r = z * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	if uint32(aA) <= uint32(k) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7]))) = k + B
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(k)>>4)))) = uint8(A)
	g = k
x:
	l = f + g
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bl
	Fn3768(m, g, C, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(g)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = K
	bm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bo
	Fn1774(m, b+832, b+464, b+448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
w:
	aC = Fn3696(m, B, A)
	a = m.M
	g = aC
	goto x
s:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	Fn3806(m, b+848, b+288, 86128, 1670192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Z
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bX
	Fn2469(m, b+896, b+272, b+256, b+240, b+224)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
i:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	Fn3806(m, b+864, b+176, 86128, 1103984)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = 7
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	bK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bP
	Fn2469(m, b+880, b+160, b+144, b+128, b+112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
t:
	if W == 0 {
		goto c
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	aK = Fn3680(m, b+192)
	a = m.M
	if aK == 0 {
		goto c
	}
	goto i
q:
	aS = Fn3696(m, F, E)
	a = m.M
	h = aS
	goto r
o:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto p
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, X, Y, Z, aa, ab, ac, ad, g, ae, af, ag int32
	var q, e, r, ah, f, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var c, aF, aG, s, aH, aI, aJ, aK, h, aL, aM, aN, aO, t, u, aP int64
	var aQ, v, aR, aS, aT, aU, aV, aW, i, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, w, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, j, bn, bo, bp, bq, br, x, y, z, A, B, bs int64
	var bt, C, bu, bv, D, bw, bx, by, bz, E, bA, bB, F, G int64
	var H, I, k, J, l, bC, d, K, n, o, p, L, N, O, P, Q float64
	var R, S float64
	T = m.G0
	b = T - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+768)) < 131073 {
		goto f
	}
	Fn1427(m, b+768)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aG
	Fn725(m, b+2832, l1, b+512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(s+-1) {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
h:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g = base.I32_wrap_i64(v)
	if g != 33 {
		goto m
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aS
	Fn1896(m, b+560, b+400)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aU
	ae = Fn3786(m, b+384, 26712, 6)
	a = m.M
	l = base.F64_convert_i32_s(ae)
n:
	if base.F64_eq(l, float64(0)) != 0 {
		d = l
		goto o
	}
	bC = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.F64_convert_i32_u(base.B2i32(v&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bC) != 0))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = d
	K = float64(0)
	if base.F64_gt(d, K)|base.F64_lt(d, K) != 1 {
		p = d
		goto p
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	Fn3806(m, b+2832, b+368, 86176, 1119968)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	n = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	q = ag + l1
	o = *(*float64)(unsafe.Add(a, uint32(q)+232))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q)+240)))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = o
	if i != 1 {
		goto q
	}
	f = base.B2i32(e == 1) & base.F64_eq(n, o)
c:
	p = base.F64_convert_i32_s(f)
p:
	L = float64(0)
	if base.F64_gt(p, L)|base.F64_lt(p, L) != 1 {
		goto b
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	Fn3806(m, b+736, b+320, 86584, 1120040)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	Fn3806(m, b+720, b+304, 88696, 1120112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	ak = Fn3786(m, b+288, 88712, 9)
	a = m.M
	if ak == 0 {
		goto r
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	Fn3806(m, b+704, b+272, 86584, 1120184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn3806(m, b+688, b+256, 3152, 1120256)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn725(m, b+672, l1, b+240)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(w+-1) {
		goto s
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+672))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto i
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	if 1 < uint64(j+-1) {
		goto t
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto j
	}
b:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2848
	return
a:
	return
u:
	Fn3694(m, 42, 85048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 85048)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	Fn3806(m, b+2832, b+480, 88288, 1119752)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = k
	if 1 < uint64(h+-1) {
		goto w
	}
	J = float64(0)
	if base.F64_gt(k, J)|base.F64_lt(k, J) == 1 {
		goto k
	}
	goto b
l:
	if s == 0 {
		goto h
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	X = Fn3680(m, b+496)
	a = m.M
	if X == 0 {
		goto h
	}
	goto g
k:
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	Fn3806(m, b+752, b+448, 88288, 1119824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if ab == 0 {
		goto x
	}
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = u
	aP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = u
	Fn1559(m, b+2832, b+432, 88304, b+416, 1119896, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
w:
	if h == 0 {
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	Z = Fn3680(m, b+464)
	a = m.M
	if Z == 0 {
		goto b
	}
	goto k
x:
	Fn3694(m, 42, 85048)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = base.F64_convert_i32_u(base.B2i32(2 < uint32(g&-5)) & base.B2i32(g&-129 != 67))
	goto n
q:
	r = base.I32_wrap_i64(i)
	if r&-129 != 67 {
		goto y
	}
	if e&127 == 67 {
		aX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
		aY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
		*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
		*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
		ah = Fn3787(m, b+352, b+336)
		a = m.M
		f = ah
		goto c
	}
y:
	if r != e {
		f = 0
		goto c
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(o))
	goto c
r:
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	Fn3806(m, b+704, b+64, 88288, 1120832)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if 1 < uint64(D+-1) {
		goto z
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+704))
	S = float64(0)
	if base.F64_gt(R, S)|base.F64_lt(R, S) == 1 {
		goto e
	}
	goto b
i:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bg
	Fn3806(m, b+656, b+208, 86584, 1120328)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bi
	Fn3806(m, b+640, b+192, 3152, 1120400)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	Fn3806(m, b+624, b+176, 88288, 1120472)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	goto d
s:
	if w == 0 {
		goto d
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	ao = Fn3680(m, b+224)
	a = m.M
	if ao == 0 {
		goto d
	}
	goto i
j:
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = br
	Fn3806(m, b+2832, b+144, 86584, 1120544)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn3806(m, b+2832, b+128, 3152, 1120616)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	Fn3806(m, b+608, b+112, 88288, 1120688)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aw == 0 {
		goto v
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = B
	bs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	C = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn1559(m, b+592, b+96, 88304, b+80, 1120760, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
t:
	if j == 0 {
		goto b
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	as = Fn3680(m, b+160)
	a = m.M
	if as == 0 {
		goto b
	}
	goto j
e:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz
	Fn3806(m, b+672, b+32, 88288, 1120904)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aB == 0 {
		goto u
	}
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = E
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1559(m, b+656, b+16, 88304, b, 1120976, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
z:
	if D == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	az = Fn3680(m, b+48)
	a = m.M
	if az == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, k, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, l, n, o, aq, ar, as, at, au, av, aw, ax, ay, p, q, r int32
	var az, aA, aB int32
	var c, aC, aD, aE, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN, g, h int64
	var aO, aP, t, u, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, v, a3, w, a4, a5, a6, x, a7, a8, a9, y, ba, bb, bc, z int64
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, A, bx, by, bz, B, bA, bB, bC, C, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	var bW, D, E int64
	var bX, bY, F, G, bZ, b0, b1, b2, d, H, i, I, b3, b4, e, J float64
	var j, K float64
	L = m.G0
	b = L - 4656
	m.G0 = b
	k = 33030144
	if uint32(k) <= uint32(b+560) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+560)) < 131073 {
		goto e
	}
	Fn1427(m, b+560)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
b:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aD
	Fn3806(m, b+544, b+480, 149136, 1248416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Q != 7 {
		goto f
	}
k:
	bX = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.I32_trunc_sat_f64_u(bX) != 0 {
		goto f
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aF
	Fn3806(m, b+528, b+464, 5712, 1248488)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if S != 7 {
		goto l
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(bY) == 0 {
		goto c
	}
l:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aH
	Fn3806(m, b+512, b+448, 5712, 1248560)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	Fn759(m, b+2608, b, b+432)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(s+-1) {
		goto m
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) == 1 {
		goto c
	}
g:
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aN
	Fn3806(m, b+2608, b+400, 5712, 1248632)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l2))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = g
	Fn3806(m, b+544, b+384, 149136, 1248416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if Y == 7 {
		goto k
	}
f:
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aP
	Fn3806(m, b+2608, b+368, 149136, 1248704)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aR
	Fn3806(m, b+2608, b+352, 5712, 1248776)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	ab = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if ab == 0 {
		goto n
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn1559(m, b+2608, b+336, 5712, b+320, 1248848, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	Fn3806(m, b+2608, b+304, 149136, 1248920)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a1
	f = b + 544
o:
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = a2
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = v
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	Fn3806(m, b+2608, b+288, 86328, 1248992)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = w
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a4
	if w != 1 {
		goto p
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(bZ, float64(5)) != 0 {
		goto d
	}
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	Fn3806(m, b+2608, b+272, 86328, 1249064)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	if x != 1 {
		goto q
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(b0, float64(6)) != 0 {
		goto d
	}
q:
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a9
	Fn3806(m, b+2608, b+256, 86328, 1249136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ba
	if y != 1 {
		goto r
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_eq(b1, float64(18)) != 0 {
		goto d
	}
r:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bc
	Fn3806(m, b+2608, b+240, 86328, 1249208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = z
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bd
	if z != 1 {
		goto h
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.F64_ne(b2, float64(27)) != 0 {
		goto h
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	Fn3806(m, b+2608, b+224, 86568, 1249280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bh
	if uint32(k) <= uint32(b+2608) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+2608)) < 131073 {
		goto i
	}
	Fn1427(m, b+2608)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	al = Fn3786(m, b+208, 148928, 4)
	a = m.M
	if al != 0 {
		goto b
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 9 {
		goto s
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	Fn1996(m, b+2608, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bn
t:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if bs == 1 {
		l = b + 528
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	Fn1523(m, b+2608, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = b + 2608
u:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
w:
	if o&2 != 0 {
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	Fn3806(m, b+2608, b+144, 146088, 1249424)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = A
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bx
	if base.I32_wrap_i64(A) != 7 {
		goto x
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if base.I32_trunc_sat_f64_u(b3) == 0 {
		goto b
	}
x:
	by = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	Fn3806(m, b+2608, b+128, 86328, 1249496)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = B
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bA
	if B != 1 {
		goto y
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(b4, float64(4)) != 0 {
		goto b
	}
y:
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	Fn3806(m, b+2608, b+112, 146088, 1249568)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = C
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bD
	if base.I32_wrap_i64(C) == 0 {
		goto z
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	Fn1559(m, b+2608, b+96, 5712, b+80, 1249640, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn3806(m, b+496, b+64, 146088, 1249712)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		f = b + 496
		goto o
	}
a:
	return
z:
	Fn3694(m, 42, 85048)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 85048)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 4656
	return
A:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	Fn3806(m, b+2608, b, 147208, 1249856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto j
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto j
m:
	if s == 0 {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aL
	V = Fn3680(m, b+416)
	a = m.M
	if V == 0 {
		goto g
	}
	goto c
d:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 9 {
		goto B
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1996(m, b+2608, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bN
C:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if bS == 1 {
		p = b + 544
		goto D
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn1523(m, b+2608, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = b + 2608
D:
	e = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
F:
	if r&2 != 0 {
		goto b
	}
	goto A
s:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	Fn3806(m, b+2608, b+192, 48512, 1249352)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	goto t
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto G
	}
	H = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), H)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto H
	}
	I = i
I:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
G:
	o = n
	goto w
H:
	I = base.F64_add(i, H)
	goto I
B:
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	Fn3806(m, b+2608, b+48, 48512, 1249784)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	goto C
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto J
	}
	J = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), J)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto K
	}
	K = j
L:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
J:
	r = q
	goto F
K:
	K = base.F64_add(j, J)
	goto L
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, b, ae, af, ag, ah, ai, w, x, aj, ak, g, al, am, an, y int32
	var d, ao, z, ap, aq, ar, as, at, au, av, aw, A, l, ax, ay, az int32
	var B, c, C, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var e, aM, aN, f, aO, aP, D, aQ, aR, n, aS, aT, aU, aV, E, aW int64
	var aX, F, o, p, aY, aZ, a0, a1, a2, a3, a4, a5, a6, G, H, a7 int64
	var a8, a9, ba, q, bb, bc, bd, be, I, h, i, bf, bg, J, bh, K int64
	var bi, bj, bk, bl, bm, bn, L, r, N, O, bo, bp, bq, br, bs, bt int64
	var bu, bv, P, bw, Q, bx, by, bz, bA, bB, bC, bD, bE, bF, R, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, S int64
	var s, T, t, U, V, u, v, bS, bT, bU, bV, W, X, j, k, Y float64
	var bW, Z, aa, ab, bX, bY, bZ, b0, ac float64
	ad = m.G0
	b = ad - 2656
	m.G0 = b
	if 33030144 <= uint32(b+608) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ae-(b+608)) < 131073 {
		goto c
	}
	Fn1427(m, b+608)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	Fn3806(m, b+576, b+464, 147224, 1526552)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	s = *(*float64)(unsafe.Add(a, uint32(b)+576))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = s
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aP
	Fn3806(m, b+512, b+448, 147936, 1526624)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = D
	T = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = T
	if base.I32_wrap_i64(D) != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto b
	}
h:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aR
	Fn3806(m, b+512, b+432, 147224, 1526696)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n
	t = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = t
	if f != 1 {
		goto i
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(s, t) != 0 {
		goto b
	}
d:
	E = 7
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aX
	Fn3806(m, b+512, b+384, 204528, 1526768)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = F
	U = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = U
	if base.I32_wrap_i64(F) != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	V = float64(0)
	o = E
	u = V
	p = 7
	v = V
e:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aZ
	Fn3806(m, b+512, b+368, 147016, 1526840)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a1
	bS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn3806(m, b+512, b+352, 86328, 1526912)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a4
	bT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn3806(m, b+512, b+336, 147024, 1526984)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+512))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	y = 5
	Fn1511(m, b+544, y)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = g + base.I32_trunc_sat_f64_u(bV)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(a6)
	ao = 1799
	*(*uint16)(unsafe.Add(a, uint32(d)+19)) = uint16(ao)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = bT
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bS
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bU
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = G
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if z != 0 {
		goto l
	}
	ap = Fn3774(m, 211296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(ap)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	Fn2020(m, b+512, b+320, 1082816, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	switch base.I32_wrap_i64(o) {
	case 0:
		goto n
	default:
	case 7:
		goto o
	}
p:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = be
	Fn1559(m, b+512, b+288, 5336, b+272, 1527056, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	X = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	h = I
	j = X
	i = p
	k = v
q:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	Fn3806(m, b+512, b+256, 5336, 1527128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	Y = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = Y
	if base.I32_wrap_i64(J) != 7 {
		o = h
		u = j
		p = i
		v = k
		goto e
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		o = h
		u = j
		p = i
		v = k
		goto e
	}
	switch base.I32_wrap_i64(h) {
	case 0:
		goto r
	default:
	case 7:
		goto s
	}
t:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	Fn1559(m, b+512, b+240, 5336, b+224, 1527200, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+512))
	N = bm
	aa = bW
	l = g
	O = i
	ab = k
u:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	Fn3806(m, b+512, b+208, 158224, 1527272)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = br
	bX = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bs = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn3806(m, b+512, b+192, 147240, 1527344)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bY = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	Fn3806(m, b+512, b+176, 164048, 1527416)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = P
	bw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	B = 5
	Fn1511(m, b+528, B)
	a = m.M
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	c = l + base.I32_trunc_sat_f64_u(b0)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ab
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = bX
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bY
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = bZ
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if C != 0 {
		goto v
	}
	aA = Fn3774(m, 211352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aA)
	Q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	Fn2020(m, b+512, b+160, 1082888, b+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC == 0 {
		goto x
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn1559(m, b+512, b+128, 147224, b+112, 1527488, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
y:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2656
	return
a:
	return
z:
	Fn3694(m, 42, 85048)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn3694(m, 42, 85048)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bF
	Fn3806(m, b+512, b+96, 204552, 1527560)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+512))
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(l1))) = ac
	switch base.I32_wrap_i64(R) {
	case 0:
		goto B
	default:
	case 7:
		goto C
	}
D:
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	Fn1559(m, b+512, b+48, 5336, b+32, 1527704, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) == 0 {
		goto z
	}
f:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn1559(m, b+512, b+16, 204552, b, 1527776, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto y
i:
	w = base.I32_wrap_i64(n)
	x = base.I32_wrap_i64(f)
	if x&-129 != 67 {
		goto E
	}
	if w&-129 == 67 {
		goto F
	}
E:
	if x != w {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(t) {
		goto d
	}
	goto b
F:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	aj = Fn3787(m, b+416, b+400)
	a = m.M
	if aj == 0 {
		goto b
	}
	goto d
g:
	Z = *(*float64)(unsafe.Add(a, uint32(b)+560))
	N = r
	aa = Z
	l = A
	O = r
	ab = Z
	goto u
k:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = L
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	r = L
	A = aw
	goto g
l:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(z)
	goto m
n:
	Fn3694(m, 42, 85048)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto p
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	q = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	W = *(*float64)(unsafe.Add(a, uint32(b)+560))
	h = q
	j = W
	i = q
	k = W
	goto q
r:
	Fn3694(m, 42, 85048)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto t
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bh
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	r = K
	A = g
	goto g
v:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(C)
	goto w
x:
	Fn3694(m, 42, 85048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn3694(m, 42, 85048)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if base.I32_trunc_sat_f64_u(ac) != 0 {
		goto D
	}
	if base.I32_wrap_i64(f) == 0 {
		goto A
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn1559(m, b+512, b+80, 204528, b+64, 1527632, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, Y, Z, l, c, aa, ab, ac, ad, i, ae, af, ag, ah, ai int32
	var aj, n, ak, s, al, am, an, ao, t, e, ap, u, aq, ar, o, v int32
	var as, at, au, av, aw, ax int32
	var d, p, w, ay, az, aA, aB, aC, aD, aE, aF, q, j, x, aG, aH int64
	var aI, y, r, z, aJ, A, B, C, D, f, E, F, aK, aL, G, aM int64
	var H, I, J, aN, aO, K, aP, aQ, L, aR, aS, aT, N, aU, aV, aW int64
	var O, aX, aY, aZ, a0, a1, a2, a3, a4, P, a5, g, Q, R, a6, a7 int64
	var S, h, a8, a9, T, k, ba, U, bb, bc, V, bd, be, bf, bg, bh float64
	var bi, bj, bk, W, bl, bm, bn, bo float64
	X = m.G0
	b = X - 2832
	m.G0 = b
	if 33030144 <= uint32(b+784) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Y-(b+784)) < 131073 {
		goto d
	}
	Fn1427(m, b+784)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	S = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	h = base.F64_convert_i32_u(l1)
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	if p != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto e
	}
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	ay = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	Fn3806(m, b+736, b+416, 147936, 1410632)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if ab != 7 {
		goto j
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(a9) == 0 {
		goto k
	}
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aA
	Fn3806(m, b+752, b+400, 149152, 1410704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
	i = b + 768
f:
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	T = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = h
	j = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	k = *(*float64)(unsafe.Add(a, uint32(i)))
	if q != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto g
	}
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	ba = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = x
	aG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aG
	Fn3806(m, b+720, b+368, 149152, 1410848)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
	y = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = y
	U = *(*float64)(unsafe.Add(a, uint32(b)+768))
	r = y & 4294967295
	if r != 7 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto n
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = U
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto o
	}
	Fn3723(m, l1)
	a = m.M
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = k
	if 3 <= uint32(base.I32_wrap_i64(j)) {
		goto b
	}
c:
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	bo = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(l0))) = bo
	m.G0 = b + 2832
	return
a:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = p
	aD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	Fn3806(m, b+640, b+432, 5336, 1410776)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	i = b + 736
	goto f
k:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 0
	i = b + 768
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	aH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	Fn3806(m, b+720, b+384, 5336, 1410920)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
p:
	Fn3694(m, 42, 85048)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3694(m, 42, 85048)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	Q = 4685844229430181888
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn1509(m, b+608, b+144, b+128, b+112, b+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	Fn3692(m, b+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3723(m, l1)
	a = m.M
	goto c
n:
	if j != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto h
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bb
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aJ
	Fn3806(m, b+640, b+192, 147936, 1410992)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = B
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	ah = Fn3804(m, b+176, b+160)
	a = m.M
	if ah != 0 {
		goto r
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f
	E = 4685847527965065216
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	Fn1509(m, b+528, b+64, b+48, b+32, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	Fn3692(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = k
	n = base.I32_wrap_i64(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(n)
	if uint32(n) < 3 {
		V = k
		s = n
		goto s
	}
	Fn3723(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	bc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	V = bc
	s = ak
s:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = V
	G = base.I64_extend_i32_u(s) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	Fn3806(m, b+640, b+352, 149152, 1411064)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = I
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	bd = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aN
	Fn3806(m, b+640, b+336, 158224, 1411136)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bf
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = K
	aP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aP
	Fn3806(m, b+640, b+320, 158240, 1411208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	bh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = bh
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aR
	Fn3806(m, b+640, b+304, 158256, 1411280)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+640))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+648))
	t = 5
	Fn1511(m, b+656, t)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(b)+656))
	e = l + base.I32_trunc_sat_f64_u(bj)
	bk = *(*float64)(unsafe.Add(a, uint32(b)+736))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = bk
	aT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(aQ)
	ap = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ap)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = be
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bg
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bi
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	if u != 0 {
		goto t
	}
	aq = Fn3774(m, 192360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(aq)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	aU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	Fn2020(m, b+640, b+288, 1075040, b+272)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 37
	W = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = h
	if o != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+664))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+656))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bm
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = base.I64_extend_i32_u(v) & 255
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(O)
	if uint32(base.I32_wrap_i64(O)) < 3 {
		goto v
	}
	Fn3723(m, l1)
	a = m.M
v:
	if v&255 == 0 {
		goto q
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	Fn1559(m, b+704, b+224, 149152, b+208, 1411352, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto u
i:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = base.I64_extend_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = W
	if o == 0 {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a4
	Fn1559(m, b+704, b+256, 5336, b+240, 1411424, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bn = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = bn
	P = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(P)
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto c
	}
	goto b
	goto b
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var Q, a, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var p, af, ag, ah, q, ai, aj, g, ak, al, am, an, ao, ap, aq, r int32
	var ar, as, at, s, t, l, h, au, av, aw, ax, e, u, ay, i, az int32
	var c, aA, aB, v, aC, d, w, x, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, y, z, aN, aO, A, B, aP, aQ, C, D, E, F, aR, aS int64
	var aT, aU, aV, aW, f, n, aX, aY, aZ, a0, j, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, o, bb, bc, bd, be, bf, bg, bh, bi, G, H int64
	var k, bj, bk, bl, bm, I, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var J, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN int64
	var bO, bP, K, L, bQ, N, O, bR, P float64
	Q = m.G0
	a = Q - 2944
	m.G0 = a
	if 33030144 <= uint32(a+896) {
		goto d
	}
	R = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(R-(a+896)) < 131073 {
		goto d
	}
	Fn1427(m, a+896)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	c = 0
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
	Fn914(m, a+880, l1)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	Fn3806(m, a+848, a+576, 158256, 1420064)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = v
	aC = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aC
	switch base.I32_wrap_i64(v) {
	case 0:
		goto h
	default:
	case 7:
		goto i
	}
j:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aI
	Fn1559(m, a+640, a+480, 158120, a+464, 1420136, 1)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aM
	Fn3806(m, a+640, a+448, 158104, 1420208)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = y
	aN = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aO
	Fn3806(m, a+640, a+432, 88760, 1420280)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = A
	aP = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aQ
	Fn3806(m, a+640, a+416, 149152, 1420352)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = C
	ac = *(*int32)(unsafe.Add(b, uint32(a)+824))
	if ac != 7 {
		goto k
	}
	bP = *(*float64)(unsafe.Add(b, uint32(a)+816))
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto l
	}
k:
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = E
	F = 7
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = F
	aR = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = F
	Fn1559(m, a+640, a+400, 88760, a+384, 1420424, 1)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aW
	Fn3806(m, a+640, a+368, 5336, 1420496)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f
	n = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = f
	K = *(*float64)(unsafe.Add(b, uint32(a)+816))
	p = base.I32_wrap_i64(f)
b:
	aX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a0
	Fn3806(m, a+768, a+352, 101344, 1420568)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = j
	a1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	a2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a6
	Fn2469(m, a+640, a+336, a+320, a+304, a+288)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ba
	Fn3806(m, a+752, a+272, 5336, 1420640)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = o
	bb = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bb
	L = *(*float64)(unsafe.Add(b, uint32(a)+752))
	if o != 1 {
		goto m
	}
	if f != 1 {
		goto b
	}
	if base.F64_ne(L, K) != 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = base.F64_convert_i32_u(l1)
	aj = *(*int32)(unsafe.Add(b, _consts[1]))
	g = aj + l1
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(g)+2592)))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bg
	bQ = *(*float64)(unsafe.Add(b, uint32(g)+2584))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = bQ
	bh = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bi
	Fn3806(m, a+640, a+224, 149152, 1420712)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = H
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	bj = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = G
	Fn2469(m, a+736, a+208, a+192, a+176, a+160)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+744))
	if 1 < uint64(I+-1) {
		goto n
	}
	N = *(*float64)(unsafe.Add(b, uint32(a)+736))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) != 1 {
		goto c
	}
f:
	ao = *(*int32)(unsafe.Add(b, uint32(a)+888))
	if ao == 0 {
		goto o
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bs
	Fn1559(m, a+640, a+128, 149152, a+112, 1420784, 1)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bw
	Fn3806(m, a+640, a+96, 158240, 1420856)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = J
	bx = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bx
	if base.I32_wrap_i64(J) == 7 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 2
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 0
g:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bH
	Fn1559(m, a+640, a+48, 158144, a+32, 1421000, 1)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bJ
l:
	at = 2
	s = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	t = int32(*(*uint16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[6]))))
	l = s * 12
	h = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[7])))
	au = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[8])))
	if uint32(au) <= uint32(h) {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[7]))) = h + t
	av = *(*int32)(unsafe.Add(b, _consts[9]))
	aw = 72
	*(*uint8)(unsafe.Add(b, uint32(av+int32(uint32(h)>>4)))) = uint8(aw)
	e = h
r:
	u = 0
	ay = *(*int32)(unsafe.Add(b, _consts[1]))
	i = ay + e
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = at
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(b, uint32(i))) = u
	bK = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	Fn3768(m, e, 0, a+16)
	b = m.M
	bM = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn3768(m, e, 1, a)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_u(e)
	m.G0 = a + 2944
	return
a:
	return
h:
	Fn3694(m, 42, 85048)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bO = *(*float64)(unsafe.Add(b, uint32(a)+864))
	if base.I32_trunc_sat_f64_u(bO) != 0 {
		goto j
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = d
	w = 4685862646249947136
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = d
	Fn1509(m, a+720, a+560, a+544, a+528, a+512)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
	Fn3692(m, a+496)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 85048)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto e
m:
	q = base.I32_wrap_i64(o)
	if q&-129 != 67 {
		goto t
	}
	if p&-129 == 67 {
		goto u
	}
t:
	if q != p {
		goto b
	}
	if base.I32_trunc_sat_f64_u(L) != base.I32_trunc_sat_f64_u(K) {
		goto b
	}
	goto e
u:
	bc = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bf
	ai = Fn3787(m, a+256, a+240)
	b = m.M
	if ai == 0 {
		goto b
	}
	goto s
c:
	an = 2
	*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[24]))) = uint8(an)
	*(*int64)(unsafe.Add(b, uint32(g)+uint32(_consts[25]))) = 4607182418800017408
	goto f
n:
	if I == 0 {
		goto c
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bo
	am = Fn3680(m, a+144)
	b = m.M
	if am != 0 {
		goto f
	}
	goto c
p:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 2
	bR = *(*float64)(unsafe.Add(b, uint32(a)+848))
	r = base.I32_trunc_sat_f64_u(bR)
	if r != 0 {
		goto v
	}
	P = float64(1)
w:
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = P
	if r != 0 {
		goto g
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bB
	Fn1559(m, a+640, a+80, 158224, a+64, 1420928, 1)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+648))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+640))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bD
	goto g
v:
	P = float64(0)
	goto w
q:
	ax = Fn3696(m, t, 72)
	b = m.M
	e = ax
	goto r
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, p, i, aq, ar, as, at, au, A, av, B, l int32
	var q, aw, c, C, ax, D, r, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, E, n, s, aL, d, F, aM, G, t, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, u, a4 int32
	var a5, v, a6, a7, a8, a9 int32
	var e, ba, bb, H, bc, bd, be, bf, w, bg, bh, x, bi, bj, I, bk int64
	var J, g, K, L, N, O, bl, bm, bn, bo, bp, bq, br, bs, P, Q int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, R, bC, S, h, T, U, V int64
	var W, bD, bE, bF, bG, bH, bI, bJ, bK, X, Y, bL, bM, bN, bO, bP int64
	var bQ, bR, j, bS, bT, Z, bU, bV, aa, bW, bX, ab, ac, bY, bZ, ad int64
	var b0, b1, ae, b2, b3, af, b4, b5, ag, f, b6, b7, b8, b9 int64
	var o, y, z, ah, ca, cb, cc, ai, aj, cd, ce, cf, cg, ak, al, ch float64
	var k, ci, cj float64
	_, _ = aq, ar
	am = m.G0
	b = am - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+944)) < 131073 {
		goto j
	}
	Fn1427(m, b+944)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bb
	Fn3806(m, b+784, b+592, 86328, 1283840)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+784))
	H = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if H != 1 {
		goto q
	}
	if base.F64_eq(o, float64(31)) != 0 {
		goto b
	}
	if base.F64_eq(o, float64(13)) != 0 {
		goto b
	}
	if base.F64_eq(o, float64(19)) != 0 {
		goto b
	}
	if base.F64_eq(o, float64(22)) != 0 {
		goto k
	}
l:
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	Fn3806(m, b+928, b+576, 86328, 1284416)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+936))
	if u < 6 {
		goto f
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ci) == 0) != 0 {
		goto f
	}
	if u|128 == 195 {
		goto f
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	bU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bV
	aa = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Z
	Fn1765(m, b+912, b+560, b+544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
r:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	ac = 4685160058319798272
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ab
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bZ
	Fn1710(m, b+896, b+528, b+512)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if v < 6 {
		goto g
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cj) == 0) != 0 {
		goto g
	}
	if v|128 == 195 {
		goto g
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b1
	ae = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ad
	Fn1765(m, b+880, b+496, b+480)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
s:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = af
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b5
	ag = 4685161432709332992
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = af
	Fn1710(m, b+864, b+464, b+448)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	Fn1509(m, b+656, b+432, b+416, b+400, b+384)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b9
	Fn3692(m, b+368)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2992
	return
h:
	Fn3694(m, 42, 86776)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn3694(m, 42, 86776)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn3694(m, 42, 85048)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3694(m, 42, 85048)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 37
	bA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(l1)
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aK + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[26]))))
	ce = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = R
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bC
	n = b + 744
	s = b + 320
	aL = m.G0
	d = aL - 48
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if F == 6 {
		goto w
	}
	if F != 33 {
		goto x
	}
	aM = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*float64)(unsafe.Add(a, uint32(s)))
	t = G + base.I32_trunc_sat_f64_u(cf)
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if aN == aM {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aO != 0 {
		goto z
	}
y:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = S
d:
	U = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	Fn1891(m, n, d)
	a = m.M
m:
	m.G0 = d + 48
	W = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if 1 < uint64(W+-1) {
		goto A
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+744))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) == 1 {
		goto n
	}
	goto i
b:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bh
	Fn3806(m, b+928, b+160, 147208, 1283912)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+928))
	x = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if base.I32_wrap_i64(x) != 7 {
		k = z
		j = x
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	A = base.I32_trunc_sat_f64_u(z)
	if A != 0 {
		goto B
	}
	ah = float64(1)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ah
	if A != 0 {
		k = z
		j = x
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bj
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	B = av + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[26]))))
	ca = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	bk = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bk
	l = b + 768
	q = b + 144
	aw = m.G0
	c = aw - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if C == 6 {
		goto D
	}
	if C != 33 {
		goto E
	}
	ax = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, uint32(q)))
	r = D + base.I32_trunc_sat_f64_u(cb)
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay == ax {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if az != 0 {
		goto G
	}
F:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = J
e:
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	Fn1891(m, l, c)
	a = m.M
o:
	m.G0 = c + 48
	O = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(O+-1) {
		goto H
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto p
	}
	goto h
k:
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bd
	Fn3806(m, b+928, b+352, 147208, 1284128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bf
	Fn3806(m, b+912, b+336, 172280, 1284200)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+912))
	w = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if base.I32_wrap_i64(w) != 7 {
		k = y
		j = w
		goto c
	}
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto v
	}
	k = y
	j = w
	goto c
q:
	p = base.I32_trunc_sat_f64_u(o)
	i = base.I32_wrap_i64(H)
	aq = base.B2i32(i != 1)
	if i != 1 {
		goto I
	}
	if p == 31 {
		goto b
	}
I:
	if i != 1 {
		goto J
	}
	if p == 13 {
		goto b
	}
J:
	ar = base.B2i32(i != 1)
	if i != 1 {
		goto K
	}
	if p == 19 {
		goto b
	}
K:
	if i != 1 {
		goto l
	}
	if p != 22 {
		goto l
	}
	goto k
B:
	ah = float64(0)
	goto C
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = *(*float64)(unsafe.Add(a, uint32(q)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(cc))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(int32(uint32(aD)>>4) & 1)
	goto o
E:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto o
G:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = *(*int64)(unsafe.Add(a, uint32(D+aA)))
	if g == 0 {
		K = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = K
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = K
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn3675(m, c+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
p:
	Fn1511(m, b+864, 4)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bo
	Fn3806(m, b+848, b+112, 376, 1283984)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	Fn1786(m, b+784, b+96, b+80)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = -2251799813685248
	P = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn2513(m, b+832, b+64, b+48, b+32, 0, b+760)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if aI == 0 {
		goto u
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	Fn1559(m, b+816, b+16, 147208, b, 1284056, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+816))
	k = cd
	j = bz
	goto c
H:
	if O == 0 {
		goto h
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	aE = Fn3680(m, b+128)
	a = m.M
	if aE == 0 {
		goto h
	}
	goto p
w:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*float64)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+base.I32_trunc_sat_f64_u(cg))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(aS)>>4) & 1)
	goto m
x:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto m
z:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = *(*int64)(unsafe.Add(a, uint32(G+aP)))
	if h == 0 {
		T = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = T
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = T
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		Fn3675(m, d+32, h)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
n:
	Fn1511(m, b+832, 4)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bG
	Fn3806(m, b+816, b+288, 376, 1284272)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	Fn1786(m, b+784, b+272, b+256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = -2251799813685248
	X = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	bL = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	Fn2513(m, b+800, b+240, b+224, b+208, 0, b+736)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if aX == 0 {
		goto t
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	Fn1559(m, b+784, b+192, 172280, b+176, 1284344, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	ch = *(*float64)(unsafe.Add(a, uint32(b)+784))
	k = ch
	j = bR
	goto c
A:
	if W == 0 {
		goto i
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bE
	aT = Fn3680(m, b+304)
	a = m.M
	if aT == 0 {
		goto i
	}
	goto n
f:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	goto r
g:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b3
	goto s
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, h, y, i, z, A, B, C, j int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var c, R, S, T, U, V, W, k, X, Y, l, d, n, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, e int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, f, g, aB, aC, aD, aE int64
	var aF, aG, o, p, aH, aI, aJ, aK, aL, aM, q int64
	var aN, aO, aP float64
	r = m.G0
	b = r - 4784
	m.G0 = b
	if 33030144 <= uint32(b+624) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+624)) < 131073 {
		goto b
	}
	Fn1427(m, b+624)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U
	Fn1150(m, b+2736, b+432, b+416)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l5))) = W
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if k != 7 {
		goto e
	}
	aN = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aN) == 0 {
		goto c
	}
e:
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Fn3806(m, b+608, b+400, 149152, 1450304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[29]))
	h = Fn3674(m, w, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 199
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(h)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	Z = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	Fn774(m, b+2736, b+384, l1, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l6))) = af
	if k == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aj
	Fn1559(m, b+2736, b+288, 149152, b+272, 1450376, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	Fn1559(m, b+2736, b+256, 158224, b+240, 1450448, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	j = C + l1
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ao
	aO = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aO
	D = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn1511(m, b+560, 2)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aq
	Fn3806(m, b+544, b+224, 159616, 1450520)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	ar = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aw
	Fn2469(m, b+528, b+208, b+192, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aA
	Fn1559(m, b+2736, b+144, 159616, b+128, 1450592, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 4611686018427387904
	if 33030144 <= uint32(b+2736) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+2736)) < 131073 {
		goto d
	}
	Fn1427(m, b+2736)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = f
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	Fn1101(m, b+2688, l1, b+112, b+96, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn492(m, l6, l1, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if L != 7 {
		goto h
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto c
	}
h:
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o
	p = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = p
	aH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn300(m, b+2736, l1, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
j:
	m.G0 = b + 4784
	return
a:
	return
g:
	Fn3694(m, 42, 85048)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3694(m, 42, 85048)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto j
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, b, am, an, ao, ap, A, B, l, e, aq, ar, as, at, d, au int32
	var f, C, D, av, E, aw, F, G, ax, g, h, ay, az, aA, aB, aC int32
	var H, aD, I, aE, n, o, p, J, aF, q, aG, aH, aI, aJ, aK, aL int32
	var aM, r, aN, aO, s, aP, aQ, aR, aS, aT, aU, aV, K, aW, L, aX int32
	var t, u, v, aY int32
	var c, N, O, aZ, a0, a1, a2, i, a3, a4, a5, a6, j, a7, a8, a9 int64
	var ba, P, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, Q, bl, bm, R int64
	var S, T, U, bn, bo, w, bp, bq, br, bs, x, y, bt, bu, V, W int64
	var bv, bw, X, bx, by, Y, bz, bA, Z, aa, bB, bC, ab, bD, bE, ac int64
	var bF, bG, ad, bH, bI, ae, af, ag, bJ, bK, bL, bM, bN, bO, k, bP int64
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6 int64
	var z, ah, ai, b7, b8, b9, aj, ak, ca, cb, cc float64
	al = m.G0
	b = al - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(am-(b+944)) < 131073 {
		goto f
	}
	Fn1427(m, b+944)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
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
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[6]))))
	l = A * 12
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	if uint32(aq) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = e + B
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	as = 37
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	d = e
n:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(au+d))) = ao
	f = d + 32
	C = 0
o:
	D = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	E = av + f
	*(*uint8)(unsafe.Add(a, uint32(E+-16))) = uint8(D)
	N = 0
	*(*int64)(unsafe.Add(a, uint32(E+-24))) = N
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aw + f
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(F+-8))) = N
	G = C + 2
	if 2 != G {
		f = f + 32
		C = G
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ax+d)+4)) = 2
	g = ap + d
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = z
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(O)
	h = base.I32_wrap_i64(O)
	if uint32(h) < 3 {
		goto g
	}
	Fn3723(m, d)
	a = m.M
	if h != 33 {
		goto g
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a0
	Fn1896(m, b+768, b+576)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	ay = Fn3786(m, b+560, 26696, 8)
	a = m.M
	ai = base.F64_convert_i32_s(ay)
p:
	if base.F64_eq(ai, float64(0)) != 0 {
		goto q
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn2475(m, b+752, b+96, b+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l3))) = a6
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = j
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	Fn2464(m, b+752, b+64, b+48, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	P = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = b7
	if uint32(base.I32_wrap_i64(P)) < 3 {
		goto r
	}
	Fn3723(m, d)
	a = m.M
r:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	H = Fn3674(m, aB, 6)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + aD
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + 653
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(H)
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE == 0 {
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto h
	}
	if o&2147483519 == 67 {
		goto h
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(b8) != 0) != 0 {
		p = n
		goto t
	}
h:
	p = b
t:
	bf = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bg
b:
	m.G0 = b + 2992
	return
a:
	return
m:
	at = Fn3696(m, B, 37)
	a = m.M
	d = at
	goto n
g:
	if h == 6 {
		goto u
	}
	ah = float64(0)
v:
	ai = ah
	goto p
u:
	ah = float64(1)
	goto v
w:
	Fn3694(m, 42, 85048)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	J = 0
	switch h {
	case 0:
		goto x
	default:
		q = J
	case 7:
		goto y
	}
i:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bm
	Fn3806(m, b+912, b+544, 84000, 1689128)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	U = 4681028368500523008
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bn
	Fn2464(m, b+752, b+528, b+512, b+496)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+752))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b9
	if 1 < uint64(w+-1) {
		goto z
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+928))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto c
	}
j:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = k
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn2475(m, b+752, b+192, b+176)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bS
	if q != 0 {
		goto w
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	Fn1559(m, b+752, b+160, 91560, b+144, 1395584, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bY
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[29]))
	K = Fn3674(m, aU, 6)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	L = K + aW
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 654
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(K)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX == 0 {
		goto A
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	t = b + 128
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u < 6 {
		goto k
	}
	if u&2147483519 == 67 {
		goto k
	}
	cc = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cc) != 0) != 0 {
		v = t
		goto B
	}
k:
	v = b + 112
B:
	b3 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto b
s:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bi
	goto b
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF == 0 {
		goto C
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto b
y:
	if base.I32_trunc_sat_f64_u(z) != 0 {
		q = J
		goto i
	}
	goto l
x:
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto l
	}
	q = 1
	goto i
C:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto b
c:
	br = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bs
	Fn3806(m, b+752, b+464, 84560, 1395440)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	Fn3806(m, b+880, b+448, 84576, 1395512)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bu
	Fn2040(m, b+864, b+432)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	W = 4680844200302870528
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	bv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	Fn1660(m, b+848, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if r < 6 {
		goto d
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ca) == 0) != 0 {
		goto d
	}
	if r|128 == 195 {
		goto d
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	bx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Y = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = X
	Fn1765(m, b+832, b+384, b+368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
D:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aa = 4685702117552291840
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	bB = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	Fn1710(m, b+816, b+352, b+336)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if s < 6 {
		goto e
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cb) == 0) != 0 {
		goto e
	}
	if s|128 == 195 {
		goto e
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ab
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	ac = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	Fn1765(m, b+800, b+320, b+304)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
E:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ad
	bH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bI
	ae = 4680844750058684416
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ad
	Fn1710(m, b+784, b+288, b+272)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	ag = 4685697719505780736
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	Fn2469(m, b+928, b+256, b+240, b+224, b+208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto j
z:
	if w == 0 {
		goto c
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	aI = Fn3680(m, b+480)
	a = m.M
	if aI != 0 {
		goto j
	}
	goto c
d:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bA
	goto D
e:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bG
	goto E
A:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto b
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, b, ag, ah, ai, c, aj, ak, d, al, am, an, r, f, ao, ap int32
	var aq, ar, as, at, au, g, D, av, h, E, aw, ax, ay, s, F, az int32
	var G, aA, i int32
	var j, e, aB, aC, aD, aE, aF, aG, k, H, aH, aI, aJ, aK, I, aL int64
	var aM, aN, t, aO, aP, u, aQ, J, aR, aS, K, L, aT, aU, N, O int64
	var aV, aW, aX, P, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, Q int64
	var a9, ba, bb, bc, R, bd, be, bf, bg, S, bh, bi, bj, l, bk, bl int64
	var bm, v, n, bn, bo, bp, T, bq, br, bs, bt, U, bu int64
	var o, w, x, y, bv, bw, z, p, bx, by, V, W, X, Y, A, Z float64
	var B, aa, bz, q, ab, ac, C, ad, ae float64
	_ = ao
	af = m.G0
	b = af - 2816
	m.G0 = b
	if 33030144 <= uint32(b+752) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+752)) < 131073 {
		goto g
	}
	Fn1427(m, b+752)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 37
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	c = ai + l1
	w = *(*float64)(unsafe.Add(a, uint32(c)+120))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if e != 7 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
i:
	m.G0 = b + 2816
	return
c:
	return
h:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aC
	Fn3806(m, b+736, b+496, 157384, 1372688)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	Fn3806(m, b+2800, b+480, 86568, 1372760)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l3))) = H
	d = base.I32_wrap_i64(k)
	if d != 33 {
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	Fn1896(m, b+672, b+464)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	al = Fn3786(m, b+448, 26712, 6)
	a = m.M
	x = base.F64_convert_i32_s(al)
o:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = x
	y = float64(0)
	if base.F64_ne(x, y) != 0 {
		goto p
	}
	t = 7
	z = y
j:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	Fn3806(m, b+2800, b+416, 86328, 1372904)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = u
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aQ
	p = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if u != 1 {
		goto q
	}
	if base.F64_eq(p, float64(1)) != 0 {
		goto k
	}
	if base.F64_eq(p, float64(0)) != 0 {
		goto l
	}
	if base.F64_ne(p, float64(11)) != 0 {
		goto e
	}
r:
	B = *(*float64)(unsafe.Add(a, uint32(c)+424))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = B
	aa = *(*float64)(unsafe.Add(a, uint32(b)+704))
	R = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if R != 1 {
		goto s
	}
	if h != 1 {
		goto d
	}
	if base.F64_ne(aa, B) != 0 {
		goto d
	}
a:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	Fn2464(m, l2, b+112, b+96, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	s = base.I32_wrap_i64(v)
	if s != 0 {
		goto m
	}
	F = base.I32_trunc_sat_f64_u(q)
	if F != 0 {
		goto m
	}
	if F != 0 {
		goto t
	}
	ab = float64(0)
u:
	C = ab
v:
	ad = float64(0)
	if base.F64_gt(C, ad)|base.F64_lt(C, ad) != 0 {
		ae = float64(1)
		goto w
	}
b:
	ae = float64(0)
w:
	U = 2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = ae
	bu = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	goto i
n:
	x = base.F64_convert_i32_u(base.B2i32(2 < uint32(d&-5)) & base.B2i32(d&-129 != 67))
	goto o
p:
	I = 7
	if k&4294967295 != I {
		goto x
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(bv) == 0 {
		t = I
		z = y
		goto j
	}
x:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	Fn3806(m, b+2800, b+432, 86176, 1372832)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	t = aN
	z = bw
	goto j
y:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bc
	av = Fn3787(m, b+176, b+160)
	a = m.M
	if av == 0 {
		goto b
	}
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
l:
	if d != 33 {
		goto A
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a6
	Fn1896(m, b+608, b+208)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a8
	au = Fn3786(m, b+192, 26696, 8)
	a = m.M
	Y = base.F64_convert_i32_s(au)
B:
	if base.F64_ne(Y, float64(0)) != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = o
	A = *(*float64)(unsafe.Add(a, uint32(c)+472))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = base.I64_extend_i32_u(g)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = A
	Z = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+712))
	if Q != 1 {
		goto C
	}
	if g != 1 {
		goto b
	}
	if base.F64_eq(Z, A) != 0 {
		goto a
	}
	goto b
k:
	if d != 33 {
		goto D
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a2
	Fn1896(m, b+624, b+144)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	at = Fn3786(m, b+128, 26696, 8)
	a = m.M
	W = base.F64_convert_i32_s(at)
E:
	if base.F64_ne(W, float64(0)) != 0 {
		goto a
	}
	goto b
e:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	aR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	K = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	ap = Fn3804(m, b+400, b+384)
	a = m.M
	if ap != 0 {
		goto F
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	N = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	aq = Fn3804(m, b+368, b+352)
	a = m.M
	if aq == 0 {
		goto z
	}
F:
	bx = *(*float64)(unsafe.Add(a, uint32(c)+456))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = bx
	O = int64(*(*uint8)(unsafe.Add(a, uint32(c)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = O
	aV = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	aX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aX
	ar = Fn3804(m, b+336, b+320)
	a = m.M
	if ar != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = o
	P = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = P
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a0
	as = Fn3804(m, b+304, b+288)
	a = m.M
	if as != 0 {
		goto a
	}
	goto b
q:
	r = base.I32_trunc_sat_f64_u(p)
	f = base.I32_wrap_i64(u)
	ao = base.B2i32(f != 1)
	if f != 1 {
		goto G
	}
	if r == 1 {
		goto k
	}
G:
	if f != 1 {
		goto H
	}
	if r == 0 {
		goto l
	}
H:
	if f != 1 {
		goto e
	}
	if r == 11 {
		goto r
	}
	goto e
D:
	if d == 6 {
		goto I
	}
	V = float64(0)
J:
	W = V
	goto E
I:
	V = float64(1)
	goto J
A:
	if d == 6 {
		goto K
	}
	X = float64(0)
L:
	Y = X
	goto B
K:
	X = float64(1)
	goto L
C:
	D = base.I32_wrap_i64(Q)
	if D&-129 != 67 {
		goto M
	}
	if g&127 == 67 {
		goto y
	}
M:
	if D != g {
		goto b
	}
	if base.I32_trunc_sat_f64_u(Z) == base.I32_trunc_sat_f64_u(A) {
		goto a
	}
	goto b
d:
	bz = *(*float64)(unsafe.Add(a, uint32(c)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = o
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+480)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	bj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	ax = Fn3804(m, b+240, b+224)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto a
s:
	E = base.I32_wrap_i64(R)
	if E&-129 != 67 {
		goto N
	}
	if h&127 == 67 {
		goto O
	}
N:
	if E != h {
		goto d
	}
	if base.I32_trunc_sat_f64_u(aa) != base.I32_trunc_sat_f64_u(B) {
		goto d
	}
	goto a
O:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	aw = Fn3787(m, b+272, b+256)
	a = m.M
	if aw != 0 {
		goto a
	}
	goto d
m:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	bn = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn2464(m, b+528, b+64, b+48, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+536))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+528))
	if v != 1 {
		goto P
	}
	i = base.B2i32(T == 1) & base.F64_eq(q, ac)
f:
	C = base.F64_convert_i32_s(i)
	goto v
t:
	ab = float64(1)
	goto u
P:
	G = base.I32_wrap_i64(T)
	if s&-129 != 67 {
		goto Q
	}
	if G&-129 == 67 {
		bq = *(*int64)(unsafe.Add(a, uint32(b)+2808))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(b)+2800))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
		bs = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(b))) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
		aA = Fn3787(m, b+16, b)
		a = m.M
		i = aA
		goto f
	}
Q:
	if s != G {
		i = 0
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(ac))
	goto f
}
func Fn1331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, ap, b, I, q, g, r, t, x, J, aq, ar, as, c, y, at int32
	var l, au, z, n, o, av, aw, v, K, ax, ay, L, N, az, aA, O int32
	var A, B, u, P, aB, aC, Q, aD, R, aE, S, T, h, i, j, f int32
	var d, U, aF, aG, aH, aI, aJ, aK, V, C, aL, aM, aN, aO, aP, aQ int32
	var W, X, D, Y, Z, aR, E, aS, aT, aU, aV, aW, aX int32
	var F, aY, e, aa, ab, aZ, a0, G, ac, a1, ad, H, k, a2, a3, a4 float64
	var ae, af, a5 float64
	var s, a6, a7, a8, a9, ba, ag, w, ah, bb, bc, bd, be, bf, ai, bg int64
	var bh, bi, bj, bk, bl, bm, bn, aj, ak, al, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, am, an, bB, bC, bD, bE, bF, bG, bH int64
	var ao int64
	_, _, _, _, _ = ay, aA, aB, aH, aJ
	p = 0
	ap = m.G0
	b = ap - 2688
	m.G0 = b
	I = -1
	q = p
	g = p
	r = p
	t = p
	x = p
	F = float64(0)
	J = p
i:
	if I == 1 {
		h = q
		i = g
		j = r
		f = t
		d = x
		k = F
		U = J
		goto c
	}
	if 33030144 <= uint32(b+592) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+592)) < 131073 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = F
	Fn1427(m, b+592)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	c = as + l1
	aY = *(*float64)(unsafe.Add(a, uint32(c)+1000))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = aY
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1008)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_extend_i32_u(y)
	e = base.F64_convert_i32_u(l1)
	if y != 33 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	Fn1896(m, b+464, b+328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	at = Fn3786(m, b+312, 26696, 8)
	a = m.M
	ab = base.F64_convert_i32_s(at)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ab
	ba = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ba
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ag
	l = b + 568
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+544))
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = e
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1024)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	bb = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bd
	Fn2464(m, b+432, b+296, b+280, b+264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+992)))
	G = *(*float64)(unsafe.Add(a, uint32(c)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = base.I64_extend_i32_u(z) & 255
	n = c + 992
	o = c + 984
	if 1 < uint32((z+-1)&255) {
		goto m
	}
	ac = float64(0)
	if base.F64_gt(G, ac)|base.F64_lt(G, ac) == 1 {
		goto e
	}
b:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = b + 2688
	return
a:
	aQ = int32(m.ExcTag)
	bH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aQ == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return
c:
	if U != 0 {
		goto p
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int64)(unsafe.Add(a, uint32(f))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	a2 = *(*float64)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = k
	bm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bn
	Fn3806(m, b+400, b+72, 176344, 1322288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = d
	al = int64(*(*uint8)(unsafe.Add(a, uint32(d)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	a3 = *(*float64)(unsafe.Add(a, uint32(d)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = k
	bo = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	bp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	Fn2469(m, b+384, b+56, b+40, b+24, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = aI + -1
	goto b
j:
	if y == 6 {
		goto q
	}
	aa = float64(0)
r:
	ab = aa
	goto k
q:
	aa = float64(1)
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = n
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	a1 = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	bg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bg
	Fn3806(m, b+544, b+232, 176344, 1322216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = b + 552
	K = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if K != 33 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	bh = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	Fn1896(m, b+416, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	bj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bk
	ax = Fn3786(m, b+200, 26696, 8)
	a = m.M
	H = base.F64_convert_i32_s(ax)
t:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = H
	if base.F64_eq(H, float64(0)) != 0 {
		goto b
	}
	ay = 0
	L = *(*int32)(unsafe.Add(a, _consts[30]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = N
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	if L < az {
		R = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	aA = 0
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if O <= A {
		P = A
		goto u
	}
	B = A
v:
	if B != 0 {
		goto w
	}
	u = 8
x:
	if u < O {
		B = u
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = u
	P = u
u:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = Fn1423(m, aC, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[32])) = Q
	if Q != 0 {
		goto y
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if z&255 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = e
	be = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	av = Fn3680(m, b+248)
	a = m.M
	if av == 0 {
		goto b
	}
	goto e
s:
	if K == 6 {
		goto z
	}
	ad = float64(0)
A:
	H = ad
	goto t
z:
	ad = float64(1)
	goto A
f:
	aE = *(*int32)(unsafe.Add(a, _consts[32]))
	S = aE + R*164 + -164
	T = b + 348
	if T == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	h = n
	i = v
	j = o
	f = l
	d = c
	k = e
	U = 0
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, _consts[30]))
	R = aD
	goto f
w:
	u = B << 1
	goto x
B:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[30]))
	V = -1
	*(*int32)(unsafe.Add(a, _consts[30])) = aK + V
	bt = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bu
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1040)))
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(C) & 255
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = a4
	if 1 < uint32((C+V)&255) {
		goto C
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+560))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(i))) = 37
	*(*int64)(unsafe.Add(a, uint32(d)+1032)) = 4607182418800017408
	aM = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+1040)) = uint8(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = k
	bx = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	Fn3806(m, b+528, b+168, 84560, 1322360)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = k
	bz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	Fn3806(m, b+496, b+152, 84576, 1322432)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = am
	an = 4684361812878032896
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = k
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	Fn2469(m, b+352, b+136, b+120, b+104, b+88)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
C:
	if C&255 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2660)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2676)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2680)) = k
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bw
	aL = Fn3680(m, b+184)
	a = m.M
	if aL != 0 {
		goto b
	}
	goto g
n:
	W = int32(bH)
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = b + 348
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Z == 0 {
		goto h
	}
	if Y == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == Y {
		goto D
	}
	E = 0
E:
	if E != 0 {
		a5 = *(*float64)(unsafe.Add(a, uint32(b)+2680))
		aS = *(*int32)(unsafe.Add(a, uint32(b)+2676))
		aT = *(*int32)(unsafe.Add(a, uint32(b)+2672))
		aU = *(*int32)(unsafe.Add(a, uint32(b)+2668))
		aV = *(*int32)(unsafe.Add(a, uint32(b)+2664))
		aW = *(*int32)(unsafe.Add(a, uint32(b)+2660))
		I = E
		q = aV
		g = aW
		r = aU
		t = aT
		x = aS
		F = a5
		J = X
		goto i
	}
	Fn21(m, D, X)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	E = Z
	goto E
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, P, a3, a4, Q, R, a5, S, T, a6, a7, a8, a9, ba, bb, U int64
	var bc, bd, be, i, bf, bg, j, V, W, bh, bi, bj, X, k, Y, bk int64
	var bl, bm, bn, Z, bo, bp, bq, aa, l, ab, ac, br, bs, bt, bu, ad int64
	var ae, bv, bw, bx, by, bz, bA, af, ag, bB, bC, bD, bE, ah, bF, bG int64
	var ai, aj, ak, al, n, am, an, ao, bH, bI, bJ, bK, bL, bM, ap, bN int64
	var bO, aq, ar, bP, bQ, bR, bS, bT, bU int64
	var bV, b, bW, as, at, z, s, bX, bY, bZ, b0, o, b1, au, t, av int32
	var aw, ax, A, u, b2, b3, b4, b5, p, b6, ay, v, az, aA, w, B int32
	var q, b7, b8, b9, ca, cb, cc, aB, e, aC, aD, aE, g, x, aF, aG int32
	var aH, cd, aI, aJ, ce, aK, aL, cf, cg, ch, aM, ci, cj, C, ck, cl int32
	var cm, D, cn, co, aN, cp, cq, cr, cs, E, ct, cu, aO, f, aP, cv int32
	var cw, F, G, h, aQ, cx, cy, aR, cz, cA, cB, cC, aS, cD, cE, cF int32
	var d, aT, H, cG, cH, cI, cJ, cK, y, r, I, aU, J, cL, cM, cN int32
	var aV, cO, cP, cQ, cR, cS, K, cT, cU, cV, aW, cW, cX, cY, cZ, L int32
	var aX, c0 int32
	var N, O, aY, c1, c2, c3, c4, aZ, a0, c5, c6, c7, a1, a2, c8, c9 float64
	_, _, _ = ct, cE, cJ
	c = 0
	bV = m.G0
	b = bV - 576
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bW == 0 {
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[6]))))
	z = as * 12
	s = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	if uint32(bX) <= uint32(s) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7]))) = s + at
	bY = *(*int32)(unsafe.Add(a, _consts[9]))
	bZ = 72
	*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(s)>>4)))) = uint8(bZ)
	o = s
z:
	b1 = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	t = au + o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	av = o + 16
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	base.MemoryFill(m, au+av, int32(0), int32(32))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[6]))))
	A = aw * 12
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	if uint32(b2) <= uint32(u) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7]))) = u + ax
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = 72
	*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(u)>>4)))) = uint8(b4)
	p = u
B:
	b6 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	v = ay + p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	az = p + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[6]))))
	B = aA * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	if uint32(b7) <= uint32(q) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7]))) = q + w
	b8 = *(*int32)(unsafe.Add(a, _consts[9]))
	b9 = -2
	*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(q)>>4)))) = uint8(b9)
	if w == 0 {
		aB = q
		goto r
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, cb+q, ca, w)
	e = q
D:
	if -1 < o {
		aE = o
		goto E
	}
	N = base.F64_convert_i32_u(o)
	if base.F64_lt(N, float64(0)) != 0 {
		goto F
	}
	aC = 2147483647
G:
	if base.F64_ne(N, N) != 0 {
		goto H
	}
	aD = aC
I:
	aE = aD
E:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = g + e
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if -1 < p {
		aH = p
		goto J
	}
	O = base.F64_convert_i32_u(p)
	if base.F64_lt(O, float64(0)) != 0 {
		goto K
	}
	aF = 2147483647
L:
	if base.F64_ne(O, O) != 0 {
		goto M
	}
	aG = aF
N:
	aH = aG
J:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 31
	aY = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = aY
	if e == 0 {
		goto b
	}
	cd = 0
	aI = *(*int32)(unsafe.Add(a, _consts[36]))
	if aI == cd {
		goto b
	}
	aJ = int32(uint32(e) >> 4)
	if uint32(e) < uint32(aI) {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, _consts[37]))
	aK = int32(uint32(e) >> 5)
	aL = ce + aK&134217472 + aK&224
	a3 = *(*int64)(unsafe.Add(a, uint32(aL)))
	a4 = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	if a3&(int64(1)<<(uint(base.I64_extend_i32_u(aJ))%64))&(a4^-1) == 0 {
		goto P
	}
O:
	cf = *(*int32)(unsafe.Add(a, _consts[38]))
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(cf+int32(uint32(e)>>9)))) = uint8(cg)
P:
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ch+aJ))))
	if aM == 31 {
		goto b
	}
	if aM == 246 {
		goto b
	}
	ci = 31
	cj = *(*int32)(unsafe.Add(a, _consts[39]))
	C = int32(uint32(e) >> 13)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+C))))
	switch ck + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
b:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if Q == 0 {
		goto d
	}
	if Q != 7 {
		goto S
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(c1) == 0 {
		goto d
	}
S:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	T = R & 4294967295
	if T == 72 {
		goto T
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	Fn1507(m, b+496, b+320)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	E = b + 304
	ct = 0
	cu = m.G0
	aO = 48
	f = cu - aO
	m.G0 = f
	c2 = *(*float64)(unsafe.Add(a, uint32(E)))
	ba = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bb
	aP = base.I32_trunc_sat_f64_u(c2)
	Fn3771(m, aP, 4, f+16)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, _consts[30]))
	cw = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(cv - cw)
	U = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = bc
	Fn3771(m, aP, 5, f)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, _consts[40])) = bd
	be = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, _consts[41])) = be
	m.G0 = f + aO
T:
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	F = g + base.I32_trunc_sat_f64_u(c3)
	c4 = *(*float64)(unsafe.Add(a, uint32(l0)))
	G = g + base.I32_trunc_sat_f64_u(c4)
	h = 0
U:
	if T != 72 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ <= h {
		goto g
	}
	if uint32(aQ) <= uint32(h) {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cx) <= uint32(h) {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+cy+h<<3)))
	if i == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(i) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
i:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	y = h + 1
j:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bq
	aa = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aa
	r = base.I32_wrap_i64(aa)
	if r&-129 == 67 {
		goto k
	}
	if r < 6 {
		goto k
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+480))
	I = base.I32_trunc_sat_f64_u(c7)
	if base.B2i32(r == 7)&base.B2i32(I == 0) != 0 {
		goto k
	}
	aU = r + -67
	switch aU {
	case 0:
		goto s
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	default:
	}
	if r == 195 {
		goto s
	}
X:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ac
	br = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	Fn1759(m, b+560, b+208, b+192)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bu
Z:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bA
	switch aU {
	case 0:
		goto t
	case 1, 2, 3, 4:
		goto aa
	case 5:
		goto u
	default:
	}
	if r == 195 {
		goto t
	}
aa:
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ag
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn1759(m, b+560, b+144, b+128)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bE
v:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn2226(m, b+560, b+112, b+96, b+80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	h = y
	goto U
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 31
	*(*float64)(unsafe.Add(a, uint32(l0))) = aY
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ap+-1) {
		goto ab
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto l
	}
c:
	m.G0 = b + 576
	return
x:
	Fn3694(m, 42, 5160)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b0 = Fn3696(m, at, 72)
	a = m.M
	o = b0
	goto z
A:
	b5 = Fn3696(m, ax, 72)
	a = m.M
	p = b5
	goto B
r:
	e = aB
	goto D
C:
	cc = Fn3696(m, w, 0)
	a = m.M
	aB = cc
	goto r
F:
	aC = -2147483648
	goto G
H:
	aD = 0
	goto I
K:
	aF = -2147483648
	goto L
M:
	aG = 0
	goto N
w:
	cr = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(e)>>4)))) = uint8(ci)
	goto b
R:
	if e&8191 != 0 {
		goto b
	}
	goto w
Q:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[43]))
	D = cm + C*12
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if cn&8 == cl {
		aN = C
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aN = co
ac:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	cq = base.I32_rem_u_s(e-aN<<13, cp)
	if cq == 0 {
		goto w
	}
	goto b
a:
	return
h:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	goto i
g:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if bj != 0 {
		goto ad
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.I32_trunc_sat_f64_u(c5) == 0 {
		goto d
	}
ad:
	cE = 0
	cF = m.G0
	d = cF - 16
	m.G0 = d
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = *(*float64)(unsafe.Add(a, _consts[41]))
	H = aT + base.I32_trunc_sat_f64_u(c6)
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(cG) < 5 {
		goto ae
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if 4 < uint32(cH) {
		goto af
	}
ae:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = X
e:
	cJ = 0
	bk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[40])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[41])) = bl
	m.G0 = d + 16
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	Fn1589(m, b+560, b+256)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
V:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	Fn1681(m, b+464, b+288)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cA) < 3 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cB) <= 2 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(g+cC)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
n:
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	if 1 < uint64(W+-1) {
		goto ah
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) != 1 {
		y = h
		goto j
	}
	goto g
W:
	if i&4398046511104 != 0 {
		aR = b + 560
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto i
m:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	goto n
ag:
	if j&4398046511104 != 0 {
		aS = b + 400
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
ah:
	if W == 0 {
		y = h
		goto j
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	cD = Fn3680(m, b+272)
	a = m.M
	if cD == 0 {
		y = h
		goto j
	}
	goto g
af:
	cI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(aT+cI)+32))
	if k == 0 {
		Y = 0
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
		*(*int64)(unsafe.Add(a, uint32(d))) = Y
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(d))) = k
		goto e
	}
	if k&4398046511104 != 0 {
		Fn3675(m, d, k)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
u:
	K = g + I
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cT) < 2 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cU) <= 1 {
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+cV)+8))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	goto v
f:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ak
	goto u
q:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	goto f
s:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ae
	bv = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	Fn1679(m, b+560, b+240, b+224)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = by
	goto Z
k:
	Fn3694(m, 42, 5568)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	J = g + I
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	if cL == 0 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cM == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+cN)))
	if l == 0 {
		goto q
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		aV = b + 560
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
t:
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ah
	bF = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	Fn1679(m, b+432, b+176, b+160)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto v
o:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = am
	goto p
ai:
	if n&4398046511104 != 0 {
		aW = b + 560
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
l:
	c8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(c8) == 73856 {
		goto c
	}
	aq = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ar
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn1777(m, b+560, b+48, b+32, 132808088)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if L&-129 == 67 {
		goto c
	}
	if L < 6 {
		goto c
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+560))
	aX = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(c9) != aX) == aX {
		goto c
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	Fn1786(m, b+528, b+16, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
ab:
	if ap == 0 {
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	cY = Fn3680(m, b+64)
	a = m.M
	if cY == 0 {
		goto c
	}
	goto l
	goto l
}
func Fn1740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, ah, bn, bo, f, bp, bq, S, T, br, q, U, bs, c, V, W float64
	var bt, r, ai, bu, X, bv, d, bw, bx, by, aj float64
	var w, ak, x, al, am, bz, bA, an, Y, i, ao, bB, bC, bD, bE, j int64
	var s, ap, bF, bG, bH, Z, k, aq, bI, bJ, bK, bL, l, bM, bN, n int64
	var ar, bO, bP, bQ, as, bR, bS, bT, bU, at, au, t, av, bV, aw, ax int64
	var bW, b, y, bX, ay, az, aA, aB, bY, bZ, b0, aC, b1, b2, aD, aE int32
	var aF, u, aG, aH, aa, z, b3, b4, b5, b6, A, b7, aI, B, aJ, b8 int32
	var b9, aK, aL, ab, C, ca, cb, cc, cd, D, ce, aM, E, aN, cf, aO int32
	var aP, ac, F, cg, ch, ci, cj, G, ck, aQ, H, aR, cl, aS, aT, ad int32
	var I, cm, cn, co, cp, J, cq, aU, K, aV, cr, cs, ct, cu, cv, cw int32
	var cx, aW, aX, e, o, aY, p, aZ, g, cy, cz, a0, cA, L, cB, cC int32
	var cD, a1, cE, a2, a3, ae, a4, a5, af, N, cF, cG, cH, cI, v, cJ int32
	var a6, O, a7, a8, h, P, a9, cK, cL, ba, cM, cN, ag, cO, cP, cQ int32
	var bb, cR, bc, bd, Q, cS, cT, be, bf, cU, cV, cW, bg, bh, bi, bj int32
	var cX, bk, cY, bl, bm, cZ int32
	_, _, _ = bX, cu, cX
	R = float64(0)
	w = 0
	bW = m.G0
	b = bW - 432
	m.G0 = b
	*(*int64)(unsafe.Add(a, _consts[44])) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bX = base.B2i32(y == 67)
	if y == 67 {
		goto q
	}
	ah = R
r:
	*(*float64)(unsafe.Add(a, _consts[45])) = ah
	if y == 67 {
		goto s
	}
	ay = 195
t:
	*(*int32)(unsafe.Add(a, _consts[46])) = ay
	if y == 67 {
		goto u
	}
	ak = 195
v:
	*(*int64)(unsafe.Add(a, _consts[47])) = ak
	bn = *(*float64)(unsafe.Add(a, uint32(l0)))
	az = base.I32_trunc_sat_f64_u(bn)
	*(*float64)(unsafe.Add(a, _consts[48])) = base.F64_convert_i32_u(az)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = x
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	bo = *(*float64)(unsafe.Add(a, uint32(l0)))
	bz = *(*int64)(unsafe.Add(a, uint32(l0)))
	bA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = x
	aA = Fn3801(m, b+240, b+224)
	a = m.M
	if aA != 2 {
		aC = aA
		goto w
	}
	if am == 2 {
		goto h
	}
	if am&4294967167 != 67 {
		goto h
	}
	aB = base.I32_trunc_sat_f64_u(bo)
	if aB == 0 {
		f = R
		goto i
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+aB)))
	aC = base.B2i32(b0 == bY)
w:
	if aC != 0 {
		f = R
		goto i
	}
h:
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+az)))
	f = base.F64_convert_i32_s(b2)
i:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aF = base.I32_trunc_sat_f64_s(f)
x:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = aF
	*(*int32)(unsafe.Add(a, _consts[50])) = l1
	*(*int32)(unsafe.Add(a, _consts[51])) = u
	*(*int32)(unsafe.Add(a, _consts[52])) = u
	*(*int32)(unsafe.Add(a, _consts[53])) = u
	*(*int32)(unsafe.Add(a, _consts[54])) = u
	*(*int32)(unsafe.Add(a, _consts[55])) = u
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[6]))))
	aa = aG * 12
	z = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	if uint32(b3) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7]))) = z + aH
	b4 = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = 72
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(z)>>4)))) = uint8(b5)
	A = z
z:
	b7 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aI + A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 8
	aJ = A + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	base.MemoryFill(m, aI+aJ, int32(0), int32(64))
	b8 = 8
	*(*int64)(unsafe.Add(a, _consts[57])) = 72
	b9 = 0
	*(*float64)(unsafe.Add(a, _consts[58])) = base.F64_convert_i32_u(A)
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[6]))))
	ab = aK * 12
	C = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	if uint32(ca) <= uint32(C) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))) = C + aL
	cb = *(*int32)(unsafe.Add(a, _consts[9]))
	cc = 72
	*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(C)>>4)))) = uint8(cc)
	D = C
B:
	ce = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aM + D
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b8
	aN = D + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	base.MemoryFill(m, aM+aN, int32(0), int32(64))
	*(*int64)(unsafe.Add(a, _consts[59])) = 72
	cf = 0
	*(*float64)(unsafe.Add(a, _consts[60])) = base.F64_convert_i32_u(D)
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[6]))))
	ac = aO * 12
	F = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	if uint32(cg) <= uint32(F) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7]))) = F + aP
	ch = *(*int32)(unsafe.Add(a, _consts[9]))
	ci = 72
	*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(F)>>4)))) = uint8(ci)
	G = F
D:
	ck = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aQ + G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aR = G + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[61])) = 72
	cl = 0
	*(*float64)(unsafe.Add(a, _consts[62])) = base.F64_convert_i32_u(G)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[6]))))
	ad = aS * 12
	I = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	if uint32(cm) <= uint32(I) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))) = I + aT
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	co = 72
	*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(I)>>4)))) = uint8(co)
	J = I
F:
	cq = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aU + J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	aV = J + 16
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	base.MemoryFill(m, aU+aV, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, _consts[63])) = 72
	*(*float64)(unsafe.Add(a, _consts[64])) = base.F64_convert_i32_u(J)
	Fn1741(m, b+416)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn1608(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[51]))
	cw = *(*int32)(unsafe.Add(a, _consts[49]))
	if cv < cw {
		goto G
	}
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = an
	cx = 0
	bp = *(*float64)(unsafe.Add(a, _consts[62]))
	aW = base.I32_trunc_sat_f64_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(aW)
	bq = *(*float64)(unsafe.Add(a, _consts[58]))
	aX = base.I32_trunc_sat_f64_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(aX)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = e + aW
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if aY == cx {
		goto H
	}
	p = e + aX
	aZ = aY
	S = float64(0)
	g = 0
I:
	if base.F64_ne(S, base.F64_convert_i32_u(g)) != 0 {
		goto J
	}
	T = float64(0)
	Y = 0
	if uint32(aZ) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cy) <= uint32(g) {
		q = T
		j = Y
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+cz+g<<3)))
	if i == 0 {
		q = T
		j = Y
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto K
	}
	q = base.F64_reinterpret_i64(i)
	j = 1
b:
	L = g | 1
	if g == 2147483646 {
		goto L
	}
	U = float64(0)
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cB) <= uint32(L) {
		c = U
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cC) <= uint32(L) {
		c = U
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = *(*int64)(unsafe.Add(a, uint32(e+cD+L<<3)))
	if s == 0 {
		c = U
		goto c
	}
	if 18444492273895866367 < uint64(s) {
		goto M
	}
	c = base.F64_reinterpret_i64(s)
c:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto k
	}
	ae = base.I32_trunc_sat_f64_s(c)
N:
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[6]))))
	af = a4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	cF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	if uint32(cF) <= uint32(N) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))) = N + a5
	cG = *(*int32)(unsafe.Add(a, _consts[9]))
	cH = 72
	*(*uint8)(unsafe.Add(a, uint32(cG+int32(uint32(N)>>4)))) = uint8(cH)
	v = N
P:
	cJ = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	O = a6 + v
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	a7 = v + 16
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	base.MemoryFill(m, a6+a7, int32(0), int32(32))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a8 == 0 {
		goto Q
	}
	h = 0
	V = float64(0)
	P = e
	a9 = a8
R:
	if h == 2147483647 {
		goto l
	}
	if base.F64_ne(V, base.F64_convert_i32_u(h)) != 0 {
		goto l
	}
	W = float64(0)
	Z = 0
	if uint32(a9) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cK) <= uint32(h) {
		r = W
		l = Z
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = *(*int64)(unsafe.Add(a, uint32(P+cL)))
	if k == 0 {
		r = W
		l = Z
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	r = base.F64_reinterpret_i64(k)
	l = 1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j
	bM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	cN = Fn3787(m, b+112, b+96)
	a = m.M
	if cN == 0 {
		goto T
	}
	ag = h + 1
	if h == 2147483646 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cO) <= uint32(ag) {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cP) <= uint32(ag) {
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(P+cQ+8)))
	if n == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(n) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
g:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bS
W:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	Fn3779(m, b+416, v, b+48)
	a = m.M
T:
	bc = h + 3
	ai = base.F64_convert_i32_u(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(ai, base.F64_convert_i32_u(bd)) != 0 {
		h = bc
		V = ai
		P = P + 24
		a9 = bd
		goto R
	}
Q:
	Q = e + v
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch cS {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	cX = 0
	bx = *(*float64)(unsafe.Add(a, _consts[65]))
	by = *(*float64)(unsafe.Add(a, _consts[64]))
	bk = base.I32_trunc_sat_f64_u(by)
	cY = *(*int32)(unsafe.Add(a, uint32(e+bk)))
	*(*int32)(unsafe.Add(a, uint32(e+ae*24+base.I32_trunc_sat_f64_u(bx))+4)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(v)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	bV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	Fn3779(m, b+416, bk, b+16)
	a = m.M
Z:
	bl = g + 2
	aj = base.F64_convert_i32_u(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.F64_lt(aj, base.F64_convert_i32_u(bm)) != 0 {
		aZ = bm
		S = aj
		g = bl
		goto I
	}
H:
	m.G0 = b + 432
	return cs
q:
	ah = float64(1)
	goto r
s:
	ay = 67
	goto t
u:
	ak = 67
	goto v
j:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aa
	}
	aD = 2147483647
ab:
	if base.F64_ne(f, f) != 0 {
		goto ac
	}
	aE = aD
ad:
	aF = aE
	goto x
aa:
	aD = -2147483648
	goto ab
ac:
	aE = 0
	goto ad
y:
	b6 = Fn3696(m, aH, 72)
	a = m.M
	A = b6
	goto z
A:
	cd = Fn3696(m, aL, 72)
	a = m.M
	D = cd
	goto B
C:
	cj = Fn3696(m, aP, 72)
	a = m.M
	G = cj
	goto D
E:
	cp = Fn3696(m, aT, 72)
	a = m.M
	J = cp
	goto F
a:
	return 0
G:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aw
	ax = 4676500029861527552
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ax
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	Fn1718(m, b, b)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	br = *(*float64)(unsafe.Add(a, uint32(b)+416))
	q = br
	j = bE
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = S
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	bB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	bD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	Fn1759(m, b+416, b+208, b+192)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
K:
	if i&4398046511104 != 0 {
		a0 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto m
	}
	q = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	j = int64(uint64(i)>>43) & 255
	goto b
n:
	bs = *(*float64)(unsafe.Add(a, uint32(b)+416))
	c = bs
	goto c
L:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(L)
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	bF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bH
	Fn1759(m, b+416, b+176, b+160)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto n
M:
	if s&4398046511104 != 0 {
		a1 = b + 416
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	c = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto c
k:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ae
	}
	a2 = 2147483647
af:
	if base.F64_ne(c, c) != 0 {
		goto ag
	}
	a3 = a2
ah:
	ae = a3
	goto N
ae:
	a2 = -2147483648
	goto af
ag:
	a3 = 0
	goto ah
O:
	cI = Fn3696(m, a5, 72)
	a = m.M
	v = cI
	goto P
o:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+424))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+416))
	r = bt
	l = bL
	goto d
l:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = V
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aq
	bI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	bK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	Fn1759(m, b+416, b+144, b+128)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto o
S:
	if k&4398046511104 != 0 {
		ba = b + 416
		*(*int64)(unsafe.Add(a, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	l = int64(uint64(k)>>43) & 255
	goto d
f:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = as
	goto g
U:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(ag)
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	bO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	Fn1759(m, b+352, b+80, b+64)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto W
V:
	if n&4398046511104 != 0 {
		bb = b + 416
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
Y:
	be = e + ae*24
	bf = 0
	bu = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*uint8)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bu))+1)) = uint8(bf)
	X = float64(0)
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cU == bf {
		d = X
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cV == 0 {
		d = X
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int64)(unsafe.Add(a, uint32(e+cW)))
	if t == 0 {
		d = X
		goto e
	}
	if 18444492273895866367 < uint64(t) {
		goto ai
	}
	d = base.F64_reinterpret_i64(t)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto p
	}
	bj = base.I32_trunc_sat_f64_s(d)
aj:
	bw = *(*float64)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(bw))+4)) = bj + 1
	goto Z
X:
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	au = 4676504427908038656
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1718(m, b, b+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if t&4398046511104 != 0 {
		bg = b + 416
		*(*int64)(unsafe.Add(a, uint32(bg)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bg))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		bv = *(*float64)(unsafe.Add(a, uint32(b)+416))
		d = bv
		goto e
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
p:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ak
	}
	bh = 2147483647
al:
	if base.F64_ne(d, d) != 0 {
		goto am
	}
	bi = bh
an:
	bj = bi
	goto aj
ak:
	bh = -2147483648
	goto al
am:
	bi = 0
	goto an
}
func Fn1842(m *base.Module) int32 {
	b := m.M
	var S, a, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE int32
	var c, d, e, f, g, aF, aG, aH, aI, h, i, aJ, aK, aL, aM, j int64
	var k, aN, aO, aP, aQ, l, n, aR, aS, aT, aU, o, p, aV, aW, aX int64
	var aY, q, r, aZ, a0, a1, a2, s, t, a3, a4, a5, a6, u, v, a7 int64
	var a8, a9, ba, w, x, bb, bc, bd, be, y, z, bf, bg, bh, bi, A int64
	var B, bj, bk, bl, bm, C, D, bn, bo, bp, bq, E, F, br, bs, bt int64
	var bu, G, H, bv, bw, bx, by, I, J, bz, bA, bB, bC, K, L, bD int64
	var bE, bF, bG, N, O, P, Q, bH, bI, R, bJ, bK, bL, bM, bN int64
	S = m.G0
	a = S - 1248
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = c
	T = *(*int32)(unsafe.Add(b, _consts[66]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[66])) = 1
	d = 4679809559861133312
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e
	Fn1767(m, a+1232, a+864)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f
	g = 4678099819279941632
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = f
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	V = 0
	aH = *(*int64)(unsafe.Add(b, _consts[67]))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aH
	aI = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	Fn1531(m, a+1184, a+848, a+832, a+816, V)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 4678103117814824960
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = i
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aK
	X = 0
	aL = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aL
	aM = *(*int64)(unsafe.Add(b, _consts[70]))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aM
	Fn1531(m, a+1184, a+800, a+784, a+768, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 4678105316838080512
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = k
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aO
	Z = 0
	aP = *(*int64)(unsafe.Add(b, _consts[71]))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aP
	aQ = *(*int64)(unsafe.Add(b, _consts[72]))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aQ
	Fn1531(m, a+1184, a+752, a+736, a+720, Z)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 4678108615372963840
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = n
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = aS
	ab = 0
	aT = *(*int64)(unsafe.Add(b, _consts[73]))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aT
	aU = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = aU
	Fn1531(m, a+1184, a+704, a+688, a+672, ab)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = 4678110814396219392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = o
	p = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = p
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aW
	ad = 0
	aX = *(*int64)(unsafe.Add(b, _consts[75]))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aX
	aY = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aY
	Fn1531(m, a+1184, a+656, a+640, a+624, ad)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 4678116311954358272
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = r
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = a0
	af = 0
	a1 = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = a1
	a2 = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = a2
	Fn1531(m, a+1184, a+608, a+592, a+576, af)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 4678118510977613824
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = t
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = a4
	ah = 0
	a5 = *(*int64)(unsafe.Add(b, _consts[79]))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = a5
	a6 = *(*int64)(unsafe.Add(b, _consts[80]))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = a6
	Fn1531(m, a+1184, a+560, a+544, a+528, ah)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = 4678120710000869376
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = v
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = a8
	aj = 0
	a9 = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = a9
	ba = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ba
	Fn1531(m, a+1184, a+512, a+496, a+480, aj)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 4678122909024124928
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = w
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = x
	bb = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bc
	al = 0
	bd = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bd
	be = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = be
	Fn1531(m, a+1184, a+464, a+448, a+432, al)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 4678125108047380480
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bg
	an = 0
	bh = *(*int64)(unsafe.Add(b, _consts[85]))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bh
	bi = *(*int64)(unsafe.Add(b, _consts[86]))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bi
	Fn1531(m, a+1184, a+416, a+400, a+384, an)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 4678127307070636032
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = A
	B = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = B
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bk
	ap = 0
	bl = *(*int64)(unsafe.Add(b, _consts[87]))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bl
	bm = *(*int64)(unsafe.Add(b, _consts[88]))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bm
	Fn1531(m, a+1184, a+368, a+352, a+336, ap)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = 4678129506093891584
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = D
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bo
	ar = 0
	bp = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bp
	bq = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bq
	Fn1531(m, a+1184, a+320, a+304, a+288, ar)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = 4678135003652030464
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = F
	br = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bs
	at = 0
	bt = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bu
	Fn1531(m, a+1184, a+272, a+256, a+240, at)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = 4678140501210169344
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = H
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bw
	av = 0
	bx = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = bx
	by = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = by
	Fn1531(m, a+1184, a+224, a+208, a+192, av)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = I
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bA
	ax = 0
	bB = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bB
	bC = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bC
	Fn1531(m, a+1184, a+176, a+160, a+144, ax)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	K = 4678151496326447104
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bE
	az = 0
	bF = *(*int64)(unsafe.Add(b, _consts[97]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bF
	bG = *(*int64)(unsafe.Add(b, _consts[98]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bG
	Fn1531(m, a+1184, a+128, a+112, a+96, az)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = 4678153695349702656
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = N
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = O
	P = 4680244416709918720
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = P
	Q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bI
	Fn1531(m, a+1184, a+80, a+64, a+48, 10)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = 4645322278144311296
	aC = Fn1843(m)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+880)) = base.F64_convert_i32_u(aC)
	R = 7
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = R
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1232))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1240))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a))) = bN
	Fn1531(m, a+1184, a+32, a+16, a, 0)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = a + 1248
	return 73824
a:
	return 0
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, z, t, o, af, ag, ah, ai, aj, ak, A, B, C, D, al, am int64
	var p, an, E, ao, f, F, ap, aq, ar, G, as, at, au, H, av, aw int64
	var ax, I, ay, az, aA, aB, J, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var u, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	var K, a0, a1, a2, L, a3, a4, a5, N, O, P, a6, a7, a8, a9, ba int64
	var bb, bc, Q, bd, be, R, bf, bg, bh, bi int64
	var bj, b, bk, v, bl, bm, bn, bo, q, w, bp, S, i, e, bq, br int32
	var bs, T, j, bt, bu, bv, U, bw, bx, by, bz, bA, V, r, bB, W int32
	var x, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, s, y, bK, X, g, d, bL, Y, Z, k, aa, ab, l, h, bM float64
	var ac, ad, n, ae float64
	c = 0
	bj = m.G0
	b = bj - 816
	m.G0 = b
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
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk != 0 {
		goto o
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
o:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto i
	}
	if t != 7 {
		goto p
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bJ) == 0 {
		goto i
	}
p:
	v = base.I32_wrap_i64(t)
	if uint32(v+-1) < 2 {
		goto j
	}
	if v == 195 {
		goto j
	}
	if v != 67 {
		goto q
	}
j:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	af = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ai
	Fn1909(m, b+640, b+544, b+528, b+512)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
r:
	A = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = B
	Fn1760(m, b+800, b+496)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bn != 6 {
		goto s
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+800))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = D
	al = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	Fn1541(m, b+800, b+480, b+464)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+800))
	p = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(p) != 72 {
		goto d
	}
	an = int64(*(*uint32)(unsafe.Add(a, uint32(b)+776)))
	if an != 72 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	w = base.I32_trunc_sat_f64_u(y)
	bp = *(*int32)(unsafe.Add(a, uint32(q+w)+12))
	if bp != 0 {
		goto d
	}
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(w)
	bK = *(*float64)(unsafe.Add(a, uint32(b)+768))
	S = base.I32_trunc_sat_f64_u(bK)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(S)
	if base.F64_gt(s, float64(0)) == 0 {
		goto t
	}
	i = q + S
	X = float64(0)
	e = 0
	g = X
	d = X
u:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bq) <= uint32(e) {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(br) <= uint32(e) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int64)(unsafe.Add(a, uint32(q+bs+e<<3)))
	if ao == 0 {
		goto e
	}
	if -1 < e {
		j = e
		goto v
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto w
	}
	T = 0
x:
	j = T
v:
	if 2147483646 < uint32(j) {
		goto k
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(bt) <= uint32(j) {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bu) <= uint32(j) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(q+bv+j<<3)))
	if f == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
g:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = az
z:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
A:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = g
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = J
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn3633(m, b+800, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = u
	aL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aL
	if 1 < uint64(u+-1) {
		goto B
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+704))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto l
	}
	k = d
b:
	W = e + 1
	if W < e {
		goto C
	}
	x = W
D:
	aa = base.F64_convert_i32_s(x)
	if base.F64_gt(s, aa) != 0 {
		e = x
		g = aa
		d = k
		goto u
	}
t:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
E:
	m.G0 = b + 816
	return
d:
	if base.F64_gt(s, float64(0)) == 0 {
		goto F
	}
	ab = float64(0)
	l = ab
	h = ab
G:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = l
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a2
	Fn1761(m, b+800, b+448, b+432)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bM, float64(0)) != 0 {
		n = h
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = l
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = L
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = L
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	Fn1762(m, b+800, b+416, b+400)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = l
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = N
	ba = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bc
	Fn3633(m, b+688, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(Q+-1) {
		goto H
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto h
	}
	n = h
c:
	ae = base.F64_add(l, float64(1))
	if base.F64_lt(ae, s) != 0 {
		l = ae
		h = n
		goto G
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	goto E
i:
	Fn3694(m, 42, 4816)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ak
	goto r
a:
	return
s:
	Fn3694(m, 42, 25888)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = I
	goto g
e:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = g
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = G
	as = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	Fn1761(m, b+800, b+208, b+192)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(bL, float64(0)) != 0 {
		k = d
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = g
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = H
	av = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	ax = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ax
	Fn1759(m, b+720, b+176, b+160)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto A
w:
	T = -1
	goto x
k:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = g
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = F
	ap = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	ar = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ar
	Fn1759(m, b+704, b+240, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto z
y:
	if f&4398046511104 != 0 {
		U = b + 800
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(U))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto g
l:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto m
	}
	r = base.I32_trunc_sat_f64_u(d)
I:
	if 2147483646 < uint32(r) {
		goto n
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto n
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	Fn3771(m, w, r, b)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aR
J:
	k = base.F64_add(d, float64(1))
	goto b
B:
	if u == 0 {
		k = d
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	bA = Fn3680(m, b+64)
	a = m.M
	if bA == 0 {
		k = d
		goto b
	}
	goto l
m:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	V = 0
L:
	r = V
	goto I
K:
	V = -1
	goto L
n:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	Fn1764(m, b+672, b+48, b+32, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto J
C:
	x = 2147483647
	goto D
h:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = h
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn1763(m, b+800, b+288, b+272, b+256)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = base.F64_add(h, float64(1))
	goto c
H:
	if Q == 0 {
		n = h
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = be
	bH = Fn3680(m, b+304)
	a = m.M
	if bH == 0 {
		n = h
		goto c
	}
	goto h
	goto h
}
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, aF, aG, N, aH, aI, aJ, aK, aL, aM, aN, aO, O, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, P int64
	var a7, a8, a9, f, Q, ba, bb, bc, bd, be, R, bf, bg, bh, bi, bj int64
	var C, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, S, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ int64
	var bR, b, T, U, D, o, s, V, t, u, W, bS, X, Y, E, v int32
	var bT, bU, bV, bW, p, Z, aa, w, ab, ac, g, bX, ad, bY, ae, af int32
	var ag, bZ, b0, ah, ai, x, aj, b1, F, ak, al, G, i, e, c, b2 int32
	var b3, b4, am, j, b5, b6, b7, an, b8, b9, ao, ca, ap, aq, ar, cb int32
	var as, at, y, au, cc, av, aw, z, H, cd, q, ax, I, A, ce int32
	var r, cf, h, ay, az, B, aA, k, J, cg, aB, ch, aC, l, K, aD float64
	var n, L, ci, cj, aE float64
	d = 0
	bR = m.G0
	b = bR - 624
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(r, float64(65536)) != 0 {
		h = float64(4)
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aG
	cf = *(*float64)(unsafe.Add(a, uint32(b)+592))
	h = cf
o:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	D = base.I32_trunc_sat_f64_s(h)
p:
	o = 0
	if o < D {
		goto q
	}
	s = o
r:
	V = 4
	if V < s {
		goto s
	}
	t = V
t:
	if 16777217 <= s {
		goto u
	}
	u = t << 3
	W = u + 16
	if uint32(W) < 8193 {
		goto v
	}
	bS = Fn3696(m, W, 72)
	a = m.M
	p = bS
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aa + p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	ab = p + 16
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	if u == Z {
		goto w
	}
	base.MemoryFill(m, aa+ab, int32(0), u)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 72
	ay = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ay
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 72 {
		goto x
	}
	if base.F64_gt(r, float64(0)) == 0 {
		A = o
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	az = *(*float64)(unsafe.Add(a, uint32(l4)))
	g = 0
	B = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = 1
	if 3 <= uint64(N) {
		goto z
	}
	aA = float64(0)
	ad = base.B2i32(1 < uint64(N+-1)) | (base.F64_gt(az, aA) | base.F64_lt(az, aA) ^ 1)
A:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	Fn1761(m, b+576, b+416, b+400)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ag = base.I32_trunc_sat_f64_s(k)
B:
	if ag|ad == 0 {
		F = g
		goto C
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aO
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = B
	J = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = J
	if base.B2i32(ac|128 == 195) == 0 {
		goto D
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aS
	Fn1679(m, b+512, b+384, b+368)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
E:
	ah = g + 1
	cg = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if -1 < g {
		x = g
		goto F
	}
	if base.F64_gt(J, float64(0)) != 0 {
		goto G
	}
	ai = 0
H:
	x = ai
F:
	if ah < g {
		goto I
	}
	aj = ah
J:
	if 2147483646 < uint32(x) {
		goto j
	}
	if base.F64_ne(J, base.F64_convert_i32_u(x)) != 0 {
		goto j
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a0
	Fn3771(m, base.I32_trunc_sat_f64_u(cg), x, b+272)
	a = m.M
K:
	F = aj
C:
	aB = base.F64_add(B, float64(1))
	if base.F64_lt(aB, r) != 0 {
		g = F
		B = aB
		goto y
	}
	A = F
b:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn1934(m, b+496, b+16, A, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = ay
	m.G0 = b + 624
	return
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto L
	}
	T = 2147483647
M:
	if base.F64_ne(h, h) != 0 {
		goto N
	}
	U = T
O:
	D = U
	goto p
L:
	T = -2147483648
	goto M
N:
	U = 0
	goto O
q:
	s = D
	goto r
s:
	t = s
	goto t
u:
	Fn3764(m, base.I64_extend_i32_u(t))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+23)>>3))+uint32(_consts[99]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[6]))))
	E = X * 12
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	bT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	if !(uint32(bT) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7]))) = v + Y
		bU = *(*int32)(unsafe.Add(a, _consts[9]))
		bV = 72
		*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(v)>>4)))) = uint8(bV)
		p = v
		goto h
	}
	bW = Fn3696(m, Y, 72)
	a = m.M
	p = bW
	goto h
x:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 72
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	ak = base.I32_trunc_sat_f64_u(ch)
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(ak)
	if base.F64_gt(r, float64(0)) == 0 {
		A = o
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	al = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	i = G + ak
	aC = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = al
	c = al
	l = float64(0)
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b2) <= uint32(e) {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(b3) <= uint32(e) {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(G+b4+e<<3)))
	if a7 == 0 {
		goto c
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	K = base.F64_convert_i32_s(c)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = K
	if -1 < e {
		j = e
		goto Q
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto R
	}
	am = 0
S:
	j = am
Q:
	if 2147483646 < uint32(j) {
		goto k
	}
	if base.F64_ne(l, base.F64_convert_i32_u(j)) != 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(b5) <= uint32(j) {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(b6) <= uint32(j) {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = *(*int64)(unsafe.Add(a, uint32(G+b7+j<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f
e:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bC
U:
	av = c + 1
	cj = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if -1 < c {
		z = c
		goto V
	}
	if base.F64_gt(K, float64(0)) != 0 {
		goto W
	}
	aw = 0
X:
	z = aw
V:
	if av < c {
		goto Y
	}
	H = av
Z:
	if 2147483646 < uint32(z) {
		goto l
	}
	if base.F64_ne(K, base.F64_convert_i32_u(z)) != 0 {
		goto l
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn3771(m, base.I32_trunc_sat_f64_u(cj), z, b+176)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bG
	q = H
f:
	ax = e + 1
	if ax < e {
		goto aa
	}
	I = ax
ab:
	aE = base.F64_convert_i32_s(I)
	if base.F64_gt(r, aE) != 0 {
		e = I
		c = q
		l = aE
		goto P
	}
	A = q
	goto b
z:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aI
	bX = Fn3680(m, b+432)
	a = m.M
	ad = base.B2i32(bX == 0)
	goto A
a:
	return
i:
	if base.F64_lt(k, float64(0)) != 0 {
		goto ac
	}
	ae = 2147483647
ad:
	if base.F64_ne(k, k) != 0 {
		goto ae
	}
	af = ae
af:
	ag = af
	goto B
ac:
	ae = -2147483648
	goto ad
ae:
	af = 0
	goto af
D:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	Fn1759(m, b+576, b+352, b+336)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	goto E
G:
	ai = -1
	goto H
I:
	aj = 2147483647
	goto J
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	Fn1764(m, b+576, b+320, b+304, b+288)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto K
d:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = S
	goto e
c:
	if 3 <= uint64(P) {
		goto ag
	}
	aD = float64(0)
	ao = base.B2i32(1 < uint64(P+-1)) | (base.F64_gt(aC, aD) | base.F64_lt(aC, aD) ^ 1)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = l
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = R
	bf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	bh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	Fn1761(m, b+496, b+144, b+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto m
	}
	ar = base.I32_trunc_sat_f64_s(n)
ai:
	if ar|ao == 0 {
		q = c
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = l
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bj
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = C
	L = base.F64_convert_i32_s(c)
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = C
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	bm = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	Fn1759(m, b+496, b+112, b+96)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bo
	as = c + 1
	ci = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if -1 < c {
		y = c
		goto aj
	}
	if base.F64_gt(L, float64(0)) != 0 {
		goto ak
	}
	at = 0
al:
	y = at
aj:
	if as < c {
		goto am
	}
	au = as
an:
	if 2147483646 < uint32(y) {
		goto n
	}
	if base.F64_ne(L, base.F64_convert_i32_u(y)) != 0 {
		goto n
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bq
	Fn3771(m, base.I32_trunc_sat_f64_u(ci), y, b+32)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bs
ao:
	q = au
	goto f
R:
	am = -1
	goto S
k:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = l
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Q
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	bc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bc
	Fn1759(m, b+544, b+256, b+240)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto U
T:
	if f&4398046511104 != 0 {
		an = b + 496
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
ag:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	b9 = Fn3680(m, b+160)
	a = m.M
	ao = base.B2i32(b9 == 0)
	goto ah
m:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ap
	}
	ap = 2147483647
aq:
	if base.F64_ne(n, n) != 0 {
		goto ar
	}
	aq = ap
as:
	ar = aq
	goto ai
ap:
	ap = -2147483648
	goto aq
ar:
	aq = 0
	goto as
ak:
	at = -1
	goto al
am:
	au = 2147483647
	goto an
n:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	Fn1764(m, b+496, b+80, b+64, b+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bA
	goto ao
W:
	aw = -1
	goto X
Y:
	H = 2147483647
	goto Z
l:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bM
	Fn1764(m, b+528, b+224, b+208, b+192)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	q = H
	goto f
aa:
	I = 2147483647
	goto ab
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dp = *(*int32)(unsafe.Add(a, _consts[36]))
	if dp != 0 {
		goto A
	}
	Fn3698(m)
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
	d = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dV = *(*int32)(unsafe.Add(a, _consts[36]))
	if dV != 0 {
		goto I
	}
	Fn3698(m)
	a = m.M
	goto m
w:
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eu) != 0 {
		goto h
	}
	Fn3694(m, 42, 54144)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 54144)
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
	Fn1506(m, b+320, b+240)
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bm+13)>>3))+uint32(_consts[99]))))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[6]))))
	al = br * 12
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	if uint32(dz) <= uint32(H) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7]))) = H + bs
	dA = *(*int32)(unsafe.Add(a, _consts[9]))
	dB = 67
	*(*uint8)(unsafe.Add(a, uint32(dA+int32(uint32(H)>>4)))) = uint8(dB)
	i = H
	goto e
N:
	i = bq
	goto e
O:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = dw
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	cq = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cq) >> 20)
	dx = *(*int32)(unsafe.Add(a, _consts[102]))
	dy = Fn3668(m, dx, 33562026, g)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = g + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7]))) = G + bp
	du = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(G)>>4)))) = uint8(bo)
	bq = G
	goto o
A:
	dq = 0
	cm = *(*int64)(unsafe.Add(a, _consts[103]))
	cn = *(*int64)(unsafe.Add(a, _consts[104]))
	aG = cm + cn
	W = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	co = *(*int64)(unsafe.Add(a, _consts[106]))
	if co < 51 {
		Y = W
		goto Q
	}
	cp = *(*int64)(unsafe.Add(a, _consts[107]))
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
	aL = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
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
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, aG)
	a = m.M
ab:
	if uint32(r) < 8193 {
		goto ac
	}
	dr = Fn3718(m, r, bo)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[99]))))
	ds = Fn3716(m, aj)
	a = m.M
	if ds == 0 {
		goto O
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[6]))))
	ak = aj * 12
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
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
	dD = *(*int32)(unsafe.Add(a, _consts[36]))
	if dD != 0 {
		goto ad
	}
	Fn3698(m)
	a = m.M
	goto p
ae:
	i = bv
	goto e
af:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = dK
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	cv = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cv) >> 20)
	dL = *(*int32)(unsafe.Add(a, _consts[102]))
	dM = Fn3668(m, dL, 33562026, h)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = h + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7]))) = I + bu
	dI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(I)>>4)))) = uint8(bt)
	bv = I
	goto q
ad:
	dE = 0
	cr = *(*int64)(unsafe.Add(a, _consts[103]))
	cs = *(*int64)(unsafe.Add(a, _consts[104]))
	aP = cr + cs
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	ct = *(*int64)(unsafe.Add(a, _consts[106]))
	if ct < 51 {
		ab = Z
		goto ah
	}
	cu = *(*int64)(unsafe.Add(a, _consts[107]))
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
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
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
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, aP)
	a = m.M
as:
	if uint32(s) < 8193 {
		goto at
	}
	dF = Fn3718(m, s, bt)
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[99]))))
	dG = Fn3716(m, am)
	a = m.M
	if dG == 0 {
		goto af
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[6]))))
	an = am * 12
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	dH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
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
	Fn1506(m, b+320, b+224)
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
	Fn1709(m, b+288, b+176, b+160)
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
	Fn1506(m, b+320, b+144)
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
	Fn1709(m, b+320, b+128, b+112)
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
	Fn1506(m, b+320, b+96)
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
	Fn1506(m, b+304, b+80)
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
	Fn1709(m, b+272, b+64, b+48)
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
	Fn1506(m, b+304, b+32)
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
	Fn1709(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 336
	return
H:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bM+13)>>3))+uint32(_consts[99]))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[6]))))
	ay = bR * 12
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[7])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[8])))
	if uint32(d5) <= uint32(Q) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[7]))) = Q + bS
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	d7 = 195
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(Q)>>4)))) = uint8(d7)
	y = Q
	goto f
aV:
	y = bQ
	goto f
aW:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = d2
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	cH = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(cH) >> 20)
	d3 = *(*int32)(unsafe.Add(a, _consts[102]))
	d4 = Fn3668(m, d3, 33562026, k)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = k + 32
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7]))) = P + bP
	d0 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(d0+int32(uint32(P)>>4)))) = uint8(bO)
	bQ = P
	goto r
I:
	dW = 0
	cD = *(*int64)(unsafe.Add(a, _consts[103]))
	cE = *(*int64)(unsafe.Add(a, _consts[104]))
	aY = cD + cE
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	cF = *(*int64)(unsafe.Add(a, _consts[106]))
	if cF < 51 {
		ae = ac
		goto aY
	}
	cG = *(*int64)(unsafe.Add(a, _consts[107]))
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
	a3 = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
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
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, aY)
	a = m.M
a9:
	if uint32(w) < 8193 {
		goto ba
	}
	dX = Fn3718(m, w, bO)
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[99]))))
	dY = Fn3716(m, aw)
	a = m.M
	if dY == 0 {
		goto aW
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[6]))))
	ax = aw * 12
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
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
	d9 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d9 != 0 {
		goto bb
	}
	Fn3698(m)
	a = m.M
	goto s
bc:
	y = bV
	goto f
bd:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = eg
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	cM = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cM) >> 20)
	eh = *(*int32)(unsafe.Add(a, _consts[102]))
	ei = Fn3668(m, eh, 33562026, l)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = l + 32
	goto bc
be:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7]))) = R + bU
	ee = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(ee+int32(uint32(R)>>4)))) = uint8(bT)
	bV = R
	goto t
bb:
	ea = 0
	cI = *(*int64)(unsafe.Add(a, _consts[103]))
	cJ = *(*int64)(unsafe.Add(a, _consts[104]))
	a7 = cI + cJ
	af = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	cK = *(*int64)(unsafe.Add(a, _consts[106]))
	if cK < 51 {
		ah = af
		goto bf
	}
	cL = *(*int64)(unsafe.Add(a, _consts[107]))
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
	bc = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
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
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, a7)
	a = m.M
bq:
	if uint32(x) < 8193 {
		goto br
	}
	eb = Fn3718(m, x, bT)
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[99]))))
	ec = Fn3716(m, az)
	a = m.M
	if ec == 0 {
		goto bd
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[6]))))
	aA = az * 12
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	if uint32(ed) <= uint32(R) {
		x = bU
		goto s
	}
	goto be
aH:
	Fn3694(m, 42, 54208)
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
	Fn1654(m, b+320, b+208, b+192)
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
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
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
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[109]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n)+4)) = uint8(em)
	b4 = n + 1
	if b4 < n {
		goto bA
	}
	b5 = b4
bB:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[110]))))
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
func Fn2253(m *base.Module, l0 int32) {
	a := m.M
	var W, b, s, X, Y, t, u, o, l, Z, aa, ab, ac, j, ad, v int32
	var n, w, ae, e, af, k, ag, ah, ai, aj, ak, al, am, x, f, y int32
	var p, an, ao, ap, z, aq, ar, A, g, B, q, as, at, au, C, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var c, D, E, aH, aI, aJ, aK, F, G, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, h, a5, a6 int64
	var a7, a8, H, I, a9, J, ba, bb, bc, r, bd, i, be, bf, bg, bh int64
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, K, L, bu, N int64
	var bv, bw, bx, O, P, by, bz, Q, R, S, T, bA, bB, bC, U, bD int64
	var bE, bF, bG, bH, bI, bJ, bK int64
	var d, V, bL, bM, bN, bO, bP float64
	_ = ag
	W = m.G0
	b = W - 4800
	m.G0 = b
	s = 33030144
	if uint32(s) <= uint32(b+672) {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+672)) < 131073 {
		goto h
	}
	Fn1427(m, b+672)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	c = 0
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[6]))))
	o = t * 12
	l = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if uint32(Z) <= uint32(l) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7]))) = l + u
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = 72
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(l)>>4)))) = uint8(ab)
	j = l
s:
	ad = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	n = v + j
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	w = j + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	base.MemoryFill(m, v+w, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(j)
	ae = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(j+e))) = ae
	D = 4690020174592475136
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = D
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = E
	aH = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	Fn2240(m, b+656, b+432, b+416)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+664))
	ag = base.B2i32(k&-129 != 67)
	d = float64(0)
t:
	if k == 72 {
		goto u
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aK
	Fn2465(m, b+2752, b+400)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	F = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = V
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = G
	if F != G {
		goto v
	}
	if base.F64_lt(d, V) != 0 {
		goto i
	}
j:
	m.G0 = b + 4800
	return
a:
	return
r:
	ac = Fn3696(m, u, 72)
	a = m.M
	j = ac
	goto s
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	bd = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	if r == 0 {
		goto k
	}
	if r != 7 {
		goto w
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto k
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = d
	if k != 72 {
		goto x
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	g = base.I32_trunc_sat_f64_u(d)
y:
	if 2147483646 < uint32(g) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto m
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+656))
	B = base.I32_trunc_sat_f64_u(bO)
	q = e + B
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(as) <= uint32(g) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(at) <= uint32(g) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+au+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = i
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bu
	if base.I32_wrap_i64(L) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_u(B)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	bv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bv
	Fn2157(m, b+544, b+144, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
A:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bx
e:
	O = 4689989525705850880
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P
	by = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Fn2472(m, b+2752, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = R
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn2467(m, b+512, b+96, b+80, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+648)))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if uint32(s) <= uint32(b+2752) {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+2752)) < 131073 {
		goto n
	}
	Fn1427(m, b+2752)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
n:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = U
	if bC != 72 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 1
	aE = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bP))))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(aE)
o:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	Fn2466(m, b+2720, b+32, b+16, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto t
C:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(d)
D:
	if 2147483646 < uint32(f) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto q
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	y = base.I32_trunc_sat_f64_u(bM)
	p = e + y
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(an) <= uint32(f) {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(ao) <= uint32(f) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+ap+f<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = I
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	if base.I32_wrap_i64(I) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(y)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	ba = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	Fn2157(m, b+592, b+256, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
F:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bc
	goto b
u:
	bL = *(*float64)(unsafe.Add(a, uint32(b)+656))
	am = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bL))))
	if base.F64_lt(d, base.F64_convert_i32_u(am)) != 0 {
		goto C
	}
	goto j
i:
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = d
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	if k&-129 != 67 {
		goto G
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aU
	Fn1679(m, b+2752, b+320, b+304)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aW
	goto b
v:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aO
	ai = Fn3800(m, b+384, b+368)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto j
	}
	goto i
G:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a0
	Fn2471(m, b+2752, b+352, b+336)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a2
	goto b
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto H
	}
	x = 0
I:
	f = x
	goto D
H:
	x = -1
	goto I
f:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = H
	goto g
q:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a8
	Fn2471(m, b+608, b+288, b+272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
E:
	if h&4398046511104 != 0 {
		z = b + 2752
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = K
	goto d
k:
	Fn3694(m, 42, 371464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if k&-129 != 67 {
		goto J
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bl
	Fn1679(m, b+2752, b+208, b+192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	goto e
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto K
	}
	A = 0
L:
	g = A
	goto y
K:
	A = -1
	goto L
m:
	be = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bh
	Fn2471(m, b+560, b+176, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
z:
	if i&4398046511104 != 0 {
		C = b + 2752
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
J:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	Fn2471(m, b+2752, b+240, b+224)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bt
	goto e
B:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bE
	Fn2465(m, b+2736, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2256(m *base.Module, l0 int32) {
	a := m.M
	var ab, b, x, ac, ad, ae, y, z, q, n, af, ag, ah, ai, l, aj int32
	var A, o, B, ak, f, al, am, an, ao, ap, aq, ar, C, D, g, E int32
	var r, as, at, au, F, av, aw, ax, ay, az, G, H, h, I, s, aA int32
	var aB, aC, J, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT int32
	var c, aU, aV, aW, aX, aY, aZ, K, L, a0, a1, a2, a3, a4, a5, i int64
	var a6, t, N, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, k, bl, bm, O, bn, j, bo, u, P, bp, bq, v, br, bs, bt int64
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, p int64
	var Q, bJ, bK, R, bL, bM, bN, bO, S, T, bP, bQ, bR, bS, bT, U int64
	var bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var d, b2, V, W, b3, b4, X, b5, e, b6, b7, Y, b8, w, b9, Z float64
	var aa, ca float64
	ab = m.G0
	b = ab - 4848
	m.G0 = b
	x = 33030144
	if uint32(x) <= uint32(b+720) {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+720)) < 131073 {
		goto i
	}
	Fn1427(m, b+720)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	aU = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	Fn2475(m, b+704, b+528, b+512)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[6]))))
	q = y * 12
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if uint32(af) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))) = n + z
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	ah = 72
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(n)>>4)))) = uint8(ah)
	l = n
t:
	aj = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	o = A + l
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	B = l + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	base.MemoryFill(m, A+B, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	ak = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l+f))) = ak
	d = float64(0)
u:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	Fn3806(m, b+688, b+496, 401160, 1715912)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if am != 72 {
		goto v
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	an = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(b2))))
	W = base.F64_convert_i32_u(an)
w:
	if base.F64_lt(d, W) != 0 {
		goto j
	}
x:
	m.G0 = b + 4848
	return
a:
	return
s:
	ai = Fn3696(m, z, 72)
	a = m.M
	l = ai
	goto t
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	Fn3806(m, b+656, b+432, 401160, 1715984)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = d
	C = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if C != 72 {
		goto y
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(d)
z:
	if 2147483646 < uint32(g) {
		goto l
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto l
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	E = base.I32_trunc_sat_f64_u(b3)
	r = f + E
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(as) <= uint32(g) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(at) <= uint32(g) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+au+g<<3)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto A
	}
	e = base.F64_reinterpret_i64(i)
	k = 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = e
	bl = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn3806(m, b+2800, b+304, 370832, 1716056)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = O
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	G = base.I32_wrap_i64(O)
	if G != 72 {
		goto B
	}
	if k != 1 {
		goto f
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	h = base.I32_trunc_sat_f64_u(e)
C:
	if 2147483646 < uint32(h) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto o
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	I = base.I32_trunc_sat_f64_u(b6)
	s = f + I
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aA) <= uint32(h) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(aB) <= uint32(h) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+aC+h<<3)))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto D
	}
	v = 1
	w = base.F64_reinterpret_i64(j)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = w
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aH != 0 {
		goto b
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(b9) != 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bI
	aI = Fn3786(m, b+176, 416256, 3)
	a = m.M
	if aI != 0 {
		goto b
	}
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	Q = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	Fn2467(m, b+576, b+160, b+144, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	aK = Fn3786(m, b+112, 416264, 7)
	a = m.M
	if aK == 0 {
		goto h
	}
	if base.I32_wrap_i64(k) != 72 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(e))))
	aa = base.F64_convert_i32_u(aL)
F:
	if base.F64_gt(aa, float64(8)) != 0 {
		goto b
	}
h:
	d = base.F64_add(d, float64(1))
	goto u
G:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a3
	ap = Fn3800(m, b+464, b+448)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		goto x
	}
	goto j
v:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	Fn2465(m, b+2800, b+480)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	K = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = V
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = L
	if K != L {
		goto G
	}
	W = V
	goto w
e:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	e = b5
	k = bk
	goto m
y:
	if C&-129 != 67 {
		goto H
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	Fn1679(m, b+2800, b+384, b+368)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
k:
	if base.F64_gt(d, float64(0)) != 0 {
		goto I
	}
	D = 0
J:
	g = D
	goto z
I:
	D = -1
	goto J
l:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	Fn2471(m, b+2800, b+352, b+336)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
c:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(E)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a7
	Fn2157(m, b+2800, b+320, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
A:
	if i&4398046511104 == 0 {
		goto K
	}
	F = b + 2800
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	X = b4
	t = a6
L:
	if base.I32_wrap_i64(t) != 0 {
		e = X
		k = t
		goto m
	}
	goto c
K:
	X = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	t = int64(uint64(i)>>43) & 255
	goto L
H:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bj
	Fn2471(m, b+2800, b+416, b+400)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
f:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn2471(m, b+2800, b+256, b+240)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bG
	goto g
B:
	if G&-129 != 67 {
		goto f
	}
	if k != 1 {
		goto f
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = by
	Fn1679(m, b+2800, b+288, b+272)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	goto g
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto M
	}
	H = 0
N:
	h = H
	goto C
M:
	H = -1
	goto N
o:
	br = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bu
	Fn2471(m, b+640, b+224, b+208)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(I)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	bp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	Fn2157(m, b+2800, b+192, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	v = bq
	w = b8
	goto p
D:
	if j&4398046511104 == 0 {
		goto O
	}
	J = b + 2800
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	u = bo
	Y = b7
P:
	if base.I32_wrap_i64(u) != 0 {
		v = u
		w = Y
		goto p
	}
	goto d
O:
	u = int64(uint64(j)>>43) & 255
	Y = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto P
b:
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	ca = *(*float64)(unsafe.Add(a, uint32(l0)))
	if uint32(x) <= uint32(b+2800) {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aP-(b+2800)) < 131073 {
		goto q
	}
	Fn1427(m, b+2800)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
q:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = U
	if bT != 72 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(ca))))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(aR)
r:
	bW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	Fn2466(m, b+2768, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
R:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	aN = Fn3800(m, b+80, b+64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 1 {
		goto h
	}
	goto b
E:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	Fn2465(m, b+2800, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	S = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4620693217682128896
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = T
	if S != T {
		goto R
	}
	aa = Z
	goto F
Q:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	Fn2465(m, b+2784, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var G, a, H, I, J, K, L, N, O, j, h, P, Q, R, S, T int32
	var n, e, o, k, U, V, W, p, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, q, ah, r, i, ai, aj, ak, al int32
	var c, am, an, s, ao, ap, l, aq, ar, as, at, au, av, aw, t, ax int64
	var ay, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, aS, aT, u, v, aU, w, aV, aW, aX, aY, aZ int64
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, x, y, ba, bb, bc, bd int64
	var be, bf, bg, z, A, bh, bi, bj, bk, bl, bm, bn, bo, B, bp, bq int64
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI int64
	var C, D, E, d, bJ, bK, bL, F, bM, bN, g float64
	_, _, _ = J, K, P
	G = m.G0
	a = G - 2864
	m.G0 = a
	if 33030144 <= uint32(a+816) {
		goto h
	}
	H = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(H-(a+816)) < 131073 {
		goto h
	}
	Fn1427(m, a+816)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = c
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
	J = 8
	am = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = am
	K = 0
	an = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = c
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = c
	ao = *(*int64)(unsafe.Add(b, _consts[115]))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ao
	ap = *(*int64)(unsafe.Add(b, _consts[116]))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	Fn2464(m, l0, a+560, a+544, a+528)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l
	aq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aq
	if 1 < uint64(l+-1) {
		goto q
	}
	C = *(*float64)(unsafe.Add(b, uint32(l2)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto c
	}
i:
	at = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = at
	au = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aw
	Fn2240(m, a+784, a+496, a+480)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	E = *(*float64)(unsafe.Add(b, uint32(l3)))
	h = *(*int32)(unsafe.Add(b, uint32(a)+792))
	P = base.B2i32(h != 72)
	d = float64(0)
b:
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+800)) = d
	if h != 72 {
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 1
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+784))
	Q = *(*int32)(unsafe.Add(b, uint32(j+base.I32_trunc_sat_f64_u(bJ))))
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(Q)
s:
	az = *(*int64)(unsafe.Add(b, uint32(a)+776))
	if az != 1 {
		goto t
	}
	bK = *(*float64)(unsafe.Add(b, uint32(a)+768))
	if base.F64_lt(d, bK) != 0 {
		goto j
	}
u:
	m.G0 = a + 2864
	return
a:
	return
c:
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = 4690020174592475136
	goto i
q:
	if l == 0 {
		goto c
	}
	ar = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = as
	N = Fn3680(m, a+512)
	b = m.M
	if N != 0 {
		goto i
	}
	goto c
k:
	Fn3694(m, 42, 363568)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ax = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ay
	Fn2465(m, a+768, a+464)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
j:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+736)) = d
	if h != 72 {
		goto v
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto l
	}
	e = base.I32_trunc_sat_f64_u(d)
w:
	if 2147483646 < uint32(e) {
		goto m
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto m
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+784))
	o = base.I32_trunc_sat_f64_u(bL)
	k = j + o
	U = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(U) <= uint32(e) {
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(V) <= uint32(e) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(k)+4))
	f = *(*int64)(unsafe.Add(b, uint32(j+W+e<<3)))
	if f == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(f) {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f
e:
	v = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = v
	aU = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = aU
	if base.I32_wrap_i64(v) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = base.F64_convert_i32_u(o)
	w = 72
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = w
	aV = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aV
	Fn2157(m, a+704, a+320, e)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
y:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aX
f:
	aY = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a1
	if 1 < uint64(t+-1) {
		goto z
	}
	F = float64(0)
	if base.F64_gt(E, F)|base.F64_lt(E, F) != 1 {
		goto g
	}
n:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = a5
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a7
	Fn2472(m, a+688, a+288, a+272)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = a9
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = x
	y = 1
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = y
	ba = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	bc = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bd
	Fn2467(m, a+624, a+256, a+240, a+224)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+696))
	if bg != 1 {
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = 1
	bM = *(*float64)(unsafe.Add(b, uint32(a)+688))
	*(*float64)(unsafe.Add(b, uint32(a)+704)) = base.F64_add(bM, float64(1))
B:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+760))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = bo
	Fn2470(m, a+672, a+176, a+160)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = int64(*(*uint32)(unsafe.Add(b, uint32(a)+744)))
	ag = *(*int32)(unsafe.Add(b, uint32(a)+728))
	if ag != 1 {
		goto C
	}
	q = base.I32_wrap_i64(B)
	if q == 72 {
		goto D
	}
	if q != 0 {
		goto E
	}
	Fn3694(m, 42, 363568)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+776))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aD
	S = Fn3800(m, a+448, a+432)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto u
	}
	goto j
d:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = u
	goto e
v:
	if h&-129 != 67 {
		goto F
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aL
	Fn1679(m, a+624, a+384, a+368)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aN
	goto f
l:
	if base.F64_gt(d, float64(0)) != 0 {
		goto G
	}
	n = 0
H:
	e = n
	goto w
G:
	n = -1
	goto H
m:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aH
	Fn2471(m, a+720, a+352, a+336)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
x:
	if f&4398046511104 != 0 {
		p = a + 624
		*(*int64)(unsafe.Add(b, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+624)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
F:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+784))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+792))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+736))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+744))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aR
	Fn2471(m, a+624, a+416, a+400)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aT
	goto f
g:
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = 4689989525705850880
	goto n
z:
	if t == 0 {
		goto g
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a3
	ab = Fn3680(m, a+304)
	b = m.M
	if ab != 0 {
		goto n
	}
	goto g
A:
	z = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = z
	A = 1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = A
	bh = *(*int64)(unsafe.Add(b, uint32(a)+688))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+696))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = A
	Fn1974(m, a+624, a+208, a+192)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bk
	goto B
C:
	if B == 0 {
		goto k
	}
	bD = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bI
	Fn1764(m, a+624, a+144, a+128, a+112)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
E:
	bx = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a))) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bC
	Fn1764(m, a+624, a+32, a+16, a)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
D:
	bN = *(*float64)(unsafe.Add(b, uint32(a)+736))
	g = *(*float64)(unsafe.Add(b, uint32(a)+720))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto o
	}
	i = base.I32_trunc_sat_f64_u(g)
I:
	if 2147483646 < uint32(i) {
		goto p
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto p
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bq
	Fn3771(m, base.I32_trunc_sat_f64_u(bN), i, a+48)
	b = m.M
	d = base.F64_add(d, float64(1))
	goto b
o:
	if base.F64_gt(g, float64(0)) != 0 {
		goto J
	}
	r = 0
K:
	i = r
	goto I
J:
	r = -1
	goto K
p:
	br = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+720))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+728))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+672))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+680))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bw
	Fn1764(m, a+624, a+96, a+80, a+64)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = base.F64_add(d, float64(1))
	goto b
	goto k
}
func Fn2372(m *base.Module, l0 int32, l1 int32) {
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
	W = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(W-(a+816)) < 131073 {
		goto f
	}
	Fn1427(m, a+816)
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
	v = 4690126689781415936
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = v
	ax = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = v
	Fn2472(m, a+800, a+512, a+496)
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
	Fn2467(m, a+768, a+480, a+464, a+448)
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
	z = 4690153902694203392
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = y
	Fn2472(m, a+752, a+432, a+416)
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
	Fn2470(m, a+624, a+368, a+352)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = D
	E = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = E
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = C
	Fn2240(m, a+736, a+336, a+320)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[1]))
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
	Fn2467(m, a+624, a+128, a+112, a+96)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+632))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+624))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = K
	L = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = J
	Fn2269(m, a+720, a+80, a+64)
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
	Fn1765(m, a+624, a+48, a+32)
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
	R = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	bu = *(*int64)(unsafe.Add(b, uint32(a)+704))
	*(*int64)(unsafe.Add(b, uint32(a))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+712))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bv
	Fn1710(m, l0, a+16, a)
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
	Fn1974(m, a+784, a+400, a+384)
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
	Fn2465(m, a+624, a+304)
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
	ah = Fn3800(m, a+288, a+272)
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
	Fn1679(m, a+624, a+224, a+208)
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
	Fn2471(m, a+704, a+192, a+176)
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
	Fn2157(m, a+624, a+160, e)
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
	Fn2471(m, a+624, a+256, a+240)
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
	Fn2465(m, a+624, a+144)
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
func Fn3796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var fg, b, W, fh, fi, b6, b7, b8, b9, X, fj, fk, fl, aL, fm, fn int32
	var p, fo, ca, cb, Y, fp, fq, fr, h, fs, ft, cc, fu, Z, cd, i int32
	var D, E, ce, cf, fv, q, F, fw, fx, fy, aM, fz, cg, aN, aa, fA int32
	var fB, ch, fC, fD, fE, fF, ci, cj, aO, ab, fG, fH, fI, ck, fJ, r int32
	var G, fK, fL, fM, aP, fN, cl, aQ, ac, fO, fP, cm, fQ, fR, fS, fT int32
	var H, fU, cn, co, cp, cq, cr, cs, ct, cu, fV, s, I, fW, fX, fY int32
	var aR, fZ, cv, aS, ad, f0, f1, cw, f2, f3, f4, f5, cx, cy, aT, ae int32
	var f6, f7, f8, cz, f9, t, J, ga, gb, gc, aU, gd, cA, aV, af, ge int32
	var gf, cB, gg, gh, gi, gj, f, gk, ag, cC, ah, cD, cE, gl, cF, aW int32
	var aX, ai, aY, aj, gm, cG, gn, cH, gp, gq, aZ, a0, cI, a1, a2, cJ int32
	var gr, cK, ak, cL, a3, gs, gt, gu, cM, u, v, cN, g, d, K, gv int32
	var cO, cP, gw, w, L, gx, gy, gz, a4, gA, cQ, a5, al, gB, gC, cR int32
	var gD, gE, gF, gG, cS, cT, a6, am, gH, gI, gJ, cU, gK, x, N, gL int32
	var gM, gN, a7, gO, cV, a8, an, gP, gQ, cW, gR, gS, gT, gU, O, gV int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, gW, y, P, gX, gY, gZ, a9, g0 int32
	var c5, ba, ao, g1, g2, c6, g3, g4, g5, g6, c7, c8, bb, ap, g7, g8 int32
	var g9, c9, ha, z, Q, hb, hc, hd, bc, he, da, bd, aq, hf, hg, db int32
	var hh, hi, hj, hk, c, j, dc, dd, de, be, bf, df, ar, as, at, hl int32
	var dg, hm, dh, hn, ho, bg, bh, di, bi, bj, dj, hp, dk, dl, bk, dm int32
	var hq, dn, bl, bm, au, bn, av, hr, do, hs, dp, ht, hu, bo, bp, dq int32
	var bq, br, dr, hv, ds, dt, hw, R, du, dv, dw, S, A, hx, bs, dx int32
	var dy, hy, B, T, hz, hA, hB, bt, hC, dz, bu, aw, hD, hE, dA, hF int32
	var hG, hH, hI, dB, dC, bv, ax, hJ, hK, hL, dD, hM, C, U, hN, hO int32
	var hP, bw, hQ, dE, bx, ay, hR, hS, dF, hT, hU, hV, hW, az, hX, hY int32
	var dG int32
	var dH, hZ, h0, by, h1, h2, dI, bz, h3, h4, dJ, dK, bA, dL, bB, dM int64
	var dN, aA, dO, dP, dQ, h5, h6, h7, dR, bC, h8, h9, dS, dT, bD, dU int64
	var bE, dV, dW, aB, dX, dY, dZ, ia, ib, ic, d0, bF, id, ie, d1, d2 int64
	var bG, d3, bH, d4, d5, aC, d6, d7, d8, ig, ih, ii, d9, bI, ij, ik int64
	var ea, eb, bJ, ec, bK, ed, ee, aD, ef, eg, eh, il, bL, aE, e, k int64
	var im, ei, ej, in, io, ek, ip, iq, el, bM, ir, is, em, en, bN, eo int64
	var bO, ep, eq, aF, er, es, et, it, iu, iv, eu, bP, iw, ix, ev, ew int64
	var bQ, ex, bR, ey, ez, aG, eA, eB, eC, iy, iz, iA, eD, bS, iB, iC int64
	var eE, eF, bT, eG, bU, eH, eI, aH, eJ, eK, eL, iD, iE, iF, eM, bV int64
	var iG, iH, eN, eO, bW, eP, bX, eQ, eR, aI, eS, eT, eU, iI, bY, V int64
	var l, eV, iJ, iK, eW, bZ, iL, iM, eX, eY, b0, eZ, b1, e0, e1, aJ int64
	var e2, e3, e4, iN, iO, iP, e5, b2, iQ, iR, e6, e7, b3, e8, b4, e9 int64
	var fa, aK, fb, fc, fd, iS int64
	var iT, iU, fe, b5, n, iV, iW, o, ff, iX, iY float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fo, fs, fx, fC, fF, fL, fQ, fT, fX, f2, f5, gb, gg, gj, gv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gD, gG, gM, gR, gU, gY, g3, g6, hc, hh, hk, hA, hF, hI, hO
	_, _ = hT, hW
	fg = m.G0
	b = fg - 64
	m.G0 = b
	dH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dH != 1 {
		goto K
	}
	iT = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn3792(m, l0, iT)
	a = m.M
f:
	m.G0 = b + 64
	return
K:
	W = base.I32_wrap_i64(dH)
	if W&-129 == 67 {
		hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hZ
		h0 = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h0
		goto f
	}
	switch W {
	case 0:
		S = 33561768
		goto c
	case 1, 3, 4, 5, 6:
		goto g
	case 2:
		goto L
	case 7:
		goto M
	default:
	}
	if W != 72 {
		goto g
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[1]))
	iU = *(*float64)(unsafe.Add(a, uint32(l1)))
	b6 = base.I32_trunc_sat_f64_u(iU)
	b7 = *(*int32)(unsafe.Add(a, uint32(fi+b6)))
	b8 = 195
	b9 = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	fj = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fj) <= uint32(X) {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = X + b9
	fk = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fk+int32(uint32(X)>>4)))) = uint8(b8)
	aL = X
O:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aL+fn))) = fm
	fe = base.F64_convert_i32_u(aL)
	if 1 <= b7 {
		goto P
	}
	eV = 195
	ff = fe
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	*(*float64)(unsafe.Add(a, uint32(l0))) = ff
	goto f
c:
	A = 0
R:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	if hx != 0 {
		A = A + 1
		goto R
	}
	bs = A + 0
	dx = A + 4
	if uint32(dx) < 8193 {
		goto S
	}
	dy = 195
	hy = m.G0
	B = hy - 32
	m.G0 = B
	T = dx
m:
	hz = *(*int32)(unsafe.Add(a, _consts[36]))
	if hz != 0 {
		goto T
	}
	Fn3698(m)
	a = m.M
	goto m
g:
	if W == 6 {
		goto U
	}
	dw = 33561790
V:
	S = dw
	goto c
M:
	iY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iY) != 0 {
		goto g
	}
	S = 33561652
	goto c
L:
	iX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iX) != 0 {
		goto W
	}
	dv = 33561666
X:
	S = dv
	goto c
N:
	fl = Fn3696(m, b9, b8)
	a = m.M
	aL = fl
	goto O
P:
	by = 195
	b5 = fe
	p = 0
Y:
	if p == 0 {
		e = by
		n = b5
		goto n
	}
	fo = 0
	ca = 195
	cb = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	fp = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(fp) <= uint32(Y) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = Y + cb
	fq = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fq+int32(uint32(Y)>>4)))) = uint8(ca)
	h = Y
aa:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = h + ft
	*(*int32)(unsafe.Add(a, uint32(cc))) = 1
	fu = 44
	*(*uint8)(unsafe.Add(a, uint32(cc+4))) = uint8(fu)
	Z = base.I32_trunc_sat_f64_u(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(cd+h)))
	D = *(*int32)(unsafe.Add(a, uint32(cd+Z)))
	E = i + D
	if by != 195 {
		goto ab
	}
	ce = E + 4
	if uint32(ce) < 8193 {
		goto ac
	}
	cf = 195
	fv = m.G0
	q = fv - 32
	m.G0 = q
	F = ce
o:
	fw = *(*int32)(unsafe.Add(a, _consts[36]))
	if fw != 0 {
		goto ad
	}
	Fn3698(m)
	a = m.M
	goto o
ae:
	eV = l
	ff = o
	goto Q
n:
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = cL + b6
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(gs) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(gt) <= uint32(p) {
		l = e
		o = n
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	k = *(*int64)(unsafe.Add(a, uint32(cL+gu+p<<3)))
	if k == 0 {
		l = e
		o = n
		goto a
	}
	if 18444492273895866367 < uint64(k) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
p:
	in = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	Fn3796(m, b+24, b+8)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+32))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+24))
	u = base.I32_trunc_sat_f64_u(n)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(cN+v)))
	d = *(*int32)(unsafe.Add(a, uint32(cN+u)))
	K = g + d
	gv = base.B2i32(e != 195)
	if e != 195 {
		goto q
	}
	if ek != 195 {
		goto q
	}
	cO = K + 4
	if uint32(cO) < 8193 {
		goto ag
	}
	cP = 195
	gw = m.G0
	w = gw - 32
	m.G0 = w
	L = cO
r:
	gx = *(*int32)(unsafe.Add(a, _consts[36]))
	if gx != 0 {
		goto ah
	}
	Fn3698(m)
	a = m.M
	goto r
Z:
	fr = Fn3696(m, cb, ca)
	a = m.M
	h = fr
	goto aa
d:
	e = aE
	n = base.F64_convert_i32_u(ak)
	goto n
ab:
	cs = E << 1
	ct = cs + 4
	if uint32(ct) < 8193 {
		goto ai
	}
	cu = 67
	fV = m.G0
	s = fV - 32
	m.G0 = s
	I = ct
s:
	fW = *(*int32)(unsafe.Add(a, _consts[36]))
	if fW != 0 {
		goto aj
	}
	Fn3698(m)
	a = m.M
	goto s
h:
	fU = 0
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	co = cn + H
	*(*int32)(unsafe.Add(a, uint32(co))) = E
	if D == fU {
		goto ak
	}
	cp = 4
	base.MemoryCopy(m, co+cp, cn+Z+cp, D)
ak:
	if i == 0 {
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = 4
	base.MemoryCopy(m, cq+H+D+cr, cq+h+cr, i)
al:
	aE = 195
	ak = H
	goto d
ac:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+11)>>3))+uint32(_consts[99]))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[6]))))
	aO = ci * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	fG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[8])))
	if uint32(fG) <= uint32(ab) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7]))) = ab + cj
	fH = *(*int32)(unsafe.Add(a, _consts[9]))
	fI = 195
	*(*uint8)(unsafe.Add(a, uint32(fH+int32(uint32(ab)>>4)))) = uint8(fI)
	H = ab
	goto h
an:
	H = ch
	goto h
ao:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fD
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	h5 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(h5) >> 20)
	fE = *(*int32)(unsafe.Add(a, _consts[102]))
	fF = Fn3668(m, fE, 33562026, q)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = q + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7]))) = aa + cg
	fB = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(aa)>>4)))) = uint8(cf)
	ch = aa
	goto t
ad:
	fx = 0
	h1 = *(*int64)(unsafe.Add(a, _consts[103]))
	h2 = *(*int64)(unsafe.Add(a, _consts[104]))
	dI = h1 + h2
	bz = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	h3 = *(*int64)(unsafe.Add(a, _consts[106]))
	if h3 < 51 {
		bB = bz
		goto aq
	}
	h4 = *(*int64)(unsafe.Add(a, _consts[107]))
	dJ = h4 << 1
	dK = 134217728
	if dJ < dK {
		goto ar
	}
	bA = dK
as:
	if bz < bA {
		goto at
	}
	dL = bz
au:
	bB = dL
aq:
	dM = 134217728
	dN = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(dN) < uint64(dM) {
		goto av
	}
	aA = 0
aw:
	dO = 1048576
	if uint64(dO) < uint64(aA) {
		goto ax
	}
	dP = dO
ay:
	if uint64(aA) < uint64(bB) {
		goto az
	}
	dQ = bB
aA:
	if dI < dQ {
		goto aB
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, dI)
	a = m.M
aB:
	if uint32(F) < 8193 {
		goto aC
	}
	fy = Fn3718(m, F, cf)
	a = m.M
	ch = fy
	goto t
ar:
	bA = dJ
	goto as
at:
	dL = bA
	goto au
av:
	aA = int64(uint64(dM-dN) >> 2)
	goto aw
ax:
	dP = aA
	goto ay
az:
	dQ = dP
	goto aA
aC:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[99]))))
	fz = Fn3716(m, aM)
	a = m.M
	if fz == 0 {
		goto ao
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[6]))))
	aN = aM * 12
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	if uint32(fA) <= uint32(aa) {
		F = cg
		goto o
	}
	goto ap
am:
	ck = 195
	fJ = m.G0
	r = fJ - 32
	m.G0 = r
	G = cj
u:
	fK = *(*int32)(unsafe.Add(a, _consts[36]))
	if fK != 0 {
		goto aD
	}
	Fn3698(m)
	a = m.M
	goto u
aE:
	H = cm
	goto h
aF:
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fR
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	ia = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ia) >> 20)
	fS = *(*int32)(unsafe.Add(a, _consts[102]))
	fT = Fn3668(m, fS, 33562026, r)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = r + 32
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7]))) = ac + cl
	fP = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(ac)>>4)))) = uint8(ck)
	cm = ac
	goto v
aD:
	fL = 0
	h6 = *(*int64)(unsafe.Add(a, _consts[103]))
	h7 = *(*int64)(unsafe.Add(a, _consts[104]))
	dR = h6 + h7
	bC = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	h8 = *(*int64)(unsafe.Add(a, _consts[106]))
	if h8 < 51 {
		bE = bC
		goto aH
	}
	h9 = *(*int64)(unsafe.Add(a, _consts[107]))
	dS = h9 << 1
	dT = 134217728
	if dS < dT {
		goto aI
	}
	bD = dT
aJ:
	if bC < bD {
		goto aK
	}
	dU = bC
aL:
	bE = dU
aH:
	dV = 134217728
	dW = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(dW) < uint64(dV) {
		goto aM
	}
	aB = 0
aN:
	dX = 1048576
	if uint64(dX) < uint64(aB) {
		goto aO
	}
	dY = dX
aP:
	if uint64(aB) < uint64(bE) {
		goto aQ
	}
	dZ = bE
aR:
	if dR < dZ {
		goto aS
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, dR)
	a = m.M
aS:
	if uint32(G) < 8193 {
		goto aT
	}
	fM = Fn3718(m, G, ck)
	a = m.M
	cm = fM
	goto v
aI:
	bD = dS
	goto aJ
aK:
	dU = bD
	goto aL
aM:
	aB = int64(uint64(dV-dW) >> 2)
	goto aN
aO:
	dY = aB
	goto aP
aQ:
	dZ = dY
	goto aR
aT:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[99]))))
	fN = Fn3716(m, aP)
	a = m.M
	if fN == 0 {
		goto aF
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[6]))))
	aQ = aP * 12
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	fO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	if uint32(fO) <= uint32(ac) {
		G = cl
		goto u
	}
	goto aG
i:
	gk = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = ag + f
	*(*int32)(unsafe.Add(a, uint32(cC))) = E
	ah = D << 1
	if ah == gk {
		goto aU
	}
	cD = 4
	base.MemoryCopy(m, cC+cD, ag+Z+cD, ah)
aU:
	bL = 67
	if i == 0 {
		aE = bL
		ak = f
		goto d
	}
	cE = i & 3
	gl = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i) < 4 {
		a0 = gl
		goto aV
	}
	aW = 0
	aX = ag + ah
aW:
	ai = aX + f
	aY = 4
	aj = cF + h + aW
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj+aY))))
	*(*uint16)(unsafe.Add(a, uint32(ai+aY))) = uint16(gm)
	cG = 6
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aj+5))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cG))) = uint16(gn)
	cH = 8
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aj+cG))))
	*(*uint16)(unsafe.Add(a, uint32(ai+cH))) = uint16(gp)
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aj+7))))
	*(*uint16)(unsafe.Add(a, uint32(ai+10))) = uint16(gq)
	aZ = aW + aY
	if i&-4 != aZ {
		aW = aZ
		aX = aX + cH
		goto aW
	}
	if cE == 0 {
		aE = bL
		ak = f
		goto d
	}
	a0 = aZ
aV:
	cI = 4
	a1 = ag + (f + a0<<1 + ah) + cI
	a2 = cF + (a0 + h) + cI
	cJ = cE
aX:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(gr)
	cK = cJ + -1
	if cK != 0 {
		a1 = a1 + 2
		a2 = a2 + 1
		cJ = cK
		goto aX
	}
	aE = bL
	ak = f
	goto d
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cs+11)>>3))+uint32(_consts[99]))))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[6]))))
	aT = cx * 12
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[8])))
	if uint32(f6) <= uint32(ae) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7]))) = ae + cy
	f7 = *(*int32)(unsafe.Add(a, _consts[9]))
	f8 = 67
	*(*uint8)(unsafe.Add(a, uint32(f7+int32(uint32(ae)>>4)))) = uint8(f8)
	f = ae
	goto i
aZ:
	f = cw
	goto i
a0:
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = f3
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	ig = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(ig) >> 20)
	f4 = *(*int32)(unsafe.Add(a, _consts[102]))
	f5 = Fn3668(m, f4, 33562026, s)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = s + 32
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7]))) = ad + cv
	f1 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(f1+int32(uint32(ad)>>4)))) = uint8(cu)
	cw = ad
	goto w
aj:
	fX = 0
	ib = *(*int64)(unsafe.Add(a, _consts[103]))
	ic = *(*int64)(unsafe.Add(a, _consts[104]))
	d0 = ib + ic
	bF = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	id = *(*int64)(unsafe.Add(a, _consts[106]))
	if id < 51 {
		bH = bF
		goto a2
	}
	ie = *(*int64)(unsafe.Add(a, _consts[107]))
	d1 = ie << 1
	d2 = 134217728
	if d1 < d2 {
		goto a3
	}
	bG = d2
a4:
	if bF < bG {
		goto a5
	}
	d3 = bF
a6:
	bH = d3
a2:
	d4 = 134217728
	d5 = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(d5) < uint64(d4) {
		goto a7
	}
	aC = 0
a8:
	d6 = 1048576
	if uint64(d6) < uint64(aC) {
		goto a9
	}
	d7 = d6
ba:
	if uint64(aC) < uint64(bH) {
		goto bb
	}
	d8 = bH
bc:
	if d0 < d8 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, d0)
	a = m.M
bd:
	if uint32(I) < 8193 {
		goto be
	}
	fY = Fn3718(m, I, cu)
	a = m.M
	cw = fY
	goto w
a3:
	bG = d1
	goto a4
a5:
	d3 = bG
	goto a6
a7:
	aC = int64(uint64(d4-d5) >> 2)
	goto a8
a9:
	d7 = aC
	goto ba
bb:
	d8 = d7
	goto bc
be:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[99]))))
	fZ = Fn3716(m, aR)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[6]))))
	aS = aR * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[8])))
	if uint32(f0) <= uint32(ad) {
		I = cv
		goto s
	}
	goto a1
aY:
	cz = 67
	f9 = m.G0
	t = f9 - 32
	m.G0 = t
	J = cy
x:
	ga = *(*int32)(unsafe.Add(a, _consts[36]))
	if ga != 0 {
		goto bf
	}
	Fn3698(m)
	a = m.M
	goto x
bg:
	f = cB
	goto i
bh:
	gg = 0
	gh = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = gh
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	il = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = int64(uint64(il) >> 20)
	gi = *(*int32)(unsafe.Add(a, _consts[102]))
	gj = Fn3668(m, gi, 33562026, t)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = t + 32
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7]))) = af + cA
	gf = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(af)>>4)))) = uint8(cz)
	cB = af
	goto y
bf:
	gb = 0
	ih = *(*int64)(unsafe.Add(a, _consts[103]))
	ii = *(*int64)(unsafe.Add(a, _consts[104]))
	d9 = ih + ii
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	ij = *(*int64)(unsafe.Add(a, _consts[106]))
	if ij < 51 {
		bK = bI
		goto bj
	}
	ik = *(*int64)(unsafe.Add(a, _consts[107]))
	ea = ik << 1
	eb = 134217728
	if ea < eb {
		goto bk
	}
	bJ = eb
bl:
	if bI < bJ {
		goto bm
	}
	ec = bI
bn:
	bK = ec
bj:
	ed = 134217728
	ee = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(ee) < uint64(ed) {
		goto bo
	}
	aD = 0
bp:
	ef = 1048576
	if uint64(ef) < uint64(aD) {
		goto bq
	}
	eg = ef
br:
	if uint64(aD) < uint64(bK) {
		goto bs
	}
	eh = bK
bt:
	if d9 < eh {
		goto bu
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, d9)
	a = m.M
bu:
	if uint32(J) < 8193 {
		goto bv
	}
	gc = Fn3718(m, J, cz)
	a = m.M
	cB = gc
	goto y
bk:
	bJ = ea
	goto bl
bm:
	ec = bJ
	goto bn
bo:
	aD = int64(uint64(ed-ee) >> 2)
	goto bp
bq:
	eg = aD
	goto br
bs:
	eh = eg
	goto bt
bv:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[99]))))
	gd = Fn3716(m, aU)
	a = m.M
	if gd == 0 {
		goto bh
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[6]))))
	aV = aU * 12
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	ge = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[8])))
	if uint32(ge) <= uint32(af) {
		J = cA
		goto x
	}
	goto bi
a:
	du = p + 1
	if du != b7 {
		by = l
		b5 = o
		p = du
		goto Y
	}
	goto ae
af:
	if k&4398046511104 == 0 {
		goto bw
	}
	cM = b + 40
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	im = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ej = im
bx:
	switch base.I32_wrap_i64(ej) {
	case 0:
		l = e
		o = n
		goto a
	default:
		goto p
	case 7:
		goto by
	}
bw:
	ei = int64(uint64(k)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	ej = ei
	goto bx
by:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+40))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		l = e
		o = n
		goto a
	}
	goto p
b:
	l = V
	o = base.F64_convert_i32_u(R)
	goto a
q:
	c2 = K << 1
	c3 = c2 + 4
	if uint32(c3) < 8193 {
		goto bz
	}
	c4 = 67
	gW = m.G0
	y = gW - 32
	m.G0 = y
	P = c3
z:
	gX = *(*int32)(unsafe.Add(a, _consts[36]))
	if gX != 0 {
		goto bA
	}
	Fn3698(m)
	a = m.M
	goto z
j:
	gV = 0
	cX = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = cX + O
	*(*int32)(unsafe.Add(a, uint32(cY))) = K
	if d == gV {
		goto bB
	}
	cZ = 4
	base.MemoryCopy(m, cY+cZ, cX+u+cZ, d)
bB:
	if g == 0 {
		goto bC
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = 4
	base.MemoryCopy(m, c0+O+d+c1, c0+v+c1, g)
bC:
	V = 195
	R = O
	goto b
ag:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+11)>>3))+uint32(_consts[99]))))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS<<1)+uint32(_consts[6]))))
	a6 = cS * 12
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7])))
	gH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	if uint32(gH) <= uint32(am) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7]))) = am + cT
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	gJ = 195
	*(*uint8)(unsafe.Add(a, uint32(gI+int32(uint32(am)>>4)))) = uint8(gJ)
	O = am
	goto j
bE:
	O = cR
	goto j
bF:
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gE
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	it = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(it) >> 20)
	gF = *(*int32)(unsafe.Add(a, _consts[102]))
	gG = Fn3668(m, gF, 33562026, w)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = w + 32
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7]))) = al + cQ
	gC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(al)>>4)))) = uint8(cP)
	cR = al
	goto A
ah:
	gy = 0
	ip = *(*int64)(unsafe.Add(a, _consts[103]))
	iq = *(*int64)(unsafe.Add(a, _consts[104]))
	el = ip + iq
	bM = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	ir = *(*int64)(unsafe.Add(a, _consts[106]))
	if ir < 51 {
		bO = bM
		goto bH
	}
	is = *(*int64)(unsafe.Add(a, _consts[107]))
	em = is << 1
	en = 134217728
	if em < en {
		goto bI
	}
	bN = en
bJ:
	if bM < bN {
		goto bK
	}
	eo = bM
bL:
	bO = eo
bH:
	ep = 134217728
	eq = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(eq) < uint64(ep) {
		goto bM
	}
	aF = 0
bN:
	er = 1048576
	if uint64(er) < uint64(aF) {
		goto bO
	}
	es = er
bP:
	if uint64(aF) < uint64(bO) {
		goto bQ
	}
	et = bO
bR:
	if el < et {
		goto bS
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, el)
	a = m.M
bS:
	if uint32(L) < 8193 {
		goto bT
	}
	gz = Fn3718(m, L, cP)
	a = m.M
	cR = gz
	goto A
bI:
	bN = em
	goto bJ
bK:
	eo = bN
	goto bL
bM:
	aF = int64(uint64(ep-eq) >> 2)
	goto bN
bO:
	es = aF
	goto bP
bQ:
	et = es
	goto bR
bT:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[99]))))
	gA = Fn3716(m, a4)
	a = m.M
	if gA == 0 {
		goto bF
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[6]))))
	a5 = a4 * 12
	al = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	gB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[8])))
	if uint32(gB) <= uint32(al) {
		L = cQ
		goto r
	}
	goto bG
bD:
	cU = 195
	gK = m.G0
	x = gK - 32
	m.G0 = x
	N = cT
B:
	gL = *(*int32)(unsafe.Add(a, _consts[36]))
	if gL != 0 {
		goto bU
	}
	Fn3698(m)
	a = m.M
	goto B
bV:
	O = cW
	goto j
bW:
	gR = 0
	gS = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(x+16))) = gS
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	iy = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = int64(uint64(iy) >> 20)
	gT = *(*int32)(unsafe.Add(a, _consts[102]))
	gU = Fn3668(m, gT, 33562026, x)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.G0 = x + 32
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7]))) = an + cV
	gQ = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(an)>>4)))) = uint8(cU)
	cW = an
	goto C
bU:
	gM = 0
	iu = *(*int64)(unsafe.Add(a, _consts[103]))
	iv = *(*int64)(unsafe.Add(a, _consts[104]))
	eu = iu + iv
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	iw = *(*int64)(unsafe.Add(a, _consts[106]))
	if iw < 51 {
		bR = bP
		goto bY
	}
	ix = *(*int64)(unsafe.Add(a, _consts[107]))
	ev = ix << 1
	ew = 134217728
	if ev < ew {
		goto bZ
	}
	bQ = ew
b0:
	if bP < bQ {
		goto b1
	}
	ex = bP
b2:
	bR = ex
bY:
	ey = 134217728
	ez = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(ez) < uint64(ey) {
		goto b3
	}
	aG = 0
b4:
	eA = 1048576
	if uint64(eA) < uint64(aG) {
		goto b5
	}
	eB = eA
b6:
	if uint64(aG) < uint64(bR) {
		goto b7
	}
	eC = bR
b8:
	if eu < eC {
		goto b9
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, eu)
	a = m.M
b9:
	if uint32(N) < 8193 {
		goto ca
	}
	gN = Fn3718(m, N, cU)
	a = m.M
	cW = gN
	goto C
bZ:
	bQ = ev
	goto b0
b1:
	ex = bQ
	goto b2
b3:
	aG = int64(uint64(ey-ez) >> 2)
	goto b4
b5:
	eB = aG
	goto b6
b7:
	eC = eB
	goto b8
ca:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[99]))))
	gO = Fn3716(m, a7)
	a = m.M
	if gO == 0 {
		goto bW
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[6]))))
	a8 = a7 * 12
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7])))
	gP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8])))
	if uint32(gP) <= uint32(an) {
		N = cV
		goto B
	}
	goto bX
k:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	dc = j + c
	*(*int32)(unsafe.Add(a, uint32(dc))) = K
	dd = dc + 4
	if e != 195 {
		goto cb
	}
	if d == 0 {
		goto e
	}
	de = d & 3
	if uint32(d) < 4 {
		bh = 0
		goto cc
	}
	be = c
	bf = u
	df = 0
cd:
	ar = j + be
	as = 4
	at = j + bf
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	*(*uint16)(unsafe.Add(a, uint32(ar+as))) = uint16(hl)
	dg = 6
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dg))) = uint16(hm)
	dh = 8
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(at+dg))))
	*(*uint16)(unsafe.Add(a, uint32(ar+dh))) = uint16(hn)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(at+7))))
	*(*uint16)(unsafe.Add(a, uint32(ar+10))) = uint16(ho)
	bg = df + as
	if d&-4 != bg {
		be = be + dh
		bf = bf + as
		df = bg
		goto cd
	}
	if de == 0 {
		goto e
	}
	bh = bg
cc:
	di = j + 4
	bi = di + (bh + u)
	bj = di + (c + bh<<1)
	dj = de
ce:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(hp)
	dk = dj + -1
	if dk != 0 {
		bi = bi + 1
		bj = bj + 2
		dj = dk
		goto ce
	}
e:
	bk = d << 1
	if ek != 195 {
		goto cf
	}
	bY = 67
	if g == 0 {
		V = bY
		R = c
		goto b
	}
	dm = g & 3
	hq = 0
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g) < 4 {
		bp = hq
		goto cg
	}
	bl = 0
	bm = j + bk
ch:
	au = bm + c
	bn = 4
	av = dn + v + bl
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(av+bn))))
	*(*uint16)(unsafe.Add(a, uint32(au+bn))) = uint16(hr)
	do = 6
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	*(*uint16)(unsafe.Add(a, uint32(au+do))) = uint16(hs)
	dp = 8
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(av+do))))
	*(*uint16)(unsafe.Add(a, uint32(au+dp))) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(av+7))))
	*(*uint16)(unsafe.Add(a, uint32(au+10))) = uint16(hu)
	bo = bl + bn
	if g&-4 != bo {
		bl = bo
		bm = bm + dp
		goto ch
	}
	if dm == 0 {
		V = bY
		R = c
		goto b
	}
	bp = bo
cg:
	dq = 4
	bq = j + (c + bp<<1 + bk) + dq
	br = dn + (bp + v) + dq
	dr = dm
ci:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(hv)
	ds = dr + -1
	if ds != 0 {
		bq = bq + 2
		br = br + 1
		dr = ds
		goto ci
	}
	V = bY
	R = c
	goto b
bz:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c2+11)>>3))+uint32(_consts[99]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[6]))))
	bb = c7 * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	if uint32(g7) <= uint32(ap) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))) = ap + c8
	g8 = *(*int32)(unsafe.Add(a, _consts[9]))
	g9 = 67
	*(*uint8)(unsafe.Add(a, uint32(g8+int32(uint32(ap)>>4)))) = uint8(g9)
	c = ap
	goto k
ck:
	c = c6
	goto k
cl:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = g4
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	iD = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(iD) >> 20)
	g5 = *(*int32)(unsafe.Add(a, _consts[102]))
	g6 = Fn3668(m, g5, 33562026, y)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = y + 32
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7]))) = ao + c5
	g2 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(ao)>>4)))) = uint8(c4)
	c6 = ao
	goto D
bA:
	gY = 0
	iz = *(*int64)(unsafe.Add(a, _consts[103]))
	iA = *(*int64)(unsafe.Add(a, _consts[104]))
	eD = iz + iA
	bS = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	iB = *(*int64)(unsafe.Add(a, _consts[106]))
	if iB < 51 {
		bU = bS
		goto cn
	}
	iC = *(*int64)(unsafe.Add(a, _consts[107]))
	eE = iC << 1
	eF = 134217728
	if eE < eF {
		goto co
	}
	bT = eF
cp:
	if bS < bT {
		goto cq
	}
	eG = bS
cr:
	bU = eG
cn:
	eH = 134217728
	eI = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(eI) < uint64(eH) {
		goto cs
	}
	aH = 0
ct:
	eJ = 1048576
	if uint64(eJ) < uint64(aH) {
		goto cu
	}
	eK = eJ
cv:
	if uint64(aH) < uint64(bU) {
		goto cw
	}
	eL = bU
cx:
	if eD < eL {
		goto cy
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, eD)
	a = m.M
cy:
	if uint32(P) < 8193 {
		goto cz
	}
	gZ = Fn3718(m, P, c4)
	a = m.M
	c6 = gZ
	goto D
co:
	bT = eE
	goto cp
cq:
	eG = bT
	goto cr
cs:
	aH = int64(uint64(eH-eI) >> 2)
	goto ct
cu:
	eK = aH
	goto cv
cw:
	eL = eK
	goto cx
cz:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[99]))))
	g0 = Fn3716(m, a9)
	a = m.M
	if g0 == 0 {
		goto cl
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[6]))))
	ba = a9 * 12
	ao = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	if uint32(g1) <= uint32(ao) {
		P = c5
		goto z
	}
	goto cm
cj:
	c9 = 67
	ha = m.G0
	z = ha - 32
	m.G0 = z
	Q = c8
E:
	hb = *(*int32)(unsafe.Add(a, _consts[36]))
	if hb != 0 {
		goto cA
	}
	Fn3698(m)
	a = m.M
	goto E
cB:
	c = db
	goto k
cC:
	hh = 0
	hi = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hi
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	iI = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(iI) >> 20)
	hj = *(*int32)(unsafe.Add(a, _consts[102]))
	hk = Fn3668(m, hj, 33562026, z)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = z + 32
	goto cB
cD:
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7]))) = aq + da
	hg = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(hg+int32(uint32(aq)>>4)))) = uint8(c9)
	db = aq
	goto F
cA:
	hc = 0
	iE = *(*int64)(unsafe.Add(a, _consts[103]))
	iF = *(*int64)(unsafe.Add(a, _consts[104]))
	eM = iE + iF
	bV = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	iG = *(*int64)(unsafe.Add(a, _consts[106]))
	if iG < 51 {
		bX = bV
		goto cE
	}
	iH = *(*int64)(unsafe.Add(a, _consts[107]))
	eN = iH << 1
	eO = 134217728
	if eN < eO {
		goto cF
	}
	bW = eO
cG:
	if bV < bW {
		goto cH
	}
	eP = bV
cI:
	bX = eP
cE:
	eQ = 134217728
	eR = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(eR) < uint64(eQ) {
		goto cJ
	}
	aI = 0
cK:
	eS = 1048576
	if uint64(eS) < uint64(aI) {
		goto cL
	}
	eT = eS
cM:
	if uint64(aI) < uint64(bX) {
		goto cN
	}
	eU = bX
cO:
	if eM < eU {
		goto cP
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, eM)
	a = m.M
cP:
	if uint32(Q) < 8193 {
		goto cQ
	}
	hd = Fn3718(m, Q, c9)
	a = m.M
	db = hd
	goto F
cF:
	bW = eN
	goto cG
cH:
	eP = bW
	goto cI
cJ:
	aI = int64(uint64(eQ-eR) >> 2)
	goto cK
cL:
	eT = aI
	goto cM
cN:
	eU = eT
	goto cO
cQ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[99]))))
	he = Fn3716(m, bc)
	a = m.M
	if he == 0 {
		goto cC
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[6]))))
	bd = bc * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7])))
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	if uint32(hf) <= uint32(aq) {
		Q = da
		goto E
	}
	goto cD
cb:
	dl = d << 1
	if dl == 0 {
		goto e
	}
	base.MemoryCopy(m, dd, j+u+4, dl)
	goto e
cf:
	dt = g << 1
	if dt == 0 {
		goto cR
	}
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, dd+bk, hw+v+4, dt)
cR:
	V = 67
	R = c
	goto b
W:
	dv = 33561661
	goto X
U:
	dw = 33561612
	goto V
l:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	dG = hY + az
	*(*int32)(unsafe.Add(a, uint32(dG))) = bs
	if bs == hX {
		goto cS
	}
	base.MemoryCopy(m, dG+4, S, bs)
cS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(az)
	goto f
S:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+11)>>3))+uint32(_consts[99]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB<<1)+uint32(_consts[6]))))
	bv = dB * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[7])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[8])))
	if uint32(hJ) <= uint32(ax) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[7]))) = ax + dC
	hK = *(*int32)(unsafe.Add(a, _consts[9]))
	hL = 195
	*(*uint8)(unsafe.Add(a, uint32(hK+int32(uint32(ax)>>4)))) = uint8(hL)
	az = ax
	goto l
cU:
	az = dA
	goto l
cV:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = hG
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	iN = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(iN) >> 20)
	hH = *(*int32)(unsafe.Add(a, _consts[102]))
	hI = Fn3668(m, hH, 33562026, B)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.G0 = B + 32
	goto cU
cW:
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7]))) = aw + dz
	hE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(hE+int32(uint32(aw)>>4)))) = uint8(dy)
	dA = aw
	goto G
T:
	hA = 0
	iJ = *(*int64)(unsafe.Add(a, _consts[103]))
	iK = *(*int64)(unsafe.Add(a, _consts[104]))
	eW = iJ + iK
	bZ = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	iL = *(*int64)(unsafe.Add(a, _consts[106]))
	if iL < 51 {
		b1 = bZ
		goto cX
	}
	iM = *(*int64)(unsafe.Add(a, _consts[107]))
	eX = iM << 1
	eY = 134217728
	if eX < eY {
		goto cY
	}
	b0 = eY
cZ:
	if bZ < b0 {
		goto c0
	}
	eZ = bZ
c1:
	b1 = eZ
cX:
	e0 = 134217728
	e1 = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(e1) < uint64(e0) {
		goto c2
	}
	aJ = 0
c3:
	e2 = 1048576
	if uint64(e2) < uint64(aJ) {
		goto c4
	}
	e3 = e2
c5:
	if uint64(aJ) < uint64(b1) {
		goto c6
	}
	e4 = b1
c7:
	if eW < e4 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, eW)
	a = m.M
c8:
	if uint32(T) < 8193 {
		goto c9
	}
	hB = Fn3718(m, T, dy)
	a = m.M
	dA = hB
	goto G
cY:
	b0 = eX
	goto cZ
c0:
	eZ = b0
	goto c1
c2:
	aJ = int64(uint64(e0-e1) >> 2)
	goto c3
c4:
	e3 = aJ
	goto c5
c6:
	e4 = e3
	goto c7
c9:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[99]))))
	hC = Fn3716(m, bt)
	a = m.M
	if hC == 0 {
		goto cV
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[6]))))
	bu = bt * 12
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7])))
	hD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[8])))
	if uint32(hD) <= uint32(aw) {
		T = dz
		goto m
	}
	goto cW
cT:
	dD = 195
	hM = m.G0
	C = hM - 32
	m.G0 = C
	U = dC
H:
	hN = *(*int32)(unsafe.Add(a, _consts[36]))
	if hN != 0 {
		goto da
	}
	Fn3698(m)
	a = m.M
	goto H
db:
	az = dF
	goto l
dc:
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = hU
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	iS = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(iS) >> 20)
	hV = *(*int32)(unsafe.Add(a, _consts[102]))
	hW = Fn3668(m, hV, 33562026, C)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = C + 32
	goto db
J:
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7]))) = ay + dE
	hS = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(ay)>>4)))) = uint8(dD)
	dF = ay
	goto I
da:
	hO = 0
	iO = *(*int64)(unsafe.Add(a, _consts[103]))
	iP = *(*int64)(unsafe.Add(a, _consts[104]))
	e5 = iO + iP
	b2 = int64(*(*uint32)(unsafe.Add(a, _consts[105])))
	iQ = *(*int64)(unsafe.Add(a, _consts[106]))
	if iQ < 51 {
		b4 = b2
		goto dd
	}
	iR = *(*int64)(unsafe.Add(a, _consts[107]))
	e6 = iR << 1
	e7 = 134217728
	if e6 < e7 {
		goto de
	}
	b3 = e7
df:
	if b2 < b3 {
		goto dg
	}
	e8 = b2
dh:
	b4 = e8
dd:
	e9 = 134217728
	fa = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if uint64(fa) < uint64(e9) {
		goto di
	}
	aK = 0
dj:
	fb = 1048576
	if uint64(fb) < uint64(aK) {
		goto dk
	}
	fc = fb
dl:
	if uint64(aK) < uint64(b4) {
		goto dm
	}
	fd = b4
dn:
	if e5 < fd {
		goto do
	}
	*(*int64)(unsafe.Add(a, _consts[103])) = 0
	Fn3717(m, e5)
	a = m.M
do:
	if uint32(U) < 8193 {
		goto dp
	}
	hP = Fn3718(m, U, dD)
	a = m.M
	dF = hP
	goto I
de:
	b3 = e6
	goto df
dg:
	e8 = b3
	goto dh
di:
	aK = int64(uint64(e9-fa) >> 2)
	goto dj
dk:
	fc = aK
	goto dl
dm:
	fd = fc
	goto dn
dp:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[99]))))
	hQ = Fn3716(m, bw)
	a = m.M
	if hQ == 0 {
		goto dc
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[6]))))
	bx = bw * 12
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	hR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
	if uint32(hR) <= uint32(ay) {
		U = dE
		goto H
	}
	goto J
	goto J
}
