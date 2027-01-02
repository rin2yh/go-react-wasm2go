package p232

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p231"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, aq, ar, u, d, e, as, f, n, at, v, w, x int32
	var au, av, aw, ax, y, g, ay, h, o, az, z, A, B, aA, aB, aC int32
	var C, i, aD, j, p, aE, D, E, F, aF, aG, aH, aI, aJ, aK, aL int32
	var G, k, aM, l, q, aN, H, I, J, aO, aP, aQ, aR, aS, aT, aU int32
	var c, aV, aW, K, aX, aY, aZ, a0, a1, a2, r, s, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, bd, be, L, N, O, bf, bg, bh, bi, bj int64
	var bk, P, Q, R, bl, bm, bn, bo, S, bp, bq, br, bs, t, bt, bu int64
	var bv, bw, bx, by, bz, T, U, V, bA, bB, W, bC, bD, bE, bF, bG int64
	var X, Y, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, Z int64
	var aa, ab, bT, bU, bV, bW, ac, ad, bX, bY, ae, af, ag, ah, ai, aj float64
	var bZ, b0, ak, al, am float64
	an = m.G0
	b = an - 2720
	m.G0 = b
	if 33030144 <= uint32(b+672) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+672)) < 131073 {
		goto h
	}
	Fn8678(m, b+672)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aW
	Fn10157(m, b+656, b+416, 111736, 3426648)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(K+-1) {
		goto o
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto i
	}
d:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 2720
	return
a:
	return
i:
	u = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aZ == 7 {
		goto p
	}
	e = u
q:
	if e == 0 {
		f = u
		goto r
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = as
r:
	if f == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[2])))
	if int32(uint32(n)>>16) != f {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	v = d + at
	w = n & 65535
	x = w << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	bU = *(*float64)(unsafe.Add(a, uint32(v+x+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bU
s:
	r = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	Fn10157(m, b+624, b+368, 261760, 3426792)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	Fn10157(m, b+592, b+352, 111736, 3426864)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	Fn10157(m, b+576, b+336, 368, 3426936)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ba
	y = 0
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bb == 7 {
		goto t
	}
	g = y
u:
	if g == 0 {
		h = y
		goto v
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ay
v:
	if h == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[3])))
	if int32(uint32(o)>>16) != h {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	z = d + az
	A = o & 65535
	B = A << 3
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bc
	bW = *(*float64)(unsafe.Add(a, uint32(z+B+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bW
w:
	L = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = L
	Fn10157(m, b+528, b+304, 292424, 3427080)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(O+-1) {
		goto x
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+528))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto l
	}
b:
	G = 0
	bZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bw == 7 {
		goto y
	}
	k = G
z:
	if k == 0 {
		l = G
		goto A
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = aM
A:
	if l == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[4])))
	if int32(uint32(q)>>16) != l {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	H = d + aN
	I = q & 65535
	J = I << 3
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bx
	b0 = *(*float64)(unsafe.Add(a, uint32(H+J+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = b0
B:
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	Fn10157(m, b+480, b+144, 261688, 3427512)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(V+-1) {
		goto C
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+480))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto c
	}
D:
	am = float64(5)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = am
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	bC = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
F:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	Fn10157(m, b+432, b+112, 111736, 3427584)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn10157(m, b+464, b+96, 128032, 3427656)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	Fn10157(m, b+448, b+80, 128016, 3427728)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	Fn9933(m, b+432, b+64, b+48, b+32, b+16, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
o:
	if K == 0 {
		goto d
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	ar = Fn10003(m, b+400)
	a = m.M
	if ar == 0 {
		goto d
	}
	goto i
p:
	e = base.I32_trunc_sat_f64_u(bT)
	goto q
j:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a2
	Fn9162(m, b+432, b+384, 268120, 3426720)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto s
t:
	g = base.I32_trunc_sat_f64_u(bV)
	goto u
k:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	Fn9162(m, b+432, b+320, 149184, 3427008)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto w
e:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 4625478292286210048
	goto F
l:
	C = 0
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto G
	}
	i = C
H:
	if i == 0 {
		j = C
		goto I
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = aD
I:
	if j == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(p)>>16) != j {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	D = d + aE
	E = p & 65535
	F = E << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bi
	bY = *(*float64)(unsafe.Add(a, uint32(D+F+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = bY
J:
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	Fn10157(m, b+496, b+256, 124552, 3427224)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if 1 < uint64(R+-1) {
		goto K
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+496))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) != 1 {
		goto f
	}
	goto b
x:
	if O == 0 {
		goto b
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bg
	aC = Fn10003(m, b+288)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto l
G:
	i = base.I32_trunc_sat_f64_u(bX)
	goto H
n:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	Fn9162(m, b+432, b+272, 245536, 3427152)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto J
f:
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	Fn10157(m, b+512, b+224, 135192, 3427296)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(S+-1) {
		goto L
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+512))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) != 1 {
		goto g
	}
	goto b
K:
	if R == 0 {
		goto f
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bm
	aH = Fn10003(m, b+240)
	a = m.M
	if aH != 0 {
		goto b
	}
	goto f
g:
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	Fn10157(m, b+432, b+192, 135208, 3427368)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = t
	bt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	if 1 < uint64(t+-1) {
		goto M
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto b
	}
	goto e
L:
	if S == 0 {
		goto g
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	aJ = Fn10003(m, b+208)
	a = m.M
	if aJ != 0 {
		goto b
	}
	goto g
M:
	if t == 0 {
		goto e
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	aL = Fn10003(m, b+176)
	a = m.M
	if aL == 0 {
		goto e
	}
	goto b
y:
	k = base.I32_trunc_sat_f64_u(bZ)
	goto z
m:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	Fn9162(m, b+432, b+160, 268120, 3427440)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto B
c:
	am = float64(8201)
	goto E
C:
	if V == 0 {
		goto c
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	aQ = Fn10003(m, b+128)
	a = m.M
	if aQ != 0 {
		goto D
	}
	goto c
	goto c
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ar, b, as, at, s, d, au, E, av, F, aw, ax, e, ay, az, aA int32
	var aB, aC, aD, aE, aF int32
	var g, G, H, t, aG, aH, I, u, aI, o, J, aJ, aK, aL, aM, aN int64
	var K, aO, L, aP, aQ, p, N, O, P, Q, aR, v, h, R, S, T int64
	var aS, w, U, V, W, aT, x, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var q, X, Y, Z, aa, a3, y, ab, ac, ad, a4, z, ae, af, ag, a5 int64
	var A, a6, a7, a8, a9, ba, bb, bc, bd, be, r, ah, ai, aj, ak, bf int64
	var B, al, am, an, bg, C, ao, ap, aq, bh, D, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var bu, i, bv, bw, f, bx, by, bz, j, c, bA, k, l, bB, n float64
	ar = m.G0
	b = ar - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		t = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	t = H
u:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	bu = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = s + base.I32_trunc_sat_f64_u(bv)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aI)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	E = base.I32_wrap_i64(I)
	if E != 0 {
		goto v
	}
	o = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682245527872471040
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bw
	if E != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	av = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(av)
	F = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if F != 0 {
		goto z
	}
	aw = Fn10115(m, 192080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn9394(m, b+496, b+264, 2178384, b+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
A:
	e = s + l1
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	Fn10157(m, b+496, b+232, 109272, 2818608)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = by
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn10157(m, b+496, b+216, 172984, 2818680)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	O = N + -1
	if 3 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	P = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(P) {
		goto C
	}
	Q = P
D:
	v = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	R = h + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto F
	}
	T = S
G:
	w = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674181704
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	U = u + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	V = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(V) {
		goto I
	}
	W = V
J:
	x = W
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+496, b+152, 127912, 2818752)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Y = X + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto L
	}
	aa = Z
M:
	y = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	ab = h + -1
	if 3 < uint64(ab) {
		goto f
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto O
	}
	ad = ac
P:
	z = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = t + -1
	if 3 < uint64(ae) {
		goto g
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	af = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(af) {
		goto R
	}
	ag = af
S:
	A = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10157(m, b+496, b+88, 173568, 2818824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto h
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aj = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aj) {
		goto U
	}
	ak = aj
V:
	B = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	al = h + -1
	if 3 < uint64(al) {
		goto i
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto X
	}
	an = am
Y:
	C = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674181120
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ao = o + -1
	if 3 < uint64(ao) {
		goto j
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ap = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ap) {
		goto aa
	}
	aq = ap
ab:
	D = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto ac
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	o = I
	goto w
x:
	f = bu
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto A
b:
	v = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aR = Fn9997(m, j)
	a = m.M
	v = aR
	goto l
C:
	Q = 9221120237041090560
	goto D
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aS = Fn9997(m, c)
	a = m.M
	w = aS
	goto m
F:
	T = 9221120237041090560
	goto G
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aT = Fn9997(m, i)
	a = m.M
	x = aT
	goto n
I:
	W = 9221120237041090560
	goto J
e:
	y = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a3 = Fn9997(m, k)
	a = m.M
	y = a3
	goto o
L:
	aa = 9221120237041090560
	goto M
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a4 = Fn9997(m, c)
	a = m.M
	z = a4
	goto p
O:
	ad = 9221120237041090560
	goto P
g:
	A = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a5 = Fn9997(m, l)
	a = m.M
	A = a5
	goto q
R:
	ag = 9221120237041090560
	goto S
h:
	B = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	bf = Fn9997(m, n)
	a = m.M
	B = bf
	goto r
U:
	ak = 9221120237041090560
	goto V
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bg = Fn9997(m, c)
	a = m.M
	C = bg
	goto s
X:
	an = 9221120237041090560
	goto Y
j:
	D = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bh = Fn9997(m, f)
	a = m.M
	D = bh
	goto t
aa:
	aq = 9221120237041090560
	goto ab
ac:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto ad
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var R, b, S, T, U, r, V, W, X, s, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, o, h, t, e, am, u, an, ao int32
	var ap, aq, f, i, ar, d, v, as, at, au, av, aw, ax, ay, az, aA int32
	var c, aB, aC, p, aD, aE, w, aF, aG, aH, aI, aJ, j, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, x, aS, aT, aU, aV, y, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, z, A, a5, a6, a7, a8, a9, ba, k, bb, bc, bd int64
	var be, bf, bg, bh, bi, B, bj, C, bk, bl, bm, bn, bo, D, bp, bq int64
	var br, E, l, bs, bt, bu, F, G, n, bv, bw, bx, by, bz, bA, bB int64
	var bC, bD, bE, H, bF, bG, bH, bI, bJ, bK, bL, bM, I, J, K, L int64
	var bN, q, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, N, O, b3, b4, b5, b6, b7, b8, P, Q, g float64
	R = m.G0
	b = R - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+976)) < 131073 {
		goto d
	}
	Fn8678(m, b+976)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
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
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	Fn8719(m, b+784, b+648)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto m
	}
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if p == 0 {
		goto e
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	r = base.I32_trunc_sat_f64_u(b1)
	if p != 7 {
		goto n
	}
	if r == 0 {
		goto e
	}
n:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = Fn10113(m, W+6798, V)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(X)
	s = base.I32_wrap_i64(p)
	if s == 81 {
		goto o
	}
	if s != 72 {
		goto p
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+r)+12))
	if aa == Y {
		goto q
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	Fn10157(m, b+784, b+488, 97256, 5505288)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b2
	w = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = w
	aF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aH = *(*int64)(unsafe.Add(a, uint32(l5)))
	aI = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aG
	Fn9870(m, b+896, b+472, b+456, b+440)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
r:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aP
f:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	Fn9140(m, b+944, b+312)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
s:
	B = *(*int64)(unsafe.Add(a, uint32(b)+944))
	bj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bj
	C = *(*int64)(unsafe.Add(a, uint32(b)+952))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = B
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	h = o + l1
	b4 = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b4
	t = 2
	Fn9120(m, b+784, t)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bn
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	e = o + base.I32_trunc_sat_f64_u(b5)
	am = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683224642977005568
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = b6
	bo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bo)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if u != 0 {
		goto t
	}
	an = Fn10115(m, 732080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(an)
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = D
	bp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn9394(m, b+784, b+296, 2486616, b+280)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
u:
	b7 = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b7
	E = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = E
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l
	bs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	Fn9870(m, b+784, b+264, b+248, b+232)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	bv = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn9876(m, b+848, b+216, b+200, b+184, b+168)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	f = b + 672
	i = b + 152
	ar = m.G0
	d = ar - 48
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v == 6 {
		goto v
	}
	if v != 33 {
		goto w
	}
	bB = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bC
	Fn8721(m, d+32, d+16)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bE
	Fn8779(m, f, d)
	a = m.M
g:
	m.G0 = d + 48
	H = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(H+-1) {
		goto x
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+672))
	Q = float64(0)
	if base.F64_gt(P, Q)|base.F64_lt(P, Q) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bg
	goto f
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
	bb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	Fn9106(m, b+896, b+536, b+520, b+504)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ba
	goto s
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a4
	Fn10157(m, b+864, b+376, 97256, 6292248)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a5
	Fn9870(m, b+912, b+360, b+344, b+328)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
o:
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aR
	Fn8778(m, b+752, b+632)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(x+-1) {
		goto y
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+752))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto k
	}
	goto b
q:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
	aK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j
	Fn8733(m, b+896, b+424, b+408, b+392)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto r
k:
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aV
	Fn10157(m, b+784, b+600, 97256, 5505360)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b3
	y = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l5)))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aX
	Fn9870(m, b+896, b+584, b+568, b+552)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
y:
	if x == 0 {
		goto b
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aT
	ae = Fn10003(m, b+616)
	a = m.M
	if ae == 0 {
		goto b
	}
	goto k
t:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(u)
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*float64)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(as+base.I32_trunc_sat_f64_u(b8))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(au)>>4) & 1)
	goto g
w:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto g
h:
	Fn9120(m, b+832, 4)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	Fn10157(m, b+816, b+120, 376, 5505432)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	Fn9306(m, b+784, b+104, b+88)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+848))
	I = *(*int64)(unsafe.Add(a, uint32(b)+856))
	J = I + -1
	if 3 < uint64(J) {
		goto c
	}
	switch base.I32_wrap_i64(J) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	K = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(K) {
		goto A
	}
	L = K
B:
	q = L
l:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	Fn9895(m, b+800, b+72, b+56, b+40, 1, b+664)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto C
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	Fn10004(m, l0, b+24, b+8)
	a = m.M
D:
	m.G0 = b + 3024
	return
x:
	if H == 0 {
		goto i
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bG
	av = Fn10003(m, b+136)
	a = m.M
	if av == 0 {
		goto i
	}
	goto h
c:
	q = I<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
E:
	bN = Fn9997(m, g)
	a = m.M
	q = bN
	goto l
A:
	L = 9221120237041090560
	goto B
C:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	goto D
}
func Fn1881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, aA, e, l, G, q, d, H, aB, aC, I int32
	var aD, r, aE, aF, aG, J, aH, aI, aJ, n, f, aK, K, L, s, aL int32
	var aM, aN, N, aO, aP, aQ, O, t, aR, aS, aT, P, aU, aV, aW, aX int32
	var aY, u, aZ, a0, a1 int32
	var c, a2, a3, Q, R, a4, a5, a6, a7, g, a8, a9, ba, bb, h, S int64
	var T, bc, bd, be, bf, bg, U, V, W, bh, X, bi, bj, v, Y, Z int64
	var bk, bl, aa, ab, w, ac, k, i, bm, x, ad, bn, y, ae, af, bo int64
	var bp, ag, ah, bq, br, z, bs, A, o, j, ai, aj, bt, bu, ak, al int64
	var bv, bw, bx, by, bz, bA, bB, bC, bD, am, B, bE, an, bF, bG, ao int64
	var C, D, bH, bI, ap, p, aq, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS int64
	var bT, bU, ar, as, bV, at, bW, bX, au, bY, E, bZ, b0, b1, b2, F float64
	var b3, b4 float64
	av = m.G0
	b = av - 2816
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aw-(b+768)) < 131073 {
		goto l
	}
	Fn8678(m, b+768)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	c = 0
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
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	Fn9934(m, b+752, b+448)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	R = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	if R == 72 {
		goto s
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	Fn9115(m, b+736, b+432)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	Fn10116(m, b+416)
	a = m.M
s:
	aA = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	l = e + l1
	bT = *(*float64)(unsafe.Add(a, uint32(b)+752))
	G = base.I32_trunc_sat_f64_u(bT)
	q = e + G
	d = aA
t:
	if R != 72 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H <= d {
		goto c
	}
	if uint32(H) <= uint32(d) {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aB) <= uint32(d) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aC+d<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
e:
	W = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	bh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bh
	if base.I32_wrap_i64(W) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(G)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = X
	bi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bi
	Fn9424(m, b+704, b+352, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
w:
	n = d + 1
f:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bj
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Y
	at = *(*float64)(unsafe.Add(a, uint32(b)+720))
	f = base.I32_wrap_i64(Y)
	if uint32(f+-80) < 12 {
		y = v
		goto m
	}
	Z = 0
	if f == 72 {
		k = Z
		goto n
	}
	if f == 195 {
		k = Z
		goto n
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	Fn9115(m, b+608, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	Fn10116(m, b+320)
	a = m.M
	bW = *(*float64)(unsafe.Add(a, uint32(b)+704))
	K = base.I32_trunc_sat_f64_u(bW)
	w = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ac = w & 4294967295
	if ac != 0 {
		goto o
	}
	if K != 0 {
		goto o
	}
	k = w
n:
	if f != 72 {
		y = k
		goto m
	}
	L = base.I32_trunc_sat_f64_u(at)
	s = e + L
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if aL == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aM == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aN)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto x
	}
	A = 1
	E = base.F64_reinterpret_i64(i)
	o = k
p:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = E
	if f != 72 {
		goto y
	}
	O = base.I32_trunc_sat_f64_u(at)
	t = e + O
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(aR) < 2 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(aS) <= 1 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+aT)+8))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
h:
	B = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = B
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bE
	if base.I32_wrap_i64(B) != 0 {
		ao = B
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(O)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	bF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bF
	Fn9424(m, b+656, b+128, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+664))
	ao = bG
A:
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = 0
	C = ao
	F = b2
	D = o
q:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = F
	if D != 0 {
		goto B
	}
	if u == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bI
	Fn9116(m, b+608, b+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
C:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(l)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	b3 = *(*float64)(unsafe.Add(a, uint32(l)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = b3
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aq
	b4 = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b4
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	Fn9876(m, b+624, b+96, b+80, b+64, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	Fn9901(m, b+608, b+32, b+16, b)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		d = n
		goto t
	}
a:
	return
d:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = V
	goto e
c:
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	if be != 0 {
		goto D
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto E
	}
D:
	Fn10117(m)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bg
	Fn9116(m, b+608, b+368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
E:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2816
	return
u:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	Fn9207(m, b+608, b+400)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bb
	bU = *(*float64)(unsafe.Add(a, uint32(b)+736))
	r = e + base.I32_trunc_sat_f64_u(bU)
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(aE) < 3 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(aF) <= 2 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aG)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h
j:
	T = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(T+-1) {
		goto G
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+576))
	as = float64(0)
	if base.F64_gt(ar, as)|base.F64_lt(ar, as) != 1 {
		n = d
		goto f
	}
	goto c
v:
	if g&4398046511104 != 0 {
		I = b + 608
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
i:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = S
	goto j
F:
	if h&4398046511104 != 0 {
		J = b + 576
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
G:
	if T == 0 {
		n = d
		goto f
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	aH = Fn10003(m, b+384)
	a = m.M
	if aH == 0 {
		n = d
		goto f
	}
	goto c
g:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = am
	goto h
o:
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bz
	Fn9207(m, b+608, b+288)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bA
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn9207(m, b+608, b+272)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+616))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = base.B2i32(ac == 0) | base.B2i32(K != 0)
	C = bD
	F = b1
	D = w
	goto q
k:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+608))
	A = bs
	E = bY
	o = z
	goto p
m:
	if f&-129 != 67 {
		goto H
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn9060(m, b+608, b+224, b+208)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	z = y
	goto k
b:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(L)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	bn = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	Fn9424(m, b+608, b+304, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = k
	goto k
x:
	if i&4398046511104 == 0 {
		goto I
	}
	N = b + 608
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+608))
	x = bm
	au = bX
J:
	if base.I32_wrap_i64(x) != 0 {
		A = x
		E = au
		o = k
		goto p
	}
	goto b
I:
	x = int64(uint64(i)>>43) & 255
	au = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto J
H:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ag
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ah
	bq = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	Fn9878(m, b+608, b+256, b+240)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	z = y
	goto k
y:
	if f&-129 != 67 {
		goto K
	}
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ai
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aj
	bt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn9060(m, b+608, b+160, b+144)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
r:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = 0
	C = bx
	F = bZ
	D = o
	goto q
z:
	if j&4398046511104 != 0 {
		P = b + 608
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
K:
	ak = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ak
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = al
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = al
	Fn9878(m, b+608, b+192, b+176)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var am, b, an, ao, u, c, e, ap, f, p, aq, v, w, x, ar, as int32
	var at, y, g, au, h, q, av, z, A, B, aw, ax, ay, az, aA, aB int32
	var C, i, aC, j, r, aD, D, E, F, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, G, k, aM, l, s, aN, H, I, J, aO, aP, aQ, aR, aS, K int32
	var n, aT, o, t, aU, L, N, O, aV, aW, aX int32
	var d, aY, aZ, a0, a1, P, Q, R, S, a2, a3, T, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, U, V, bc, bd, be, bf, bg, bh, W, bi, bj, bk int64
	var bl, bm, bn, bo, bp, X, Y, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, Z, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var aa, ab, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, ac, ad, ae, af, b4, b5, b6, b7 int64
	var b8, b9, ag, ah, ca, cb, ai, aj, cc, cd, ak, al, ce, cf, cg, ch float64
	am = m.G0
	b = am - 2752
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+704)) < 131073 {
		goto d
	}
	Fn8678(m, b+704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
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
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aY == 7 {
		goto o
	}
	e = u
p:
	if e == 0 {
		f = u
		goto q
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = ap
q:
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[14])))
	if int32(uint32(p)>>16) != f {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	v = c + aq
	w = p & 65535
	x = w << 3
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(v+w+x&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aZ
	b9 = *(*float64)(unsafe.Add(a, uint32(v+x+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = b9
r:
	P = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Q
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	S = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	Fn9870(m, b+544, b+480, b+464, b+448)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+552))
	if 1 < uint64(T+-1) {
		goto s
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+544))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto f
	}
g:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(W+-1) {
		goto t
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto h
	}
i:
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bD
	Fn10157(m, b+672, b+208, 136600, 3465600)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(Z+-1) {
		goto u
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+672))
	al = float64(0)
	if base.F64_gt(ak, al)|base.F64_lt(ak, al) != 1 {
		goto c
	}
b:
	K = 0
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b0 == 7 {
		goto v
	}
	n = K
w:
	if n == 0 {
		o = K
		goto x
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aT
x:
	if o == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[15])))
	if int32(uint32(t)>>16) != o {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	L = c + aU
	N = t & 65535
	O = N << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(L+N+O&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b1
	ch = *(*float64)(unsafe.Add(a, uint32(L+O+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
k:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	af = 4681725458872532992
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		m.G0 = b + 2752
		return
	}
a:
	return
o:
	e = base.I32_trunc_sat_f64_u(b8)
	goto p
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	Fn9162(m, b+560, b+496, 267904, 3465168)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto r
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a7
	y = 0
	ca = *(*float64)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 7 {
		goto z
	}
	g = y
A:
	if g == 0 {
		h = y
		goto B
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = au
B:
	if h == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[16])))
	if int32(uint32(q)>>16) != h {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	z = c + av
	A = q & 65535
	B = A << 3
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a9
	cb = *(*float64)(unsafe.Add(a, uint32(z+B+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cb
C:
	U = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	Fn9881(m, b+640, b+400, b+384)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if ay == 0 {
		goto D
	}
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	Fn9166(m, b+624, b+368, 136600, b+352, 3465312, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
s:
	if T == 0 {
		goto g
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a5
	at = Fn10003(m, b+432)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
z:
	g = base.I32_trunc_sat_f64_u(ca)
	goto A
l:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	Fn9162(m, b+560, b+416, 295712, 3465240)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto C
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	C = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bm == 7 {
		goto E
	}
	i = C
F:
	if i == 0 {
		j = C
		goto G
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aC
G:
	if j == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[17])))
	if int32(uint32(r)>>16) != j {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	D = c + aD
	E = r & 65535
	F = E << 3
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(D+E+F&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bn
	cd = *(*float64)(unsafe.Add(a, uint32(D+F+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cd
H:
	X = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = br
	Fn10157(m, b+608, b+304, 147544, 3465456)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	Fn9870(m, b+592, b+288, b+272, b+256)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if aH == 0 {
		goto I
	}
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	Fn9166(m, b+576, b+240, 136600, b+224, 3465528, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
t:
	if W == 0 {
		goto i
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	aB = Fn10003(m, b+336)
	a = m.M
	if aB == 0 {
		goto i
	}
	goto h
E:
	i = base.I32_trunc_sat_f64_u(cc)
	goto F
m:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	Fn9162(m, b+560, b+320, 245720, 3465384)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto H
I:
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
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bJ
	G = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	bK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bK == 7 {
		goto J
	}
	k = G
K:
	if k == 0 {
		l = G
		goto L
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aM
L:
	if l == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[18])))
	if int32(uint32(s)>>16) != l {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	H = c + aN
	I = s & 65535
	J = I << 3
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bL
	cf = *(*float64)(unsafe.Add(a, uint32(H+J+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cf
M:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aa
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bP
	Fn10157(m, b+592, b+160, 147544, 3465744)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bS
	Fn9870(m, b+576, b+144, b+128, b+112)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if aR == 0 {
		goto y
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	Fn9166(m, b+560, b+96, 136600, b+80, 3465816, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
u:
	if Z == 0 {
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	aL = Fn10003(m, b+192)
	a = m.M
	if aL != 0 {
		goto b
	}
	goto c
J:
	k = base.I32_trunc_sat_f64_u(ce)
	goto K
n:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	Fn9162(m, b+560, b+176, 245696, 3465672)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto M
v:
	n = base.I32_trunc_sat_f64_u(cg)
	goto w
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	Fn9162(m, b+560, b+64, 245008, 3465888)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ar, b, as, at, s, d, au, E, av, F, aw, ax, e, ay, az, aA int32
	var aB, aC, aD, aE, aF int32
	var g, G, H, t, aG, aH, I, u, aI, o, J, aJ, aK, aL, aM, aN int64
	var K, aO, L, aP, aQ, p, N, O, P, Q, aR, v, h, R, S, T int64
	var aS, w, U, V, W, aT, x, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var q, X, Y, Z, aa, a3, y, ab, ac, ad, a4, z, ae, af, ag, a5 int64
	var A, a6, a7, a8, a9, ba, bb, bc, bd, be, r, ah, ai, aj, ak, bf int64
	var B, al, am, an, bg, C, ao, ap, aq, bh, D, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var bu, i, bv, bw, f, bx, by, bz, j, c, bA, k, l, bB, n float64
	ar = m.G0
	b = ar - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		t = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	t = H
u:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	bu = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = s + base.I32_trunc_sat_f64_u(bv)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aI)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	E = base.I32_wrap_i64(I)
	if E != 0 {
		goto v
	}
	o = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681610559907430400
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bw
	if E != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	av = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(av)
	F = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if F != 0 {
		goto z
	}
	aw = Fn10115(m, 181152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn9394(m, b+496, b+264, 2167224, b+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
A:
	e = s + l1
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	Fn10157(m, b+496, b+232, 100032, 2774472)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = by
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn10157(m, b+496, b+216, 111736, 2774544)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	O = N + -1
	if 3 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	P = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(P) {
		goto C
	}
	Q = P
D:
	v = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	R = h + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto F
	}
	T = S
G:
	w = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	U = u + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	V = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(V) {
		goto I
	}
	W = V
J:
	x = W
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+496, b+152, 127936, 2774616)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Y = X + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto L
	}
	aa = Z
M:
	y = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	ab = h + -1
	if 3 < uint64(ab) {
		goto f
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto O
	}
	ad = ac
P:
	z = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = t + -1
	if 3 < uint64(ae) {
		goto g
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	af = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(af) {
		goto R
	}
	ag = af
S:
	A = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10157(m, b+496, b+88, 157488, 2774688)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto h
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aj = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aj) {
		goto U
	}
	ak = aj
V:
	B = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	al = h + -1
	if 3 < uint64(al) {
		goto i
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto X
	}
	an = am
Y:
	C = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674197200
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ao = o + -1
	if 3 < uint64(ao) {
		goto j
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ap = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ap) {
		goto aa
	}
	aq = ap
ab:
	D = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto ac
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	o = I
	goto w
x:
	f = bu
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto A
b:
	v = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aR = Fn9997(m, j)
	a = m.M
	v = aR
	goto l
C:
	Q = 9221120237041090560
	goto D
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aS = Fn9997(m, c)
	a = m.M
	w = aS
	goto m
F:
	T = 9221120237041090560
	goto G
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aT = Fn9997(m, i)
	a = m.M
	x = aT
	goto n
I:
	W = 9221120237041090560
	goto J
e:
	y = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a3 = Fn9997(m, k)
	a = m.M
	y = a3
	goto o
L:
	aa = 9221120237041090560
	goto M
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a4 = Fn9997(m, c)
	a = m.M
	z = a4
	goto p
O:
	ad = 9221120237041090560
	goto P
g:
	A = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a5 = Fn9997(m, l)
	a = m.M
	A = a5
	goto q
R:
	ag = 9221120237041090560
	goto S
h:
	B = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	bf = Fn9997(m, n)
	a = m.M
	B = bf
	goto r
U:
	ak = 9221120237041090560
	goto V
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bg = Fn9997(m, c)
	a = m.M
	C = bg
	goto s
X:
	an = 9221120237041090560
	goto Y
j:
	D = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bh = Fn9997(m, f)
	a = m.M
	D = bh
	goto t
aa:
	aq = 9221120237041090560
	goto ab
ac:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto ad
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, b, S, T, t, d, g, U, h, o, V, u, v, w, W, X int32
	var Y, Z, aa, ab, ac, ad, p, x, ae, af, ag, ah, ai, i, q, aj int32
	var y, z, A, ak, al, am, an, ao, ap, B, j, aq, k, r, ar, C int32
	var D, E, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var c, aC, aD, aE, aF, aG, aH, F, G, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ, aR, e, H, I, J, K, aS, s, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, l, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, bx, by, n, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, L, N, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, O, P, b2, b3, b4, b5, b6, b7, b8, b9, Q int64
	var ca, cb, f, cc, cd, ce, cf, cg float64
	R = m.G0
	b = R - 2880
	m.G0 = b
	if 33030144 <= uint32(b+832) {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(S-(b+832)) < 131073 {
		goto c
	}
	Fn8678(m, b+832)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	c = 0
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
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ca = *(*float64)(unsafe.Add(a, uint32(l2)))
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aE == 7 {
		goto h
	}
	g = t
i:
	if g == 0 {
		h = t
		goto j
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = U
j:
	if h == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[20])))
	if int32(uint32(o)>>16) != h {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	u = d + V
	v = o & 65535
	w = v << 3
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aF
	cb = *(*float64)(unsafe.Add(a, uint32(u+w+o&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cb
k:
	F = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = F
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aJ
	Fn10157(m, b+768, b+600, 111736, 5931024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aM
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	Fn9876(m, b+704, b+584, b+568, b+552, b+536)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	J = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(J) {
		goto m
	}
	K = J
n:
	s = K
e:
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	aT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	Fn9927(m, b+816, 2, Z+7349, b+520, l1, b+504, b+488, 1, b+648)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a0
	Fn9115(m, b+800, b+472)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	Fn10116(m, b+456)
	a = m.M
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = l
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a4
	ac = Fn9956(m, b+440, b+424, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto p
	}
	p = 0
q:
	x = d + p
r:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a7
	Fn9957(m, b+704, b+408)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	af = Fn9958(m, b+392)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto s
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	Fn9477(m, b+704, b+376)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bf
s:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bh
	if p != 0 {
		goto t
	}
	i = 0
u:
	if i == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+5931096+i<<2&28)))
	if int32(uint32(q)>>16) != i {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = d + aj
	z = q & 65535
	A = z << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	cd = *(*float64)(unsafe.Add(a, uint32(y+A+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cd
v:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	Fn10157(m, b+736, b+344, 111736, 5931168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = br
	bx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = by
	Fn9933(m, b+704, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	bz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bA
	an = Fn9956(m, b+248, b+232, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto r
	}
o:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if bB != 0 {
		goto w
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.I32_trunc_sat_f64_u(ce) == 0 {
		goto x
	}
w:
	Fn10117(m)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn9116(m, b+704, b+216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
x:
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bF
	B = 0
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG == 7 {
		goto y
	}
	j = B
z:
	if j == 0 {
		k = B
		goto A
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aq
A:
	if k == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[21])))
	if int32(uint32(r)>>16) != k {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	C = d + ar
	D = r & 65535
	E = D << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(C+D+E&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bH
	cg = *(*float64)(unsafe.Add(a, uint32(C+E+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = cg
B:
	L = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bL
	Fn10157(m, b+704, b+184, 111736, 5931312)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	Fn10157(m, b+752, b+168, 3152, 5931384)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bS
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bZ
	Fn9933(m, b+720, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b1
	Fn10157(m, b+704, b+72, 139696, 5931456)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	ax = Fn10129(m, b+56, 872440, 7)
	a = m.M
	if ax == 0 {
		goto C
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	Fn10157(m, b+784, b+40, 3152, 5931528)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if az == 0 {
		goto D
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	Fn9166(m, b+704, b+24, 3152, b+8, 5931600, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
C:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 2880
	return
a:
	return
h:
	g = base.I32_trunc_sat_f64_u(ca)
	goto i
d:
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aH
	Fn9162(m, b+704, b+616, 871928, 5930952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
b:
	s = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto e
l:
	if base.F64_ge(f, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
E:
	aS = Fn9997(m, f)
	a = m.M
	s = aS
	goto e
m:
	K = 9221120237041090560
	goto n
p:
	p = base.I32_trunc_sat_f64_u(cc)
	goto q
t:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	i = ai
	goto u
f:
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	Fn9162(m, b+704, b+360, 871960, 5931096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto v
y:
	j = base.I32_trunc_sat_f64_u(cf)
	goto z
g:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn9162(m, b+704, b+200, 872568, 5931240)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto B
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, Z, aa, e, c, l, n, ab, ac, ad, ae, af, o, ag, ah int32
	var ai, aj, p, ak, al, am, an, q, ao, ap, aq, ar, as, at, au, av int32
	var aw, r, ax, ay, s, az, aA, aB, aC int32
	var d, t, aD, g, u, aE, aF, aG, aH, aI, v, aJ, aK, w, aL, aM int64
	var aN, x, aO, y, z, h, aP, aQ, aR, aS, A, aT, aU, B, aV, C int64
	var D, i, aW, aX, aY, aZ, E, a0, a1, F, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, G, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, H, I, k, br, bs, J, f, K, L, bt, bu, bv int64
	var bw, N, bx, by, bz, O, bA, j, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO int64
	var bP, P, bQ, Q, R, bR, bS, S, T, bT, U, V, bU, W, X, bV float64
	var bW float64
	Y = m.G0
	b = Y - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+1136)) < 131073 {
		goto e
	}
	Fn8678(m, b+1136)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l)
	n = e + l
	t = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	bP = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aD
	Fn10157(m, b+1072, b+672, 489488, 4374888)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	P = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = bQ
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = u
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aI
	Fn9876(m, b+1120, b+656, b+640, b+624, b+608)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(v+-1) {
		goto k
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto b
	}
l:
	bR = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bR
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = w
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	Fn9878(m, b+1024, b+576, b+560)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	o = e + af
	bS = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bS
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = x
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aO
	Fn10157(m, b+928, b+544, 489544, 4374960)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = y
	aR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aS
	Fn9876(m, b+912, b+528, b+512, b+496, b+480)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(A+-1) {
		goto m
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+912))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto f
	}
g:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	p = e + aj
	bT = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bT
	B = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	Fn10157(m, b+928, b+448, 489544, 4375032)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = D
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = C
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aZ
	Fn9876(m, b+880, b+432, b+416, b+400, b+384)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if 1 < uint64(E+-1) {
		goto n
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+880))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto h
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	q = e + an
	bU = *(*float64)(unsafe.Add(a, uint32(q)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bU
	F = int64(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	Fn10157(m, b+928, b+352, 468040, 4375104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	Fn9896(m, b+1056, b+336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	Fn9870(m, b+848, b+320, b+304, b+288)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if 1 < uint64(G+-1) {
		goto o
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+848))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto c
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	r = e + aw
	bV = *(*float64)(unsafe.Add(a, uint32(r)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = bV
	N = int64(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	Fn10157(m, b+928, b+256, 250352, 4375176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	s = e + ay
	bW = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = bW
	O = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	Fn10157(m, b+992, b+240, 489584, 4375248)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	bB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	Fn9870(m, b+976, b+224, b+208, b+192)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bG
	Fn9896(m, b+960, b+176)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	Fn9876(m, l0, b+160, b+144, b+128, b+112)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = b + 3184
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
k:
	if v == 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aK
	ad = Fn10003(m, b+592)
	a = m.M
	if ad != 0 {
		goto l
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
m:
	if A == 0 {
		goto g
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aU
	ai = Fn10003(m, b+464)
	a = m.M
	if ai == 0 {
		goto g
	}
	goto f
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
n:
	if E == 0 {
		goto i
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	am = Fn10003(m, b+368)
	a = m.M
	if am == 0 {
		goto i
	}
	goto h
c:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bf&4294967167 != 67 {
		goto q
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bh
r:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bm&4294967167 != 67 {
		goto s
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bo
j:
	H = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = I
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = 4692357873752080384
	br = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4692358560946847744
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = 4692358698385801216
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = k
	Fn10143(m, b+992, 5, b+768)
	a = m.M
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = J
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = f
	K = 7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	L = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	bt = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bu
	Fn9118(m, b+752, b+64, b+48, b+32, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	Fn10015(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if G == 0 {
		goto c
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = be
	ar = Fn10003(m, b+272)
	a = m.M
	if ar != 0 {
		goto p
	}
	goto c
q:
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	Fn9072(m, b+928, b+96)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto r
s:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	Fn9072(m, b+928, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn3514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, i, c, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, k, l, ao, ap, aq int32
	var ar, as, at, au, n, e, av, o, aw, ax int32
	var d, p, q, r, ay, az, aA, aB, aC, aD, aE, s, aF, aG, t, aH int64
	var aI, u, f, aJ, aK, aL, aM, aN, aO, aP, v, aQ, aR, w, aS, aT int64
	var aU, aV, aW, aX, x, aY, aZ, a0, a1, y, g, a2, a3, a4, a5, a6 int64
	var a7, a8, z, A, a9, ba, bb, B, C, bc, bd, be, D, E, bf, F int64
	var j, bg, bh, bi, bj, bk, bl, bm, G, bn, bo, H, bp, I, J, bq int64
	var br, bs, K, bt, bu, bv int64
	var h, bw, L, N, bx, by, bz, bA, O, P, bB, bC, bD, bE, bF, bG float64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR float64
	Q = m.G0
	b = Q - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+976)) < 131073 {
		goto c
	}
	Fn8678(m, b+976)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	bw = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p
	q = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
	ay = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	Fn9900(m, b+960, b+560, b+544)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	Fn10157(m, b+944, b+528, 106520, 4561944)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	Fn9881(m, b+720, b+512, b+496)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(s+-1) {
		goto j
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+720))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto d
	}
e:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	Fn10157(m, b+928, b+352, 106456, 4562088)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aX
	Fn9881(m, b+672, b+336, b+320)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if 1 < uint64(x+-1) {
		goto k
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+672))
	P = float64(0)
	if base.F64_gt(O, P)|base.F64_lt(O, P) == 1 {
		goto f
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 37
	bF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bF
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = C
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	bc = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	Fn3494(m, b+816, am, b+160, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bG
	D = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto b
	}
h:
	Fn10056(m, l1)
	a = m.M
b:
	E = 37
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = E
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(k)
	l = i + k
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bf
	bH = *(*float64)(unsafe.Add(a, uint32(l)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = bH
	Fn9120(m, b+880, 2)
	a = m.M
	bI = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bI
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = F
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j
	bg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	bi = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	bk = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	Fn9876(m, b+624, b+128, b+112, b+96, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bm
	bJ = *(*float64)(unsafe.Add(a, uint32(c)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = bJ
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	bn = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	Fn10157(m, b+624, b+64, 111736, 4562160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bL = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bL
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H
	bM = *(*float64)(unsafe.Add(a, uint32(c)+88))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	bp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	Fn10157(m, b+624, b+48, 111736, 4562232)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = I
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = J
	bN = *(*float64)(unsafe.Add(a, uint32(b)+624))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	Fn3492(m, b+624, as, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+624))
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	bP = *(*float64)(unsafe.Add(a, uint32(c)+24))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	n = 7
	Fn9120(m, l0, n)
	a = m.M
	bQ = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = i + base.I32_trunc_sat_f64_u(bQ)
	av = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693387085355155456
	bR = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = bR
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = bK
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = bM
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = bN
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = bO
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = bP
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(n)
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if o != 0 {
		goto l
	}
	aw = Fn10115(m, 598392)
	a = m.M
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(aw)
	bt = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9394(m, b+624, b+16, 2352624, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	m.G0 = b + 3024
	return
a:
	return
d:
	t = 37
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = h
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aI
	by = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = by
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = Fn10113(m, X+7495, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(Y)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = u
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aP
	Fn5004(m, b+912, b+464, Z, b+448, b+432, b+416, b+400, b+384)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if v == 0 {
		goto i
	}
	if v != 7 {
		goto n
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(bz) == 0 {
		goto i
	}
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aR
	Fn10157(m, b+816, b+368, 3152, 4562016)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+816))
	w = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bA
	if 2 < uint32(base.I32_wrap_i64(w)) {
		goto h
	}
	goto b
j:
	if s == 0 {
		goto e
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aG
	W = Fn10003(m, b+480)
	a = m.M
	if W == 0 {
		goto e
	}
	goto d
i:
	Fn10017(m, 42, 96968)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a0
	bB = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bB
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	bC = *(*float64)(unsafe.Add(a, uint32(c)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a1
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = Fn10113(m, ag+7499, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(ah)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = y
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = g
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a8
	Fn5453(m, b+800, b+288, ai, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = h
	z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = z
	bD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = A
	bb = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bb
	Fn6919(m, b+816, ak, b+192, b+176)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = bE
	B = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) <= 2 {
		goto b
	}
	goto h
k:
	if x == 0 {
		goto g
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	af = Fn10003(m, b+304)
	a = m.M
	if af == 0 {
		goto g
	}
	goto f
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto m
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, s, am, j int32
	var an, ao, ap, aq, t, f, u, o, ar, as, at, v, au, av, aw, ax int32
	var p, ay, w, k, az, aA, aB, x, l, y, z, q, aC, aD, i, A int32
	var B, aE, aF, aG, C, D, E, F, G, aH, H, I, aI, aJ int32
	var d, aK, aL, aM, aN, aO, aP, aQ, aR, J, K, L, aS, aT, N, O int64
	var P, Q, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, R, n int64
	var a6, a7, a8, a9, ba, bb, bc, bd, S, be, bf, bg, bh, bi, bj, T int64
	var g, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, U, V, bu, W, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4 int64
	var b5, b6, b7, X, Y, b8, b9, ca, c, cb, cc, cd, ce, h, cf, cg float64
	var Z, r, aa float64
	ab = m.G0
	b = ab - 2768
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ac-(b+704)) < 131073 {
		goto g
	}
	Fn8678(m, b+704)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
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
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	aK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
	ae = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if ae != 0 {
		goto r
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto s
	}
r:
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af != 7 {
		goto h
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(b6) != 0 {
		goto h
	}
s:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ag == 0 {
		goto t
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn10004(m, l0, b+16, b)
	a = m.M
c:
	m.G0 = b + 2768
	return
a:
	return
h:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(b7))))
	if uint32(ah) < 2 {
		goto u
	}
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = J
	K = 4680796921302876160
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	Fn8778(m, b+560, b+512)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(L+-1) {
		goto v
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+560))
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto i
	}
j:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a1
	Fn9881(m, b+2752, b+416, b+400)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
w:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(l4))) = a5
u:
	s = e + l1
	R = int64(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	b8 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b8
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	Fn9870(m, b+608, b+384, b+368, b+352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if uint32(j&-5) < 3 {
		goto d
	}
	if j&-129 == 67 {
		goto d
	}
	if j != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	an = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(b9))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(an)
y:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	S = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = S
	ca = *(*float64)(unsafe.Add(a, uint32(b)+592))
	c = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	if S != 1 {
		goto A
	}
	if base.F64_lt(c, ca) != 0 {
		goto k
	}
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aJ == 0 {
		goto B
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b2
	Fn10004(m, l0, b+288, b+272)
	a = m.M
	goto c
t:
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto c
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = N
	Fn10157(m, b+640, b+480, 96720, 4499160)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Q
	aU = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aX
	Fn9870(m, b+672, b+464, b+448, b+432)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	if L == 0 {
		goto j
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	ai = Fn10003(m, b+496)
	a = m.M
	if ai == 0 {
		goto j
	}
	goto i
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ba
	Fn9872(m, b+2752, b+336)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bc
	goto y
k:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bj
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = c
	if j != 72 {
		goto C
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_u(c)
D:
	if 2147483646 < uint32(f) {
		goto m
	}
	if base.F64_ne(c, base.F64_convert_i32_u(f)) != 0 {
		goto m
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = base.I32_trunc_sat_f64_u(cb)
	o = e + u
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ar) <= uint32(f) {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(as) <= uint32(f) {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+at+f<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = V
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bu
	if base.I32_wrap_i64(V) != 0 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(u)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	bv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bv
	Fn9424(m, b+576, b+192, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
F:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
n:
	by = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bz
	Fn9419(m, b+2752, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	p = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if p == 72 {
		goto G
	}
	if p == 81 {
		goto H
	}
	if p != 0 {
		goto I
	}
	Fn10017(m, 42, 96824)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	ap = Fn10149(m, b+320, b+304)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		goto d
	}
	goto k
e:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = U
	goto f
C:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn9878(m, b+2752, b+256, b+240)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	goto n
l:
	if base.F64_gt(c, float64(0)) != 0 {
		goto J
	}
	t = 0
K:
	f = t
	goto D
J:
	t = -1
	goto K
m:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	Fn9878(m, b+624, b+224, b+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto n
E:
	if g&4398046511104 != 0 {
		v = b + 2752
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
b:
	c = base.F64_add(c, float64(1))
	goto z
I:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	Fn9292(m, b+2752, b+64, b+48, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
H:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if bK != 1 {
		goto L
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = cd
M:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto o
	}
	l = base.I32_trunc_sat_f64_u(c)
N:
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto b
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+672))
	y = e + base.I32_trunc_sat_f64_u(cf)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != -1 {
		G = z
		goto O
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	q = b + 144
	aC = 0
	aD = m.G0
	i = aD - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = *(*float64)(unsafe.Add(a, uint32(q)))
	B = A + base.I32_trunc_sat_f64_u(cg)
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aE-aF+A)))
	if aG&2147483647 == 2147483646 {
		F = aC
		goto P
	}
	bR = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bS
	C = Fn9061(m, i)
	a = m.M
	D = 0
	if D < C {
		goto Q
	}
	E = D
R:
	F = E
P:
	m.G0 = i + 16
	G = F
O:
	if uint32(G) <= uint32(l) {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
T:
	*(*uint8)(unsafe.Add(a, uint32(e+aH+l)+4)) = uint8(I)
	goto b
G:
	cc = *(*float64)(unsafe.Add(a, uint32(b)+672))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto p
	}
	k = base.I32_trunc_sat_f64_u(c)
U:
	if 2147483646 < uint32(k) {
		goto q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto q
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	Fn10112(m, base.I32_trunc_sat_f64_u(cc), k, b+80)
	a = m.M
	goto b
p:
	if base.F64_gt(c, float64(0)) != 0 {
		goto V
	}
	w = 0
W:
	k = w
	goto U
V:
	w = -1
	goto W
q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	Fn9292(m, b+2752, b+128, b+112, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
L:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if aA != 1 {
		goto X
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bM
Y:
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	h = ce
	goto M
X:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	Fn9062(m, b+2752, b+160)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto Y
o:
	if base.F64_gt(c, float64(0)) != 0 {
		goto Z
	}
	x = 0
aa:
	l = x
	goto N
Z:
	x = -1
	goto aa
Q:
	E = C
	goto R
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		H = 0
		goto ab
	}
	Z = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), Z)), h)
	if base.F64_lt(r, float64(0)) != 0 {
		goto ac
	}
	aa = r
ad:
	H = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
ab:
	I = H
	goto T
ac:
	aa = base.F64_add(r, Z)
	goto ad
B:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto c
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ar, b, as, at, s, d, au, E, av, F, aw, ax, e, ay, az, aA int32
	var aB, aC, aD, aE, aF int32
	var g, G, H, t, aG, aH, I, u, aI, o, J, aJ, aK, aL, aM, aN int64
	var K, aO, L, aP, aQ, p, N, O, P, Q, aR, v, h, R, S, T int64
	var aS, w, U, V, W, aT, x, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var q, X, Y, Z, aa, a3, y, ab, ac, ad, a4, z, ae, af, ag, a5 int64
	var A, a6, a7, a8, a9, ba, bb, bc, bd, be, r, ah, ai, aj, ak, bf int64
	var B, al, am, an, bg, C, ao, ap, aq, bh, D, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var bu, i, bv, bw, f, bx, by, bz, j, c, bA, k, l, bB, n float64
	ar = m.G0
	b = ar - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		t = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	t = H
u:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	bu = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = s + base.I32_trunc_sat_f64_u(bv)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aI)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	E = base.I32_wrap_i64(I)
	if E != 0 {
		goto v
	}
	o = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682106439651557376
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bw
	if E != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	av = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(av)
	F = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	if F != 0 {
		goto z
	}
	aw = Fn10115(m, 189408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn9394(m, b+496, b+264, 2176224, b+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
A:
	e = s + l1
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	Fn10157(m, b+496, b+232, 107248, 2808240)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = by
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn10157(m, b+496, b+216, 142488, 2808312)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	O = N + -1
	if 3 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	P = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(P) {
		goto C
	}
	Q = P
D:
	v = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	R = h + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto F
	}
	T = S
G:
	w = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674212200
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	U = u + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	V = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(V) {
		goto I
	}
	W = V
J:
	x = W
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+496, b+152, 142504, 2808384)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Y = X + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto L
	}
	aa = Z
M:
	y = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	ab = h + -1
	if 3 < uint64(ab) {
		goto f
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto O
	}
	ad = ac
P:
	z = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674212184
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = t + -1
	if 3 < uint64(ae) {
		goto g
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	af = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(af) {
		goto R
	}
	ag = af
S:
	A = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10157(m, b+496, b+88, 142520, 2808456)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto h
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aj = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aj) {
		goto U
	}
	ak = aj
V:
	B = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	al = h + -1
	if 3 < uint64(al) {
		goto i
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto X
	}
	an = am
Y:
	C = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674212168
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ao = o + -1
	if 3 < uint64(ao) {
		goto j
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ap = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ap) {
		goto aa
	}
	aq = ap
ab:
	D = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto ac
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	o = I
	goto w
x:
	f = bu
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto A
b:
	v = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aR = Fn9997(m, j)
	a = m.M
	v = aR
	goto l
C:
	Q = 9221120237041090560
	goto D
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aS = Fn9997(m, c)
	a = m.M
	w = aS
	goto m
F:
	T = 9221120237041090560
	goto G
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aT = Fn9997(m, i)
	a = m.M
	x = aT
	goto n
I:
	W = 9221120237041090560
	goto J
e:
	y = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a3 = Fn9997(m, k)
	a = m.M
	y = a3
	goto o
L:
	aa = 9221120237041090560
	goto M
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a4 = Fn9997(m, c)
	a = m.M
	z = a4
	goto p
O:
	ad = 9221120237041090560
	goto P
g:
	A = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a5 = Fn9997(m, l)
	a = m.M
	A = a5
	goto q
R:
	ag = 9221120237041090560
	goto S
h:
	B = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	bf = Fn9997(m, n)
	a = m.M
	B = bf
	goto r
U:
	ak = 9221120237041090560
	goto V
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bg = Fn9997(m, c)
	a = m.M
	C = bg
	goto s
X:
	an = 9221120237041090560
	goto Y
j:
	D = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bh = Fn9997(m, f)
	a = m.M
	D = bh
	goto t
aa:
	aq = 9221120237041090560
	goto ab
ac:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto ad
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, R, q, S, T, U, r, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, o, e, s, f, aj, t, ak, al int32
	var am, an, ao, g, i, ap, d, u, aq, ar, as, at, au, av, aw, ax int32
	var ay int32
	var c, az, aA, j, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, k int64
	var aM, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, w, x, a7, a8, a9, ba, bb, l, bc, bd int64
	var be, bf, bg, bh, bi, bj, y, bk, bl, z, bm, bn, bo, bp, bq, A int64
	var br, bs, bt, bu, bv, bw, bx, n, by, bz, bA, bB, bC, bD, bE, bF int64
	var B, bG, bH, bI, bJ, C, bK, bL, bM, bN, bO, bP, bQ, bR, D, E int64
	var F, bS, p, G, H, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, I, J, b4, b5, b6, K, b7, b8, b9, ca, h, cb, L float64
	var N float64
	O = m.G0
	b = O - 3024
	m.G0 = b
	if 33030144 <= uint32(b+976) {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+976)) < 131073 {
		goto d
	}
	Fn8678(m, b+976)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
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
	az = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aA
	Fn8719(m, b+784, b+664)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.F64_eq(b1, float64(0)) != 0 {
		goto m
	}
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aB
	if j == 0 {
		goto e
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	q = base.I32_trunc_sat_f64_u(b2)
	if j != 7 {
		goto n
	}
	if q == 0 {
		goto e
	}
n:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = Fn10113(m, T+7121, S)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(U)
	r = base.I32_wrap_i64(j)
	if r == 81 {
		goto o
	}
	if r != 72 {
		goto p
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)+12))
	if X == V {
		goto q
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aF
	Fn10157(m, b+896, b+504, 97256, 5487000)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aI
	Fn9870(m, b+784, b+488, b+472, b+456)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
r:
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b3
f:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	Fn9140(m, b+784, b+328)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+792))
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	y = bj
	K = b6
s:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2128)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bk
	b7 = *(*float64)(unsafe.Add(a, uint32(e)+2120))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = b7
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	b8 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bl
	s = 2
	Fn9120(m, b+912, s)
	a = m.M
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	f = o + base.I32_trunc_sat_f64_u(b9)
	aj = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4683224642977005568
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	if t != 0 {
		goto t
	}
	ak = Fn10115(m, 722680)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(ak)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	bm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bo
	Fn9394(m, b+784, b+312, 2477544, b+296)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
u:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bq
	A = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
	ca = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = A
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn10157(m, b+864, b+280, 721384, 5487144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bx
	Fn9870(m, b+848, b+264, b+248, b+232)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	by = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bD
	Fn9876(m, b+784, b+216, b+200, b+184, b+168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	B = *(*int64)(unsafe.Add(a, uint32(b)+792))
	h = *(*float64)(unsafe.Add(a, uint32(b)+784))
	g = b + 688
	i = b + 152
	ap = m.G0
	d = ap - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if u == 6 {
		goto v
	}
	if u != 33 {
		goto w
	}
	bG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bH
	Fn8721(m, d+32, d+16)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	Fn8779(m, g, d)
	a = m.M
g:
	m.G0 = d + 48
	C = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(C+-1) {
		goto x
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+688))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = b5
	goto f
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	bc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = l
	Fn9106(m, b+784, b+552, b+536, b+520)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
e:
	Fn10017(m, 42, 97192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	b4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	y = bb
	K = b4
	goto s
p:
	a5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a6
	Fn10157(m, b+880, b+392, 97256, 6291240)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = x
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a7
	Fn9870(m, b+928, b+376, b+360, b+344)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
o:
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aS
	Fn8778(m, b+752, b+648)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(v+-1) {
		goto y
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+752))
	J = float64(0)
	if base.F64_gt(I, J)|base.F64_lt(I, J) == 1 {
		goto k
	}
	goto b
q:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	aM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	Fn8733(m, b+784, b+440, b+424, b+408)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto r
k:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aY
	Fn10157(m, b+896, b+616, 97256, 5487072)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a1
	Fn9870(m, b+784, b+600, b+584, b+568)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto j
y:
	if v == 0 {
		goto b
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aU
	ab = Fn10003(m, b+632)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto k
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(t)
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = *(*float64)(unsafe.Add(a, uint32(i)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(cb))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(as)>>4) & 1)
	goto g
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto g
h:
	Fn9120(m, b+832, 4)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn10157(m, b+816, b+120, 376, 5487216)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bR
	Fn9306(m, b+784, b+104, b+88)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = B + -1
	if 3 < uint64(D) {
		goto c
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto z
	}
	E = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(E) {
		goto A
	}
	F = E
B:
	p = F
l:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn9895(m, b+800, b+72, b+56, b+40, 1, b+680)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bY
	Fn10004(m, l0, b+24, b+8)
	a = m.M
D:
	m.G0 = b + 3024
	return
x:
	if C == 0 {
		goto i
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bL
	at = Fn10003(m, b+136)
	a = m.M
	if at == 0 {
		goto i
	}
	goto h
c:
	p = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto l
z:
	if base.F64_ge(h, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
E:
	bS = Fn9997(m, h)
	a = m.M
	p = bS
	goto l
A:
	F = 9221120237041090560
	goto B
C:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
	goto D
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, b, aq, ar, as, A, c, e, at, f, r, au, B, C, D, av int32
	var aw, E, g, ax, h, s, ay, F, G, H, az, aA, I, i, aB, j int32
	var t, aC, J, K, L, aD, aE, N, k, aF, l, u, aG, O, P, Q int32
	var aH, aI, R, n, aJ, o, v, aK, S, T, U, aL, aM, aN, w, aO int32
	var aP, aQ, V, p, aR, q, x, aS, W, X, Y, aT, aU, aV, aW, aX int32
	var d, aY, aZ, a0, a1, a2, a3, Z, aa, a4, a5, a6, a7, a8, a9, ab int64
	var ba, ac, ad, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, y, z, bl int64
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ae, af, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ag, bN, bO int64
	var ah, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, b5, ai, b6, b7, b8, b9, aj, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, ak, al, cp, cq, am, an float64
	var ao float64
	ap = m.G0
	b = ap - 2688
	m.G0 = b
	if 33030144 <= uint32(b+640) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aq-(b+640)) < 131073 {
		goto c
	}
	Fn8678(m, b+640)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	d = 0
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
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aZ
	Fn9907(m, b+512, b+480)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	cf = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 == 7 {
		goto k
	}
	e = A
l:
	if e == 0 {
		f = A
		goto m
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = at
m:
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(r)>>16) != f {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	B = c + au
	C = r & 65535
	D = C << 3
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	cg = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cg
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	Fn10157(m, b+592, b+448, 124552, 3427872)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a5
	E = 0
	ch = *(*float64)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6 == 7 {
		goto o
	}
	g = E
p:
	if g == 0 {
		h = E
		goto q
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = ax
q:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(s)>>16) != h {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	F = c + ay
	G = s & 65535
	H = G << 3
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a7
	ci = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ci
r:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ab
	ba = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ba
	if base.I32_wrap_i64(ab) == 0 {
		goto s
	}
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	ad = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	bb = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ad
	Fn9166(m, b+512, b+416, 124552, b+400, 3428016, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bg
	I = 0
	cj = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bh == 7 {
		goto t
	}
	i = I
u:
	if i == 0 {
		j = I
		goto v
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = aB
v:
	if j == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[29])))
	if int32(uint32(t)>>16) != j {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	J = c + aC
	K = t & 65535
	L = K << 3
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bi
	ck = *(*float64)(unsafe.Add(a, uint32(J+L+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = ck
w:
	y = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = z
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	Fn9933(m, b+512, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = 0
	cl = *(*float64)(unsafe.Add(a, uint32(l1)))
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bt == 7 {
		goto x
	}
	k = N
y:
	if k == 0 {
		l = N
		goto z
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = aF
z:
	if l == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[30])))
	if int32(uint32(u)>>16) != l {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	O = c + aG
	P = u & 65535
	Q = P << 3
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	cm = *(*float64)(unsafe.Add(a, uint32(O+Q+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cm
A:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	Fn9870(m, b+512, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bE
	R = 0
	cn = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bF == 7 {
		goto B
	}
	n = R
C:
	if n == 0 {
		o = R
		goto D
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = aJ
D:
	if o == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[31])))
	if int32(uint32(v)>>16) != o {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	S = c + aK
	T = v & 65535
	U = T << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(S+T+U&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	co = *(*float64)(unsafe.Add(a, uint32(S+U+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = co
E:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn10157(m, b+560, b+208, 145296, 3428304)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ag+-1) {
		goto F
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+560))
	al = float64(0)
	w = base.F64_gt(ak, al) | base.F64_lt(ak, al)
i:
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ah
	bP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_s(w)
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ah
	bU = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bR
	Fn9876(m, b+528, b+176, b+160, b+144, b+128)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if aP == 0 {
		goto G
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bZ
	Fn9166(m, b+512, b+112, 127048, b+96, 3428376, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	V = 0
	cp = *(*float64)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b0 == 7 {
		goto H
	}
	p = V
I:
	if p == 0 {
		q = V
		goto J
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = aR
J:
	if q == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[32])))
	if int32(uint32(x)>>16) != q {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	W = c + aS
	X = x & 65535
	Y = X << 3
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b1
	cq = *(*float64)(unsafe.Add(a, uint32(W+Y+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cq
K:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b5
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(ai+-1) {
		goto L
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = float64(0)
	if base.F64_gt(am, an)|base.F64_lt(am, an) != 1 {
		goto b
	}
M:
	ao = float64(98992)
N:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ao
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		m.G0 = b + 2688
		return
	}
a:
	return
k:
	e = base.I32_trunc_sat_f64_u(cf)
	goto l
d:
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a3
	Fn9162(m, b+512, b+464, 245536, 3427800)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto n
o:
	g = base.I32_trunc_sat_f64_u(ch)
	goto p
e:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	Fn9162(m, b+512, b+432, 245536, 3427944)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto r
G:
	Fn10017(m, 42, 96824)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	i = base.I32_trunc_sat_f64_u(cj)
	goto u
f:
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	Fn9162(m, b+512, b+384, 280192, 3428088)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto w
x:
	k = base.I32_trunc_sat_f64_u(cl)
	goto y
g:
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bw
	Fn9162(m, b+512, b+288, 280512, 3428160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto A
B:
	n = base.I32_trunc_sat_f64_u(cn)
	goto C
h:
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bI
	Fn9162(m, b+512, b+224, 295096, 3428232)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto E
F:
	if base.B2i32(ag == 0) != 0 {
		w = 0
		goto i
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bO
	aN = Fn10003(m, b+192)
	a = m.M
	w = aN
	goto i
H:
	p = base.I32_trunc_sat_f64_u(cp)
	goto I
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b3
	Fn9162(m, b+512, b+80, 245008, 3428448)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto K
b:
	ao = float64(98968)
	goto N
L:
	if ai == 0 {
		goto b
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	aU = Fn10003(m, b+64)
	a = m.M
	if aU != 0 {
		goto M
	}
	goto b
	goto b
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ar, b, as, at, s, d, au, E, av, F, aw, ax, e, ay, az, aA int32
	var aB, aC, aD, aE, aF int32
	var g, G, H, t, aG, aH, I, u, aI, o, J, aJ, aK, aL, aM, aN int64
	var K, aO, L, aP, aQ, p, N, O, P, Q, aR, v, h, R, S, T int64
	var aS, w, U, V, W, aT, x, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var q, X, Y, Z, aa, a3, y, ab, ac, ad, a4, z, ae, af, ag, a5 int64
	var A, a6, a7, a8, a9, ba, bb, bc, bd, be, r, ah, ai, aj, ak, bf int64
	var B, al, am, an, bg, C, ao, ap, aq, bh, D, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt int64
	var bu, i, bv, bw, f, bx, by, bz, j, c, bA, k, l, bB, n float64
	ar = m.G0
	b = ar - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.I32_wrap_i64(G) != 0 {
		t = G
		goto u
	}
	H = 7
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	t = H
u:
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	bu = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	I = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	d = s + base.I32_trunc_sat_f64_u(bv)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aI)
	au = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(u)
	E = base.I32_wrap_i64(I)
	if E != 0 {
		goto v
	}
	o = 7
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4682218589837590528
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = bw
	if E != 0 {
		goto x
	}
	f = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = f
	av = 4
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(av)
	F = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if F != 0 {
		goto z
	}
	aw = Fn10115(m, 191224)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aw)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = J
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn9394(m, b+496, b+264, 2177664, b+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
A:
	e = s + l1
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	Fn10157(m, b+496, b+232, 108880, 2815296)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = by
	L = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = L
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	Fn10157(m, b+496, b+216, 141216, 2815368)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	j = *(*float64)(unsafe.Add(a, uint32(b)+496))
	N = *(*int64)(unsafe.Add(a, uint32(b)+504))
	O = N + -1
	if 3 < uint64(O) {
		goto b
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto B
	}
	P = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(P) {
		goto C
	}
	Q = P
D:
	v = Q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	c = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	R = h + -1
	if 3 < uint64(R) {
		goto c
	}
	switch base.I32_wrap_i64(R) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto E
	}
	S = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(S) {
		goto F
	}
	T = S
G:
	w = T
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	U = u + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	V = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(V) {
		goto I
	}
	W = V
J:
	x = W
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+496, b+152, 175952, 2815440)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	X = *(*int64)(unsafe.Add(a, uint32(b)+504))
	Y = X + -1
	if 3 < uint64(Y) {
		goto e
	}
	switch base.I32_wrap_i64(Y) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto K
	}
	Z = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(Z) {
		goto L
	}
	aa = Z
M:
	y = aa
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	ab = h + -1
	if 3 < uint64(ab) {
		goto f
	}
	switch base.I32_wrap_i64(ab) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto N
	}
	ac = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(ac) {
		goto O
	}
	ad = ac
P:
	z = ad
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674178736
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	l = *(*float64)(unsafe.Add(a, uint32(l5)))
	ae = t + -1
	if 3 < uint64(ae) {
		goto g
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto Q
	}
	af = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(af) {
		goto R
	}
	ag = af
S:
	A = ag
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10157(m, b+496, b+88, 127936, 2815512)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	n = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto h
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aj = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(aj) {
		goto U
	}
	ak = aj
V:
	B = ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	al = h + -1
	if 3 < uint64(al) {
		goto i
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto W
	}
	am = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(am) {
		goto X
	}
	an = am
Y:
	C = an
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674226752
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	ao = o + -1
	if 3 < uint64(ao) {
		goto j
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Z
	}
	ap = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ap) {
		goto aa
	}
	aq = ap
ab:
	D = aq
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto ac
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ad:
	m.G0 = b + 2640
	return
a:
	return
v:
	o = I
	goto w
x:
	f = bu
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(F)
	goto A
b:
	v = N<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto l
B:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto b
	}
ae:
	aR = Fn9997(m, j)
	a = m.M
	v = aR
	goto l
C:
	Q = 9221120237041090560
	goto D
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto m
E:
	if base.F64_ge(c, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto c
	}
af:
	aS = Fn9997(m, c)
	a = m.M
	w = aS
	goto m
F:
	T = 9221120237041090560
	goto G
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
H:
	if base.F64_ge(i, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	aT = Fn9997(m, i)
	a = m.M
	x = aT
	goto n
I:
	W = 9221120237041090560
	goto J
e:
	y = X<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto o
K:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto e
	}
ah:
	a3 = Fn9997(m, k)
	a = m.M
	y = a3
	goto o
L:
	aa = 9221120237041090560
	goto M
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto p
N:
	if base.F64_ge(c, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	a4 = Fn9997(m, c)
	a = m.M
	z = a4
	goto p
O:
	ad = 9221120237041090560
	goto P
g:
	A = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
Q:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto g
	}
aj:
	a5 = Fn9997(m, l)
	a = m.M
	A = a5
	goto q
R:
	ag = 9221120237041090560
	goto S
h:
	B = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
T:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	bf = Fn9997(m, n)
	a = m.M
	B = bf
	goto r
U:
	ak = 9221120237041090560
	goto V
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto s
W:
	if base.F64_ge(c, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto i
	}
al:
	bg = Fn9997(m, c)
	a = m.M
	C = bg
	goto s
X:
	an = 9221120237041090560
	goto Y
j:
	D = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Z:
	if base.F64_ge(f, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
am:
	bh = Fn9997(m, f)
	a = m.M
	D = bh
	goto t
aa:
	aq = 9221120237041090560
	goto ab
ac:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto ad
}
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aj, b, ak, al, y, d, i, am, j, p, an, z, A, B, ao, ap int32
	var aq, ar, as, at, au, av, k, l, C, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, D, n, aH, o, q, aI, E, F, G, aJ, aK int32
	var c, aL, aM, aN, aO, aP, aQ, H, I, J, K, L, N, O, aR, r int64
	var P, Q, R, S, aS, s, T, U, V, W, aT, t, X, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, Y int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, Z int64
	var aa, br, bs, u, bt, bu, bv, bw, bx, ab, ac, by, bz, v, bA, bB int64
	var bC, ad, bD, bE, bF, bG, bH, bI, bJ, w, x, bK, bL, bM, bN, bO int64
	var bP, ae int64
	var bQ, bR, e, f, g, bS, af, ag, ah, ai, h, bT, bU float64
	aj = m.G0
	b = aj - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+688)) < 131073 {
		goto h
	}
	Fn8678(m, b+688)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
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
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aN == 7 {
		goto o
	}
	i = y
p:
	if i == 0 {
		j = y
		goto q
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = am
q:
	if j == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[34])))
	if int32(uint32(p)>>16) != j {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	z = d + an
	A = p & 65535
	B = A << 3
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(z+A+B&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aO
	bR = *(*float64)(unsafe.Add(a, uint32(z+B+p&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bR
r:
	H = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = J
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	N = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(N) {
		goto t
	}
	O = N
u:
	r = O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = r
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Q = P + -1
	if 3 < uint64(Q) {
		goto d
	}
	switch base.I32_wrap_i64(Q) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto v
	}
	R = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(R) {
		goto w
	}
	S = R
x:
	s = S
k:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s
	g = *(*float64)(unsafe.Add(a, uint32(l5)))
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto e
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto y
	}
	V = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(V) {
		goto z
	}
	W = V
A:
	t = W
l:
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = -536561674256112
	X = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	aU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aW
	Fn9895(m, b+672, b+440, b+424, b+408, 7, b+488)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a1
	Fn10157(m, b+656, b+392, 127048, 3443784)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ar != 72 {
		goto B
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+656))
	as = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(bS))+12))
	if as == 0 {
		goto C
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
	Fn10157(m, b+608, b+312, 111680, 3443856)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a9
	Fn9870(m, b+624, b+296, b+280, b+264)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
D:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bg
E:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	Fn10157(m, b+560, b+200, 139696, 3443928)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aA = Fn10129(m, b+184, 3120, 3)
	a = m.M
	if aA == 0 {
		goto F
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	Fn10157(m, b+560, b+168, 124360, 3444000)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = u
	bt = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	if 1 < uint64(u+-1) {
		goto G
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) != 1 {
		goto f
	}
H:
	h = float64(6)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = h
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ad
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bF
	D = 0
	bT = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bG == 7 {
		goto I
	}
	n = D
J:
	if n == 0 {
		o = D
		goto K
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d+n)+6)))
	o = aH
K:
	if o == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+o<<2&28)+uint32(_consts[35])))
	if int32(uint32(q)>>16) != o {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+n)+12))
	E = d + aI
	F = q & 65535
	G = F << 3
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bH
	bU = *(*float64)(unsafe.Add(a, uint32(E+G+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bU
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	Fn9876(m, b+560, b+56, b+40, b+24, b+8)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		ae = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
		m.G0 = b + 2736
		return
	}
a:
	return
o:
	i = base.I32_trunc_sat_f64_u(bQ)
	goto p
i:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aQ
	Fn9162(m, b+560, b+456, 244944, 3443712)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
c:
	r = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto j
s:
	if base.F64_ge(e, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
L:
	aR = Fn9997(m, e)
	a = m.M
	r = aR
	goto j
t:
	O = 9221120237041090560
	goto u
d:
	s = P<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto k
v:
	if base.F64_ge(f, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
M:
	aS = Fn9997(m, f)
	a = m.M
	s = aS
	goto k
w:
	S = 9221120237041090560
	goto x
e:
	t = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
y:
	if base.F64_ge(g, float64(0)) == 0 {
		goto N
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto e
	}
N:
	aT = Fn9997(m, g)
	a = m.M
	t = aT
	goto l
z:
	W = 9221120237041090560
	goto A
B:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bi
	Fn10157(m, b+576, b+376, 111680, 6206136)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bo
	Fn9870(m, b+640, b+360, b+344, b+328)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto E
C:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	k = Fn10049(m, av, 72)
	a = m.M
	l = d + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	ba = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bb
	Fn10109(m, k, C, b+248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+472)) = base.F64_convert_i32_u(k)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	bc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = be
	Fn9301(m, b+624, b+232, b+216)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto D
F:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	Fn10157(m, b+560, b+136, 139696, 3444072)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	aE = Fn10129(m, b+120, 3128, 3)
	a = m.M
	if aE != 0 {
		goto O
	}
	h = float64(0)
	goto b
f:
	h = float64(2)
	goto b
G:
	if u == 0 {
		goto f
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bv
	aC = Fn10003(m, b+152)
	a = m.M
	if aC != 0 {
		goto H
	}
	goto f
O:
	by = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	Fn10157(m, b+560, b+104, 124360, 3444144)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v
	bA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bA
	if 1 < uint64(v+-1) {
		goto P
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+608))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) != 1 {
		goto g
	}
Q:
	h = float64(5)
	goto b
g:
	h = float64(1)
	goto b
P:
	if v == 0 {
		goto g
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	aG = Fn10003(m, b+88)
	a = m.M
	if aG != 0 {
		goto Q
	}
	goto g
I:
	n = base.I32_trunc_sat_f64_u(bT)
	goto J
m:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	Fn9162(m, b+560, b+72, 295464, 3444216)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn7207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, ab, ac, ad, v, ae, af, ag, w, d, g int32
	var ah, h, n, ai, x, y, z, aj, i, e, A, ak, al, am, an, ao int32
	var ap, o, aq, ar, as, at, B, f, au, j, p, av, C, D, E, F int32
	var aw, ax, G, k, ay, l, q, az, H, I, J, aA, aB, aC, aD, aE int32
	var aF int32
	var c, r, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, s, aS int64
	var aT, K, L, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int64
	var a7, a8, a9, ba, bb, bc, t, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var N, O, bm, bn, P, bo, bp, bq, br, bs, bt, bu, Q, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, R, S, bE, bF, bG, bH, bI, T, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, U int64
	var bU, bV, bW, bX, bY, u, V, bZ, b0, b1, b2, b3, b4 float64
	W = m.G0
	b = W - 2848
	m.G0 = b
	if 33030144 <= uint32(b+768) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(X-(b+768)) < 131073 {
		goto d
	}
	Fn8678(m, b+768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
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
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r == c {
		goto e
	}
	if r != 7 {
		goto m
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(bU) == 0 {
		goto e
	}
m:
	if base.I32_wrap_i64(r) != 81 {
		goto n
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aH
	Fn9177(m, b+736, b+512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
o:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	Fn10157(m, b+720, b+496, 125312, 3749712)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	Fn9067(m, b+2832, b+480)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aS
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bV = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_wrap_i64(s) != 4 {
		goto p
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = K
	L = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = K
	Fn9085(m, b+704, b+464)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+712))
	v = base.B2i32(aU == 1)
q:
	if s != 1 {
		goto f
	}
	if v == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	bW = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(bV, bW)
r:
	if aT == 0 {
		goto s
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	Fn9166(m, b+2832, b+416, 125312, b+400, 3749784, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a8
	Fn9873(m, b+2832, b+384, b+368, b+352)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 7 {
		goto t
	}
	g = w
u:
	if g == 0 {
		h = w
		goto v
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = ah
v:
	if h == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[37])))
	if int32(uint32(n)>>16) != h {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	x = d + ai
	y = n & 65535
	z = y << 3
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ba
	bY = *(*float64)(unsafe.Add(a, uint32(x+z+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = bY
w:
	t = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 37
	i = d + l1
	u = *(*float64)(unsafe.Add(a, uint32(i)+264))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = u
	V = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if t != 1 {
		goto x
	}
	if e != 1 {
		goto b
	}
	if base.F64_eq(V, u) != 0 {
		goto c
	}
b:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	m.G0 = b + 2848
	return
a:
	return
y:
	Fn10017(m, 42, 96824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn10017(m, 42, 96824)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 42, 96824)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96968)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	Fn10157(m, b+2832, b+528, 436512, 3749640)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aL
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4607182418800017408
	v = 1
	goto q
f:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aY
	Fn9558(m, b+688, b+448, b+432)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
t:
	g = base.I32_trunc_sat_f64_u(bX)
	goto u
g:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bc
	Fn9162(m, b+2832, b+336, 125312, 3749856)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto w
c:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am == 0 {
		goto z
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N
	O = 4685336804813963264
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = O
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = N
	Fn8916(m, b+672, b+256, b+240, -1118376111, 3749928)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(i)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = bZ
	P = int64(*(*uint8)(unsafe.Add(a, uint32(i)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bo
	Fn10157(m, b+640, b+224, 436112, 6215496)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bu
	Fn9870(m, b+624, b+208, b+192, b+176)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+680))
	o = base.I32_wrap_i64(Q)
	if o == 58 {
		goto h
	}
	if o == 195 {
		goto h
	}
	if o != 67 {
		goto A
	}
h:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9281(m, b+608, b+160, b+144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if as != 58 {
		goto B
	}
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	S = 4685336804813963264
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = S
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	bG = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn9241(m, b+592, b+64, b+48, -1118376111, b+32, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ax == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	G = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bP == 7 {
		goto D
	}
	k = G
E:
	if k == 0 {
		l = G
		goto F
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = ay
F:
	if l == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+l<<2&28)+uint32(_consts[38])))
	if int32(uint32(q)>>16) != l {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	H = d + az
	I = q & 65535
	J = I << 3
	*(*int64)(unsafe.Add(a, uint32(H+J+q&65528)+8)) = 0
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(H+I+J&524224))) = uint8(aA)
	goto b
x:
	A = base.I32_wrap_i64(t)
	if A&-129 != 67 {
		goto G
	}
	if e&127 == 67 {
		goto H
	}
G:
	if A != e {
		goto b
	}
	if e != 4 {
		goto I
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	ak = Fn10146(m, b+320, b+304)
	a = m.M
	if ak == 0 {
		goto c
	}
	goto b
H:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bl
	al = Fn10130(m, b+288, b+272)
	a = m.M
	if al == 0 {
		goto b
	}
	goto c
I:
	if base.I32_trunc_sat_f64_u(V) == base.I32_trunc_sat_f64_u(u) {
		goto c
	}
	goto b
A:
	if Q != 1 {
		goto J
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if bz == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
		b0 = *(*float64)(unsafe.Add(a, uint32(b)+672))
		b1 = *(*float64)(unsafe.Add(a, uint32(b)+624))
		*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(b0, b1)
		goto i
	}
J:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD
	Fn9558(m, b+608, b+128, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
B:
	B = 0
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bI == 7 {
		goto K
	}
	f = B
L:
	if f == 0 {
		j = B
		goto M
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	j = au
M:
	if j == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[39])))
	if int32(uint32(p)>>16) != j {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+616))
	av = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	C = d + av
	D = p & 65535
	E = 3
	F = D << (uint(E) % 32)
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+608))
	*(*float64)(unsafe.Add(a, uint32(C+F+p&65528)+8)) = b3
	*(*uint8)(unsafe.Add(a, uint32(C+D+F&524224))) = uint8(T)
	if uint32(base.I32_wrap_i64(T)) < uint32(E) {
		goto l
	}
	Fn10056(m, f)
	a = m.M
l:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bO
	goto C
K:
	f = base.I32_trunc_sat_f64_u(b2)
	goto L
k:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	Fn9166(m, b+2832, b+96, 177440, b+80, 3750000, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto l
D:
	k = base.I32_trunc_sat_f64_u(b4)
	goto E
j:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	Fn9166(m, b+2832, b+16, 125312, b, 3750072, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, aq, h, i, r, ar, as, j, l, at, d, A, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, s, B, aF, aG, aH, aI int32
	var C, aJ, t, u, D, v, e, E, aK, aL, F, aM, aN, aO, aP, G int32
	var H, aQ, aR, aS, aT, k, n, aU, aV int32
	var c, I, J, aW, aX, aY, K, aZ, a0, L, a1, a2, a3, a4, a5, N int64
	var a6, a7, a8, a9, ba, bb, bc, bd, O, P, be, bf, bg, bh, Q, R int64
	var S, o, bi, bj, bk, bl, bm, bn, bo, w, bp, bq, br, bs, bt, bu int64
	var T, U, bv, bw, V, W, x, X, Y, Z, bx, by, bz, bA, f, bB int64
	var bC, g, aa, ab, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ac int64
	var ad, bO, ae, bP, bQ, bR, p, y, z int64
	var q, af, ag, ah, bS, bT, ai, aj, bU, ak, bV, bW, al, am float64
	an = m.G0
	b = an - 2784
	m.G0 = b
	if 33030144 <= uint32(b+736) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+736)) < 131073 {
		goto h
	}
	Fn8678(m, b+736)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	q = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	aq = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+64)))
	if r == aq {
		goto p
	}
	af = *(*float64)(unsafe.Add(a, uint32(i)+56))
	if r != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto i
	}
p:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = I
q:
	K = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(K+-1) {
		goto r
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+688))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto j
	}
k:
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bh
s:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = q
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	bU = *(*float64)(unsafe.Add(a, uint32(i)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bU
	R = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = S
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	bi = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = S
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bk
	Fn9876(m, b+560, b+312, b+296, b+280, b+264)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bm
	Fn10157(m, b+704, b+248, 721928, 5503848)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn10157(m, b+688, b+232, 731688, 5503920)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if w == 0 {
		goto l
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if w != 7 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(ak) == 0 {
		goto l
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = ak
u:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bw
	Fn10157(m, b+560, b+184, 721928, 5504064)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = V
	Fn10157(m, b+560, b+168, 731688, 5504136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	X = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	C = 0
	Z = x & 4294967295
	if Z == 72 {
		t = C
		goto v
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	Fn9115(m, b+656, b+152)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	Fn10116(m, b+136)
	a = m.M
	bV = *(*float64)(unsafe.Add(a, uint32(b)+656))
	t = base.I32_trunc_sat_f64_u(bV)
v:
	u = h + t
	bW = *(*float64)(unsafe.Add(a, uint32(b)+672))
	D = base.I32_trunc_sat_f64_u(bW)
	v = h + D
	e = C
w:
	if Z != 72 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E <= e {
		goto b
	}
	if uint32(E) <= uint32(e) {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(aK) <= uint32(e) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int64)(unsafe.Add(a, uint32(h+aL+e<<3)))
	if f == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(f) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = f
d:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	bO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bO
	if base.I32_wrap_i64(ad) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = base.F64_convert_i32_u(D)
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	bP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bP
	Fn9424(m, b+560, b+40, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
z:
	k = b + 608
	n = e + 1
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = p
	y = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = y
	z = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	Fn9881(m, b+560, b+24, b+8)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		e = n
		goto w
	}
a:
	return
i:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = q
	J = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	aW = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	Fn10157(m, b+640, b+472, 731528, 5502768)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aY
	goto q
j:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = q
	L = int64(*(*uint8)(unsafe.Add(a, uint32(i)+80)))
	bS = *(*float64)(unsafe.Add(a, uint32(i)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = L
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a1
	j = b + 576
	l = b + 440
	at = m.G0
	d = at - 48
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A == 6 {
		goto A
	}
	if A != 33 {
		goto B
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3
	Fn8721(m, d+32, d+16)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	Fn8779(m, j, d)
	a = m.M
m:
	m.G0 = d + 48
	N = *(*int64)(unsafe.Add(a, uint32(b)+584))
	if 1 < uint64(N+-1) {
		goto C
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+576))
	aj = float64(0)
	if base.F64_gt(ai, aj)|base.F64_lt(ai, aj) == 1 {
		goto n
	}
o:
	Fn10017(m, 42, 243456)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if K == 0 {
		goto k
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a0
	as = Fn10003(m, b+456)
	a = m.M
	if as == 0 {
		goto k
	}
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(au+base.I32_trunc_sat_f64_u(bT))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[11]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(aw)>>4) & 1)
	goto m
B:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto m
n:
	Fn9120(m, b+624, 2)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a9
	Fn10157(m, b+608, b+408, 376, 5502840)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	Fn9306(m, b+560, b+392, b+376)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = -2251799813685248
	O = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = P
	be = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = P
	Fn9895(m, b+672, b+360, b+344, b+328, 0, b+552)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto s
C:
	if N == 0 {
		goto o
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a7
	ax = Fn10003(m, b+424)
	a = m.M
	if ax == 0 {
		goto o
	}
	goto n
D:
	Fn10017(m, 42, 96824)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bq
	s = 0
	B = Fn10106(m, s, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+B))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(B)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if aF == s {
		goto D
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	Fn9166(m, b+560, b+216, 731688, b+200, 5503992, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = T
	goto u
c:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ac
	goto d
b:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if bF != 0 {
		goto E
	}
	if t == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn9116(m, b+560, b+88)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
F:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aS == 0 {
		goto G
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	Fn10004(m, l0, b+72, b+56)
	a = m.M
H:
	m.G0 = b + 2784
	return
x:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bC
	Fn9207(m, b+592, b+120)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aN) < 3 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(aO) <= 2 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = *(*int64)(unsafe.Add(a, uint32(h+aP)+16))
	if g == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(g) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if 1 < uint64(ab+-1) {
		goto J
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+504))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) != 1 {
		k = b + 592
		n = e
		goto e
	}
	goto b
y:
	if f&4398046511104 != 0 {
		F = b + 560
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto d
f:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	goto g
I:
	if g&4398046511104 != 0 {
		G = b + 504
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+504)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
J:
	H = b + 592
	if ab == 0 {
		k = H
		n = e
		goto e
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bE
	aQ = Fn10003(m, b+104)
	a = m.M
	if aQ == 0 {
		k = H
		n = e
		goto e
	}
	goto b
G:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto H
}
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aq, b, ar, as, t, c, at, E, au, av, F, aw, ax, e, ay, az int32
	var aA, aB, aC, aD, aE, aF int32
	var g, aG, aH, G, u, aI, p, j, H, aJ, aK, aL, aM, aN, I, aO int64
	var J, aP, aQ, q, K, L, N, O, aR, v, h, P, Q, R, aS, w int64
	var S, T, U, aT, x, aU, aV, aW, aX, aY, aZ, a0, a1, a2, r, V int64
	var W, X, Y, a3, y, Z, aa, ab, a4, z, ac, ad, ae, af, a5, A int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, s, ag, ah, ai, aj, bf, B int64
	var ak, al, am, bg, C, an, ao, ap, bh, D, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt int64
	var bu, i, bv, bw, f, bx, by, bz, k, d, bA, l, n, bB, o float64
	aq = m.G0
	b = aq - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ar-(b+592)) < 131073 {
		goto k
	}
	Fn8678(m, b+592)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g
	aG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aH
	bu = *(*float64)(unsafe.Add(a, uint32(l6)))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+544, 9)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*float64)(unsafe.Add(a, uint32(b)+544))
	c = t + base.I32_trunc_sat_f64_u(bv)
	at = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(aI)
	E = base.I32_wrap_i64(G)
	if E != 0 {
		goto u
	}
	p = 7
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 117901063
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681855751000424448
	bw = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bw
	if E != 0 {
		goto w
	}
	f = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = f
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = j
	av = 9
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(av)
	F = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	if F != 0 {
		goto y
	}
	aw = Fn10115(m, 187240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(aw)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	Fn9394(m, b+496, b+264, 2173704, b+248)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
z:
	e = t + l1
	bx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bx
	aM = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aN
	I = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	aO = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aO
	Fn10157(m, b+496, b+232, 103600, 2799672)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = by
	J = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = J
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aP
	bz = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bz
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn10157(m, b+496, b+216, 130592, 2799744)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	k = *(*float64)(unsafe.Add(a, uint32(b)+496))
	K = *(*int64)(unsafe.Add(a, uint32(b)+504))
	L = K + -1
	if 3 < uint64(L) {
		goto b
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto A
	}
	N = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(N) {
		goto B
	}
	O = N
C:
	v = O
l:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = v
	d = *(*float64)(unsafe.Add(a, uint32(b)+576))
	h = *(*int64)(unsafe.Add(a, uint32(b)+584))
	P = h + -1
	if 3 < uint64(P) {
		goto c
	}
	switch base.I32_wrap_i64(P) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto D
	}
	Q = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(Q) {
		goto E
	}
	R = Q
F:
	w = R
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = -536561674224096
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = w
	S = u + -1
	if 3 < uint64(S) {
		goto d
	}
	switch base.I32_wrap_i64(S) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto G
	}
	T = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(T) {
		goto H
	}
	U = T
I:
	x = U
n:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = x
	aU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aZ
	Fn9895(m, b+496, b+200, b+184, b+168, 5, b+424)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a0
	bA = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bA
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a2
	Fn10157(m, b+496, b+152, 3152, 2799816)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	l = *(*float64)(unsafe.Add(a, uint32(b)+496))
	V = *(*int64)(unsafe.Add(a, uint32(b)+504))
	W = V + -1
	if 3 < uint64(W) {
		goto e
	}
	switch base.I32_wrap_i64(W) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto J
	}
	X = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(X) {
		goto K
	}
	Y = X
L:
	y = Y
o:
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = y
	Z = h + -1
	if 3 < uint64(Z) {
		goto f
	}
	switch base.I32_wrap_i64(Z) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto M
	}
	aa = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aa) {
		goto N
	}
	ab = aa
O:
	z = ab
p:
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = -536561674351536
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ad = ac + -1
	if 3 < uint64(ad) {
		goto g
	}
	switch base.I32_wrap_i64(ad) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto P
	}
	ae = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ae) {
		goto Q
	}
	af = ae
R:
	A = af
q:
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = A
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bb
	Fn9895(m, b+496, b+136, b+120, b+104, 5, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bc
	bB = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = bB
	bd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	Fn10157(m, b+496, b+88, 153424, 2799888)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	o = *(*float64)(unsafe.Add(a, uint32(b)+496))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+504))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto h
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto S
	}
	ai = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(ai) {
		goto T
	}
	aj = ai
U:
	B = aj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	ak = h + -1
	if 3 < uint64(ak) {
		goto i
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto V
	}
	al = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(al) {
		goto W
	}
	am = al
X:
	C = am
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = -536561674201264
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = C
	an = p + -1
	if 3 < uint64(an) {
		goto j
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto Y
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto Z
	}
	ap = ao
aa:
	D = ap
t:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	Fn9895(m, b+496, b+72, b+56, b+40, 5, b+280)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aF == 0 {
		goto ab
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = br
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ac:
	m.G0 = b + 2640
	return
a:
	return
u:
	p = G
	goto v
w:
	f = bu
	goto x
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(F)
	goto z
b:
	v = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto l
A:
	if base.F64_ge(k, float64(0)) == 0 {
		goto ad
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto b
	}
ad:
	aR = Fn9997(m, k)
	a = m.M
	v = aR
	goto l
B:
	O = 9221120237041090560
	goto C
c:
	w = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto m
D:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ae
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
ae:
	aS = Fn9997(m, d)
	a = m.M
	w = aS
	goto m
E:
	R = 9221120237041090560
	goto F
d:
	x = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
G:
	if base.F64_ge(i, float64(0)) == 0 {
		goto af
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto d
	}
af:
	aT = Fn9997(m, i)
	a = m.M
	x = aT
	goto n
H:
	U = 9221120237041090560
	goto I
e:
	y = V<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto o
J:
	if base.F64_ge(l, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto e
	}
ag:
	a3 = Fn9997(m, l)
	a = m.M
	y = a3
	goto o
K:
	Y = 9221120237041090560
	goto L
f:
	z = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto p
M:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto f
	}
ah:
	a4 = Fn9997(m, d)
	a = m.M
	z = a4
	goto p
N:
	ab = 9221120237041090560
	goto O
g:
	A = ac<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto q
P:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto g
	}
ai:
	a5 = Fn9997(m, n)
	a = m.M
	A = a5
	goto q
Q:
	af = 9221120237041090560
	goto R
h:
	B = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto r
S:
	if base.F64_ge(o, float64(0)) == 0 {
		goto aj
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto h
	}
aj:
	bf = Fn9997(m, o)
	a = m.M
	B = bf
	goto r
T:
	aj = 9221120237041090560
	goto U
i:
	C = h<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto s
V:
	if base.F64_ge(d, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto i
	}
ak:
	bg = Fn9997(m, d)
	a = m.M
	C = bg
	goto s
W:
	am = 9221120237041090560
	goto X
j:
	D = p<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
Y:
	if base.F64_ge(f, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto j
	}
al:
	bh = Fn9997(m, f)
	a = m.M
	D = bh
	goto t
Z:
	ap = 9221120237041090560
	goto aa
ab:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	goto ac
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, e, f, d, G, H, l, g, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, n, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var o, at, au, av, aw int32
	var c, p, ax, ay, az, aA, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, aL, aM, aN, r, aO, aP, aQ, aR, aS, h, aT, i, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, s int64
	var bc, t, u, bd, be, bf, bg, v, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, w, bu, bv, bw, bx, by, bz, bA, k, j, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS, x, bT, y, z, bU, bV, bW, bX int64
	var bY, A, bZ, B, b0, b1, b2, b3, C, b4, b5, b6 float64
	D = m.G0
	b = D - 2992
	m.G0 = b
	if 33030144 <= uint32(b+944) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+944)) < 131073 {
		goto c
	}
	Fn8678(m, b+944)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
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
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 1)
	a = m.M
	d = e + f
	bY = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bY
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ay
	Fn10157(m, b+928, b+688, 743256, 5634672)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aA
	H = Fn10129(m, b+672, 683032, 8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	g = e + l
	A = base.F64_convert_i32_u(l)
	if H == 0 {
		goto g
	}
	q = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	bZ = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = q
	aB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aB
	Fn10157(m, b+864, b+656, 177440, 5634744)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aD
	Fn10157(m, b+848, b+640, 721928, 5634816)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	Fn10157(m, b+816, b+624, 455464, 5634888)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	Fn9876(m, b+912, b+608, b+592, b+576, b+560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if N != 33 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	if O != 0 {
		B = float64(87832)
		goto i
	}
	P = Fn9365(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	B = base.F64_convert_i32_u(P)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = B
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = r
	aO = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aQ
	Fn9164(m, b+768, b+528, b+512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(b0, float64(0)) != 0 {
		goto k
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	aT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aT
	if h == 0 {
		goto d
	}
	if h != 7 {
		goto l
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(b1) == 0 {
		goto d
	}
l:
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = Fn10113(m, U+6376, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(V)
	if base.I32_wrap_i64(h) != 32 {
		goto m
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	Fn8768(m, b+768, b+368, b+352, b+336)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aZ
n:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
b:
	m.G0 = b + 2992
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 97192)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	b3 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = b3
	v = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	bh = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bh
	Fn10157(m, b+880, b+320, 123896, 5635536)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bj
	Fn10157(m, b+864, b+304, 721928, 5635608)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	Fn10157(m, b+832, b+288, 455464, 5635680)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	Fn9876(m, b+800, b+272, b+256, b+240, b+224)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ag != 33 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
	if ah != 0 {
		C = float64(87832)
		goto p
	}
	ai = Fn9365(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = base.F64_convert_i32_u(ai)
p:
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = C
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = w
	bu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	Fn9164(m, b+768, b+192, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
q:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bA
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_eq(b4, float64(0)) != 0 {
		goto r
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+936))
	if k == 0 {
		goto e
	}
	if k != 7 {
		goto s
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if base.I32_trunc_sat_f64_u(b5) == 0 {
		goto e
	}
s:
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = Fn10113(m, an+6377, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(ao)
	if base.I32_wrap_i64(k) != 32 {
		goto t
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn8768(m, b+768, b+32, b+16, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bG
u:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto b
h:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn9034(m, b+768, b+544, 32, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = e + Z
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	b2 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	bc = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bc
	Fn10157(m, b+768, b+496, 123896, 5635464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = u
	bd = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	bf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	Fn7696(m, l0, b+480, b+464, b+448)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	Fn10157(m, b+784, b+432, 54560, 6310248)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a7
	Fn9870(m, b+768, b+416, b+400, b+384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a9
	goto n
o:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = by
	al = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn9034(m, b+768, b+208, 32, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto q
r:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	o = e + as
	x = int64(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	b6 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bT
	Fn10157(m, b+768, b+160, 177440, 5635824)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = z
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bX
	Fn7696(m, l0, b+144, b+128, b+112)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
t:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	Fn10157(m, b+784, b+96, 54560, 6310320)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	Fn9870(m, b+768, b+80, b+64, b+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	goto u
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aJ, b, aK, aL, e, t, aM, aN, O, y, c, P, aO, aP, Q, aQ int32
	var z, aR, aS, aT, R, aU, aV, d, n, aW, S, A, k, aX, aY, aZ int32
	var T, a0, U, a1, a2, a3, a4, a5, a6, a7, a8, a9, V, ba, B, bb int32
	var W, C, bc, bd, o, be int32
	var f, X, Y, bf, bg, bh, bi, Z, aa, bj, bk, bl, bm, g, bn, bo int64
	var bp, bq, h, ab, ac, br, bs, ad, ae, bt, af, bu, bv, D, ag, ah int64
	var bw, bx, ai, aj, E, ak, l, i, by, F, al, bz, bA, G, am, an int64
	var bB, bC, bD, bE, bF, bG, bH, bI, ao, ap, bJ, bK, aq, ar, as, bL int64
	var bM, at, au, bN, bO, p, j, bP, H, av, bQ, I, J, bR, aw, ax int64
	var ay, q, K, u, bS, bT, az, bU, bV, bW, bX, bY, bZ, b0, b1, v int64
	var b2, b3, b4, aA int64
	var b5, b6, b7, b8, L, aB, b9, ca, cb, aC, cc, cd, ce, aD, r, cf float64
	var aE, N, cg, aF, aG, w, s, aH, x, ch, aI float64
	aJ = m.G0
	b = aJ - 2768
	m.G0 = b
	if 33030144 <= uint32(b+704) {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aK-(b+704)) < 131073 {
		goto l
	}
	Fn8678(m, b+704)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
l:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	t = e + l1
	b5 = *(*float64)(unsafe.Add(a, uint32(t)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = b5
	X = int64(*(*uint8)(unsafe.Add(a, uint32(t)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = X
	b6 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = b6
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	bf = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	bi = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn9876(m, b+656, b+448, b+432, b+416, b+400)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Z
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+664)))
	if aa == 72 {
		goto u
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bk
	Fn9115(m, b+640, b+384)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bm
	Fn10116(m, b+368)
	a = m.M
u:
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	O = base.I32_trunc_sat_f64_u(b7)
	y = e + O
	c = 0
b:
	if aa != 72 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P <= c {
		goto m
	}
	if uint32(P) <= uint32(c) {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(aO) <= uint32(c) {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g = *(*int64)(unsafe.Add(a, uint32(e+aP+c<<3)))
	if g == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(g) {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g
f:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ae
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bt
	if base.I32_wrap_i64(ae) != 0 {
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(O)
	af = 72
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bu
	Fn9424(m, b+608, b+320, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
x:
	d = c + 1
g:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bv
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = D
	ag = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	n = base.I32_wrap_i64(ag)
	if uint32(n+-80) < 12 {
		G = D
		goto n
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ah = 0
	if n == 72 {
		l = ah
		goto o
	}
	if n == 195 {
		l = ah
		goto o
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bx
	Fn9115(m, b+2752, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	Fn10116(m, b+288)
	a = m.M
	ca = *(*float64)(unsafe.Add(a, uint32(b)+608))
	S = base.I32_trunc_sat_f64_u(ca)
	E = *(*int64)(unsafe.Add(a, uint32(b)+616))
	ak = E & 4294967295
	if ak != 0 {
		goto p
	}
	if S != 0 {
		goto p
	}
	l = E
o:
	if n != 72 {
		G = l
		goto n
	}
	A = base.I32_trunc_sat_f64_u(b9)
	k = e + A
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aY == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+aZ)))
	if i == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(i) {
		goto y
	}
	p = 1
	r = base.F64_reinterpret_i64(i)
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(a7) < 2 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(a8) < 2 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+a9)+8))
	if j == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(j) {
		goto z
	}
	aw = p
	ax = l
	ay = 1
	aF = base.F64_reinterpret_i64(j)
	aG = r
A:
	B = 0
	q = aw
	K = ax
	u = ay
	w = aF
	s = aG
r:
	if K != 0 {
		goto B
	}
	if B == 0 {
		goto C
	}
B:
	Fn10117(m)
	a = m.M
	bS = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	Fn9116(m, b+2752, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = s
	aH = *(*float64)(unsafe.Add(a, uint32(l3)))
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if az != 1 {
		goto D
	}
	if q != 1 {
		c = d
		goto b
	}
	if base.F64_ne(aH, s) != 0 {
		c = d
		goto b
	}
	o = 1
	v = u
	x = w
h:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if b2 != 0 {
		goto E
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.I32_trunc_sat_f64_u(ch) == 0 {
		goto F
	}
E:
	Fn10117(m)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	Fn9116(m, b+2752, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
F:
	if o != 0 {
		goto G
	}
	aA = 7
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	if o != 0 {
		goto I
	}
	aI = float64(0)
J:
	*(*float64)(unsafe.Add(a, uint32(l0))) = aI
	m.G0 = b + 2768
	return
a:
	return
m:
	o = 0
	v = 0
	x = float64(0)
	goto h
K:
	o = 1
	v = u
	x = w
	goto h
e:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ad
	goto f
v:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bo
	Fn9207(m, b+2752, b+352)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bq
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+640))
	z = e + base.I32_trunc_sat_f64_u(b8)
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aR) < 3 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(aS) <= 2 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = *(*int64)(unsafe.Add(a, uint32(e+aT)+16))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ac+-1) {
		goto M
	}
	L = float64(0)
	aB = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(aB, L)|base.F64_lt(aB, L) != 1 {
		d = c
		goto g
	}
	o = 0
	v = 0
	x = L
	goto h
w:
	if g&4398046511104 != 0 {
		Q = b + 2752
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto f
i:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ab
	goto j
L:
	if h&4398046511104 != 0 {
		R = b + 560
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto j
M:
	if ac == 0 {
		d = c
		goto g
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bs
	aU = Fn10003(m, b+336)
	a = m.M
	if aU != 0 {
		goto m
	}
	d = c
	goto g
k:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aw = I
	ax = J
	ay = bR
	aF = cg
	aG = N
	goto A
s:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if U != 67 {
		goto N
	}
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	bL = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9060(m, b+2752, b+112, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	I = aq
	J = G
	N = aD
	goto k
O:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ap
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ap
	Fn9060(m, b+2752, b+176, b+160)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto s
p:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bE
	Fn9207(m, b+2752, b+240)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	Fn9207(m, b+2752, b+224)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	B = base.B2i32(ak == 0) | base.B2i32(S != 0)
	q = bH
	K = E
	u = bI
	w = ce
	s = cd
	goto r
n:
	U = n & -129
	if U == 67 {
		goto O
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	Fn9878(m, b+2752, b+208, b+192)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto s
c:
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = base.F64_convert_i32_u(A)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = al
	bz = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bz
	Fn9424(m, b+2752, b+272, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	p = bA
	r = cc
	goto q
y:
	if i&4398046511104 == 0 {
		goto P
	}
	T = b + 2752
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	by = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	F = by
	aC = cb
Q:
	if base.I32_wrap_i64(F) != 0 {
		p = F
		r = aC
		goto q
	}
	goto c
P:
	F = int64(uint64(i)>>43) & 255
	aC = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto Q
N:
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = au
	bN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	Fn9878(m, b+2752, b+144, b+128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	I = aq
	J = G
	N = aD
	goto k
d:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_u(A)
	av = 72
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bQ
	Fn9424(m, b+2752, b+256, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	I = p
	J = l
	N = r
	goto k
z:
	if j&4398046511104 == 0 {
		goto R
	}
	V = b + 2752
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	H = bP
	aE = cf
S:
	if base.I32_wrap_i64(H) != 0 {
		B = 0
		q = p
		K = l
		u = H
		w = aE
		s = r
		goto r
	}
	goto d
R:
	H = int64(uint64(j)>>43) & 255
	aE = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto S
D:
	W = base.I32_wrap_i64(q)
	C = base.I32_wrap_i64(az)
	if C&-129 != 67 {
		goto T
	}
	if W&-129 == 67 {
		goto U
	}
T:
	if C != W {
		c = d
		goto b
	}
	if C != 4 {
		goto V
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	bc = Fn10146(m, b+64, b+48)
	a = m.M
	if bc != 0 {
		c = d
		goto b
	}
t:
	goto K
U:
	bY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	bd = Fn10130(m, b+32, b+16)
	a = m.M
	if bd == 0 {
		c = d
		goto b
	}
	goto t
V:
	if base.I32_trunc_sat_f64_u(aH) != base.I32_trunc_sat_f64_u(s) {
		c = d
		goto b
	}
	goto t
G:
	aA = v
	goto H
I:
	aI = x
	goto J
}
func Fn8417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, ag, ah, ai, d, p, e, f, aj, g, q, ak, x, y, z int32
	var al, am, A, h, an, i, r, ao, B, C, D, ap, E, j, aq, k int32
	var s, ar, F, G, H, as, at, au, av, aw, ax, ay, t, u, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, l, aJ, n, v, aK, I, J, K int32
	var aL, aM, aN, aO int32
	var c, L, aP, aQ, aR, aS, N, O, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, P, a9, ba, bb, Q, bc, bd, R int64
	var S, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, T int64
	var bs, bt, bu, bv, bw, bx, by, U, V, o, W, X, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, w, bN, Y, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, Z, aa, ab, ac, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, ad, ae, b8, b9, ca float64
	af = m.G0
	b = af - 2864
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ag-(b+816)) < 131073 {
		goto b
	}
	Fn8678(m, b+816)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	c = 0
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
	ai = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn10114(m, l1, 2)
	a = m.M
	e = d + p
	b1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = b1
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(L)
	if uint32(base.I32_wrap_i64(L)) < 3 {
		goto k
	}
	Fn10056(m, p)
	a = m.M
k:
	b2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aP == 7 {
		goto l
	}
	f = 0
m:
	if f == 0 {
		g = ai
		goto n
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = aj
n:
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[45])))
	if int32(uint32(q)>>16) != g {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	x = d + ak
	y = q & 65535
	z = y << 3
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aQ
	b3 = *(*float64)(unsafe.Add(a, uint32(x+z+q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b3
o:
	N = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = N
	aT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aU
	Fn9881(m, b+800, b+512, b+496)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aY
	A = 0
	b4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aZ == 7 {
		goto p
	}
	h = A
q:
	if h == 0 {
		i = A
		goto r
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = an
r:
	if i == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[46])))
	if int32(uint32(r)>>16) != i {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	B = d + ao
	C = r & 65535
	D = C << 3
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(B+C+D&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a0
	b5 = *(*float64)(unsafe.Add(a, uint32(B+D+r&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b5
s:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a4
	E = 0
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 7 {
		goto t
	}
	j = E
u:
	if j == 0 {
		k = E
		goto v
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = aq
v:
	if k == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[47])))
	if int32(uint32(s)>>16) != k {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	F = d + ar
	G = s & 65535
	H = G << 3
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(F+G+H&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a6
	b7 = *(*float64)(unsafe.Add(a, uint32(F+H+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = b7
w:
	P = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a9
	if base.I32_wrap_i64(P) != 6 {
		goto x
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	Fn8778(m, b+624, b+384)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+632))
	if 1 < uint64(Q+-1) {
		goto y
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+624))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) == 1 {
		goto f
	}
g:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	t = Fn10049(m, ay, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(t)
	bs = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bu
	Fn9302(m, b+704, b+288, b+272, b+256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
z:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = by
A:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = U
	V = 4688989657319342080
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = V
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = X
	bz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	bD = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	Fn9924(m, b+640, b+240, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	aB = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if aB == 0 {
		goto B
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	Fn9166(m, b+688, b+144, 172112, b+128, 3510024, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aD)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	Fn10157(m, b+784, b+112, 172112, 3510096)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = w
	bN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	if w == 0 {
		goto h
	}
	if w != 7 {
		goto C
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(b8) == 0 {
		goto h
	}
C:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	aH = Fn10113(m, aG+2255, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(aH)
	Y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	bO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	Fn9892(m, b+640, b+96, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bT == 7 {
		goto D
	}
	l = 0
E:
	if l == 0 {
		n = aF
		goto F
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = aJ
F:
	if n == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[48])))
	if int32(uint32(v)>>16) != n {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	I = d + aK
	J = v & 65535
	K = J << 3
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bU
	ca = *(*float64)(unsafe.Add(a, uint32(I+K+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = ca
j:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	ac = 4682296105407348736
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int64)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		m.G0 = b + 2864
		return
	}
a:
	return
l:
	f = base.I32_trunc_sat_f64_u(b2)
	goto m
c:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aS
	Fn9162(m, b+640, b+528, 244960, 3509736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(b4)
	goto q
d:
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a2
	Fn9162(m, b+640, b+480, 305520, 3509808)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
t:
	j = base.I32_trunc_sat_f64_u(b6)
	goto u
e:
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a8
	Fn9162(m, b+640, b+464, 306704, 3509880)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto w
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bl
	Fn10157(m, b+656, b+448, 207472, 6207720)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	Fn9870(m, b+720, b+432, b+416, b+400)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
f:
	R = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = R
	Fn10157(m, b+672, b+352, 207472, 3509952)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bj
	Fn9870(m, b+704, b+336, b+320, b+304)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto z
y:
	if Q == 0 {
		goto g
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	at = Fn10003(m, b+368)
	a = m.M
	if at == 0 {
		goto g
	}
	goto f
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 96824)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	l = base.I32_trunc_sat_f64_u(b9)
	goto E
i:
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	Fn9162(m, b+640, b+64, 245008, 3510528)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, f, e, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, o, aj, ak, al, am, an, ao, j, p, d int32
	var ap, aq, ar, q, as, at, au, av, aw, ax, g, h, r, s, ay, az int32
	var aA, aB int32
	var c, t, aC, u, v, aD, aE, w, aF, x, aG, aH, aI, y, aJ, aK int64
	var z, A, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, k, bc, bd int64
	var be, bf, i, bg, bh, B, bi, C, bj, D, E, F, bk, l, bl, bm int64
	var bn, bo, G, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	var H, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, I int64
	var bN, bO, J, K, bP, n, L, N, bQ, bR, bS, bT, O, P, bU, bV float64
	Q = m.G0
	b = Q - 2928
	m.G0 = b
	if 33030144 <= uint32(b+864) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+864)) < 131073 {
		goto d
	}
	Fn8678(m, b+864)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bN = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t
	aC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	Fn10157(m, b+832, b+608, 137896, 5548344)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if U == 0 {
		goto j
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	Fn9166(m, b+2912, b+592, 304, b+576, 5548416, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bO
	w = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = w
	aF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	Fn10157(m, b+2912, b+560, 137896, 5548488)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = x
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aG
	if base.I32_wrap_i64(x) != 9 {
		goto k
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aI
	Fn8778(m, b+656, b+464)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if 1 < uint64(y+-1) {
		goto l
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+656))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto e
	}
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a7
	Fn10157(m, b+816, b+352, 3152, 5548704)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bb
	Fn8800(m, b+2912, b+336, b+320)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	n = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = k
	if 1 < uint64(k+-1) {
		goto m
	}
	L = float64(0)
	if base.F64_gt(n, L)|base.F64_lt(n, L) != 1 {
		goto c
	}
b:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	m.G0 = b + 2928
	return
a:
	return
j:
	Fn10017(m, 42, 96824)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aW
	Fn10157(m, b+2912, b+544, 97168, 6297792)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	bP = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bP
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	Fn10157(m, b+736, b+528, 3152, 6297864)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a5
	Fn9870(m, b+2912, b+512, b+496, b+480)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	Fn10157(m, b+800, b+432, 97168, 5548560)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aO
	Fn10157(m, b+768, b+416, 3152, 5548632)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aU
	Fn9870(m, b+2912, b+400, b+384, b+368)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
l:
	if y == 0 {
		goto f
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aK
	X = Fn10003(m, b+448)
	a = m.M
	if X == 0 {
		goto f
	}
	goto e
h:
	Fn10017(m, 42, 97192)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bf
	Fn10157(m, b+2912, b+288, 710344, 5548776)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	N = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = N
	if i == 0 {
		goto h
	}
	o = base.I32_trunc_sat_f64_u(N)
	if i != 7 {
		goto n
	}
	if o == 0 {
		goto h
	}
n:
	bg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bh
	Fn10157(m, b+2912, b+272, 3152, 5548848)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = B
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bi
	C = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bQ = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	bj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bj
	bR = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Fn10157(m, b+2912, b+256, 137896, 5548920)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	Fn9896(m, b+784, b+240)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 37
	bS = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bS
	F = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	bT = *(*float64)(unsafe.Add(a, uint32(e)+24))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	bk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	Fn10157(m, b+2912, b+224, 721672, 5548992)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bl
	if 1 < uint64(l+-1) {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+736))
	P = float64(0)
	j = base.F64_gt(O, P) | base.F64_lt(O, P) ^ 1
i:
	p = 7
	Fn9120(m, b+720, p)
	a = m.M
	bU = *(*float64)(unsafe.Add(a, uint32(b)+720))
	d = f + base.I32_trunc_sat_f64_u(bU)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4694691106145697792
	ap = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 4687627912168341504
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = bR
	aq = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(aq)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(B)
	bV = *(*float64)(unsafe.Add(a, uint32(b)+784))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = bV
	bo = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bo)
	ar = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(ar)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = bT
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = base.F64_convert_i32_u(j)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if q != 0 {
		goto p
	}
	as = Fn10115(m, 750296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(as)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	bp = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = br
	Fn9394(m, b+2912, b+192, 2494680, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
q:
	if base.I32_wrap_i64(i) != 72 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+o)+12))
	if au == 0 {
		goto s
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	Fn10157(m, b+704, b+96, 111680, 5549064)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	Fn9870(m, b+2912, b+80, b+64, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
m:
	if k == 0 {
		goto c
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bd
	ah = Fn10003(m, b+304)
	a = m.M
	if ah != 0 {
		goto b
	}
	goto c
o:
	if base.B2i32(l == 0) != 0 {
		j = 1
		goto i
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	ao = Fn10003(m, b+208)
	a = m.M
	j = base.B2i32(ao == 0)
	goto i
p:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto q
r:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	Fn10157(m, b+688, b+160, 111680, 6297936)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bM
	Fn9870(m, b+2912, b+144, b+128, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
s:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	g = Fn10049(m, ax, 72)
	a = m.M
	h = f + g
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	r = 16
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g + r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	bA = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bB
	Fn10109(m, g, s, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = base.F64_convert_i32_u(g)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	bC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	Fn9301(m, b+2912, b+r, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, P, aE, Q, aF, aG, aH, aI, i, aJ, aK, j, R, S, aL, aM int64
	var aN, aO, aP, T, aQ, aR, aS, U, V, aT, aU, W, k, B, aV, X int64
	var Y, aW, aX, aY, aZ, Z, aa, ab, C, a0, a1, ac, ad, a2, p, a3 int64
	var a4, a5, a6, a7, a8, D, l, ae, a9, ba, af, bb, n, ag, ah, ai int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, b, bn, bo, c, E, h, aj, bp, bq, ak, br, F, bs, bt, bu int32
	var al, bv, bw, t, d, q, bx, G, by, bz, bA, bB, am, r, an, bC int32
	var u, v, H, ao, ap, aq, ar, I, bD, bE, bF, bG, bH, as, bI, J int32
	var bJ, bK, bL, bM, at, s, au, bN, w, x, K, av, aw, ax, ay, L int32
	var bO, bP, bQ, bR int32
	var bS, az, bT, bU, aA, aB, bV, bW, y, f, aC, N, bX, z, O, bY float64
	var o, A, g, aD float64
	_ = bx
	e = 0
	bm = m.G0
	b = bm - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	Fn9120(m, b+480, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = P
	bS = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aE
	Q = P & 4294967295
	if Q == 72 {
		goto B
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aG
	Fn9115(m, b+464, b+288)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aI
	Fn10116(m, b+272)
	a = m.M
B:
	az = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bS))
	bo = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*float64)(unsafe.Add(a, uint32(b)+480))
	E = c + base.I32_trunc_sat_f64_u(bT)
	h = bo
C:
	if Q != 72 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj <= h {
		goto e
	}
	if uint32(aj) <= uint32(h) {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(bp) <= uint32(h) {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+bq+h<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aR
	t = h + 1
h:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aS
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U
	d = base.I32_wrap_i64(U)
	if d&-129 == 67 {
		goto i
	}
	if d < 6 {
		goto i
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+448))
	q = base.I32_trunc_sat_f64_u(bW)
	if base.B2i32(d == 7)&base.B2i32(q == 0) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = az
	bx = base.B2i32(80 < d)
	if 80 < d {
		goto F
	}
	if d == 67 {
		goto o
	}
	if d != 72 {
		goto p
	}
	G = c + q
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if by == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bz != 0 {
		goto G
	}
q:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Z
j:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
k:
	N = *(*float64)(unsafe.Add(a, uint32(b)+416))
	C = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(C) != 7 {
		p = C
		z = N
		goto r
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		p = C
		z = N
		goto r
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a1
	ac = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ac
	Fn9293(m, b+496, b+144, b+128)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	p = a2
	z = bX
r:
	as = base.I32_wrap_i64(p)
	if as != 5 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = z
s:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	if 80 < d {
		goto I
	}
	if d == 67 {
		goto t
	}
	if d != 72 {
		goto u
	}
	O = float64(0)
	D = 0
	J = c + q
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(bJ) < 2 {
		n = D
		o = O
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(bK) < 2 {
		n = D
		o = O
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+bL)+8))
	if l == 0 {
		n = D
		o = O
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto J
	}
	n = 1
	o = base.F64_reinterpret_i64(l)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = o
l:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	Fn9136(m, b+512, b+32, b+16, b, 14)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		h = t
		goto C
	}
a:
	return
f:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = T
	goto g
e:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if aN != 0 {
		goto K
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn9116(m, b+512, b+224)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = b + 528
	return
D:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aK
	Fn9207(m, b+432, b+256)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+464))
	F = c + base.I32_trunc_sat_f64_u(bU)
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bs) < 3 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bt) <= 2 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+bu)+16))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
n:
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(S+-1) {
		goto N
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aB = float64(0)
	if base.F64_gt(aA, aB)|base.F64_lt(aA, aB) != 1 {
		t = h
		goto h
	}
	goto e
E:
	if i&4398046511104 != 0 {
		ak = b + 512
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
m:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = R
	goto n
M:
	if j&4398046511104 != 0 {
		al = b + 368
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
N:
	if S == 0 {
		t = h
		goto h
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aM
	bv = Fn10003(m, b+240)
	a = m.M
	if bv == 0 {
		t = h
		goto h
	}
	goto e
i:
	Fn10017(m, 42, 58200)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	aW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn9290(m, b+512, b+176, b+160)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aZ
	goto k
O:
	r = c + q
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if an != -1 {
		I = an
		goto v
	}
	y = float64(0)
	bC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	u = *(*int32)(unsafe.Add(a, uint32(r)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c+(bC-u)+-4)))
	if v < 0 {
		f = y
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < H {
		goto P
	}
	if v < u {
		f = y
		goto c
	}
	ao = v - u
	if 0 <= ao {
		ap = ao
		goto w
	}
	f = y
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	I = base.I32_trunc_sat_f64_s(f)
v:
	if I != 0 {
		goto Q
	}
	B = 0
	aC = float64(0)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = B
	aV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aV
	goto k
G:
	bB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+bB)))
	if k == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k
	goto j
o:
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = V
	aT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn9060(m, b+416, b+208, b+192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto k
F:
	if d == 81 {
		goto O
	}
	if d != 195 {
		goto p
	}
	goto o
S:
	if k&4398046511104 != 0 {
		am = b + 512
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto j
w:
	f = base.F64_convert_i32_u(ap)
	goto c
P:
	if v < H+u {
		f = y
		goto c
	}
	ap = H
	goto w
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto T
	}
	aq = 2147483647
U:
	if base.F64_ne(f, f) != 0 {
		goto V
	}
	ar = aq
W:
	I = ar
	goto v
T:
	aq = -2147483648
	goto U
V:
	ar = 0
	goto W
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+bD)+4)))
	B = 1
	aC = base.F64_convert_i32_u(bE)
	goto R
H:
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = z
	if as&-129 == 67 {
		a3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+512))
		*(*int64)(unsafe.Add(a, uint32(b)+496)) = a4
		goto s
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	Fn9072(m, b+496, b+112)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto s
u:
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ai
	bc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn9290(m, b+512, b+64, b+48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	goto l
X:
	s = c + q
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if au != -1 {
		L = au
		goto y
	}
	A = float64(0)
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	w = *(*int32)(unsafe.Add(a, uint32(s)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c+(bN-w)+-4)))
	if x < 0 {
		g = A
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < K {
		goto Y
	}
	if x < w {
		g = A
		goto d
	}
	av = x - w
	if 0 <= av {
		aw = av
		goto z
	}
	g = A
d:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto A
	}
	L = base.I32_trunc_sat_f64_s(g)
y:
	if 2 <= uint32(L) {
		goto Z
	}
	ag = 0
	aD = float64(0)
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = aD
	goto l
J:
	if l&4398046511104 == 0 {
		goto ab
	}
	at = b + 512
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+512))
	n = bb
	o = bY
	goto b
t:
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ae
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	Fn9060(m, b+384, b+96, b+80)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto l
I:
	if d == 81 {
		goto X
	}
	if d != 195 {
		goto u
	}
	goto t
ab:
	n = int64(uint64(l)>>43) & 255
	o = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto b
z:
	g = base.F64_convert_i32_u(aw)
	goto d
Y:
	if x < K+w {
		g = A
		goto d
	}
	aw = K
	goto z
A:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ac
	}
	ax = 2147483647
ad:
	if base.F64_ne(g, g) != 0 {
		goto ae
	}
	ay = ax
af:
	L = ay
	goto y
ac:
	ax = -2147483648
	goto ad
ae:
	ay = 0
	goto af
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+bO)+5)))
	ag = 1
	aD = base.F64_convert_i32_u(bP)
	goto aa
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, f, r, s, t, u, v, w, x, y, z, g, A, B, h int64
	var C, D, E, F, G, H, i, j, I, J, k, l, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, n, ab, ac, o int64
	var ad, b, e, ae, p, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at int32
	var q, au, av, aw, ax, ay float64
	c = 0
	ad = m.G0
	b = ad - 496
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(d)
	if e&-129 == 67 {
		goto c
	}
	if e < 6 {
		goto c
	}
	f = d & 4294967295
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q) == 0) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r&4294967167 != 67 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = t
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = x
	if e != 9 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = q
	if f != 9 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = z
	Fn8778(m, b+480, b+288)
	a = m.M
	au = *(*float64)(unsafe.Add(a, uint32(b)+480))
	p = base.I32_trunc_sat_f64_u(au)
	if p == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+p))))
	if ag != 0 {
		goto b
	}
g:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	h = 4676441755745255424
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	Fn8791(m, b+464, b+272, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ai != 6 {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.I32_trunc_sat_f64_u(av) != 94680 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn9579(m, l0, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = b + 496
	return
c:
	Fn10017(m, 42, 51176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = v
	Fn9072(m, b+480, b+304)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto f
	}
a:
	return
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	Fn9574(m, b+400, b+240)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	Fn8764(m, b+480, b+224, b+208)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto h
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9575(m, b+480, b+192, b+176)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Q
	Fn9580(m, b+384, b+160, b+144)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn9574(m, b+368, b+128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn8764(m, b+480, b+112, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.F64_ne(ax, float64(0)) != 0 {
		goto i
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn9575(m, b+480, b+80, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
i:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if ar != 7 {
		goto j
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.I32_trunc_sat_f64_u(ay) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
		goto d
	}
j:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	o = 4676457148908044288
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn9290(m, l0, b+48, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
